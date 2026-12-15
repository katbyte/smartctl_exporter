// Copyright The Prometheus Authors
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
	"os"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestMineSCSIBackgroundScanProgress(t *testing.T) {
	mediumHelp := "# HELP smartctl_scsi_background_medium_scans_total Number of SCSI background medium scans performed\n# TYPE smartctl_scsi_background_medium_scans_total counter\n"
	progressHelp := "# HELP smartctl_scsi_background_scan_progress_ratio How far the current SCSI background scan has got, from 0 to 1\n# TYPE smartctl_scsi_background_scan_progress_ratio gauge\n"

	saved, err := os.ReadFile("testdata/scsi-null-SEAGATE_ST8000NM014A-sdj.json")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		json     string
		expected string
	}{
		{"saved disk between scans", string(saved), mediumHelp + "smartctl_scsi_background_medium_scans_total{device=\"sdj\"} 35\n" + progressHelp + "smartctl_scsi_background_scan_progress_ratio{device=\"sdj\"} 0\n"},
		{"made-up disk part way through a scan", `{"scsi_background_scan": {"status": {"value": 1, "number_medium_scans_performed": 7, "scan_progress": "12.50%"}}}`, mediumHelp + "smartctl_scsi_background_medium_scans_total{device=\"sdj\"} 7\n" + progressHelp + "smartctl_scsi_background_scan_progress_ratio{device=\"sdj\"} 0.125\n"},
		// Progress that is not a number is left off rather than shown as 0.
		{"progress smartctl could not give", `{"scsi_background_scan": {"status": {"value": 0, "number_medium_scans_performed": 7, "scan_progress": "unknown"}}}`, mediumHelp + "smartctl_scsi_background_medium_scans_total{device=\"sdj\"} 7\n"},
		{"no background scan log", `{"scsi_grown_defect_list": 0}`, ""},
	}

	descs := []*prometheus.Desc{metricSCSIBackgroundMediumScansTotal, metricSCSIBackgroundScanProgressRatio}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := minerCollector{json: tt.json, descs: descs, mine: (*SMARTctl).mineSCSIBackgroundScanProgress}
			if err := testutil.CollectAndCompare(c, strings.NewReader(tt.expected)); err != nil {
				t.Error(err)
			}
			if n := testutil.CollectAndCount(c); n != strings.Count(tt.expected, "{device=") {
				t.Errorf("got %d readings, want %d", n, strings.Count(tt.expected, "{device="))
			}
		})
	}
}

func TestDescribeIncludesSCSIBackgroundScanProgress(t *testing.T) {
	ch := make(chan *prometheus.Desc)
	go func() {
		(&SMARTctlManagerCollector{}).Describe(ch)
		close(ch)
	}()

	described := make(map[*prometheus.Desc]bool)
	for d := range ch {
		described[d] = true
	}
	for _, d := range []*prometheus.Desc{metricSCSIBackgroundMediumScansTotal, metricSCSIBackgroundScanProgressRatio} {
		if !described[d] {
			t.Errorf("Describe() does not send %v", d)
		}
	}
}
