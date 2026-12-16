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
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	kingpin "github.com/alecthomas/kingpin/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	versioncollector "github.com/prometheus/client_golang/prometheus/collectors/version"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/prometheus/common/promslog"
	"github.com/prometheus/common/promslog/flag"
	"github.com/prometheus/common/version"
	"github.com/prometheus/exporter-toolkit/web"
	webflag "github.com/prometheus/exporter-toolkit/web/kingpinflag"
	"github.com/tidwall/gjson"
)

// Device
type Device struct {
	Name  string
	Type  string
	Label string
}

func (d Device) String() string {
	return d.Name + ";" + d.Type + " (" + d.Label + ")"
}

// SMARTctlManagerCollector implements the Collector interface.
type SMARTctlManagerCollector struct {
	CollectPeriod         string
	CollectPeriodDuration time.Duration
	Devices               []Device

	logger *slog.Logger
	mutex  sync.Mutex
}

// Describe sends the super-set of all possible descriptors of metrics
func (i *SMARTctlManagerCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- metricSmartctlVersion
	ch <- metricDeviceModel
	ch <- metricDeviceCount
	ch <- metricDeviceCapacityBlocks
	ch <- metricDeviceCapacityBytes
	ch <- metricDeviceTotalCapacityBytes
	ch <- metricDeviceBlockSize
	ch <- metricDeviceInterfaceSpeed
	ch <- metricDeviceAttribute
	ch <- metricDevicePowerOnSeconds
	ch <- metricDeviceRotationRate
	ch <- metricDeviceTemperature
	ch <- metricDeviceWarningTemperatureTimeSeconds
	ch <- metricDeviceCriticalTemperatureTimeSeconds
	ch <- metricDevicePowerCycleCount
	ch <- metricDeviceUnsafeShutdowns
	ch <- metricDevicePercentageUsed
	ch <- metricDeviceAvailableSpare
	ch <- metricDeviceAvailableSpareThreshold
	ch <- metricDeviceCriticalWarning
	ch <- metricDeviceMediaErrors
	ch <- metricDeviceNumErrLogEntries
	ch <- metricDeviceBytesRead
	ch <- metricDeviceBytesWritten
	ch <- metricDeviceControllerBusyTimeSeconds
	ch <- metricDeviceHostReadCommands
	ch <- metricDeviceHostWriteCommands
	ch <- metricDeviceNamespaceUtilizationBytes
	ch <- metricDeviceSmartStatus
	ch <- metricDeviceExitStatus
	ch <- metricDeviceScrapeSuccess
	ch <- metricDeviceStateCode
	ch <- metricDeviceState
	ch <- metricDeviceStatistics
	ch <- metricDeviceErrorLogCount
	ch <- metricDeviceSelfTestLogCount
	ch <- metricDeviceSelfTestLogErrorCount
	ch <- metricDeviceLastSelfTest
	ch <- metricDeviceLastSelfTestInfo
	ch <- metricDeviceVolatileMemoryBackupFailed
	ch <- metricDeviceERCSeconds
	ch <- metricDeviceZonedInfo
	ch <- metricDeviceSATAPhyEvents
	ch <- metricDeviceTemperatureOverLimitCount
	ch <- metricDeviceTemperatureUnderLimitCount
	ch <- metricDeviceFarmPowerOnSeconds
	ch <- metricDeviceFarmHeadFlightSeconds
	ch <- metricDeviceFarmHeadLoadEvents
	ch <- metricDeviceFarmPowerCycleCount
	ch <- metricDeviceFarmWorkloadReadCommands
	ch <- metricDeviceFarmWorkloadWriteCommands
	ch <- metricDeviceFarmWorkloadLogicalSectorsRead
	ch <- metricDeviceFarmWorkloadLogicalSectorsWritten
	ch <- metricDeviceFarmErrorUnrecoverableRead
	ch <- metricDeviceFarmErrorUnrecoverableWrite
	ch <- metricDeviceFarmErrorReallocatedSectors
	ch <- metricDeviceFarmErrorReallocatedCandidates
	ch <- metricDeviceFarmErrorCRCErrors
	ch <- metricDeviceFarmErrorCommandTimeouts
	ch <- metricDeviceFarmEnvironment12V
	ch <- metricDeviceFarmEnvironment5V
	ch <- metricDeviceFarmReliabilityHighPriorityUnloads
	ch <- metricDeviceFarmReliabilityHeliumPressureTrip
	ch <- metricDeviceFarmErrorUnrecoverableByHead
	ch <- metricDeviceFarmReliabilityReallocatedByHead
	ch <- metricDeviceFarmReliabilityCandidatesByHead
	ch <- metricDeviceFarmReliabilitySkipWriteByHead
	ch <- metricDeviceFarmReliabilityMRHeadResistanceHead
	ch <- metricSCSIGrownDefectList
	ch <- metricSCSIUsedEnduranceIndicator
	ch <- metricSCSILoadUnloadCycles
	ch <- metricSCSISASPhyInfo
	ch <- metricSCSISASPhyLinkRateBitsPerSecond
	ch <- metricSCSISASPhyErrors
	ch <- metricSCSIReadCommands
	ch <- metricSCSIWriteCommands
	ch <- metricSCSIRatedStartStopCycles
	ch <- metricSCSIRatedLoadUnloadCycles
	ch <- metricReadTotalErrorsCorrected
	ch <- metricReadCorrectionAlgorithmInvocations
	ch <- metricWriteTotalErrorsCorrected
	ch <- metricWriteCorrectionAlgorithmInvocations
	ch <- metricVerifyTotalErrorsCorrected
	ch <- metricVerifyCorrectionAlgorithmInvocations
	ch <- metricSCSIBackgroundScans
	ch <- metricSCSIBackgroundMediumScans
	ch <- metricSCSIBackgroundScanProgressRatio
	ch <- metricSCSIBackgroundScanStatus
	ch <- metricSCSIExtendedSelfTestSeconds
	ch <- metricReadErrorsCorrectedByRereadsRewrites
	ch <- metricReadErrorsCorrectedByEccFast
	ch <- metricReadErrorsCorrectedByEccDelayed
	ch <- metricReadTotalUncorrectedErrors
	ch <- metricWriteErrorsCorrectedByRereadsRewrites
	ch <- metricWriteErrorsCorrectedByEccFast
	ch <- metricWriteErrorsCorrectedByEccDelayed
	ch <- metricWriteTotalUncorrectedErrors
	ch <- metricVerifyErrorsCorrectedByRereadsRewrites
	ch <- metricVerifyErrorsCorrectedByEccFast
	ch <- metricVerifyErrorsCorrectedByEccDelayed
	ch <- metricVerifyTotalUncorrectedErrors
}

