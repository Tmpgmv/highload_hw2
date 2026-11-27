package utils

import (
	"net/http"

	"golang.org/x/time/rate"
)

// Создаем ограничитель количества запросов
var limiter = rate.NewLimiter(rate.Limit(1000), 5000)

// Проверяем, не превышен ли лимит запросов
func RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !limiter.Allow() {
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}
