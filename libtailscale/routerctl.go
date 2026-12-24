// Copyright (c) Victorious Mesh authors
// SPDX-License-Identifier: BSD-3-Clause

package libtailscale

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"net"
	"sync"
	"time"

	"github.com/tailscale/tailscale-android/libtailscale/routerctl"
)

// Router dashboard (phase 1, read-only): gomobile wrappers over package
// routerctl. Every function takes and returns JSON strings. Passwords are
// passed in per call from the app's encrypted store and never logged,
// stored here or returned.

var routerClients struct {
	mu sync.Mutex
	m  map[string]*routerctl.Client
}

type routerResult struct {
	OK       bool                   `json:"ok"`
	Stage    string                 `json:"stage,omitempty"`
	Error    string                 `json:"error,omitempty"`
	Probe    *routerctl.ProbeResult `json:"probe,omitempty"`
	Status   *routerctl.Status      `json:"status,omitempty"`
	Controls *routerctl.Controls    `json:"controls,omitempty"`
	Plan     *routerctl.Plan        `json:"plan,omitempty"`
	Applied  *routerctl.ApplyResult `json:"applied,omitempty"`
}

func routerJSON(r routerResult) string {
	b, err := json.Marshal(r)
	if err != nil {
		return `{"ok":false,"stage":"call","error":"could not encode the result"}`
	}
	return string(b)
}

func routerFail(err error) string {
	if e, ok := err.(*routerctl.Error); ok {
		return routerJSON(routerResult{Stage: string(e.Stage), Error: e.Message})
	}
	return routerJSON(routerResult{Stage: string(routerctl.StageAddress), Error: err.Error()})
}

// routerDial: the LAN route leaves outside the VPN (a protected socket on
// the phone's own network, like Wake-on-LAN); the mesh route is a normal
// socket, so it enters the VPN like other app traffic.
func routerDial(r routerctl.Route) routerctl.DialFunc {
	if r == routerctl.RouteLAN {
		return protectedDial
	}
	return (&net.Dialer{}).DialContext
}

func parseRouterTarget(targetJSON string, requirePin bool) (routerctl.Parsed, error) {
	var t routerctl.Target
	if err := json.Unmarshal([]byte(targetJSON), &t); err != nil {
		return routerctl.Parsed{}, &routerctl.Error{Stage: routerctl.StageAddress, Message: "router settings are unreadable"}
	}
	return routerctl.Parse(t, requirePin)
}

func routerKey(p routerctl.Parsed) string {
	return string(p.Route) + "|" + p.Endpoint() + "|" + p.User + "|" + hex.EncodeToString(p.Pin)
}

func routerClient(p routerctl.Parsed) (*routerctl.Client, error) {
	routerClients.mu.Lock()
	defer routerClients.mu.Unlock()
	if routerClients.m == nil {
		routerClients.m = map[string]*routerctl.Client{}
	}
	k := routerKey(p)
	if c := routerClients.m[k]; c != nil {
		return c, nil
	}
	c, err := routerctl.NewClient(p, routerDial(p.Route))
	if err != nil {
		return nil, err
	}
	routerClients.m[k] = c
	return c, nil
}

// RouterProbe reads the router's certificate (https) or checks the port
// (http) without sending a request, user name or password.
func RouterProbe(targetJSON string) string {
	p, err := parseRouterTarget(targetJSON, false)
	if err != nil {
		return routerFail(err)
	}
	pr, err := routerctl.Probe(context.Background(), p, routerDial(p.Route))
	if err != nil {
		return routerFail(err)
	}
	return routerJSON(routerResult{OK: true, Probe: &pr})
}

// RouterStatus logs in when needed and reads the read-only status snapshot.
func RouterStatus(targetJSON, password string) string {
	p, err := parseRouterTarget(targetJSON, true)
	if err != nil {
		return routerFail(err)
	}
	c, err := routerClient(p)
	if err != nil {
		return routerFail(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	st, err := c.ReadStatus(ctx, password)
	if err != nil {
		return routerFail(err)
	}
	return routerJSON(routerResult{OK: true, Status: &st})
}

func routerSession(targetJSON string) (*routerctl.Client, error) {
	p, err := parseRouterTarget(targetJSON, true)
	if err != nil {
		return nil, err
	}
	return routerClient(p)
}

func parseRouterChange(changeJSON string) (routerctl.Change, error) {
	var ch routerctl.Change
	if err := json.Unmarshal([]byte(changeJSON), &ch); err != nil {
		return ch, &routerctl.Error{Stage: routerctl.StageCall, Message: "change is unreadable"}
	}
	return ch, nil
}

// RouterControls reads VPN interfaces, Wi-Fi radios (never their keys)
// and the firewall (read-only).
func RouterControls(targetJSON, password string) string {
	c, err := routerSession(targetJSON)
	if err != nil {
		return routerFail(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	ctl, err := c.ReadControls(ctx, password)
	if err != nil {
		return routerFail(err)
	}
	return routerJSON(routerResult{OK: true, Controls: &ctl})
}

// RouterPlan checks a change and describes it. Nothing changes on the router.
func RouterPlan(targetJSON, password, changeJSON string) string {
	c, err := routerSession(targetJSON)
	if err != nil {
		return routerFail(err)
	}
	ch, err := parseRouterChange(changeJSON)
	if err != nil {
		return routerFail(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	plan, err := c.PlanChange(ctx, password, ch)
	if err != nil {
		return routerFail(err)
	}
	return routerJSON(routerResult{OK: true, Plan: &plan})
}

// RouterApply makes the change. The app calls it only after the owner
// tapped Apply on the plan from RouterPlan; the change is checked again
// against the router first.
func RouterApply(targetJSON, password, changeJSON string) string {
	c, err := routerSession(targetJSON)
	if err != nil {
		return routerFail(err)
	}
	ch, err := parseRouterChange(changeJSON)
	if err != nil {
		return routerFail(err)
	}
	// Longer than the longest rollback window, so Mesh keeps trying to
	// confirm until shortly before the router would undo the change.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	res, err := c.Apply(ctx, password, ch)
	if err != nil {
		return routerFail(err)
	}
	return routerJSON(routerResult{OK: true, Applied: &res})
}

// RouterLogout ends the session for this router, if one is held.
func RouterLogout(targetJSON string) {
	p, err := parseRouterTarget(targetJSON, false)
	if err != nil {
		return
	}
	routerClients.mu.Lock()
	k := routerKey(p)
	c := routerClients.m[k]
	delete(routerClients.m, k)
	routerClients.mu.Unlock()
	if c != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		c.Logout(ctx)
	}
}

// RouterLogoutAll ends every held session (the app calls this when the
// dashboard closes or a router is deleted).
func RouterLogoutAll() {
	routerClients.mu.Lock()
	cs := routerClients.m
	routerClients.m = nil
	routerClients.mu.Unlock()
	for _, c := range cs {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		c.Logout(ctx)
		cancel()
	}
}
