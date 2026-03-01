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

// Scan реализует интерфейс sql.Scanner для чтения из БД
/*func (p *Point) Scan(value interface{}) error {
	if value == nil {
		return nil
	}

	fmt.Printf("[DEBUG] Point.Scan получил тип: %T\n", value)

	switch v := value.(type) {
	case []byte:
		// Это WKB формат - нужно декодировать
		// Для простоты пока используем ST_AsText в запросе
		fmt.Printf("[DEBUG] Получены бинарные данные, длина: %d байт\n", len(v))
		return nil
	case string:
		// Если вдруг придет текст
		clean := strings.Trim(v, "()POINT ")
		parts := strings.FieldsFunc(clean, func(r rune) bool {
			return r == ',' || r == ' '
		})

		if len(parts) >= 2 {
			fmt.Sscanf(parts[0], "%f", &p.Lng)
			fmt.Sscanf(parts[1], "%f", &p.Lat)
		}
	}

	return nil
}*/

// Value реализует интерфейс driver.Valuer для сохранения в БД
func (p Point) Value() (driver.Value, error) {
	return fmt.Sprintf("POINT(%f %f)", p.Lng, p.Lat), nil
}

// User - модель пользователя
type User struct {
	ID           int       `db:"id" json:"id"`
	Login        string    `db:"login" json:"login"`
	Email        string    `db:"email" json:"email"`
	PasswordHash string    `db:"password_hash" json:"-"`
	FirstName    *string   `db:"first_name" json:"first_name,omitempty"`
	LastName     *string   `db:"last_name" json:"last_name,omitempty"`
	Patronymic   *string   `db:"patronymic" json:"patronymic,omitempty"`
	Phone        *string   `db:"phone" json:"phone,omitempty"`
	City         string    `db:"city" json:"city"`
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
