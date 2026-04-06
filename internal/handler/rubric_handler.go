package handler

import (
	"net/http"

	"backend-project/internal/service"

	"github.com/gin-gonic/gin"
)

type RubricHandler struct {
	rubricService *service.RubricService
}

func NewRubricHandler(rubricService *service.RubricService) *RubricHandler {
	return &RubricHandler{
		rubricService: rubricService,
	}
}

type RubricResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func (h *RubricHandler) GetRubrics(c *gin.Context) {
	rubrics, err := h.rubricService.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "ошибка получения рубрик",
		})
		return
	}

	response := make([]RubricResponse, 0, len(rubrics))
	for _, r := range rubrics {
		response = append(response, RubricResponse{
			ID:   r.ID,
			Name: r.Name,
		})
	}

	c.JSON(http.StatusOK, response)
}
