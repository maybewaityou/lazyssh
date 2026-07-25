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
	"fmt"
	"strings"

	"github.com/Adembc/lazyssh/internal/core/domain"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type ServerDetails struct {
	*tview.TextView
}

func NewServerDetails() *ServerDetails {
	details := &ServerDetails{
		TextView: tview.NewTextView(),
	}
	details.build()
	return details
}

func (sd *ServerDetails) build() {
	sd.TextView.SetDynamicColors(true).
		SetWrap(true).
		SetBorder(true).
		SetTitle(" Details ").
		SetTitleAlign(tview.AlignCenter).
		SetBorderColor(tcell.GetColor(colorBorder)).
		SetTitleColor(tcell.GetColor(colorTitle))
}

// detailLabelWidth is the screen-column width every "label:" is padded to, so
// the value column lines up across every row of the details panel.
const detailLabelWidth = 14

// detailField renders one details row: a dimmed "label:" padded to
// detailLabelWidth, then the value in primary color. Tags bypass this helper
// because their chips carry their own colors.
func detailField(label, value string) string {
	return padTagged("  ["+colorSecondary+"]"+label+":[-]", detailLabelWidth) + "[" + colorPrimary + "]" + value + "[-]\n"
}

// renderTagChips builds colored tag chips for details view.
func renderTagChips(tags []string) string {
	if len(tags) == 0 {
		return ""
	}
	chips := make([]string, 0, len(tags))
	for _, t := range tags {
		chips = append(chips, fmt.Sprintf("[black:%s] %s [-:-:-]", colorAccent, t))
	}
	return strings.Join(chips, " ")
}

type detailFieldEntry struct {
	name  string
	value string
}

type detailGroup struct {
	name   string
	fields []detailFieldEntry
}

// serverDetailGroups projects the SSH config fields that carry explicit values
// onto logical groups, in display order. Callers render only groups with at
// least one non-empty field, keeping the panel compact.
func serverDetailGroups(server domain.Server) []detailGroup {
	return []detailGroup{
		{name: "Connection & Proxy", fields: []detailFieldEntry{
			{"ProxyJump", server.ProxyJump},
			{"ProxyCommand", server.ProxyCommand},
			{"RemoteCommand", server.RemoteCommand},
			{"RequestTTY", server.RequestTTY},
			{"SessionType", server.SessionType},
			{"ConnectTimeout", server.ConnectTimeout},
			{"ConnectionAttempts", server.ConnectionAttempts},
			{"BindAddress", server.BindAddress},
			{"BindInterface", server.BindInterface},
			{"AddressFamily", server.AddressFamily},
			{"ExitOnForwardFailure", server.ExitOnForwardFailure},
			{"IPQoS", server.IPQoS},
			{"CanonicalizeHostname", server.CanonicalizeHostname},
			{"CanonicalDomains", server.CanonicalDomains},
			{"CanonicalizeFallbackLocal", server.CanonicalizeFallbackLocal},
			{"CanonicalizeMaxDots", server.CanonicalizeMaxDots},
			{"CanonicalizePermittedCNAMEs", server.CanonicalizePermittedCNAMEs},
			{"ServerAliveInterval", server.ServerAliveInterval},
			{"ServerAliveCountMax", server.ServerAliveCountMax},
			{"Compression", server.Compression},
			{"TCPKeepAlive", server.TCPKeepAlive},
			{"BatchMode", server.BatchMode},
			{"ControlMaster", server.ControlMaster},
			{"ControlPath", server.ControlPath},
			{"ControlPersist", server.ControlPersist},
		}},
		{name: "Authentication", fields: []detailFieldEntry{
			{"PubkeyAuthentication", server.PubkeyAuthentication},
			{"PubkeyAcceptedAlgorithms", server.PubkeyAcceptedAlgorithms},
			{"HostbasedAcceptedAlgorithms", server.HostbasedAcceptedAlgorithms},
			{"PasswordAuthentication", server.PasswordAuthentication},
			{"PreferredAuthentications", server.PreferredAuthentications},
			{"IdentitiesOnly", server.IdentitiesOnly},
			{"AddKeysToAgent", server.AddKeysToAgent},
			{"IdentityAgent", server.IdentityAgent},
			{"KbdInteractiveAuthentication", server.KbdInteractiveAuthentication},
			{"NumberOfPasswordPrompts", server.NumberOfPasswordPrompts},
		}},
		{name: "Forwarding", fields: []detailFieldEntry{
			{"ForwardAgent", server.ForwardAgent},
			{"ForwardX11", server.ForwardX11},
			{"ForwardX11Trusted", server.ForwardX11Trusted},
			{"LocalForward", strings.Join(server.LocalForward, ", ")},
			{"RemoteForward", strings.Join(server.RemoteForward, ", ")},
			{"DynamicForward", strings.Join(server.DynamicForward, ", ")},
			{"ClearAllForwardings", server.ClearAllForwardings},
			{"GatewayPorts", server.GatewayPorts},
		}},
		{name: "Security & Cryptography", fields: []detailFieldEntry{
			{"StrictHostKeyChecking", server.StrictHostKeyChecking},
			{"CheckHostIP", server.CheckHostIP},
			{"FingerprintHash", server.FingerprintHash},
			{"UserKnownHostsFile", server.UserKnownHostsFile},
			{"HostKeyAlgorithms", server.HostKeyAlgorithms},
			{"Ciphers", server.Ciphers},
			{"MACs", server.MACs},
			{"KexAlgorithms", server.KexAlgorithms},
			{"VerifyHostKeyDNS", server.VerifyHostKeyDNS},
			{"UpdateHostKeys", server.UpdateHostKeys},
			{"HashKnownHosts", server.HashKnownHosts},
			{"VisualHostKey", server.VisualHostKey},
		}},
		{name: "Environment & Execution", fields: []detailFieldEntry{
			{"LocalCommand", server.LocalCommand},
			{"PermitLocalCommand", server.PermitLocalCommand},
			{"EscapeChar", server.EscapeChar},
			{"SendEnv", strings.Join(server.SendEnv, ", ")},
			{"SetEnv", strings.Join(server.SetEnv, ", ")},
		}},
		{name: "Debugging", fields: []detailFieldEntry{
			{"LogLevel", server.LogLevel},
		}},
	}
}

