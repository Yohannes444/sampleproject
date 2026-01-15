package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"golang.org/x/time/rate"
)

// RateLimiter provides rate limiting using token bucket algorithm
type RateLimiter struct {
	limiter *rate.Limiter
	redis   *redis.Client
}

func NewRateLimiter(rps int, redisClient *redis.Client) *RateLimiter {
	return &RateLimiter{
		limiter: rate.NewLimiter(rate.Limit(rps), rps*2),
		redis:   redisClient,
	}
}

// RateLimitMiddleware provides rate limiting per IP
func RateLimitMiddleware(redisClient *redis.Client, rps int) gin.HandlerFunc {
	return func(c *gin.Context) {
		clientIP := c.ClientIP()
		key := fmt.Sprintf("rate_limit:%s", clientIP)

		// Check current count
		count, err := redisClient.Get(context.Background(), key).Result()
		if err == redis.Nil {
			// First request
			redisClient.Set(context.Background(), key, "1", time.Second)
			c.Next()
			return
		}

		currentCount, _ := strconv.Atoi(count)
		if currentCount >= rps {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			c.Abort()
			return
		}

		// Increment count
		redisClient.Incr(context.Background(), key)
		redisClient.Expire(context.Background(), key, time.Second)

		c.Next()
	}
}

