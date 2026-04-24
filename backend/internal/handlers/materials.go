package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"studbase/internal/database"
	"studbase/internal/middleware"
	"studbase/internal/models"
)

// UploadMaterial обрабатывает загрузку нового материала
func UploadMaterial(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := middleware.GetUserID(r)
	if !ok {
		http.Error(w, `{"error": "unauthorized"}`, http.StatusUnauthorized)
		return
	}

	var req models.UploadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "invalid request body"}`, http.StatusBadRequest)
		return
	}

	// Валидация
	if req.Title == "" || req.Type == "" || req.Subject == "" || req.FileURL == "" {
		http.Error(w, `{"error": "all fields are required"}`, http.StatusBadRequest)
		return
	}

	// Вставляем материал
	result, err := database.DB.Exec(`
        INSERT INTO materials (title, type, subject, description, file_url, author_id)
        VALUES (?, ?, ?, ?, ?, ?)
    `, req.Title, req.Type, req.Subject, req.Description, req.FileURL, userID)

	if err != nil {
		http.Error(w, `{"error": "failed to upload material"}`, http.StatusInternalServerError)
		return
	}

	materialID, _ := result.LastInsertId()

	// Обновляем репутацию автора (+1 за загрузку)
	database.DB.Exec("UPDATE users SET reputation = reputation + 1 WHERE id = ?", userID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":     "material uploaded successfully",
		"material_id": materialID,
	})
}

// GetMaterial возвращает материал по ID
func GetMaterial(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/api/materials/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, `{"error": "invalid material id"}`, http.StatusBadRequest)
		return
	}

	var material models.Material
	err = database.DB.QueryRow(`
        SELECT m.id, m.title, m.type, m.subject, m.description, m.file_url, 
               m.author_id, u.email, m.rating, m.created_at
        FROM materials m
        JOIN users u ON m.author_id = u.id
        WHERE m.id = ?
    `, id).Scan(
		&material.ID, &material.Title, &material.Type, &material.Subject,
		&material.Description, &material.FileURL, &material.AuthorID,
		&material.AuthorEmail, &material.Rating, &material.CreatedAt,
	)

	if err == sql.ErrNoRows {
		http.Error(w, `{"error": "material not found"}`, http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, `{"error": "internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(material)
}
