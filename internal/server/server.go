package server

import (
	"log"
	"net/http"
	"url-shortener/internal/handler"
	"url-shortener/internal/storage"
)

type Server struct {
	addr    string
	mux     *http.ServeMux
	handler *handler.Handler
}

func New(addr string) *Server {
	mux := http.NewServeMux()
	memStorage := storage.NewMemoryStorage()
	h := handler.New(memStorage)

	// Роуты
	mux.HandleFunc("/shorten", h.ShortenHandler)
	mux.HandleFunc("/", h.RedirectHandler)

	return &Server{
		addr:    addr,
		mux:     mux,
		handler: h,
	}
}

func (s *Server) Start() error {
	log.Printf("Server listening on %s\n", s.addr)
	return http.ListenAndServe(s.addr, s.mux)
}
