// Copyright 2024 The Prometheus Authors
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
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	io_prometheus_client "github.com/prometheus/client_model/go"
	"github.com/prometheus/common/expfmt"
	"github.com/stretchr/testify/assert"
)

// channelCollector adapts a channel-based metric producer to Prometheus Collector interface
type channelCollector struct {
	metrics <-chan prometheus.Metric
}

func (c *channelCollector) Describe(_ chan<- *prometheus.Desc) {
	// No-op implementation since we're dealing with dynamic metrics from smartctl.
}

func (c *channelCollector) Collect(ch chan<- prometheus.Metric) {
	// Forward metrics from our internal channel to Prometheus
	for m := range c.metrics {
		ch <- m
	}
}

type MetricFamilies []*io_prometheus_client.MetricFamily

// gathermetrics handles metric collection for testing purposes using Prometheus registry
func gathermetrics(t *testing.T, ch <-chan prometheus.Metric) MetricFamilies {
	reg := prometheus.NewRegistry()

	collector := &channelCollector{metrics: ch}
	if err := reg.Register(collector); err != nil {
		t.Fatalf("Failed to register collector: %v", err)
	}

	mfs, err := reg.Gather()
	if err != nil {
		t.Fatalf("Failed to gather metrics: %v", err)
	}

	// Encode gathered metrics into the text format.
	var buf bytes.Buffer
	enc := expfmt.NewEncoder(&buf, expfmt.FmtText)
	for _, mf := range mfs {
		if err := enc.Encode(mf); err != nil {
			t.Fatalf("failed to encode metric family: %v", err)
		}
	}
	output := buf.String()
	t.Log("Gathered metrics output:\n", output)

	return mfs
}

func (m MetricFamilies) GetMetricFamily(name string) (*io_prometheus_client.MetricFamily, error) {
	for _, mf := range m {
		if mf.GetName() == name {
			return mf, nil
		}
	}
	return nil, fmt.Errorf("metric family %s not found", name)
}

func (m MetricFamilies) GetMetricWithLabelMap(name string, labels map[string]string) (*io_prometheus_client.Metric, error) {
	// Look up the metric family by name.
	family, ok := m.GetMetricFamily(name)
	if ok != nil {
		return nil, fmt.Errorf("metric family %q not found", name)
	}

	// Iterate over each metric in the family.
	for _, metric := range family.Metric {
		matches := true

		// For each key/value pair in the labels map, check if it exists in the metric.
		for key, val := range labels {
			labelFound := false

			// Check the metric's labels.
			for _, lp := range metric.Label {
				if lp.GetName() == key {
					if lp.GetValue() == val {
						labelFound = true
					}
					break // Found the label key, break out of the inner loop.
				}
			}

			// If the current label was not found or didn't match the expected value, skip this metric.
			if !labelFound {
				matches = false
				break
			}
		}

		// Return the metric if all provided labels match.
		if matches {
			return metric, nil
		}
	}

	// If we get here, no matching metric was found. Build error message with available metrics.
	var availableLabels []string
	for _, metric := range family.Metric {
		labelPairs := make([]string, 0, len(metric.Label))
		for _, lp := range metric.Label {
			labelPairs = append(labelPairs, fmt.Sprintf("%s=%s", lp.GetName(), lp.GetValue()))
		}
		availableLabels = append(availableLabels, fmt.Sprintf("{%s}", strings.Join(labelPairs, ", ")))
	}

	return nil, fmt.Errorf("metric %q with labels %v not found. Available metrics had labels: %s",
		name, labels, strings.Join(availableLabels, "; "))
}

