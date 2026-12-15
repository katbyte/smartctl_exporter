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
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// smartctlSaying installs a shell script as smartctl, so the next read of any device gets that answer.
func smartctlSaying(t *testing.T, body string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "smartctl")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	old := *smartctlPath
	*smartctlPath = path
	t.Cleanup(func() { *smartctlPath = old })
}

func readAsleep(device Device) (asleep, found bool) {
	var wg sync.WaitGroup
	wg.Add(1)
	readSMARTctl(slog.New(slog.DiscardHandler), device, &wg)

	v, found := deviceAsleep.Load(device)
	if !found {
		return false, false
	}
	return v.(bool), true
}

func TestReadSMARTctlAsleep(t *testing.T) {
	device := Device{Name: "/dev/sleeper", Type: "auto", Label: "sleeper"}
	good := `echo '{"smartctl":{"exit_status":0}}'`
	standby := `echo '{"smartctl":{"exit_status":2,"messages":[{"string":"Device is in STANDBY mode, exit(2)","severity":"information"}]}}'; exit 2`

	// A disk that is already asleep when first asked is known to be asleep, though there are no readings of it yet.
	smartctlSaying(t, standby)
	if is, found := readAsleep(device); !found || !is {
		t.Errorf("a disk that answers standby must count as asleep, got asleep=%v found=%v", is, found)
	}

	smartctlSaying(t, good)
	if is, found := readAsleep(device); !found || is {
		t.Errorf("a disk that gives readings must count as awake, got asleep=%v found=%v", is, found)
	}

	smartctlSaying(t, standby)
	if is, _ := readAsleep(device); !is {
		t.Error("a disk that goes back to standby must count as asleep again")
	}

	if _, cached := jsonCache.Load(device); !cached {
		t.Error("a sleeping disk must keep its readings from before it slept")
	}

	// A disk that could not be opened also exits 2, but says so as an error: that is a failed read, not a sleeping disk.
	smartctlSaying(t, `echo '{"smartctl":{"exit_status":2,"messages":[{"string":"Smartctl open device: /dev/sleeper failed: No such device","severity":"error"}]}}'; exit 2`)
	if _, found := readAsleep(device); found {
		t.Error("a failed read must leave the disk neither asleep nor awake")
	}
}
