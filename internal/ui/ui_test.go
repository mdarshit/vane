package ui

import (
	"strings"
	"testing"

	"github.com/mdarshit/vane/internal/speedtest"
	"github.com/mdarshit/vane/internal/weather"
)

func TestWeatherPlainOutputIsConcise(t *testing.T) {
	r := Renderer{Width: 80, Unicode: false}
	f := weather.Forecast{Location: weather.Location{Name: "Tokyo, Japan"}, Current: weather.Current{Time: "2026-07-26T14:32", Temperature: 24, FeelsLike: 25, Humidity: 61, WeatherCode: 2, WindSpeed: 12}, Hourly: []weather.Hour{{Time: "2026-07-26T14:00", Temperature: 24, RainChance: 5}}, Daily: []weather.Day{{Date: "2026-07-26", WeatherCode: 2, Min: 18, Max: 26, RainChance: 10, Sunrise: "2026-07-26T04:44", Sunset: "2026-07-26T18:51"}}}
	got := r.Weather(f)
	for _, want := range []string{"Tokyo, Japan", "24°", "Partly cloudy", "7-DAY OUTLOOK", "sunrise 04:44"} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "\x1b[") {
		t.Fatal("plain output contains ANSI escape")
	}
}
func TestSpeedDashboardPlainOutput(t *testing.T) {
	r := Renderer{Width: 72, Unicode: false}
	got := r.Speed(speedtest.Result{LatencyMS: 18.4, JitterMS: 2.1, DownloadMbps: 286.7, UploadMbps: 42.3, DownloadBytes: 180_000_000, UploadBytes: 26_000_000, DurationSeconds: 5})
	for _, want := range []string{"NETWORK", "18.4 ms", "DOWNLOAD", "286.7 Mb/s", "UPLOAD", "42.3 Mb/s", "180.0 MB down"} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "\x1b[") {
		t.Fatal("plain output contains ANSI escape")
	}
}

func TestLoadingWeatherPlainOutputHasNoTerminalControls(t *testing.T) {
	r := Renderer{Width: 80, Unicode: true}
	got := r.LoadingWeather(2, "Tokyo\x1b[31m")
	if strings.ContainsRune(got, '\x1b') {
		t.Fatalf("plain loading output contains ANSI escape: %q", got)
	}
	if !strings.Contains(got, "reading Tokyo[31m") {
		t.Fatalf("unexpected loading output: %q", got)
	}
}

func TestSanitizeRemovesControlSequences(t *testing.T) {
	got := sanitize("ok\x1b[31m\x00")
	if strings.ContainsRune(got, '\x1b') || strings.ContainsRune(got, '\x00') {
		t.Fatalf("unsafe output %q", got)
	}
}
