package main

import (
	"context"
	"log"
	"path/filepath"

	"backend-project/internal/config"
	"backend-project/internal/domain"
	"backend-project/internal/handler"
	"backend-project/internal/handler/middleware"
	"backend-project/internal/repository/postgres"
	"backend-project/internal/service"
	"backend-project/internal/upload"
	"backend-project/internal/email"

	"github.com/gin-contrib/cors"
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
	photoRepo := postgres.NewPhotoRepo(db) // 👈 ДОБАВЛЕНО
	
	emailService := email.NewEmailService(
        cfg.SMTPHost,
        cfg.SMTPPort,
        cfg.SMTPUsername,
        cfg.SMTPPassword,
        cfg.SMTPFrom,
    )

	// Создаем администратора, если его нет
	createAdminIfNotExists(userRepo)

	// Создаем сервисы
	authService := service.NewAuthService(userRepo, cfg.JWTSecret, emailService)
	incidentService := service.NewIncidentService(incidentRepo, photoRepo) // 👈 ИСПРАВЛЕНО
	rubricService := service.NewRubricService(rubricRepo)
	uploadService := upload.NewUploadService("../../uploads", "http://localhost:"+cfg.AppPort)

	// Создаем обработчики
	authHandler := handler.NewAuthHandler(authService)
	incidentHandler := handler.NewIncidentHandler(incidentService, authService)
	rubricHandler := handler.NewRubricHandler(rubricService)
	uploadHandler := handler.NewUploadHandler(authService, uploadService)

	// Создаем роутер Gin
	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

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
		api.GET("/incidents/public", incidentHandler.GetPublicIncidents)

		// Маршруты авторизации
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/forgot-password", authHandler.ForgotPassword)    // 👈 Добавить
			auth.POST("/verify-reset-code", authHandler.VerifyResetCode) // 👈 Добавить
			auth.POST("/reset-password", authHandler.ResetPassword)
		}

		// Защищенные маршруты (требуют JWT токен)
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware(authService))
		{
			// Профиль (доступно всем авторизованным)
			protected.GET("/profile", authHandler.GetProfile)
			protected.PUT("/profile", authHandler.UpdateProfile)

			// Загрузка аватарок
			protected.POST("/upload/avatar", uploadHandler.UploadAvatar)
			protected.DELETE("/upload/avatar", uploadHandler.DeleteAvatar)

			// Загрузка фото
			protected.POST("/upload/photo", uploadHandler.UploadPhoto)
			protected.POST("/upload/photos", uploadHandler.UploadIncidentPhotos)

			// Инциденты для обычных пользователей
			protected.POST("/incidents", incidentHandler.CreateIncident)
			protected.GET("/incidents/my", incidentHandler.GetUserIncidents)
			protected.GET("/incidents/:id", incidentHandler.GetIncidentByID)
			protected.PUT("/incidents/:id/status", incidentHandler.UpdateIncidentStatus)

			// Админские маршруты (только для admin)
			admin := protected.Group("/admin")
			admin.Use(middleware.AdminMiddleware(authService))
			{
				admin.GET("/incidents", incidentHandler.GetAllIncidents)
				admin.PUT("/incidents/:id/status", incidentHandler.UpdateIncidentStatus)
			}
		}
	}

	// Статическая отдача файлов
	uploadsDir := "../../uploads"
	absPath, _ := filepath.Abs(uploadsDir)
	router.Static("/uploads", absPath)

	// Для отладки - проверяем путь
	log.Printf("Статические файлы обслуживаются из: %s (абсолютный путь: %s)", uploadsDir, absPath)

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
