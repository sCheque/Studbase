package handlers

import (
	"encoding/json"
	"net/http"
	"studbase/internal/database"
	"studbase/internal/models"
)

// SearchMaterials ищет материалы по запросу
func SearchMaterials(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		http.Error(w, `{"error": "search query is required"}`, http.StatusBadRequest)
		return
	}

	// Поиск по названию, описанию и предмету
	rows, err := database.DB.Query(`
        SELECT m.id, m.title, m.type, m.subject, m.description, m.file_url, 
               m.author_id, u.email, m.rating, m.created_at
        FROM materials m
        JOIN users u ON m.author_id = u.id
        WHERE m.title LIKE ? OR m.description LIKE ? OR m.subject LIKE ?
        ORDER BY m.rating DESC
        LIMIT 50
    `, "%"+query+"%", "%"+query+"%", "%"+query+"%")

	if err != nil {
		http.Error(w, `{"error": "search failed"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var materials []models.Material
	for rows.Next() {
		var m models.Material
		err := rows.Scan(
			&m.ID, &m.Title, &m.Type, &m.Subject, &m.Description,
			&m.FileURL, &m.AuthorID, &m.AuthorEmail, &m.Rating, &m.CreatedAt,
		)
		if err != nil {
			continue
		}
		materials = append(materials, m)
	}

	response := models.SearchResponse{
		Materials: materials,
		Total:     len(materials),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetTopMaterials возвращает топ материалов по рейтингу
func GetTopMaterials(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(`
        SELECT m.id, m.title, m.type, m.subject, m.description, m.file_url, 
               m.author_id, u.email, m.rating, m.created_at
        FROM materials m
        JOIN users u ON m.author_id = u.id
        ORDER BY m.rating DESC
        LIMIT 20
    `)

	if err != nil {
		http.Error(w, `{"error": "failed to fetch top materials"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var materials []models.Material
	for rows.Next() {
		var m models.Material
		err := rows.Scan(
			&m.ID, &m.Title, &m.Type, &m.Subject, &m.Description,
			&m.FileURL, &m.AuthorID, &m.AuthorEmail, &m.Rating, &m.CreatedAt,
		)
		if err != nil {
			continue
		}
		materials = append(materials, m)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(materials)
}
