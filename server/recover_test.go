package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/Festivals-App/festivals-identity-server/server/config"
	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func TestPanicLogging(t *testing.T) {
	var output bytes.Buffer
	previous := log.Logger
	log.Logger = zerolog.New(&output)
	t.Cleanup(func() { log.Logger = previous })

	s := &Server{Router: chi.NewRouter(), Config: &config.Config{TraceLog: filepath.Join(t.TempDir(), "trace.log")}}
	s.setMiddleware()
	s.Router.Get("/test", func(http.ResponseWriter, *http.Request) { panic("test panic") })

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Request-ID", "test-id")
	w := httptest.NewRecorder()
	s.Router.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError || w.Body.Len() != 0 {
		t.Fatalf("unexpected response: %d %q", w.Code, w.Body.String())
	}

	var entry struct {
		Level     string
		RequestID string `json:"request_id"`
		Panic     string `json:"recover_info"`
		Stack     string `json:"debug_stack"`
	}
	if err := json.NewDecoder(&output).Decode(&entry); err != nil {
		t.Fatal(err)
	}
	if entry.Level != "error" || entry.RequestID != "test-id" || entry.Panic != "test panic" || entry.Stack == "" {
		t.Errorf("unexpected panic log: %+v", entry)
	}
}

func TestRecoverHandlerPropagatesAbort(t *testing.T) {
	handler := recoverHandler(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic(http.ErrAbortHandler)
	}))
	defer func() {
		if got := recover(); got != http.ErrAbortHandler {
			t.Errorf("expected http.ErrAbortHandler, got %v", got)
		}
	}()
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
}
