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
	OK     bool                   `json:"ok"`
	Stage  string                 `json:"stage,omitempty"`
	Error  string                 `json:"error,omitempty"`
	Probe  *routerctl.ProbeResult `json:"probe,omitempty"`
	Status *routerctl.Status      `json:"status,omitempty"`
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