// Collect is called by the Prometheus registry when collecting metrics.
func (i *SMARTctlManagerCollector) Collect(ch chan<- prometheus.Metric) {
	info := NewSMARTctlInfo(ch)
	i.mutex.Lock()
	refreshAllDevices(i.logger, i.Devices)
	for _, device := range i.Devices {
		if ok, found := deviceScrapeOk.Load(device); found {
			success := 0.0
			if ok.(bool) {
				success = 1
			}
			ch <- prometheus.MustNewConstMetric(metricDeviceScrapeSuccess, prometheus.GaugeValue, success, device.Label)
		}

		if code, found := deviceStateCode.Load(device); found {
			ch <- prometheus.MustNewConstMetric(metricDeviceStateCode, prometheus.GaugeValue, code.(float64), device.Label)
		}

		json := readData(i.logger, device)
		if json.Exists() {
			info.SetJSON(json)
			smart := NewSMARTctl(i.logger, json, ch, device)
			smart.Collect()
		}
	}
	ch <- prometheus.MustNewConstMetric(
		metricDeviceCount,
		prometheus.GaugeValue,
		float64(len(i.Devices)),
	)
	info.Collect()
	i.mutex.Unlock()
}

func (i *SMARTctlManagerCollector) RescanForDevices() {
	for {
		time.Sleep(*smartctlRescanInterval)
		i.logger.Info("Rescanning for devices")
		devices := scanDevices(i.logger)
		devices = buildDevicesFromFlag(devices)
		i.mutex.Lock()
		i.Devices = devices
		i.mutex.Unlock()
	}
}

