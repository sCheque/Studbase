package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"studbase/internal/database"
	"studbase/internal/models"

	"golang.org/x/crypto/bcrypt"
)

// Register обрабатывает регистрацию нового пользователя
func Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "invalid request body"}`, http.StatusBadRequest)
		return
	}

	// Валидация
	if req.Email == "" || req.Password == "" {
		http.Error(w, `{"error": "email and password required"}`, http.StatusBadRequest)
		return
	}

	// Хэшируем пароль
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, `{"error": "internal server error"}`, http.StatusInternalServerError)
		return
	}

	// Сохраняем пользователя
	result, err := database.DB.Exec(
		"INSERT INTO users (email, password_hash) VALUES (?, ?)",
		req.Email, hashedPassword,
	)
	if err != nil {
		http.Error(w, `{"error": "email already exists"}`, http.StatusConflict)
		return
	}

	userID, _ := result.LastInsertId()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"user_id": userID,
		"email":   req.Email,
	})
}

// Login обрабатывает вход пользователя
func Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "invalid request body"}`, http.StatusBadRequest)
		return
	}

	var user models.User
	var passwordHash string

	err := database.DB.QueryRow(
		"SELECT id, email, password_hash FROM users WHERE email = ?",
		req.Email,
	).Scan(&user.ID, &user.Email, &passwordHash)

	if err == sql.ErrNoRows {
		http.Error(w, `{"error": "invalid credentials"}`, http.StatusUnauthorized)
		return
	}
	if err != nil {
		http.Error(w, `{"error": "internal server error"}`, http.StatusInternalServerError)
		return
	}

	// Проверяем пароль
	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		http.Error(w, `{"error": "invalid credentials"}`, http.StatusUnauthorized)
		return
	}

	// Устанавливаем cookie
	http.SetCookie(w, &http.Cookie{
		Name:   "user_id",
		Value:  strconv.Itoa(user.ID),
		Path:   "/",
		MaxAge: 86400, // 24 часа
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.LoginResponse{
		UserID: user.ID,
		Email:  user.Email,
		Token:  "", // Для MVP используем cookie вместо токена
	})
}

// Logout обрабатывает выход пользователя
func Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:   "user_id",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "logged out successfully"})
}

// GetMe возвращает информацию о текущем пользователе
func GetMe(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("user_id")
	if err != nil {
		http.Error(w, `{"error": "unauthorized"}`, http.StatusUnauthorized)
		return
	}

	var user models.User
	err = database.DB.QueryRow(
		"SELECT id, email, reputation, role FROM users WHERE id = ?",
		cookie.Value,
	).Scan(&user.ID, &user.Email, &user.Reputation, &user.Role)

	if err != nil {
		http.Error(w, `{"error": "user not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}
