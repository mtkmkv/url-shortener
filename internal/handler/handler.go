package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"url-shortener/internal/shortener"
	"url-shortener/internal/storage"
)

// Handler объединяет зависимости (хранилище).
type Handler struct {
	storage storage.Storage
}

// New создает новый Handler.
func New(storage storage.Storage) *Handler {
	return &Handler{storage: storage}
}

// Request структура для POST /shorten
type shortenRequest struct {
	URL string `json:"url"`
}

// Response структура для ответа
type shortenResponse struct {
	ShortURL string `json:"short_url"`
}

// ShortenHandler обрабатывает POST /shorten
func (h *Handler) ShortenHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	id := shortener.GenerateID(6)
	_ = h.storage.Save(id, req.URL)

	resp := shortenResponse{
		ShortURL: "http://localhost:8080/" + id,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// RedirectHandler обрабатывает GET /{id}
func (h *Handler) RedirectHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/")
	if id == "" {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	url, ok := h.storage.Get(id)
	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, url, http.StatusFound)
}
