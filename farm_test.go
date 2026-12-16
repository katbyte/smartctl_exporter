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
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// A Seagate's answer with a FARM log of two heads, written by hand from the names smartctl 7.5 gives each figure.
const farmAnswer = `{
	"json_format_version": [1, 0],
	"smartctl": {"version": [7, 5], "exit_status": 0},
	"device": {"name": "/dev/farm", "type": "sat", "protocol": "ATA"},
	"model_name": "ST20000DM001-3Y3103",
	"seagate_farm_log": {
		"page_1_drive_information": {"number_of_heads": 2, "poh": 100, "head_flight_hours": 90, "head_load_events": 12, "power_cycle_count": 7},
		"page_2_workload_statistics": {"total_read_commands": 1000, "total_write_commands": 2000, "logical_sectors_read": 30000, "logical_sectors_written": 40000},
		"page_3_error_statistics": {
			"number_of_unrecoverable_read_errors": 1, "number_of_unrecoverable_write_errors": 2, "number_of_reallocated_sectors": 3,
			"number_of_reallocated_candidate_sectors": 4, "total_crc_errors": 5, "command_time_out_count_total": 6,
			"cum_lifetime_unrecoverable_by_head_0": {"cum_lifetime_unrecoverable_read_repeating": 0, "cum_lifetime_unrecoverable_read_unique": 0},
			"cum_lifetime_unrecoverable_by_head_1": {"cum_lifetime_unrecoverable_read_repeating": 8, "cum_lifetime_unrecoverable_read_unique": 9}
		},
		"page_4_environment_statistics": {
			"current_12v_in_mv": 12100, "minimum_12v_in_mv": 11900, "maximum_12v_in_mv": 12300,
			"current_5v_in_mv": 5050, "minimum_5v_in_mv": 4950, "maximum_5v_in_mv": 5150
		},
		"page_5_reliability_statistics": {
			"high_priority_unload_events": 11, "helium_presure_trip": 0,
			"dvga_skip_write_detect_by_head_0": 0, "dvga_skip_write_detect_by_head_1": 21,
			"rvga_skip_write_detect_by_head_0": 0, "rvga_skip_write_detect_by_head_1": 22,
			"fvga_skip_write_detect_by_head_0": 0, "fvga_skip_write_detect_by_head_1": 23,
			"skip_write_detect_threshold_exceeded_by_head_0": 0, "skip_write_detect_threshold_exceeded_by_head_1": 24,
			"mr_head_resistance_from_head_0": 500, "mr_head_resistance_from_head_1": 620,
			"number_of_reallocated_sectors_by_head_0": 0, "number_of_reallocated_sectors_by_head_1": 3,
			"number_of_reallocation_candidate_sectors_by_head_0": 0, "number_of_reallocation_candidate_sectors_by_head_1": 4
		},
		"supported": true
	}
}`

// farmReadings serves one answer the way the exporter does, with the strict check on, and returns its FARM readings keyed by name and labels.
// A reading left out of Describe fails that check.
func farmReadings(t *testing.T, answer string) map[string]float64 {
	t.Helper()
	device := Device{Name: "/dev/farm", Type: "sat", Label: "farm"}
	jsonCache.Store(device, JSONCache{JSON: parseJSON(answer), LastCollect: time.Now().Add(time.Hour)})
	t.Cleanup(func() { jsonCache.Delete(device) })

	registry := prometheus.NewPedanticRegistry()
	registry.MustRegister(&SMARTctlManagerCollector{Devices: []Device{device}, logger: slog.New(slog.DiscardHandler)})

	families, err := registry.Gather()
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]float64{}
	for _, family := range families {
		name, isFarm := strings.CutPrefix(family.GetName(), "smartctl_device_farm_")
		if !isFarm {
			continue
		}

		for _, metric := range family.GetMetric() {
			var labels []string
			for _, label := range metric.GetLabel() {
				if label.GetName() != "device" {
					labels = append(labels, label.GetValue())
				}
			}
			got[name+"{"+strings.Join(labels, "/")+"}"] = metric.GetCounter().GetValue() + metric.GetGauge().GetValue()
		}
	}

	return got
}

