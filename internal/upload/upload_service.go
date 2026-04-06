package upload

import (
	"crypto/rand"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
)

type UploadService struct {
	UploadDir string
	BaseURL   string
}

func NewUploadService(uploadDir, baseURL string) *UploadService {
	return &UploadService{
		UploadDir: uploadDir,
		BaseURL:   baseURL,
	}
}

// GenerateFilename генерирует уникальное имя файла
func (s *UploadService) GenerateFilename(originalFilename string) string {
	ext := filepath.Ext(originalFilename)
	
	// Генерируем случайные байты
	b := make([]byte, 16)
	rand.Read(b)
	
	randomString := fmt.Sprintf("%x", b)
	return fmt.Sprintf("%s%s", randomString, ext)
}

// ValidateAvatar проверяет валидность файла аватара
func (s *UploadService) ValidateAvatar(header *multipart.FileHeader) error {
	// Проверяем размер файла (максимум 5MB)
	const maxFileSize = 5 * 1024 * 1024
	if header.Size > maxFileSize {
		return fmt.Errorf("размер файла не должен превышать 5MB")
	}
	
	// Проверяем расширение файла
	ext := strings.ToLower(filepath.Ext(header.Filename))
	allowedExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}
	
	isAllowed := false
	for _, allowedExt := range allowedExtensions {
		if ext == allowedExt {
			isAllowed = true
			break
		}
	}
	
	if !isAllowed {
		return fmt.Errorf("разрешены только файлы форматов: %s", strings.Join(allowedExtensions, ", "))
	}
	
	return nil
}

// UploadAvatar загружает файл аватара и возвращает URL
func (s *UploadService) UploadAvatar(file multipart.File, header *multipart.FileHeader) (string, error) {
	// Валидируем файл
	if err := s.ValidateAvatar(header); err != nil {
		return "", err
	}
	
	// Создаем директорию для аватарок, если она не существует
	avatarDir := filepath.Join(s.UploadDir, "avatars")
	if err := os.MkdirAll(avatarDir, 0755); err != nil {
		return "", fmt.Errorf("ошибка создания директории: %v", err)
	}
	
	// Генерируем уникальное имя файла
	filename := s.GenerateFilename(header.Filename)
	filePath := filepath.Join(avatarDir, filename)
	
	// Создаем файл на диске
	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("ошибка создания файла: %v", err)
	}
	defer dst.Close()
	
	// Копируем содержимое загруженного файла
	if _, err := io.Copy(dst, file); err != nil {
		return "", fmt.Errorf("ошибка сохранения файла: %v", err)
	}
	
	// Возвращаем URL файла
	return fmt.Sprintf("%s/uploads/avatars/%s", s.BaseURL, filename), nil
}

// DeleteFile удаляет файл по URL
func (s *UploadService) DeleteFile(fileURL string) error {
	if fileURL == "" {
		return nil
	}
	
	// Извлекаем имя файла из URL
	parts := strings.Split(fileURL, "/")
	if len(parts) < 2 {
		return nil
	}
	
	filename := parts[len(parts)-1]
	filePath := filepath.Join(s.UploadDir, "avatars", filename)
	
	// Удаляем файл
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("ошибка удаления файла: %v", err)
	}
	
	return nil
}

func (s *UploadService) ValidatePhoto(header *multipart.FileHeader) error {
    // Проверяем размер файла (максимум 10MB для фото)
    const maxFileSize = 10 * 1024 * 1024
    if header.Size > maxFileSize {
        return fmt.Errorf("размер файла не должен превышать 10MB")
    }
    
    // Проверяем расширение файла
    ext := strings.ToLower(filepath.Ext(header.Filename))
    allowedExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}
    
    for _, allowedExt := range allowedExtensions {
        if ext == allowedExt {
            return nil
        }
    }
    
    return fmt.Errorf("разрешены только форматы: %s", strings.Join(allowedExtensions, ", "))
}

// UploadPhoto загружает фото и возвращает URL
func (s *UploadService) UploadPhoto(file multipart.File, header *multipart.FileHeader) (string, error) {
    // Создаем директорию для фото, если она не существует
    photoDir := filepath.Join(s.UploadDir, "photos")
    if err := os.MkdirAll(photoDir, 0755); err != nil {
        return "", fmt.Errorf("ошибка создания директории: %v", err)
    }
    
    // Генерируем уникальное имя файла
    filename := s.GenerateFilename(header.Filename)
    filePath := filepath.Join(photoDir, filename)
    
    // Создаем файл на диске
    dst, err := os.Create(filePath)
    if err != nil {
        return "", fmt.Errorf("ошибка создания файла: %v", err)
    }
    defer dst.Close()
    
    // Копируем содержимое
    if _, err := io.Copy(dst, file); err != nil {
        return "", fmt.Errorf("ошибка сохранения файла: %v", err)
    }
    
    // Возвращаем URL
    return fmt.Sprintf("%s/uploads/photos/%s", s.BaseURL, filename), nil
}