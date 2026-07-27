package app

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/mdarshit/vane/internal/dnscheck"
	"github.com/mdarshit/vane/internal/httpcheck"
	"github.com/mdarshit/vane/internal/netinfo"
	"github.com/mdarshit/vane/internal/ping"
	"github.com/mdarshit/vane/internal/speedtest"
	"github.com/mdarshit/vane/internal/ui"
	"github.com/mdarshit/vane/internal/weather"
)

type BuildInfo struct{ Version, Commit, Date string }
type App struct {
	Out, Err io.Writer
	Weather  *weather.Client
	Speed    *speedtest.Tester
	NetInfo  *netinfo.Client
	Ping     *ping.Checker
	DNS      *dnscheck.Checker
	HTTP     *httpcheck.Checker
	Build    BuildInfo
}

func New(out, err io.Writer, build BuildInfo) *App {
	return &App{Out: out, Err: err, Weather: weather.NewClient(), Speed: speedtest.New(), NetInfo: netinfo.NewClient(), Ping: ping.New(), DNS: dnscheck.New(), HTTP: httpcheck.New(), Build: build}
}

type options struct {
	city, color, motion, recordType, server, method string
	ascii, json, speed, noFollow                    bool
	count                                           int
	duration, timeout, interval                     time.Duration
}

type commandDef struct {
	run  func(context.Context, []string) int
	help func(io.Writer)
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

	commands := a.commands()
	command := args[0]
	cmd, ok := commands[command]
	if !ok {
		fmt.Fprintf(a.Err, "error: unknown command %q\n", command)
		a.helpTo(a.Err)
		return 2
	}
	args = args[1:]
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		cmd.help(a.Out)
		return 0
	}
	return cmd.run(ctx, args)
}

func (a *App) commands() map[string]commandDef {
	return map[string]commandDef{
		"weather": {run: a.runWeatherCommand, help: a.weatherHelp},
		"speed":   {run: a.runSpeedCommand, help: a.speedHelp},
		"ip":      {run: a.runIPCommand, help: a.ipHelp},
		"status":  {run: a.runStatusCommand, help: a.statusHelp},
		"ping":    {run: a.runPingCommand, help: a.pingHelp},
		"dns":     {run: a.runDNSCommand, help: a.dnsHelp},
		"http":    {run: a.runHTTPCommand, help: a.httpHelp},
	}
}

func (a *App) runWeatherCommand(ctx context.Context, args []string) int {
	o, ok := a.parseOptions("weather", args, func(fs *flag.FlagSet, o *options) {
		fs.StringVar(&o.city, "city", "", "weather location (default: detect from IP)")
	})
	if !ok {
		return 2
	}
	r := ui.New(ui.ColorMode(o.color), o.ascii)
	return a.runWeather(ctx, o, r)
}

func (a *App) runSpeedCommand(ctx context.Context, args []string) int {
	o, ok := a.parseOptions("speed", args, func(fs *flag.FlagSet, o *options) {
		fs.DurationVar(&o.duration, "duration", 5*time.Second, "duration of each speed phase (1s-60s)")
	})
	if !ok {
		return 2
	}
	r := ui.New(ui.ColorMode(o.color), o.ascii)
	return a.runSpeed(ctx, o, r)
}

func (a *App) runIPCommand(ctx context.Context, args []string) int {
	o, ok := a.parseOptions("ip", args, nil)
	if !ok {
		return 2
	}
	r := ui.New(ui.ColorMode(o.color), o.ascii)
	info, err := a.NetInfo.Fetch(ctx)
	if err != nil {
		return a.fail(r, err)
	}
	if o.json {
		return encode(a.Out, struct {
			Schema string       `json:"schema"`
			IP     netinfo.Info `json:"ip"`
		}{"vane/v1", info}, a.Err)
	}
	fmt.Fprintln(a.Out, r.IP(info))
	return 0
}

