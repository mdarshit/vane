package httpcheck

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strings"
	"time"
)

type Checker struct {
	Client *http.Client
}

type Result struct {
	URL         string  `json:"url"`
	Method      string  `json:"method"`
	Status      string  `json:"status"`
	StatusCode  int     `json:"status_code"`
	DNSMS       float64 `json:"dns_ms,omitempty"`
	ConnectMS   float64 `json:"connect_ms,omitempty"`
	TLSMS       float64 `json:"tls_ms,omitempty"`
	FirstByteMS float64 `json:"first_byte_ms,omitempty"`
	TotalMS     float64 `json:"total_ms"`
	Bytes       int64   `json:"bytes"`
}

func New() *Checker {
	return &Checker{Client: &http.Client{Timeout: 15 * time.Second}}
}

func (c *Checker) Check(ctx context.Context, rawURL, method string, timeout time.Duration, follow bool) (Result, error) {
	if timeout <= 0 || timeout > 120*time.Second {
		return Result{}, fmt.Errorf("timeout must be between 1ns and 120s")
	}
	u, err := normalizeURL(rawURL)
	if err != nil {
		return Result{}, err
	}
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "" {
		method = http.MethodGet
	}
	if method != http.MethodGet && method != http.MethodHead {
		return Result{}, fmt.Errorf("method must be GET or HEAD")
	}

	client := *c.client()
	client.Timeout = timeout
	if !follow {
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }
	}

	var dnsStart, connectStart, tlsStart, firstByte time.Time
	var dnsMS, connectMS, tlsMS, firstByteMS float64
	start := time.Now()
	trace := &httptrace.ClientTrace{
		DNSStart:          func(httptrace.DNSStartInfo) { dnsStart = time.Now() },
		DNSDone:           func(httptrace.DNSDoneInfo) { dnsMS = elapsedMS(dnsStart) },
		ConnectStart:      func(_, _ string) { connectStart = time.Now() },
		ConnectDone:       func(_, _ string, _ error) { connectMS = elapsedMS(connectStart) },
		TLSHandshakeStart: func() { tlsStart = time.Now() },
		TLSHandshakeDone:  func(tls.ConnectionState, error) { tlsMS = elapsedMS(tlsStart) },
		GotFirstResponseByte: func() {
			firstByte = time.Now()
			firstByteMS = float64(firstByte.Sub(start).Microseconds()) / 1000
		},
	}
	req, err := http.NewRequestWithContext(httptrace.WithClientTrace(ctx, trace), method, u, nil)
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("User-Agent", "vane/2")
	resp, err := client.Do(req)
	if err != nil {
		return Result{}, err
	}
	defer resp.Body.Close()
	bytes, err := io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return Result{}, err
	}
	return Result{URL: resp.Request.URL.String(), Method: method, Status: resp.Status, StatusCode: resp.StatusCode, DNSMS: dnsMS, ConnectMS: connectMS, TLSMS: tlsMS, FirstByteMS: firstByteMS, TotalMS: float64(time.Since(start).Microseconds()) / 1000, Bytes: bytes}, nil
}

func (c *Checker) client() *http.Client {
	if c != nil && c.Client != nil {
		return c.Client
	}
	return New().Client
}

func normalizeURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("url is required")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("invalid url: %s", raw)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("url scheme must be http or https")
	}
	return u.String(), nil
}

func elapsedMS(start time.Time) float64 {
	if start.IsZero() {
		return 0
	}
	return float64(time.Since(start).Microseconds()) / 1000
}
