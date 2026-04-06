package postgres

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"time"

	"backend-project/internal/domain"

	"github.com/jmoiron/sqlx"
)

// Временная структура для чтения из БД
type incidentRow struct {
	ID          int       `db:"id"`
	UserID      int       `db:"user_id"`
	RubricID    int       `db:"rubric_id"`
	Title       string    `db:"title"`
	Description string    `db:"description"`
	Longitude   float64   `db:"longitude"`
	Latitude    float64   `db:"latitude"`
	AddressText *string   `db:"address_text"`
	Status      string    `db:"status"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}

type IncidentRepo struct {
	db *sqlx.DB
}

func NewIncidentRepo(db *sqlx.DB) *IncidentRepo {
	return &IncidentRepo{db: db}
}

// Create - создание нового инцидента
func (r *IncidentRepo) Create(ctx context.Context, incident *domain.Incident) error {
	query := `
		INSERT INTO incidents (
			user_id, rubric_id, title, description, 
			location, address_text, status
		) VALUES (
			$1, $2, $3, $4,
			ST_SetSRID(ST_MakePoint($5, $6), 4326),
			$7, $8
		)
		RETURNING id, created_at, updated_at
	`

	// В ST_MakePoint сначала долгота (lng), потом широта (lat)!
	err := r.db.QueryRowContext(
		ctx, query,
		incident.UserID, incident.RubricID, incident.Title, incident.Description,
		incident.Location.Lng, incident.Location.Lat,
		incident.AddressText, incident.Status,
	).Scan(&incident.ID, &incident.CreatedAt, &incident.UpdatedAt)

	return err
}

// GetByUser - получение всех инцидентов пользователя
func (r *IncidentRepo) GetByUser(ctx context.Context, userID int) ([]domain.Incident, error) {
	log.Printf("[DEBUG] SQL запрос: получение заявок для user_id=%d", userID)

	query := `
		SELECT 
			id, user_id, rubric_id, title, description,
			ST_X(location) as longitude, 
			ST_Y(location) as latitude,
			address_text, status, created_at, updated_at
		FROM incidents
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	var rows []incidentRow
	err := r.db.SelectContext(ctx, &rows, query, userID)
	if err != nil {
		log.Printf("[ERROR] Ошибка SQL запроса: %v", err)
		return nil, err
	}

	// Преобразуем в доменные структуры
	incidents := make([]domain.Incident, 0, len(rows))
	for _, row := range rows {
		incidents = append(incidents, domain.Incident{
			ID:          row.ID,
			UserID:      row.UserID,
			RubricID:    row.RubricID,
			Title:       row.Title,
			Description: row.Description,
			Location: domain.Point{
				Lat: row.Latitude,
				Lng: row.Longitude,
			},
			AddressText: row.AddressText,
			Status:      row.Status,
			CreatedAt:   row.CreatedAt,
			UpdatedAt:   row.UpdatedAt,
		})
	}

	log.Printf("[DEBUG] Найдено заявок: %d", len(incidents))
	return incidents, nil
}

// GetByID - получение инцидента по ID
func (r *IncidentRepo) GetByID(ctx context.Context, id int) (*domain.Incident, error) {
	query := `
		SELECT 
			id, user_id, rubric_id, title, description,
			ST_X(location) as longitude, 
			ST_Y(location) as latitude,
			address_text, status, created_at, updated_at
		FROM incidents
		WHERE id = $1
	`

	var row incidentRow
	err := r.db.GetContext(ctx, &row, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	incident := &domain.Incident{
		ID:          row.ID,
		UserID:      row.UserID,
		RubricID:    row.RubricID,
		Title:       row.Title,
		Description: row.Description,
		Location: domain.Point{
			Lat: row.Latitude,
			Lng: row.Longitude,
		},
		AddressText: row.AddressText,
		Status:      row.Status,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}

	return incident, nil
}

// UpdateStatus - обновление статуса инцидента
func (r *IncidentRepo) UpdateStatus(ctx context.Context, id int, status string) error {
	query := `UPDATE incidents SET status = $1 WHERE id = $2`
	_, err := r.db.ExecContext(ctx, query, status, id)
	return err
}

func (r *IncidentRepo) GetAll(ctx context.Context) ([]domain.Incident, error) {
	query := `
		SELECT 
			id, user_id, rubric_id, title, description,
			ST_X(location) as longitude, ST_Y(location) as latitude,
			address_text, status, created_at, updated_at
		FROM incidents
		ORDER BY created_at DESC
	`

	var rows []incidentRow
	err := r.db.SelectContext(ctx, &rows, query)
	if err != nil {
		return nil, err
	}

	incidents := make([]domain.Incident, 0, len(rows))
	for _, row := range rows {
		incidents = append(incidents, domain.Incident{
			ID:          row.ID,
			UserID:      row.UserID,
			RubricID:    row.RubricID,
			Title:       row.Title,
			Description: row.Description,
			Location: domain.Point{
				Lat: row.Latitude,
				Lng: row.Longitude,
			},
			AddressText: row.AddressText,
			Status:      row.Status,
			CreatedAt:   row.CreatedAt,
			UpdatedAt:   row.UpdatedAt,
		})
	}

	return incidents, nil
}
