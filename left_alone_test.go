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
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// smartctlCounting installs a smartctl that gives the answer and returns a function giving how many times it has been run.
func smartctlCounting(t *testing.T, answer string) func() int {
	t.Helper()
	log := filepath.Join(t.TempDir(), "calls")
	smartctlSaying(t, `echo call >> `+log+`; `+answer)

	return func() int {
		data, _ := os.ReadFile(log)
		return len(data) / len("call\n")
	}
}

// A disk that is asleep when the exporter starts has no readings until it wakes. It must be asked once in each interval, not at every scrape, and
// having no readings yet is not worth a warning.
func TestSleepingDiskIsAskedOncePerInterval(t *testing.T) {
	standby := `echo '{"smartctl":{"exit_status":2,"messages":[{"string":"Device is in STANDBY mode, exit(2)","severity":"information"}]},"power_mode":{"ata_value":0,"name":"STANDBY"}}'; exit 2`
	slowed := `echo '{"smartctl":{"exit_status":0},"power_mode":{"ata_value":131,"name":"IDLE_C"}}'`

	tests := []struct {
		name     string
		holdBack []int
		answer   string
	}{
		{"asleep at the full read", nil, standby},
		{"asleep when asked first", []int{131}, standby},
		{"held back at its code", []int{131}, slowed},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			oldInterval, oldHoldBack := *smartctlInterval, *smartctlPreventReadsWhen
			*smartctlInterval, *smartctlPreventReadsWhen = time.Hour, test.holdBack
			t.Cleanup(func() { *smartctlInterval, *smartctlPreventReadsWhen = oldInterval, oldHoldBack })

			device := Device{Name: "/dev/asleep", Type: "auto", Label: "asleep"}
			t.Cleanup(func() { deviceLeftAlone.Delete(device) })

			var logged bytes.Buffer
			logger := slog.New(slog.NewTextHandler(&logged, &slog.HandlerOptions{Level: slog.LevelWarn}))

			calls := smartctlCounting(t, test.answer)
			for range 3 {
				refreshAllDevices(logger, []Device{device})
				readData(logger, device)
			}

			if calls() != 1 {
				t.Errorf("a sleeping disk must be asked once in an interval, got %d times", calls())
			}
			if strings.Contains(logged.String(), "device not found") {
				t.Errorf("a sleeping disk with no readings yet must not be warned about, got:\n%s", logged.String())
			}

			// Once the interval is over it is asked again.
			*smartctlInterval = 0
			refreshAllDevices(logger, []Device{device})
			if calls() != 2 {
				t.Errorf("a sleeping disk must be asked again after the interval, got %d times", calls())
			}
		})
	}
}

// A disk that wakes is read in full at its next turn, and one never asked at all is still warned about.
func TestLeftAloneIsForgottenAtAFullRead(t *testing.T) {
	device := Device{Name: "/dev/woken", Type: "auto", Label: "woken"}
	t.Cleanup(func() { jsonCache.Delete(device); deviceLeftAlone.Delete(device); deviceScrapeOk.Delete(device) })

	var logged bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logged, &slog.HandlerOptions{Level: slog.LevelWarn}))

	readData(logger, device)
	if !strings.Contains(logged.String(), "device not found") {
		t.Error("a disk that was never asked must still be warned about")
	}

	smartctlSaying(t, `echo '{"smartctl":{"exit_status":2,"messages":[{"string":"Device is in STANDBY mode, exit(2)","severity":"information"}]}}'; exit 2`)
	readOnce(device)
	if _, left := deviceLeftAlone.Load(device); !left {
		t.Fatal("a disk found asleep must be remembered as left alone")
	}

	smartctlSaying(t, `echo '{"smartctl":{"exit_status":0}}'`)
	readOnce(device)
	if _, left := deviceLeftAlone.Load(device); left {
		t.Error("a disk read in full must no longer count as left alone")
	}
	if _, cached := jsonCache.Load(device); !cached {
		t.Error("a woken disk must have readings")
	}
}
