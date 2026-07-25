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
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// DefaultStatusText is the footer hint line: the high-frequency keys, plus a
// pointer to the full reference (?). Less-frequent actions (forward / stop /
// copy / ping / tags / sort) live behind ? so the single-line footer stays
// readable. toast recovery (showStatusTempColor) calls this by name, so keep the
// name stable when editing the contents.
func DefaultStatusText() string {
	k := colorCyan
	return "[" + k + "]↑↓[-] Navigate  • " +
		"[" + k + "]Enter[-] SSH  • " +
		"[" + k + "]a[-] Add  • " +
		"[" + k + "]e[-] Edit  • " +
		"[" + k + "]d[-] Delete  • " +
		"[" + k + "]p[-] Pin  • " +
		"[" + k + "]/[-] Search  • " +
		"[" + k + "]?[-] Help  • " +
		"[" + k + "]q[-] Quit"
}

func NewStatusBar() *tview.TextView {
	status := tview.NewTextView().SetDynamicColors(true)
	status.SetBackgroundColor(tcell.ColorDefault)
	status.SetTextAlign(tview.AlignCenter)
	status.SetText(DefaultStatusText())
	return status
}
