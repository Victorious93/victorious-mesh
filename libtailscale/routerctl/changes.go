// Copyright (c) Victorious Mesh authors
// SPDX-License-Identifier: BSD-3-Clause

package routerctl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Phase 2: the few changes the dashboard can make, and the safety rules
// around them.
//
//   - VPN interfaces only (proto wireguard, openvpn, …) can be brought up or
//     down, at runtime (`network.interface up/down`). Nothing is saved, so a
//     reboot returns the router to its saved settings.
//   - Saved settings (Wi-Fi radio on/off) go through rpcd's apply with
//     rollback: rpcd snapshots the configs, commits, reloads, and restores
//     the snapshot by itself unless Mesh confirms within the timeout. Mesh
//     confirms only after it can read the router again.
//   - Every change is described in plain words first; the app shows the
//     plan and applies only after the owner taps.
//   - Wi-Fi keys and other secrets are never read into results.

// VPNProtos are interface protocols the VPN switch may bring up or down.
var VPNProtos = map[string]bool{
	"wireguard":   true,
	"openvpn":     true,
	"openconnect": true,
	"vpnc":        true,
	"strongswan":  true,
	"pptp":        true,
	"l2tp":        true,
	"sstp":        true,
	"zerotier":    true,
	"tailscale":   true,
}

// IsVPNProto reports whether proto is one the VPN switch may toggle.
func IsVPNProto(proto string) bool { return VPNProtos[strings.ToLower(strings.TrimSpace(proto))] }

var sectionName = regexp.MustCompile(`^[A-Za-z0-9_]{1,64}$`)

// ValidSection reports a safe UCI section / interface name.
func ValidSection(s string) bool { return sectionName.MatchString(s) }

// Radio is one wifi-device with its networks (no keys).
type Radio struct {
	Name     string     `json:"name"`
	Band     string     `json:"band,omitempty"`
	Channel  string     `json:"channel,omitempty"`
	HTMode   string     `json:"htmode,omitempty"`
	Disabled bool       `json:"disabled"`
	Networks []WifiIntf `json:"networks,omitempty"`
}

// WifiIntf is one wifi-iface. Only these fields are ever read out.
type WifiIntf struct {
	Section    string `json:"section"`
	SSID       string `json:"ssid,omitempty"`
	Mode       string `json:"mode,omitempty"`
	Network    string `json:"network,omitempty"`
	Encryption string `json:"encryption,omitempty"`
	Disabled   bool   `json:"disabled"`
}

// FirewallZone and PortForward are read-only in this phase.
type FirewallZone struct {
	Name    string   `json:"name"`
	Input   string   `json:"input,omitempty"`
	Output  string   `json:"output,omitempty"`
	Forward string   `json:"forward,omitempty"`
	Masq    bool     `json:"masq,omitempty"`
	Network []string `json:"network,omitempty"`
}

type PortForward struct {
	Section  string `json:"section"`
	Name     string `json:"name,omitempty"`
	Proto    string `json:"proto,omitempty"`
	SrcDPort string `json:"src_dport,omitempty"`
	DestIP   string `json:"dest_ip,omitempty"`
	DestPort string `json:"dest_port,omitempty"`
	Enabled  bool   `json:"enabled"`
}

type Firewall struct {
	Zones    []FirewallZone `json:"zones,omitempty"`
	Forwards []PortForward  `json:"forwards,omitempty"`
}

// Controls is what the dashboard can show switches for.
type Controls struct {
	VPN      []Interface       `json:"vpn,omitempty"`
	Radios   []Radio           `json:"radios,omitempty"`
	Firewall *Firewall         `json:"firewall,omitempty"`
	Errors   map[string]string `json:"errors,omitempty"`
}

// uciValues is `uci get {config}` → {"values": {section: {".type":…, opt: string|[]string}}}.
type uciValues map[string]map[string]json.RawMessage

