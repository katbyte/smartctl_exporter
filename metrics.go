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
	"github.com/prometheus/client_golang/prometheus"
)

var (
	metricSmartctlVersion = prometheus.NewDesc(
		"smartctl_version",
		"smartctl version",
		[]string{
			"json_format_version",
			"smartctl_version",
			"svn_revision",
			"build_info",
		},
		nil,
	)
	metricDeviceModel = prometheus.NewDesc(
		"smartctl_device",
		"Device info",
		[]string{
			"device",
			"interface",
			"protocol",
			"model_family",
			"model_name",
			"serial_number",
			"ata_additional_product_id",
			"firmware_version",
			"ata_version",
			"sata_version",
			"form_factor",
			// scsi_model_name is mapped into model_name
			"scsi_vendor",
			"scsi_product",
			"scsi_revision",
			"scsi_version",
		},
		nil,
	)
	metricDeviceCount = prometheus.NewDesc(
		"smartctl_devices",
		"Number of devices configured or dynamically discovered",
		[]string{},
		nil,
	)
	metricDeviceCapacityBlocks = prometheus.NewDesc(
		"smartctl_device_capacity_blocks",
		"Device capacity in blocks",
		[]string{
			"device",
		},
		nil,
	)
	metricDeviceCapacityBytes = prometheus.NewDesc(
		"smartctl_device_capacity_bytes",
		"Device capacity in bytes",
		[]string{
			"device",
		},
		nil,
	)
	metricDeviceTotalCapacityBytes = prometheus.NewDesc(
		"smartctl_device_nvme_capacity_bytes",
		"NVMe device total capacity bytes",
		[]string{
			"device",
		},
		nil,
	)
	metricDeviceBlockSize = prometheus.NewDesc(
		"smartctl_device_block_size",
		"Device block size",
		[]string{
			"device",
			"blocks_type",
		},
		nil,
	)
	metricDeviceInterfaceSpeed = prometheus.NewDesc(
		"smartctl_device_interface_speed",
		"Device interface speed, bits per second",
		[]string{
			"device",
			"speed_type",
		},
		nil,
	)
	metricDeviceAttribute = prometheus.NewDesc(
		"smartctl_device_attribute",
		"Device attributes",
		[]string{
			"device",
			"attribute_name",
			"attribute_flags_short",
			"attribute_flags_long",
			"attribute_value_type",
			"attribute_id",
		},
		nil,
	)
	metricDevicePowerOnSeconds = prometheus.NewDesc(
		"smartctl_device_power_on_seconds",
		"Device power on seconds",
		[]string{
			"device",
		},
		nil,
	)
	metricDeviceRotationRate = prometheus.NewDesc(
		"smartctl_device_rotation_rate",
		"Device rotation rate",
		[]string{
			"device",
		},
		nil,
	)
	metricDeviceTemperature = prometheus.NewDesc(
		"smartctl_device_temperature",
		"Device temperature celsius",
		[]string{
			"device",
			"temperature_type",
		},
		nil,
	)

	// Lifetime time at or above the drive's own warning and critical temperatures. Each is left off for a drive that does not report it.
	metricDeviceWarningTemperatureTimeSeconds  = prometheus.NewDesc("smartctl_device_warning_temperature_time_seconds", "Time the controller has spent at or above its warning composite temperature threshold", []string{"device"}, nil)
	metricDeviceCriticalTemperatureTimeSeconds = prometheus.NewDesc("smartctl_device_critical_temperature_time_seconds", "Time the controller has spent at or above its critical composite temperature threshold", []string{"device"}, nil)

	metricDevicePowerCycleCount = prometheus.NewDesc(
		"smartctl_device_power_cycle_count",
		"Device power cycle count",
		[]string{
			"device",
		},
		nil,
	)

	// Power lost without a shutdown notice first. Left off for a drive that does not report it.
	metricDeviceUnsafeShutdowns = prometheus.NewDesc("smartctl_device_unsafe_shutdowns", "Number of times the controller lost power without being told to shut down first", []string{"device"}, nil)

	metricDevicePercentageUsed = prometheus.NewDesc(
		"smartctl_device_percentage_used",
		"Device write percentage used",
		[]string{
			"device",
		},
		nil,
	)
	metricDeviceAvailableSpare = prometheus.NewDesc(
		"smartctl_device_available_spare",
		"Normalized percentage (0 to 100%) of the remaining spare capacity available",
		[]string{
			"device",
		},
		nil,
	)
	metricDeviceAvailableSpareThreshold = prometheus.NewDesc(
		"smartctl_device_available_spare_threshold",
		"When the Available Spare falls below the threshold indicated in this field, an asynchronous event completion may occur. The value is indicated as a normalized percentage (0 to 100%)",
		[]string{
			"device",
		},
		nil,
	)
	metricDeviceCriticalWarning = prometheus.NewDesc(
		"smartctl_device_critical_warning",
		"This field indicates critical warnings for the state of the controller",
		[]string{
			"device",
		},
		nil,
	)
	metricDeviceMediaErrors = prometheus.NewDesc(
		"smartctl_device_media_errors",
		"Contains the number of occurrences where the controller detected an unrecovered data integrity error. Errors such as uncorrectable ECC, CRC checksum failure, or LBA tag mismatch are included in this field",
		[]string{
			"device",
		},
		nil,
	)
	metricDeviceNumErrLogEntries = prometheus.NewDesc(
		"smartctl_device_num_err_log_entries",
		"Contains the number of Error Information log entries over the life of the controller",
		[]string{
			"device",
		},
		nil,
	)
	metricDeviceVolatileMemoryBackupFailed = prometheus.NewDesc(
		"smartctl_device_volatile_memory_backup_failed",
		"Indicates that Volatile Memory Backup (NVMe PLP) is failed",
		[]string{
			"device",
		},
		nil,
	)
	metricDeviceBytesRead = prometheus.NewDesc(
		"smartctl_device_bytes_read",
		"",
		[]string{
			"device",
		},
		nil,
	)
	metricDeviceBytesWritten = prometheus.NewDesc(
		"smartctl_device_bytes_written",
		"",
		[]string{
			"device",
		},
		nil,
	)

	// More of the NVMe health log. Each is left off for a drive that does not report it.
	metricDeviceControllerBusyTimeSeconds = prometheus.NewDesc("smartctl_device_controller_busy_time_seconds", "Time the controller has spent busy with I/O commands", []string{"device"}, nil)
	metricDeviceHostReadCommands          = prometheus.NewDesc("smartctl_device_host_read_commands", "Number of read commands the controller has completed", []string{"device"}, nil)
	metricDeviceHostWriteCommands         = prometheus.NewDesc("smartctl_device_host_write_commands", "Number of write commands the controller has completed", []string{"device"}, nil)

	// How much of each NVMe namespace holds data. Many drives always count the whole namespace, so only some show real use.
	metricDeviceNamespaceUtilizationBytes = prometheus.NewDesc("smartctl_device_nvme_namespace_utilization_bytes", "Bytes of the NVMe namespace the drive counts as holding data", []string{"device", "namespace_id"}, nil)

	metricDeviceSmartStatus = prometheus.NewDesc(
		"smartctl_device_smart_status",
		"General smart status",
		[]string{
			"device",
		},
		nil,
	)
	metricDeviceScrapeSuccess = prometheus.NewDesc(
		"smartctl_device_scrape_success",
		"1 if the last smartctl read of the device succeeded, 0 if it failed or timed out",
		[]string{
			"device",
		},
		nil,
	)
	metricDeviceStateCode  = prometheus.NewDesc("smartctl_device_state_code", "The disk's power state code at its last read: 255 active or idle, 128 idle, 129 idle_a, 130 idle_b, 131 idle_c, 1 standby_y, 0 standby, -1 sleep. The other readings of a disk in standby are its last ones from before", []string{"device"}, nil)
	metricDeviceExitStatus = prometheus.NewDesc(
		"smartctl_device_smartctl_exit_status",
		"Exit status of smartctl on device",
		[]string{
			"device",
		},
		nil,
	)
	metricDeviceState = prometheus.NewDesc(
		"smartctl_device_state",
		"Device state (0=active, 1=standby, 2=sleep, 3=dst, 4=offline, 5=sct)",
		[]string{
			"device",
		},
		nil,
	)
	metricDeviceStatistics = prometheus.NewDesc(
		"smartctl_device_statistics",
		"Device statistics",
		[]string{
			"device",
			"statistic_table",
			"statistic_name",
			"statistic_flags_short",
			"statistic_flags_long",
		},
		nil,
	)
	metricDeviceErrorLogCount = prometheus.NewDesc(
		"smartctl_device_error_log_count",
		"Device SMART error log count",
		[]string{
			"device",
			"error_log_type",
		},
		nil,
	)
	metricDeviceSelfTestLogCount = prometheus.NewDesc(
		"smartctl_device_self_test_log_count",
		"Device SMART self test log count",
		[]string{
			"device",
			"self_test_log_type",
		},
		nil,
	)
	metricDeviceSelfTestLogErrorCount = prometheus.NewDesc(
		"smartctl_device_self_test_log_error_count",
		"Device SMART self test log error count",
		[]string{
			"device",
			"self_test_log_type",
		},
		nil,
	)
	metricDeviceERCSeconds = prometheus.NewDesc(
		"smartctl_device_erc_seconds",
		"Device SMART Error Recovery Control Seconds",
		[]string{
			"device",
			"op_type",
		},
		nil,
	)
	metricDeviceZonedInfo = prometheus.NewDesc("smartctl_device_zoned_info", "1 for a disk that says it is zoned, as an SMR disk is, with how its zones are managed: host_aware or device_managed. A disk that does not say has none", []string{"device", "capabilities"}, nil)

	// More of what a SATA disk keeps about itself: what has happened on its link, and how often it has run outside its temperature limits.
	// Each is left off for a disk that does not report it.
	metricDeviceSATAPhyEvents              = prometheus.NewDesc("smartctl_device_sata_phy_events_total", "Events the disk has counted on its SATA link since it powered on, by the counter's id and smartctl's name for it", []string{"device", "id", "event"}, nil)
	metricDeviceTemperatureOverLimitCount  = prometheus.NewDesc("smartctl_device_temperature_over_limit_count", "Number of times the disk has gone above its maximum operating temperature", []string{"device"}, nil)
	metricDeviceTemperatureUnderLimitCount = prometheus.NewDesc("smartctl_device_temperature_under_limit_count", "Number of times the disk has gone below its minimum operating temperature", []string{"device"}, nil)

	// A Seagate's FARM log: a second set of figures the disk keeps apart from SMART, which wiping the SMART figures does not change, with some for each
	// head. Read only with --smartctl.farm-log. Where upstream pull 376 sends the same figure, the name is the same.
	metricDeviceFarmPowerOnSeconds                  = prometheus.NewDesc("smartctl_device_farm_power_on_seconds", "Time the disk has been powered on by its FARM log. Less in smartctl_device_power_on_seconds means the SMART figures were wiped", []string{"device"}, nil)
	metricDeviceFarmHeadFlightSeconds               = prometheus.NewDesc("smartctl_device_farm_head_flight_seconds", "Time the disk's heads have spent over its platters, by its FARM log", []string{"device"}, nil)
	metricDeviceFarmHeadLoadEvents                  = prometheus.NewDesc("smartctl_device_farm_head_load_events_total", "Number of times the disk has unparked its heads, by its FARM log", []string{"device"}, nil)
	metricDeviceFarmPowerCycleCount                 = prometheus.NewDesc("smartctl_device_farm_power_cycle_count", "Number of times the disk has been powered on, by its FARM log", []string{"device"}, nil)
	metricDeviceFarmWorkloadReadCommands            = prometheus.NewDesc("smartctl_device_farm_workload_read_commands_total", "Read commands the disk has been sent, by its FARM log", []string{"device"}, nil)
	metricDeviceFarmWorkloadWriteCommands           = prometheus.NewDesc("smartctl_device_farm_workload_write_commands_total", "Write commands the disk has been sent, by its FARM log", []string{"device"}, nil)
	metricDeviceFarmWorkloadLogicalSectorsRead      = prometheus.NewDesc("smartctl_device_farm_workload_logical_sectors_read_total", "Sectors read from the disk, by its FARM log", []string{"device"}, nil)
	metricDeviceFarmWorkloadLogicalSectorsWritten   = prometheus.NewDesc("smartctl_device_farm_workload_logical_sectors_written_total", "Sectors written to the disk, by its FARM log", []string{"device"}, nil)
	metricDeviceFarmErrorUnrecoverableRead          = prometheus.NewDesc("smartctl_device_farm_error_unrecoverable_read_total", "Reads the disk could not recover, by its FARM log", []string{"device"}, nil)
	metricDeviceFarmErrorUnrecoverableWrite         = prometheus.NewDesc("smartctl_device_farm_error_unrecoverable_write_total", "Writes the disk could not recover, by its FARM log", []string{"device"}, nil)
	metricDeviceFarmErrorReallocatedSectors         = prometheus.NewDesc("smartctl_device_farm_error_reallocated_sectors", "Sectors the disk has moved to spares, by its FARM log", []string{"device"}, nil)
	metricDeviceFarmErrorReallocatedCandidates      = prometheus.NewDesc("smartctl_device_farm_error_reallocated_candidate_sectors", "Sectors the disk is waiting to move to spares, by its FARM log", []string{"device"}, nil)
	metricDeviceFarmErrorCRCErrors                  = prometheus.NewDesc("smartctl_device_farm_error_crc_errors_total", "Errors on the disk's link, by its FARM log", []string{"device"}, nil)
	metricDeviceFarmErrorCommandTimeouts            = prometheus.NewDesc("smartctl_device_farm_error_command_timeouts_total", "Commands the disk did not finish in time, by its FARM log", []string{"device"}, nil)
	metricDeviceFarmEnvironment12V                  = prometheus.NewDesc("smartctl_device_farm_environment_12v_millivolts", "What the disk measures on its 12 volt supply, in millivolts: current, minimum and maximum", []string{"device", "voltage_type"}, nil)
	metricDeviceFarmEnvironment5V                   = prometheus.NewDesc("smartctl_device_farm_environment_5v_millivolts", "What the disk measures on its 5 volt supply, in millivolts: current, minimum and maximum", []string{"device", "voltage_type"}, nil)
	metricDeviceFarmReliabilityHighPriorityUnloads  = prometheus.NewDesc("smartctl_device_farm_reliability_high_priority_unload_events", "Number of times the disk has parked its heads in a hurry, as when power is cut, by its FARM log", []string{"device"}, nil)
	metricDeviceFarmReliabilityHeliumPressureTrip   = prometheus.NewDesc("smartctl_device_farm_reliability_helium_pressure_trip", "Above 0 once the disk has found its helium pressure too low, by its FARM log", []string{"device"}, nil)
	metricDeviceFarmErrorUnrecoverableByHead        = prometheus.NewDesc("smartctl_device_farm_error_unrecoverable_by_head", "Reads each head could not recover: read_repeating for a place that failed before, read_unique for a new one", []string{"device", "head", "error_type"}, nil)
	metricDeviceFarmReliabilityReallocatedByHead    = prometheus.NewDesc("smartctl_device_farm_reliability_reallocated_sectors_by_head", "Sectors under each head that the disk has moved to spares", []string{"device", "head"}, nil)
	metricDeviceFarmReliabilityCandidatesByHead     = prometheus.NewDesc("smartctl_device_farm_reliability_reallocation_candidates_by_head", "Sectors under each head that the disk is waiting to move to spares", []string{"device", "head"}, nil)
	metricDeviceFarmReliabilitySkipWriteByHead      = prometheus.NewDesc("smartctl_device_farm_reliability_skip_write_detect_by_head", "Writes each head held back because it was off track, by what caught it: dvga, rvga, fvga or threshold_exceeded", []string{"device", "head", "detect_type"}, nil)
	metricDeviceFarmReliabilityMRHeadResistanceHead = prometheus.NewDesc("smartctl_device_farm_reliability_mr_head_resistance_by_head", "Resistance of each head's reader as the disk measures it. A head whose figure drifts from the rest is wearing", []string{"device", "head"}, nil)
	metricSCSIGrownDefectList                       = prometheus.NewDesc(
		"smartctl_scsi_grown_defect_list",
		"Device SCSI grown defect list counter",
		[]string{
			"device",
		},
		nil,
	)

	// A SAS disk's head parks and its own end of each link. sas-exporter and the like see the other end, so the two together tell a bad disk port from a bad slot or cable.
	metricSCSILoadUnloadCycles            = prometheus.NewDesc("smartctl_scsi_load_unload_cycles", "Number of times the disk has parked and unparked its heads", []string{"device"}, nil)
	metricSCSISASPhyInfo                  = prometheus.NewDesc("smartctl_scsi_sas_phy_info", "Always 1. A phy on one of the disk's SAS ports, its address and what is on the other end of its link", []string{"device", "port", "phy", "sas_address", "attached_sas_address", "attached_device_type"}, nil)
	metricSCSISASPhyLinkRateBitsPerSecond = prometheus.NewDesc("smartctl_scsi_sas_phy_link_rate_bits_per_second", "Speed the phy's link came up at, in bits per second: 1.5, 3, 6, 12 or 22.5 Gbps, or 0 with no link", []string{"device", "port", "phy"}, nil)
	metricSCSISASPhyErrors                = prometheus.NewDesc("smartctl_scsi_sas_phy_errors_total", "Errors the disk has counted on the phy's link since it powered on", []string{"device", "port", "phy", "error"}, nil)

	// More of what a SAS disk keeps about itself: how much work it has done, what it is rated for, the rest of its error counters, its background
	// media scans and how long its long self-test takes. Each is left off for a disk that does not report it.
	metricSCSIReadCommands                     = prometheus.NewDesc("smartctl_scsi_read_commands", "Number of read commands the disk has completed", []string{"device"}, nil)
	metricSCSIWriteCommands                    = prometheus.NewDesc("smartctl_scsi_write_commands", "Number of write commands the disk has completed", []string{"device"}, nil)
	metricSCSIRatedStartStopCycles             = prometheus.NewDesc("smartctl_scsi_rated_start_stop_cycles", "Number of start/stop cycles the disk is rated for over its life", []string{"device"}, nil)
	metricSCSIRatedLoadUnloadCycles            = prometheus.NewDesc("smartctl_scsi_rated_load_unload_cycles", "Number of head parks the disk is rated for over its life", []string{"device"}, nil)
	metricReadTotalErrorsCorrected             = prometheus.NewDesc("smartctl_read_total_errors_corrected", "Read Total Errors Corrected", []string{"device"}, nil)
	metricReadCorrectionAlgorithmInvocations   = prometheus.NewDesc("smartctl_read_correction_algorithm_invocations", "Read Correction Algorithm Invocations", []string{"device"}, nil)
	metricWriteTotalErrorsCorrected            = prometheus.NewDesc("smartctl_write_total_errors_corrected", "Write Total Errors Corrected", []string{"device"}, nil)
	metricWriteCorrectionAlgorithmInvocations  = prometheus.NewDesc("smartctl_write_correction_algorithm_invocations", "Write Correction Algorithm Invocations", []string{"device"}, nil)
	metricVerifyTotalErrorsCorrected           = prometheus.NewDesc("smartctl_verify_total_errors_corrected", "Verify Total Errors Corrected", []string{"device"}, nil)
	metricVerifyCorrectionAlgorithmInvocations = prometheus.NewDesc("smartctl_verify_correction_algorithm_invocations", "Verify Correction Algorithm Invocations", []string{"device"}, nil)
	metricSCSIBackgroundScans                  = prometheus.NewDesc("smartctl_scsi_background_scans_total", "Number of background scans the disk has run on its own", []string{"device"}, nil)
	metricSCSIBackgroundMediumScans            = prometheus.NewDesc("smartctl_scsi_background_medium_scans_total", "Number of background medium scans the disk has run on its own", []string{"device"}, nil)
	metricSCSIBackgroundScanProgressRatio      = prometheus.NewDesc("smartctl_scsi_background_scan_progress_ratio", "How far the current background scan has got, from 0 to 1", []string{"device"}, nil)
	metricSCSIBackgroundScanStatus             = prometheus.NewDesc("smartctl_scsi_background_scan_status", "The disk's background scan status code: 0 none running, 1 running, 8 waiting for the next one, others halted", []string{"device"}, nil)
	metricSCSIExtendedSelfTestSeconds          = prometheus.NewDesc("smartctl_scsi_extended_self_test_seconds", "How long the disk says its long self-test takes", []string{"device"}, nil)

	metricSCSIUsedEnduranceIndicator = prometheus.NewDesc(
		"smartctl_scsi_percentage_used_endurance_indicator",
		"Device SCSI percentage used endurance indicator",
		[]string{
			"device",
		},
		nil,
	)
	metricReadErrorsCorrectedByRereadsRewrites = prometheus.NewDesc(
		"smartctl_read_errors_corrected_by_rereads_rewrites",
		"Read Errors Corrected by ReReads/ReWrites",
		[]string{
			"device",
		},
		nil,
	)
	metricReadErrorsCorrectedByEccFast = prometheus.NewDesc(
		"smartctl_read_errors_corrected_by_eccfast",
		"Read Errors Corrected by ECC Fast",
		[]string{
			"device",
		},
		nil,
	)
	metricReadErrorsCorrectedByEccDelayed = prometheus.NewDesc(
		"smartctl_read_errors_corrected_by_eccdelayed",
		"Read Errors Corrected by ECC Delayed",
		[]string{
			"device",
		},
		nil,
	)
	metricReadTotalUncorrectedErrors = prometheus.NewDesc(
		"smartctl_read_total_uncorrected_errors",
		"Read Total Uncorrected Errors",
		[]string{
			"device",
		},
		nil,
	)
	metricWriteErrorsCorrectedByRereadsRewrites = prometheus.NewDesc(
		"smartctl_write_errors_corrected_by_rereads_rewrites",
		"Write Errors Corrected by ReReads/ReWrites",
		[]string{
			"device",
		},
		nil,
	)
	metricWriteErrorsCorrectedByEccFast = prometheus.NewDesc(
		"smartctl_write_errors_corrected_by_eccfast",
		"Write Errors Corrected by ECC Fast",
		[]string{
			"device",
		},
		nil,
	)
	metricWriteErrorsCorrectedByEccDelayed = prometheus.NewDesc(
		"smartctl_write_errors_corrected_by_eccdelayed",
		"Write Errors Corrected by ECC Delayed",
		[]string{
			"device",
		},
		nil,
	)
	metricWriteTotalUncorrectedErrors = prometheus.NewDesc(
		"smartctl_write_total_uncorrected_errors",
		"Write Total Uncorrected Errors",
		[]string{
			"device",
		},
		nil,
	)
	metricVerifyErrorsCorrectedByRereadsRewrites = prometheus.NewDesc(
		"smartctl_verify_errors_corrected_by_rereads_rewrites",
		"Verify Errors Corrected by ReReads/ReWrites",
		[]string{
			"device",
		},
		nil,
	)
	metricVerifyErrorsCorrectedByEccFast = prometheus.NewDesc(
		"smartctl_verify_errors_corrected_by_eccfast",
		"Verify Errors Corrected by ECC Fast",
		[]string{
			"device",
		},
		nil,
	)
	metricVerifyErrorsCorrectedByEccDelayed = prometheus.NewDesc(
		"smartctl_verify_errors_corrected_by_eccdelayed",
		"Verify Errors Corrected by ECC Delayed",
		[]string{
			"device",
		},
		nil,
	)
	metricVerifyTotalUncorrectedErrors = prometheus.NewDesc(
		"smartctl_verify_total_uncorrected_errors",
		"Verify Total Uncorrected Errors",
		[]string{
			"device",
		},
		nil,
	)
	metricDeviceLastSelfTest = prometheus.NewDesc(
		"smartctl_device_last_self_test",
		"Device last SMART self test status",
		[]string{
			"device",
			"type",
			"lifetime_hours",
		},
		nil,
	)
	metricDeviceLastSelfTestInfo = prometheus.NewDesc(
		"smartctl_device_last_self_test_info",
		"Device last SMART self test info",
		[]string{
			"device",
			"type",
			"lifetime_hours",
			"status",
			"description",
		},
		nil,
	)
)
