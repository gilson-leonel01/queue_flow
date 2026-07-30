package httpx

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"runtime/debug"
	"time"

	"github.com/seu-usuario/queueflow/internal/platform/dbx"
	"github.com/seu-usuario/queueflow/internal/platform/uuid"
)

type contextKey string

const requestIDKey contextKey = "request_id"

type responseRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (r *responseRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}
func (r *responseRecorder) Write(body []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	n, err := r.ResponseWriter.Write(body)
	r.bytes += n
	return n, err
}

func Wrap(handler http.Handler, logger *slog.Logger, timeout time.Duration) http.Handler {
	handler = requestLogger(handler, logger)
	handler = recovery(handler, logger)
	handler = requestID(handler)
	return http.TimeoutHandler(handler, timeout, `{"error":{"code":"timeout","message":"tempo limite excedido"}}`)
}

func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = uuid.New().String()
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey, id)))
	})
}

func recovery(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				logger.Error("panic recovered", "panic", recovered, "stack", string(debug.Stack()))
				WriteError(w, http.StatusInternalServerError, "internal_error", "erro interno")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func requestLogger(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &responseRecorder{ResponseWriter: w}
		next.ServeHTTP(recorder, r)
		logger.Info("http request", "method", r.Method, "path", r.URL.Path, "status", recorder.status, "bytes", recorder.bytes,
			"duration_ms", time.Since(start).Milliseconds(), "request_id", r.Context().Value(requestIDKey))
	})
}

func MountHealth(mux *http.ServeMux, postgres, mysql *dbx.DB) {
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, _ *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := postgres.PingContext(ctx); err != nil {
			WriteError(w, http.StatusServiceUnavailable, "postgres_unavailable", "PostgreSQL indisponível")
			return
		}
		if err := mysql.PingContext(ctx); err != nil {
			WriteError(w, http.StatusServiceUnavailable, "mysql_unavailable", "MySQL indisponível")
			return
		}
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
}

func MountSwagger(mux *http.ServeMux, openAPIFile string) {
	mux.HandleFunc("GET /swagger/openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		content, err := os.ReadFile(openAPIFile)
		if err != nil {
			WriteError(w, http.StatusInternalServerError, "openapi_unavailable", fmt.Sprintf("não foi possível carregar o OpenAPI: %v", err))
			return
		}
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write(content)
	})
	mux.HandleFunc("GET /swagger/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(swaggerHTML))
	})
}

const swaggerHTML = `<!doctype html><html><head><meta charset="utf-8"><title>API Swagger</title><link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css"></head><body><div id="swagger-ui"></div><script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script><script>SwaggerUIBundle({url:'/swagger/openapi.yaml',dom_id:'#swagger-ui',deepLinking:true});</script></body></html>`
