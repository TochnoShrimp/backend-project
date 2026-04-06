package repository

import (
	"backend-project/internal/domain"
	"context"
)

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByLogin(ctx context.Context, login string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByID(ctx context.Context, id int) (*domain.User, error)
	Update(ctx context.Context, userID int, updates map[string]interface{}) error
}

type RubricRepository interface {
	GetAll(ctx context.Context) ([]domain.Rubric, error)
}

type IncidentRepository interface {
	Create(ctx context.Context, incident *domain.Incident) error
	GetByID(ctx context.Context, id int) (*domain.Incident, error)
	GetByUser(ctx context.Context, userID int) ([]domain.Incident, error)
	GetAll(ctx context.Context) ([]domain.Incident, error)
	UpdateStatus(ctx context.Context, id int, status string) error
}
