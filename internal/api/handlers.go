package api

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/fahid/dev-cache/internal/config"
	"github.com/fahid/dev-cache/internal/store"
)

type Handler struct {
	store     *store.Store
	cfg       config.Config
	startedAt time.Time
}

func NewHandler(s *store.Store, cfg config.Config) *Handler {
	return &Handler{
		store:     s,
		cfg:       cfg,
		startedAt: time.Now(),
	}
}

func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (h *Handler) Stats(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"keys":   h.store.Count(),
		"uptime": time.Since(h.startedAt).Round(time.Second).String(),
	})
}

func (h *Handler) HandleKey(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimPrefix(r.URL.Path, "/")
	if key == "" {
		http.Error(w, "key required", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.get(w, key)
	case http.MethodPost, http.MethodPut:
		h.set(w, r, key)
	case http.MethodDelete:
		h.delete(w, key)
	case http.MethodHead:
		h.head(w, key)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) get(w http.ResponseWriter, key string) {
	entry, ok := h.store.Get(key)
	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	contentType := entry.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(entry.Value)
}

func (h *Handler) set(w http.ResponseWriter, r *http.Request, key string) {
	body, err := io.ReadAll(io.LimitReader(r.Body, h.cfg.MaxBody+1))
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}
	if int64(len(body)) > h.cfg.MaxBody {
		http.Error(w, "payload too large", http.StatusRequestEntityTooLarge)
		return
	}

	ttl, err := parseTTL(r.URL.Query().Get("ttl"))
	if err != nil {
		http.Error(w, "invalid ttl", http.StatusBadRequest)
		return
	}

	contentType := r.Header.Get("Content-Type")
	h.store.Set(key, body, contentType, ttl)
	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) delete(w http.ResponseWriter, key string) {
	h.store.Delete(key)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) head(w http.ResponseWriter, key string) {
	if !h.store.Exists(key) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func parseTTL(raw string) (time.Duration, error) {
	if raw == "" {
		return 0, nil
	}
	seconds, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || seconds < 0 {
		return 0, err
	}
	return time.Duration(seconds) * time.Second, nil
}
