package httpserver

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealth(t *testing.T) {
	srv := NewHealthServer(slog.New(slog.NewTextHandler(io.Discard, nil)), "0")
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	// Dung handler truc tiep qua ServeHTTP cua http.Server bang cach tao
	// mot handler moi nhu NewHealthServer da lam.
	mux := http.NewServeMux()
	mux.HandleFunc("/health", srv.handleHealth)
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
	if got := rec.Body.String(); got != "{\"success\":true}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestHealthServerRunShutdown(t *testing.T) {
	srv := NewHealthServer(slog.New(slog.NewTextHandler(io.Discard, nil)), "0")
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() { errCh <- srv.Run(ctx) }()
	time.Sleep(50 * time.Millisecond) // cho ListenAndServe bat dau
	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Run returned error on cancel: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
}
