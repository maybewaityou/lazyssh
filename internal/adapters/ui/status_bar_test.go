// Copyright 2025.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package ui

import (
	"strings"
	"testing"
)

// TestDefaultStatusTextKeepsHighFrequencyKeys pins the trimmed footer: the
// navigation/connect/CRUD/pin/search/help/quit keys remain, including the new
// ? Help entry.
func TestDefaultStatusTextKeepsHighFrequencyKeys(t *testing.T) {
	got := DefaultStatusText()
	// Values follow a color-reset tag (e.g. "[#7dcfff]Enter[-] SSH"), so assert the
	// "[-] value" pattern which also confirms each value is paired with a key.
	for _, want := range []string{"[-] Navigate", "[-] SSH", "[-] Add", "[-] Edit", "[-] Delete", "[-] Pin", "[-] Search", "[-] Help", "[-] Quit"} {
		if !strings.Contains(got, want) {
			t.Errorf("DefaultStatusText missing %q: %q", want, got)
		}
	}
}

// TestDefaultStatusTextDropsLowFrequencyKeys pins that forward/stop/copy/ping
// left the footer for the Help panel — they must not appear here anymore.
func TestDefaultStatusTextDropsLowFrequencyKeys(t *testing.T) {
	got := DefaultStatusText()
	for _, gone := range []string{"Forward", "Stop Forward", "Copy SSH", "Ping"} {
		if strings.Contains(got, gone) {
			t.Errorf("DefaultStatusText should not contain %q (now in Help): %q", gone, got)
		}
	}
}
