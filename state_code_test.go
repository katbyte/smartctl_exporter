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
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// smartctlSaying installs a shell script as smartctl, so the next read of any device gets that answer.
func smartctlSaying(t *testing.T, body string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "smartctl")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	old := *smartctlPath
	*smartctlPath = path
	t.Cleanup(func() { *smartctlPath = old })
}

// stateCodeAfterRead reads the device once and returns the state code kept for it, if any.
func stateCodeAfterRead(device Device) (code float64, found bool) {
	var wg sync.WaitGroup
	wg.Add(1)
	readSMARTctl(slog.New(slog.DiscardHandler), device, &wg)

	v, found := deviceStateCode.Load(device)
	if !found {
		return 0, false
	}
	return v.(float64), true
}

func TestReadSMARTctlStateCode(t *testing.T) {
	device := Device{Name: "/dev/sleeper", Type: "auto", Label: "sleeper"}
	active := `echo '{"smartctl":{"exit_status":0},"power_mode":{"ata_value":255,"name":"ACTIVE or IDLE"}}'`
	slowed := `echo '{"smartctl":{"exit_status":0},"power_mode":{"ata_value":131,"name":"IDLE_C"}}'`
	standby := `echo '{"smartctl":{"exit_status":2,"messages":[{"string":"Device is in STANDBY mode, exit(2)","severity":"information"}]},"power_mode":{"ata_value":0,"name":"STANDBY"}}'; exit 2`

	// Without --smartctl.device-state-code no code is kept, whatever the disk says.
	smartctlSaying(t, active)
	if _, found := stateCodeAfterRead(device); found {
		t.Error("no code must be kept unless the flag asks for it")
	}

	*smartctlDeviceStateCode = true
	t.Cleanup(func() { *smartctlDeviceStateCode = false })

	// A disk that is already in standby when first asked gives its code, though there are no readings of it yet.
	smartctlSaying(t, standby)
	if code, found := stateCodeAfterRead(device); !found || code != 0 {
		t.Errorf("a disk in standby must give code 0, got code=%v found=%v", code, found)
	}

	smartctlSaying(t, active)
	if code, found := stateCodeAfterRead(device); !found || code != 255 {
		t.Errorf("an active disk must give code 255, got code=%v found=%v", code, found)
	}

	smartctlSaying(t, slowed)
	if code, found := stateCodeAfterRead(device); !found || code != 131 {
		t.Errorf("a slowed disk must give code 131, got code=%v found=%v", code, found)
	}

	smartctlSaying(t, standby)
	if code, _ := stateCodeAfterRead(device); code != 0 {
		t.Errorf("a disk that goes back to standby must give code 0 again, got %v", code)
	}

	if _, cached := jsonCache.Load(device); !cached {
		t.Error("a disk in standby must keep its readings from before")
	}

	// A disk that gives no code, as a SAS or NVMe disk does not, has none: its last one is not kept.
	smartctlSaying(t, `echo '{"smartctl":{"exit_status":0}}'`)
	if _, found := stateCodeAfterRead(device); found {
		t.Error("an answer with no code must leave the disk without one")
	}

	// A disk that could not be opened also exits 2, but says so as an error: that is a failed read, with no code.
	smartctlSaying(t, active)
	stateCodeAfterRead(device)
	smartctlSaying(t, `echo '{"smartctl":{"exit_status":2,"messages":[{"string":"Smartctl open device: /dev/sleeper failed: No such device","severity":"error"}]}}'; exit 2`)
	if _, found := stateCodeAfterRead(device); found {
		t.Error("a failed read must leave the disk without a code")
	}
}

// smartctlByCall installs a smartctl that answers the ask-who-it-is call with first and the full read with full, and returns a function giving
// how many full reads there have been.
func smartctlByCall(t *testing.T, first, full string) func() int {
	t.Helper()
	log := filepath.Join(t.TempDir(), "full-reads")
	smartctlSaying(t, `case "$*" in *--attributes*) echo read >> `+log+`; echo '`+full+`' ;; *) echo '`+first+`' ;; esac`)

	return func() int {
		data, _ := os.ReadFile(log)
		return len(data) / len("read\n")
	}
}

func TestReadSMARTctlPreventReadsWhen(t *testing.T) {
	device := Device{Name: "/dev/slowed", Type: "auto", Label: "slowed"}
	full := `{"smartctl":{"exit_status":0},"power_mode":{"ata_value":255,"name":"ACTIVE or IDLE"}}`

	*smartctlDeviceStateCode = true
	*smartctlPreventReadsWhen = []int{131}
	t.Cleanup(func() { *smartctlDeviceStateCode, *smartctlPreventReadsWhen = false, nil })

	// A slowed disk is left alone: no full read, no readings, but its code is known and it is free to be asked again.
	fullReads := smartctlByCall(t, `{"smartctl":{"exit_status":0},"power_mode":{"ata_value":131,"name":"IDLE_C"}}`, full)
	if code, found := stateCodeAfterRead(device); !found || code != 131 {
		t.Errorf("a slowed disk must give code 131, got code=%v found=%v", code, found)
	}
	if fullReads() != 0 {
		t.Errorf("a slowed disk must not be read in full, got %d reads", fullReads())
	}
	if _, cached := jsonCache.Load(device); cached {
		t.Error("a disk never read in full must have no readings")
	}
	if _, running := inFlight.Load(device); running {
		t.Error("a disk left alone must not stay in flight")
	}

	// At a code the flag does not name it is read in full, and the code kept is the one from before that read.
	fullReads = smartctlByCall(t, `{"smartctl":{"exit_status":0},"power_mode":{"ata_value":129,"name":"IDLE_A"}}`, full)
	if code, found := stateCodeAfterRead(device); !found || code != 129 {
		t.Errorf("an idle disk must give code 129, got code=%v found=%v", code, found)
	}
	if fullReads() != 1 {
		t.Errorf("an idle disk must be read in full once, got %d reads", fullReads())
	}
	if _, cached := jsonCache.Load(device); !cached {
		t.Error("a disk read in full must have readings")
	}

	// Slowed again, it keeps the readings it has.
	fullReads = smartctlByCall(t, `{"smartctl":{"exit_status":0},"power_mode":{"ata_value":131,"name":"IDLE_C"}}`, full)
	stateCodeAfterRead(device)
	if _, cached := jsonCache.Load(device); !cached || fullReads() != 0 {
		t.Errorf("a disk that slows again must keep its last readings and not be read, got cached=%v reads=%d", cached, fullReads())
	}

	// A disk in standby is not asked twice: the first answer already says smartctl left it alone.
	fullReads = smartctlByCall(t, `{"smartctl":{"exit_status":2,"messages":[{"string":"Device is in STANDBY mode, exit(2)","severity":"information"}]},"power_mode":{"ata_value":0,"name":"STANDBY"}}`, full)
	if code, found := stateCodeAfterRead(device); !found || code != 0 || fullReads() != 0 {
		t.Errorf("a disk in standby must give code 0 and not be read, got code=%v found=%v reads=%d", code, found, fullReads())
	}

	// A disk that gives no code, as with smartctl before 7.5, is read in full as if the flag were not there.
	fullReads = smartctlByCall(t, `{"smartctl":{"exit_status":0}}`, `{"smartctl":{"exit_status":0}}`)
	if _, found := stateCodeAfterRead(device); found || fullReads() != 1 {
		t.Errorf("a disk with no code must be read in full and have no code, got found=%v reads=%d", found, fullReads())
	}
}
