// Copyright 2022 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/tidwall/gjson"
)

// JSONCache caching json
type JSONCache struct {
	JSON        gjson.Result
	LastCollect time.Time
}

var (
	jsonCache sync.Map
)

func init() {
	jsonCache.Store("", JSONCache{})
}

// Parse json to gjson object
func parseJSON(data string) gjson.Result {
	if !gjson.Valid(data) {
		return gjson.Parse("{}")
	}
	return gjson.Parse(data)
}

// Reading fake smartctl json
func readFakeSMARTctl(logger *slog.Logger, device Device) gjson.Result {
	s := strings.Split(device.Name, "/")
	filename := fmt.Sprintf("debug/%s.json", s[len(s)-1])
	logger.Debug("Read fake S.M.A.R.T. data from json", "filename", filename)
	jsonFile, err := os.ReadFile(filename)
	if err != nil {
		logger.Error("Fake S.M.A.R.T. data reading error", "err", err)
		return parseJSON("{}")
	}
	return parseJSON(string(jsonFile))
}

var errSmartctlTimeout = errors.New("smartctl timed out")

// runSmartctl runs smartctl and returns its stdout. If --smartctl.timeout is
// set and elapses, the process is killed and errSmartctlTimeout is returned
// without waiting for it to exit: a process stuck in uninterruptible I/O (D
// state) ignores SIGKILL, and waiting for it would block forever.
// onExit, if not nil, is called once the process has really exited (or failed
// to start).
func runSmartctl(args []string, onExit func()) ([]byte, error) {
	cmd := exec.Command(*smartctlPath, args...)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Start(); err != nil {
		if onExit != nil {
			onExit()
		}
		return nil, err
	}
	done := make(chan error, 1)
	go func() {
		err := cmd.Wait()
		if onExit != nil {
			onExit()
		}
		done <- err
	}()

	var timeout <-chan time.Time // nil (blocks forever) when no timeout is set
	if *smartctlTimeout > 0 {
		timer := time.NewTimer(*smartctlTimeout)
		defer timer.Stop()
		timeout = timer.C
	}
	select {
	case err := <-done:
		return stdout.Bytes(), err
	case <-timeout:
		_ = cmd.Process.Kill()
		return nil, errSmartctlTimeout
	}
}

// Devices with a smartctl process that has not exited yet.
var inFlight sync.Map

// Result of the last read of each device: true if ok, false if it failed.
var deviceScrapeOk sync.Map

// scrapeFailed drops the cached data of a device so that no stale metrics are
// exported for it. The cache is populated again by the next successful read.
func scrapeFailed(device Device) {
	jsonCache.Delete(device)
	deviceScrapeOk.Store(device, false)
	deviceStateCode.Delete(device)
	deviceLeftAlone.Delete(device)
}

// When each device was last left as it was: held back by --smartctl.prevent-reads-when, or asleep when smartctl went to read it. Such a read saves no
// readings, so without this the disk would be asked again at every scrape, and warned about for as long as it has none. Forgotten at its next full read.
var deviceLeftAlone sync.Map

// dueForRead is whether it is time to ask a device again: it has no readings or they are older than --smartctl.interval, and it was not left alone
// within that time.
func dueForRead(device Device) bool {
	if left, found := deviceLeftAlone.Load(device); found && time.Now().Before(left.(time.Time).Add(*smartctlInterval)) {
		return false
	}

	last, cached := jsonCache.Load(device)
	return !cached || time.Now().After(last.(JSONCache).LastCollect.Add(*smartctlInterval))
}

// The power state code each device gave at its last read: what the disk said it was doing just before smartctl went on to read it, or left it asleep.
// Nothing is kept for a device whose read failed, or that gives no code, as a SAS or NVMe disk does not. Kept only with --smartctl.device-state-code.
var deviceStateCode sync.Map

// keepStateCode remembers the power state code in one smartctl answer, and forgets the device's last one when the answer has none.
func keepStateCode(device Device, json gjson.Result) {
	if !*smartctlDeviceStateCode {
		return
	}

	code := json.Get("power_mode.ata_value")
	if !code.Exists() {
		deviceStateCode.Delete(device)
		return
	}

	deviceStateCode.Store(device, code.Float())
}

