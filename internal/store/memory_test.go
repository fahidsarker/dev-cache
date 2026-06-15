package store

import (
	"testing"
	"time"
)

func TestStoreSetGetDelete(t *testing.T) {
	s := New()
	s.SetNow(func() time.Time { return time.Unix(100, 0) })

	s.Set("foo", []byte("bar"), "text/plain", 0)

	entry, ok := s.Get("foo")
	if !ok {
		t.Fatal("expected key to exist")
	}
	if string(entry.Value) != "bar" {
		t.Fatalf("got %q, want bar", entry.Value)
	}
	if entry.ContentType != "text/plain" {
		t.Fatalf("got %q, want text/plain", entry.ContentType)
	}

	s.Delete("foo")
	if _, ok := s.Get("foo"); ok {
		t.Fatal("expected key to be deleted")
	}
}

func TestStoreTTLExpiry(t *testing.T) {
	now := time.Unix(100, 0)
	s := New()
	s.SetNow(func() time.Time { return now })

	s.Set("temp", []byte("value"), "", time.Second)

	if !s.Exists("temp") {
		t.Fatal("expected key to exist before expiry")
	}

	now = now.Add(2 * time.Second)
	if s.Exists("temp") {
		t.Fatal("expected key to expire")
	}
	if _, ok := s.Get("temp"); ok {
		t.Fatal("expected get to miss after expiry")
	}
}

func TestStoreCount(t *testing.T) {
	now := time.Unix(100, 0)
	s := New()
	s.SetNow(func() time.Time { return now })

	s.Set("a", []byte("1"), "", 0)
	s.Set("b", []byte("2"), "", time.Second)
	s.Set("c", []byte("3"), "", 0)

	if count := s.Count(); count != 3 {
		t.Fatalf("got %d, want 3", count)
	}

	now = now.Add(2 * time.Second)
	if count := s.Count(); count != 2 {
		t.Fatalf("got %d, want 2 after expiry", count)
	}
}

func TestStoreSweep(t *testing.T) {
	now := time.Unix(100, 0)
	s := &Store{
		items: make(map[string]Entry),
		now:   func() time.Time { return now },
	}

	s.Set("expired", []byte("x"), "", time.Second)
	s.Set("alive", []byte("y"), "", 0)

	now = now.Add(2 * time.Second)
	s.sweep()

	if _, ok := s.items["expired"]; ok {
		t.Fatal("expected expired key to be swept")
	}
	if _, ok := s.items["alive"]; !ok {
		t.Fatal("expected alive key to remain")
	}
}
