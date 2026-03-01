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
}

func Load() *Config {
    // Загружаем .env файл если он есть
    if err := godotenv.Load(); err != nil {
        log.Println("No .env file found, using environment variables")
    }

    return &Config{
        AppEnv:       getEnv("APP_ENV", "development"),
        AppPort:      getEnv("APP_PORT", "8080"),
        DBHost:       getEnv("DB_HOST", "localhost"),
        DBPort:       getEnv("DB_PORT", "5432"),
        DBUser:       getEnv("DB_USER", "postgres"),
        DBPassword:   getEnv("DB_PASSWORD", "postgres"),
        DBName:       getEnv("DB_NAME", "grajdan"),
        JWTSecret:    getEnv("JWT_SECRET", "default-secret-key"),
        JWTExpHours:  getEnvAsInt("JWT_EXP_HOURS", 24),
        NominatimURL: getEnv("NOMINATIM_URL", "https://nominatim.openstreetmap.org"),
    }
}

func getEnv(key, defaultValue string) string {
    if value, exists := os.LookupEnv(key); exists {
        return value
    }
    return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
    if value, exists := os.LookupEnv(key); exists {
        if intVal, err := strconv.Atoi(value); err == nil {
            return intVal
        }
    }
    return defaultValue
}
