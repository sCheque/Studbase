package database

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

// DB глобальный объект базы данных
var DB *sql.DB

// InitDB инициализирует подключение к БД и создаёт таблицы
func InitDB(dataSourceName string) error {
	var err error
	DB, err = sql.Open("sqlite3", dataSourceName)
	if err != nil {
		return err
	}

	if err = DB.Ping(); err != nil {
		return err
	}

	if err = createTables(); err != nil {
		return err
	}

	log.Println("Database connected successfully")
	return nil
}

// createTables создаёт все необходимые таблицы
func createTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            email TEXT UNIQUE NOT NULL,
            password_hash TEXT NOT NULL,
            reputation REAL DEFAULT 0,
            role TEXT DEFAULT 'user',
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP
        );`,

		`CREATE TABLE IF NOT EXISTS materials (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            title TEXT NOT NULL,
            type TEXT NOT NULL,
            subject TEXT NOT NULL,
            description TEXT,
            file_url TEXT NOT NULL,
            author_id INTEGER,
            rating INTEGER DEFAULT 0,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            FOREIGN KEY(author_id) REFERENCES users(id) ON DELETE SET NULL
        );`,

		`CREATE TABLE IF NOT EXISTS votes (
            user_id INTEGER,
            material_id INTEGER,
            value INTEGER CHECK(value IN (-1, 1)),
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            PRIMARY KEY(user_id, material_id),
            FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE,
            FOREIGN KEY(material_id) REFERENCES materials(id) ON DELETE CASCADE
        );`,

		`CREATE INDEX IF NOT EXISTS idx_materials_search ON materials(title, description, subject);`,
		`CREATE INDEX IF NOT EXISTS idx_materials_rating ON materials(rating DESC);`,
	}

	for _, query := range queries {
		if _, err := DB.Exec(query); err != nil {
			return err
		}
	}

	log.Println("Database tables created successfully")
	return nil
}

// CloseDB закрывает соединение с БД
func CloseDB() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
