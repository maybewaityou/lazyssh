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

// KeyBinding is one row of the help panel. Keeping every advertised binding
// here means the help modal can never drift from the real handlers — add a key
// once, in this slice, and the help panel picks it up.
type KeyBinding struct {
	Group  string
	Key    string
	Action string
}

// keyBindings is the single source of truth for the help panel, grouped and
// ordered to mirror lazytmux's conventions:
//   - within a group, symbol/navigation keys sort before letter keys
//     (e.g. "/" before "a"), following the "search → move → enter → quit" flow;
//   - "?" (Help) lives in Other, not Navigate — it is a meta-operation about the
//     UI itself, not navigation.
//
// Group strings double as the help modal's section headers. Same-Group rows
// must stay contiguous: collectHelpGroups groups only adjacent same-Group rows.
var keyBindings = []KeyBinding{
	{"Navigate", "/", "Search"},
	{"Navigate", "↑↓", "Move"},
	{"Navigate", "Enter", "SSH connect"},
	{"Navigate", "q", "Quit"},
	{"Server", "a", "Add"},
	{"Server", "e", "Edit"},
	{"Server", "d", "Delete"},
	{"Server", "p", "Pin / unpin"},
	{"Forward", "f", "Port forward"},
	{"Forward", "x", "Stop forward"},
	{"Forward", "c", "Copy SSH"},
	{"Sort", "s", "Sort field"},
	{"Sort", "S", "Reverse sort"},
	{"Other", "g", "Ping"},
	{"Other", "t", "Edit tags"},
	{"Other", "r", "Refresh"},
	{"Other", "?", "Help"},
}
