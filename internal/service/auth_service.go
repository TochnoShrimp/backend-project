// internal/service/auth_service.go
package service

import (
	"context"
	"errors"
	"log"
	"time"

	"backend-project/internal/domain"
	"backend-project/internal/email"
	"backend-project/internal/repository"
	"backend-project/internal/repository/postgres"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo     repository.UserRepository
	jwtSecret    []byte
	emailService *email.EmailService
}

type Claims struct {
	UserID int    `json:"user_id"`
	Login  string `json:"login"`
	jwt.RegisteredClaims
}

func NewAuthService(userRepo repository.UserRepository, jwtSecret string, emailSvc *email.EmailService) *AuthService {
	return &AuthService{
		userRepo:     userRepo,
		jwtSecret:    []byte(jwtSecret),
		emailService: emailSvc,
	}
}

// Register - регистрация нового пользователя
func (s *AuthService) Register(
	ctx context.Context,
	login, email, password string,
	firstName, lastName, patronymic, phone *string,
	city string,
	street, house, apartment, avatarURL *string,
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
		Street:       street,
		House:        house,
		Apartment:    apartment,
		AvatarURL:    avatarURL,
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
	// Сначала пытаемся найти по логину
	user, err := s.userRepo.GetByLogin(ctx, login)
	if err != nil {
		return nil, "", err
	}

	// Если не нашли по логину, пробуем по email
	if user == nil {
		user, err = s.userRepo.GetByEmail(ctx, login)
		if err != nil {
			return nil, "", err
		}
	}

	// Если пользователь так и не найден
	if user == nil {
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

	return user, token, nil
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

// GetUserByID - получает пользователя по ID
func (s *AuthService) GetUserByID(ctx context.Context, userID int) (*domain.User, error) {
	return s.userRepo.GetByID(ctx, userID)
}

// UpdateUser - обновляет данные пользователя
func (s *AuthService) UpdateUser(ctx context.Context, userID int, updates map[string]interface{}) (*domain.User, error) {
	err := s.userRepo.Update(ctx, userID, updates)
	if err != nil {
		log.Printf("Ошибка обновления пользователя: %v", err)
		return nil, errors.New("ошибка при обновлении профиля")
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// ForgotPassword - отправка кода восстановления на email
func (s *AuthService) ForgotPassword(ctx context.Context, email string) error {
	log.Printf("📧 ForgotPassword запрос для email: %s", email)

	// Проверяем существование пользователя
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil || user == nil {
		log.Printf("❌ Пользователь с email %s не найден", email)
		return errors.New("пользователь с таким email не найден")
	}

	// Генерируем 6-значный код
	code := s.emailService.GenerateCode()
	log.Printf("🔐 Сгенерирован код для %s: %s", email, code)

	// Хэшируем код для хранения в БД
	hashedCode, err := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("❌ Ошибка хеширования кода: %v", err)
		return errors.New("внутренняя ошибка сервера")
	}

	// Сохраняем хэш кода в БД
	if repo, ok := s.userRepo.(*postgres.UserRepo); ok {
		if err := repo.SaveResetCode(ctx, email, string(hashedCode)); err != nil {
			log.Printf("❌ Ошибка сохранения кода в БД: %v", err)
			return errors.New("ошибка при восстановлении пароля")
		}
	}

	// Отправляем код на email
	if err := s.emailService.SendResetCode(email, code); err != nil {
		log.Printf("❌ Ошибка отправки email: %v", err)
		// Если email не отправился, удаляем код из БД
		if repo, ok := s.userRepo.(*postgres.UserRepo); ok {
			repo.MarkResetCodeUsed(ctx, email)
		}
		return errors.New("не удалось отправить код на email")
	}

	log.Printf("✅ Код восстановления отправлен на %s", email)
	return nil
}

// VerifyResetCode - проверка кода восстановления
func (s *AuthService) VerifyResetCode(ctx context.Context, email, code string) error {
	log.Printf("🔍 VerifyResetCode для email: %s", email)

	repo, ok := s.userRepo.(*postgres.UserRepo)
	if !ok {
		return errors.New("внутренняя ошибка сервера")
	}

	// Получаем хэш кода из БД
	storedHash, err := repo.GetResetCodeHash(ctx, email)
	if err != nil {
		log.Printf("❌ Ошибка получения кода из БД: %v", err)
		return errors.New("ошибка проверки кода")
	}
	if storedHash == "" {
		log.Printf("❌ Код не найден или истек для %s", email)
		return errors.New("код не найден или истек")
	}

	// Сравниваем введенный код с хэшем
	if err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(code)); err != nil {
		log.Printf("❌ Неверный код для %s", email)
		return errors.New("неверный код")
	}

	log.Printf("✅ Код подтвержден для %s", email)
	return nil
}

// ResetPassword - сброс пароля по коду
func (s *AuthService) ResetPassword(ctx context.Context, email, code, newPassword string) error {
	log.Printf("🔄 ResetPassword для email: %s", email)

	// Проверяем код
	if err := s.VerifyResetCode(ctx, email, code); err != nil {
		return err
	}

	// Получаем пользователя
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil || user == nil {
		log.Printf("❌ Пользователь с email %s не найден", email)
		return errors.New("пользователь не найден")
	}

	// Хешируем новый пароль
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("❌ Ошибка хеширования пароля: %v", err)
		return errors.New("внутренняя ошибка сервера")
	}

	// Обновляем пароль
	updates := map[string]interface{}{
		"password_hash": string(hashedBytes),
	}

	if err := s.userRepo.Update(ctx, user.ID, updates); err != nil {
		log.Printf("❌ Ошибка обновления пароля: %v", err)
		return errors.New("ошибка при сбросе пароля")
	}

	// Отмечаем код как использованный
	if repo, ok := s.userRepo.(*postgres.UserRepo); ok {
		if err := repo.MarkResetCodeUsed(ctx, email); err != nil {
			log.Printf("⚠️ Ошибка отметки кода как использованного: %v", err)
		}
	}

	log.Printf("✅ Пароль успешно сброшен для %s", email)
	return nil
}

// ChangePassword - смена пароля (если уже авторизован)
func (s *AuthService) ChangePassword(ctx context.Context, userID int, currentPassword, newPassword string) error {
	log.Printf("🔄 ChangePassword для userID: %d", userID)

	// Получаем пользователя
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil {
		log.Printf("❌ Пользователь не найден: %d", userID)
		return errors.New("пользователь не найден")
	}

	// Проверяем текущий пароль
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(currentPassword)); err != nil {
		log.Printf("❌ Неверный текущий пароль для userID: %d", userID)
		return errors.New("неверный текущий пароль")
	}

	// Проверяем новый пароль
	if len(newPassword) < 6 {
		log.Printf("❌ Новый пароль слишком короткий: %d символов", len(newPassword))
		return errors.New("новый пароль должен содержать не менее 6 символов")
	}

	// Хешируем новый пароль
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("❌ Ошибка хеширования пароля: %v", err)
		return errors.New("внутренняя ошибка сервера")
	}

	// Обновляем пароль
	updates := map[string]interface{}{
		"password_hash": string(hashedBytes),
	}

	if err := s.userRepo.Update(ctx, userID, updates); err != nil {
		log.Printf("❌ Ошибка обновления пароля: %v", err)
		return errors.New("ошибка при смене пароля")
	}

	log.Printf("✅ Пароль успешно изменен для userID: %d", userID)
	return nil
}
