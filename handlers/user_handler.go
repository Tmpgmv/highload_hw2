package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"strconv"
	"strings"

	"go-microservice/models"
	"go-microservice/services"
	"go-microservice/utils"

	"github.com/gorilla/mux"
)

var userService = services.NewUserService()

// Отправляем ответ в формате JSON
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		go utils.LogError(err)
	}
}

// Проверяем данные пользователя
func validateUser(user models.User) error {
	if strings.TrimSpace(user.Name) == "" {
		return errors.New("имя не должно быть пустым")
	}

	address, err := mail.ParseAddress(user.Email)
	if err != nil || address.Address != user.Email {
		return errors.New("некорректный email")
	}

	return nil
}

// Получаем ID пользователя из адреса запроса
func getUserID(r *http.Request) (int, error) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])

	if err != nil || id <= 0 {
		return 0, errors.New("некорректный ID пользователя")
	}

	return id, nil
}

// Получаем список всех пользователей
func GetUsersHandler(w http.ResponseWriter, r *http.Request) {
	users := userService.GetAll()

	writeJSON(w, http.StatusOK, users)
}

// Получаем пользователя по ID
func GetUserHandler(w http.ResponseWriter, r *http.Request) {
	id, err := getUserID(r)
	if err != nil {
		go utils.LogError(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	user, exists := userService.GetByID(id)
	if !exists {
		http.Error(w, "Пользователь не найден", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, user)
}

// Создаем нового пользователя
func CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	var user models.User

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		go utils.LogError(err)
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}

	if err := validateUser(user); err != nil {
		go utils.LogError(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	savedUser := userService.Create(user)

	go utils.LogUserAction("CREATE", savedUser.ID)
	go utils.SendNotification("CREATE", savedUser.ID)

	writeJSON(w, http.StatusCreated, savedUser)
}

// Обновляем данные пользователя
func UpdateUserHandler(w http.ResponseWriter, r *http.Request) {
	id, err := getUserID(r)
	if err != nil {
		go utils.LogError(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var user models.User

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		go utils.LogError(err)
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}

	if err := validateUser(user); err != nil {
		go utils.LogError(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	updatedUser, exists := userService.Update(id, user)
	if !exists {
		http.Error(w, "Пользователь не найден", http.StatusNotFound)
		return
	}

	go utils.LogUserAction("UPDATE", id)
	go utils.SendNotification("UPDATE", id)

	writeJSON(w, http.StatusOK, updatedUser)
}

// Удаляем пользователя
func DeleteUserHandler(w http.ResponseWriter, r *http.Request) {
	id, err := getUserID(r)
	if err != nil {
		go utils.LogError(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if !userService.Delete(id) {
		http.Error(w, "Пользователь не найден", http.StatusNotFound)
		return
	}

	go utils.LogUserAction("DELETE", id)
	go utils.SendNotification("DELETE", id)

	w.WriteHeader(http.StatusNoContent)
}
