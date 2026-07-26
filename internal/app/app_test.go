package app

import (
	"bytes"
	"context"
	"strings"
	"testing"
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