var (
	smartctlPath = kingpin.Flag("smartctl.path",
		"The path to the smartctl binary",
	).Default("/usr/sbin/smartctl").String()
	smartctlInterval = kingpin.Flag("smartctl.interval",
		"The interval between smartctl polls",
	).Default("60s").Duration()
	smartctlTimeout = kingpin.Flag("smartctl.timeout",
		"Timeout for each smartctl invocation. A device that exceeds it is skipped. 0 disables the timeout",
	).Default("0s").Duration()
	smartctlRescanInterval = kingpin.Flag("smartctl.rescan",
		"The interval between rescanning for new/disappeared devices. If the interval is smaller than 1s no rescanning takes place. If any devices are configured with smartctl.device also no rescanning takes place.",
	).Default("10m").Duration()
	smartctlScan    = kingpin.Flag("smartctl.scan", "Enable scanning. This is a default if no devices are specified").Default("false").Bool()
	smartctlDevices = kingpin.Flag("smartctl.device",
		"The device to monitor. Device type can be specified after a semicolon, eg. '/dev/bus/0;megaraid,1' (repeatable)",
	).Strings()
	smartctlDeviceExclude = kingpin.Flag(
		"smartctl.device-exclude",
		"Regexp of devices to exclude from automatic scanning. (mutually exclusive to device-include)",
	).Default("").String()
	smartctlDeviceInclude = kingpin.Flag(
		"smartctl.device-include",
		"Regexp of devices to include from automatic scanning. (mutually exclusive to device-exclude)",
	).Default("").String()
	smartctlDeviceExcludeModel = kingpin.Flag(
		"smartctl.device-exclude-model",
		"Regexp of models to exclude from automatic scanning, matched against the model smartctl reports (vendor and product for a SCSI device). '^QEMU ' leaves out a VM's virtual disks",
	).Default("").String()
	smartctlScanDeviceTypes = kingpin.Flag(
		"smartctl.scan-device-type",
		"Device type to use during automatic scan. Special by-id value forces predictable device names. (repeatable)",
	).Strings()
	smartctlFakeData = kingpin.Flag("smartctl.fake-data",
		"The device to monitor (repeatable)",
	).Default("false").Hidden().Bool()
	smartctlPowerModeCheck = kingpin.Flag("smartctl.powermode-check",
		"Whether or not to check powermode before fetching data",
	).Default("standby").String()
	smartctlFarmLog          = kingpin.Flag("smartctl.farm-log", "Read the FARM log of Seagate SATA disks, which keeps their true hours and has figures for each head. Needs smartctl 7.4 or newer").Default("false").Bool()
	smartctlPreventReadsWhen = kingpin.Flag("smartctl.prevent-reads-when", "Power state code at which a disk is left alone and keeps its last readings, as a disk in standby is. 131 is a disk that has slowed its platters. Needs smartctl 7.5 or newer (repeatable)").Ints()
	smartctlDeviceStateCode  = kingpin.Flag("smartctl.device-state-code", "Report each disk's power state code as smartctl_device_state_code. Needs smartctl 7.5 or newer, and only SATA disks give one").Default("false").Bool()
)

// scanDevices uses smartctl to gather the list of available devices.
func scanDevices(logger *slog.Logger) []Device {
	filter := newDeviceFilter(*smartctlDeviceExclude, *smartctlDeviceInclude, *smartctlDeviceExcludeModel)

	// On a Mac, diskutil names disks the way smartctl and people do (disk0); smartctl's own scan gives a long IOService path instead.
	var json gjson.Result
	if runtime.GOOS == "darwin" {
		json = readDiskutilDevices(logger)
	}
	if !json.Get("devices.0").Exists() {
		json = readSMARTctlDevices(logger)
	}

	scanDevices := json.Get("devices").Array()
	var scanDeviceResult []Device
	for _, d := range scanDevices {
		deviceName := d.Get("name").String()
		deviceType := d.Get("type").String()

		// SATA devices are reported as SCSI during scan - fallback to auto scraping
		if deviceType == "scsi" {
			deviceType = "auto"
		}

		deviceLabel := buildDeviceLabel(deviceName, deviceType)
		if filter.ignored(deviceLabel) {
			logger.Info("Ignoring device", "name", deviceLabel)
		} else {
			logger.Info("Found device", "name", deviceLabel)
			device := Device{
				Name:  deviceName,
				Type:  deviceType,
				Label: deviceLabel,
			}
			scanDeviceResult = append(scanDeviceResult, device)
		}
	}
	return withoutIgnoredModels(logger, filter, scanDeviceResult)
}

