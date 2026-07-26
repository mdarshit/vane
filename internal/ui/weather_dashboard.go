package ui

import (
	"fmt"
	"math"
	"strings"

	"github.com/mdarshit/vane/internal/weather"
)

type weatherVisual struct {
	color string
	art   []string
}

func (r Renderer) weatherDashboard(f weather.Forecast) string {
	if r.Width < 58 {
		return r.compactWeather(f)
	}
	width := min(r.Width, 82)
	inner := width - 4
	var out strings.Builder

	location := r.style("◆ "+f.Location.Name, "1;36")
	updated := r.style(formatLocalTime(f.Current.Time), "2")
	out.WriteString(r.rule(location, updated, width))
	out.WriteString("\n")

	visual := r.weatherVisual(f.Current.WeatherCode)
	art := make([]string, len(visual.art))
	for i, line := range visual.art {
		art[i] = r.style(line, visual.color)
	}
	condition := weather.Condition(f.Current.WeatherCode)
	info := []string{
		r.style(fmt.Sprintf("%.0f°", f.Current.Temperature), "1;"+tempColor(f.Current.Temperature)) + r.style("  "+condition, "1"),
		r.style(fmt.Sprintf("feels like %.0f°", f.Current.FeelsLike), "2"),
		"",
		r.metric("HUMIDITY", fmt.Sprintf("%d%%", f.Current.Humidity)) + "    " + r.metric("WIND", fmt.Sprintf("%s %.0f km/h", windArrow(f.Current.WindDirection, r.Unicode), f.Current.WindSpeed)),
		r.metric("PRESSURE", fmt.Sprintf("%.0f hPa", f.Current.Pressure)),
	}
	hero := joinColumns(art, info, 4)
	out.WriteString(r.box(hero, inner))

	hours := nextHours(f)
	if len(hours) > 0 {
		out.WriteString("\n")
		out.WriteString(r.section("NEXT 12 HOURS", r.hourlySummary(hours), width))
		out.WriteString("\n")
		out.WriteString(r.hourlyStrip(hours, inner))
	}

	out.WriteString("\n")
	out.WriteString(r.section("7-DAY OUTLOOK", "temperature range", width))
	out.WriteString("\n")
	out.WriteString(r.weeklyForecast(f.Daily, inner))

	today := f.Daily[0]
	footer := fmt.Sprintf("☀ %s sunrise", clock(today.Sunrise)) + "   " + fmt.Sprintf("◐ %s sunset", clock(today.Sunset))
	if !r.Unicode {
		footer = fmt.Sprintf("sunrise %s  ·  sunset %s", clock(today.Sunrise), clock(today.Sunset))
	}
	out.WriteString("\n")
	out.WriteString(r.style(footer, "2"))
	return out.String()
}

func (r Renderer) compactWeather(f weather.Forecast) string {
	var b strings.Builder
	fmt.Fprintln(&b, r.style(f.Location.Name, "1;36")+r.style("  ·  "+formatLocalTime(f.Current.Time), "2"))
	fmt.Fprintln(&b, r.style(fmt.Sprintf("%.0f°C", f.Current.Temperature), "1;"+tempColor(f.Current.Temperature))+"  "+r.style(weather.Condition(f.Current.WeatherCode), "1"))
	fmt.Fprintln(&b, r.style(fmt.Sprintf("Feels %.0f°  ·  %d%% humidity  ·  %s %.0f km/h", f.Current.FeelsLike, f.Current.Humidity, windArrow(f.Current.WindDirection, r.Unicode), f.Current.WindSpeed), "2"))
	b.WriteByte('\n')
	fmt.Fprintln(&b, r.style("FORECAST", "1;36"))
	limit := min(5, len(f.Daily))
	for i := 0; i < limit; i++ {
		d := f.Daily[i]
		b.WriteString(fmt.Sprintf("%-5s %-13s %3.0f°  %3.0f°  %s\n", dayName(d.Date, i), shorten(weather.Condition(d.WeatherCode), 13), d.Min, d.Max, r.rain(d.RainChance)))
	}
	return strings.TrimRight(b.String(), "\n")
}

