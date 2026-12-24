// Copyright (c) Victorious Mesh authors
// SPDX-License-Identifier: BSD-3-Clause

// Package routerctl talks to an OpenWrt router's ubus JSON-RPC endpoint
// (uhttpd + rpcd, the interface LuCI itself uses). Phase 1 is read-only:
// log in, read board / system / interface status, log out.
//
// Safety rules enforced here, not only in the UI:
//   - The router address must be a literal private, link-local, mesh
//     (100.64.0.0/10) or unique-local IPv6 address. No host names, no public
//     addresses, no user info, query or fragment in the URL.
//   - HTTPS needs a pinned SHA-256 certificate fingerprint. A mismatch stops
//     the connection; it is never retried without the pin or over HTTP.
//   - No redirects are followed and no system proxy is used.
//   - Passwords are never put into errors, logs or results.
package routerctl

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strings"
)

// Route says how the phone reaches the router.
type Route string

const (
	// RouteLAN dials outside the VPN on the phone's own Wi-Fi.
	RouteLAN Route = "lan"
	// RouteMesh dials through the VPN like any other app traffic (a mesh
	// address or a LAN behind a subnet router).
	RouteMesh Route = "mesh"
)

// DefaultPath is uhttpd's usual ubus prefix.
const DefaultPath = "/ubus"

// Target is one saved router, as the app passes it in (JSON).
type Target struct {
	URL       string `json:"url"`
	Route     Route  `json:"route"`
	Username  string `json:"username"`
	PinSHA256 string `json:"pin_sha256,omitempty"`
}

// Parsed is a validated target.
type Parsed struct {
	Scheme string
	Addr   netip.AddrPort
	Path   string
	Route  Route
	User   string
	Pin    []byte // 32 bytes for https, nil for http
}

// Endpoint is the full URL to POST to.
func (p Parsed) Endpoint() string {
	return p.Scheme + "://" + p.Addr.String() + p.Path
}

// HostPort is the address to dial.
func (p Parsed) HostPort() string { return p.Addr.String() }

var (
	mesh4   = netip.MustParsePrefix("100.64.0.0/10")
	ula6    = netip.MustParsePrefix("fc00::/7")
	linkLo4 = netip.MustParsePrefix("169.254.0.0/16")
)

// IsMeshAddr reports a mesh (CGNAT range) address.
func IsMeshAddr(a netip.Addr) bool { return mesh4.Contains(a.Unmap()) }

// AllowedAddr reports whether a router may live at a. Loopback is allowed
// only for tests.
func allowedAddr(a netip.Addr, r Route, loopback bool) error {
	a = a.Unmap()
	if loopback && a.IsLoopback() {
		return nil
	}
	switch {
	case !a.IsValid(), a.IsUnspecified(), a.IsMulticast(), a.IsLoopback():
		return errors.New("router address must be the router's LAN or mesh IP")
	case a.Is4() && a == netip.AddrFrom4([4]byte{255, 255, 255, 255}):
		return errors.New("router address must be the router's LAN or mesh IP")
	case IsMeshAddr(a):
		if r == RouteLAN {
			return errors.New("that is a mesh address; choose \"Over the mesh\"")
		}
		return nil
	case a.Is4() && (a.IsPrivate() || linkLo4.Contains(a)):
		return nil
	case a.Is6() && ula6.Contains(a):
		return nil
	case a.Is6() && a.IsLinkLocalUnicast():
		return errors.New("IPv6 link-local addresses are not supported; use the router's IPv4 or fd.. address")
	default:
		return errors.New("only home-network or mesh addresses are allowed (for example 192.168.1.1)")
	}
}

// Parse validates t. requirePin is false only for Probe.
func Parse(t Target, requirePin bool) (Parsed, error) {
	return parse(t, requirePin, false)
}

func parse(t Target, requirePin, loopback bool) (Parsed, error) {
	var p Parsed
	raw := strings.TrimSpace(t.URL)
	if raw == "" {
		return p, errors.New("router address is empty")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return p, errors.New("router address looks wrong")
	}
	switch u.Scheme {
	case "http", "https":
	default:
		return p, errors.New("router address must start with https:// or http://")
	}
	if u.User != nil {
		return p, errors.New("do not put a user name or password in the address")
	}
	if u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" {
		return p, errors.New("router address must not have ? or # parts")
	}
	host := u.Hostname()
	addr, err := netip.ParseAddr(host)
	if err != nil || addr.Zone() != "" {
		return p, errors.New("use the router's IP address, not a name (for example 192.168.1.1)")
	}
	switch t.Route {
	case RouteLAN, RouteMesh:
	default:
		return p, errors.New("route must be lan or mesh")
	}
	if err := allowedAddr(addr, t.Route, loopback); err != nil {
		return p, err
	}
	port := uint16(443)
	if u.Scheme == "http" {
		port = 80
	}
	if ps := u.Port(); ps != "" {
		var n int
		if _, err := fmt.Sscanf(ps, "%d", &n); err != nil || n < 1 || n > 65535 || fmt.Sprint(n) != ps {
			return p, errors.New("port must be 1–65535")
		}
		port = uint16(n)
	}
	path := u.EscapedPath()
	if path == "" || path == "/" {
		path = DefaultPath
	}
	if !strings.HasPrefix(path, "/") || strings.Contains(path, "..") || len(path) > 64 {
		return p, errors.New("router path looks wrong (usually /ubus)")
	}
	user := strings.TrimSpace(t.Username)
	if user == "" {
		return p, errors.New("user name is empty (usually root)")
	}
	if len(user) > 64 || strings.ContainsAny(user, "\x00\r\n") {
		return p, errors.New("user name looks wrong")
	}
	p = Parsed{Scheme: u.Scheme, Addr: netip.AddrPortFrom(addr.Unmap(), port), Path: path, Route: t.Route, User: user}
	if u.Scheme == "https" {
		pin := strings.TrimSpace(t.PinSHA256)
		if pin == "" {
			if requirePin {
				return p, errors.New("check and save the router's certificate fingerprint first")
			}
		} else {
			b, err := ParsePin(pin)
			if err != nil {
				return p, err
			}
			p.Pin = b
		}
	}
	return p, nil
}

// ParsePin accepts hex with or without ':' separators (as openssl prints it).
func ParsePin(s string) ([]byte, error) {
	clean := strings.NewReplacer(":", "", " ", "").Replace(strings.TrimSpace(s))
	b, err := hex.DecodeString(clean)
	if err != nil || len(b) != sha256.Size {
		return nil, errors.New("certificate fingerprint must be a SHA-256 (64 hex digits)")
	}
	return b, nil
}

// FormatPin prints a fingerprint the way `openssl x509 -fingerprint -sha256` does.
func FormatPin(b []byte) string {
	h := strings.ToUpper(hex.EncodeToString(b))
	var sb strings.Builder
	for i := 0; i < len(h); i += 2 {
		if i > 0 {
			sb.WriteByte(':')
		}
		sb.WriteString(h[i : i+2])
	}
	return sb.String()
}

// Fingerprint is the SHA-256 of a DER certificate.
func Fingerprint(der []byte) []byte {
	s := sha256.Sum256(der)
	return s[:]
}
