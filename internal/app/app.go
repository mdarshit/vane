package app

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/mdarshit/vane/internal/speedtest"
	"github.com/mdarshit/vane/internal/ui"
	"github.com/mdarshit/vane/internal/weather"
)

type BuildInfo struct{ Version, Commit, Date string }
type App struct {
	Out, Err io.Writer
	Weather  *weather.Client
	Speed    *speedtest.Tester
	Build    BuildInfo
}

func New(out, err io.Writer, build BuildInfo) *App {
	return &App{Out: out, Err: err, Weather: weather.NewClient(), Speed: speedtest.New(), Build: build}
}

type options struct {
	city, color, motion string
	ascii, json         bool
	duration            time.Duration
}

func (a *App) Run(ctx context.Context, args []string) int {
	if len(args) == 0 {
		r := ui.New(ui.ColorAuto, false)
		fmt.Fprintln(a.Out, r.Landing(value(a.Build.Version, "dev")))
		return 0
	}
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		a.helpTo(a.Out)
		return 0
	}
	if len(args) == 1 && args[0] == "--version" {
		fmt.Fprintf(a.Out, "vane %s (%s, %s)\n", value(a.Build.Version, "dev"), value(a.Build.Commit, "unknown"), value(a.Build.Date, "unknown"))
		return 0
	}

	command := args[0]
	args = args[1:]
	if command != "weather" && command != "speed" {
		fmt.Fprintf(a.Err, "error: unknown command %q\n", command)
		a.helpTo(a.Err)
		return 2
	}
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		a.commandHelp(a.Out, command)
		return 0
	}

	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	o := options{color: "auto", motion: "auto", duration: 5 * time.Second}
	fs.StringVar(&o.city, "city", "", "weather location (default: detect from IP)")
	fs.StringVar(&o.color, "color", "auto", "color: auto, always, never")
	fs.StringVar(&o.motion, "motion", "auto", "animation: auto, always, never")
	fs.BoolVar(&o.ascii, "ascii", false, "use ASCII-only symbols")
	fs.BoolVar(&o.json, "json", false, "emit stable JSON instead of styled text")
	fs.DurationVar(&o.duration, "duration", 5*time.Second, "duration of each speed phase (1s-60s)")
	if err := fs.Parse(args); err != nil {
		fmt.Fprintln(a.Err, "error:", err)
		fmt.Fprintf(a.Err, "run 'vane %s --help' for usage\n", command)
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintln(a.Err, "error: unexpected argument:", fs.Arg(0))
		return 2
	}
	if o.color != "auto" && o.color != "always" && o.color != "never" {
		fmt.Fprintln(a.Err, "error: --color must be auto, always, or never")
		return 2
	}
	if o.motion != "auto" && o.motion != "always" && o.motion != "never" {
		fmt.Fprintln(a.Err, "error: --motion must be auto, always, or never")
		return 2
	}
	r := ui.New(ui.ColorMode(o.color), o.ascii)
	if command == "weather" {
		return a.runWeather(ctx, o, r)
	}
	return a.runSpeed(ctx, o, r)
}

func (a *App) runWeather(ctx context.Context, o options, r ui.Renderer) int {
	f, err := a.fetchWeather(ctx, o, r)
	if err != nil {
		return a.fail(r, err)
	}
	if o.json {
		return encode(a.Out, struct {
			Schema  string           `json:"schema"`
			Weather weather.Forecast `json:"weather"`
		}{"vane/v1", f}, a.Err)
	}
	fmt.Fprintln(a.Out, r.Weather(f))
	return 0
}
func (a *App) runSpeed(ctx context.Context, o options, r ui.Renderer) int {
	result, err := a.measureSpeed(ctx, o, r)
	if err != nil {
		return a.fail(r, err)
	}
	if o.json {
		return encode(a.Out, struct {
			Schema string           `json:"schema"`
			Speed  speedtest.Result `json:"speed"`
		}{"vane/v1", result}, a.Err)
	}
	fmt.Fprintln(a.Out, r.Speed(result))
	return 0
}

func (a *App) fetchWeather(ctx context.Context, o options, r ui.Renderer) (weather.Forecast, error) {
	type response struct {
		forecast weather.Forecast
		err      error
	}
	result := make(chan response, 1)
	go func() {
		forecast, err := a.Weather.Fetch(ctx, o.city)
		result <- response{forecast, err}
	}()
	animated := !o.json && o.motion != "never" && (o.motion == "always" || ui.IsInteractive())
	if !animated {
		got := <-result
		return got.forecast, got.err
	}
	ticker := time.NewTicker(90 * time.Millisecond)
	defer ticker.Stop()
	frame := 0
	for {
		select {
		case got := <-result:
			fmt.Fprint(a.Out, "\r\x1b[2K")
			return got.forecast, got.err
		case <-ctx.Done():
			fmt.Fprint(a.Out, "\r\x1b[2K")
			return weather.Forecast{}, ctx.Err()
		case <-ticker.C:
			fmt.Fprintf(a.Out, "\r\x1b[2K%s", r.LoadingWeather(frame, o.city))
			frame++
		}
	}
}

func (a *App) measureSpeed(ctx context.Context, o options, r ui.Renderer) (speedtest.Result, error) {
	if o.duration < time.Second || o.duration > 60*time.Second {
		return speedtest.Result{}, errors.New("duration must be between 1s and 60s")
	}
	interactive := !o.json && o.motion != "never" && (o.motion == "always" || ui.IsInteractive())
	if interactive {
		fmt.Fprintf(a.Out, "\r\x1b[2K%s", r.Status("◌  warming up network…"))
	}
	last := time.Time{}
	result, err := a.Speed.Run(ctx, o.duration, func(p speedtest.Progress) {
		if !interactive || time.Since(last) < 100*time.Millisecond {
			return
		}
		last = time.Now()
		fmt.Fprintf(a.Out, "\r\x1b[2K%s", r.Progress(p))
	})
	if interactive {
		fmt.Fprint(a.Out, "\r\x1b[2K")
	}
	return result, err
}
func (a *App) fail(r ui.Renderer, err error) int { fmt.Fprintln(a.Err, r.Error(err)); return 1 }
func encode(w io.Writer, v any, errw io.Writer) int {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintln(errw, "error: encode output:", err)
		return 1
	}
	return 0
}
func value(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
func (a *App) helpTo(w io.Writer) {
	fmt.Fprint(w, `Usage:
  vane                     Show the command overview
  vane weather [options]   Show current weather and forecast
  vane speed [options]     Run a network speed test

Other flags:
  --help                    Show this help
  --version                 Show build information

Run vane <command> --help to see command options.
`)
}

func (a *App) commandHelp(w io.Writer, command string) {
	if command == "weather" {
		fmt.Fprint(w, `Usage: vane weather [options]

Options:
  --city NAME                Use a city instead of IP location
  --color auto|always|never  ANSI color policy
  --motion auto|always|never Animation policy
  --ascii                    Use ASCII-only symbols
  --json                     Emit schema-versioned JSON
`)
		return
	}
	fmt.Fprint(w, `Usage: vane speed [options]

Options:
  --duration 5s              Duration of each phase (1s-60s)
  --color auto|always|never  ANSI color policy
  --motion auto|always|never Animation policy
  --ascii                    Use ASCII-only symbols
  --json                     Emit schema-versioned JSON
`)
}
