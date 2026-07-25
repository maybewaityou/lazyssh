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
	"time"

	"github.com/Adembc/lazyssh/internal/core/domain"
)

// TestFormatServerLinePinIcons pins the pin column: 📡 anchor always shows, and
// 📌 (green) is appended on top of it when pinned — not replacing it.
func TestFormatServerLinePinIcons(t *testing.T) {
	pinned, _ := formatServerLine(domain.Server{Alias: "s", Host: "h", PinnedAt: time.Now()})
	if !strings.Contains(pinned, "📡") {
		t.Errorf("pinned row should still show the 📡 anchor: %q", pinned)
	}
	if !strings.Contains(pinned, "["+colorGreen+"]📌[-]") {
		t.Errorf("pinned row should append green 📌: %q", pinned)
	}

	unpinned, _ := formatServerLine(domain.Server{Alias: "s", Host: "h"})
	if !strings.Contains(unpinned, "📡") {
		t.Errorf("unpinned row should show 📡: %q", unpinned)
	}
	if strings.Contains(unpinned, "📌") {
		t.Errorf("unpinned row should not show 📌: %q", unpinned)
	}
}

// TestFormatServerLineHasLeftMargin pins the leading-space left margin so the
// pin column is never flush against the list border (mirrors lazytmux's marker
// column).
func TestFormatServerLineHasLeftMargin(t *testing.T) {
	primary, _ := formatServerLine(domain.Server{Alias: "s", Host: "h"})
	if !strings.HasPrefix(primary, " ") {
		t.Errorf("row should start with a left-margin space: %q", primary)
	}
}
