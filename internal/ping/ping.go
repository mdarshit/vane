package ping

import (
	"context"
	"fmt"
	"net"
	"sort"
	"strings"
	"time"
)

type DialFunc func(context.Context, string, string) (net.Conn, error)

type Checker struct {
	Dial DialFunc
}

type Sample struct {
	DurationMS float64 `json:"duration_ms"`
	Error      string  `json:"error,omitempty"`
}

type Result struct {
	Target  string   `json:"target"`
	Address string   `json:"address"`
	Count   int      `json:"count"`
	Sent    int      `json:"sent"`
	Lost    int      `json:"lost"`
	MinMS   float64  `json:"min_ms"`
	AvgMS   float64  `json:"avg_ms"`
	MaxMS   float64  `json:"max_ms"`
	Samples []Sample `json:"samples"`
}

func New() *Checker { return &Checker{} }

func (c *Checker) Run(ctx context.Context, target string, count int, interval, timeout time.Duration) (Result, error) {
	address, err := address(target)
	if err != nil {
		return Result{}, err
	}
	if count < 1 || count > 100 {
		return Result{}, fmt.Errorf("count must be between 1 and 100")
	}
	if timeout <= 0 || timeout > 30*time.Second {
		return Result{}, fmt.Errorf("timeout must be between 1ns and 30s")
	}
	if interval < 0 || interval > 60*time.Second {
		return Result{}, fmt.Errorf("interval must be between 0s and 60s")
	}

	result := Result{Target: target, Address: address, Count: count, Sent: count}
	for i := 0; i < count; i++ {
		if i > 0 && interval > 0 {
			select {
			case <-time.After(interval):
			case <-ctx.Done():
				return Result{}, ctx.Err()
			}
		}
		sample := c.once(ctx, address, timeout)
		if sample.Error != "" {
			result.Lost++
		}
		result.Samples = append(result.Samples, sample)
	}
	summarize(&result)
	return result, nil
}

func (c *Checker) once(parent context.Context, address string, timeout time.Duration) Sample {
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	dial := c.Dial
	if dial == nil {
		d := net.Dialer{}
		dial = d.DialContext
	}
	start := time.Now()
	conn, err := dial(ctx, "tcp", address)
	elapsed := float64(time.Since(start).Microseconds()) / 1000
	if err != nil {
		return Sample{Error: err.Error()}
	}
	conn.Close()
	return Sample{DurationMS: elapsed}
}

func address(target string) (string, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return "", fmt.Errorf("target is required")
	}
	if strings.Contains(target, "://") {
		return "", fmt.Errorf("target must be a host or host:port, not a URL")
	}
	if host, port, err := net.SplitHostPort(target); err == nil && host != "" && port != "" {
		return target, nil
	}
	return net.JoinHostPort(target, "443"), nil
}

func summarize(r *Result) {
	values := make([]float64, 0, len(r.Samples))
	for _, sample := range r.Samples {
		if sample.Error == "" {
			values = append(values, sample.DurationMS)
		}
	}
	if len(values) == 0 {
		return
	}
	sort.Float64s(values)
	r.MinMS = values[0]
	r.MaxMS = values[len(values)-1]
	var sum float64
	for _, v := range values {
		sum += v
	}
	r.AvgMS = sum / float64(len(values))
}