func TestBuildDeviceLabel(t *testing.T) {
	tests := []struct {
		deviceName    string
		deviceType    string
		expectedLabel string
	}{
		{"/dev/bus/0", "megaraid,1", "bus_0_megaraid_1"},
		{"/dev/sda", "auto", "sda"},
		{"/dev/disk/by-id/ata-CT500MX500SSD1_ABCDEFGHIJ", "auto", "ata-CT500MX500SSD1_ABCDEFGHIJ"},
		// Some cases extracted from smartctl docs. Are these the prettiest?
		// Probably not. Are they unique enough. Definitely.
		{"/dev/sg1", "cciss,1", "sg1_cciss_1"},
		{"/dev/bsg/sssraid0", "sssraid,0,1", "bsg_sssraid0_sssraid_0_1"},
		{"/dev/cciss/c0d0", "cciss,0", "cciss_c0d0_cciss_0"},
		{"/dev/sdb", "aacraid,1,0,4", "sdb_aacraid_1_0_4"},
		{"/dev/twl0", "3ware,1", "twl0_3ware_1"},
	}

	for _, test := range tests {
		result := buildDeviceLabel(test.deviceName, test.deviceType)
		if result != test.expectedLabel {
			t.Errorf("deviceName=%v deviceType=%v expected=%v result=%v", test.deviceName, test.deviceType, test.expectedLabel, result)
		}
	}
}

func readTestFile(path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(fmt.Sprintf("Error reading test file: %v", err))
	}
	return data
}

func TestMineDeviceSelfTestLog(t *testing.T) {
	tests := []struct {
		name     string
		jsonFile string
		want     struct {
			count              float64
			errorTotal         float64
			logType            string
			lastTestType       string
			lastTestHours      string
			lastTestStatus     float64
			lastTestStatusDesc string
		}
	}{
		{
			name:     "Exos X16 self-test log parsing",
			jsonFile: "testdata/sat-Segate_Exos_X16-ST10000NM001G-2MW103.json",
			want: struct {
				count              float64
				errorTotal         float64
				logType            string
				lastTestType       string
				lastTestHours      string
				lastTestStatus     float64
				lastTestStatusDesc string
			}{

				count:              21,
				errorTotal:         0,
				logType:            "standard",
				lastTestType:       "Short offline",
				lastTestHours:      "33600",
				lastTestStatus:     0,
				lastTestStatusDesc: "Completed without error",
			},
		},
		{
			name:     "Scsi-seagate_ST18000NM004J",
			jsonFile: "testdata/scsi-seagate_ST18000NM004J.json",
			want: struct {
				count              float64
				errorTotal         float64
				logType            string
				lastTestType       string
				lastTestHours      string
				lastTestStatus     float64
				lastTestStatusDesc string
			}{

				count:              -999,
				errorTotal:         -999,
				logType:            "",
				lastTestType:       "Background short",
				lastTestHours:      "1239",
				lastTestStatus:     0,
				lastTestStatusDesc: "Completed",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Read and parse test JSON
			jsonRaw := readTestFile(tt.jsonFile)
			jsonData := parseJSON(string(jsonRaw))

			// Extract device name from JSON
			deviceName := jsonData.Get("device.name").String()
			deviceName = strings.TrimPrefix(deviceName, "/dev/")

			// Create collector and mine data
			ch := make(chan prometheus.Metric, 20)
			smart := NewSMARTctl(slog.New(slog.DiscardHandler), jsonData, ch, Device{Name: deviceName, Label: deviceName})
			smart.mineDeviceSelfTestLog()
			close(ch)

			// Get registry and metrics
			mfs := gathermetrics(t, ch)

			expected := tt.want

			// Validate self test count metric if expected
			if expected.count >= 0 {
				metric, err := mfs.GetMetricWithLabelMap("smartctl_device_self_test_log_count",
					map[string]string{"device": deviceName, "self_test_log_type": expected.logType})
				assert.NoError(t, err, "metric smartctl_device_self_test_log_count not found")
				assert.Equal(t, expected.count, metric.GetGauge().GetValue(), "metric smartctl_device_self_test_log_count value")
			}

			// Execute if we expect an error total metric
			if expected.errorTotal >= 0 {
				metric, err := mfs.GetMetricWithLabelMap("smartctl_device_self_test_log_error_count",
					map[string]string{"device": deviceName, "self_test_log_type": expected.logType})
				assert.NoError(t, err, "metric smartctl_device_self_test_log_error_count not found")
				assert.Equal(t, expected.errorTotal, metric.GetGauge().GetValue(), "metric smartctl_device_self_test_log_error_count value")
			}

			metric, err := mfs.GetMetricWithLabelMap("smartctl_device_last_self_test",
				map[string]string{"device": deviceName, "lifetime_hours": expected.lastTestHours})
			assert.NoError(t, err, "metric smartctl_device_last_self_test not found")
			assert.Equal(t, expected.lastTestStatus, metric.GetGauge().GetValue(), "metric smartctl_device_last_self_test value")

			metric, err = mfs.GetMetricWithLabelMap("smartctl_device_last_self_test_info",
				map[string]string{"device": deviceName, "lifetime_hours": expected.lastTestHours, "status": strconv.FormatFloat(expected.lastTestStatus, 'f', -1, 64), "description": expected.lastTestStatusDesc})
			assert.NoError(t, err, "metric smartctl_device_last_self_test_info not found")
			assert.Equal(t, 1.0, metric.GetGauge().GetValue(), "metric smartctl_device_last_self_test_info value")
		})
	}
}