func TestMineFarmLog(t *testing.T) {
	want := map[string]float64{
		"power_on_seconds{}":                                          360000,
		"head_flight_seconds{}":                                       324000,
		"head_load_events_total{}":                                    12,
		"power_cycle_count{}":                                         7,
		"workload_read_commands_total{}":                              1000,
		"workload_write_commands_total{}":                             2000,
		"workload_logical_sectors_read_total{}":                       30000,
		"workload_logical_sectors_written_total{}":                    40000,
		"error_unrecoverable_read_total{}":                            1,
		"error_unrecoverable_write_total{}":                           2,
		"error_reallocated_sectors{}":                                 3,
		"error_reallocated_candidate_sectors{}":                       4,
		"error_crc_errors_total{}":                                    5,
		"error_command_timeouts_total{}":                              6,
		"environment_12v_millivolts{current}":                         12100,
		"environment_12v_millivolts{minimum}":                         11900,
		"environment_12v_millivolts{maximum}":                         12300,
		"environment_5v_millivolts{current}":                          5050,
		"environment_5v_millivolts{minimum}":                          4950,
		"environment_5v_millivolts{maximum}":                          5150,
		"reliability_high_priority_unload_events{}":                   11,
		"reliability_helium_pressure_trip{}":                          0,
		"error_unrecoverable_by_head{read_repeating/0}":               0,
		"error_unrecoverable_by_head{read_unique/0}":                  0,
		"error_unrecoverable_by_head{read_repeating/1}":               8,
		"error_unrecoverable_by_head{read_unique/1}":                  9,
		"reliability_reallocated_sectors_by_head{0}":                  0,
		"reliability_reallocated_sectors_by_head{1}":                  3,
		"reliability_reallocation_candidates_by_head{0}":              0,
		"reliability_reallocation_candidates_by_head{1}":              4,
		"reliability_skip_write_detect_by_head{dvga/0}":               0,
		"reliability_skip_write_detect_by_head{rvga/0}":               0,
		"reliability_skip_write_detect_by_head{fvga/0}":               0,
		"reliability_skip_write_detect_by_head{threshold_exceeded/0}": 0,
		"reliability_skip_write_detect_by_head{dvga/1}":               21,
		"reliability_skip_write_detect_by_head{rvga/1}":               22,
		"reliability_skip_write_detect_by_head{fvga/1}":               23,
		"reliability_skip_write_detect_by_head{threshold_exceeded/1}": 24,
		"reliability_mr_head_resistance_by_head{0}":                   500,
		"reliability_mr_head_resistance_by_head{1}":                   620,
	}
	if got := farmReadings(t, farmAnswer); !maps.Equal(got, want) {
		t.Errorf("FARM readings:\n got %v\nwant %v", got, want)
	}

	// A disk that was asked and has no FARM log gives none of them.
	if got := farmReadings(t, `{"json_format_version": [1, 0], "smartctl": {"version": [7, 5], "exit_status": 0}, "device": {"protocol": "ATA"}, "model_name": "ST1000DM003-1CH162", "seagate_farm_log": {"supported": false}}`); len(got) != 0 {
		t.Errorf("a disk with no FARM log must give no FARM readings, got %v", got)
	}
}

// askedForFarm reads a disk once with a smartctl that gives the answer and keeps what it was asked, and returns whether that included the FARM log.
func askedForFarm(t *testing.T, device Device, answer string) bool {
	t.Helper()
	asked := filepath.Join(t.TempDir(), "asked")
	fakeSmartctl(t, `echo "$@" > `+asked+`; echo '`+answer+`'`, time.Minute)
	readOnce(device)

	args, err := os.ReadFile(asked)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Contains(string(args), "--log=farm")
}

func TestReadSMARTctlAsksSeagatesForFarm(t *testing.T) {
	seagate := `{"smartctl":{"exit_status":0},"device":{"protocol":"ATA"},"model_name":"ST20000DM001-3Y3103"}`
	byFamily := `{"smartctl":{"exit_status":0},"device":{"protocol":"ATA"},"model_family":"Seagate Exos X16","model_name":"Odd name"}`
	other := `{"smartctl":{"exit_status":0},"device":{"protocol":"ATA"},"model_family":"Western Digital Gold","model_name":"WDC WD181KRYZ-01AGBB0"}`
	sas := `{"smartctl":{"exit_status":0},"device":{"protocol":"SCSI"},"scsi_vendor":"SEAGATE","model_name":"ST16000NM002G"}`

	tests := []struct {
		name   string
		flag   bool
		answer string
		want   bool
	}{
		{"a Seagate by its model name", true, seagate, true},
		{"a Seagate by its family", true, byFamily, true},
		{"another make", true, other, false},
		{"a SAS Seagate", true, sas, false},
		{"a Seagate with the flag off", false, seagate, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			old := *smartctlFarmLog
			*smartctlFarmLog = test.flag
			t.Cleanup(func() { *smartctlFarmLog = old })

			device := Device{Name: "/dev/asked", Type: "sat", Label: "asked"}
			t.Cleanup(func() { jsonCache.Delete(device) })

			if askedForFarm(t, device, test.answer) {
				t.Error("a disk's first read must not ask for FARM, since what it is is not yet known")
			}
			if got := askedForFarm(t, device, test.answer); got != test.want {
				t.Errorf("second read asked for FARM = %v, want %v", got, test.want)
			}
		})
	}
}

// A FARM log that is not there or not readable is an error to smartctl. The disk must keep the rest of its answer.
func TestReadSMARTctlKeepsDiskWhenFarmFails(t *testing.T) {
	for _, message := range []string{"FARM log header is invalid (log signature=0)", "Read FARM Log page 0 failed"} {
		device := Device{Name: "/dev/nofarm", Type: "sat", Label: "nofarm"}
		fakeSmartctl(t, `echo '{"smartctl":{"exit_status":0,"messages":[{"string":"`+message+`","severity":"error"}]},"seagate_farm_log":{"supported":false}}'`, time.Minute)
		readOnce(device)

		if ok, _ := scrapeOk(device); !ok {
			t.Errorf("a disk whose FARM read says %q must keep the rest of its answer", message)
		}
		jsonCache.Delete(device)
	}
}
