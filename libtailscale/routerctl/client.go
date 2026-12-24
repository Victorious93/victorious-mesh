// Copyright (c) Victorious Mesh authors
// SPDX-License-Identifier: BSD-3-Clause

package routerctl

import (
	"bytes"
	"context"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// DialFunc dials one route (the app passes a VPN-protected dialer for the
// LAN route and a plain dialer for the mesh route).
type DialFunc func(ctx context.Context, network, address string) (net.Conn, error)

// NullSession is rpcd's unauthenticated session id, used only for login.
const NullSession = "00000000000000000000000000000000"

const (
	maxResponse    = 1 << 20
	sessionSeconds = 300
	requestTimeout = 20 * time.Second
)

// Stage names where a request failed, so the UI can say what to fix.
type Stage string

const (
	StageAddress Stage = "address"
	StageConnect Stage = "connect"
	StageTLS     Stage = "tls"
	StagePin     Stage = "pin"
	StageLogin   Stage = "login"
	StageCall    Stage = "call"
)

// Error is a failure with its stage. Message never contains a password.
type Error struct {
	Stage   Stage
	Message string
}

func (e *Error) Error() string { return string(e.Stage) + ": " + e.Message }

func errAt(s Stage, format string, a ...any) *Error {
	return &Error{Stage: s, Message: fmt.Sprintf(format, a...)}
}

// ErrPinMismatch: the router showed a different certificate than the one saved.
var ErrPinMismatch = errors.New("the router's certificate does not match the saved fingerprint")

var errRedirect = errors.New("redirect refused")

// ubus status codes (libubus enum ubus_msg_status).
var ubusStatus = map[int]string{
	0:  "ok",
	1:  "invalid command",
	2:  "invalid argument",
	3:  "method not found",
	4:  "not found",
	5:  "no data",
	6:  "permission denied",
	7:  "timeout",
	8:  "not supported",
	9:  "unknown error",
	10: "connection failed",
}

const (
	statusOK               = 0
	statusPermissionDenied = 6
	rpcAccessDenied        = -32002
)

// Client is one logged-in (or not yet) router. Safe for concurrent use.
type Client struct {
	p    Parsed
	http *http.Client

	mu      sync.Mutex
	sid     string
	expires time.Time
	now     func() time.Time

	// applying is set while Apply waits to confirm a change; Logout must not
	// destroy that session, or the confirm could never arrive.
	applying atomic.Bool
}

// NewClient builds a client. The target must already be parsed with a pin
// for https.
func NewClient(p Parsed, dial DialFunc) (*Client, error) {
	if p.Scheme == "https" && len(p.Pin) == 0 {
		return nil, errAt(StagePin, "no saved certificate fingerprint")
	}
	if dial == nil {
		dial = (&net.Dialer{}).DialContext
	}
	tr := &http.Transport{
		Proxy:                 nil, // never a system proxy
		DialContext:           dial,
		TLSClientConfig:       pinnedTLS(p.Pin),
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
		MaxIdleConns:          2,
		IdleConnTimeout:       30 * time.Second,
		ForceAttemptHTTP2:     false,
	}
	hc := &http.Client{
		Transport:     tr,
		Timeout:       requestTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return errRedirect },
	}
	return &Client{p: p, http: hc, now: time.Now}, nil
}

// pinnedTLS accepts exactly the pinned leaf certificate. Normal chain
// checks are skipped because home routers use self-signed certificates;
// the pin is the check, and it is mandatory.
func pinnedTLS(pin []byte) *tls.Config {
	if len(pin) == 0 {
		return nil
	}
	want := append([]byte(nil), pin...)
	return &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: true, // replaced by VerifyConnection below
		VerifyConnection: func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 {
				return ErrPinMismatch
			}
			got := Fingerprint(cs.PeerCertificates[0].Raw)
			if subtle.ConstantTimeCompare(got, want) != 1 {
				return ErrPinMismatch
			}
			return nil
		},
	}
}

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Method  string `json:"method"`
	Params  []any  `json:"params"`
}

