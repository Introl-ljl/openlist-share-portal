package middleware

import (
	"net/http"
	"sync"

	"golang.org/x/time/rate"

	"github.com/gin-gonic/gin"
)

type LoginRateLimiter struct {
	visitors sync.Map
	rate     rate.Limit
	burst    int
}

func NewLoginRateLimiter() *LoginRateLimiter {
	return &LoginRateLimiter{
		rate:  5.0 / 60.0, // 5 requests per minute
		burst: 5,
	}
}

func (l *LoginRateLimiter) getLimiter(ip string) *rate.Limiter {
	actual, _ := l.visitors.LoadOrStore(ip, rate.NewLimiter(l.rate, l.burst))
	return actual.(*rate.Limiter)
}

func LoginRateLimit() gin.HandlerFunc {
	limiter := NewLoginRateLimiter()
	return func(c *gin.Context) {
		ip := c.GetHeader("X-Forwarded-For")
		if ip == "" {
			ip = c.ClientIP()
		}
		if !limiter.getLimiter(ip).Allow() {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code":    429,
				"message": "too many requests, please try again later",
			})
			return
		}
		c.Next()
	}
}
