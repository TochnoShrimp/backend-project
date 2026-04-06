// internal/handler/auth_handler.go
package handler

import (
	"log"
	"net/http"

	"backend-project/internal/service"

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
	Street     *string `json:"street"`
	House      *string `json:"house"`
	Apartment  *string `json:"apartment"`
	AvatarURL  *string `json:"avatar_url"`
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
	Street     *string `json:"street,omitempty"`
	House      *string `json:"house,omitempty"`
	Apartment  *string `json:"apartment,omitempty"`
	AvatarURL  *string `json:"avatar_url,omitempty"`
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
	Street     *string `json:"street,omitempty"`
	House      *string `json:"house,omitempty"`
	Apartment  *string `json:"apartment,omitempty"`
	AvatarURL  *string `json:"avatar_url,omitempty"`
}

type UpdateProfileRequest struct {
	FirstName       *string `json:"first_name"`
	LastName        *string `json:"last_name"`
	Patronymic      *string `json:"patronymic"`
	Phone           *string `json:"phone"`
	City            *string `json:"city"`
	Street          *string `json:"street"`
	House           *string `json:"house"`
	Apartment       *string `json:"apartment"`
	AvatarURL       *string `json:"avatar_url"`
	CurrentPassword *string `json:"current_password,omitempty"`
	NewPassword     *string `json:"new_password,omitempty"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type VerifyResetCodeRequest struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required"`
}

type ResetPasswordRequest struct {
	Email       string `json:"email" binding:"required,email"`
	Code        string `json:"code" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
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
		req.Street,
		req.House,
		req.Apartment,
		req.AvatarURL,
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
		Street:     user.Street,
		House:      user.House,
		Apartment:  user.Apartment,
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

	c.JSON(http.StatusOK, ProfileResponse{
		ID:         user.ID,
		Login:      user.Login,
		Email:      user.Email,
		Role:       user.Role,
		FirstName:  user.FirstName,
		LastName:   user.LastName,
		Patronymic: user.Patronymic,
		Phone:      user.Phone,
		City:       user.City,
		Street:     user.Street,
		House:      user.House,
		Apartment:  user.Apartment,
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

	// Логируем для отладки
	log.Printf("📝 UpdateProfile для userID: %d", userID)
	log.Printf("📝 CurrentPassword: %v", req.CurrentPassword)
	log.Printf("📝 NewPassword: %v", req.NewPassword)

	// Обработка смены пароля
	if req.CurrentPassword != nil && req.NewPassword != nil {
		err := h.authService.ChangePassword(
			c.Request.Context(),
			userID.(int),
			*req.CurrentPassword,
			*req.NewPassword,
		)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		// Если только смена пароля (без других полей)
		if req.FirstName == nil && req.LastName == nil &&
			req.Patronymic == nil && req.Phone == nil &&
			req.City == nil && req.Street == nil &&
			req.House == nil && req.Apartment == nil &&
			req.AvatarURL == nil {
			c.JSON(http.StatusOK, gin.H{
				"message": "пароль успешно изменен",
			})
			return
		}
	}

	// Обновление остальных полей профиля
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
	if req.Street != nil {
		updates["street"] = *req.Street
	}
	if req.House != nil {
		updates["house"] = *req.House
	}
	if req.Apartment != nil {
		updates["apartment"] = *req.Apartment
	}
	if req.AvatarURL != nil {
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
		Street:     updatedUser.Street,
		House:      updatedUser.House,
		Apartment:  updatedUser.Apartment,
		AvatarURL:  updatedUser.AvatarURL,
	})
}

// ForgotPassword обработчик восстановления пароля
func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Неверные данные: " + err.Error(),
		})
		return
	}

	err := h.authService.ForgotPassword(c.Request.Context(), req.Email)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "код для восстановления отправлен на email",
	})
}

// VerifyResetCode обработчик проверки кода
func (h *AuthHandler) VerifyResetCode(c *gin.Context) {
	var req VerifyResetCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Неверные данные: " + err.Error(),
		})
		return
	}

	err := h.authService.VerifyResetCode(c.Request.Context(), req.Email, req.Code)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "код подтвержден",
	})
}

// ResetPassword обработчик сброса пароля
func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Неверные данные: " + err.Error(),
		})
		return
	}

	err := h.authService.ResetPassword(
		c.Request.Context(),
		req.Email,
		req.Code,
		req.NewPassword,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "пароль успешно сброшен",
	})
}