func (r Renderer) weatherVisual(code int) weatherVisual {
	ascii := map[string][]string{
		"sun":   {"    \\   /    ", "     .-.     ", "  --(   )--  ", "     `-'     ", "    /   \\    "},
		"cloud": {"             ", "     .--.    ", "  .-(    ).  ", " (___.__)__) ", "             "},
		"rain":  {"     .-.     ", "    (   ).   ", "   (___(__)  ", "    ' ' ' '  ", "   ' ' ' '   "},
		"snow":  {"     .-.     ", "    (   ).   ", "   (___(__)  ", "    * * * *  ", "   * * * *   "},
		"storm": {"     .-.     ", "    (   ).   ", "   (___(__)  ", "     /_/     ", "    /_       "},
		"fog":   {"             ", "  _ - _ - _  ", " _ - _ - _ - ", "  _ - _ - _  ", "             "},
	}
	unicode := map[string][]string{
		"sun":   {"    ╲   ╱    ", "     .-.     ", "  ─ (   ) ─  ", "     `-'     ", "    ╱   ╲    "},
		"cloud": {"             ", "     .--.    ", "  .-(    ).  ", " (___.__)__) ", "             "},
		"rain":  {"     .-.     ", "    (   ).   ", "   (___(__)  ", "    ╱ ╱ ╱ ╱  ", "   ╱ ╱ ╱ ╱   "},
		"snow":  {"     .-.     ", "    (   ).   ", "   (___(__)  ", "    *  *  *  ", "   *  *  *   "},
		"storm": {"     .-.     ", "    (   ).   ", "   (___(__)  ", "     ϟ ϟ     ", "    ϟ ϟ      "},
		"fog":   {"             ", "  ─ ─ ─ ─ ─  ", " ─ ─ ─ ─ ─ ─ ", "  ─ ─ ─ ─ ─  ", "             "},
	}
	key, color := "cloud", "1;37"
	switch {
	case code == 0:
		key, color = "sun", "1;33"
	case code <= 3:
		key, color = "cloud", "1;36"
	case code == 45 || code == 48:
		key, color = "fog", "1;37"
	case code >= 51 && code <= 67 || code >= 80 && code <= 82:
		key, color = "rain", "1;34"
	case code >= 71 && code <= 86:
		key, color = "snow", "1;37"
	case code >= 95:
		key, color = "storm", "1;35"
	}
	if r.Unicode {
		return weatherVisual{color, unicode[key]}
	}
	return weatherVisual{color, ascii[key]}
}

func (r Renderer) hourlyStrip(hours []weather.Hour, width int) string {
	count := min(6, len(hours))
	cell := max(8, width/count)
	var times, icons, temps, rain strings.Builder
	for i := 0; i < count; i++ {
		h := hours[i*len(hours)/count]
		times.WriteString(center(hour(h.Time)+":00", cell))
		icon := "·"
		if h.RainChance >= 60 {
			icon = "●"
		} else if h.RainChance >= 25 {
			icon = "◦"
		}
		if !r.Unicode {
			icon = map[bool]string{true: "*", false: "."}[h.RainChance >= 25]
		}
		icons.WriteString(center(r.style(icon, "34"), cell))
		temps.WriteString(center(r.style(fmt.Sprintf("%.0f°", h.Temperature), tempColor(h.Temperature)), cell))
		rain.WriteString(center(r.style(fmt.Sprintf("%d%%", h.RainChance), rainColor(h.RainChance)), cell))
	}
	return r.style(times.String(), "2") + "\n" + icons.String() + "\n" + temps.String() + "\n" + rain.String()
}

