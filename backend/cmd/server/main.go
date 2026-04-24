package main

import (
	"log"
	"net/http"
	"studbase/internal/database"
	"studbase/internal/handlers"
	"studbase/internal/middleware"
)

func main() {
	// Инициализация базы данных
	if err := database.InitDB("./studbase.db"); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer database.CloseDB()

	// Настройка CORS с поддержкой credentials
	corsMiddleware := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next(w, r)
		}
	}

	// Публичные маршруты
	http.HandleFunc("/api/register", corsMiddleware(handlers.Register))
	http.HandleFunc("/api/login", corsMiddleware(handlers.Login))
	http.HandleFunc("/api/search", corsMiddleware(handlers.SearchMaterials))
	http.HandleFunc("/api/materials/top", corsMiddleware(handlers.GetTopMaterials))
	http.HandleFunc("/api/materials/", corsMiddleware(handlers.GetMaterial))

	// Защищённые маршруты
	http.HandleFunc("/api/logout", corsMiddleware(middleware.AuthMiddleware(handlers.Logout)))
	http.HandleFunc("/api/me", corsMiddleware(middleware.AuthMiddleware(handlers.GetMe)))
	http.HandleFunc("/api/upload", corsMiddleware(middleware.AuthMiddleware(handlers.UploadMaterial)))
	http.HandleFunc("/api/vote", corsMiddleware(middleware.AuthMiddleware(handlers.VoteMaterial)))

	log.Println("Server starting on http://localhost:8080")
	log.Println("Allowed CORS origin: http://localhost:5173")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
