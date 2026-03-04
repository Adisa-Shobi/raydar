package ratelimit

// slidingWindowScript is an atomic Lua script that implements a sliding window
// rate limiter using a Redis sorted set. Each request is stored as a member
// with the current timestamp as both score and member value.
//
// KEYS[1] = rate limit key (e.g. "rl:auth:192.168.1.1")
// ARGV[1] = window size in milliseconds
// ARGV[2] = max requests allowed in window
// ARGV[3] = current time in milliseconds
// ARGV[4] = unique member value (timestamp + random suffix)
// ARGV[5] = key TTL in milliseconds (window + 1s buffer)
//
// Returns: {allowed (0/1), count, retryAfterMs}
const slidingWindowScript = `
local key     = KEYS[1]
local window  = tonumber(ARGV[1])
local limit   = tonumber(ARGV[2])
local now     = tonumber(ARGV[3])
local member  = ARGV[4]
local ttl     = tonumber(ARGV[5])

-- Remove entries outside the current window
redis.call('ZREMRANGEBYSCORE', key, '-inf', now - window)

-- Count remaining entries
local count = redis.call('ZCARD', key)

if count >= limit then
    -- Rejected: calculate retry-after from oldest entry
    local oldest = redis.call('ZRANGE', key, 0, 0, 'WITHSCORES')
    local retryAfter = 0
    if #oldest > 0 then
        retryAfter = tonumber(oldest[2]) + window - now
        if retryAfter < 0 then
            retryAfter = 0
        end
    end
    return {0, count, retryAfter}
end

-- Allowed: add this request and set expiry
redis.call('ZADD', key, now, member)
redis.call('PEXPIRE', key, ttl)

return {1, count + 1, 0}
`
