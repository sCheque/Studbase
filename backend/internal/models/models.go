package models

// User представляет пользователя системы
type User struct {
	ID         int     `json:"id"`
	Email      string  `json:"email"`
	Reputation float64 `json:"reputation"`
	Role       string  `json:"role"`
}

// Material представляет учебный материал
type Material struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Type        string `json:"type"`
	Subject     string `json:"subject"`
	Description string `json:"description"`
	FileURL     string `json:"file_url"`
	AuthorID    int    `json:"author_id"`
	AuthorEmail string `json:"author_email"`
	Rating      int    `json:"rating"`
	CreatedAt   string `json:"created_at"`
}

// RegisterRequest запрос на регистрацию
type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginRequest запрос на вход
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse ответ после входа
type LoginResponse struct {
	UserID int    `json:"user_id"`
	Email  string `json:"email"`
	Token  string `json:"token"`
}

// UploadRequest запрос на загрузку материала
type UploadRequest struct {
	Title       string `json:"title"`
	Type        string `json:"type"`
	Subject     string `json:"subject"`
	Description string `json:"description"`
	FileURL     string `json:"file_url"`
}

// VoteRequest запрос на голосование
type VoteRequest struct {
	MaterialID int `json:"material_id"`
	Value      int `json:"value"` // 1 = лайк, -1 = дизлайк
}

// SearchResponse ответ поиска
type SearchResponse struct {
	Materials []Material `json:"materials"`
	Total     int        `json:"total"`
}
