// internal/handler/upload_handler.go
package handler

import (
    "fmt"
    "log"
    "net/http"

    "backend-project/internal/service"
    "backend-project/internal/upload"

    "github.com/gin-gonic/gin"
)

type UploadHandler struct {
    authService   *service.AuthService
    uploadService *upload.UploadService
}

func NewUploadHandler(authService *service.AuthService, uploadService *upload.UploadService) *UploadHandler {
    return &UploadHandler{
        authService:   authService,
        uploadService: uploadService,
    }
}

// UploadAvatar загружает аватар пользователя
func (h *UploadHandler) UploadAvatar(c *gin.Context) {
    // Получаем ID пользователя из контекста (установленный middleware)
    userID, exists := c.Get("user_id")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": "пользователь не авторизован",
        })
        return
    }

    // Получаем файл из формы
    file, header, err := c.Request.FormFile("avatar")
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "ошибка получения файла: " + err.Error(),
        })
        return
    }
    defer file.Close()

    // Загружаем файл через сервис
    avatarURL, err := h.uploadService.UploadAvatar(file, header)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": err.Error(),
        })
        return
    }

    // Получаем текущего пользователя
    user, err := h.authService.GetUserByID(c.Request.Context(), userID.(int))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "ошибка получения данных пользователя",
        })
        return
    }

    // Удаляем старый аватар, если он был
    if user.AvatarURL != nil && *user.AvatarURL != "" {
        if err := h.uploadService.DeleteFile(*user.AvatarURL); err != nil {
            // Логируем ошибку, но не прерываем процесс
            log.Printf("Error deleting old avatar: %v", err)
        }
    }

    // Обновляем URL аватара в профиле пользователя
    updates := map[string]interface{}{
        "avatar_url": avatarURL,
    }

    updatedUser, err := h.authService.UpdateUser(c.Request.Context(), userID.(int), updates)
    if err != nil {
        // Если не удалось обновить в БД, удаляем загруженный файл
        h.uploadService.DeleteFile(avatarURL)
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "ошибка обновления профиля",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message":    "Аватар успешно загружен",
        "avatar_url": updatedUser.AvatarURL,
    })
}

// DeleteAvatar удаляет аватар пользователя
func (h *UploadHandler) DeleteAvatar(c *gin.Context) {
    // Получаем ID пользователя из контекста
    userID, exists := c.Get("user_id")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": "пользователь не авторизован",
        })
        return
    }

    // Получаем текущего пользователя
    user, err := h.authService.GetUserByID(c.Request.Context(), userID.(int))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "ошибка получения данных пользователя",
        })
        return
    }

    // Если аватара нет, просто возвращаем успех
    if user.AvatarURL == nil || *user.AvatarURL == "" {
        c.JSON(http.StatusOK, gin.H{
            "message": "Аватар уже отсутствует",
        })
        return
    }

    // Удаляем файл
    if err := h.uploadService.DeleteFile(*user.AvatarURL); err != nil {
        log.Printf("Error deleting avatar file: %v", err)
    }

    // Обновляем профиль пользователя (удаляем URL аватара)
    updates := map[string]interface{}{
        "avatar_url": nil,
    }

    _, err = h.authService.UpdateUser(c.Request.Context(), userID.(int), updates)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "ошибка обновления профиля",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Аватар успешно удален",
    })
}

// UploadPhoto загружает фото для инцидента
func (h *UploadHandler) UploadPhoto(c *gin.Context) {
    log.Println("📸 UploadPhoto called")

    // Получаем ID пользователя из контекста
    userID, exists := c.Get("user_id")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": "пользователь не авторизован",
        })
        return
    }
    log.Printf("✅ User ID: %v", userID)

    // Получаем файл из формы
    file, header, err := c.Request.FormFile("photo")
    if err != nil {
        log.Printf("❌ FormFile error: %v", err)
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "ошибка получения файла: " + err.Error(),
        })
        return
    }
    defer file.Close()

    log.Printf("📁 File: %s, Size: %d", header.Filename, header.Size)

    // Валидация файла
    if err := h.uploadService.ValidatePhoto(header); err != nil {
        log.Printf("❌ Validation error: %v", err)
        c.JSON(http.StatusBadRequest, gin.H{
            "error": err.Error(),
        })
        return
    }

    // Загружаем файл
    photoURL, err := h.uploadService.UploadPhoto(file, header)
    if err != nil {
        log.Printf("❌ Upload error: %v", err)
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": err.Error(),
        })
        return
    }

    log.Printf("✅ Photo uploaded: %s", photoURL)
    c.JSON(http.StatusOK, gin.H{
        "url":     photoURL,
        "message": "Фото успешно загружено",
    })
}

// UploadIncidentPhotos загружает несколько фото для инцидента
func (h *UploadHandler) UploadIncidentPhotos(c *gin.Context) {
    log.Println("📸 UploadIncidentPhotos called")

    userID, exists := c.Get("user_id")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": "пользователь не авторизован",
        })
        return
    }
    log.Printf("✅ User ID: %v", userID)

    // Получаем incident_id из параметров
    incidentID := c.Param("id")
    if incidentID == "" {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "не указан ID инцидента",
        })
        return
    }
    log.Printf("📋 Incident ID: %s", incidentID)

    // Получаем файлы из формы
    form, err := c.MultipartForm()
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "ошибка получения формы: " + err.Error(),
        })
        return
    }

    files := form.File["photos"]
    if len(files) == 0 {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "не выбраны файлы для загрузки",
        })
        return
    }

    if len(files) > 10 {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "можно загрузить не более 10 файлов",
        })
        return
    }

    log.Printf("📁 Uploading %d files", len(files))

    // Загружаем все файлы
    var uploadedURLs []string
    var errors []string

    for _, fileHeader := range files {
        file, err := fileHeader.Open()
        if err != nil {
            errors = append(errors, fmt.Sprintf("ошибка открытия %s: %v", fileHeader.Filename, err))
            continue
        }
        defer file.Close()

        if err := h.uploadService.ValidatePhoto(fileHeader); err != nil {
            errors = append(errors, fmt.Sprintf("валидация %s: %v", fileHeader.Filename, err))
            continue
        }

        url, err := h.uploadService.UploadPhoto(file, fileHeader)
        if err != nil {
            errors = append(errors, fmt.Sprintf("загрузка %s: %v", fileHeader.Filename, err))
            continue
        }

        uploadedURLs = append(uploadedURLs, url)
        log.Printf("✅ Uploaded: %s", url)
    }

    c.JSON(http.StatusOK, gin.H{
        "urls":    uploadedURLs,
        "errors":  errors,
        "message": fmt.Sprintf("Загружено %d из %d файлов", len(uploadedURLs), len(files)),
    })
}