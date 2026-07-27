package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	forecastEndpoint = "https://api.open-meteo.com/v1/forecast"
	geocodeEndpoint  = "https://geocoding-api.open-meteo.com/v1/search"
	locationEndpoint = "https://ipwho.is/"
)

type Client struct {
	HTTP             *http.Client
	ForecastEndpoint string
	GeocodeEndpoint  string
	LocationEndpoint string
}

type Location struct {
	Name      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type Current struct {
	Time          string  `json:"time"`
	Temperature   float64 `json:"temperature_c"`
	FeelsLike     float64 `json:"feels_like_c"`
	Humidity      int     `json:"humidity_percent"`
	WeatherCode   int     `json:"weather_code"`
	WindSpeed     float64 `json:"wind_kmh"`
	WindDirection float64 `json:"wind_direction_deg"`
	Pressure      float64 `json:"pressure_hpa"`
}

type Hour struct {
	Time        string  `json:"time"`
	Temperature float64 `json:"temperature_c"`
	RainChance  int     `json:"rain_percent"`
}

type Day struct {
	Date        string  `json:"date"`
	WeatherCode int     `json:"weather_code"`
	Min         float64 `json:"min_c"`
	Max         float64 `json:"max_c"`
	RainChance  int     `json:"rain_percent"`
	Sunrise     string  `json:"sunrise"`
	Sunset      string  `json:"sunset"`
}

type Forecast struct {
	Location Location `json:"location"`
	Current  Current  `json:"current"`
	Hourly   []Hour   `json:"hourly"`
	Daily    []Day    `json:"daily"`
}

type apiForecast struct {
	Current struct {
		Time          string  `json:"time"`
		Temperature   float64 `json:"temperature_2m"`
		FeelsLike     float64 `json:"apparent_temperature"`
		Humidity      int     `json:"relative_humidity_2m"`
		WeatherCode   int     `json:"weather_code"`
		WindSpeed     float64 `json:"wind_speed_10m"`
		WindDirection float64 `json:"wind_direction_10m"`
		Pressure      float64 `json:"surface_pressure"`
	} `json:"current"`
	Hourly struct {
		Time        []string  `json:"time"`
		Temperature []float64 `json:"temperature_2m"`
		RainChance  []int     `json:"precipitation_probability"`
	} `json:"hourly"`
	Daily struct {
		Time        []string  `json:"time"`
		WeatherCode []int     `json:"weather_code"`
		Min         []float64 `json:"temperature_2m_min"`
		Max         []float64 `json:"temperature_2m_max"`
		RainChance  []int     `json:"precipitation_probability_max"`
		Sunrise     []string  `json:"sunrise"`
		Sunset      []string  `json:"sunset"`
	} `json:"daily"`
}

func NewClient() *Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.MaxIdleConns = 10
	tr.IdleConnTimeout = 30 * time.Second
	tr.ResponseHeaderTimeout = 8 * time.Second
	return &Client{HTTP: &http.Client{Transport: tr, Timeout: 12 * time.Second}, ForecastEndpoint: forecastEndpoint, GeocodeEndpoint: geocodeEndpoint, LocationEndpoint: locationEndpoint}
}

func (c *Client) Fetch(ctx context.Context, city string) (Forecast, error) {
	loc, err := c.locate(ctx, city)
	if err != nil {
		return Forecast{}, err
	}
	q := url.Values{}
	q.Set("latitude", fmt.Sprintf("%.6f", loc.Latitude))
	q.Set("longitude", fmt.Sprintf("%.6f", loc.Longitude))
	q.Set("current", "temperature_2m,relative_humidity_2m,apparent_temperature,weather_code,wind_speed_10m,wind_direction_10m,surface_pressure")
	q.Set("hourly", "temperature_2m,precipitation_probability")
	q.Set("daily", "weather_code,temperature_2m_max,temperature_2m_min,precipitation_probability_max,sunrise,sunset")
	q.Set("timezone", "auto")
	q.Set("forecast_days", "7")
	var raw apiForecast
	if err := c.getJSON(ctx, c.forecastEndpoint()+"?"+q.Encode(), &raw); err != nil {
		return Forecast{}, fmt.Errorf("fetch forecast: %w", err)
	}
	return normalize(loc, raw)
}

