package ui

import (
	"fmt"
	"strings"

	"github.com/mdarshit/vane/internal/netinfo"
)

func (r Renderer) ipDashboard(info netinfo.Info) string {
	width := min(r.Width, 72)
	if width < 52 {
		return r.compactIP(info)
	}
	inner := width - 4
	var out strings.Builder
	out.WriteString(r.rule(r.style("◆ IP", "1;36"), r.style("network identity", "2"), width))
	out.WriteByte('\n')
	lines := []string{
		r.metric("ADDRESS", withVersion(info.IP, info.Version)),
		r.metric("ISP", valueOrDash(info.ISP)),
		r.metric("ASN", valueOrDash(info.ASN)),
		r.metric("LOCATION", location(info)),
		r.metric("TIMEZONE", valueOrDash(info.Timezone)),
	}
	out.WriteString(r.box(lines, inner))
	return out.String()
}

func (r Renderer) compactIP(info netinfo.Info) string {
	return fmt.Sprintf("%s\nAddress   %s\nISP       %s\nASN       %s\nLocation  %s\nTimezone  %s",
		r.style("IP", "1;36"),
		r.style(withVersion(info.IP, info.Version), "1"),
		r.style(valueOrDash(info.ISP), "1"),
		r.style(valueOrDash(info.ASN), "1"),
		r.style(location(info), "1"),
		r.style(valueOrDash(info.Timezone), "1"),
	)
}

func withVersion(ip, version string) string {
	if strings.TrimSpace(version) == "" {
		return valueOrDash(ip)
	}
	return fmt.Sprintf("%s  IPv%s", valueOrDash(ip), version)
}

func location(info netinfo.Info) string {
	parts := []string{}
	for _, part := range []string{info.City, info.Region, info.Country} {
		if strings.TrimSpace(part) != "" {
			parts = append(parts, part)
		}
	}
	if len(parts) == 0 {
		return "-"
	}
	return strings.Join(parts, ", ")
}

func valueOrDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}