func (c *Client) uciGet(ctx context.Context, password, config string) (uciValues, error) {
	data, err := c.Call(ctx, password, "uci", "get", map[string]any{"config": config})
	if err != nil {
		return nil, err
	}
	var v struct {
		Values uciValues `json:"values"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, errAt(StageCall, "uci.get %s: unreadable answer", config)
	}
	return v.Values, nil
}

func optString(sec map[string]json.RawMessage, k string) string {
	raw, ok := sec[k]
	if !ok {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var l []string
	if json.Unmarshal(raw, &l) == nil {
		return strings.Join(l, " ")
	}
	return ""
}

func optList(sec map[string]json.RawMessage, k string) []string {
	raw, ok := sec[k]
	if !ok {
		return nil
	}
	var l []string
	if json.Unmarshal(raw, &l) == nil {
		return l
	}
	var s string
	if json.Unmarshal(raw, &s) == nil && s != "" {
		return strings.Fields(s)
	}
	return nil
}

func optBool(sec map[string]json.RawMessage, k string, def bool) bool {
	switch optString(sec, k) {
	case "1", "on", "true", "yes", "enabled":
		return true
	case "0", "off", "false", "no", "disabled":
		return false
	}
	return def
}

func secType(sec map[string]json.RawMessage) string { return optString(sec, ".type") }

func sortedSections(v uciValues) []string {
	names := make([]string, 0, len(v))
	for n := range v {
		names = append(names, n)
	}
	sort.Slice(names, func(a, b int) bool {
		ia, ib := sectionIndex(v[names[a]]), sectionIndex(v[names[b]])
		if ia != ib {
			return ia < ib
		}
		return names[a] < names[b]
	})
	return names
}

func sectionIndex(sec map[string]json.RawMessage) int {
	var i int
	if raw, ok := sec[".index"]; ok && json.Unmarshal(raw, &i) == nil {
		return i
	}
	return 1 << 30
}

func parseWireless(v uciValues) []Radio {
	var radios []Radio
	idx := map[string]int{}
	for _, n := range sortedSections(v) {
		s := v[n]
		if secType(s) != "wifi-device" {
			continue
		}
		idx[n] = len(radios)
		radios = append(radios, Radio{
			Name:     n,
			Band:     optString(s, "band"),
			Channel:  optString(s, "channel"),
			HTMode:   optString(s, "htmode"),
			Disabled: optBool(s, "disabled", false),
		})
	}
	for _, n := range sortedSections(v) {
		s := v[n]
		if secType(s) != "wifi-iface" {
			continue
		}
		i, ok := idx[optString(s, "device")]
		if !ok {
			continue
		}
		// Deliberately not read: key, key1..4, auth_secret, sae_password, password, …
		radios[i].Networks = append(radios[i].Networks, WifiIntf{
			Section:    n,
			SSID:       optString(s, "ssid"),
			Mode:       optString(s, "mode"),
			Network:    optString(s, "network"),
			Encryption: optString(s, "encryption"),
			Disabled:   optBool(s, "disabled", false),
		})
	}
	return radios
}

func parseFirewall(v uciValues) *Firewall {
	fw := &Firewall{}
	for _, n := range sortedSections(v) {
		s := v[n]
		switch secType(s) {
		case "zone":
			fw.Zones = append(fw.Zones, FirewallZone{
				Name:    optString(s, "name"),
				Input:   optString(s, "input"),
				Output:  optString(s, "output"),
				Forward: optString(s, "forward"),
				Masq:    optBool(s, "masq", false),
				Network: optList(s, "network"),
			})
		case "redirect":
			fw.Forwards = append(fw.Forwards, PortForward{
				Section:  n,
				Name:     optString(s, "name"),
				Proto:    optString(s, "proto"),
				SrcDPort: optString(s, "src_dport"),
				DestIP:   optString(s, "dest_ip"),
				DestPort: optString(s, "dest_port"),
				Enabled:  optBool(s, "enabled", true),
			})
		}
	}
	return fw
}

// ReadControls reads the VPN interfaces, Wi-Fi radios and firewall
// (read-only). Per-section problems go to Errors.
func (c *Client) ReadControls(ctx context.Context, password string) (Controls, error) {
	var out Controls
	note := func(section string, err error) {
		if out.Errors == nil {
			out.Errors = map[string]string{}
		}
		if e, ok := err.(*Error); ok {
			out.Errors[section] = e.Message
		} else {
			out.Errors[section] = "unreadable answer"
		}
	}
	if !c.LoggedIn() {
		if err := c.Login(ctx, password); err != nil {
			return Controls{}, err
		}
	}
	if data, err := c.Call(ctx, password, "network.interface", "dump", nil); err != nil {
		note("vpn", err)
	} else if ifs, perr := parseInterfaces(data); perr != nil {
		note("vpn", nil)
	} else {
		for _, i := range ifs {
			if IsVPNProto(i.Proto) {
				out.VPN = append(out.VPN, i)
			}
		}
	}
	if v, err := c.uciGet(ctx, password, "wireless"); err != nil {
		note("wifi", err)
	} else {
		out.Radios = parseWireless(v)
	}
	if v, err := c.uciGet(ctx, password, "firewall"); err != nil {
		note("firewall", err)
	} else {
		out.Firewall = parseFirewall(v)
	}
	return out, nil
}

// Change is one requested change, as the app sends it.
type Change struct {
	// Kind: "vpn_up", "vpn_down", "radio_on", "radio_off".
	Kind string `json:"kind"`
	// Target: the interface (vpn_*) or wifi-device section (radio_*).
	Target string `json:"target"`
}

// Plan is the checked change with its plain-words description.
type Plan struct {
	Change      Change `json:"change"`
	Summary     string `json:"summary"`
	Persistent  bool   `json:"persistent"`
	RollbackSec int    `json:"rollback_seconds,omitempty"`
	Warning     string `json:"warning,omitempty"`
}

const radioRollbackSeconds = 60

// ErrNothingToChange: the router is already in the requested state.
var ErrNothingToChange = errors.New("already set")

// PlanChange checks a change against what the router has now and
// describes it. Nothing is changed on the router.
func (c *Client) PlanChange(ctx context.Context, password string, ch Change) (Plan, error) {
	if !ValidSection(ch.Target) {
		return Plan{}, errAt(StageCall, "that name looks wrong")
	}
	switch ch.Kind {
	case "vpn_up", "vpn_down":
		data, err := c.Call(ctx, password, "network.interface", "dump", nil)
		if err != nil {
			return Plan{}, err
		}
		ifs, err := parseInterfaces(data)
		if err != nil {
			return Plan{}, errAt(StageCall, "network.interface dump: unreadable answer")
		}
		for _, i := range ifs {
			if i.Name != ch.Target {
				continue
			}
			if !IsVPNProto(i.Proto) {
				return Plan{}, errAt(StageCall, "%s is a %s interface, not a VPN; only VPN interfaces can be switched", i.Name, i.Proto)
			}
			up := ch.Kind == "vpn_up"
			if i.Up == up {
				return Plan{}, errAt(StageCall, "%s is already %s", i.Name, onOff(up, "up", "down"))
			}
			return Plan{
				Change:  ch,
				Summary: fmt.Sprintf("Bring VPN interface %s (%s) %s now. Not saved: the router's saved setting returns after a reboot.", i.Name, i.Proto, onOff(up, "up", "down")),
			}, nil
		}
		return Plan{}, errAt(StageCall, "the router has no interface named %s", ch.Target)
	case "radio_on", "radio_off":
		v, err := c.uciGet(ctx, password, "wireless")
		if err != nil {
			return Plan{}, err
		}
		for _, r := range parseWireless(v) {
			if r.Name != ch.Target {
				continue
			}
			on := ch.Kind == "radio_on"
			if r.Disabled == !on {
				return Plan{}, errAt(StageCall, "Wi-Fi radio %s is already %s", r.Name, onOff(on, "on", "off"))
			}
			var ssids []string
			for _, n := range r.Networks {
				if n.SSID != "" {
					ssids = append(ssids, n.SSID)
				}
			}
			label := r.Name
			if r.Band != "" {
				label += " (" + r.Band + ")"
			}
			p := Plan{
				Change:      ch,
				Persistent:  true,
				RollbackSec: radioRollbackSeconds,
				Summary: fmt.Sprintf("Turn Wi-Fi radio %s %s and save it. Networks on it: %s. All Wi-Fi on the router restarts for a few seconds.",
					label, onOff(on, "on", "off"), orNone(ssids)),
			}
			p.Warning = fmt.Sprintf("If Mesh cannot reach the router again within %d seconds, the router undoes the change by itself.", radioRollbackSeconds)
			if !on {
				p.Warning += " If this phone is connected to a network on this radio, Mesh cannot confirm and the radio comes back on: make this change from the other band or over the mesh."
			}
			return p, nil
		}
		return Plan{}, errAt(StageCall, "the router has no Wi-Fi radio named %s", ch.Target)
	}
	return Plan{}, errAt(StageCall, "unknown change")
}

func onOff(b bool, yes, no string) string {
	if b {
		return yes
	}
	return no
}

func orNone(l []string) string {
	if len(l) == 0 {
		return "none"
	}
	return strings.Join(l, ", ")
}

// ApplyResult says what happened.
type ApplyResult struct {
	Applied     bool   `json:"applied"`
	Confirmed   bool   `json:"confirmed"`
	RolledBack  bool   `json:"rolled_back,omitempty"`
	Message     string `json:"message"`
	RollbackSec int    `json:"rollback_seconds,omitempty"`
}

// Apply re-plans the change (the router may have changed since the owner
// looked) and performs it. The app calls this only after the owner tapped
// Apply on the plan it showed.
func (c *Client) Apply(ctx context.Context, password string, ch Change) (ApplyResult, error) {
	if !c.applying.CompareAndSwap(false, true) {
		return ApplyResult{}, errAt(StageCall, "another change to this router is still being applied")
	}
	defer c.applying.Store(false)
	plan, err := c.PlanChange(ctx, password, ch)
	if err != nil {
		return ApplyResult{}, err
	}
	switch ch.Kind {
	case "vpn_up", "vpn_down":
		method := strings.TrimPrefix(ch.Kind, "vpn_")
		if _, err := c.Call(ctx, password, "network.interface", method, map[string]any{"interface": ch.Target}); err != nil {
			return ApplyResult{}, err
		}
		return ApplyResult{Applied: true, Confirmed: true, Message: plan.Summary}, nil
	case "radio_on", "radio_off":
		val := onOff(ch.Kind == "radio_off", "1", "0")
		return c.applyUCI(ctx, password, "wireless", ch.Target, map[string]any{"disabled": val}, plan.RollbackSec)
	}
	return ApplyResult{}, errAt(StageCall, "unknown change")
}

// confirmPoll is how often Mesh retries reaching the router after apply.
var confirmPoll = 2 * time.Second

// applyUCI: set → apply(rollback) → read the router again → confirm.
// On a failed set, the pending change is reverted. If the router cannot be
// read again in time, Mesh does not confirm and rpcd restores the old
// settings when its timer runs out.
func (c *Client) applyUCI(ctx context.Context, password, config, section string, values map[string]any, rollbackSec int) (ApplyResult, error) {
	if _, err := c.Call(ctx, password, "uci", "set", map[string]any{"config": config, "section": section, "values": values}); err != nil {
		c.revert(ctx, password, config)
		return ApplyResult{}, err
	}
	c.mu.Lock()
	sid := c.sid
	c.mu.Unlock()
	st, _, code, err := c.rawCall(ctx, sid, "uci", "apply", map[string]any{"rollback": true, "timeout": rollbackSec})
	switch {
	case err != nil:
		c.revert(ctx, password, config)
		return ApplyResult{}, err
	case code != 0 || st == statusPermissionDenied:
		c.revert(ctx, password, config)
		return ApplyResult{}, errAt(StageCall, "the router refused to apply (another change may be waiting to be confirmed, or this login may not change %s)", config)
	case st == 5:
		return ApplyResult{}, errAt(StageCall, "nothing to change")
	case st != statusOK:
		c.revert(ctx, password, config)
		return ApplyResult{}, errAt(StageCall, "uci.apply: %s", statusText(st))
	}

	deadline := time.Now().Add(time.Duration(rollbackSec)*time.Second - 10*time.Second)
	for {
		// Same session: rpcd keeps it across a network reload, and confirm
		// must come from the session that applied.
		if st, _, code, err := c.rawCall(ctx, sid, "system", "board", map[string]any{}); err == nil && code == 0 && st == statusOK {
			st, _, code, err := c.rawCall(ctx, sid, "uci", "confirm", map[string]any{})
			if err == nil && code == 0 && st == statusOK {
				return ApplyResult{Applied: true, Confirmed: true, Message: "Done. Mesh reached the router again and kept the change."}, nil
			}
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			break
		}
		select {
		case <-ctx.Done():
		case <-time.After(confirmPoll):
		}
	}
	return ApplyResult{
		Applied:     true,
		Confirmed:   false,
		RolledBack:  true,
		RollbackSec: rollbackSec,
		Message:     fmt.Sprintf("Mesh could not reach the router again to confirm, so the router will undo the change by itself (within %d seconds of applying).", rollbackSec),
	}, nil
}

func (c *Client) revert(ctx context.Context, password, config string) {
	_, _ = c.Call(ctx, password, "uci", "revert", map[string]any{"config": config})
}