func (c *Client) locate(ctx context.Context, city string) (Location, error) {
	if strings.TrimSpace(city) != "" {
		q := url.Values{"name": {city}, "count": {"1"}, "language": {"en"}, "format": {"json"}}
		var out struct {
			Results []struct {
				Name, Country       string
				Latitude, Longitude float64
			} `json:"results"`
		}
		if err := c.getJSON(ctx, c.geocodeEndpoint()+"?"+q.Encode(), &out); err != nil {
			return Location{}, fmt.Errorf("find city: %w", err)
		}
		if len(out.Results) == 0 {
			return Location{}, fmt.Errorf("city not found: %s", city)
		}
		r := out.Results[0]
		return Location{Name: strings.Trim(strings.Join([]string{r.Name, r.Country}, ", "), ", "), Latitude: r.Latitude, Longitude: r.Longitude}, nil
	}
	var out struct {
		Success             bool
		City, Country       string
		Latitude, Longitude float64
		Message             string
	}
	if err := c.getJSON(ctx, c.locationEndpoint(), &out); err != nil {
		return Location{}, fmt.Errorf("detect location: %w (use --city to avoid IP location)", err)
	}
	if !out.Success {
		return Location{}, fmt.Errorf("detect location: %s", out.Message)
	}
	return Location{Name: strings.Trim(strings.Join([]string{out.City, out.Country}, ", "), ", "), Latitude: out.Latitude, Longitude: out.Longitude}, nil
}

func (c *Client) forecastEndpoint() string {
	if strings.TrimSpace(c.ForecastEndpoint) != "" {
		return c.ForecastEndpoint
	}
	return forecastEndpoint
}

func (c *Client) geocodeEndpoint() string {
	if strings.TrimSpace(c.GeocodeEndpoint) != "" {
		return c.GeocodeEndpoint
	}
	return geocodeEndpoint
}

func (c *Client) locationEndpoint() string {
	if strings.TrimSpace(c.LocationEndpoint) != "" {
		return c.LocationEndpoint
	}
	return locationEndpoint
}

func (c *Client) getJSON(ctx context.Context, endpoint string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "vane/2")
	req.Header.Set("Accept", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("remote service returned %s", resp.Status)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(dst); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

func normalize(loc Location, r apiForecast) (Forecast, error) {
	if r.Current.Time == "" {
		return Forecast{}, errors.New("forecast response omitted current conditions")
	}
	f := Forecast{Location: loc, Current: Current{Time: r.Current.Time, Temperature: r.Current.Temperature, FeelsLike: r.Current.FeelsLike, Humidity: r.Current.Humidity, WeatherCode: r.Current.WeatherCode, WindSpeed: r.Current.WindSpeed, WindDirection: r.Current.WindDirection, Pressure: r.Current.Pressure}}
	hn := min(len(r.Hourly.Time), len(r.Hourly.Temperature), len(r.Hourly.RainChance))
	for i := 0; i < hn; i++ {
		f.Hourly = append(f.Hourly, Hour{Time: r.Hourly.Time[i], Temperature: r.Hourly.Temperature[i], RainChance: r.Hourly.RainChance[i]})
	}
	dn := min(len(r.Daily.Time), len(r.Daily.WeatherCode), len(r.Daily.Min), len(r.Daily.Max), len(r.Daily.RainChance), len(r.Daily.Sunrise), len(r.Daily.Sunset))
	for i := 0; i < dn; i++ {
		f.Daily = append(f.Daily, Day{Date: r.Daily.Time[i], WeatherCode: r.Daily.WeatherCode[i], Min: r.Daily.Min[i], Max: r.Daily.Max[i], RainChance: r.Daily.RainChance[i], Sunrise: r.Daily.Sunrise[i], Sunset: r.Daily.Sunset[i]})
	}
	if len(f.Daily) == 0 {
		return Forecast{}, errors.New("forecast response omitted daily forecast")
	}
	return f, nil
}

func Condition(code int) string {
	switch {
	case code == 0:
		return "Clear"
	case code <= 2:
		return "Partly cloudy"
	case code == 3:
		return "Overcast"
	case code == 45 || code == 48:
		return "Fog"
	case code >= 51 && code <= 57:
		return "Drizzle"
	case code >= 61 && code <= 67:
		return "Rain"
	case code >= 71 && code <= 77:
		return "Snow"
	case code >= 80 && code <= 82:
		return "Showers"
	case code >= 85 && code <= 86:
		return "Snow showers"
	case code >= 95:
		return "Thunderstorm"
	default:
		return "Unknown"
	}
}
