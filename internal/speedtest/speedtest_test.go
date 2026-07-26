package speedtest

import (
	"math"
	"testing"
	"time"
)

func TestRateUsesDecimalMegabits(t *testing.T) {
	got := rate(125000, time.Second)
	if math.Abs(got-1) > 0.0001 {
		t.Fatalf("rate=%f want 1", got)
	}
}
func TestRateHandlesZeroDuration(t *testing.T) {
	if got := rate(100, 0); got != 0 {
		t.Fatalf("rate=%f want 0", got)
	}
}
