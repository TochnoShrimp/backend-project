package handler

import (
	"net/http"

	"app/conscious-citizen/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// RegisterRequest структура для запроса регистрации
type RegisterRequest struct {
	Login      string  `json:"login" binding:"required,min=3,max=50"`
	Email      string  `json:"email" binding:"required,email"`
	Password   string  `json:"password" binding:"required,min=6"`
	FirstName  *string `json:"first_name"`
	LastName   *string `json:"last_name"`
	Patronymic *string `json:"patronymic"`
	Phone      *string `json:"phone"`
	City       *string `json:"city"`
	AvatarURL  *string `json:"avatar_url"` // 👈 НОВОЕ ПОЛЕ
}

type RegisterResponse struct {
	ID         int     `json:"id"`
	Login      string  `json:"login"`
	Email      string  `json:"email"`
	FirstName  *string `json:"first_name,omitempty"`
	LastName   *string `json:"last_name,omitempty"`
	Patronymic *string `json:"patronymic,omitempty"`
	Phone      *string `json:"phone,omitempty"`
	City       string  `json:"city"`
	AvatarURL  *string `json:"avatar_url,omitempty"` // 👈 НОВОЕ ПОЛЕ
	Token      string  `json:"token"`
}

type ProfileResponse struct {
	ID         int     `json:"id"`
	Login      string  `json:"login"`
	Email      string  `json:"email"`
	Role       string  `json:"role"`
	FirstName  *string `json:"first_name,omitempty"`
	LastName   *string `json:"last_name,omitempty"`
	Patronymic *string `json:"patronymic,omitempty"`
	Phone      *string `json:"phone,omitempty"`
	City       string  `json:"city"`
	AvatarURL  *string `json:"avatar_url,omitempty"`
}

type UpdateProfileRequest struct {
	FirstName  *string `json:"first_name"`
	LastName   *string `json:"last_name"`
	Patronymic *string `json:"patronymic"`
	Phone      *string `json:"phone"`
	City       *string `json:"city"`
	AvatarURL  *string `json:"avatar_url"` // 👈 НОВОЕ ПОЛЕ
}

// Register обработчик регистрации
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Неверные данные: " + err.Error(),
		})
		return
	}

	// Устанавливаем город по умолчанию, если не указан
	city := "Самара"
	if req.City != nil {
		city = *req.City
	}

	user, token, err := h.authService.Register(
		c.Request.Context(),
		req.Login,
		req.Email,
		req.Password,
		req.FirstName,
		req.LastName,
		req.Patronymic,
		req.Phone,
		city,
		req.AvatarURL, // 👈 НОВЫЙ ПАРАМЕТР
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, RegisterResponse{
		ID:         user.ID,
		Login:      user.Login,
		Email:      user.Email,
		FirstName:  user.FirstName,
		LastName:   user.LastName,
		Patronymic: user.Patronymic,
		Phone:      user.Phone,
		City:       user.City,
		AvatarURL:  user.AvatarURL,
		Token:      token,
	})
}

// LoginRequest структура для запроса входа
type LoginRequest struct {
	Login    string `json:"login" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse структура ответа при входе
type LoginResponse struct {
	Token string `json:"token"`
	Login string `json:"login"`
	ID    int    `json:"id"`
	Role  string `json:"role"`
}

// Login обработчик входа
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Неверные данные: " + err.Error(),
		})
		return
	}

	// Выполняем вход
	user, token, err := h.authService.Login(
		c.Request.Context(),
		req.Login,
		req.Password,
	)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Отправляем ответ с токеном
	c.JSON(http.StatusOK, LoginResponse{
		Token: token,
		Login: user.Login,
		ID:    user.ID,
		Role:  user.Role,
	})
}

// GetProfile обработчик получения профиля (защищенный маршрут)
func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "не авторизован",
		})
		return
	}

	user, err := h.authService.GetUserByID(c.Request.Context(), userID.(int))
	if err != nil || user == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "пользователь не найден",
		})
		return
	}

	// 👇 ВАЖНО: добавить Role в ответ
	c.JSON(http.StatusOK, ProfileResponse{
		ID:         user.ID,
		Login:      user.Login,
		Email:      user.Email,
		Role:       user.Role, // 👈 ДОБАВИТЬ ЭТУ СТРОКУ
		FirstName:  user.FirstName,
		LastName:   user.LastName,
		Patronymic: user.Patronymic,
		Phone:      user.Phone,
		City:       user.City,
		AvatarURL:  user.AvatarURL,
	})
}

func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "не авторизован",
		})
		return
	}

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Неверные данные: " + err.Error(),
		})
		return
	}

	updates := make(map[string]interface{})

	if req.FirstName != nil {
		updates["first_name"] = *req.FirstName
	}
	if req.LastName != nil {
		updates["last_name"] = *req.LastName
	}
	if req.Patronymic != nil {
		updates["patronymic"] = *req.Patronymic
	}
	if req.Phone != nil {
		updates["phone"] = *req.Phone
	}
	if req.City != nil {
		updates["city"] = *req.City
	}
	if req.AvatarURL != nil { // 👈 НОВОЕ УСЛОВИЕ
		updates["avatar_url"] = *req.AvatarURL
	}

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "нет полей для обновления",
		})
		return
	}

	updatedUser, err := h.authService.UpdateUser(c.Request.Context(), userID.(int), updates)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, ProfileResponse{
		ID:         updatedUser.ID,
		Login:      updatedUser.Login,
		Email:      updatedUser.Email,
		FirstName:  updatedUser.FirstName,
		LastName:   updatedUser.LastName,
		Patronymic: updatedUser.Patronymic,
		Phone:      updatedUser.Phone,
		City:       updatedUser.City,
		AvatarURL:  updatedUser.AvatarURL,
	})
}
