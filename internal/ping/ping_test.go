package ping

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestRunSummarizesSuccessfulSamples(t *testing.T) {
	checker := &Checker{Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
		return &fakeConn{}, nil
	}}
	result, err := checker.Run(context.Background(), "example.com:443", 2, 0, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if result.Address != "example.com:443" || result.Sent != 2 || result.Lost != 0 || len(result.Samples) != 2 {
		t.Fatalf("unexpected result: %+v", result)
	}
	if result.MaxMS < result.MinMS {
		t.Fatalf("invalid summary: %+v", result)
	}
}

func TestAddressDefaultsToHTTPSPort(t *testing.T) {
	got, err := address("example.com")
	if err != nil {
		t.Fatal(err)
	}
	if got != "example.com:443" {
		t.Fatalf("address=%q", got)
	}
}

type fakeConn struct{}

func (fakeConn) Read([]byte) (int, error)         { return 0, nil }
func (fakeConn) Write([]byte) (int, error)        { return 0, nil }
func (fakeConn) Close() error                     { return nil }
func (fakeConn) LocalAddr() net.Addr              { return fakeAddr("local") }
func (fakeConn) RemoteAddr() net.Addr             { return fakeAddr("remote") }
func (fakeConn) SetDeadline(time.Time) error      { return nil }
func (fakeConn) SetReadDeadline(time.Time) error  { return nil }
func (fakeConn) SetWriteDeadline(time.Time) error { return nil }

type fakeAddr string

func (a fakeAddr) Network() string { return string(a) }
func (a fakeAddr) String() string  { return string(a) }
