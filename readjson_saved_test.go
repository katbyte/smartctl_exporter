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
	"testing"
)

// TestJSONIsOkSavedAppleSSD checks a real answer: smartctl cannot read an Apple SSD's error log and says so as an error, but the health readings
// are all there, so the disk is kept.
func TestJSONIsOkSavedAppleSSD(t *testing.T) {
	answer, err := os.ReadFile("testdata/nvme-null-APPLE_SSD_AP1024R-disk0.json")
	if err != nil {
		t.Fatal(err)
	}

	if !jsonIsOk(slog.New(slog.DiscardHandler), parseJSON(string(answer))) {
		t.Error("an answer with a health status was dropped over a log that could not be read")
	}
}
