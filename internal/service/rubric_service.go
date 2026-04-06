package service

import (
	"backend-project/internal/domain"
	"backend-project/internal/repository"
	"context"
)

type RubricService struct {
	rubricRepo repository.RubricRepository
}

func NewRubricService(rubricRepo repository.RubricRepository) *RubricService {
	return &RubricService{
		rubricRepo: rubricRepo,
	}
}

func (s *RubricService) GetAll(ctx context.Context) ([]domain.Rubric, error) {
	return s.rubricRepo.GetAll(ctx)
}
