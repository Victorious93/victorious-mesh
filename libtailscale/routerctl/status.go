// Copyright (c) Victorious Mesh authors
// SPDX-License-Identifier: BSD-3-Clause

package routerctl

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"
)

// Status is the read-only dashboard snapshot. Each section is filled
// independently; a section the login may not read is reported in Errors
// instead of failing the whole snapshot.
type Status struct {
	Board      *Board            `json:"board,omitempty"`
	System     *SystemInfo       `json:"system,omitempty"`
	Interfaces []Interface       `json:"interfaces,omitempty"`
	Errors     map[string]string `json:"errors,omitempty"`
}

// Board is ubus `system board`.
type Board struct {
	Hostname  string `json:"hostname"`
	Model     string `json:"model"`
	BoardName string `json:"board_name"`
	Kernel    string `json:"kernel"`
	Release   struct {
		Distribution string `json:"distribution"`
		Version      string `json:"version"`
		Revision     string `json:"revision"`
		Target       string `json:"target"`
		Description  string `json:"description"`
	} `json:"release"`
}

// SystemInfo is the part of ubus `system info` the dashboard shows.
type SystemInfo struct {
	Uptime int64    `json:"uptime"`
	Load   []uint64 `json:"load"`
	Memory struct {
		Total     uint64 `json:"total"`
		Free      uint64 `json:"free"`
		Available uint64 `json:"available"`
		Buffered  uint64 `json:"buffered"`
		Cached    uint64 `json:"cached"`
	} `json:"memory"`
}

// Interface is one logical interface from `network.interface dump`.
type Interface struct {
	Name   string   `json:"name"`
	Up     bool     `json:"up"`
	Proto  string   `json:"proto"`
	Device string   `json:"device,omitempty"`
	Uptime int64    `json:"uptime,omitempty"`
	IPv4   []string `json:"ipv4,omitempty"`
	IPv6   []string `json:"ipv6,omitempty"`
}

type rawIface struct {
	Interface string `json:"interface"`
	Up        bool   `json:"up"`
	Proto     string `json:"proto"`
	L3Device  string `json:"l3_device"`
	Device    string `json:"device"`
	Uptime    int64  `json:"uptime"`
	V4        []struct {
		Address string `json:"address"`
		Mask    int    `json:"mask"`
	} `json:"ipv4-address"`
	V6 []struct {
		Address string `json:"address"`
		Mask    int    `json:"mask"`
	} `json:"ipv6-address"`
}

func parseInterfaces(data json.RawMessage) ([]Interface, error) {
	var d struct {
		Interface []rawIface `json:"interface"`
	}
	if err := json.Unmarshal(data, &d); err != nil {
		return nil, err
	}
	out := make([]Interface, 0, len(d.Interface))
	for _, r := range d.Interface {
		if r.Interface == "" || r.Interface == "loopback" {
			continue
		}
		dev := r.L3Device
		if dev == "" {
			dev = r.Device
		}
		i := Interface{Name: r.Interface, Up: r.Up, Proto: r.Proto, Device: dev, Uptime: r.Uptime}
		for _, a := range r.V4 {
			i.IPv4 = append(i.IPv4, cidr(a.Address, a.Mask))
		}
		for _, a := range r.V6 {
			i.IPv6 = append(i.IPv6, cidr(a.Address, a.Mask))
		}
		out = append(out, i)
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].Name < out[b].Name })
	return out, nil
}

func cidr(addr string, mask int) string {
	if mask <= 0 {
		return addr
	}
	return addr + "/" + strconv.Itoa(mask)
}

// ReadStatus reads board, system info and interfaces. It fails only when
// the login itself fails; per-section problems go to Status.Errors.
func (c *Client) ReadStatus(ctx context.Context, password string) (Status, error) {
	var st Status
	note := func(section string, err error) {
		if st.Errors == nil {
			st.Errors = map[string]string{}
		}
		if e, ok := err.(*Error); ok {
			st.Errors[section] = e.Message
		} else {
			st.Errors[section] = "unreadable answer"
		}
	}
	fatal := func(err error) bool {
		e, ok := err.(*Error)
		return ok && (e.Stage == StageLogin || e.Stage == StagePin || e.Stage == StageTLS || e.Stage == StageConnect)
	}

	// Log in first so a bad address, certificate or password fails the
	// whole snapshot with one clear reason.
	if !c.LoggedIn() {
		if err := c.Login(ctx, password); err != nil {
			return Status{}, err
		}
	}

	data, err := c.Call(ctx, password, "system", "board", nil)
	if err != nil {
		if fatal(err) {
			return Status{}, err
		}
		note("board", err)
	} else {
		var b Board
		if json.Unmarshal(data, &b) == nil {
			st.Board = &b
		} else {
			note("board", nil)
		}
	}

	if data, err := c.Call(ctx, password, "system", "info", nil); err != nil {
		if fatal(err) {
			return Status{}, err
		}
		note("system", err)
	} else {
		var s SystemInfo
		if json.Unmarshal(data, &s) == nil {
			st.System = &s
		} else {
			note("system", nil)
		}
	}

	if data, err := c.Call(ctx, password, "network.interface", "dump", nil); err != nil {
		if fatal(err) {
			return Status{}, err
		}
		note("interfaces", err)
	} else if ifs, perr := parseInterfaces(data); perr == nil {
		st.Interfaces = ifs
	} else {
		note("interfaces", nil)
	}
	return st, nil
}
