// Copyright (c) Victorious Mesh authors
// SPDX-License-Identifier: BSD-3-Clause

package routerctl

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const testPassword = "s3cret-pw"

type fakeUbus struct {
	mu        sync.Mutex
	requests  atomic.Int64
	logins    atomic.Int64
	sessions  map[string]bool
	expireOne bool // deny the first authenticated call once (expired session)
	denyIface bool // ACL refuses network.interface
	lastBody  string
	// extra handles calls the base fake does not know.
	extra func(sid, obj, fn string, args map[string]any) (handled bool, status int, data any)
}

func newFake() *fakeUbus { return &fakeUbus{sessions: map[string]bool{}} }

func (f *fakeUbus) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.requests.Add(1)
	if r.URL.Path != "/ubus" || r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	var req struct {
		JSONRPC string            `json:"jsonrpc"`
		ID      int               `json:"id"`
		Method  string            `json:"method"`
		Params  []json.RawMessage `json:"params"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.JSONRPC != "2.0" || req.Method != "call" || len(req.Params) != 4 {
		writeJSON(w, map[string]any{"jsonrpc": "2.0", "id": req.ID, "error": map[string]any{"code": -32700, "message": "Parse error"}})
		return
	}
	var sid, obj, fn string
	json.Unmarshal(req.Params[0], &sid)
	json.Unmarshal(req.Params[1], &obj)
	json.Unmarshal(req.Params[2], &fn)
	var args map[string]any
	json.Unmarshal(req.Params[3], &args)
	f.mu.Lock()
	f.lastBody = string(req.Params[3])
	f.mu.Unlock()
	result := func(status int, data any) {
		res := []any{status}
		if data != nil {
			res = append(res, data)
		}
		writeJSON(w, map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": res})
	}
	if obj == "session" && fn == "login" {
		f.logins.Add(1)
		if sid != NullSession || args["username"] != "root" || args["password"] != testPassword {
			result(6, nil)
			return
		}
		id := strings.Repeat("a", 31) + string(rune('0'+f.logins.Load()%10))
		f.mu.Lock()
		f.sessions[id] = true
		f.mu.Unlock()
		result(0, map[string]any{"ubus_rpc_session": id, "timeout": 300, "expires": 299, "acls": map[string]any{}, "data": map[string]any{"username": "root"}})
		return
	}
	f.mu.Lock()
	ok := f.sessions[sid]
	if ok && f.expireOne {
		f.expireOne = false
		delete(f.sessions, sid)
		ok = false
	}
	f.mu.Unlock()
	if !ok {
		writeJSON(w, map[string]any{"jsonrpc": "2.0", "id": req.ID, "error": map[string]any{"code": -32002, "message": "Access denied"}})
		return
	}
	if f.extra != nil {
		if handled, st, data := f.extra(sid, obj, fn, args); handled {
			result(st, data)
			return
		}
	}
	switch obj + "." + fn {
	case "system.board":
		result(0, map[string]any{"hostname": "MX5500", "model": "Linksys MX5500", "board_name": "linksys,mx5500", "kernel": "6.6.1",
			"release": map[string]any{"distribution": "OpenWrt", "version": "24.10.0", "revision": "r1", "target": "ipq807x/generic", "description": "OpenWrt 24.10.0"}})
	case "system.info":
		result(0, map[string]any{"uptime": 3600, "load": []int{1, 2, 3}, "memory": map[string]any{"total": 1000, "free": 400, "available": 600}})
	case "network.interface.dump":
		if f.denyIface {
			writeJSON(w, map[string]any{"jsonrpc": "2.0", "id": req.ID, "error": map[string]any{"code": -32002, "message": "Access denied"}})
			return
		}
		result(0, map[string]any{"interface": []any{
			map[string]any{"interface": "wan", "up": true, "proto": "dhcp", "l3_device": "eth0", "ipv4-address": []any{map[string]any{"address": "203.0.113.5", "mask": 24}}},
			map[string]any{"interface": "loopback", "up": true, "proto": "static"},
			map[string]any{"interface": "lan", "up": true, "proto": "static", "device": "br-lan", "ipv4-address": []any{map[string]any{"address": "192.168.1.1", "mask": 24}}},
			map[string]any{"interface": "wg0", "up": false, "proto": "wireguard"},
		}})
	case "session.destroy":
		f.mu.Lock()
		delete(f.sessions, sid)
		f.mu.Unlock()
		result(0, nil)
	default:
		result(3, nil)
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func testTarget(t *testing.T, srvURL string, pin string) Parsed {
	t.Helper()
	p, err := parse(Target{URL: srvURL + "/ubus", Route: RouteLAN, Username: "root", PinSHA256: pin}, pin != "" || strings.HasPrefix(srvURL, "http://"), true)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return p
}

func TestParseRules(t *testing.T) {
	good := []Target{
		{URL: "https://192.168.1.1", Route: RouteLAN, Username: "root"},
		{URL: "192.168.1.1", Route: RouteLAN, Username: "root"},
		{URL: "http://10.0.0.1:8080/ubus", Route: RouteLAN, Username: "root"},
		{URL: "https://100.64.0.7", Route: RouteMesh, Username: "root"},
		{URL: "https://[fd00::1]", Route: RouteMesh, Username: "root"},
		{URL: "http://169.254.1.1", Route: RouteLAN, Username: "root"},
	}
	for _, tg := range good {
		if _, err := Parse(tg, false); err != nil {
			t.Errorf("%q: unexpected error %v", tg.URL, err)
		}
	}
	bad := []Target{
		{URL: "https://router.lan", Route: RouteLAN, Username: "root"},
		{URL: "https://8.8.8.8", Route: RouteLAN, Username: "root"},
		{URL: "https://100.64.0.7", Route: RouteLAN, Username: "root"},
		{URL: "https://127.0.0.1", Route: RouteLAN, Username: "root"},
		{URL: "https://root:pw@192.168.1.1", Route: RouteLAN, Username: "root"},
		{URL: "https://192.168.1.1/ubus?x=1", Route: RouteLAN, Username: "root"},
		{URL: "ftp://192.168.1.1", Route: RouteLAN, Username: "root"},
		{URL: "https://192.168.1.1:0", Route: RouteLAN, Username: "root"},
		{URL: "https://192.168.1.1", Route: "wifi", Username: "root"},
		{URL: "https://192.168.1.1", Route: RouteLAN, Username: ""},
		{URL: "https://[fe80::1%25wlan0]", Route: RouteLAN, Username: "root"},
		{URL: "https://192.168.1.1/../x", Route: RouteLAN, Username: "root"},
		{URL: "https://255.255.255.255", Route: RouteLAN, Username: "root"},
	}
	for _, tg := range bad {
		if _, err := Parse(tg, false); err == nil {
			t.Errorf("%q route %q: expected an error", tg.URL, tg.Route)
		}
	}
	p, _ := Parse(Target{URL: "192.168.1.1", Route: RouteLAN, Username: "root"}, false)
	if p.Endpoint() != "https://192.168.1.1:443/ubus" {
		t.Errorf("endpoint = %q", p.Endpoint())
	}
	if _, err := Parse(Target{URL: "https://192.168.1.1", Route: RouteLAN, Username: "root"}, true); err == nil {
		t.Error("https without a pin must be refused when a pin is required")
	}
	if _, err := Parse(Target{URL: "http://192.168.1.1", Route: RouteLAN, Username: "root"}, true); err != nil {
		t.Errorf("http needs no pin: %v", err)
	}
}

func TestPinFormat(t *testing.T) {
	raw := Fingerprint([]byte("x"))
	s := FormatPin(raw)
	if len(s) != 95 || strings.ToUpper(s) != s {
		t.Fatalf("format %q", s)
	}
	b, err := ParsePin(strings.ToLower(s))
	if err != nil || string(b) != string(raw) {
		t.Fatalf("round trip: %v", err)
	}
	if _, err := ParsePin("abcd"); err == nil {
		t.Fatal("short pin accepted")
	}
}

func TestStatusOverHTTP(t *testing.T) {
	f := newFake()
	srv := httptest.NewServer(f)
	defer srv.Close()
	c, err := NewClient(testTarget(t, srv.URL, ""), nil)
	if err != nil {
		t.Fatal(err)
	}
	st, err := c.ReadStatus(context.Background(), testPassword)
	if err != nil {
		t.Fatal(err)
	}
	if st.Board == nil || st.Board.Hostname != "MX5500" || st.Board.Release.Version != "24.10.0" {
		t.Errorf("board %+v", st.Board)
	}
	if st.System == nil || st.System.Uptime != 3600 || st.System.Memory.Total != 1000 {
		t.Errorf("system %+v", st.System)
	}
	if len(st.Interfaces) != 3 || st.Interfaces[0].Name != "lan" || st.Interfaces[0].Device != "br-lan" ||
		st.Interfaces[0].IPv4[0] != "192.168.1.1/24" || st.Interfaces[1].Name != "wan" || st.Interfaces[2].Up {
		t.Errorf("interfaces %+v", st.Interfaces)
	}
	if got := f.logins.Load(); got != 1 {
		t.Errorf("logins = %d, want 1 (session reused)", got)
	}
	c.Logout(context.Background())
	if c.LoggedIn() {
		t.Error("still logged in after logout")
	}
}

func TestWrongPassword(t *testing.T) {
	srv := httptest.NewServer(newFake())
	defer srv.Close()
	c, _ := NewClient(testTarget(t, srv.URL, ""), nil)
	_, err := c.ReadStatus(context.Background(), "nope")
	e, ok := err.(*Error)
	if !ok || e.Stage != StageLogin {
		t.Fatalf("err = %v", err)
	}
	if strings.Contains(err.Error(), "nope") {
		t.Fatal("password leaked into the error")
	}
}

func TestExpiredSessionLogsInOnce(t *testing.T) {
	f := newFake()
	srv := httptest.NewServer(f)
	defer srv.Close()
	c, _ := NewClient(testTarget(t, srv.URL, ""), nil)
	if err := c.Login(context.Background(), testPassword); err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	f.expireOne = true
	f.mu.Unlock()
	if _, err := c.Call(context.Background(), testPassword, "system", "board", nil); err != nil {
		t.Fatal(err)
	}
	if got := f.logins.Load(); got != 2 {
		t.Fatalf("logins = %d, want 2", got)
	}
}

func TestLocalExpiryRenews(t *testing.T) {
	f := newFake()
	srv := httptest.NewServer(f)
	defer srv.Close()
	c, _ := NewClient(testTarget(t, srv.URL, ""), nil)
	now := time.Unix(1_000_000, 0)
	c.now = func() time.Time { return now }
	if _, err := c.Call(context.Background(), testPassword, "system", "info", nil); err != nil {
		t.Fatal(err)
	}
	now = now.Add(10 * time.Minute)
	if c.LoggedIn() {
		t.Fatal("session should be treated as expired")
	}
	if _, err := c.Call(context.Background(), testPassword, "system", "info", nil); err != nil {
		t.Fatal(err)
	}
	if f.logins.Load() != 2 {
		t.Fatalf("logins = %d", f.logins.Load())
	}
}

func TestACLDeniedSectionIsReportedNotFatal(t *testing.T) {
	f := newFake()
	f.denyIface = true
	srv := httptest.NewServer(f)
	defer srv.Close()
	c, _ := NewClient(testTarget(t, srv.URL, ""), nil)
	st, err := c.ReadStatus(context.Background(), testPassword)
	if err != nil {
		t.Fatal(err)
	}
	if st.Board == nil || st.Interfaces != nil || !strings.Contains(st.Errors["interfaces"], "not allowed") {
		t.Fatalf("status %+v", st)
	}
}

func TestPinnedTLS(t *testing.T) {
	f := newFake()
	srv := httptest.NewTLSServer(f)
	defer srv.Close()

	unpinned := testTargetNoPin(t, srv.URL)
	pr, err := Probe(context.Background(), unpinned, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := FormatPin(Fingerprint(srv.Certificate().Raw))
	if !pr.Encrypted || pr.Fingerprint != want {
		t.Fatalf("probe %+v want %s", pr, want)
	}
	if f.requests.Load() != 0 {
		t.Fatal("probe must not send an HTTP request")
	}
	if _, err := NewClient(unpinned, nil); err == nil {
		t.Fatal("https client without a pin must be refused")
	}

	good, _ := NewClient(testTarget(t, srv.URL, pr.Fingerprint), nil)
	if _, err := good.ReadStatus(context.Background(), testPassword); err != nil {
		t.Fatalf("pinned status: %v", err)
	}

	wrongPin := FormatPin(Fingerprint([]byte("another certificate")))
	pinned := testTarget(t, srv.URL, wrongPin)
	pr2, err := Probe(context.Background(), pinned, nil)
	if err != nil || pr2.Matches {
		t.Fatalf("probe with wrong pin: %+v %v", pr2, err)
	}
	before := f.requests.Load()
	bad, _ := NewClient(pinned, nil)
	_, err = bad.ReadStatus(context.Background(), testPassword)
	e, ok := err.(*Error)
	if !ok || e.Stage != StagePin {
		t.Fatalf("err = %v", err)
	}
	if f.requests.Load() != before {
		t.Fatal("a request (and the password) reached a router with the wrong certificate")
	}
}

func testTargetNoPin(t *testing.T, srvURL string) Parsed {
	t.Helper()
	p, err := parse(Target{URL: srvURL + "/ubus", Route: RouteLAN, Username: "root"}, false, true)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestHTTPSOnPlainPort(t *testing.T) {
	srv := httptest.NewServer(newFake())
	defer srv.Close()
	p := testTargetNoPin(t, strings.Replace(srv.URL, "http://", "https://", 1))
	if _, err := Probe(context.Background(), p, nil); err == nil {
		t.Fatal("probe of a plain HTTP port over https should fail")
	} else if e, ok := err.(*Error); !ok || e.Stage != StageTLS {
		t.Fatalf("err = %v", err)
	}
}

func TestRedirectRefused(t *testing.T) {
	hits := atomic.Int64{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/elsewhere" {
			hits.Add(1)
		}
		http.Redirect(w, r, "/elsewhere", http.StatusTemporaryRedirect)
	}))
	defer srv.Close()
	c, _ := NewClient(testTarget(t, srv.URL, ""), nil)
	_, err := c.ReadStatus(context.Background(), testPassword)
	if err == nil || !strings.Contains(err.Error(), "redirect") {
		t.Fatalf("err = %v", err)
	}
	if hits.Load() != 0 {
		t.Fatal("redirect was followed")
	}
}

func TestNotUbus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("<html>LuCI</html>"))
	}))
	defer srv.Close()
	c, _ := NewClient(testTarget(t, srv.URL, ""), nil)
	_, err := c.ReadStatus(context.Background(), testPassword)
	if err == nil || !strings.Contains(err.Error(), "ubus") {
		t.Fatalf("err = %v", err)
	}
}

func TestLoginRequestShape(t *testing.T) {
	f := newFake()
	srv := httptest.NewServer(f)
	defer srv.Close()
	c, _ := NewClient(testTarget(t, srv.URL, ""), nil)
	if err := c.Login(context.Background(), testPassword); err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	body := f.lastBody
	f.mu.Unlock()
	var args map[string]any
	if err := json.Unmarshal([]byte(body), &args); err != nil {
		t.Fatal(err)
	}
	if args["username"] != "root" || args["timeout"] != float64(sessionSeconds) {
		t.Fatalf("login args %v", args)
	}
}
