package services

import (
	"bytes"
	"context"
	"encoding/json"

	"go-microservice/models"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type IntegrationService struct {
	client *minio.Client
	bucket string
}

// Создаем клиент для подключения к MinIO
func NewIntegrationService(endpoint, accessKey, secretKey, bucket string, secure bool) (*IntegrationService, error) {
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: secure,
	})

	if err != nil {
		return nil, err
	}

	return &IntegrationService{
		client: client,
		bucket: bucket,
	}, nil
}

// Сохраняем список пользователей в S3-хранилище
func (s *IntegrationService) ExportUsers(ctx context.Context, users []models.User) error {
	data, err := json.Marshal(users)
	if err != nil {
		return err
	}

	reader := bytes.NewReader(data)

	_, err = s.client.PutObject(
		ctx,
		s.bucket,
		"users.json",
		reader,
		int64(len(data)),
		minio.PutObjectOptions{
			ContentType: "application/json",
		},
	)

	return err
}