func (r Renderer) weeklyForecast(days []weather.Day, width int) string {
	lo, hi := days[0].Min, days[0].Max
	for _, d := range days {
		lo, hi = min(lo, d.Min), max(hi, d.Max)
	}
	barWidth := 18
	if width < 68 {
		barWidth = 12
	}
	var b strings.Builder
	for i, d := range days {
		start := int(math.Round((d.Min - lo) / max(hi-lo, 1) * float64(barWidth-1)))
		end := int(math.Round((d.Max - lo) / max(hi-lo, 1) * float64(barWidth-1)))
		bar := strings.Repeat(" ", start)
		fill := max(1, end-start+1)
		glyph := "━"
		if !r.Unicode {
			glyph = "-"
		}
		bar += r.style(strings.Repeat(glyph, fill), tempColor((d.Min+d.Max)/2))
		bar += strings.Repeat(" ", max(0, barWidth-start-fill))
		line := fmt.Sprintf("%-5s  %-14s %s %s %s  %s", dayName(d.Date, i), shorten(weather.Condition(d.WeatherCode), 14), r.style(fmt.Sprintf("%3.0f°", d.Min), tempColor(d.Min)), bar, r.style(fmt.Sprintf("%3.0f°", d.Max), tempColor(d.Max)), r.rain(d.RainChance))
		b.WriteString(strings.TrimRight(line, " "))
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n")
}

func (r Renderer) box(lines []string, width int) string {
	top, bottom, side := "╭"+strings.Repeat("─", width-2)+"╮", "╰"+strings.Repeat("─", width-2)+"╯", "│"
	if !r.Unicode {
		top, bottom, side = "+"+strings.Repeat("-", width-2)+"+", "+"+strings.Repeat("-", width-2)+"+", "|"
	}
	var b strings.Builder
	fmt.Fprintln(&b, r.style(top, "36"))
	for _, line := range lines {
		padding := max(0, width-4-VisibleWidth(line))
		fmt.Fprintf(&b, "%s %s%s %s\n", r.style(side, "36"), line, strings.Repeat(" ", padding), r.style(side, "36"))
	}
	b.WriteString(r.style(bottom, "36"))
	return b.String()
}

func (r Renderer) rule(left, right string, width int) string {
	gap := max(2, width-VisibleWidth(left)-VisibleWidth(right))
	return left + strings.Repeat(" ", gap) + right
}
func (r Renderer) section(title, note string, width int) string {
	left := r.style("─ "+title+" ", "1;36")
	right := r.style(note, "2")
	gap := max(2, width-VisibleWidth(left)-VisibleWidth(right))
	return left + r.style(strings.Repeat("─", gap), "2") + " " + right
}
func (r Renderer) metric(label, value string) string {
	return r.style(label+" ", "2") + r.style(value, "1")
}
func (r Renderer) rain(chance int) string {
	icon := ""
	if r.Unicode && chance >= 20 {
		icon = "◆ "
	}
	return r.style(icon+fmt.Sprintf("%3d%%", chance), rainColor(chance))
}
func (r Renderer) hourlySummary(hours []weather.Hour) string {
	peak := 0
	for _, h := range hours {
		peak = max(peak, h.RainChance)
	}
	if peak >= 70 {
		return fmt.Sprintf("rain peaks at %d%%", peak)
	}
	if peak >= 30 {
		return fmt.Sprintf("%d%% chance of rain", peak)
	}
	return "mostly dry"
}
func rainColor(chance int) string {
	if chance >= 70 {
		return "1;34"
	}
	if chance >= 30 {
		return "36"
	}
	return "2"
}
func joinColumns(left, right []string, gap int) []string {
	n := max(len(left), len(right))
	leftWidth := 0
	for _, line := range left {
		leftWidth = max(leftWidth, VisibleWidth(line))
	}
	result := make([]string, n)
	for i := range n {
		l, rr := "", ""
		if i < len(left) {
			l = left[i]
		}
		if i < len(right) {
			rr = right[i]
		}
		result[i] = l + strings.Repeat(" ", max(0, leftWidth-VisibleWidth(l)+gap)) + rr
	}
	return result
}
func center(s string, width int) string {
	padding := max(0, width-VisibleWidth(s))
	return strings.Repeat(" ", padding/2) + s + strings.Repeat(" ", padding-padding/2)
}
func shorten(s string, width int) string {
	if len(s) <= width {
		return s
	}
	if width <= 1 {
		return s[:width]
	}
	return s[:width-1] + "…"
}
