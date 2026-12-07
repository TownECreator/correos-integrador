package servidor

import (
	"log"
	"net/http"
)

// recoveryWriter tracks whether a final HTTP response has already started.
// The application serves JSON and static files, not streaming or WebSockets.
type recoveryWriter struct {
	http.ResponseWriter
	committed bool
}

func (w *recoveryWriter) WriteHeader(code int) {
	if w.committed {
		return
	}
	w.ResponseWriter.WriteHeader(code)
	if code >= 200 || code == http.StatusSwitchingProtocols {
		w.committed = true
	}
}

func (w *recoveryWriter) Write(p []byte) (int, error) {
	if !w.committed {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(p)
}

// RecoverHTTP runs in the goroutine that net/http uses for each request.
// It never logs the panic value, request body, headers or token.
func RecoverHTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writer := &recoveryWriter{ResponseWriter: w}
		defer func() {
			if value := recover(); value != nil {
				if value == http.ErrAbortHandler {
					panic(http.ErrAbortHandler)
				}
				log.Print("[ERROR] Pánico recuperado durante una solicitud HTTP")
				if writer.committed {
					// Cannot change a response already sent. Abort this request
					// without appending JSON or disclosing the panic to the client.
					panic(http.ErrAbortHandler)
				}
				// Discard any response headers prepared by the failed handler.
				// Preserve security policy headers set by the web middleware.
				for name := range w.Header() {
					switch http.CanonicalHeaderKey(name) {
					case "Content-Security-Policy", "Referrer-Policy", "X-Content-Type-Options", "Strict-Transport-Security":
					default:
						w.Header().Del(name)
					}
				}
				w.Header().Set("Cache-Control", "no-store")
				w.Header().Set("X-Content-Type-Options", "nosniff")
				writeJSON(writer, http.StatusInternalServerError, map[string]string{
					"error": "error interno del servidor; intenta nuevamente",
				})
			}
		}()
		next.ServeHTTP(writer, r)
	})
}

// RunSafely must be invoked inside the goroutine it protects. The caller
// decides how to handle a failed task; it must not silently retry mutations.
func RunSafely(task func()) (ok bool) {
	defer func() {
		if recover() != nil {
			log.Print("[ERROR] Pánico recuperado en una tarea concurrente")
			ok = false
		}
	}()
	task()
	return true
}
