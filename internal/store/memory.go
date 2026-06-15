package store

import (
	"sync"
	"time"
)

type Entry struct {
	Value       []byte
	ContentType string
	ExpiresAt   time.Time
}

type Store struct {
	mu    sync.RWMutex
	items map[string]Entry
	now   func() time.Time
}

func New() *Store {
	s := &Store{
		items: make(map[string]Entry),
		now:   time.Now,
	}
	go s.sweepLoop()
	return s
}

func (s *Store) SetNow(fn func() time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.now = fn
}

func (s *Store) Get(key string) (Entry, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.items[key]
	if !ok {
		return Entry{}, false
	}
	if s.isExpired(entry) {
		delete(s.items, key)
		return Entry{}, false
	}
	return entry, true
}

func (s *Store) Set(key string, value []byte, contentType string, ttl time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry := Entry{
		Value:       append([]byte(nil), value...),
		ContentType: contentType,
	}
	if ttl > 0 {
		entry.ExpiresAt = s.now().Add(ttl)
	}
	s.items[key] = entry
}

func (s *Store) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.items, key)
}

func (s *Store) Exists(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.items[key]
	if !ok {
		return false
	}
	if s.isExpired(entry) {
		delete(s.items, key)
		return false
	}
	return true
}

func (s *Store) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	count := 0
	for key, entry := range s.items {
		if s.isExpired(entry) {
			delete(s.items, key)
			continue
		}
		count++
	}
	return count
}

func (s *Store) isExpired(entry Entry) bool {
	return !entry.ExpiresAt.IsZero() && s.now().After(entry.ExpiresAt)
}

func (s *Store) sweepLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		s.sweep()
	}
}

func (s *Store) sweep() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for key, entry := range s.items {
		if s.isExpired(entry) {
			delete(s.items, key)
		}
	}
}