// Get json from smartctl and parse it
func readSMARTctl(logger *slog.Logger, device Device, wg *sync.WaitGroup) {
	defer wg.Done()

	// The device stays in flight until this read is over and every smartctl it started has really exited.
	var pending atomic.Int32
	pending.Store(1)
	release := func() {
		if pending.Add(-1) == 0 {
			inFlight.Delete(device)
		}
	}
	defer release()

	// With --smartctl.prevent-reads-when the disk is first asked only who it is, which gives its state code without disturbing it.
	// The full read would bring a slowed disk back to speed, so at a code the flag names it is left alone, with its last readings kept.
	stateKnown := false
	if len(*smartctlPreventReadsWhen) > 0 {
		pending.Add(1)
		info, answered := readDeviceInfo(logger, device, release)
		if !answered {
			scrapeFailed(device)
			return
		}

		if code := info.Get("power_mode.ata_value"); code.Exists() {
			keepStateCode(device, info)
			stateKnown = true

			// A disk smartctl has just left in standby would only be left there again by the full read, so that is not run.
			inStandby := info.Get("smartctl.exit_status").Int()&(1<<1) != 0 && jsonIsOk(logger, info)
			if inStandby || slices.Contains(*smartctlPreventReadsWhen, int(code.Int())) {
				logger.Debug("Leaving device alone", "device", device, "state_code", code.Int())
				deviceLeftAlone.Store(device, time.Now())
				return
			}
		}
	}

	start := time.Now()
	var smartctlArgs = []string{"--json", "--info", "--health", "--attributes", "--capabilities", "--tolerance=verypermissive", "--nocheck=" + *smartctlPowerModeCheck, "--format=brief", "--log=error", "--log=selftest", "--log=sasphy", "--log=envrep", "--log=background", "--log=genstats", "--log=scttempsts", "--log=sataphy", "--log=devstat", "--log=scterc", "--device=" + device.Type, device.Name}

	if wantsFarmLog(device) {
		smartctlArgs = append([]string{"--log=farm"}, smartctlArgs...)
	}

	logger.Debug("Calling smartctl with args", "args", strings.Join(smartctlArgs, " "))
	pending.Add(1)
	out, err := runSmartctl(smartctlArgs, release)
	if err != nil {
		logger.Warn("S.M.A.R.T. output reading", "err", err, "device", device)
		if _, isExit := errors.AsType[*exec.ExitError](err); !isExit {
			// Timeout or smartctl could not run: there is no output to use.
			scrapeFailed(device)
			return
		}
	}
	// Accommodate a smartmontools pre-7.3 bug
	json := parseJSON(strings.TrimPrefix(string(out), "  Pending defect count:"))
	rcOk := resultCodeIsOk(logger, device, json.Get("smartctl.exit_status").Int())
	jsonOk := jsonIsOk(logger, json)
	logger.Debug("Collected S.M.A.R.T. json data", "device", device, "duration", time.Since(start))
	if rcOk && jsonOk {
		jsonCache.Store(device, JSONCache{JSON: json, LastCollect: time.Now()})
		deviceScrapeOk.Store(device, true)
		deviceLeftAlone.Delete(device)
	} else if !jsonOk {
		scrapeFailed(device)
		return
	} else {
		// rc not ok without a json error is a device in standby/low-power mode: keep
		// the previous state as before.
		deviceLeftAlone.Store(device, time.Now())
	}

	// The code from asking first is the one kept: by the time the full read asks, the first call may itself have changed the disk's state.
	if !stateKnown {
		keepStateCode(device, json)
	}
}

// readDeviceInfo asks smartctl only who a device is, and returns its answer. A disk answers that as it is: one in standby stays there, and the
// answer still carries its power state code. answered is false when smartctl could not run or timed out. onExit is as for runSmartctl.
func readDeviceInfo(logger *slog.Logger, device Device, onExit func()) (json gjson.Result, answered bool) {
	out, err := runSmartctl([]string{"--json", "--info", "--nocheck=" + *smartctlPowerModeCheck, "--device=" + device.Type, device.Name}, onExit)
	if _, isExit := errors.AsType[*exec.ExitError](err); err != nil && !isExit {
		logger.Warn("S.M.A.R.T. identity reading error", "err", err, "device", device)
		return gjson.Result{}, false
	}

	return parseJSON(string(out)), true
}

// readDeviceModel asks smartctl only who a device is, and returns the model it reports: the model name of an ATA or NVMe device, the vendor and
// product of a SCSI one. Empty when there was no answer, as from a disk left asleep.
func readDeviceModel(logger *slog.Logger, device Device) string {
	json, _ := readDeviceInfo(logger, device, nil)
	if model := json.Get("model_name"); model.Exists() {
		return model.String()
	}
	return json.Get("scsi_model_name").String()
}

