// Copyright (c) Victorious Mesh authors
// SPDX-License-Identifier: BSD-3-Clause

package routerctl

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeRouter adds uci and interface control to fakeUbus.
type fakeRouter struct {
	mu          sync.Mutex
	radio1Off   bool
	pending     map[string]any // uci set values not yet applied
	pendingSID  string
	applied     bool
	confirmed   bool
	reverted    bool
	ifaceCalls  []string
	unreachable int // system.board fails this many times after apply
	applyStatus int
}

func (r *fakeRouter) handle(sid, obj, fn string, args map[string]any) (bool, int, any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch obj + "." + fn {
	case "network.interface.dump":
		return true, 0, map[string]any{"interface": []any{
			map[string]any{"interface": "lan", "up": true, "proto": "static"},
			map[string]any{"interface": "wg0", "up": false, "proto": "wireguard"},
			map[string]any{"interface": "wan", "up": true, "proto": "dhcp"},
		}}
	case "network.interface.up", "network.interface.down":
		r.ifaceCalls = append(r.ifaceCalls, fn+":"+args["interface"].(string))
		return true, 0, nil
	case "uci.get":
		switch args["config"] {
		case "wireless":
			disabled := "0"
			if r.radio1Off {
				disabled = "1"
			}
			return true, 0, map[string]any{"values": map[string]any{
				"radio0":         map[string]any{".type": "wifi-device", ".index": 0, "band": "2g", "channel": "1"},
				"radio1":         map[string]any{".type": "wifi-device", ".index": 1, "band": "5g", "channel": "36", "disabled": disabled},
				"default_radio0": map[string]any{".type": "wifi-iface", ".index": 2, "device": "radio0", "ssid": "Home", "mode": "ap", "encryption": "sae", "key": "SUPER-SECRET-KEY", "network": "lan"},
				"default_radio1": map[string]any{".type": "wifi-iface", ".index": 3, "device": "radio1", "ssid": "Home5", "mode": "ap", "encryption": "psk2", "key": "OTHER-SECRET", "network": []string{"lan"}},
			}}
		case "firewall":
			return true, 0, map[string]any{"values": map[string]any{
				"zone_lan": map[string]any{".type": "zone", ".index": 0, "name": "lan", "input": "ACCEPT", "output": "ACCEPT", "forward": "ACCEPT", "network": []string{"lan"}},
				"zone_wan": map[string]any{".type": "zone", ".index": 1, "name": "wan", "input": "REJECT", "masq": "1", "network": []string{"wan", "wan6"}},
				"ssh":      map[string]any{".type": "redirect", ".index": 2, "name": "SSH", "proto": "tcp", "src_dport": "2222", "dest_ip": "192.168.1.10", "dest_port": "22"},
				"off":      map[string]any{".type": "redirect", ".index": 3, "name": "Old", "enabled": "0"},
			}}
		}
		return true, 4, nil
	case "uci.set":
		r.pending = args["values"].(map[string]any)
		r.pendingSID = sid
		return true, 0, nil
	case "uci.revert":
		r.pending = nil
		r.reverted = true
		return true, 0, nil
	case "uci.apply":
		if r.applyStatus != 0 {
			return true, r.applyStatus, nil
		}
		if r.pending == nil || sid != r.pendingSID || args["rollback"] != true {
			return true, 5, nil
		}
		r.applied = true
		r.radio1Off = r.pending["disabled"] == "1"
		return true, 0, nil
	case "uci.confirm":
		if !r.applied || sid != r.pendingSID {
			return true, 5, nil
		}
		r.confirmed = true
		return true, 0, nil
	case "system.board":
		if r.applied && r.unreachable > 0 {
			r.unreachable--
			return true, 10, nil
		}
		return false, 0, nil
	}
	return false, 0, nil
}

func newRouterClient(t *testing.T, r *fakeRouter) (*Client, func()) {
	t.Helper()
	f := newFake()
	f.extra = r.handle
	srv := httptest.NewServer(f)
	c, err := NewClient(testTarget(t, srv.URL, ""), nil)
	if err != nil {
		t.Fatal(err)
	}
	return c, srv.Close
}

