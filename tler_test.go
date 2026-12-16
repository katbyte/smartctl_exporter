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

// tlerSeconds runs the collector over one smartctl answer and returns its error recovery limits by what they limit.
func tlerSeconds(t *testing.T, answer string) map[string]float64 {
	t.Helper()
	ch := make(chan prometheus.Metric, 1000)
	smart := NewSMARTctl(slog.New(slog.DiscardHandler), parseJSON(answer), ch, Device{Name: "/dev/sdz", Type: "sat", Label: "sdz"})
	smart.Collect()
	close(ch)

	got := map[string]float64{}
	for m := range ch {
		if m.Desc() != metricDeviceERCSeconds {
			continue
		}

		var pb io_prometheus_client.Metric
		if err := m.Write(&pb); err != nil {
			t.Fatal(err)
		}

		for _, label := range pb.GetLabel() {
			if label.GetName() == "op_type" {
				got[label.GetValue()] = pb.GetGauge().GetValue()
			}
		}
	}

	return got
}

func TestMineTLER(t *testing.T) {
	// Reads give up after 7 seconds; writes have no limit, which smartctl gives as not enabled and no time.
	want := map[string]float64{"read": 7, "write": 0}
	if got := tlerSeconds(t, `{"device": {"type": "sat", "protocol": "ATA"}, "ata_sct_erc": {"read": {"enabled": true, "deciseconds": 70}, "write": {"enabled": false}}}`); !maps.Equal(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}

	if got := tlerSeconds(t, `{"device": {"type": "sat", "protocol": "ATA"}}`); len(got) != 0 {
		t.Errorf("a disk that gives no limits must have none, got %v", got)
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