// minerCollector adapts a single SMARTctl mine function to prometheus.Collector.
type minerCollector struct {
	json  string
	descs []*prometheus.Desc
	mine  func(*SMARTctl)
}

func (c minerCollector) Describe(ch chan<- *prometheus.Desc) {
	for _, d := range c.descs {
		ch <- d
	}
}

func (c minerCollector) Collect(ch chan<- prometheus.Metric) {
	smart := SMARTctl{
		ch:     ch,
		json:   parseJSON(c.json),
		logger: slog.New(slog.DiscardHandler),
		device: SMARTDevice{device: "sdj", interfaceType: "scsi"},
	}
	c.mine(&smart)
}

var scsiBackgroundScanDescs = []*prometheus.Desc{
	metricSCSIBackgroundScanStatus,
	metricSCSIBackgroundScansTotal,
	metricSCSIBackgroundScanResults,
	metricSCSIBackgroundScanLatestResultPowerOnSeconds,
}

func TestMineSCSIBackgroundScan(t *testing.T) {
	data, err := os.ReadFile("testdata/scsi-null-SEAGATE_ST8000NM014A-sdj.json")
	if err != nil {
		t.Fatal(err)
	}
	c := minerCollector{
		json:  string(data),
		descs: scsiBackgroundScanDescs,
		mine:  (*SMARTctl).mineSCSIBackgroundScan,
	}

	// The log holds 13 standard results (sense key 0x1 = recovered error,
	// 0x3 = medium error; reassign status 1 = require write or reassign blocks,
	// 5 = recovered via rewrite in place) and 10 results with non-standard
	// parameter codes (49152-49161), which are not counted.
	expected := `
# HELP smartctl_scsi_background_scan_latest_result_power_on_seconds Accumulated power-on time when the most recent SCSI background scan result with this sense key and reassign status was logged, among the entries smartctl reads
# TYPE smartctl_scsi_background_scan_latest_result_power_on_seconds gauge
smartctl_scsi_background_scan_latest_result_power_on_seconds{device="sdj",reassign_status="1",sense_key="0x3"} 1.0031802e+08
smartctl_scsi_background_scan_latest_result_power_on_seconds{device="sdj",reassign_status="5",sense_key="0x1"} 9.999282e+07
smartctl_scsi_background_scan_latest_result_power_on_seconds{device="sdj",reassign_status="5",sense_key="0x3"} 1.0007994e+08
# HELP smartctl_scsi_background_scan_results Number of entries currently held in the SCSI background scan results log, by sense key, additional sense code (asc), qualifier (ascq), and reassign status. smartctl reads at most about 670 of the up to 2048 entries a device can hold
# TYPE smartctl_scsi_background_scan_results gauge
smartctl_scsi_background_scan_results{asc="0x11",ascq="0x00",device="sdj",reassign_status="1",sense_key="0x3"} 2
smartctl_scsi_background_scan_results{asc="0x11",ascq="0x00",device="sdj",reassign_status="5",sense_key="0x3"} 4
smartctl_scsi_background_scan_results{asc="0x18",ascq="0x04",device="sdj",reassign_status="5",sense_key="0x1"} 3
smartctl_scsi_background_scan_results{asc="0x18",ascq="0x08",device="sdj",reassign_status="5",sense_key="0x1"} 4
# HELP smartctl_scsi_background_scan_status SCSI background medium scan status code, as decoded by smartctl -l background (SBC-3 background scan status log parameter)
# TYPE smartctl_scsi_background_scan_status gauge
smartctl_scsi_background_scan_status{device="sdj"} 8
# HELP smartctl_scsi_background_scans_total Number of SCSI background scans performed (a 16-bit device counter)
# TYPE smartctl_scsi_background_scans_total counter
smartctl_scsi_background_scans_total{device="sdj"} 35
`
	if err := testutil.CollectAndCompare(c, strings.NewReader(expected)); err != nil {
		t.Error(err)
	}
}

