package ui

import (
	"fmt"
	"strings"

	"github.com/mdarshit/vane/internal/dnscheck"
	"github.com/mdarshit/vane/internal/httpcheck"
	"github.com/mdarshit/vane/internal/ping"
)

func (r Renderer) Ping(p ping.Result) string {
	width := min(r.Width, 72)
	loss := 0.0
	if p.Sent > 0 {
		loss = float64(p.Lost) / float64(p.Sent) * 100
	}
	lines := []string{
		r.metric("TARGET", p.Address),
		r.metric("LOSS", fmt.Sprintf("%d/%d  %.0f%%", p.Lost, p.Sent, loss)),
		r.metric("LATENCY", fmt.Sprintf("min %.1f ms  avg %.1f ms  max %.1f ms", p.MinMS, p.AvgMS, p.MaxMS)),
	}
	if width < 52 {
		return strings.Join([]string{r.style("PING", "1;36"), lines[0], lines[1], lines[2]}, "\n")
	}
	return r.rule(r.style("◆ PING", "1;36"), r.style("tcp connect", "2"), width) + "\n" + r.box(lines, width-4)
}

func (r Renderer) DNS(d dnscheck.Result) string {
	width := min(r.Width, 72)
	lines := []string{
		r.metric("NAME", d.Name),
		r.metric("TYPE", d.Type),
		r.metric("TIME", fmt.Sprintf("%.1f ms", d.DurationMS)),
	}
	if d.Server != "" {
		lines = append(lines, r.metric("SERVER", d.Server))
	}
	if len(d.Records) == 0 {
		lines = append(lines, r.style("no records", "2"))
	} else {
		for _, record := range d.Records {
			lines = append(lines, "  "+r.style(record, "1"))
		}
	}
	if width < 52 {
		return r.style("DNS", "1;36") + "\n" + strings.Join(lines, "\n")
	}
	return r.rule(r.style("◆ DNS", "1;36"), r.style("resolver lookup", "2"), width) + "\n" + r.box(lines, width-4)
}

func (r Renderer) HTTP(h httpcheck.Result) string {
	width := min(r.Width, 76)
	lines := []string{
		r.metric("URL", h.URL),
		r.metric("STATUS", h.Status),
		r.metric("TOTAL", fmt.Sprintf("%.1f ms", h.TotalMS)),
		r.metric("FIRST BYTE", fmt.Sprintf("%.1f ms", h.FirstByteMS)),
		r.metric("SIZE", fmt.Sprintf("%.1f KB", float64(h.Bytes)/1000)),
	}
	if h.DNSMS > 0 || h.ConnectMS > 0 || h.TLSMS > 0 {
		lines = append(lines, r.metric("PHASES", fmt.Sprintf("dns %.1f ms  connect %.1f ms  tls %.1f ms", h.DNSMS, h.ConnectMS, h.TLSMS)))
	}
	if width < 56 {
		return r.style("HTTP", "1;36") + "\n" + strings.Join(lines, "\n")
	}
	return r.rule(r.style("◆ HTTP", "1;36"), r.style(h.Method, "2"), width) + "\n" + r.box(lines, width-4)
}
