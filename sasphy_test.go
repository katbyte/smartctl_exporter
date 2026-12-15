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
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

const sasPhyMetricPrefix = "smartctl_scsi_sas_phy_"

// sasPhyCollector runs the real SMARTctl.Collect() for the given JSON and
// forwards only the SAS phy metrics. Describe() is the real one, so a
// pedantic registry also checks that every descriptor is registered.
type sasPhyCollector struct {
	json string
}

func (c sasPhyCollector) Describe(ch chan<- *prometheus.Desc) {
	(&SMARTctlManagerCollector{}).Describe(ch)
}

func (c sasPhyCollector) Collect(ch chan<- prometheus.Metric) {
	inner := make(chan prometheus.Metric, 1024)
	smart := NewSMARTctl(slog.New(slog.DiscardHandler), parseJSON(c.json), inner,
		Device{Name: "/dev/sdj", Type: "auto", Label: "sdj"})
	smart.Collect()
	close(inner)
	for m := range inner {
		if strings.Contains(m.Desc().String(), sasPhyMetricPrefix) {
			ch <- m
		}
	}
}

// sasPhyJSON builds a minimal smartctl document with the given device type.
func sasPhyJSON(deviceType, ports string) string {
	return `{"device": {"type": "` + deviceType + `", "protocol": "SCSI"}, "scsi_model_name": "TEST", ` + ports + `}`
}

const sasPhyMultiPhyPorts = `
"scsi_sas_port_0": {
	"relative_target_port_id": 1,
	"phy_0": {"identifier": 0, "invalid_dword_count": 1, "running_disparity_error_count": 2,
		"loss_of_dword_synchronization_count": 3, "phy_reset_problem_count": 4},
	"phy_1": {"identifier": 1, "invalid_dword_count": 11, "running_disparity_error_count": 12,
		"loss_of_dword_synchronization_count": 13, "phy_reset_problem_count": 14}
},
"scsi_sas_port_1": {
	"relative_target_port_id": 2,
	"phy_0": {"identifier": 0, "invalid_dword_count": 21, "running_disparity_error_count": 22,
		"loss_of_dword_synchronization_count": 23, "phy_reset_problem_count": 24}
}`

func TestSCSISasPhyMultiPhy(t *testing.T) {
	expected := `
# HELP smartctl_scsi_sas_phy_invalid_dwords_total Number of invalid dwords received by the drive-side SAS phy
# TYPE smartctl_scsi_sas_phy_invalid_dwords_total counter
smartctl_scsi_sas_phy_invalid_dwords_total{device="sdj",phy="0",port="1"} 1
smartctl_scsi_sas_phy_invalid_dwords_total{device="sdj",phy="1",port="1"} 11
smartctl_scsi_sas_phy_invalid_dwords_total{device="sdj",phy="0",port="2"} 21
# HELP smartctl_scsi_sas_phy_running_disparity_errors_total Number of running disparity errors seen by the drive-side SAS phy
# TYPE smartctl_scsi_sas_phy_running_disparity_errors_total counter
smartctl_scsi_sas_phy_running_disparity_errors_total{device="sdj",phy="0",port="1"} 2
smartctl_scsi_sas_phy_running_disparity_errors_total{device="sdj",phy="1",port="1"} 12
smartctl_scsi_sas_phy_running_disparity_errors_total{device="sdj",phy="0",port="2"} 22
# HELP smartctl_scsi_sas_phy_loss_of_dword_sync_total Number of times the drive-side SAS phy lost dword synchronization
# TYPE smartctl_scsi_sas_phy_loss_of_dword_sync_total counter
smartctl_scsi_sas_phy_loss_of_dword_sync_total{device="sdj",phy="0",port="1"} 3
smartctl_scsi_sas_phy_loss_of_dword_sync_total{device="sdj",phy="1",port="1"} 13
smartctl_scsi_sas_phy_loss_of_dword_sync_total{device="sdj",phy="0",port="2"} 23
# HELP smartctl_scsi_sas_phy_reset_problems_total Number of phy reset problems of the drive-side SAS phy
# TYPE smartctl_scsi_sas_phy_reset_problems_total counter
smartctl_scsi_sas_phy_reset_problems_total{device="sdj",phy="0",port="1"} 4
smartctl_scsi_sas_phy_reset_problems_total{device="sdj",phy="1",port="1"} 14
smartctl_scsi_sas_phy_reset_problems_total{device="sdj",phy="0",port="2"} 24
`
	c := sasPhyCollector{json: sasPhyJSON("scsi", sasPhyMultiPhyPorts)}
	if err := testutil.CollectAndCompare(c, strings.NewReader(expected)); err != nil {
		t.Error(err)
	}
}

