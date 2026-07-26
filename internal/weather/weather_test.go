package weather

import "testing"

func TestNormalizeUsesShortestValidatedArrays(t *testing.T) {
	var raw apiForecast
	raw.Current.Time = "2026-07-26T12:00"
	raw.Hourly.Time = []string{"a", "b"}
	raw.Hourly.Temperature = []float64{1}
	raw.Hourly.RainChance = []int{2, 3}
	raw.Daily.Time = []string{"2026-07-26"}
	raw.Daily.WeatherCode = []int{0}
	raw.Daily.Min = []float64{10}
	raw.Daily.Max = []float64{20}
	raw.Daily.RainChance = []int{5}
	raw.Daily.Sunrise = []string{"2026-07-26T06:00"}
	raw.Daily.Sunset = []string{"2026-07-26T20:00"}
	got, err := normalize(Location{Name: "Test"}, raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Hourly) != 1 || len(got.Daily) != 1 {
		t.Fatalf("unexpected lengths: hours=%d days=%d", len(got.Hourly), len(got.Daily))
	}
}
func TestNormalizeRejectsMissingDailyData(t *testing.T) {
	var raw apiForecast
	raw.Current.Time = "now"
	if _, err := normalize(Location{}, raw); err == nil {
		t.Fatal("expected error")
	}
}
func TestCondition(t *testing.T) {
	cases := map[int]string{0: "Clear", 2: "Partly cloudy", 45: "Fog", 63: "Rain", 75: "Snow", 95: "Thunderstorm"}
	for code, want := range cases {
		if got := Condition(code); got != want {
			t.Errorf("Condition(%d)=%q want %q", code, got, want)
		}
	}
}