func TestControlsNeverReadKeys(t *testing.T) {
	r := &fakeRouter{}
	c, done := newRouterClient(t, r)
	defer done()
	ctl, err := c.ReadControls(context.Background(), testPassword)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(ctl)
	if strings.Contains(string(b), "SECRET") {
		t.Fatalf("a Wi-Fi key leaked into the result: %s", b)
	}
	if len(ctl.VPN) != 1 || ctl.VPN[0].Name != "wg0" {
		t.Fatalf("vpn %+v", ctl.VPN)
	}
	if len(ctl.Radios) != 2 || ctl.Radios[0].Name != "radio0" || ctl.Radios[1].Networks[0].SSID != "Home5" || ctl.Radios[1].Networks[0].Network != "lan" {
		t.Fatalf("radios %+v", ctl.Radios)
	}
	fw := ctl.Firewall
	if fw == nil || len(fw.Zones) != 2 || !fw.Zones[1].Masq || len(fw.Zones[1].Network) != 2 || len(fw.Forwards) != 2 || !fw.Forwards[0].Enabled || fw.Forwards[1].Enabled {
		t.Fatalf("firewall %+v", fw)
	}
}

func TestOnlyVPNInterfacesCanBeSwitched(t *testing.T) {
	r := &fakeRouter{}
	c, done := newRouterClient(t, r)
	defer done()
	ctx := context.Background()
	for _, ch := range []Change{{"vpn_down", "lan"}, {"vpn_down", "wan"}, {"vpn_down", "wg0"}, {"vpn_up", "nope"}, {"vpn_up", "bad name"}, {"reboot", "wg0"}} {
		if _, err := c.Apply(ctx, testPassword, ch); err == nil {
			t.Errorf("%+v: expected refusal", ch)
		}
	}
	if len(r.ifaceCalls) != 0 {
		t.Fatalf("interfaces touched: %v", r.ifaceCalls)
	}
	plan, err := c.PlanChange(ctx, testPassword, Change{"vpn_up", "wg0"})
	if err != nil || plan.Persistent || !strings.Contains(plan.Summary, "wg0") {
		t.Fatalf("plan %+v %v", plan, err)
	}
	res, err := c.Apply(ctx, testPassword, Change{"vpn_up", "wg0"})
	if err != nil || !res.Applied {
		t.Fatalf("apply %+v %v", res, err)
	}
	if len(r.ifaceCalls) != 1 || r.ifaceCalls[0] != "up:wg0" {
		t.Fatalf("calls %v", r.ifaceCalls)
	}
}

func TestRadioOffAppliesWithRollbackAndConfirms(t *testing.T) {
	r := &fakeRouter{unreachable: 2}
	c, done := newRouterClient(t, r)
	defer done()
	old := confirmPoll
	confirmPoll = 10 * time.Millisecond
	defer func() { confirmPoll = old }()
	ctx := context.Background()
	plan, err := c.PlanChange(ctx, testPassword, Change{"radio_off", "radio1"})
	if err != nil || !plan.Persistent || plan.RollbackSec != radioRollbackSeconds || !strings.Contains(plan.Summary, "Home5") || plan.Warning == "" {
		t.Fatalf("plan %+v %v", plan, err)
	}
	if r.applied {
		t.Fatal("planning changed the router")
	}
	res, err := c.Apply(ctx, testPassword, Change{"radio_off", "radio1"})
	if err != nil || !res.Applied || !res.Confirmed {
		t.Fatalf("apply %+v %v", res, err)
	}
	if !r.radio1Off || !r.confirmed {
		t.Fatalf("router state off=%v confirmed=%v", r.radio1Off, r.confirmed)
	}
	if _, err := c.PlanChange(ctx, testPassword, Change{"radio_off", "radio1"}); err == nil {
		t.Fatal("already-off radio should be refused")
	}
}

func TestNoConfirmWhenRouterUnreachable(t *testing.T) {
	r := &fakeRouter{unreachable: 1 << 20}
	c, done := newRouterClient(t, r)
	defer done()
	old := confirmPoll
	confirmPoll = 5 * time.Millisecond
	defer func() { confirmPoll = old }()
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	res, err := c.Apply(ctx, testPassword, Change{"radio_off", "radio1"})
	if err != nil {
		t.Fatal(err)
	}
	if r.confirmed || res.Confirmed || !res.RolledBack {
		t.Fatalf("must not confirm: %+v confirmed=%v", res, r.confirmed)
	}
}

func TestApplyRefusedRevertsPending(t *testing.T) {
	r := &fakeRouter{applyStatus: 6}
	c, done := newRouterClient(t, r)
	defer done()
	_, err := c.Apply(context.Background(), testPassword, Change{"radio_off", "radio1"})
	if err == nil || !r.reverted || r.applied {
		t.Fatalf("err=%v reverted=%v applied=%v", err, r.reverted, r.applied)
	}
}
