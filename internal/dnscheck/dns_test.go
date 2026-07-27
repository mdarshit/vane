package dnscheck

import (
	"context"
	"testing"
)

func TestLookupRejectsUnsupportedType(t *testing.T) {
	_, err := New().Lookup(context.Background(), "example.com", "SRV", "")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLookupRejectsEmptyName(t *testing.T) {
	_, err := New().Lookup(context.Background(), "", "A", "")
	if err == nil {
		t.Fatal("expected error")
	}
}
