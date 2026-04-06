// internal/repository/postgres/photo_repo.go
package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"
)

type PhotoRepo struct {
	db *sqlx.DB
}

func NewPhotoRepo(db *sqlx.DB) *PhotoRepo {
	return &PhotoRepo{db: db}
}

// AddPhotos добавляет фото к инциденту
func (r *PhotoRepo) AddPhotos(ctx context.Context, incidentID int, photoURLs []string) error {
	if len(photoURLs) == 0 {
		return nil
	}

	query := `INSERT INTO photos (incident_id, photo_url, is_main) VALUES ($1, $2, $3)`

	for i, url := range photoURLs {
		isMain := i == 0 // Первое фото - главное
		_, err := r.db.ExecContext(ctx, query, incidentID, url, isMain)
		if err != nil {
			return fmt.Errorf("ошибка добавления фото: %v", err)
		}
	}

	return nil
}

// GetPhotosByIncidentID получает все фото инцидента
func (r *PhotoRepo) GetPhotosByIncidentID(ctx context.Context, incidentID int) ([]string, error) {
	query := `SELECT photo_url FROM photos WHERE incident_id = $1 ORDER BY id`

	var urls []string
	err := r.db.SelectContext(ctx, &urls, query, incidentID)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}

	return urls, nil
}

// GetPhotosByIncidentIDs получает фото для нескольких инцидентов
func (r *PhotoRepo) GetPhotosByIncidentIDs(ctx context.Context, incidentIDs []int) (map[int][]string, error) {
	if len(incidentIDs) == 0 {
		return make(map[int][]string), nil
	}

	query, args, err := sqlx.In(`SELECT incident_id, photo_url FROM photos WHERE incident_id IN (?) ORDER BY id`, incidentIDs)
	if err != nil {
		return nil, err
	}

	var rows []struct {
		IncidentID int    `db:"incident_id"`
		PhotoURL   string `db:"photo_url"`
	}

	err = r.db.SelectContext(ctx, &rows, query, args...)
	if err != nil {
		return nil, err
	}

	photosMap := make(map[int][]string)
	for _, row := range rows {
		photosMap[row.IncidentID] = append(photosMap[row.IncidentID], row.PhotoURL)
	}

	return photosMap, nil
}

// DeletePhotosByIncidentID удаляет все фото инцидента
func (r *PhotoRepo) DeletePhotosByIncidentID(ctx context.Context, incidentID int) error {
	query := `DELETE FROM photos WHERE incident_id = $1`
	_, err := r.db.ExecContext(ctx, query, incidentID)
	return err
}
