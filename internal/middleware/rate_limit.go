package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type rateLimiter struct {
	visits map[string][]time.Time
	mu     sync.Mutex
}

func NewRateLimiter() *rateLimiter {
	return &rateLimiter{
		visits: make(map[string][]time.Time),
	}
}

func (rl *rateLimiter) cleanup() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	for ip, visits := range rl.visits {
		var recent []time.Time
		for _, visit := range visits {
			if time.Since(visit) < time.Minute {
				recent = append(recent, visit)
			}
		}
		if len(recent) == 0 {
			delete(rl.visits, ip)
		} else {
			rl.visits[ip] = recent
		}
	}
}

func (rl *rateLimiter) Allow(ip string, limit int) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	visits := rl.visits[ip]

	// Удаляем старые визиты (старше 1 минуты)
	var recent []time.Time
	for _, visit := range visits {
		if now.Sub(visit) < time.Minute {
			recent = append(recent, visit)
		}
	}

	if len(recent) >= limit {
		return false
	}

	recent = append(recent, now)
	rl.visits[ip] = recent
	return true
}

func RateLimit(limit int) gin.HandlerFunc {
	limiter := NewRateLimiter()

	// Запускаем очистку каждую минуту
	go func() {
		for {
			time.Sleep(time.Minute)
			limiter.cleanup()
		}
	}()

	return func(c *gin.Context) {
		ip := c.ClientIP()
		if !limiter.Allow(ip, limit) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
