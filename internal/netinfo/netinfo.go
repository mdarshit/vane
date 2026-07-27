package netinfo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

const endpoint = "https://ipwho.is/"

type Client struct {
	HTTP     *http.Client
	Endpoint string
}

type Info struct {
	IP        string  `json:"ip"`
	Version   string  `json:"version,omitempty"`
	ISP       string  `json:"isp,omitempty"`
	ASN       string  `json:"asn,omitempty"`
	City      string  `json:"city,omitempty"`
	Region    string  `json:"region,omitempty"`
	Country   string  `json:"country,omitempty"`
	Latitude  float64 `json:"latitude,omitempty"`
	Longitude float64 `json:"longitude,omitempty"`
	Timezone  string  `json:"timezone,omitempty"`
}

type apiResponse struct {
	Success    bool    `json:"success"`
	IP         string  `json:"ip"`
	Type       string  `json:"type"`
	City       string  `json:"city"`
	Region     string  `json:"region"`
	Country    string  `json:"country"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	Message    string  `json:"message"`
	Connection struct {
		ASN int    `json:"asn"`
		ISP string `json:"isp"`
	} `json:"connection"`
	Timezone struct {
		ID string `json:"id"`
	} `json:"timezone"`
}

func NewClient() *Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.MaxIdleConns = 4
	tr.IdleConnTimeout = 30 * time.Second
	tr.ResponseHeaderTimeout = 8 * time.Second
	return &Client{HTTP: &http.Client{Transport: tr, Timeout: 10 * time.Second}, Endpoint: endpoint}
}

func (c *Client) Fetch(ctx context.Context) (Info, error) {
	var out apiResponse
	if err := c.getJSON(ctx, c.endpoint(), &out); err != nil {
		return Info{}, fmt.Errorf("fetch IP info: %w", err)
	}
	if !out.Success {
		if strings.TrimSpace(out.Message) == "" {
			out.Message = "remote service did not return IP information"
		}
		return Info{}, fmt.Errorf("fetch IP info: %s", out.Message)
	}
	return normalize(out), nil
}

func (c *Client) endpoint() string {
	if strings.TrimSpace(c.Endpoint) != "" {
		return c.Endpoint
	}
	return endpoint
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
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(dst); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

func normalize(r apiResponse) Info {
	version := strings.TrimPrefix(strings.ToLower(r.Type), "ipv")
	if version == "" {
		version = detectVersion(r.IP)
	}
	asn := ""
	if r.Connection.ASN > 0 {
		asn = fmt.Sprintf("AS%d", r.Connection.ASN)
	}
	return Info{
		IP:        r.IP,
		Version:   version,
		ISP:       r.Connection.ISP,
		ASN:       asn,
		City:      r.City,
		Region:    r.Region,
		Country:   r.Country,
		Latitude:  r.Latitude,
		Longitude: r.Longitude,
		Timezone:  r.Timezone.ID,
	}
}

func detectVersion(ip string) string {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return ""
	}
	if parsed.To4() != nil {
		return "4"
	}
	return "6"
}
