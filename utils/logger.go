package utils

import (
	"log"
)

// Записываем информацию об операции с пользователем
func LogUserAction(action string, userID int) {
	log.Printf("AUDIT: action=%s, user_id=%d", action, userID)
}

// Записываем информацию об ошибке
func LogError(err error) {
	log.Printf("ERROR: %v", err)
}

// Отправляем уведомление об операции
func SendNotification(action string, userID int) {
	log.Printf("NOTIFICATION: action=%s, user_id=%d", action, userID)
}
