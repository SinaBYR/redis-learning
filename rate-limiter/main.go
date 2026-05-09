package ratelimiter

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sinabyr/redis-learning/internal"
)

const (
	Limit  = 10
	Window = 60 * 1000000000 // nanoseconds
)

// The Lua Script: All logic happens inside Redis atomically
var rateLimitLua = `
local key = KEYS[1]
local now = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])
local clearBefore = now - window

-- 1. Remove old requests outside the current window
redis.call("ZREMRANGEBYSCORE", key, 0, clearBefore)

-- 2. Count how many requests are left
local amount = redis.call("ZCARD", key)

-- 3. Check if we are under the limit
if amount < limit then
    -- Add the current request
    redis.call("ZADD", key, now, now)
    -- Refresh TTL so the key expires after it's no longer useful
    redis.call("EXPIRE", key, window)
    return 1
else
    return 0
end
`

type RateLimiter struct {
	client *redis.Client
}

func (r *RateLimiter) Allow(ctx context.Context, userID string) (bool, error) {
	now := time.Now().UnixNano()

	// Execute the Lua script
	// Keys: [rate_limit:user123]
	// Args: [current_timestamp, window_size, max_limit]
	result, err := r.client.Eval(
		ctx,
		rateLimitLua,
		[]string{fmt.Sprintf("rate_limit:%s", userID)},
		now,
		Window,
		Limit,
	).Result()
	if err != nil {
		return false, err
	}

	return result.(int64) == 1, nil
}

func main() {
	ctx := context.Background()

	// 1. Connect to Redis
	client := internal.NewRedisClient()

	limiter := &RateLimiter{client: client}

	// 2. Simulate 15 requests for "user_1"
	userID := "user_1"
	for i := 1; i <= 15; i++ {
		allowed, err := limiter.Allow(ctx, userID)
		if err != nil {
			panic(err)
		}

		if allowed {
			fmt.Printf("Request %d: Allowed\n", i)
		} else {
			fmt.Printf("Request %d: Blocked (Rate Limit Exceeded)\n", i)
		}

		time.Sleep(200 * time.Millisecond)
	}
}
