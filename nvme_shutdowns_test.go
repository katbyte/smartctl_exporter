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
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	io_prometheus_client "github.com/prometheus/client_model/go"
)

// nvmeUnsafeShutdowns runs the collector over one smartctl answer and returns the unsafe shutdown reading, by name.
func nvmeUnsafeShutdowns(t *testing.T, answer string) map[string]float64 {
	t.Helper()
	ch := make(chan prometheus.Metric, 1000)
	smart := NewSMARTctl(slog.New(slog.DiscardHandler), parseJSON(answer), ch, Device{Name: "/dev/nvme0", Type: "nvme", Label: "nvme0"})
	smart.Collect()
	close(ch)

	names := map[*prometheus.Desc]string{metricDeviceUnsafeShutdowns: "unsafe_shutdowns"}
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

		got[name] = pb.GetCounter().GetValue()
	}

	return got
}

func TestMineNvmeUnsafeShutdowns(t *testing.T) {
	saved := func(file string) string {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}

		return string(data)
	}

	tests := []struct {
		name   string
		answer string
		want   map[string]float64
	}{
		{"HUSMR7632BHP301", saved("testdata/nvme-null-HUSMR7632BHP301-nvme0.json"), map[string]float64{"unsafe_shutdowns": 29}},
		{"INTEL MEMPEK1W032GA", saved("testdata/nvme-null-INTEL_MEMPEK1W032GA-nvme0.json"), map[string]float64{"unsafe_shutdowns": 173}},
		// A drive that does not report it gets no reading rather than a zero.
		{"made-up drive that does not report it", `{"device": {"type": "nvme", "protocol": "NVMe"}, "nvme_smart_health_information_log": {"media_errors": 0}}`, map[string]float64{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := nvmeUnsafeShutdowns(t, tt.answer); !maps.Equal(got, tt.want) {
				t.Errorf("got %v\nwant %v", got, tt.want)
			}
		})
	}
}