type rpcResponse struct {
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// rawCall sends one JSON-RPC "call" and returns the ubus status and data.
// rpcCode is non-zero for a JSON-RPC level error.
func (c *Client) rawCall(ctx context.Context, sid, object, method string, args map[string]any) (status int, data json.RawMessage, rpcCode int, err error) {
	if args == nil {
		args = map[string]any{}
	}
	body, err := json.Marshal(rpcRequest{JSONRPC: "2.0", ID: 1, Method: "call", Params: []any{sid, object, method, args}})
	if err != nil {
		return 0, nil, 0, errAt(StageCall, "could not build the request")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.p.Endpoint(), bytes.NewReader(body))
	if err != nil {
		return 0, nil, 0, errAt(StageAddress, "router address looks wrong")
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, 0, classify(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, nil, 0, errAt(StageCall, "router answered HTTP %d at %s (is uhttpd-mod-ubus installed?)", resp.StatusCode, c.p.Path)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if err != nil {
		return 0, nil, 0, classify(err)
	}
	if len(raw) > maxResponse {
		return 0, nil, 0, errAt(StageCall, "router answer is too large")
	}
	var r rpcResponse
	if err := json.Unmarshal(raw, &r); err != nil {
		return 0, nil, 0, errAt(StageCall, "router did not answer with ubus JSON (check the path, usually /ubus)")
	}
	if r.Error != nil {
		return 0, nil, r.Error.Code, nil
	}
	// Legacy POST format: "result": [status, {data}] (data omitted when empty).
	var arr []json.RawMessage
	if err := json.Unmarshal(r.Result, &arr); err != nil || len(arr) == 0 {
		return 0, nil, 0, errAt(StageCall, "router answer had no result")
	}
	if err := json.Unmarshal(arr[0], &status); err != nil {
		return 0, nil, 0, errAt(StageCall, "router answer had no status")
	}
	if len(arr) > 1 {
		data = arr[1]
	}
	return status, data, 0, nil
}

func classify(err error) error {
	switch {
	case errors.Is(err, ErrPinMismatch):
		return errAt(StagePin, "%s", ErrPinMismatch.Error())
	case errors.Is(err, errRedirect):
		return errAt(StageCall, "router answered with a redirect; check the address and path (usually /ubus)")
	case errors.Is(err, context.DeadlineExceeded):
		return errAt(StageConnect, "router did not answer in time")
	}
	var rec tls.RecordHeaderError
	if errors.As(err, &rec) {
		return errAt(StageTLS, "router did not speak HTTPS on that port (try http:// or another port)")
	}
	var cert *tls.CertificateVerificationError
	if errors.As(err, &cert) {
		return errAt(StagePin, "%s", ErrPinMismatch.Error())
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return errAt(StageConnect, "router did not answer in time")
	}
	var op *net.OpError
	if errors.As(err, &op) {
		return errAt(StageConnect, "could not reach the router (%s)", op.Err.Error())
	}
	if e := new(Error); errors.As(err, &e) {
		return e
	}
	return errAt(StageConnect, "could not reach the router")
}

// Login opens a new rpcd session.
func (c *Client) Login(ctx context.Context, password string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.loginLocked(ctx, password)
}

func (c *Client) loginLocked(ctx context.Context, password string) error {
	st, data, code, err := c.rawCall(ctx, NullSession, "session", "login", map[string]any{
		"username": c.p.User,
		"password": password,
		"timeout":  sessionSeconds,
	})
	if err != nil {
		return err
	}
	if code != 0 || st == statusPermissionDenied {
		return errAt(StageLogin, "router refused the login (wrong user name or password, or no rpcd login for this user)")
	}
	if st != statusOK {
		return errAt(StageLogin, "login failed: %s", statusText(st))
	}
	var s struct {
		SID     string `json:"ubus_rpc_session"`
		Timeout int    `json:"timeout"`
		Expires int    `json:"expires"`
	}
	if err := json.Unmarshal(data, &s); err != nil || len(s.SID) != 32 {
		return errAt(StageLogin, "router answered the login without a session")
	}
	life := s.Expires
	if life <= 0 {
		life = s.Timeout
	}
	if life <= 0 {
		life = sessionSeconds
	}
	c.sid = s.SID
	// Renew a little early so a call never races the router's expiry.
	c.expires = c.now().Add(time.Duration(life)*time.Second - 15*time.Second)
	return nil
}

// LoggedIn reports whether a session is held and not near expiry.
func (c *Client) LoggedIn() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.sid != "" && c.now().Before(c.expires)
}

// Call runs object.method with the session, logging in (or again, once,
// after an expired session) with password when needed.
func (c *Client) Call(ctx context.Context, password, object, method string, args map[string]any) (json.RawMessage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	fresh := false
	if c.sid == "" || !c.now().Before(c.expires) {
		if err := c.loginLocked(ctx, password); err != nil {
			return nil, err
		}
		fresh = true
	}
	for {
		st, data, code, err := c.rawCall(ctx, c.sid, object, method, args)
		if err != nil {
			return nil, err
		}
		denied := code == rpcAccessDenied || st == statusPermissionDenied
		if denied && !fresh {
			// Session probably expired on the router: log in once more.
			c.sid = ""
			if err := c.loginLocked(ctx, password); err != nil {
				return nil, err
			}
			fresh = true
			continue
		}
		switch {
		case denied:
			return nil, errAt(StageCall, "%s.%s: this login is not allowed to do that (rpcd ACL)", object, method)
		case code != 0:
			return nil, errAt(StageCall, "%s.%s: JSON-RPC error %d", object, method, code)
		case st != statusOK:
			return nil, errAt(StageCall, "%s.%s: %s", object, method, statusText(st))
		}
		return data, nil
	}
}

// Logout ends the session on the router (best effort) and forgets it.
func (c *Client) Logout(ctx context.Context) {
	if c.applying.Load() {
		return
	}
	c.mu.Lock()
	sid := c.sid
	c.sid = ""
	c.mu.Unlock()
	if sid != "" {
		_, _, _, _ = c.rawCall(ctx, sid, "session", "destroy", map[string]any{})
	}
	c.http.CloseIdleConnections()
}

func statusText(st int) string {
	if s, ok := ubusStatus[st]; ok {
		return s
	}
	return fmt.Sprintf("status %d", st)
}

// ProbeResult is what the app shows before a fingerprint is saved.
type ProbeResult struct {
	Encrypted   bool   `json:"encrypted"`
	Fingerprint string `json:"fingerprint,omitempty"`
	Subject     string `json:"subject,omitempty"`
	Issuer      string `json:"issuer,omitempty"`
	NotAfter    string `json:"not_after,omitempty"`
	SelfSigned  bool   `json:"self_signed,omitempty"`
	Matches     bool   `json:"matches_saved,omitempty"`
}

// Probe connects without sending anything but a TLS handshake (no request,
// no user name, no password) and reports the certificate to pin. For
// http:// it only checks that the port accepts connections.
func Probe(ctx context.Context, p Parsed, dial DialFunc) (ProbeResult, error) {
	if dial == nil {
		dial = (&net.Dialer{}).DialContext
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	conn, err := dial(ctx, "tcp", p.HostPort())
	if err != nil {
		return ProbeResult{}, classify(err)
	}
	defer conn.Close()
	if p.Scheme == "http" {
		return ProbeResult{Encrypted: false}, nil
	}
	var leaf *x509.Certificate
	tc := tls.Client(conn, &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: true, // nothing is sent; we only read the certificate
		VerifyConnection: func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) > 0 {
				leaf = cs.PeerCertificates[0]
			}
			return nil
		},
	})
	if err := tc.HandshakeContext(ctx); err != nil {
		var rec tls.RecordHeaderError
		if errors.As(err, &rec) {
			return ProbeResult{}, errAt(StageTLS, "router did not speak HTTPS on that port (try http:// or another port)")
		}
		return ProbeResult{}, errAt(StageTLS, "TLS handshake failed")
	}
	_ = tc.Close()
	if leaf == nil {
		return ProbeResult{}, errAt(StageTLS, "router sent no certificate")
	}
	fp := Fingerprint(leaf.Raw)
	r := ProbeResult{
		Encrypted:   true,
		Fingerprint: FormatPin(fp),
		Subject:     leaf.Subject.String(),
		Issuer:      leaf.Issuer.String(),
		NotAfter:    leaf.NotAfter.UTC().Format(time.RFC3339),
		SelfSigned:  bytes.Equal(leaf.RawIssuer, leaf.RawSubject),
	}
	if len(p.Pin) > 0 {
		r.Matches = subtle.ConstantTimeCompare(fp, p.Pin) == 1
	}
	return r, nil
}
