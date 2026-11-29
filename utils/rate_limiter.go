package utils

import (
    "net/http"
    "os"
    "strconv"

    "golang.org/x/time/rate"
)

func getEnvInt(key string, defaultValue int) int {
    value := os.Getenv(key)

    if value == "" {
        return defaultValue
    }

    number, err := strconv.Atoi(value)

    if err != nil || number <= 0 {
        return defaultValue
    }

    return number
}

var (
    rateLimit = getEnvInt("RATE_LIMIT", 1000)
    rateBurst = getEnvInt("RATE_BURST", 5000)

    limiter = rate.NewLimiter(rate.Limit(rateLimit), rateBurst)
)

func RateLimitMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if !limiter.Allow() {
            http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
            return
        }

        next.ServeHTTP(w, r)
    })
}