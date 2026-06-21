package ratelimit

// multiSlidingWindowScript checks N (key, limit, window) pairs atomically in
// two phases: Phase 1 trims + counts every key without writing; Phase 2 writes
// to all keys only when every check passed. One EVAL replaces N separate calls.
//
// KEYS[i]                    = rate-limit key for spec i
// ARGV[1]                    = n (number of specs)
// ARGV[2]                    = current time in milliseconds
// ARGV[3]                    = unique member string (shared across all keys)
// For spec i (1..n):
//
//	ARGV[3 + (i-1)*3 + 1]   = limit
//	ARGV[3 + (i-1)*3 + 2]   = window in milliseconds
//	ARGV[3 + (i-1)*3 + 3]   = key TTL in milliseconds (window + 1 s buffer)
//
// Returns: {allowed (0/1), count, retryAfterMs, limit}
//
//	rejected → count/retryAfterMs/limit of the first blocking spec
//	admitted → count/limit of the most-constrained spec, retryAfterMs = 0
const multiSlidingWindowScript = `
local n      = tonumber(ARGV[1])
local now    = tonumber(ARGV[2])
local member = ARGV[3]

-- Phase 1: trim and count (read-only); fail fast on first violation
local counts = {}
for i = 1, n do
    local key    = KEYS[i]
    local lim    = tonumber(ARGV[3 + (i-1)*3 + 1])
    local window = tonumber(ARGV[3 + (i-1)*3 + 2])

    redis.call('ZREMRANGEBYSCORE', key, '-inf', now - window)
    local count = redis.call('ZCARD', key)
    counts[i]   = count

    if count >= lim then
        local oldest     = redis.call('ZRANGE', key, 0, 0, 'WITHSCORES')
        local retryAfter = 0
        if #oldest > 0 then
            retryAfter = tonumber(oldest[2]) + window - now
            if retryAfter < 0 then retryAfter = 0 end
        end
        return {0, count, retryAfter, lim}
    end
end

-- Phase 2: all checks passed — write to every key
local minRemaining = 2147483647
local minCount = 0
local minLimit = 0
for i = 1, n do
    local key = KEYS[i]
    local lim = tonumber(ARGV[3 + (i-1)*3 + 1])
    local ttl = tonumber(ARGV[3 + (i-1)*3 + 3])

    redis.call('ZADD', key, now, member)
    redis.call('PEXPIRE', key, ttl)

    local newCount  = counts[i] + 1
    local remaining = lim - newCount
    if remaining < minRemaining then
        minRemaining = remaining
        minCount     = newCount
        minLimit     = lim
    end
end

return {1, minCount, 0, minLimit}
`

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
