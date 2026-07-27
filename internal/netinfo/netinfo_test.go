package netinfo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchNormalizesIPWhoIsResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"success": true,
			"ip": "203.0.113.10",
			"type": "IPv4",
			"city": "Mumbai",
			"region": "Maharashtra",
			"country": "India",
			"latitude": 19.076,
			"longitude": 72.8777,
			"connection": {"asn": 64500, "isp": "ExampleNet"},
			"timezone": {"id": "Asia/Kolkata"}
		}`))
	}))
	defer srv.Close()

	client := &Client{HTTP: srv.Client(), Endpoint: srv.URL}
	got, err := client.Fetch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.IP != "203.0.113.10" || got.Version != "4" || got.ASN != "AS64500" || got.ISP != "ExampleNet" || got.Timezone != "Asia/Kolkata" {
		t.Fatalf("unexpected info: %+v", got)
	}
}

func TestFetchRejectsUnsuccessfulResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"success": false, "message": "rate limited"}`))
	}))
	defer srv.Close()

	client := &Client{HTTP: srv.Client(), Endpoint: srv.URL}
	if _, err := client.Fetch(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestDetectVersion(t *testing.T) {
	cases := map[string]string{"203.0.113.10": "4", "2001:db8::1": "6", "wat": ""}
	for ip, want := range cases {
		if got := detectVersion(ip); got != want {
			t.Errorf("detectVersion(%q)=%q want %q", ip, got, want)
		}
	}
}