func (a *App) runStatusCommand(ctx context.Context, args []string) int {
	o, ok := a.parseOptions("status", args, func(fs *flag.FlagSet, o *options) {
		fs.StringVar(&o.city, "city", "", "weather location (default: detect from IP)")
		fs.BoolVar(&o.speed, "speed", false, "include a speed test")
		fs.DurationVar(&o.duration, "duration", 5*time.Second, "duration of each speed phase when --speed is used (1s-60s)")
	})
	if !ok {
		return 2
	}
	r := ui.New(ui.ColorMode(o.color), o.ascii)
	report, err := a.fetchStatus(ctx, o, r)
	if err != nil {
		return a.fail(r, err)
	}
	if o.json {
		return encode(a.Out, struct {
			Schema string          `json:"schema"`
			Status ui.StatusReport `json:"status"`
		}{"vane/v1", report}, a.Err)
	}
	fmt.Fprintln(a.Out, r.StatusReport(report))
	return 0
}

func (a *App) runPingCommand(ctx context.Context, args []string) int {
	o, rest, ok := a.parseCommandOptions("ping", args, func(fs *flag.FlagSet, o *options) {
		fs.IntVar(&o.count, "count", 4, "number of connection attempts (1-100)")
		fs.DurationVar(&o.timeout, "timeout", 2*time.Second, "timeout for each attempt")
		fs.DurationVar(&o.interval, "interval", time.Second, "delay between attempts")
	})
	if !ok {
		return 2
	}
	if len(rest) != 1 {
		fmt.Fprintln(a.Err, "error: ping requires exactly one target")
		return 2
	}
	r := ui.New(ui.ColorMode(o.color), o.ascii)
	result, err := a.Ping.Run(ctx, rest[0], o.count, o.interval, o.timeout)
	if err != nil {
		return a.fail(r, err)
	}
	if o.json {
		return encode(a.Out, struct {
			Schema string      `json:"schema"`
			Ping   ping.Result `json:"ping"`
		}{"vane/v1", result}, a.Err)
	}
	fmt.Fprintln(a.Out, r.Ping(result))
	return 0
}

func (a *App) runDNSCommand(ctx context.Context, args []string) int {
	o, rest, ok := a.parseCommandOptions("dns", args, func(fs *flag.FlagSet, o *options) {
		fs.StringVar(&o.recordType, "type", "A", "record type: A, AAAA, CNAME, MX, NS, TXT")
		fs.StringVar(&o.server, "server", "", "DNS server to query, for example 1.1.1.1")
	})
	if !ok {
		return 2
	}
	if len(rest) != 1 {
		fmt.Fprintln(a.Err, "error: dns requires exactly one name")
		return 2
	}
	r := ui.New(ui.ColorMode(o.color), o.ascii)
	result, err := a.DNS.Lookup(ctx, rest[0], o.recordType, o.server)
	if err != nil {
		return a.fail(r, err)
	}
	if o.json {
		return encode(a.Out, struct {
			Schema string          `json:"schema"`
			DNS    dnscheck.Result `json:"dns"`
		}{"vane/v1", result}, a.Err)
	}
	fmt.Fprintln(a.Out, r.DNS(result))
	return 0
}

func (a *App) runHTTPCommand(ctx context.Context, args []string) int {
	o, rest, ok := a.parseCommandOptions("http", args, func(fs *flag.FlagSet, o *options) {
		fs.StringVar(&o.method, "method", "GET", "HTTP method: GET or HEAD")
		fs.DurationVar(&o.timeout, "timeout", 15*time.Second, "request timeout")
		fs.BoolVar(&o.noFollow, "no-follow", false, "do not follow redirects")
	})
	if !ok {
		return 2
	}
	if len(rest) != 1 {
		fmt.Fprintln(a.Err, "error: http requires exactly one URL")
		return 2
	}
	r := ui.New(ui.ColorMode(o.color), o.ascii)
	result, err := a.HTTP.Check(ctx, rest[0], o.method, o.timeout, !o.noFollow)
	if err != nil {
		return a.fail(r, err)
	}
	if o.json {
		return encode(a.Out, struct {
			Schema string           `json:"schema"`
			HTTP   httpcheck.Result `json:"http"`
		}{"vane/v1", result}, a.Err)
	}
	fmt.Fprintln(a.Out, r.HTTP(result))
	return 0
}

