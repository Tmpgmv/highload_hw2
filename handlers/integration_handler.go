package handlers

import (
	"context"
	"net/http"
	"os"
	"time"

	"go-microservice/services"
	"go-microservice/utils"
)

// Выгружаем список пользователей в S3-хранилище
func ExportUsersHandler(w http.ResponseWriter, r *http.Request) {
	endpoint := os.Getenv("MINIO_ENDPOINT")
	accessKey := os.Getenv("MINIO_ACCESS_KEY")
	secretKey := os.Getenv("MINIO_SECRET_KEY")
	bucket := os.Getenv("MINIO_BUCKET")
	secure := os.Getenv("MINIO_SECURE") == "true"

	// Проверяем настройки подключения
	if endpoint == "" || accessKey == "" ||
		secretKey == "" || bucket == "" {
		http.Error(w, "MinIO не настроен",
			http.StatusServiceUnavailable)
		return
	}

	// Создаем клиент MinIO
	integrationService, err := services.NewIntegrationService(
		endpoint,
		accessKey,
		secretKey,
		bucket,
		secure,
	)

	if err != nil {
		go utils.LogError(err)
		http.Error(w, "Ошибка создания клиента MinIO",
			http.StatusInternalServerError)
		return
	}

	// Получаем список пользователей
	users := userService.GetAll()

	// Ограничиваем время выполнения операции
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	// Загружаем данные в хранилище
	if err := integrationService.ExportUsers(ctx, users); err != nil {
		go utils.LogError(err)
		http.Error(w, "Ошибка экспорта пользователей",
			http.StatusBadGateway)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Экспорт выполнен успешно",
		"file":    "users.json",
		"count":   len(users),
	})
}
