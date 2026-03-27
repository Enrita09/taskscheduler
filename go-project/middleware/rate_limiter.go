package middleware

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimiterMiddleware limits requests per client IP
func RateLimiterMiddleware(maxRequests int, window time.Duration) gin.HandlerFunc {
	type client struct {
		lastRequest time.Time
		allowance   int
	}
	clients := make(map[string]*client)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()
		cl, exists := clients[ip]
		if !exists || now.Sub(cl.lastRequest) > window {
			cl = &client{lastRequest: now, allowance: maxRequests - 1}
			clients[ip] = cl
		} else {
			if cl.allowance <= 0 {
				c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded"})
				return
			}
			cl.allowance--
			cl.lastRequest = now
		}
		c.Next()
	}
}
