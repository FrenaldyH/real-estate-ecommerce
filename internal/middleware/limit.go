package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/response"
)

// RateLimit allows each client IP at most perMinute requests in every one-minute window.
// Counters live in memory, so each server instance counts separately;
// move them to Redis if the API ever runs on more than one instance.
func RateLimit(perMinute int) gin.HandlerFunc {
	var (
		mu    sync.Mutex
		start time.Time
		hits  map[string]int
	)
	return func(c *gin.Context) {
		mu.Lock()
		// Dropping the whole map every minute also keeps memory bounded.
		if now := time.Now(); now.Sub(start) >= time.Minute {
			start, hits = now, map[string]int{}
		}
		ip := c.ClientIP()
		hits[ip]++
		over := hits[ip] > perMinute
		mu.Unlock()

		if over {
			response.TooManyRequests(c)
			c.Abort()
			return
		}
		c.Next()
	}
}

// MaxBody rejects request bodies larger than n bytes while they are being read.
func MaxBody(n int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, n)
		c.Next()
	}
}
