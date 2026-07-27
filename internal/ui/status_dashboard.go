package ui

import (
	"fmt"
	"strings"

	"github.com/mdarshit/vane/internal/netinfo"
	"github.com/mdarshit/vane/internal/speedtest"
	"github.com/mdarshit/vane/internal/weather"
)

type StatusReport struct {
	Network netinfo.Info      `json:"network"`
	Weather weather.Forecast  `json:"weather"`
	Speed   *speedtest.Result `json:"speed,omitempty"`
}

func (r Renderer) statusDashboard(s StatusReport) string {
	width := min(r.Width, 76)
	if width < 56 {
		return r.compactStatus(s)
	}
	inner := width - 4
	var out strings.Builder
	out.WriteString(r.rule(r.style("◆ STATUS", "1;36"), r.style("network + weather", "2"), width))
	out.WriteByte('\n')

	network := []string{
		r.metric("IP", withVersion(s.Network.IP, s.Network.Version)),
		r.metric("ISP", valueOrDash(s.Network.ISP)),
		r.metric("LOCATION", location(s.Network)),
	}
	out.WriteString(r.box(network, inner))
	out.WriteString("\n\n")

	condition := weather.Condition(s.Weather.Current.WeatherCode)
	weatherLines := []string{
		r.metric("WEATHER", fmt.Sprintf("%.0f°  %s", s.Weather.Current.Temperature, condition)),
		r.metric("FEELS", fmt.Sprintf("%.0f°", s.Weather.Current.FeelsLike)),
		r.metric("HUMIDITY", fmt.Sprintf("%d%%", s.Weather.Current.Humidity)) + "    " + r.metric("WIND", fmt.Sprintf("%s %.0f km/h", windArrow(s.Weather.Current.WindDirection, r.Unicode), s.Weather.Current.WindSpeed)),
	}
	out.WriteString(r.box(weatherLines, inner))

	if s.Speed != nil {
		out.WriteString("\n\n")
		speedLines := []string{
			r.metric("LATENCY", fmt.Sprintf("%.1f ms", s.Speed.LatencyMS)),
			r.metric("DOWNLOAD", fmt.Sprintf("%.1f Mb/s", s.Speed.DownloadMbps)) + "    " + r.metric("UPLOAD", fmt.Sprintf("%.1f Mb/s", s.Speed.UploadMbps)),
		}
		out.WriteString(r.box(speedLines, inner))
	}
	return out.String()
}

func (r Renderer) compactStatus(s StatusReport) string {
	lines := []string{
		r.style("STATUS", "1;36"),
		"IP        " + r.style(withVersion(s.Network.IP, s.Network.Version), "1"),
		"ISP       " + r.style(valueOrDash(s.Network.ISP), "1"),
		"Location  " + r.style(location(s.Network), "1"),
		"Weather   " + r.style(fmt.Sprintf("%.0f° %s", s.Weather.Current.Temperature, weather.Condition(s.Weather.Current.WeatherCode)), "1"),
		"Feels     " + r.style(fmt.Sprintf("%.0f°", s.Weather.Current.FeelsLike), "1"),
	}
	if s.Speed != nil {
		lines = append(lines,
			"Download  "+r.style(fmt.Sprintf("%.1f Mb/s", s.Speed.DownloadMbps), "1"),
			"Upload    "+r.style(fmt.Sprintf("%.1f Mb/s", s.Speed.UploadMbps), "1"),
		)
	}
	return strings.Join(lines, "\n")
}
