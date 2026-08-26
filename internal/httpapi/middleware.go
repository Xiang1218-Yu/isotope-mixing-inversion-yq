package httpapi

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type requestIDKey struct{}

type requestCounter struct {
	started time.Time
	count   int
}

type rateLimiter struct {
	mu      sync.Mutex
	burst   int
	window  time.Duration
	clients map[string]requestCounter
}

func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		id := request.Header.Get("X-Request-ID")
		if id == "" {
			id = strconv.FormatInt(time.Now().UnixNano(), 10)
		}
		request = request.WithContext(context.WithValue(request.Context(), requestIDKey{}, id))
		writer.Header().Set("X-Request-ID", id)
		next.ServeHTTP(writer, request)
	})
}

func withLogging(next http.Handler, logger *log.Logger) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		started := time.Now()
		next.ServeHTTP(writer, request)
		if logger != nil {
			requestID, _ := request.Context().Value(requestIDKey{}).(string)
			logger.Printf("request_id=%s method=%s path=%s duration=%s", requestID, request.Method, request.URL.Path, time.Since(started).Round(time.Microsecond))
		}
	})
}

func withRateLimit(next http.Handler, burst int, window time.Duration) http.Handler {
	limiter := newRateLimiter(burst, window)
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if !limiter.allow(request.RemoteAddr) {
			writeErrorStatus(writer, http.StatusTooManyRequests, "request rate limit exceeded")
			return
		}
		next.ServeHTTP(writer, request)
	})
}

func newRateLimiter(burst int, window time.Duration) *rateLimiter {
	if burst < 1 {
		burst = 1
	}
	if window <= 0 {
		window = time.Minute
	}
	return &rateLimiter{burst: burst, window: window, clients: map[string]requestCounter{}}
}

func (limiter *rateLimiter) allow(client string) bool {
	now := time.Now()
	limiter.mu.Lock()
	defer limiter.mu.Unlock()
	state, ok := limiter.clients[client]
	if !ok || now.Sub(state.started) >= limiter.window {
		limiter.clients[client] = requestCounter{started: now, count: 1}
		return true
	}
	if state.count >= limiter.burst {
		return false
	}
	state.count++
	limiter.clients[client] = state
	return true
}