func (a *App) parseOptions(command string, args []string, configure func(*flag.FlagSet, *options)) (options, bool) {
	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	o := options{color: "auto", motion: "auto", duration: 5 * time.Second}
	fs.StringVar(&o.color, "color", "auto", "color: auto, always, never")
	fs.StringVar(&o.motion, "motion", "auto", "animation: auto, always, never")
	fs.BoolVar(&o.ascii, "ascii", false, "use ASCII-only symbols")
	fs.BoolVar(&o.json, "json", false, "emit stable JSON instead of styled text")
	if configure != nil {
		configure(fs, &o)
	}
	if err := fs.Parse(args); err != nil {
		fmt.Fprintln(a.Err, "error:", err)
		fmt.Fprintf(a.Err, "run 'vane %s --help' for usage\n", command)
		return options{}, false
	}
	if fs.NArg() > 0 {
		fmt.Fprintln(a.Err, "error: unexpected argument:", fs.Arg(0))
		return options{}, false
	}
	if o.color != "auto" && o.color != "always" && o.color != "never" {
		fmt.Fprintln(a.Err, "error: --color must be auto, always, or never")
		return options{}, false
	}
	if o.motion != "auto" && o.motion != "always" && o.motion != "never" {
		fmt.Fprintln(a.Err, "error: --motion must be auto, always, or never")
		return options{}, false
	}
	return o, true
}

