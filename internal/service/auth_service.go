package service

import (
	"context"
	"errors"
	"log"
	"time"

	"app/conscious-citizen/internal/domain"
	"app/conscious-citizen/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo  repository.UserRepository
	jwtSecret []byte
}

type Claims struct {
	UserID int    `json:"user_id"`
	Login  string `json:"login"`
	jwt.RegisteredClaims
}

func NewAuthService(userRepo repository.UserRepository, jwtSecret string) *AuthService {
	return &AuthService{
		userRepo:  userRepo,
		jwtSecret: []byte(jwtSecret),
	}
}

// Register - регистрация нового пользователя
func (s *AuthService) Register(
	ctx context.Context,
	login, email, password string,
	firstName, lastName, patronymic, phone *string,
	city string,
	avatarURL *string,
) (*domain.User, string, error) {

	// Проверяем логин
	existingUser, _ := s.userRepo.GetByLogin(ctx, login)
	if existingUser != nil {
		return nil, "", errors.New("пользователь с таким логином уже существует")
	}

	// проверяем email
	existingByEmail, _ := s.userRepo.GetByEmail(ctx, email)
	if existingByEmail != nil {
		return nil, "", errors.New("пользователь с таким email уже существует")
	}

	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Ошибка хеширования пароля: %v", err)
		return nil, "", errors.New("внутренняя ошибка сервера")
	}

	user := &domain.User{
		Login:        login,
		Email:        email,
		PasswordHash: string(hashedBytes),
		FirstName:    firstName,
		LastName:     lastName,
		Patronymic:   patronymic,
		Phone:        phone,
		City:         city,
		AvatarURL:    avatarURL, // 👈 НОВОЕ ПОЛЕ
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		log.Printf("Ошибка сохранения пользователя: %v", err)
		return nil, "", errors.New("ошибка при создании пользователя")
	}

	token, err := s.generateToken(user)
	if err != nil {
		log.Printf("Ошибка генерации токена: %v", err)
		return user, "", nil
	}

	return user, token, nil
}

// Login - вход пользователя
func (s *AuthService) Login(ctx context.Context, login, password string) (*domain.User, string, error) {
	user, err := s.userRepo.GetByLogin(ctx, login)
	if err != nil || user == nil {
		return nil, "", errors.New("неверный логин или пароль")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return nil, "", errors.New("неверный логин или пароль")
	}

	token, err := s.generateToken(user)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil // 👢 Здесь user уже должен содержать Role
}

// generateToken - создает JWT токен для пользователя
func (s *AuthService) generateToken(user *domain.User) (string, error) {
	// Токен действителен 24 часа
	expirationTime := time.Now().Add(24 * time.Hour)

	claims := &Claims{
		UserID: user.ID,
		Login:  user.Login,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "conscious-citizen",
			Subject:   user.Login,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

// ValidateToken - проверяет валидность токена
func (s *AuthService) ValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		// Проверяем метод подписи
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("неверный метод подписи")
		}
		return s.jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("неверный токен")
	}

	return claims, nil
}

// GetUserByID - получает пользователя по ID (для защищенных маршрутов)
func (s *AuthService) GetUserByID(ctx context.Context, userID int) (*domain.User, error) {
	return s.userRepo.GetByID(ctx, userID)
}

func (s *AuthService) UpdateUser(ctx context.Context, userID int, updates map[string]interface{}) (*domain.User, error) {
	// Обновляем пользователя в репозитории
	err := s.userRepo.Update(ctx, userID, updates)
	if err != nil {
		log.Printf("Ошибка обновления пользователя: %v", err)
		return nil, errors.New("ошибка при обновлении профиля")
	}

	// Получаем обновленного пользователя
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return user, nil
}