// withoutIgnoredModels leaves out the scanned devices whose model --smartctl.device-exclude-model names. The scan does not say what a device
// is, so smartctl is asked who each one is, only when the flag is set. A VM's virtual disks answer every scan with nothing to report, under names
// that move.
func withoutIgnoredModels(logger *slog.Logger, filter deviceFilter, devices []Device) []Device {
	if filter.modelPattern == nil {
		return devices
	}

	var kept []Device
	for _, device := range devices {
		model := readDeviceModel(logger, device)
		if filter.ignoredModel(model) {
			logger.Info("Ignoring device", "name", device.Label, "model", model)
			continue
		}
		kept = append(kept, device)
	}
	return kept
}

func buildDevicesFromFlag(devices []Device) []Device {
	// TODO: deduplication?
	for _, device := range *smartctlDevices {
		deviceName, deviceType, _ := strings.Cut(device, ";")
		if deviceType == "" {
			deviceType = "auto"
		}

		devices = append(devices, Device{
			Name:  deviceName,
			Type:  deviceType,
			Label: buildDeviceLabel(deviceName, deviceType),
		})
	}
	return devices
}

func validatePowerMode(mode string) error {
	switch strings.ToLower(mode) {
	case "never", "sleep", "standby", "idle":
		return nil
	default:
		return fmt.Errorf("invalid power mode: %s. Must be one of: never, sleep, standby, idle", mode)
	}
}

func main() {
	metricsPath := kingpin.Flag(
		"web.telemetry-path", "Path under which to expose metrics",
	).Default("/metrics").String()
	toolkitFlags := webflag.AddFlags(kingpin.CommandLine, ":9633")

	promslogConfig := &promslog.Config{}
	flag.AddFlags(kingpin.CommandLine, promslogConfig)
	kingpin.Version(version.Print("smartctl_exporter"))
	kingpin.HelpFlag.Short('h')
	kingpin.Parse()
	logger := promslog.New(promslogConfig)

	if err := validatePowerMode(*smartctlPowerModeCheck); err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	logger.Info("Starting smartctl_exporter", "version", version.Info())
	logger.Info("Build context", "build_context", version.BuildContext())
	var devices []Device

	if len(*smartctlDevices) == 0 {
		*smartctlScan = true
	}

	if *smartctlScan {
		devices = scanDevices(logger)
		logger.Info("Number of devices found", "count", len(devices))
	}

	if len(*smartctlDevices) > 0 {
		logger.Info("Devices specified", "devices", strings.Join(*smartctlDevices, ", "))
		devices = buildDevicesFromFlag(devices)
		logger.Info("Devices filtered", "count", len(devices))
	}

	collector := SMARTctlManagerCollector{
		Devices: devices,
		logger:  logger,
	}

	if *smartctlScan && *smartctlRescanInterval >= 1*time.Second {
		logger.Info("Start background scan process")
		logger.Info("Rescanning for devices every", "rescanInterval", *smartctlRescanInterval)
		go collector.RescanForDevices()
	}

	reg := prometheus.NewPedanticRegistry()
	reg.MustRegister(versioncollector.NewCollector("smartctl_exporter"))
	reg.MustRegister(
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		collectors.NewGoCollector(),
	)

	prometheus.WrapRegistererWithPrefix("", reg).MustRegister(&collector)

	http.Handle(*metricsPath, promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))

	if *metricsPath != "/" && *metricsPath != "" {
		landingConfig := web.LandingConfig{
			Name:        "smartctl_exporter",
			Description: "Prometheus Exporter for S.M.A.R.T. devices",
			Version:     version.Info(),
			Links: []web.LandingLinks{
				{
					Address: *metricsPath,
					Text:    "Metrics",
				},
			},
		}
		landingPage, err := web.NewLandingPage(landingConfig)
		if err != nil {
			logger.Error("error creating landing page", "err", err)
			os.Exit(1)
		}
		http.Handle("/", landingPage)
	}

	srv := &http.Server{}
	if err := web.ListenAndServe(srv, toolkitFlags, logger); err != nil {
		logger.Error("error running HTTP server", "err", err)
		os.Exit(1)
	}
}
