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
	"regexp"
	"strconv"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
)

// A Seagate's model name, by the rule smartctl itself goes by.
var seagateModel = regexp.MustCompile(`^ST[0-9]{3,5}[A-Z]{2}[A-Z0-9]{3,5}(-.*)?$`)

// wantsFarmLog is whether to ask a disk for its FARM log: only with --smartctl.farm-log, and only a SATA disk whose last answer shows a Seagate, so a
// disk's first read never asks. smartctl is told to press on past what a disk lacks, so asked on any other disk it reads whatever log sits in FARM's
// place, and calls it an error.
func wantsFarmLog(device Device) bool {
	if !*smartctlFarmLog {
		return false
	}

	last, found := jsonCache.Load(device)
	if !found {
		return false
	}

	json := last.(JSONCache).JSON
	if json.Get("device.protocol").String() != "ATA" {
		return false
	}

	return strings.HasPrefix(json.Get("model_family").String(), "Seagate") || seagateModel.MatchString(json.Get("model_name").String())
}

// farmFigure is one figure of the FARM log: where smartctl puts it, the reading it is sent as, what one of it is worth, and any labels after the
// device and head. A path with %d in it is a figure each head has.
type farmFigure struct {
	path   string
	desc   *prometheus.Desc
	kind   prometheus.ValueType
	scale  float64
	labels []string
}

