package ui

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/mdarshit/vane/internal/netinfo"
	"github.com/mdarshit/vane/internal/speedtest"
	"github.com/mdarshit/vane/internal/weather"
)

type ColorMode string

const (
	ColorAuto   ColorMode = "auto"
	ColorAlways ColorMode = "always"
	ColorNever  ColorMode = "never"
)

type Renderer struct {
	Color   bool
	Unicode bool
	Width   int
}

func New(mode ColorMode, ascii bool) Renderer {
	color := mode == ColorAlways || (mode == ColorAuto && isTerminal() && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb")
	width := 80
	if n, err := strconv.Atoi(os.Getenv("COLUMNS")); err == nil && n >= 40 {
		width = n
	}
	if width > 96 {
		width = 96
	}
	return Renderer{Color: color, Unicode: !ascii, Width: width}
}
func isTerminal() bool {
	s, err := os.Stdout.Stat()
	return err == nil && s.Mode()&os.ModeCharDevice != 0
}
func IsInteractive() bool { return isTerminal() }

func (r Renderer) LoadingWeather(frame int, city string) string {
	glyphs := []string{"·", "☁", "☂", "⚡", "☀"}
	if !r.Unicode {
		glyphs = []string{".", "o", "O", "o"}
	}
	where := "your sky"
	if strings.TrimSpace(city) != "" {
		where = sanitize(city)
	}
	return r.style(glyphs[frame%len(glyphs)], "1;36") + r.style("  reading "+where+"…", "2")
}

const reset = "\x1b[0m"

func (r Renderer) style(s, code string) string {
	s = sanitize(s)
	if !r.Color {
		return s
	}
	return "\x1b[" + code + "m" + s + reset
}
func sanitize(s string) string {
	return strings.Map(func(ch rune) rune {
		if ch == '\n' || ch == '\t' || ch >= ' ' {
			if ch == 0x7f {
				return -1
			}
			return ch
		}
		return -1
	}, s)
}

func (r Renderer) Weather(f weather.Forecast) string { return r.weatherDashboard(f) }
func nextHours(f weather.Forecast) []weather.Hour {
	start := 0
	key := f.Current.Time
	if len(key) >= 13 {
		key = key[:13]
	}
	for i, h := range f.Hourly {
		if strings.HasPrefix(h.Time, key) {
			start = i
			break
		}
	}
	end := min(start+12, len(f.Hourly))
	return f.Hourly[start:end]
}
func (r Renderer) spark(hours []weather.Hour) string {
	glyphs := "._-~=+*#"
	if r.Unicode {
		glyphs = "▁▂▃▄▅▆▇█"
	}
	lo, hi := hours[0].Temperature, hours[0].Temperature
	for _, h := range hours {
		lo = min(lo, h.Temperature)
		hi = max(hi, h.Temperature)
	}
	span := max(hi-lo, 1.0)
	var bars, labels strings.Builder
	for i, h := range hours {
		idx := int((h.Temperature - lo) / span * 7)
		bars.WriteString(r.style(string([]rune(glyphs)[idx]), tempColor(h.Temperature)))
		if i%3 == 0 {
			labels.WriteString(fmt.Sprintf("%02s  ", hour(h.Time)))
		}
	}
	return bars.String() + fmt.Sprintf("  %.0f°–%.0f°", lo, hi) + "\n" + r.style(labels.String(), "2")
}

func (r Renderer) IP(info netinfo.Info) string          { return r.ipDashboard(info) }
func (r Renderer) StatusReport(s StatusReport) string   { return r.statusDashboard(s) }
func (r Renderer) Speed(s speedtest.Result) string      { return r.speedDashboard(s) }
func (r Renderer) Progress(p speedtest.Progress) string { return r.speedProgress(p) }
func (r Renderer) Status(s string) string               { return r.style(s, "2") }
func (r Renderer) Error(err error) string               { return r.style("error: ", "1;31") + sanitize(err.Error()) }

func tempColor(t float64) string {
	switch {
	case t <= 0:
		return "1;36"
	case t <= 12:
		return "36"
	case t <= 22:
		return "32"
	case t <= 30:
		return "33"
	default:
		return "31"
	}
}
func windArrow(deg float64, unicode bool) string {
	if !unicode {
		dirs := []string{"S", "SW", "W", "NW", "N", "NE", "E", "SE"}
		return dirs[int(math.Mod((deg+22.5)/45, 8))]
	}
	dirs := []string{"↓", "↙", "←", "↖", "↑", "↗", "→", "↘"}
	return dirs[int(math.Mod((deg+22.5)/45, 8))]
}
func dayName(s string, i int) string {
	if i == 0 {
		return "Today"
	}
	t, e := time.Parse("2006-01-02", s)
	if e != nil {
		return "?"
	}
	return t.Format("Mon")
}
func formatLocalTime(s string) string {
	t, e := time.Parse("2006-01-02T15:04", s)
	if e != nil {
		return "updated"
	}
	return "updated " + t.Format("15:04")
}
func clock(s string) string {
	if len(s) >= 5 {
		return s[len(s)-5:]
	}
	return s
}
func hour(s string) string {
	if len(s) >= 13 {
		return s[11:13]
	}
	return ""
}
func VisibleWidth(s string) int {
	n := 0
	esc := false
	for _, ch := range s {
		if ch == 0x1b {
			esc = true
			continue
		}
		if esc {
			if unicode.IsLetter(ch) {
				esc = false
			}
			continue
		}
		n++
	}
	return n
}
