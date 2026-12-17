package api

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// RateLimiter is a sliding-window limiter keyed by client IP, with an
// optional global cap across all clients. A limit of 0 disables that check.
type RateLimiter struct {
	mu          sync.Mutex
	perIP       map[string][]time.Time
	global      []time.Time
	ipLimit     int
	globalLimit int
	window      time.Duration
	now         func() time.Time
}

func NewRateLimiter(ipLimit, globalLimit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		perIP:       make(map[string][]time.Time),
		ipLimit:     ipLimit,
		globalLimit: globalLimit,
		window:      window,
		now:         time.Now,
	}
}

// Allow records an event for ip and reports whether it is within the limits.
// Rejected attempts are not recorded.
func (rl *RateLimiter) Allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := rl.now()
	cutoff := now.Add(-rl.window)

	// Prune everything so the map can't grow without bound.
	rl.global = pruneOld(rl.global, cutoff)
	for k, v := range rl.perIP {
		if v = pruneOld(v, cutoff); len(v) == 0 {
			delete(rl.perIP, k)
		} else {
			rl.perIP[k] = v
		}
	}

	if rl.globalLimit > 0 && len(rl.global) >= rl.globalLimit {
		return false
	}
	if rl.ipLimit > 0 && len(rl.perIP[ip]) >= rl.ipLimit {
		return false
	}

	rl.global = append(rl.global, now)
	rl.perIP[ip] = append(rl.perIP[ip], now)
	return true
}

func pruneOld(times []time.Time, cutoff time.Time) []time.Time {
	var kept []time.Time
	for _, t := range times {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	return kept
}

// clientIP returns the caller's IP. On Fly.io the edge proxy sets
// Fly-Client-IP (overwriting any client-supplied value), so it can be trusted.
// X-Forwarded-For is not used because clients can prepend arbitrary values.
func clientIP(r *http.Request) string {
	if ip := strings.TrimSpace(r.Header.Get("Fly-Client-IP")); ip != "" {
		return ip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// RateLimitMiddleware limits bursts: 5 per IP per minute, 30 global per minute.
func RateLimitMiddleware(next http.Handler) http.Handler {
	rl := NewRateLimiter(5, 30, time.Minute)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !rl.Allow(clientIP(r)) {
			httpError(w, "too many attempts, try again later", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