var farmFigures = []farmFigure{
	{"page_1_drive_information.poh", metricDeviceFarmPowerOnSeconds, prometheus.CounterValue, 3600, nil},
	{"page_1_drive_information.head_flight_hours", metricDeviceFarmHeadFlightSeconds, prometheus.CounterValue, 3600, nil},
	{"page_1_drive_information.head_load_events", metricDeviceFarmHeadLoadEvents, prometheus.CounterValue, 1, nil},
	{"page_1_drive_information.power_cycle_count", metricDeviceFarmPowerCycleCount, prometheus.CounterValue, 1, nil},
	{"page_2_workload_statistics.total_read_commands", metricDeviceFarmWorkloadReadCommands, prometheus.CounterValue, 1, nil},
	{"page_2_workload_statistics.total_write_commands", metricDeviceFarmWorkloadWriteCommands, prometheus.CounterValue, 1, nil},
	{"page_2_workload_statistics.logical_sectors_read", metricDeviceFarmWorkloadLogicalSectorsRead, prometheus.CounterValue, 1, nil},
	{"page_2_workload_statistics.logical_sectors_written", metricDeviceFarmWorkloadLogicalSectorsWritten, prometheus.CounterValue, 1, nil},
	{"page_3_error_statistics.number_of_unrecoverable_read_errors", metricDeviceFarmErrorUnrecoverableRead, prometheus.CounterValue, 1, nil},
	{"page_3_error_statistics.number_of_unrecoverable_write_errors", metricDeviceFarmErrorUnrecoverableWrite, prometheus.CounterValue, 1, nil},
	{"page_3_error_statistics.number_of_reallocated_sectors", metricDeviceFarmErrorReallocatedSectors, prometheus.GaugeValue, 1, nil},
	{"page_3_error_statistics.number_of_reallocated_candidate_sectors", metricDeviceFarmErrorReallocatedCandidates, prometheus.GaugeValue, 1, nil},
	{"page_3_error_statistics.total_crc_errors", metricDeviceFarmErrorCRCErrors, prometheus.CounterValue, 1, nil},
	{"page_3_error_statistics.command_time_out_count_total", metricDeviceFarmErrorCommandTimeouts, prometheus.CounterValue, 1, nil},
	{"page_4_environment_statistics.current_12v_in_mv", metricDeviceFarmEnvironment12V, prometheus.GaugeValue, 1, []string{"current"}},
	{"page_4_environment_statistics.minimum_12v_in_mv", metricDeviceFarmEnvironment12V, prometheus.GaugeValue, 1, []string{"minimum"}},
	{"page_4_environment_statistics.maximum_12v_in_mv", metricDeviceFarmEnvironment12V, prometheus.GaugeValue, 1, []string{"maximum"}},
	{"page_4_environment_statistics.current_5v_in_mv", metricDeviceFarmEnvironment5V, prometheus.GaugeValue, 1, []string{"current"}},
	{"page_4_environment_statistics.minimum_5v_in_mv", metricDeviceFarmEnvironment5V, prometheus.GaugeValue, 1, []string{"minimum"}},
	{"page_4_environment_statistics.maximum_5v_in_mv", metricDeviceFarmEnvironment5V, prometheus.GaugeValue, 1, []string{"maximum"}},
	{"page_5_reliability_statistics.high_priority_unload_events", metricDeviceFarmReliabilityHighPriorityUnloads, prometheus.CounterValue, 1, nil},
	{"page_5_reliability_statistics.helium_presure_trip", metricDeviceFarmReliabilityHeliumPressureTrip, prometheus.GaugeValue, 1, nil},
	{"page_3_error_statistics.cum_lifetime_unrecoverable_by_head_%d.cum_lifetime_unrecoverable_read_repeating", metricDeviceFarmErrorUnrecoverableByHead, prometheus.CounterValue, 1, []string{"read_repeating"}},
	{"page_3_error_statistics.cum_lifetime_unrecoverable_by_head_%d.cum_lifetime_unrecoverable_read_unique", metricDeviceFarmErrorUnrecoverableByHead, prometheus.CounterValue, 1, []string{"read_unique"}},
	{"page_5_reliability_statistics.number_of_reallocated_sectors_by_head_%d", metricDeviceFarmReliabilityReallocatedByHead, prometheus.GaugeValue, 1, nil},
	{"page_5_reliability_statistics.number_of_reallocation_candidate_sectors_by_head_%d", metricDeviceFarmReliabilityCandidatesByHead, prometheus.GaugeValue, 1, nil},
	{"page_5_reliability_statistics.dvga_skip_write_detect_by_head_%d", metricDeviceFarmReliabilitySkipWriteByHead, prometheus.GaugeValue, 1, []string{"dvga"}},
	{"page_5_reliability_statistics.rvga_skip_write_detect_by_head_%d", metricDeviceFarmReliabilitySkipWriteByHead, prometheus.GaugeValue, 1, []string{"rvga"}},
	{"page_5_reliability_statistics.fvga_skip_write_detect_by_head_%d", metricDeviceFarmReliabilitySkipWriteByHead, prometheus.GaugeValue, 1, []string{"fvga"}},
	{"page_5_reliability_statistics.skip_write_detect_threshold_exceeded_by_head_%d", metricDeviceFarmReliabilitySkipWriteByHead, prometheus.GaugeValue, 1, []string{"threshold_exceeded"}},
	{"page_5_reliability_statistics.mr_head_resistance_from_head_%d", metricDeviceFarmReliabilityMRHeadResistanceHead, prometheus.GaugeValue, 1, nil},
}

// mineFarmLog sends the figures of a Seagate SATA disk's FARM log. smartctl only has them when asked for the farm log, and a disk with no such log has
// none. A SAS Seagate lays its log out differently and is not read.
func (smart *SMARTctl) mineFarmLog() {
	farm := smart.json.Get("seagate_farm_log")

	// smartctl has room for 24 heads, so a larger count is not a real one.
	heads := min(farm.Get("page_1_drive_information.number_of_heads").Int(), 24)

	for _, figure := range farmFigures {
		if !strings.Contains(figure.path, "%d") {
			if value := farm.Get(figure.path); value.Exists() {
				smart.ch <- prometheus.MustNewConstMetric(figure.desc, figure.kind, value.Float()*figure.scale, append([]string{smart.device.device}, figure.labels...)...)
			}
			continue
		}

		for head := range heads {
			if value := farm.Get(fmt.Sprintf(figure.path, head)); value.Exists() {
				smart.ch <- prometheus.MustNewConstMetric(figure.desc, figure.kind, value.Float()*figure.scale, append([]string{smart.device.device, strconv.FormatInt(head, 10)}, figure.labels...)...)
			}
		}
	}
}
