package httpserver

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/DANG-PH/pay-service-go/internal/pay"
)

// Server là HTTP transport: healthcheck + webhook Casso.
// Mirror NestJS app.module/AppController + PayRestController:
//
//	GET  /          -> "Hello World!" (AppService.getHello)
//	GET  /health    -> 200 {"success": true}
//	POST /webhook/casso -> webhook handler (rawBody + signature)
type Server struct {
	log *slog.Logger
	srv *http.Server
}

func NewServer(log *slog.Logger, port string, webhook *pay.WebhookHandler) *Server {
	s := &Server{log: log}
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleRoot)
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/webhook/casso", webhook.HandleCassoWebhook)
	s.srv = &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second, // chống slowloris
	}
	return s
}

// handleRoot mirror AppController.getHello: Nest trả text "Hello World!".
// Chỉ phục vụ GET /; các path khác (không khớp route) trả 404 như mux mặc định.
func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("Hello World!"))
}

// handleHealth match NestJS: GET /health -> 200 {"success": true}
func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true})
}

func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		s.log.Info("http server listening", "addr", s.srv.Addr)
		err := s.srv.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		return s.srv.Shutdown(shutdownCtx)
	case err := <-errCh:
		return err
	}
}
