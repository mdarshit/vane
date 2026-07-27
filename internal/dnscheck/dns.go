package dnscheck

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"sort"
	"strings"
	"time"
)

type Checker struct{}

type Result struct {
	Name       string   `json:"name"`
	Type       string   `json:"type"`
	Server     string   `json:"server,omitempty"`
	DurationMS float64  `json:"duration_ms"`
	Records    []string `json:"records"`
}

func New() *Checker { return &Checker{} }

func (c *Checker) Lookup(ctx context.Context, name, recordType, server string) (Result, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Result{}, fmt.Errorf("name is required")
	}
	recordType = strings.ToUpper(strings.TrimSpace(recordType))
	if recordType == "" {
		recordType = "A"
	}
	resolver := resolver(server)
	start := time.Now()
	records, err := lookup(ctx, resolver, name, recordType)
	if err != nil {
		return Result{}, err
	}
	sort.Strings(records)
	return Result{Name: name, Type: recordType, Server: strings.TrimSpace(server), DurationMS: float64(time.Since(start).Microseconds()) / 1000, Records: records}, nil
}

func resolver(server string) *net.Resolver {
	server = strings.TrimSpace(server)
	if server == "" {
		return net.DefaultResolver
	}
	if _, _, err := net.SplitHostPort(server); err != nil {
		server = net.JoinHostPort(server, "53")
	}
	return &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
		d := net.Dialer{}
		return d.DialContext(ctx, "udp", server)
	}}
}

func lookup(ctx context.Context, r *net.Resolver, name, recordType string) ([]string, error) {
	switch recordType {
	case "A", "AAAA":
		ips, err := r.LookupIPAddr(ctx, name)
		if err != nil {
			return nil, err
		}
		var records []string
		for _, ip := range ips {
			addr, ok := netip.AddrFromSlice(ip.IP)
			if !ok {
				continue
			}
			if recordType == "A" && addr.Is4() || recordType == "AAAA" && addr.Is6() {
				records = append(records, addr.String())
			}
		}
		return records, nil
	case "CNAME":
		cname, err := r.LookupCNAME(ctx, name)
		if err != nil {
			return nil, err
		}
		return []string{strings.TrimSuffix(cname, ".")}, nil
	case "MX":
		mx, err := r.LookupMX(ctx, name)
		if err != nil {
			return nil, err
		}
		records := make([]string, 0, len(mx))
		for _, r := range mx {
			records = append(records, fmt.Sprintf("%d %s", r.Pref, strings.TrimSuffix(r.Host, ".")))
		}
		return records, nil
	case "NS":
		ns, err := r.LookupNS(ctx, name)
		if err != nil {
			return nil, err
		}
		records := make([]string, 0, len(ns))
		for _, r := range ns {
			records = append(records, strings.TrimSuffix(r.Host, "."))
		}
		return records, nil
	case "TXT":
		return r.LookupTXT(ctx, name)
	default:
		return nil, fmt.Errorf("unsupported record type %q", recordType)
	}
}