func TestSCSISasPhyDuplicatePortPhySkipped(t *testing.T) {
	// A repeated (port, phy) pair must not produce duplicate series, which
	// would make the whole scrape fail. The first occurrence wins.
	ports := `
"scsi_sas_port_0": {"relative_target_port_id": 1,
	"phy_0": {"identifier": 0, "invalid_dword_count": 5}},
"scsi_sas_port_1": {"relative_target_port_id": 1,
	"phy_0": {"identifier": 0, "invalid_dword_count": 99}}`
	expected := `
# HELP smartctl_scsi_sas_phy_invalid_dwords_total Number of invalid dwords received by the drive-side SAS phy
# TYPE smartctl_scsi_sas_phy_invalid_dwords_total counter
smartctl_scsi_sas_phy_invalid_dwords_total{device="sdj",phy="0",port="1"} 5
`
	c := sasPhyCollector{json: sasPhyJSON("scsi", ports)}
	if err := testutil.CollectAndCompare(c, strings.NewReader(expected)); err != nil {
		t.Error(err)
	}
}

func TestSCSISasPhyFixture(t *testing.T) {
	// Real dual-port drive: port 1 phy 0 lost dword synchronization 16 times;
	// port 2 is unconnected but must still be exported, all zero.
	data, err := os.ReadFile("testdata/scsi-null-SEAGATE_ST8000NM014A-sdj-sasphy.json")
	if err != nil {
		t.Fatal(err)
	}
	expected := `
# HELP smartctl_scsi_sas_phy_loss_of_dword_sync_total Number of times the drive-side SAS phy lost dword synchronization
# TYPE smartctl_scsi_sas_phy_loss_of_dword_sync_total counter
smartctl_scsi_sas_phy_loss_of_dword_sync_total{device="sdj",phy="0",port="1"} 16
smartctl_scsi_sas_phy_loss_of_dword_sync_total{device="sdj",phy="1",port="2"} 0
`
	c := sasPhyCollector{json: string(data)}
	if err := testutil.CollectAndCompare(c, strings.NewReader(expected),
		"smartctl_scsi_sas_phy_loss_of_dword_sync_total"); err != nil {
		t.Error(err)
	}
	if n := testutil.CollectAndCount(c); n != 12 {
		t.Errorf("expected 12 series (2 phys x 4 counters, info and link rate), got %d", n)
	}
}

