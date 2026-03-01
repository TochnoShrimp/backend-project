package main

import (
	"log"

	"app/conscious-citizen/internal/config"
	"app/conscious-citizen/internal/handler"
	"app/conscious-citizen/internal/handler/middleware"
	"app/conscious-citizen/internal/repository/postgres"
	"app/conscious-citizen/internal/service"

	"github.com/gin-gonic/gin"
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

	// Создаем сервисы
	authService := service.NewAuthService(userRepo, cfg.JWTSecret)

	// Создаем обработчики
	authHandler := handler.NewAuthHandler(authService)

	// Создаем роутер Gin
	router := gin.Default()

	// Группа API v1
	api := router.Group("/api/v1")
	{
		// Публичные маршруты (не требуют авторизации)
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"status":  "ok",
				"message": "API работает",
			})
		})

		// Маршруты авторизации (тоже публичные)
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Защищенные маршруты (требуют JWT токен)
		protected := api.Group("/protected")
		protected.Use(middleware.AuthMiddleware(authService))
		{
			protected.GET("/profile", authHandler.GetProfile)
			protected.PUT("/profile", authHandler.UpdateProfile) // 👈 ТЕПЕРЬ ПРАВИЛЬНО
		}
	}

	// Запускаем сервер
	log.Printf("🚀 Сервер запущен на порту %s", cfg.AppPort)
	router.Run(":" + cfg.AppPort)
}
