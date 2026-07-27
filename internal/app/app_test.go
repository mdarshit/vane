package app

import (
	"bytes"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdarshit/vane/internal/netinfo"
	"github.com/mdarshit/vane/internal/ping"
	"github.com/mdarshit/vane/internal/weather"
)

func TestVersion(t *testing.T) {
	var out, err bytes.Buffer
	a := New(&out, &err, BuildInfo{Version: "2.0.0", Commit: "abc", Date: "today"})
	if rc := a.Run(context.Background(), []string{"--version"}); rc != 0 {
		t.Fatalf("rc=%d err=%s", rc, err.String())
	}
	if !strings.Contains(out.String(), "2.0.0 (abc, today)") {
		t.Fatalf("output=%q", out.String())
	}
}
func TestLandingDoesNotRunACommand(t *testing.T) {
	var out, err bytes.Buffer
	a := New(&out, &err, BuildInfo{Version: "2.0.0"})
	if rc := a.Run(context.Background(), nil); rc != 0 {
		t.Fatalf("rc=%d err=%s", rc, err.String())
	}
	for _, want := range []string{"Weather and network", "vane weather", "vane speed"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("landing output missing %q: %s", want, out.String())
		}
	}
}

func TestIPCommand(t *testing.T) {
	srv := ipServer(t)
	defer srv.Close()

	var out, err bytes.Buffer
	a := New(&out, &err, BuildInfo{})
	a.NetInfo = &netinfo.Client{HTTP: srv.Client(), Endpoint: srv.URL}
	if rc := a.Run(context.Background(), []string{"ip", "--color", "never"}); rc != 0 {
		t.Fatalf("rc=%d err=%s", rc, err.String())
	}
	for _, want := range []string{"203.0.113.10", "ExampleNet", "AS64500", "Mumbai"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("output missing %q: %s", want, out.String())
		}
	}
}

func TestIPCommandJSON(t *testing.T) {
	srv := ipServer(t)
	defer srv.Close()

	var out, err bytes.Buffer
	a := New(&out, &err, BuildInfo{})
	a.NetInfo = &netinfo.Client{HTTP: srv.Client(), Endpoint: srv.URL}
	if rc := a.Run(context.Background(), []string{"ip", "--json"}); rc != 0 {
		t.Fatalf("rc=%d err=%s", rc, err.String())
	}
	for _, want := range []string{"\"schema\": \"vane/v1\"", "\"ip\": \"203.0.113.10\"", "\"isp\": \"ExampleNet\""} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("json output missing %q: %s", want, out.String())
		}
	}
}

func ipServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"success":true,"ip":"203.0.113.10","type":"IPv4","city":"Mumbai","region":"Maharashtra","country":"India","connection":{"asn":64500,"isp":"ExampleNet"},"timezone":{"id":"Asia/Kolkata"}}`))
	}))
}

func TestStatusCommandJSON(t *testing.T) {
	srv := statusServer(t)
	defer srv.Close()

	var out, err bytes.Buffer
	a := New(&out, &err, BuildInfo{})
	a.NetInfo = &netinfo.Client{HTTP: srv.Client(), Endpoint: srv.URL + "/ip"}
	a.Weather = &weather.Client{HTTP: srv.Client(), GeocodeEndpoint: srv.URL + "/geocode", ForecastEndpoint: srv.URL + "/forecast", LocationEndpoint: srv.URL + "/locate"}
	if rc := a.Run(context.Background(), []string{"status", "--city", "Mumbai", "--json"}); rc != 0 {
		t.Fatalf("rc=%d err=%s", rc, err.String())
	}
	for _, want := range []string{"\"schema\": \"vane/v1\"", "\"network\"", "\"weather\"", "\"ip\": \"203.0.113.10\"", "\"name\": \"Mumbai, India\""} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("json output missing %q: %s", want, out.String())
		}
	}
}

func statusServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/ip":
			w.Write([]byte(`{"success":true,"ip":"203.0.113.10","type":"IPv4","city":"Mumbai","region":"Maharashtra","country":"India","connection":{"asn":64500,"isp":"ExampleNet"},"timezone":{"id":"Asia/Kolkata"}}`))
		case "/geocode":
			w.Write([]byte(`{"results":[{"name":"Mumbai","country":"India","latitude":19.076,"longitude":72.8777}]}`))
		case "/forecast":
			w.Write([]byte(`{"current":{"time":"2026-07-26T14:32","temperature_2m":28,"apparent_temperature":31,"relative_humidity_2m":72,"weather_code":3,"wind_speed_10m":12,"wind_direction_10m":240,"surface_pressure":1008},"hourly":{"time":["2026-07-26T14:00"],"temperature_2m":[28],"precipitation_probability":[10]},"daily":{"time":["2026-07-26"],"weather_code":[3],"temperature_2m_min":[24],"temperature_2m_max":[31],"precipitation_probability_max":[20],"sunrise":["2026-07-26T06:12"],"sunset":["2026-07-26T18:54"]}}`))
		case "/locate":
			w.Write([]byte(`{"success":true,"city":"Mumbai","country":"India","latitude":19.076,"longitude":72.8777}`))
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestPingCommandJSON(t *testing.T) {
	var out, err bytes.Buffer
	a := New(&out, &err, BuildInfo{})
	a.Ping = &ping.Checker{Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
		return testConn{}, nil
	}}
	if rc := a.Run(context.Background(), []string{"ping", "--count", "1", "--interval", "0s", "--json", "example.com"}); rc != 0 {
		t.Fatalf("rc=%d err=%s", rc, err.String())
	}
	for _, want := range []string{"\"schema\": \"vane/v1\"", "\"target\": \"example.com\"", "\"address\": \"example.com:443\""} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("json output missing %q: %s", want, out.String())
		}
	}
}

func TestDNSCommandRejectsUnsupportedType(t *testing.T) {
	var out, err bytes.Buffer
	a := New(&out, &err, BuildInfo{})
	if rc := a.Run(context.Background(), []string{"dns", "--type", "SRV", "example.com"}); rc != 1 {
		t.Fatalf("rc=%d", rc)
	}
	if !strings.Contains(err.String(), "unsupported record type") {
		t.Fatalf("err=%q", err.String())
	}
}

func TestHTTPCommandJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	}))
	defer srv.Close()

	var out, err bytes.Buffer
	a := New(&out, &err, BuildInfo{})
	if rc := a.Run(context.Background(), []string{"http", "--json", srv.URL}); rc != 0 {
		t.Fatalf("rc=%d err=%s", rc, err.String())
	}
	for _, want := range []string{"\"schema\": \"vane/v1\"", "\"status_code\": 200", "\"bytes\": 2"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("json output missing %q: %s", want, out.String())
		}
	}
}

type testConn struct{}

func (testConn) Read([]byte) (int, error)         { return 0, nil }
func (testConn) Write([]byte) (int, error)        { return 0, nil }
func (testConn) Close() error                     { return nil }
func (testConn) LocalAddr() net.Addr              { return testAddr("local") }
func (testConn) RemoteAddr() net.Addr             { return testAddr("remote") }
func (testConn) SetDeadline(time.Time) error      { return nil }
func (testConn) SetReadDeadline(time.Time) error  { return nil }
func (testConn) SetWriteDeadline(time.Time) error { return nil }

type testAddr string

func (a testAddr) Network() string { return string(a) }
func (a testAddr) String() string  { return string(a) }

func TestInvalidMotionPolicy(t *testing.T) {
	var out, err bytes.Buffer
	a := New(&out, &err, BuildInfo{})
	if rc := a.Run(context.Background(), []string{"weather", "--motion", "fast"}); rc != 2 {
		t.Fatalf("rc=%d", rc)
	}
	if !strings.Contains(err.String(), "--motion") {
		t.Fatalf("err=%q", err.String())
	}
}

func TestRemovedAllCommandIsRejected(t *testing.T) {
	var out, err bytes.Buffer
	a := New(&out, &err, BuildInfo{})
	if rc := a.Run(context.Background(), []string{"all"}); rc != 2 {
		t.Fatalf("rc=%d", rc)
	}
}

func TestUnknownCommand(t *testing.T) {
	var out, err bytes.Buffer
	a := New(&out, &err, BuildInfo{})
	if rc := a.Run(context.Background(), []string{"wat"}); rc != 2 {
		t.Fatalf("rc=%d", rc)
	}
	if !strings.Contains(err.String(), "unknown command") {
		t.Fatalf("err=%q", err.String())
	}
}
