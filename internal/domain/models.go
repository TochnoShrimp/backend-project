package domain

import (
	"database/sql/driver"
	"fmt"
	"time"
)

// Point для геоданных
type Point struct {
	Lat float64 `json:"lat" db:"latitude"`
	Lng float64 `json:"lng" db:"longitude"`
}

// Value реализует интерфейс driver.Valuer для сохранения в БД
func (p Point) Value() (driver.Value, error) {
	return fmt.Sprintf("POINT(%f %f)", p.Lng, p.Lat), nil
}

type PasswordReset struct {
	ID        int       `db:"id" json:"id"`
	Email     string    `db:"email" json:"email"`
	Code      string    `db:"code" json:"code"`
	ExpiresAt time.Time `db:"expires_at" json:"expires_at"`
	Used      bool      `db:"used" json:"used"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

// User - модель пользователя
type User struct {
	ID           int       `db:"id" json:"id"`
	Login        string    `db:"login" json:"login"`
	Email        string    `db:"email" json:"email"`
	PasswordHash string    `db:"password_hash" json:"-"`
	Role         string    `db:"role" json:"role"`
	FirstName    *string   `db:"first_name" json:"first_name,omitempty"`
	LastName     *string   `db:"last_name" json:"last_name,omitempty"`
	Patronymic   *string   `db:"patronymic" json:"patronymic,omitempty"`
	Phone        *string   `db:"phone" json:"phone,omitempty"`
	City         string    `db:"city" json:"city"`
	Street       *string   `db:"street" json:"street,omitempty"`       // 👈 ДОБАВИТЬ
	House        *string   `db:"house" json:"house,omitempty"`         // 👈 ДОБАВИТЬ
	Apartment    *string   `db:"apartment" json:"apartment,omitempty"` // 👈 ДОБАВИТЬ
	AvatarURL    *string   `db:"avatar_url" json:"avatar_url,omitempty"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

// Incident - модель инцидента
type Incident struct {
	ID          int       `db:"id" json:"id"`
	UserID      int       `db:"user_id" json:"user_id"`
	RubricID    int       `db:"rubric_id" json:"rubric_id"`
	Title       string    `db:"title" json:"title"`
	Description string    `db:"description" json:"description"`
	Location    Point     `db:"location" json:"location"`
	AddressText *string   `db:"address_text" json:"address_text,omitempty"`
	Status      string    `db:"status" json:"status"`
	Photos      []string  `db:"-" json:"photos,omitempty"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}

// Photo - модель фотографии
type Photo struct {
	ID         int       `db:"id" json:"id"`
	IncidentID int       `db:"incident_id" json:"incident_id"`
	PhotoURL   string    `db:"photo_url" json:"photo_url"`
	IsMain     bool      `db:"is_main" json:"is_main"`
	UploadedAt time.Time `db:"uploaded_at" json:"uploaded_at"`
}

// Rubric - модель рубрики инцидента
type Rubric struct {
	ID                   int       `db:"id" json:"id"`
	Name                 string    `db:"name" json:"name"`
	Description          *string   `db:"description" json:"description,omitempty"`
	ResponsibleAuthority string    `db:"responsible_authority" json:"responsible_authority"`
	CreatedAt            time.Time `db:"created_at" json:"created_at"`
}

// Draft - модель черновика
type Draft struct {
	ID        int                    `db:"id" json:"id"`
	UserID    int                    `db:"user_id" json:"user_id"`
	RubricID  *int                   `db:"rubric_id" json:"rubric_id,omitempty"`
	DraftData map[string]interface{} `db:"draft_data" json:"draft_data"`
	CreatedAt time.Time              `db:"created_at" json:"created_at"`
	UpdatedAt time.Time              `db:"updated_at" json:"updated_at"`
}

// Notification - модель уведомления
type Notification struct {
	ID        int       `db:"id" json:"id"`
	UserID    int       `db:"user_id" json:"user_id"`
	Title     string    `db:"title" json:"title"`
	Message   string    `db:"message" json:"message"`
	IsRead    bool      `db:"is_read" json:"is_read"`
	Type      string    `db:"type" json:"type"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}
