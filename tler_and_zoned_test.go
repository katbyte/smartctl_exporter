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
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	io_prometheus_client "github.com/prometheus/client_model/go"
)

// tlerAndZoned runs the collector over one smartctl answer and returns its error recovery and zoned readings, keyed by name and label.
func tlerAndZoned(t *testing.T, answer string, device Device) map[string]float64 {
	t.Helper()
	ch := make(chan prometheus.Metric, 1000)
	smart := NewSMARTctl(slog.New(slog.DiscardHandler), parseJSON(answer), ch, device)
	smart.Collect()
	close(ch)

	names := map[*prometheus.Desc]string{metricDeviceERCSeconds: "erc_seconds", metricDeviceZonedInfo: "zoned_info"}
	got := map[string]float64{}
	for m := range ch {
		name, ok := names[m.Desc()]
		if !ok {
			continue
		}

		var pb io_prometheus_client.Metric
		if err := m.Write(&pb); err != nil {
			t.Fatal(err)
		}

		for _, label := range pb.GetLabel() {
			if label.GetName() != "device" {
				name += "{" + label.GetValue() + "}"
			}
		}
		got[name] = pb.GetGauge().GetValue()
	}

	return got
}

func TestMineTLERAndZoned(t *testing.T) {
	sata := Device{Name: "/dev/sdz", Type: "sat", Label: "sdz"}
	sas := Device{Name: "/dev/sdz", Type: "scsi", Label: "sdz"}
	tests := []struct {
		name   string
		answer string
		device Device
		want   map[string]float64
	}{
		// Reads give up after 7 seconds; writes have no limit, which smartctl gives as not enabled and no time.
		{"SATA disk with a read limit only", `{"device": {"type": "sat", "protocol": "ATA"}, "ata_sct_erc": {"read": {"enabled": true, "deciseconds": 70}, "write": {"enabled": false}}}`, sata, map[string]float64{"erc_seconds{read}": 7, "erc_seconds{write}": 0}},
		{"SATA disk that says it is drive-managed SMR", `{"device": {"type": "sat", "protocol": "ATA"}, "zoned_device": {"capabilities": "device_managed"}}`, sata, map[string]float64{"zoned_info{device_managed}": 1}},
		{"SAS disk that says it is host-aware SMR", `{"device": {"type": "scsi", "protocol": "SCSI"}, "scsi_host_aware_zoned_block_capable": true}`, sas, map[string]float64{"zoned_info{host_aware}": 1}},
		{"disk that says neither", `{"device": {"type": "sat", "protocol": "ATA"}}`, sata, map[string]float64{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tlerAndZoned(t, tt.answer, tt.device); !maps.Equal(got, tt.want) {
				t.Errorf("got %v\nwant %v", got, tt.want)
			}
		})
	}
}

// The error recovery limits are only in smartctl's answer when it is asked for the scterc log.
func TestReadSMARTctlAsksForTLER(t *testing.T) {
	asked := filepath.Join(t.TempDir(), "asked")
	smartctlSaying(t, `echo "$*" > `+asked+`; echo '{"smartctl":{"exit_status":0}}'`)

	var wg sync.WaitGroup
	wg.Add(1)
	readSMARTctl(slog.New(slog.DiscardHandler), Device{Name: "/dev/tler", Type: "auto", Label: "tler"}, &wg)

	args, err := os.ReadFile(asked)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(args), "--log=scterc") {
		t.Errorf("smartctl was not asked for the scterc log: %s", args)
	}
}
