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

	"github.com/Adembc/lazyssh/internal/core/domain"
)

// TestRenderServerDetailsShowsGroupHeaderAndOmitsCommands verifies the redesigned
// panel renders SSH-config group headers and no longer appends the stale Commands
// block (those keys now live in the Help panel).
func TestRenderServerDetailsShowsGroupHeaderAndOmitsCommands(t *testing.T) {
	got := renderServerDetails(domain.Server{
		Aliases:   []string{"my-server"},
		Host:      "10.0.0.1",
		User:      "ubuntu",
		Port:      22,
		ProxyJump: "bastion",
	})

	if !strings.Contains(got, "Connection & Proxy") {
		t.Errorf("details missing group header 'Connection & Proxy': %q", got)
	}
	if !strings.Contains(got, "bastion") {
		t.Errorf("details missing ProxyJump value: %q", got)
	}
	if strings.Contains(got, "Commands:") {
		t.Errorf("details should no longer render Commands section: %q", got)
	}
}

// TestRenderServerDetailsLabelAndValueColors pins the lazytmux-aligned palette:
// labels use the secondary (dim) color and values use the primary color.
func TestRenderServerDetailsLabelAndValueColors(t *testing.T) {
	got := renderServerDetails(domain.Server{Aliases: []string{"s"}, Host: "h"})

	if !strings.Contains(got, "["+colorSecondary+"]") {
		t.Errorf("details missing secondary-colored label: %q", got)
	}
	if !strings.Contains(got, "["+colorPrimary+"]") {
		t.Errorf("details missing primary-colored value: %q", got)
	}
}

// TestRenderServerDetailsHidesEmptyGroups verifies that a server with only basic
// fields renders no advanced group headers.
func TestRenderServerDetailsHidesEmptyGroups(t *testing.T) {
	got := renderServerDetails(domain.Server{Aliases: []string{"s"}, Host: "h"})

	for _, group := range []string{"Connection & Proxy", "Authentication", "Forwarding", "Security & Cryptography"} {
		if strings.Contains(got, group) {
			t.Errorf("details should hide empty group %q: %q", group, got)
		}
	}
}

// TestRenderServerDetailsShowsTagsChips verifies tag chips render when present.
func TestRenderServerDetailsShowsTagsChips(t *testing.T) {
	got := renderServerDetails(domain.Server{
		Aliases: []string{"s"},
		Host:    "h",
		Tags:    []string{"prod", "web"},
	})
	if !strings.Contains(got, "prod") || !strings.Contains(got, "web") {
		t.Errorf("details missing tag chips: %q", got)
	}
}

// TestRenderServerDetailsTitleColors pins the lazytmux-aligned title palette:
// the server name uses accent and the section headers (Basic Settings + each
// group) use title — the two must not be swapped.
func TestRenderServerDetailsTitleColors(t *testing.T) {
	got := renderServerDetails(domain.Server{
		Aliases:   []string{"my-server"},
		Host:      "h",
		ProxyJump: "bastion",
	})
	if !strings.Contains(got, "["+colorAccent+"::b]my-server[-]") {
		t.Errorf("server name should use colorAccent (bold): %q", got)
	}
	if !strings.Contains(got, "["+colorTitle+"::b]Basic Settings[-]") {
		t.Errorf("'Basic Settings' header should use colorTitle (bold): %q", got)
	}
	if !strings.Contains(got, "["+colorTitle+"::b]Connection & Proxy[-]") {
		t.Errorf("group header should use colorTitle (bold): %q", got)
	}
}
