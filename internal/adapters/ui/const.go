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

const (
	AppName = "lazyssh"
	RepoURL = "github.com/maybewaityou/lazyssh"
	Banner  = `

			  $$\                                                   $$\       
			  $$ |                                                  $$ |      
			  $$ | $$$$$$\  $$$$$$$$\ $$\   $$\  $$$$$$$\  $$$$$$$\ $$$$$$$\  
			  $$ | \____$$\ \____$$  |$$ |  $$ |$$  _____|$$  _____|$$  __$$\ 
			  $$ | $$$$$$$ |  $$$$ _/ $$ |  $$ |\$$$$$$\  \$$$$$$\  $$ |  $$ |
			  $$ |$$  __$$ | $$  _/   $$ |  $$ | \____$$\  \____$$\ $$ |  $$ |
			  $$ |\$$$$$$$ |$$$$$$$$\ \$$$$$$$ |$$$$$$$  |$$$$$$$  |$$ |  $$ |
			  \__| \_______|\________| \____$$ |\_______/ \_______/ \__|  \__|
									  $$\   $$ |                              
									  \$$$$$$  |                              
									   \______/
`
)

// Tokyo Night palette — centralized so theme tweaks touch one place. Used by
// the footer, help panel and details view; legacy files keep their inline hex
// for now to limit diff size.
const (
	colorBorder    = "#292e42"
	colorTitle     = "#7dcfff"
	colorPrimary   = "#c0caf5"
	colorSecondary = "#565f89"
	colorAccent    = "#7aa2f7"
	colorGreen     = "#9ece6a"
	colorYellow    = "#e0af68"
	colorPurple    = "#bb9af7"
	colorCyan      = "#7dcfff"
	colorRed       = "#f7768e"
)
