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
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	io_prometheus_client "github.com/prometheus/client_model/go"
)

// zonedInfo runs the collector over one smartctl answer and returns how the disk says its zones are managed, with the reading's value.
func zonedInfo(t *testing.T, answer string, device Device) map[string]float64 {
	t.Helper()
	ch := make(chan prometheus.Metric, 1000)
	smart := NewSMARTctl(slog.New(slog.DiscardHandler), parseJSON(answer), ch, device)
	smart.Collect()
	close(ch)

	got := map[string]float64{}
	for m := range ch {
		if m.Desc() != metricDeviceZonedInfo {
			continue
		}

		var pb io_prometheus_client.Metric
		if err := m.Write(&pb); err != nil {
			t.Fatal(err)
		}

		for _, label := range pb.GetLabel() {
			if label.GetName() == "capabilities" {
				got[label.GetValue()] = pb.GetGauge().GetValue()
			}
		}
	}

	return got
}

func TestMineDeviceZoned(t *testing.T) {
	sata := Device{Name: "/dev/sdz", Type: "sat", Label: "sdz"}
	sas := Device{Name: "/dev/sdz", Type: "scsi", Label: "sdz"}
	tests := []struct {
		name   string
		answer string
		device Device
		want   map[string]float64
	}{
		{"SATA disk that says it is drive-managed SMR", `{"device": {"type": "sat", "protocol": "ATA"}, "zoned_device": {"capabilities": "device_managed"}}`, sata, map[string]float64{"device_managed": 1}},
		{"SAS disk that says it is host-aware SMR", `{"device": {"type": "scsi", "protocol": "SCSI"}, "scsi_host_aware_zoned_block_capable": true}`, sas, map[string]float64{"host_aware": 1}},
		{"SAS disk that says it is drive-managed SMR", `{"device": {"type": "scsi", "protocol": "SCSI"}, "scsi_device_managed_zoned_block_capable": true}`, sas, map[string]float64{"device_managed": 1}},
		{"disk that does not say", `{"device": {"type": "sat", "protocol": "ATA"}}`, sata, map[string]float64{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := zonedInfo(t, tt.answer, tt.device); !maps.Equal(got, tt.want) {
				t.Errorf("got %v\nwant %v", got, tt.want)
			}
		})
	}
}
