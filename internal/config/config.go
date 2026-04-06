// internal/config/config.go
package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv       string
	AppPort      string
	DBHost       string
	DBPort       string
	DBUser       string
	DBPassword   string
	DBName       string
	JWTSecret    string
	JWTExpHours  int
	NominatimURL string
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	SMTPFrom     string
}

func Load() *Config {
	// Загружаем .env файл из текущей директории
	if err := godotenv.Load(); err != nil {
		log.Fatal("❌ Ошибка: .env файл не найден! Создайте файл .env в корне проекта")
	}

	log.Println("✅ .env файл загружен")

	cfg := &Config{
		AppEnv:       os.Getenv("APP_ENV"),
		AppPort:      os.Getenv("APP_PORT"),
		DBHost:       os.Getenv("DB_HOST"),
		DBPort:       os.Getenv("DB_PORT"),
		DBUser:       os.Getenv("DB_USER"),
		DBPassword:   os.Getenv("DB_PASSWORD"),
		DBName:       os.Getenv("DB_NAME"),
		JWTSecret:    os.Getenv("JWT_SECRET"),
		JWTExpHours:  getEnvAsInt("JWT_EXP_HOURS", 24),
		NominatimURL: os.Getenv("NOMINATIM_URL"),
		SMTPHost:     os.Getenv("SMTP_HOST"),
		SMTPPort:     getEnvAsInt("SMTP_PORT", 465),
		SMTPUsername: os.Getenv("SMTP_USERNAME"),
		SMTPPassword: os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:     os.Getenv("SMTP_FROM"),
	}

	// Проверяем обязательные переменные (БД + JWT)
	requiredVars := []struct {
		value string
		name  string
	}{
		{cfg.DBPassword, "DB_PASSWORD"},
		{cfg.JWTSecret, "JWT_SECRET"},
		{cfg.DBHost, "DB_HOST"},
		{cfg.DBUser, "DB_USER"},
		{cfg.DBName, "DB_NAME"},
	}

	for _, v := range requiredVars {
		if v.value == "" {
			log.Fatalf("❌ Ошибка: переменная %s не установлена в .env файле", v.name)
		}
	}

	// Проверяем SMTP настройки (если нужно отправлять email)
	// Для разработки можно сделать необязательными
	smtpRequired := []struct {
		value string
		name  string
	}{
		{cfg.SMTPHost, "SMTP_HOST"},
		{cfg.SMTPUsername, "SMTP_USERNAME"},
		{cfg.SMTPPassword, "SMTP_PASSWORD"},
		{cfg.SMTPFrom, "SMTP_FROM"},
	}

	smtpMissing := false
	for _, v := range smtpRequired {
		if v.value == "" {
			log.Printf("⚠️ Переменная %s не установлена, email уведомления не будут работать", v.name)
			smtpMissing = true
		}
	}

	if !smtpMissing {
		log.Println("✅ SMTP настройки загружены")
	} else {
		log.Println("⚠️ SMTP не настроен - восстановление пароля по email не будет работать")
	}

	// Устанавливаем значения по умолчанию для необязательных переменных
	if cfg.AppEnv == "" {
		cfg.AppEnv = "development"
	}
	if cfg.AppPort == "" {
		cfg.AppPort = "8080"
	}
	if cfg.DBPort == "" {
		cfg.DBPort = "5432"
	}
	if cfg.NominatimURL == "" {
		cfg.NominatimURL = "https://nominatim.openstreetmap.org"
	}
	if cfg.SMTPPort == 0 {
		cfg.SMTPPort = 465
	}

	log.Println("✅ Конфигурация загружена из .env файла")
	return cfg
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
