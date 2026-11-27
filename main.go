package main

import (
	"log"
	"net/http"
	"time"

	"go-microservice/handlers"
	"go-microservice/metrics"
	"go-microservice/utils"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	// Создаем маршрутизатор
	router := mux.NewRouter()

	// Создаем маршрутизатор для API
	api := router.PathPrefix("/api").Subrouter()

	// Подключаем сбор метрик и ограничение запросов
	api.Use(metrics.MetricsMiddleware)
	api.Use(utils.RateLimitMiddleware)

	// Регистрируем маршруты для работы с пользователями
	api.HandleFunc("/users", handlers.GetUsersHandler).Methods("GET")
	api.HandleFunc("/users/{id}", handlers.GetUserHandler).Methods("GET")
	api.HandleFunc("/users", handlers.CreateUserHandler).Methods("POST")
	api.HandleFunc("/users/{id}", handlers.UpdateUserHandler).Methods("PUT")
	api.HandleFunc("/users/{id}", handlers.DeleteUserHandler).Methods("DELETE")

	// Регистрируем маршрут для экспорта пользователей
	api.HandleFunc("/integration/export", handlers.ExportUsersHandler).Methods("POST")

	// Регистрируем маршрут для метрик Prometheus
	router.Handle("/metrics", promhttp.Handler()).Methods("GET")

	// Настраиваем HTTP-сервер
	server := &http.Server{
		Addr:         ":8080",
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Запускаем сервер
	log.Println("Сервер запущен на порту 8080")

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