func (a *App) parseCommandOptions(command string, args []string, configure func(*flag.FlagSet, *options)) (options, []string, bool) {
	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	o := options{color: "auto", motion: "auto", duration: 5 * time.Second}
	fs.StringVar(&o.color, "color", "auto", "color: auto, always, never")
	fs.StringVar(&o.motion, "motion", "auto", "animation: auto, always, never")
	fs.BoolVar(&o.ascii, "ascii", false, "use ASCII-only symbols")
	fs.BoolVar(&o.json, "json", false, "emit stable JSON instead of styled text")
	if configure != nil {
		configure(fs, &o)
	}
	if err := fs.Parse(args); err != nil {
		fmt.Fprintln(a.Err, "error:", err)
		fmt.Fprintf(a.Err, "run 'vane %s --help' for usage\n", command)
		return options{}, nil, false
	}
	if o.color != "auto" && o.color != "always" && o.color != "never" {
		fmt.Fprintln(a.Err, "error: --color must be auto, always, or never")
		return options{}, nil, false
	}
	if o.motion != "auto" && o.motion != "always" && o.motion != "never" {
		fmt.Fprintln(a.Err, "error: --motion must be auto, always, or never")
		return options{}, nil, false
	}
	return o, fs.Args(), true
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

func (a *App) fetchStatus(ctx context.Context, o options, r ui.Renderer) (ui.StatusReport, error) {
	type networkResponse struct {
		info netinfo.Info
		err  error
	}
	type weatherResponse struct {
		forecast weather.Forecast
		err      error
	}
	networkCh := make(chan networkResponse, 1)
	weatherCh := make(chan weatherResponse, 1)
	go func() {
		info, err := a.NetInfo.Fetch(ctx)
		networkCh <- networkResponse{info: info, err: err}
	}()
	go func() {
		forecast, err := a.Weather.Fetch(ctx, o.city)
		weatherCh <- weatherResponse{forecast: forecast, err: err}
	}()

	var report ui.StatusReport
	for i := 0; i < 2; i++ {
		select {
		case got := <-networkCh:
			if got.err != nil {
				return ui.StatusReport{}, got.err
			}
			report.Network = got.info
		case got := <-weatherCh:
			if got.err != nil {
				return ui.StatusReport{}, got.err
			}
			report.Weather = got.forecast
		case <-ctx.Done():
			return ui.StatusReport{}, ctx.Err()
		}
	}

	if o.speed {
		result, err := a.measureSpeed(ctx, o, r)
		if err != nil {
			return ui.StatusReport{}, err
		}
		report.Speed = &result
	}
	return report, nil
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
  vane ip [options]        Show public IP and network info
  vane status [options]    Show a network and weather summary
  vane ping [options] HOST  Measure TCP connection latency
  vane dns [options] NAME   Resolve DNS records
  vane http [options] URL   Check HTTP timing and status

Other flags:
  --help                    Show this help
  --version                 Show build information

Run vane <command> --help to see command options.
`)
}

func (a *App) weatherHelp(w io.Writer) {
	fmt.Fprint(w, `Usage: vane weather [options]

Options:
  --city NAME                Use a city instead of IP location
  --color auto|always|never  ANSI color policy
  --motion auto|always|never Animation policy
  --ascii                    Use ASCII-only symbols
  --json                     Emit schema-versioned JSON
`)
}

func (a *App) speedHelp(w io.Writer) {
	fmt.Fprint(w, `Usage: vane speed [options]

Options:
  --duration 5s              Duration of each phase (1s-60s)
  --color auto|always|never  ANSI color policy
  --motion auto|always|never Animation policy
  --ascii                    Use ASCII-only symbols
  --json                     Emit schema-versioned JSON
`)
}

func (a *App) ipHelp(w io.Writer) {
	fmt.Fprint(w, `Usage: vane ip [options]

Options:
  --color auto|always|never  ANSI color policy
  --motion auto|always|never Animation policy
  --ascii                    Use ASCII-only symbols
  --json                     Emit schema-versioned JSON
`)
}

func (a *App) statusHelp(w io.Writer) {
	fmt.Fprint(w, `Usage: vane status [options]

Options:
  --city NAME                Use a city instead of IP location for weather
  --speed                    Include a speed test
  --duration 5s              Duration of each speed phase when --speed is used (1s-60s)
  --color auto|always|never  ANSI color policy
  --motion auto|always|never Animation policy
  --ascii                    Use ASCII-only symbols
  --json                     Emit schema-versioned JSON
`)
}

func (a *App) pingHelp(w io.Writer) {
	fmt.Fprint(w, `Usage: vane ping [options] HOST[:PORT]

Options:
  --count 4                  Number of connection attempts (1-100)
  --timeout 2s               Timeout for each attempt
  --interval 1s              Delay between attempts
  --color auto|always|never  ANSI color policy
  --motion auto|always|never Animation policy
  --ascii                    Use ASCII-only symbols
  --json                     Emit schema-versioned JSON
`)
}

func (a *App) dnsHelp(w io.Writer) {
	fmt.Fprint(w, `Usage: vane dns [options] NAME

Options:
  --type A                   Record type: A, AAAA, CNAME, MX, NS, TXT
  --server ADDR              DNS server to query, for example 1.1.1.1
  --color auto|always|never  ANSI color policy
  --motion auto|always|never Animation policy
  --ascii                    Use ASCII-only symbols
  --json                     Emit schema-versioned JSON
`)
}

func (a *App) httpHelp(w io.Writer) {
	fmt.Fprint(w, `Usage: vane http [options] URL

Options:
  --method GET               HTTP method: GET or HEAD
  --timeout 15s              Request timeout
  --no-follow                Do not follow redirects
  --color auto|always|never  ANSI color policy
  --motion auto|always|never Animation policy
  --ascii                    Use ASCII-only symbols
  --json                     Emit schema-versioned JSON
`)
}
