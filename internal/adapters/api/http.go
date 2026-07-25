package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/nmizern/wifi-csi-sensing/internal/config"
	"github.com/nmizern/wifi-csi-sensing/web"
)

type Server struct {
	source FrameSource
	log    *zap.Logger
	http   *http.Server
}

func NewServer(source FrameSource, cfg config.ServerConfig, log *zap.Logger) *Server {
	s := &Server{source: source, log: log}

	mux := http.NewServeMux()
	mux.HandleFunc(cfg.WebSocketPath, s.handleWebSocket)
	mux.HandleFunc("/api/info", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"websocket": cfg.WebSocketPath})
	})
	mux.Handle("/", http.FileServer(http.FS(web.Files)))

	s.http = &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.HTTPPort),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	return s
}

func (s *Server) Addr() string {
	return s.http.Addr
}

func (s *Server) Handler() http.Handler {
	return s.http.Handler
}

func (s *Server) Start() error {
	if err := s.http.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}