func readSMARTctlDevices(logger *slog.Logger) gjson.Result {
	logger.Debug("Scanning for devices")
	scanArgs := []string{"--json", "--scan"}
	for _, d := range *smartctlScanDeviceTypes {
		scanArgs = append(scanArgs, "--device", d)
	}
	out, err := runSmartctl(scanArgs, nil)
	if exiterr, ok := err.(*exec.ExitError); ok {
		logger.Debug("Exit Status", "exit_code", exiterr.ExitCode())
		// The smartctl command returns 2 if devices are sleeping, ignore this error.
		if exiterr.ExitCode() != 2 {
			logger.Warn("S.M.A.R.T. output reading error", "err", err)
			return gjson.Result{}
		}
	} else if err != nil {
		logger.Warn("S.M.A.R.T. output reading error", "err", err)
		return gjson.Result{}
	}
	return parseJSON(string(out))
}

// Refresh all devices' json
func refreshAllDevices(logger *slog.Logger, devices []Device) {
	if *smartctlFakeData {
		return
	}

	var wg sync.WaitGroup
	for _, device := range devices {
		if dueForRead(device) {
			// Do not start another smartctl while the previous one is still stuck.
			if _, running := inFlight.LoadOrStore(device, struct{}{}); running {
				logger.Debug("smartctl still running, skipping", "device", device)
				continue
			}
			wg.Add(1)
			go readSMARTctl(logger, device, &wg)
		}
	}
	wg.Wait()
}

func readData(logger *slog.Logger, device Device) gjson.Result {
	if *smartctlFakeData {
		return readFakeSMARTctl(logger, device)
	}

	cacheValue, found := jsonCache.Load(device)
	if !found {
		// A failed read was already logged and its cache dropped.
		if ok, failed := deviceScrapeOk.Load(device); failed && !ok.(bool) {
			logger.Debug("no data for device, last read failed", "device", device)
		} else if _, left := deviceLeftAlone.Load(device); left {
			logger.Debug("no data for device yet, it has been left alone", "device", device)
		} else {
			logger.Warn("device not found", "device", device)
		}
		return gjson.Result{}
	}
	return cacheValue.(JSONCache).JSON
}

// Parse smartctl return code
func resultCodeIsOk(logger *slog.Logger, device Device, SMARTCtlResult int64) bool {
	result := true
	if SMARTCtlResult > 0 {
		b := SMARTCtlResult
		if (b & 1) != 0 {
			logger.Error("Command line did not parse", "device", device)
			result = false
		}
		if (b & (1 << 1)) != 0 {
			logger.Error("Device open failed, device did not return an IDENTIFY DEVICE structure, or device is in a low-power mode", "device", device)
			result = false
		}
		if (b & (1 << 2)) != 0 {
			logger.Warn("Some SMART or other ATA command to the disk failed, or there was a checksum error in a SMART data structure", "device", device)
		}
		if (b & (1 << 3)) != 0 {
			logger.Warn("SMART status check returned 'DISK FAILING'", "device", device)
		}
		if (b & (1 << 4)) != 0 {
			logger.Warn("We found prefail Attributes <= threshold", "device", device)
		}
		if (b & (1 << 5)) != 0 {
			logger.Warn("SMART status check returned 'DISK OK' but we found that some (usage or prefail) Attributes have been <= threshold at some time in the past", "device", device)
		}
		if (b & (1 << 6)) != 0 {
			logger.Warn("The device error log contains records of errors", "device", device)
		}
		if (b & (1 << 7)) != 0 {
			logger.Warn("The device self-test log contains records of errors. [ATA only] Failed self-tests outdated by a newer successful extended self-test are ignored", "device", device)
		}
	}
	return result
}

// Check json
func jsonIsOk(logger *slog.Logger, json gjson.Result) bool {
	messages := json.Get("smartctl.messages")
	// logger.Debug(messages.String())
	if messages.Exists() {
		for _, message := range messages.Array() {
			if message.Get("severity").String() == "error" {
				text := message.Get("string").String()

				// A log smartctl was asked for could not be read ("Read 1 entries from Error Information Log failed: ...", "Read Self-test Log failed: ...").
				// The health readings are still in the answer. Apple SSDs and some older drives have no error log at all, and were dropped for it.
				// The same goes for a FARM log that is not there or not readable ("FARM log header is invalid", "Read FARM Log page 0 failed").
				if strings.HasPrefix(text, "Read ") && strings.Contains(text, "Log failed") || strings.Contains(text, "FARM") {
					logger.Warn("smartctl could not read one of the disk's logs, keeping the rest of its answer", "device", json.Get("device.name").String(), "msg", text)
					continue
				}

				logger.Error(text)
				return false
			}
		}
	}
	return true
}
