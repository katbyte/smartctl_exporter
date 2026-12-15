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
	metricDeviceWarningTemperature = prometheus.NewDesc(
		"smartctl_device_warning_temperature_seconds_total",
		"Cumulative time the device composite temperature has been at or above its warning threshold, as reported by the device in whole minutes",
		[]string{
			"device",
		},
		nil,
	)
	metricDeviceCriticalTemperature = prometheus.NewDesc(
		"smartctl_device_critical_temperature_seconds_total",
		"Cumulative time the device composite temperature has been at or above its critical threshold, as reported by the device in whole minutes",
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
	metricDeviceAsleep = prometheus.NewDesc(
		"smartctl_device_asleep",
		"1 while the disk is spun down and smartctl leaves it alone, 0 once it gives readings again. The other readings of a sleeping disk are its last ones from before it slept",
		[]string{
			"device",
		},
		nil,
	)
	metricDeviceSataPhyEvents = prometheus.NewDesc(
		"smartctl_device_sata_phy_events_total",
		"SATA Phy Event Counters of an ATA device, by counter id, read with --smartctl.sata-phy-log. A device counter stops at its maximum value instead of wrapping around.",
		[]string{
			"device",
			"id",
			"event",
		},
		nil,
	)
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

	// How often a SATA disk has run outside its temperature limits. Each is left off for a disk that does not report it.
	metricDeviceTemperatureOverLimitCount  = prometheus.NewDesc("smartctl_device_temperature_over_limit_count", "Number of times the disk has gone above its maximum operating temperature", []string{"device"}, nil)
	metricDeviceTemperatureUnderLimitCount = prometheus.NewDesc("smartctl_device_temperature_under_limit_count", "Number of times the disk has gone below its minimum operating temperature", []string{"device"}, nil)
	metricSCSIGrownDefectList              = prometheus.NewDesc(
		"smartctl_scsi_grown_defect_list",
		"Device SCSI grown defect list counter",
		[]string{
			"device",
		},
		nil,
	)

	// How many times a SAS disk has parked its heads, one of the counts a disk is rated for.
	metricSCSILoadUnloadCycles = prometheus.NewDesc("smartctl_scsi_load_unload_cycles", "Number of times the disk has parked and unparked its heads", []string{"device"}, nil)

	// More of what a SAS disk keeps about itself: how much work it has done, what it is rated for, the rest of its error counters and how long
	// its long self-test takes. Each is left off for a disk that does not report it.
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
	metricSCSIExtendedSelfTestSeconds          = prometheus.NewDesc("smartctl_scsi_extended_self_test_seconds", "How long the disk says its long self-test takes", []string{"device"}, nil)

	metricSCSIUsedEnduranceIndicator = prometheus.NewDesc(
		"smartctl_scsi_percentage_used_endurance_indicator",
		"Device SCSI percentage used endurance indicator",
		[]string{
			"device",
		},
		nil,
	)
	metricSCSISasPhyInvalidDwords = prometheus.NewDesc(
		"smartctl_scsi_sas_phy_invalid_dwords_total",
		"Number of invalid dwords received by the drive-side SAS phy",
		[]string{
			"device",
			"port",
			"phy",
		},
		nil,
	)
	metricSCSISasPhyRunningDisparityErrors = prometheus.NewDesc(
		"smartctl_scsi_sas_phy_running_disparity_errors_total",
		"Number of running disparity errors seen by the drive-side SAS phy",
		[]string{
			"device",
			"port",
			"phy",
		},
		nil,
	)
	metricSCSISasPhyLossOfDwordSync = prometheus.NewDesc(
		"smartctl_scsi_sas_phy_loss_of_dword_sync_total",
		"Number of times the drive-side SAS phy lost dword synchronization",
		[]string{
			"device",
			"port",
			"phy",
		},
		nil,
	)
	metricSCSISasPhyResetProblems = prometheus.NewDesc(
		"smartctl_scsi_sas_phy_reset_problems_total",
		"Number of phy reset problems of the drive-side SAS phy",
		[]string{
			"device",
			"port",
			"phy",
		},
		nil,
	)

	// The disk's own end of each SAS link: its address, what is attached and the speed the link came up at. sas-exporter and the like see the
	// other end, so the two together tell a bad disk port from a bad slot or cable.
	metricSCSISasPhyInfo                  = prometheus.NewDesc("smartctl_scsi_sas_phy_info", "Always 1. A phy on one of the disk's SAS ports, its address and what is on the other end of its link", []string{"device", "port", "phy", "sas_address", "attached_sas_address", "attached_device_type"}, nil)
	metricSCSISasPhyLinkRateBitsPerSecond = prometheus.NewDesc("smartctl_scsi_sas_phy_link_rate_bits_per_second", "Speed the phy's link came up at, in bits per second: 1.5, 3, 6, 12 or 22.5 Gbps, or 0 with no link", []string{"device", "port", "phy"}, nil)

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
	metricSCSIBackgroundScanStatus = prometheus.NewDesc(
		"smartctl_scsi_background_scan_status",
		"SCSI background medium scan status code, as decoded by smartctl -l background (SBC-3 background scan status log parameter)",
		[]string{
			"device",
		},
		nil,
	)
	metricSCSIBackgroundScansTotal = prometheus.NewDesc(
		"smartctl_scsi_background_scans_total",
		"Number of SCSI background scans performed (a 16-bit device counter)",
		[]string{
			"device",
		},
		nil,
	)
	metricSCSIBackgroundScanResults = prometheus.NewDesc(
		"smartctl_scsi_background_scan_results",
		"Number of entries currently held in the SCSI background scan results log, by sense key, additional sense code (asc), qualifier (ascq), and reassign status. smartctl reads at most about 670 of the up to 2048 entries a device can hold",
		[]string{
			"device",
			"sense_key",
			"asc",
			"ascq",
			"reassign_status",
		},
		nil,
	)
	metricSCSIBackgroundScanLatestResultPowerOnSeconds = prometheus.NewDesc(
		"smartctl_scsi_background_scan_latest_result_power_on_seconds",
		"Accumulated power-on time when the most recent SCSI background scan result with this sense key and reassign status was logged, among the entries smartctl reads",
		[]string{
			"device",
			"sense_key",
			"reassign_status",
		},
		nil,
	)

	// More from the same log: the medium scans a SAS disk has run and how far the current scan has got.
	metricSCSIBackgroundMediumScansTotal  = prometheus.NewDesc("smartctl_scsi_background_medium_scans_total", "Number of SCSI background medium scans performed", []string{"device"}, nil)
	metricSCSIBackgroundScanProgressRatio = prometheus.NewDesc("smartctl_scsi_background_scan_progress_ratio", "How far the current SCSI background scan has got, from 0 to 1", []string{"device"}, nil)
)
