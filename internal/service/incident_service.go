package service

import (
	"context"
	"errors"
	"log"

	"app/conscious-citizen/internal/domain"
	"app/conscious-citizen/internal/repository"
)

type IncidentService struct {
	incidentRepo repository.IncidentRepository
}

func NewIncidentService(incidentRepo repository.IncidentRepository) *IncidentService {
	return &IncidentService{
		incidentRepo: incidentRepo,
	}
}

// CreateIncident - создание новой заявки
func (s *IncidentService) CreateIncident(
	ctx context.Context,
	userID, rubricID int,
	title, description string,
	lat, lng float64,
	addressText *string,
) (*domain.Incident, error) {

	// Валидация
	if title == "" {
		return nil, errors.New("название обязательно")
	}
	if description == "" {
		return nil, errors.New("описание обязательно")
	}
	if rubricID == 0 {
		return nil, errors.New("выберите рубрику")
	}

	incident := &domain.Incident{
		UserID:      userID,
		RubricID:    rubricID,
		Title:       title,
		Description: description,
		Location:    domain.Point{Lat: lat, Lng: lng},
		AddressText: addressText,
		Status:      "active", // По умолчанию активна
	}

	err := s.incidentRepo.Create(ctx, incident)
	if err != nil {
		log.Printf("Ошибка создания инцидента: %v", err)
		return nil, errors.New("ошибка при создании заявки")
	}

	return incident, nil
}

// GetUserIncidents - получение всех заявок пользователя
func (s *IncidentService) GetUserIncidents(ctx context.Context, userID int) ([]domain.Incident, error) {
	return s.incidentRepo.GetByUser(ctx, userID)
}

// GetIncidentByID - получение заявки по ID
func (s *IncidentService) GetIncidentByID(ctx context.Context, id int) (*domain.Incident, error) {
	return s.incidentRepo.GetByID(ctx, id)
}

func (s *IncidentService) GetAllIncidents(ctx context.Context) ([]domain.Incident, error) {
	return s.incidentRepo.GetAll(ctx)
}

// UpdateStatus - обновление статуса заявки
func (s *IncidentService) UpdateStatus(ctx context.Context, id int, status string) error {
	return s.incidentRepo.UpdateStatus(ctx, id, status)
}
