package postgres

import (
	"context"

	"backend-project/internal/domain"

	"github.com/jmoiron/sqlx"
)

type RubricRepo struct {
	db *sqlx.DB
}

func NewRubricRepo(db *sqlx.DB) *RubricRepo {
	return &RubricRepo{db: db}
}

func (r *RubricRepo) GetAll(ctx context.Context) ([]domain.Rubric, error) {
	var rubrics []domain.Rubric
	query := `SELECT id, name, description, responsible_authority FROM rubrics ORDER BY name`
	err := r.db.SelectContext(ctx, &rubrics, query)
	return rubrics, err
}
