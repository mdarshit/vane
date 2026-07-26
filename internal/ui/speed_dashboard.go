package ui

import (
	"fmt"
	"math"
	"strings"

	"github.com/mdarshit/vane/internal/speedtest"
)

func (r Renderer) speedDashboard(s speedtest.Result) string {
	width := min(r.Width, 72)
	if width < 52 {
		return r.compactSpeed(s)
	}
	inner := width - 4
	var out strings.Builder
	out.WriteString(r.rule(r.style("◆ NETWORK", "1;36"), r.style("Cloudflare edge", "2"), width))
	out.WriteByte('\n')

	latency := []string{
		r.style("CONNECTION QUALITY", "2"),
		fmt.Sprintf("%s latency     %s jitter", r.style(fmt.Sprintf("%.1f ms", s.LatencyMS), "1;36"), r.style(fmt.Sprintf("%.1f ms", s.JitterMS), "1")),
	}
	out.WriteString(r.box(latency, inner))
	out.WriteByte('\n')
	out.WriteByte('\n')
	out.WriteString(r.throughput("DOWNLOAD", "↓", s.DownloadMbps, "1;32", inner))
	out.WriteByte('\n')
	out.WriteByte('\n')
	out.WriteString(r.throughput("UPLOAD", "↑", s.UploadMbps, "1;33", inner))
	out.WriteByte('\n')
	out.WriteByte('\n')
	out.WriteString(r.style(fmt.Sprintf("Transferred %.1f MB down  ·  %.1f MB up  ·  %.0fs per phase", float64(s.DownloadBytes)/1e6, float64(s.UploadBytes)/1e6, s.DurationSeconds), "2"))
	return out.String()
}

func (r Renderer) compactSpeed(s speedtest.Result) string {
	return fmt.Sprintf("%s\nLatency   %s  %s\nDownload  %s\nUpload    %s\n%s",
		r.style("NETWORK · Cloudflare edge", "1;36"),
		r.style(fmt.Sprintf("%.1f ms", s.LatencyMS), "1"),
		r.style(fmt.Sprintf("· jitter %.1f ms", s.JitterMS), "2"),
		r.style(fmt.Sprintf("%.1f Mb/s", s.DownloadMbps), "1;32"),
		r.style(fmt.Sprintf("%.1f Mb/s", s.UploadMbps), "1;33"),
		r.style(fmt.Sprintf("%.1f MB down · %.1f MB up", float64(s.DownloadBytes)/1e6, float64(s.UploadBytes)/1e6), "2"),
	)
}

func (r Renderer) throughput(label, arrow string, mbps float64, color string, width int) string {
	if !r.Unicode {
		if arrow == "↓" {
			arrow = "v"
		} else {
			arrow = "^"
		}
	}
	barWidth := max(12, width-18)
	bar := r.speedBar(mbps, barWidth, color)
	return fmt.Sprintf("%s %s\n%s  %s", r.style(arrow+" "+label, color), r.style(fmt.Sprintf("%8.1f Mb/s", mbps), "1"), bar, r.style(speedBand(mbps), "2"))
}

func (r Renderer) speedProgress(p speedtest.Progress) string {
	color, arrow := "1;32", "↓"
	if p.Phase == "upload" {
		color, arrow = "1;33", "↑"
	}
	if !r.Unicode {
		if p.Phase == "upload" {
			arrow = "^"
		} else {
			arrow = "v"
		}
	}
	barWidth := 22
	if r.Width < 64 {
		barWidth = 12
	}
	pulse := []string{"◐", "◓", "◑", "◒"}
	if !r.Unicode {
		pulse = []string{"|", "/", "-", "\\"}
	}
	frame := int(p.Remaining.Milliseconds()/100) % len(pulse)
	return fmt.Sprintf("%s %s %-8s %s  %s  %s",
		r.style(pulse[frame], color),
		r.style(arrow, color),
		p.Phase,
		r.speedBar(p.Mbps, barWidth, color),
		r.style(fmt.Sprintf("%7.1f Mb/s", p.Mbps), "1"),
		r.style(fmt.Sprintf("%4.1fs", max(p.Remaining.Seconds(), 0)), "2"),
	)
}

func (r Renderer) speedBar(mbps float64, width int, color string) string {
	// A logarithmic scale keeps both slow and multi-gigabit links expressive.
	fraction := math.Log10(max(mbps, 0)+1) / math.Log10(2001)
	fraction = min(max(fraction, 0), 1)
	filled := int(math.Round(fraction * float64(width)))
	full, empty := "━", "─"
	if !r.Unicode {
		full, empty = "=", "-"
	}
	return r.style(strings.Repeat(full, filled), color) + r.style(strings.Repeat(empty, width-filled), "2")
}

func speedBand(mbps float64) string {
	switch {
	case mbps >= 1000:
		return "multi-gigabit scale"
	case mbps >= 100:
		return "100M                         1G"
	case mbps >= 10:
		return "10M                         100M"
	default:
		return "1M                           10M"
	}
}