func TestMineSCSIBackgroundScanEdgeCases(t *testing.T) {
	const resultsHelp = `# HELP smartctl_scsi_background_scan_results Number of entries currently held in the SCSI background scan results log, by sense key, additional sense code (asc), qualifier (ascq), and reassign status. smartctl reads at most about 670 of the up to 2048 entries a device can hold
# TYPE smartctl_scsi_background_scan_results gauge
`
	const latestHelp = `# HELP smartctl_scsi_background_scan_latest_result_power_on_seconds Accumulated power-on time when the most recent SCSI background scan result with this sense key and reassign status was logged, among the entries smartctl reads
# TYPE smartctl_scsi_background_scan_latest_result_power_on_seconds gauge
`
	entry := func(code, minutes int) string {
		return fmt.Sprintf(`"result_%d": {"parameter_code": %d, "accumulated_power_on": {"minutes": %d}, "lba": 1, "sense_key": {"value": 3}, "asc": 17, "ascq": 0, "reassign_status": {"value": 1}}`, code, code, minutes)
	}
	tests := []struct {
		name     string
		json     string
		expected string
	}{
		{
			name:     "no background scan log",
			json:     `{}`,
			expected: "",
		},
		{
			name:     "status only, no results",
			json:     `{"scsi_background_scan": {"status": {"value": 0, "number_scans_performed": 2}}}`,
			expected: "# HELP smartctl_scsi_background_scan_status SCSI background medium scan status code, as decoded by smartctl -l background (SBC-3 background scan status log parameter)\n# TYPE smartctl_scsi_background_scan_status gauge\nsmartctl_scsi_background_scan_status{device=\"sdj\"} 0\n# HELP smartctl_scsi_background_scans_total Number of SCSI background scans performed (a 16-bit device counter)\n# TYPE smartctl_scsi_background_scans_total counter\nsmartctl_scsi_background_scans_total{device=\"sdj\"} 2\n",
		},
		{
			name: "parameter code range boundaries",
			json: "{\"scsi_background_scan\": {" + strings.Join([]string{
				entry(0x0001, 10), entry(0x0800, 20), entry(0x0801, 30), entry(0x8000, 40), entry(0xc000, 50),
			}, ", ") + "}}",
			expected: resultsHelp + `smartctl_scsi_background_scan_results{asc="0x11",ascq="0x00",device="sdj",reassign_status="1",sense_key="0x3"} 2
` + latestHelp + `smartctl_scsi_background_scan_latest_result_power_on_seconds{device="sdj",reassign_status="1",sense_key="0x3"} 1200
`,
		},
		{
			name:     "short entry without sense data is skipped",
			json:     `{"scsi_background_scan": {"result_1": {"parameter_code": 1}}}`,
			expected: "",
		},
		{
			name: "entry logged at zero power-on minutes",
			json: "{\"scsi_background_scan\": {" + entry(1, 0) + "}}",
			expected: resultsHelp + `smartctl_scsi_background_scan_results{asc="0x11",ascq="0x00",device="sdj",reassign_status="1",sense_key="0x3"} 1
` + latestHelp + `smartctl_scsi_background_scan_latest_result_power_on_seconds{device="sdj",reassign_status="1",sense_key="0x3"} 0
`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := minerCollector{
				json:  tc.json,
				descs: scsiBackgroundScanDescs,
				mine:  (*SMARTctl).mineSCSIBackgroundScan,
			}
			if err := testutil.CollectAndCompare(c, strings.NewReader(tc.expected)); err != nil {
				t.Error(err)
			}
			if tc.expected == "" {
				if n := testutil.CollectAndCount(c); n != 0 {
					t.Errorf("expected no metrics, got %d", n)
				}
			}
		})
	}
}

