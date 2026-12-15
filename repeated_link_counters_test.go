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
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

// oneDisk hands a registry the readings of one smartctl answer, so a test can scrape it the way Prometheus would.
type oneDisk struct {
	answer string
	device Device
}

func (d oneDisk) Describe(chan<- *prometheus.Desc) {}

func (d oneDisk) Collect(ch chan<- prometheus.Metric) {
	smart := NewSMARTctl(slog.New(slog.DiscardHandler), parseJSON(d.answer), ch, d.device)
	smart.Collect()
}

// scrapeCount scrapes one answer and returns how many series the named reading has. A reading sent twice fails the scrape, and so the test.
func scrapeCount(t *testing.T, answer string, device Device, name string) int {
	t.Helper()
	registry := prometheus.NewRegistry()
	registry.MustRegister(oneDisk{answer, device})

	families, err := registry.Gather()
	if err != nil {
		t.Fatal(err)
	}

	for _, family := range families {
		if family.GetName() == name {
			return len(family.GetMetric())
		}
	}
	return 0
}

// Two counters share the name "Vendor specific" and id 10 comes twice: the two names are kept apart by id and the repeat is sent once.
func TestRepeatedSATAPhyEvents(t *testing.T) {
	answer := `{"device": {"name": "/dev/sdz", "type": "sat", "protocol": "ATA"}, "sata_phy_event_counters": {"table": [
		{"id": 10, "name": "Device-to-host register FISes sent due to a COMRESET", "size": 2, "value": 1, "overflow": false},
		{"id": 10, "name": "Device-to-host register FISes sent due to a COMRESET", "size": 2, "value": 1, "overflow": false},
		{"id": 32768, "name": "Vendor specific", "size": 4, "value": 3, "overflow": false},
		{"id": 32769, "name": "Vendor specific", "size": 4, "value": 5, "overflow": false}]}}`

	if got := scrapeCount(t, answer, Device{Name: "/dev/sdz", Type: "sat", Label: "sdz"}, "smartctl_device_sata_phy_events_total"); got != 3 {
		t.Errorf("got %d series, want 3", got)
	}
}

// Two phys on one port give the same identifier: the phy is sent once.
func TestRepeatedSASPhys(t *testing.T) {
	answer := `{"device": {"name": "/dev/sdz", "type": "scsi", "protocol": "SCSI"}, "scsi_sas_port_0": {
		"phy_0": {"identifier": 0, "sas_address": "0x5000000000000001", "attached_sas_address": "0x5000000000000002", "attached_device_type": "expander device", "negotiated_logical_link_rate": "phy enabled; 12 Gbps", "invalid_dword_count": 7},
		"phy_1": {"identifier": 0, "sas_address": "0x5000000000000001", "attached_sas_address": "0x5000000000000002", "attached_device_type": "expander device", "negotiated_logical_link_rate": "phy enabled; 12 Gbps", "invalid_dword_count": 7}}}`

	if got := scrapeCount(t, answer, Device{Name: "/dev/sdz", Type: "scsi", Label: "sdz"}, "smartctl_scsi_sas_phy_info"); got != 1 {
		t.Errorf("got %d series, want 1", got)
	}
}
