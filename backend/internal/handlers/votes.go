package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"studbase/internal/database"
	"studbase/internal/middleware"
	"studbase/internal/models"
)

// VoteMaterial обрабатывает голосование за материал
func VoteMaterial(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := middleware.GetUserID(r)
	if !ok {
		http.Error(w, `{"error": "unauthorized"}`, http.StatusUnauthorized)
		return
	}

	var req models.VoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.Value != 1 && req.Value != -1 {
		http.Error(w, `{"error": "vote value must be 1 or -1"}`, http.StatusBadRequest)
		return
	}

	// Проверяем, голосовал ли пользователь уже
	var existingValue int
	err := database.DB.QueryRow(`
        SELECT value FROM votes WHERE user_id = ? AND material_id = ?
    `, userID, req.MaterialID).Scan(&existingValue)

	if err == sql.ErrNoRows {
		// Новый голос
		_, err = database.DB.Exec(`
            INSERT INTO votes (user_id, material_id, value) VALUES (?, ?, ?)
        `, userID, req.MaterialID, req.Value)

		if err == nil {
			// Обновляем рейтинг материала
			database.DB.Exec(`
                UPDATE materials SET rating = rating + ? WHERE id = ?
            `, req.Value, req.MaterialID)

			// Обновляем репутацию автора
			var authorID int
			database.DB.QueryRow("SELECT author_id FROM materials WHERE id = ?", req.MaterialID).Scan(&authorID)
			database.DB.Exec(`
                UPDATE users SET reputation = reputation + ? WHERE id = ?
            `, float64(req.Value)*0.5, authorID)
		}
	} else if existingValue != req.Value {
		// Меняем голос
		_, err = database.DB.Exec(`
            UPDATE votes SET value = ? WHERE user_id = ? AND material_id = ?
        `, req.Value, userID, req.MaterialID)

		if err == nil {
			// Обновляем рейтинг материала
			diff := req.Value - existingValue
			database.DB.Exec(`
                UPDATE materials SET rating = rating + ? WHERE id = ?
            `, diff, req.MaterialID)

			// Обновляем репутацию автора
			var authorID int
			database.DB.QueryRow("SELECT author_id FROM materials WHERE id = ?", req.MaterialID).Scan(&authorID)
			database.DB.Exec(`
                UPDATE users SET reputation = reputation + ? WHERE id = ?
            `, float64(diff)*0.5, authorID)
		}
	}

	if err != nil {
		http.Error(w, `{"error": "failed to vote"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "vote recorded"})
}