// fakeSmartctl installs a shell script as smartctl and applies timeout.
func fakeSmartctl(t *testing.T, body string, timeout time.Duration) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "smartctl")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	oldPath, oldTimeout := *smartctlPath, *smartctlTimeout
	*smartctlPath, *smartctlTimeout = path, timeout
	t.Cleanup(func() { *smartctlPath, *smartctlTimeout = oldPath, oldTimeout })
}

func readOnce(device Device) {
	var wg sync.WaitGroup
	wg.Add(1)
	readSMARTctl(slog.New(slog.DiscardHandler), device, &wg)
}

func scrapeOk(device Device) (ok, found bool) {
	v, found := deviceScrapeOk.Load(device)
	if !found {
		return false, false
	}
	return v.(bool), true
}

func TestReadSMARTctlTimeout(t *testing.T) {
	device := Device{Name: "/dev/hung", Type: "auto", Label: "hung"}
	good := `echo '{"smartctl":{"exit_status":0}}'`

	fakeSmartctl(t, good, time.Second)
	readOnce(device)
	if _, cached := jsonCache.Load(device); !cached {
		t.Fatal("expected data to be cached after successful read")
	}

	// Hung smartctl: must return after the timeout and drop the stale data.
	// Not covered: a process in D state that ignores SIGKILL.
	fakeSmartctl(t, "exec sleep 30", 300*time.Millisecond)
	start := time.Now()
	readOnce(device)
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("readSMARTctl took %v, timeout not applied", d)
	}
	if _, cached := jsonCache.Load(device); cached {
		t.Error("stale data must be dropped after a failed read")
	}
	if ok, found := scrapeOk(device); !found || ok {
		t.Errorf("expected scrape failure, got ok=%v found=%v", ok, found)
	}

	// Killed process eventually exits and releases the in-flight flag.
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, running := inFlight.Load(device); !running {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("in-flight flag not released after process exit")
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Recovery repopulates the cache.
	fakeSmartctl(t, good, time.Second)
	readOnce(device)
	if _, cached := jsonCache.Load(device); !cached {
		t.Error("expected cache to be repopulated after recovery")
	}
	if ok, _ := scrapeOk(device); !ok {
		t.Error("expected scrape success after recovery")
	}
}

func TestReadSMARTctlStandbyKeepsCache(t *testing.T) {
	device := Device{Name: "/dev/standby", Type: "auto", Label: "standby"}
	fakeSmartctl(t, `echo '{"smartctl":{"exit_status":0}}'`, time.Second)
	readOnce(device)

	fakeSmartctl(t, `echo '{"smartctl":{"exit_status":2,"messages":[{"severity":"information","string":"standby"}]}}'; exit 2`, time.Second)
	readOnce(device)
	if _, cached := jsonCache.Load(device); !cached {
		t.Error("standby must not drop cached data")
	}
}

func TestDescribeIncludesSCSIBackgroundScan(t *testing.T) {
	ch := make(chan *prometheus.Desc)
	go func() {
		(&SMARTctlManagerCollector{}).Describe(ch)
		close(ch)
	}()
	described := make(map[*prometheus.Desc]bool)
	for d := range ch {
		described[d] = true
	}
	for _, d := range scsiBackgroundScanDescs {
		if !described[d] {
			t.Errorf("Describe() does not send %v", d)
		}
	}
}
