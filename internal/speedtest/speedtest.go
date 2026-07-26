package speedtest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

const host = "https://speed.cloudflare.com"

type Progress struct {
	Phase     string
	Mbps      float64
	Remaining time.Duration
}

type Result struct {
	LatencyMS       float64 `json:"latency_ms"`
	JitterMS        float64 `json:"jitter_ms"`
	DownloadMbps    float64 `json:"download_mbps"`
	UploadMbps      float64 `json:"upload_mbps"`
	DownloadBytes   int64   `json:"download_bytes"`
	UploadBytes     int64   `json:"upload_bytes"`
	DurationSeconds float64 `json:"duration_seconds"`
}

type Tester struct{ Client *http.Client }

func New() *Tester {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.MaxIdleConns = 16
	tr.MaxIdleConnsPerHost = 16
	tr.MaxConnsPerHost = 16
	tr.IdleConnTimeout = 20 * time.Second
	tr.ResponseHeaderTimeout = 8 * time.Second
	return &Tester{Client: &http.Client{Transport: tr}}
}

func (t *Tester) Run(ctx context.Context, duration time.Duration, progress func(Progress)) (Result, error) {
	if duration < time.Second || duration > 60*time.Second {
		return Result{}, errors.New("duration must be between 1s and 60s")
	}
	latency, jitter, err := t.latency(ctx, 7)
	if err != nil {
		return Result{}, fmt.Errorf("latency: %w", err)
	}
	dlBytes, dlElapsed, err := t.phase(ctx, "download", duration, 4, progress, t.downloadWorker)
	if err != nil {
		return Result{}, err
	}
	ulBytes, ulElapsed, err := t.phase(ctx, "upload", duration, 3, progress, t.uploadWorker)
	if err != nil {
		return Result{}, err
	}
	return Result{LatencyMS: latency, JitterMS: jitter, DownloadMbps: rate(dlBytes, dlElapsed), UploadMbps: rate(ulBytes, ulElapsed), DownloadBytes: dlBytes, UploadBytes: ulBytes, DurationSeconds: duration.Seconds()}, nil
}

func (t *Tester) latency(ctx context.Context, count int) (float64, float64, error) {
	values := make([]float64, 0, count)
	for i := 0; i < count+1; i++ {
		start := time.Now()
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, host+"/__down?bytes=0", nil)
		req.Header.Set("User-Agent", "vane/2")
		resp, err := t.Client.Do(req)
		if err != nil {
			return 0, 0, err
		}
		io.Copy(io.Discard, io.LimitReader(resp.Body, 1024))
		resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return 0, 0, fmt.Errorf("remote service returned %s", resp.Status)
		}
		if i > 0 {
			values = append(values, float64(time.Since(start).Microseconds())/1000)
		}
	}
	ordered := append([]float64(nil), values...)
	sort.Float64s(ordered)
	median := ordered[len(ordered)/2]
	var sum float64
	for i := 1; i < len(values); i++ {
		d := values[i] - values[i-1]
		if d < 0 {
			d = -d
		}
		sum += d
	}
	return median, sum / float64(len(values)-1), nil
}

type worker func(context.Context, *atomic.Int64) error

func (t *Tester) phase(parent context.Context, name string, duration time.Duration, workers int, progress func(Progress), fn worker) (int64, time.Duration, error) {
	ctx, cancel := context.WithTimeout(parent, duration)
	defer cancel()
	var total atomic.Int64
	var wg sync.WaitGroup
	errCh := make(chan error, workers)
	start := time.Now()
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := fn(ctx, &total); err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
				errCh <- err
			}
		}()
	}
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	var lastBytes int64
	lastTime := start
	for {
		select {
		case <-parent.Done():
			cancel()
			wg.Wait()
			return 0, 0, parent.Err()
		case <-ctx.Done():
			wg.Wait()
			elapsed := time.Since(start)
			if total.Load() == 0 {
				select {
				case err := <-errCh:
					return 0, elapsed, fmt.Errorf("%s: %w", name, err)
				default:
					return 0, elapsed, fmt.Errorf("%s: no data transferred", name)
				}
			}
			return total.Load(), elapsed, nil
		case now := <-ticker.C:
			current := total.Load()
			instantaneous := rate(current-lastBytes, now.Sub(lastTime))
			lastBytes, lastTime = current, now
			if progress != nil {
				progress(Progress{Phase: name, Mbps: instantaneous, Remaining: max(time.Until(start.Add(duration)), 0)})
			}
		}
	}
}

func (t *Tester) downloadWorker(ctx context.Context, total *atomic.Int64) error {
	for ctx.Err() == nil {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, host+"/__down?bytes=25000000", nil)
		req.Header.Set("User-Agent", "vane/2")
		resp, err := t.Client.Do(req)
		if err != nil {
			return err
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			resp.Body.Close()
			return fmt.Errorf("remote service returned %s", resp.Status)
		}
		buf := make([]byte, 64<<10)
		for {
			n, readErr := resp.Body.Read(buf)
			if n > 0 {
				total.Add(int64(n))
			}
			if readErr != nil {
				break
			}
			if ctx.Err() != nil {
				break
			}
		}
		resp.Body.Close()
	}
	return ctx.Err()
}

func (t *Tester) uploadWorker(ctx context.Context, total *atomic.Int64) error {
	payload := bytes.Repeat([]byte{0}, 2<<20)
	for ctx.Err() == nil {
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, host+"/__up", bytes.NewReader(payload))
		req.Header.Set("User-Agent", "vane/2")
		req.Header.Set("Content-Type", "application/octet-stream")
		resp, err := t.Client.Do(req)
		if err != nil {
			return err
		}
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return fmt.Errorf("remote service returned %s", resp.Status)
		}
		// Count only requests acknowledged by the server; this is conservative on cancellation.
		total.Add(int64(len(payload)))
	}
	return ctx.Err()
}

func rate(bytes int64, elapsed time.Duration) float64 {
	if elapsed <= 0 {
		return 0
	}
	return float64(bytes) * 8 / elapsed.Seconds() / 1e6
}
