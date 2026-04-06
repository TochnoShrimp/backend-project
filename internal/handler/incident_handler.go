// internal/handler/incident_handler.go
package handler

import (
	"log"
	"net/http"
	"strconv"

	"backend-project/internal/domain"
	"backend-project/internal/service"

	"github.com/gin-gonic/gin"
)

type IncidentHandler struct {
	incidentService *service.IncidentService
	authService     *service.AuthService
}

func NewIncidentHandler(incidentService *service.IncidentService, authService *service.AuthService) *IncidentHandler {
	return &IncidentHandler{
		incidentService: incidentService,
		authService:     authService,
	}
}

// ✅ ДОБАВИТЬ ПОЛЕ PHOTOS
type CreateIncidentRequest struct {
	RubricID    int      `json:"rubric_id" binding:"required"`
	Title       string   `json:"title" binding:"required,min=3,max=200"`
	Description string   `json:"description" binding:"required,min=5"`
	Lat         float64  `json:"lat" binding:"required"`
	Lng         float64  `json:"lng" binding:"required"`
	AddressText *string  `json:"address_text"`
	Photos      []string `json:"photos,omitempty"` // 👈 ДОБАВИТЬ
}

// ✅ ДОБАВИТЬ ПОЛЕ PHOTOS
type CreateIncidentResponse struct {
	ID          int      `json:"id"`
	RubricID    int      `json:"rubric_id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Lat         float64  `json:"lat"`
	Lng         float64  `json:"lng"`
	AddressText *string  `json:"address_text,omitempty"`
	Status      string   `json:"status"`
	CreatedAt   string   `json:"created_at"`
	Photos      []string `json:"photos,omitempty"` // 👈 ДОБАВИТЬ
}

// ✅ ДОБАВИТЬ ПОЛЕ PHOTOS
type IncidentResponse struct {
	ID          int      `json:"id"`
	UserID      int      `json:"user_id"`
	RubricID    int      `json:"rubric_id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Lat         float64  `json:"lat"`
	Lng         float64  `json:"lng"`
	AddressText *string  `json:"address_text,omitempty"`
	Status      string   `json:"status"`
	CreatedAt   string   `json:"created_at"`
	Photos      []string `json:"photos,omitempty"` // 👈 ДОБАВИТЬ
}

// CreateIncident - создание новой заявки
func (h *IncidentHandler) CreateIncident(c *gin.Context) {
	// Получаем user_id из контекста (устанавливается middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "не авторизован",
		})
		return
	}

	var req CreateIncidentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Неверные данные: " + err.Error(),
		})
		return
	}

	// Логируем полученные фото
	log.Printf("📸 Получены фото при создании заявки: %v", req.Photos)

	incident, err := h.incidentService.CreateIncident(
		c.Request.Context(),
		userID.(int),
		req.RubricID,
		req.Title,
		req.Description,
		req.Lat,
		req.Lng,
		req.AddressText,
		req.Photos, // 👈 ПЕРЕДАЕМ ФОТО
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, CreateIncidentResponse{
		ID:          incident.ID,
		RubricID:    incident.RubricID,
		Title:       incident.Title,
		Description: incident.Description,
		Lat:         incident.Location.Lat,
		Lng:         incident.Location.Lng,
		AddressText: incident.AddressText,
		Status:      incident.Status,
		CreatedAt:   incident.CreatedAt.Format("2006-01-02 15:04:05"),
		Photos:      incident.Photos, // 👈 ВОЗВРАЩАЕМ ФОТО
	})
}

// GetUserIncidents - получение всех заявок текущего пользователя
func (h *IncidentHandler) GetUserIncidents(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "не авторизован",
		})
		return
	}

	log.Printf("[DEBUG] Получение заявок для пользователя ID: %v", userID)

	incidents, err := h.incidentService.GetUserIncidents(c.Request.Context(), userID.(int))
	if err != nil {
		log.Printf("[ERROR] Ошибка получения заявок: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "ошибка получения заявок",
		})
		return
	}

	log.Printf("[DEBUG] Найдено заявок: %d", len(incidents))

	// Преобразуем в ответ
	response := make([]IncidentResponse, 0, len(incidents))
	for _, inc := range incidents {
		response = append(response, IncidentResponse{
			ID:          inc.ID,
			UserID:      inc.UserID,
			RubricID:    inc.RubricID,
			Title:       inc.Title,
			Description: inc.Description,
			Lat:         inc.Location.Lat,
			Lng:         inc.Location.Lng,
			AddressText: inc.AddressText,
			Status:      inc.Status,
			CreatedAt:   inc.CreatedAt.Format("2006-01-02 15:04:05"),
			Photos:      inc.Photos, // 👈 ДОБАВЛЯЕМ ФОТО
		})
	}

	c.JSON(http.StatusOK, response)
}