func (sd *ServerDetails) UpdateServer(server domain.Server) {
	sd.TextView.SetText(renderServerDetails(server))
}

// renderServerDetails produces the details panel text for one server. Pure
// function (no tview state) so the layout is unit-testable directly.
func renderServerDetails(server domain.Server) string {
	lastSeen := server.LastSeen.Format("2006-01-02 15:04:05")
	if server.LastSeen.IsZero() {
		lastSeen = "Never"
	}
	serverKey := strings.Join(server.IdentityFiles, ", ")
	pinnedStr := "true"
	if server.PinnedAt.IsZero() {
		pinnedStr = "false"
	}
	portText := fmt.Sprintf("%d", server.Port)
	if server.Port == 0 {
		portText = ""
	}

	var b strings.Builder
	b.WriteString("[" + colorAccent + "::b]" + strings.Join(server.Aliases, ", ") + "[-]\n\n")
	b.WriteString("[" + colorTitle + "::b]Basic Settings[-]\n")
	b.WriteString(detailField("Host", server.Host))
	b.WriteString(detailField("User", server.User))
	b.WriteString(detailField("Port", portText))
	b.WriteString(detailField("Key", serverKey))
	// Tags render as colored chips, so they bypass detailField's primary-color wrap.
	b.WriteString(padTagged("  ["+colorSecondary+"]Tags:[-]", detailLabelWidth) + renderTagChips(server.Tags) + "\n")
	b.WriteString(detailField("Pinned", pinnedStr))
	b.WriteString(detailField("Last SSH", lastSeen))
	b.WriteString(detailField("SSH Count", fmt.Sprintf("%d", server.SSHCount)))

	// Advanced settings: render each non-empty group under its own header so the
	// (large) SSH config surface stays scannable, mirroring lazytmux's details.
	for _, group := range serverDetailGroups(server) {
		hasValue := false
		for _, f := range group.fields {
			if f.value != "" {
				hasValue = true
				break
			}
		}
		if !hasValue {
			continue
		}
		b.WriteString("\n[" + colorTitle + "::b]" + group.name + "[-]\n")
		for _, f := range group.fields {
			if f.value != "" {
				b.WriteString(detailField(f.name, f.value))
			}
		}
	}

	return b.String()
}

func (sd *ServerDetails) ShowEmpty() {
	sd.TextView.SetText("[" + colorSecondary + "]No servers match the current filter.[-]")
}
