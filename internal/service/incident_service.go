// internal/service/incident_service.go
package service

import (
	"context"
	"errors"
	"log"

	"backend-project/internal/domain"
	"backend-project/internal/repository"
	"backend-project/internal/repository/postgres"
)

type IncidentService struct {
	incidentRepo repository.IncidentRepository
	photoRepo    *postgres.PhotoRepo
}

func NewIncidentService(incidentRepo repository.IncidentRepository, photoRepo *postgres.PhotoRepo) *IncidentService {
	return &IncidentService{
		incidentRepo: incidentRepo,
		photoRepo:    photoRepo,
	}
}

// CreateIncident - создание новой заявки
func (s *IncidentService) CreateIncident(
	ctx context.Context,
	userID, rubricID int,
	title, description string,
	lat, lng float64,
	addressText *string,
	photos []string,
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
		Status:      "active",
		Photos:      photos,
	}

	// Создаем инцидент
	err := s.incidentRepo.Create(ctx, incident)
	if err != nil {
		log.Printf("Ошибка создания инцидента: %v", err)
		return nil, errors.New("ошибка при создании заявки")
	}

	// Сохраняем фото, если есть
	if len(photos) > 0 {
		if err := s.photoRepo.AddPhotos(ctx, incident.ID, photos); err != nil {
			log.Printf("⚠️ Ошибка сохранения фото: %v", err)
			// Не возвращаем ошибку, фото не критичны
		}
	}

	return incident, nil
}

// GetUserIncidents - получение всех заявок пользователя с фото
func (s *IncidentService) GetUserIncidents(ctx context.Context, userID int) ([]domain.Incident, error) {
	incidents, err := s.incidentRepo.GetByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Загружаем фото для всех инцидентов
	if len(incidents) > 0 {
		incidentIDs := make([]int, len(incidents))
		for i, inc := range incidents {
			incidentIDs[i] = inc.ID
		}

		photosMap, err := s.photoRepo.GetPhotosByIncidentIDs(ctx, incidentIDs)
		if err != nil {
			log.Printf("⚠️ Ошибка загрузки фото: %v", err)
		} else {
			for i := range incidents {
				incidents[i].Photos = photosMap[incidents[i].ID]
			}
		}
	}

	return incidents, nil
}

// GetIncidentByID - получение заявки по ID с фото
func (s *IncidentService) GetIncidentByID(ctx context.Context, id int) (*domain.Incident, error) {
	incident, err := s.incidentRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if incident != nil {
		photos, err := s.photoRepo.GetPhotosByIncidentID(ctx, incident.ID)
		if err != nil {
			log.Printf("⚠️ Ошибка загрузки фото: %v", err)
		} else {
			incident.Photos = photos
		}
	}

	return incident, nil
}

// GetAllIncidents - получение всех заявок с фото
func (s *IncidentService) GetAllIncidents(ctx context.Context) ([]domain.Incident, error) {
	incidents, err := s.incidentRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	if len(incidents) > 0 {
		incidentIDs := make([]int, len(incidents))
		for i, inc := range incidents {
			incidentIDs[i] = inc.ID
		}

		photosMap, err := s.photoRepo.GetPhotosByIncidentIDs(ctx, incidentIDs)
		if err != nil {
			log.Printf("⚠️ Ошибка загрузки фото: %v", err)
		} else {
			for i := range incidents {
				incidents[i].Photos = photosMap[incidents[i].ID]
			}
		}
	}

	return incidents, nil
}

// UpdateStatus - обновление статуса заявки
func (s *IncidentService) UpdateStatus(ctx context.Context, id int, status string) error {
	return s.incidentRepo.UpdateStatus(ctx, id, status)
}