// GetIncidentByID - получение конкретной заявки
func (h *IncidentHandler) GetIncidentByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "неверный ID",
		})
		return
	}

	incident, err := h.incidentService.GetIncidentByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "ошибка получения заявки",
		})
		return
	}

	if incident == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "заявка не найдена",
		})
		return
	}

	// Проверяем, принадлежит ли заявка текущему пользователю
	userID, exists := c.Get("user_id")
	if !exists || incident.UserID != userID.(int) {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "нет доступа к этой заявке",
		})
		return
	}

	c.JSON(http.StatusOK, IncidentResponse{
		ID:          incident.ID,
		UserID:      incident.UserID,
		RubricID:    incident.RubricID,
		Title:       incident.Title,
		Description: incident.Description,
		Lat:         incident.Location.Lat,
		Lng:         incident.Location.Lng,
		AddressText: incident.AddressText,
		Status:      incident.Status,
		CreatedAt:   incident.CreatedAt.Format("2006-01-02 15:04:05"),
		Photos:      incident.Photos, // 👈 ДОБАВЛЯЕМ ФОТО
	})
}

func (h *IncidentHandler) GetAllIncidents(c *gin.Context) {
	incidents, err := h.incidentService.GetAllIncidents(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "ошибка получения заявок",
		})
		return
	}

	response := make([]IncidentResponse, 0, len(incidents))
	for _, inc := range incidents {
		response = append(response, incidentToResponse(inc))
	}

	c.JSON(http.StatusOK, response)
}

// UpdateIncidentStatus - обновление статуса заявки (с проверкой направления)
func (h *IncidentHandler) UpdateIncidentStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "неверный ID",
		})
		return
	}

	var req struct {
		Status string `json:"status" binding:"required,oneof=active in_progress resolved rejected"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Неверный статус: " + err.Error(),
		})
		return
	}

	// Проверка прав (админ или владелец)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "не авторизован",
		})
		return
	}

	// Получаем информацию о пользователе для проверки роли
	user, err := h.authService.GetUserByID(c.Request.Context(), userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "ошибка получения данных пользователя",
		})
		return
	}

	// Получаем заявку для проверки владельца и текущего статуса
	incident, err := h.incidentService.GetIncidentByID(c.Request.Context(), id)
	if err != nil || incident == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "заявка не найдена",
		})
		return
	}

	// Проверяем права: админ может менять любые, пользователь - только свои
	if user.Role != "admin" && incident.UserID != userID.(int) {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "нет прав для изменения этой заявки",
		})
		return
	}

	// Валидация перехода статуса (только в правильном направлении)
	if !isValidStatusTransition(incident.Status, req.Status) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "недопустимый переход статуса",
		})
		return
	}

	// Обновляем статус
	if err := h.incidentService.UpdateStatus(c.Request.Context(), id, req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "статус обновлен",
		"status":  req.Status,
	})
}

// Вспомогательная функция для проверки переходов статуса
func isValidStatusTransition(current, new string) bool {
	// Определяем допустимые переходы
	transitions := map[string][]string{
		"active":      {"in_progress", "resolved", "rejected"},
		"in_progress": {"resolved", "rejected"},
		"resolved":    {}, // resolved нельзя изменить
		"rejected":    {}, // rejected нельзя изменить
	}

	allowed, exists := transitions[current]
	if !exists {
		return false
	}

	for _, s := range allowed {
		if s == new {
			return true
		}
	}
	return false
}

// Вспомогательная функция для преобразования инцидента в ответ
func incidentToResponse(inc domain.Incident) IncidentResponse {
	return IncidentResponse{
		ID:          inc.ID,
		UserID:      inc.UserID,
		RubricID:    inc.RubricID,
		Title:       inc.Title,
		Description: inc.Description,
		Lat:         inc.Location.Lat,
		Lng:         inc.Location.Lng,
		AddressText: inc.AddressText,
		Status:      inc.Status,
		CreatedAt:   inc.CreatedAt.Format("2006-01-02 15:04:05"),
		Photos:      inc.Photos, // 👈 ДОБАВЛЯЕМ ФОТО
	}
}

func (h *IncidentHandler) GetPublicIncidents(c *gin.Context) {
    // Получаем все инциденты
    incidents, err := h.incidentService.GetAllIncidents(c.Request.Context())
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "ошибка получения заявок",
        })
        return
    }
    
    // Фильтруем только активные и в работе
    var publicIncidents []domain.Incident
    for _, inc := range incidents {
        if inc.Status == "active" || inc.Status == "in_progress" {
            publicIncidents = append(publicIncidents, inc)
        }
    }
    
    // Преобразуем в ответ (без чувствительных данных)
    response := make([]IncidentResponse, 0, len(publicIncidents))
    for _, inc := range publicIncidents {
        response = append(response, incidentToResponse(inc))
    }
    
    c.JSON(http.StatusOK, response)
}
