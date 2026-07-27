package ui

import (
	"fmt"
	"strings"
)

func (r Renderer) Landing(version string) string {
	logo := []string{
		"██╗   ██╗ █████╗ ███╗   ██╗███████╗",
		"██║   ██║██╔══██╗████╗  ██║██╔════╝",
		"██║   ██║███████║██╔██╗ ██║█████╗  ",
		"╚██╗ ██╔╝██╔══██║██║╚██╗██║██╔══╝  ",
		" ╚████╔╝ ██║  ██║██║ ╚████║███████╗",
		"  ╚═══╝  ╚═╝  ╚═╝╚═╝  ╚═══╝╚══════╝",
	}
	if !r.Unicode || r.Width < 48 {
		logo = []string{
			"__     ___    _   _ _____",
			"\\ \\   / / |  | | | ____|",
			" \\ \\ / /| |  |  \\| |  _|",
			"  \\ V / | |__| |\\  | |___",
			"   \\_/   \\____/  \\_|_____|",
		}
	}
	var b strings.Builder
	for _, line := range logo {
		b.WriteString(r.style(line, "1;36"))
		b.WriteByte('\n')
	}
	b.WriteByte('\n')
	b.WriteString(r.style("Weather and network speed from your terminal.", "1"))
	b.WriteByte('\n')
	if version != "" && version != "dev" {
		b.WriteString(r.style("v"+version, "2"))
		b.WriteString("\n\n")
	} else {
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "  %s  %s\n", r.style("vane weather", "1;36"), r.style("Show current weather and forecast", "2"))
	fmt.Fprintf(&b, "  %s    %s\n", r.style("vane speed", "1;36"), r.style("Run a network speed test", "2"))
	fmt.Fprintf(&b, "  %s       %s\n", r.style("vane ip", "1;36"), r.style("Show public IP and network info", "2"))
	fmt.Fprintf(&b, "  %s   %s\n", r.style("vane status", "1;36"), r.style("Show network and weather summary", "2"))
	fmt.Fprintf(&b, "  %s     %s\n", r.style("vane ping", "1;36"), r.style("Measure TCP connection latency", "2"))
	fmt.Fprintf(&b, "  %s      %s\n", r.style("vane dns", "1;36"), r.style("Resolve DNS records", "2"))
	fmt.Fprintf(&b, "  %s     %s\n", r.style("vane http", "1;36"), r.style("Check HTTP timing and status", "2"))
	b.WriteByte('\n')
	b.WriteString(r.style("Use vane <command> --help for options.", "2"))
	return b.String()
}
