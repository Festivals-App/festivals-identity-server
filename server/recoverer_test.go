package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func TestRecovererLogsPanicWithZerolog(t *testing.T) {
	var buf bytes.Buffer
	originalLogger := log.Logger
	log.Logger = zerolog.New(&buf)
	defer func() { log.Logger = originalLogger }()

	router := chi.NewRouter()
	router.Use(Recoverer)
	router.Get("/panic", func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/panic", nil)
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, recorder.Code)
	}

	output := buf.String()
	if !strings.Contains(output, `"level":"error"`) {
		t.Errorf("expected an error level log entry, got %q", output)
	}
	if !strings.Contains(output, `"panic":"boom"`) {
		t.Errorf("expected the panic value in the log output, got %q", output)
	}
	if !strings.Contains(output, `"path":"/panic"`) {
		t.Errorf("expected the request path in the log output, got %q", output)
	}
	if !strings.Contains(output, `"stack":`) {
		t.Errorf("expected a stack trace in the log output, got %q", output)
	}
}

func TestRecovererRepanicsAbortHandler(t *testing.T) {
	router := chi.NewRouter()
	router.Use(Recoverer)
	router.Get("/abort", func(w http.ResponseWriter, r *http.Request) {
		panic(http.ErrAbortHandler)
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/abort", nil)

	defer func() {
		if rvr := recover(); rvr != http.ErrAbortHandler {
			t.Fatalf("expected http.ErrAbortHandler to be re-panicked, got %v", rvr)
		}
	}()

	router.ServeHTTP(recorder, request)
}
