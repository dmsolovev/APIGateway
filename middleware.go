package main

import (
	"log"
	"net/http"
	"time"
)

// Middleware для логирования с request_id из параметров URL или заголовков
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		requestID := r.URL.Query().Get("request_id")
		if requestID == "" {
			requestID = r.Header.Get("X-Request-ID")
		}

		rw := &responseWriter{w, http.StatusOK}
		next.ServeHTTP(rw, r)

		clientIP := r.RemoteAddr
		statusCode := rw.statusCode

		log.Printf("[request_id=%s] %s %s from %s responded %d in %v\n",
			requestID, r.Method, r.URL.Path, clientIP, statusCode, time.Since(start))
	})
}

// Обёртка, чтобы получить код ответа
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