func TestSCSISasPhyLink(t *testing.T) {
	infoHelp := "# HELP smartctl_scsi_sas_phy_info Always 1. A phy on one of the disk's SAS ports, its address and what is on the other end of its link\n# TYPE smartctl_scsi_sas_phy_info gauge\n"
	rateHelp := "# HELP smartctl_scsi_sas_phy_link_rate_bits_per_second Speed the phy's link came up at, in bits per second: 1.5, 3, 6, 12 or 22.5 Gbps, or 0 with no link\n# TYPE smartctl_scsi_sas_phy_link_rate_bits_per_second gauge\n"

	saved, err := os.ReadFile("testdata/scsi-null-SEAGATE_ST8000NM014A-sdj-sasphy.json")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		json     string
		expected string
	}{
		// Real dual-port drive: port 1 linked at 12 Gbps, port 2 unconnected. Its addresses were replaced when it was saved.
		{"saved disk", string(saved), infoHelp + `smartctl_scsi_sas_phy_info{attached_device_type="SAS or SATA device",attached_sas_address="1234567890abcdef",device="sdj",phy="0",port="1",sas_address="1234567890abcdef"} 1
smartctl_scsi_sas_phy_info{attached_device_type="no device attached",attached_sas_address="1234567890abcdef",device="sdj",phy="1",port="2",sas_address="1234567890abcdef"} 1
` + rateHelp + `smartctl_scsi_sas_phy_link_rate_bits_per_second{device="sdj",phy="0",port="1"} 1.2e+10
smartctl_scsi_sas_phy_link_rate_bits_per_second{device="sdj",phy="1",port="2"} 0
`},
		// Addresses lose their 0x and case, a fractional speed is read whole, and a phy with nothing attached keeps its address of 0.
		{"made-up disk", sasPhyJSON("scsi", `"scsi_sas_port_0": {"relative_target_port_id": 1, "phy_0": {"identifier": 0, "sas_address": "0x5000CCA000000001", "attached_sas_address": "0x0", "attached_device_type": "no device attached", "negotiated_logical_link_rate": "phy enabled; 22.5 Gbps"}}`), infoHelp + `smartctl_scsi_sas_phy_info{attached_device_type="no device attached",attached_sas_address="0",device="sdj",phy="0",port="1",sas_address="5000cca000000001"} 1
` + rateHelp + `smartctl_scsi_sas_phy_link_rate_bits_per_second{device="sdj",phy="0",port="1"} 2.25e+10
`},
		// A phy that reports neither gets neither.
		{"no address or rate", sasPhyJSON("scsi", `"scsi_sas_port_0": {"relative_target_port_id": 1, "phy_0": {"identifier": 0, "invalid_dword_count": 1}}`), ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := testutil.CollectAndCompare(sasPhyCollector{json: tt.json}, strings.NewReader(tt.expected), "smartctl_scsi_sas_phy_info", "smartctl_scsi_sas_phy_link_rate_bits_per_second"); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestSCSISasPhyNotSCSI(t *testing.T) {
	c := sasPhyCollector{json: sasPhyJSON("nvme", sasPhyMultiPhyPorts)}
	if n := testutil.CollectAndCount(c); n != 0 {
		t.Errorf("expected no SAS phy metrics for a non-SCSI device, got %d", n)
	}
}

func TestSCSISasPhyLogAbsent(t *testing.T) {
	c := sasPhyCollector{json: sasPhyJSON("scsi", `"scsi_grown_defect_list": 0`)}
	if n := testutil.CollectAndCount(c); n != 0 {
		t.Errorf("expected no SAS phy metrics without the log page, got %d", n)
	}
}

func TestSmartctlArgsSasPhyLog(t *testing.T) {
	dir := t.TempDir()
	argsFile := filepath.Join(dir, "args")
	script := filepath.Join(dir, "smartctl")
	body := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + argsFile + "\n" +
		"echo '{\"smartctl\": {\"exit_status\": 0}, \"device\": {\"type\": \"scsi\"}}'\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}

	oldPath, oldFlag := *smartctlPath, *smartctlSasPhyLog
	t.Cleanup(func() { *smartctlPath, *smartctlSasPhyLog = oldPath, oldFlag })
	*smartctlPath = script

	for _, enabled := range []bool{true, false} {
		*smartctlSasPhyLog = enabled
		var wg sync.WaitGroup
		wg.Add(1)
		readSMARTctl(slog.New(slog.DiscardHandler), Device{Name: "/dev/x", Type: "auto", Label: "x"}, &wg)
		wg.Wait()

		raw, err := os.ReadFile(argsFile)
		if err != nil {
			t.Fatal(err)
		}
		args := strings.Split(strings.TrimSpace(string(raw)), "\n")
		logIdx, devIdx := -1, -1
		for i, a := range args {
			switch a {
			case "--log=sasphy":
				logIdx = i
			case "--device=auto":
				devIdx = i
			}
		}
		if devIdx < 0 || args[len(args)-1] != "/dev/x" || args[devIdx+1] != "/dev/x" {
			t.Fatalf("enabled=%v: --device and name missing or misplaced in %v", enabled, args)
		}
		if enabled && (logIdx < 0 || logIdx > devIdx) {
			t.Errorf("--log=sasphy must be present before --device, args %v", args)
		}
		if !enabled && logIdx >= 0 {
			t.Errorf("--log=sasphy must be absent when the flag is off, args %v", args)
		}
	}
}
