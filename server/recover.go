package server

import (
	"net/http"
	"runtime/debug"

	"github.com/rs/zerolog/log"
)

// recoverHandler keeps chi's response behavior but sends panics to the
// configured logger using the same fields as festivals-server-tools.
func recoverHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			recovered := recover()
			if recovered == nil {
				return
			}
			if recovered == http.ErrAbortHandler {
				panic(recovered)
			}

			log.Error().
				Interface("recover_info", recovered).
				Str("request_id", r.Header.Get("X-Request-ID")).
				Bytes("debug_stack", debug.Stack()).
				Msg("Recovered from panicking routine")

			if r.Header.Get("Connection") != "Upgrade" {
				w.WriteHeader(http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
