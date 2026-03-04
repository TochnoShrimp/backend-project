package main

import (
	"context"
	"log"

	"app/conscious-citizen/internal/config"
	"app/conscious-citizen/internal/domain"
	"app/conscious-citizen/internal/handler"
	"app/conscious-citizen/internal/handler/middleware"
	"app/conscious-citizen/internal/repository/postgres"
	"app/conscious-citizen/internal/service"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	// Загружаем конфигурацию
	cfg := config.Load()
	log.Println("✅ Конфиг загружен")

	// Подключаемся к базе данных
	db, err := postgres.NewDB(cfg)
	if err != nil {
		log.Fatal("❌ Ошибка подключения к БД:", err)
	}
	defer db.Close()
	log.Println("✅ База данных подключена")

	// Создаем репозитории
	userRepo := postgres.NewUserRepo(db)
	incidentRepo := postgres.NewIncidentRepo(db)
	rubricRepo := postgres.NewRubricRepo(db)

	// Создаем администратора, если его нет
	createAdminIfNotExists(userRepo)

	// Создаем сервисы
	authService := service.NewAuthService(userRepo, cfg.JWTSecret)
	incidentService := service.NewIncidentService(incidentRepo)
	rubricService := service.NewRubricService(rubricRepo)

	// Создаем обработчики
	authHandler := handler.NewAuthHandler(authService)
	incidentHandler := handler.NewIncidentHandler(incidentService, authService)
	rubricHandler := handler.NewRubricHandler(rubricService)

	// Создаем роутер Gin
	router := gin.Default()

	// Группа API v1
	api := router.Group("/api/v1")
	{
		// Публичные маршруты
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"status":  "ok",
				"message": "API работает",
			})
		})

		// Рубрики (публичные)
		api.GET("/rubrics", rubricHandler.GetRubrics)

		// Маршруты авторизации
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Защищенные маршруты (требуют JWT токен)
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware(authService))
		{
			// Профиль (доступно всем авторизованным)
			protected.GET("/profile", authHandler.GetProfile)
			protected.PUT("/profile", authHandler.UpdateProfile)

			// Инциденты для обычных пользователей
			protected.POST("/incidents", incidentHandler.CreateIncident)
			protected.GET("/incidents/my", incidentHandler.GetUserIncidents)
			protected.GET("/incidents/:id", incidentHandler.GetIncidentByID)
			protected.PUT("/incidents/:id/status", incidentHandler.UpdateIncidentStatus)

			// Админские маршруты (только для admin)
			admin := protected.Group("/admin")
			admin.Use(middleware.AdminMiddleware(authService))
			{
				admin.GET("/incidents", incidentHandler.GetAllIncidents)                 // Все заявки
				admin.PUT("/incidents/:id/status", incidentHandler.UpdateIncidentStatus) // Смена статуса любой заявки
			}
		}
	}

	// Запускаем сервер
	log.Printf("🚀 Сервер запущен на порту %s", cfg.AppPort)
	router.Run(":" + cfg.AppPort)
}

// createAdminIfNotExists создает администратора при первом запуске
func createAdminIfNotExists(userRepo *postgres.UserRepo) {
	ctx := context.Background()

	// Проверяем, есть ли уже админ
	admin, _ := userRepo.GetByLogin(ctx, "Admin")
	if admin != nil {
		log.Println("👑 Администратор уже существует")
		return
	}

	// Сложный пароль для админа
	// В реальном проекте лучше хранить в .env или переменных окружения
	adminPassword := "AdminSuperSecurePassword2024!@#$%"

	// Хешируем пароль
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("❌ Ошибка создания пароля админа: %v", err)
		return
	}

	// Создаем админа
	admin = &domain.User{
		Login:        "Admin",
		Email:        "admin@system.local",
		PasswordHash: string(hashedBytes),
		Role:         "admin",
		City:         "Самара",
		FirstName:    nil,
		LastName:     nil,
		Patronymic:   nil,
		Phone:        nil,
		AvatarURL:    nil,
	}

	err = userRepo.Create(ctx, admin)
	if err != nil {
		log.Printf("❌ Ошибка создания администратора: %v", err)
		return
	}

	log.Println("👑 Администратор успешно создан!")
	log.Println("   Логин: Admin")
	log.Println("   Пароль: AdminSuperSecurePassword2024!@#$%")
	log.Println("   ⚠️  Рекомендуется изменить пароль после первого входа!")
}
