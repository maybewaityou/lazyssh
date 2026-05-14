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

func DefaultStatusText() string {
	return "[#7dcfff]↑↓[-] Navigate  • [#7dcfff]Enter[-] SSH  • [#7dcfff]f[-] Forward  • [#7dcfff]x[-] Stop Forward  • [#7dcfff]c[-] Copy SSH  • [#7dcfff]a[-] Add  • [#7dcfff]e[-] Edit  • [#7dcfff]g[-] Ping  • [#7dcfff]d[-] Delete  • [#7dcfff]p[-] Pin/Unpin  • [#7dcfff]/[-] Search  • [#7dcfff]q[-] Quit"
}

func NewStatusBar() *tview.TextView {
	status := tview.NewTextView().SetDynamicColors(true)
	status.SetBackgroundColor(tcell.ColorDefault)
	status.SetTextAlign(tview.AlignCenter)
	status.SetText(DefaultStatusText())
	return status
}
