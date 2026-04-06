package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
)

const baseURL = "http://localhost:8080/api/v1"

type TokenStorage struct {
	token string
}

var storage TokenStorage

// Структуры для пользователей
type RegisterRequest struct {
	Login      string  `json:"login"`
	Email      string  `json:"email"`
	Password   string  `json:"password"`
	FirstName  *string `json:"first_name,omitempty"`
	LastName   *string `json:"last_name,omitempty"`
	Patronymic *string `json:"patronymic,omitempty"`
	Phone      *string `json:"phone,omitempty"`
	City       *string `json:"city,omitempty"`
	AvatarURL  *string `json:"avatar_url,omitempty"`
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
	AvatarURL  *string `json:"avatar_url,omitempty"`
	Token      string  `json:"token"`
}

type LoginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
	Login string `json:"login"`
	ID    int    `json:"id"`
}

type ProfileResponse struct {
	ID         int     `json:"id"`
	Login      string  `json:"login"`
	Email      string  `json:"email"`
	FirstName  *string `json:"first_name,omitempty"`
	LastName   *string `json:"last_name,omitempty"`
	Patronymic *string `json:"patronymic,omitempty"`
	Phone      *string `json:"phone,omitempty"`
	City       string  `json:"city"`
	AvatarURL  *string `json:"avatar_url,omitempty"`
	Role       string  `json:"role"`
}

type UpdateProfileRequest struct {
	FirstName  *string `json:"first_name,omitempty"`
	LastName   *string `json:"last_name,omitempty"`
	Patronymic *string `json:"patronymic,omitempty"`
	Phone      *string `json:"phone,omitempty"`
	City       *string `json:"city,omitempty"`
	AvatarURL  *string `json:"avatar_url,omitempty"`
}

// Структуры для рубрик
type Rubric struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Структуры для заявок
type CreateIncidentRequest struct {
	RubricID    int     `json:"rubric_id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
	AddressText *string `json:"address_text,omitempty"`
}

type CreateIncidentResponse struct {
	ID          int     `json:"id"`
	RubricID    int     `json:"rubric_id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
	AddressText *string `json:"address_text,omitempty"`
	Status      string  `json:"status"`
	CreatedAt   string  `json:"created_at"`
}

type IncidentResponse struct {
	ID          int     `json:"id"`
	UserID      int     `json:"user_id"`
	RubricID    int     `json:"rubric_id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
	AddressText *string `json:"address_text,omitempty"`
	Status      string  `json:"status"`
	CreatedAt   string  `json:"created_at"`
}

// Структура для обновления статуса
type UpdateStatusRequest struct {
	Status string `json:"status"`
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		showMenu()

		fmt.Print("\nВыберите действие: ")
		scanner.Scan()
		choiceStr := scanner.Text()

		choice, err := strconv.Atoi(choiceStr)
		if err != nil {
			fmt.Println("❌ Пожалуйста, введите число")
			continue
		}

		switch choice {
		case 1:
			register(scanner)
		case 2:
			login(scanner)
		case 3:
			getProfile()
		case 4:
			updateProfile(scanner)
		case 5:
			getMyIncidents()
		case 6:
			createIncident(scanner)
		case 7:
			getAllIncidents()
		case 8:
			updateIncidentStatus(scanner)
		case 9:
			fmt.Println("👋 До свидания!")
			os.Exit(0)
		default:
			fmt.Println("❌ Неверный выбор. Попробуйте снова.")
		}
	}
}

func showMenu() {
	line := strings.Repeat("=", 50)
	fmt.Println("\n" + line)
	fmt.Println("      🌟 СОЗНАТЕЛЬНЫЙ ГРАЖДАНИН - ТЕРМИНАЛ")
	fmt.Println(line)
	fmt.Println("1. 📝 Регистрация")
	fmt.Println("2. 🔑 Вход в систему")
	fmt.Println("3. 👤 Профиль (просмотр)")
	fmt.Println("4. ✏️  Редактировать профиль")
	fmt.Println("5. 📋 Мои заявки")
	fmt.Println("6. ➕ Создать заявку")
	fmt.Println("7. 📊 Все заявки (админ)")
	fmt.Println("8. 🔄 Изменить статус заявки (админ)")
	fmt.Println("9. 🚪 Выход")
	fmt.Println(line)
}

// ==================== РЕГИСТРАЦИЯ ====================

func register(scanner *bufio.Scanner) {
	fmt.Println("\n--- РЕГИСТРАЦИЯ НОВОГО ПОЛЬЗОВАТЕЛЯ ---")
	fmt.Println("(Для пропуска поля просто нажмите Enter)")

	var login, email, password string
	var firstName, lastName, patronymic, phone, city, avatarURL string

	fmt.Print("Логин (обязательно): ")
	scanner.Scan()
	login = scanner.Text()

	fmt.Print("Email (обязательно): ")
	scanner.Scan()
	email = scanner.Text()

	fmt.Print("Пароль (обязательно): ")
	scanner.Scan()
	password = scanner.Text()

	fmt.Print("Имя (необязательно): ")
	scanner.Scan()
	firstName = scanner.Text()

	fmt.Print("Фамилия (необязательно): ")
	scanner.Scan()
	lastName = scanner.Text()

	fmt.Print("Отчество (необязательно): ")
	scanner.Scan()
	patronymic = scanner.Text()

	fmt.Print("Телефон (необязательно): ")
	scanner.Scan()
	phone = scanner.Text()

	fmt.Print("Город (необязательно, Enter = Самара): ")
	scanner.Scan()
	city = scanner.Text()

	fmt.Print("URL аватара (необязательно): ")
	scanner.Scan()
	avatarURL = scanner.Text()

	// Создаем базовый запрос
	reqBody := RegisterRequest{
		Login:    login,
		Email:    email,
		Password: password,
	}

	// Добавляем необязательные поля, если они не пустые
	if firstName != "" {
		reqBody.FirstName = &firstName
	}
	if lastName != "" {
		reqBody.LastName = &lastName
	}
	if patronymic != "" {
		reqBody.Patronymic = &patronymic
	}
	if phone != "" {
		reqBody.Phone = &phone
	}
	if city != "" {
		reqBody.City = &city
	}
	if avatarURL != "" {
		reqBody.AvatarURL = &avatarURL
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		fmt.Println("❌ Ошибка формирования запроса:", err)
		return
	}

	fmt.Println("\n📤 Отправка данных на сервер...")

	// Отправляем запрос на сервер
	resp, err := http.Post(baseURL+"/auth/register", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Println("❌ Ошибка подключения к серверу:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusCreated {
		fmt.Printf("❌ Ошибка регистрации (код %d): %s\n", resp.StatusCode, string(body))
		return
	}

	// Парсим ответ
	var regResp RegisterResponse
	if err := json.Unmarshal(body, &regResp); err != nil {
		fmt.Println("❌ Ошибка обработки ответа:", err)
		return
	}

	// Сохраняем токен
	storage.token = regResp.Token

	fmt.Println("\n✅ РЕГИСТРАЦИЯ УСПЕШНА!")
	fmt.Printf("   ID: %d\n", regResp.ID)
	fmt.Printf("   Логин: %s\n", regResp.Login)
	fmt.Printf("   Email: %s\n", regResp.Email)
	if regResp.FirstName != nil {
		fmt.Printf("   Имя: %s\n", *regResp.FirstName)
	}
	if regResp.LastName != nil {
		fmt.Printf("   Фамилия: %s\n", *regResp.LastName)
	}
	if regResp.Patronymic != nil {
		fmt.Printf("   Отчество: %s\n", *regResp.Patronymic)
	}
	if regResp.Phone != nil {
		fmt.Printf("   Телефон: %s\n", *regResp.Phone)
	}
	fmt.Printf("   Город: %s\n", regResp.City)
	if regResp.AvatarURL != nil {
		fmt.Printf("   Аватар: %s\n", *regResp.AvatarURL)
	}
	fmt.Println("   🔑 Токен сохранен (вы автоматически вошли)")
}

// ==================== ВХОД ====================

func login(scanner *bufio.Scanner) {
	fmt.Println("\n--- ВХОД В СИСТЕМУ ---")

	var login, password string

	fmt.Print("Логин: ")
	scanner.Scan()
	login = scanner.Text()

	fmt.Print("Пароль: ")
	scanner.Scan()
	password = scanner.Text()

	// Создаем запрос
	reqBody := LoginRequest{
		Login:    login,
		Password: password,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		fmt.Println("❌ Ошибка формирования запроса:", err)
		return
	}

	// Отправляем запрос на сервер
	resp, err := http.Post(baseURL+"/auth/login", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Println("❌ Ошибка подключения к серверу:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("❌ Ошибка входа (код %d): %s\n", resp.StatusCode, string(body))
		return
	}

	// Парсим ответ
	var loginResp LoginResponse
	if err := json.Unmarshal(body, &loginResp); err != nil {
		fmt.Println("❌ Ошибка обработки ответа:", err)
		return
	}

	// Сохраняем токен
	storage.token = loginResp.Token

	fmt.Println("\n✅ ВХОД ВЫПОЛНЕН УСПЕШНО!")
	fmt.Printf("   Добро пожаловать, %s!\n", loginResp.Login)
	fmt.Println("   🔑 Токен сохранен")
}

// ==================== ПРОФИЛЬ ====================

func getProfile() {
	fmt.Println("\n--- ПРОФИЛЬ ПОЛЬЗОВАТЕЛЯ ---")

	if storage.token == "" {
		fmt.Println("❌ Сначала нужно войти в систему (пункт 1 или 2)")
		return
	}

	profile := getCurrentProfile()
	if profile == nil {
		fmt.Println("❌ Не удалось получить профиль")
		return
	}

	line := strings.Repeat("-", 30)
	fmt.Println("\n👤 ИНФОРМАЦИЯ О ПОЛЬЗОВАТЕЛЕ:")
	fmt.Println("   " + line)
	fmt.Printf("   ID:        %d\n", profile.ID)
	fmt.Printf("   Логин:     %s\n", profile.Login)
	fmt.Printf("   Email:     %s\n", profile.Email)
	fmt.Printf("   Роль:      %s\n", profile.Role)
	fmt.Printf("   Имя:       %s\n", getStringValue(profile.FirstName))
	fmt.Printf("   Фамилия:   %s\n", getStringValue(profile.LastName))
	fmt.Printf("   Отчество:  %s\n", getStringValue(profile.Patronymic))
	fmt.Printf("   Телефон:   %s\n", getStringValue(profile.Phone))
	fmt.Printf("   Город:     %s\n", profile.City)
	fmt.Printf("   Аватар:    %s\n", getStringValue(profile.AvatarURL))
	fmt.Println("   " + line)
}

func updateProfile(scanner *bufio.Scanner) {
	fmt.Println("\n--- РЕДАКТИРОВАНИЕ ПРОФИЛЯ ---")
	fmt.Println("(Оставьте поле пустым, чтобы сохранить текущее значение)")

	if storage.token == "" {
		fmt.Println("❌ Сначала нужно войти в систему")
		return
	}

	// Сначала получим текущий профиль
	currentProfile := getCurrentProfile()
	if currentProfile == nil {
		fmt.Println("❌ Не удалось получить текущий профиль")
		return
	}

	// Показываем текущие значения
	fmt.Println("\n📋 ТЕКУЩИЕ ДАННЫЕ:")
	fmt.Printf("   Имя:       %s\n", getStringValue(currentProfile.FirstName))
	fmt.Printf("   Фамилия:   %s\n", getStringValue(currentProfile.LastName))
	fmt.Printf("   Отчество:  %s\n", getStringValue(currentProfile.Patronymic))
	fmt.Printf("   Телефон:   %s\n", getStringValue(currentProfile.Phone))
	fmt.Printf("   Город:     %s\n", currentProfile.City)
	fmt.Printf("   Аватар:    %s\n", getStringValue(currentProfile.AvatarURL))

	fmt.Println("\n✏️  ВВЕДИТЕ НОВЫЕ ЗНАЧЕНИЯ (Enter = оставить текущее):")

	var firstName, lastName, patronymic, phone, city, avatarURL string

	fmt.Printf("Имя [%s]: ", getStringValue(currentProfile.FirstName))
	scanner.Scan()
	firstName = scanner.Text()

	fmt.Printf("Фамилия [%s]: ", getStringValue(currentProfile.LastName))
	scanner.Scan()
	lastName = scanner.Text()

	fmt.Printf("Отчество [%s]: ", getStringValue(currentProfile.Patronymic))
	scanner.Scan()
	patronymic = scanner.Text()

	fmt.Printf("Телефон [%s]: ", getStringValue(currentProfile.Phone))
	scanner.Scan()
	phone = scanner.Text()

	fmt.Printf("Город [%s]: ", currentProfile.City)
	scanner.Scan()
	city = scanner.Text()

	fmt.Printf("Аватар [%s]: ", getStringValue(currentProfile.AvatarURL))
	scanner.Scan()
	avatarURL = scanner.Text()

	// Создаем запрос на обновление
	reqBody := UpdateProfileRequest{}

	// Добавляем только заполненные поля (пустые = оставить как есть)
	if firstName != "" && firstName != getStringValue(currentProfile.FirstName) {
		reqBody.FirstName = &firstName
	}
	if lastName != "" && lastName != getStringValue(currentProfile.LastName) {
		reqBody.LastName = &lastName
	}
	if patronymic != "" && patronymic != getStringValue(currentProfile.Patronymic) {
		reqBody.Patronymic = &patronymic
	}
	if phone != "" && phone != getStringValue(currentProfile.Phone) {
		reqBody.Phone = &phone
	}
	if city != "" && city != currentProfile.City {
		reqBody.City = &city
	}
	if avatarURL != "" && avatarURL != getStringValue(currentProfile.AvatarURL) {
		reqBody.AvatarURL = &avatarURL
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		fmt.Println("❌ Ошибка формирования запроса:", err)
		return
	}

	fmt.Println("\n📤 Отправка данных на сервер...")

	// Создаем PUT запрос
	req, err := http.NewRequest("PUT", baseURL+"/profile", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Println("❌ Ошибка создания запроса:", err)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+storage.token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("❌ Ошибка подключения к серверу:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("❌ Ошибка обновления (код %d): %s\n", resp.StatusCode, string(body))
		return
	}

	// Парсим ответ
	var profile ProfileResponse
	if err := json.Unmarshal(body, &profile); err != nil {
		fmt.Println("❌ Ошибка обработки ответа:", err)
		return
	}

	fmt.Println("\n✅ ПРОФИЛЬ УСПЕШНО ОБНОВЛЕН!")

	// Показываем обновленный профиль
	line := strings.Repeat("-", 30)
	fmt.Println("\n👤 НОВЫЕ ДАННЫЕ:")
	fmt.Println("   " + line)
	fmt.Printf("   ID:        %d\n", profile.ID)
	fmt.Printf("   Логин:     %s\n", profile.Login)
	fmt.Printf("   Email:     %s\n", profile.Email)
	fmt.Printf("   Роль:      %s\n", profile.Role)
	fmt.Printf("   Имя:       %s\n", getStringValue(profile.FirstName))
	fmt.Printf("   Фамилия:   %s\n", getStringValue(profile.LastName))
	fmt.Printf("   Отчество:  %s\n", getStringValue(profile.Patronymic))
	fmt.Printf("   Телефон:   %s\n", getStringValue(profile.Phone))
	fmt.Printf("   Город:     %s\n", profile.City)
	fmt.Printf("   Аватар:    %s\n", getStringValue(profile.AvatarURL))
	fmt.Println("   " + line)
}

// ==================== ЗАЯВКИ ====================

func createIncident(scanner *bufio.Scanner) {
	fmt.Println("\n--- СОЗДАНИЕ НОВОЙ ЗАЯВКИ ---")

	if storage.token == "" {
		fmt.Println("❌ Сначала нужно войти в систему")
		return
	}

	// Сначала покажем доступные рубрики
	rubrics := getRubrics()
	if rubrics == nil {
		fmt.Println("❌ Не удалось получить список рубрик")
		return
	}

	fmt.Println("\n📋 ДОСТУПНЫЕ РУБРИКИ:")
	for _, r := range rubrics {
		fmt.Printf("   %d. %s\n", r.ID, r.Name)
	}

	var rubricID int
	var title, description, addressText string
	var lat, lng float64
	var err error

	fmt.Print("\nВыберите ID рубрики: ")
	scanner.Scan()
	rubricID, err = strconv.Atoi(scanner.Text())
	if err != nil {
		fmt.Println("❌ Неверный ID рубрики")
		return
	}

	fmt.Print("Название проблемы: ")
	scanner.Scan()
	title = scanner.Text()

	fmt.Print("Описание проблемы: ")
	scanner.Scan()
	description = scanner.Text()

	fmt.Print("Широта (lat): ")
	scanner.Scan()
	lat, err = strconv.ParseFloat(scanner.Text(), 64)
	if err != nil {
		fmt.Println("❌ Неверная широта")
		return
	}

	fmt.Print("Долгота (lng): ")
	scanner.Scan()
	lng, err = strconv.ParseFloat(scanner.Text(), 64)
	if err != nil {
		fmt.Println("❌ Неверная долгота")
		return
	}

	fmt.Print("Адрес (необязательно): ")
	scanner.Scan()
	addressText = scanner.Text()

	// Создаем запрос
	reqBody := CreateIncidentRequest{
		RubricID:    rubricID,
		Title:       title,
		Description: description,
		Lat:         lat,
		Lng:         lng,
	}

	if addressText != "" {
		reqBody.AddressText = &addressText
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		fmt.Println("❌ Ошибка формирования запроса:", err)
		return
	}

	fmt.Println("\n📤 Отправка данных на сервер...")

	// Создаем POST запрос
	req, err := http.NewRequest("POST", baseURL+"/incidents", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Println("❌ Ошибка создания запроса:", err)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+storage.token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("❌ Ошибка подключения к серверу:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusCreated {
		fmt.Printf("❌ Ошибка создания заявки (код %d): %s\n", resp.StatusCode, string(body))
		return
	}

	// Парсим ответ
	var incident CreateIncidentResponse
	if err := json.Unmarshal(body, &incident); err != nil {
		fmt.Println("❌ Ошибка обработки ответа:", err)
		return
	}

	fmt.Println("\n✅ ЗАЯВКА УСПЕШНО СОЗДАНА!")
	line := strings.Repeat("-", 30)
	fmt.Println("   " + line)
	fmt.Printf("   ID:          %d\n", incident.ID)
	fmt.Printf("   Рубрика:     %d\n", incident.RubricID)
	fmt.Printf("   Название:    %s\n", incident.Title)
	fmt.Printf("   Описание:    %s\n", incident.Description)
	fmt.Printf("   Координаты:  %.6f, %.6f\n", incident.Lat, incident.Lng)
	if incident.AddressText != nil {
		fmt.Printf("   Адрес:       %s\n", *incident.AddressText)
	}
	fmt.Printf("   Статус:      %s\n", incident.Status)
	fmt.Printf("   Создано:     %s\n", incident.CreatedAt)
	fmt.Println("   " + line)
}

func getMyIncidents() {
	fmt.Println("\n--- МОИ ЗАЯВКИ ---")

	if storage.token == "" {
		fmt.Println("❌ Сначала нужно войти в систему")
		return
	}

	// Создаем GET запрос
	req, err := http.NewRequest("GET", baseURL+"/incidents/my", nil)
	if err != nil {
		fmt.Println("❌ Ошибка создания запроса:", err)
		return
	}

	req.Header.Set("Authorization", "Bearer "+storage.token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("❌ Ошибка подключения к серверу:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("❌ Ошибка получения заявок (код %d): %s\n", resp.StatusCode, string(body))
		return
	}

	// Парсим ответ
	var incidents []IncidentResponse
	if err := json.Unmarshal(body, &incidents); err != nil {
		fmt.Println("❌ Ошибка обработки ответа:", err)
		return
	}

	if len(incidents) == 0 {
		fmt.Println("\n📭 У вас пока нет заявок")
		return
	}

	fmt.Printf("\n📋 НАЙДЕНО ЗАЯВОК: %d\n", len(incidents))
	line := strings.Repeat("-", 50)

	for i, inc := range incidents {
		fmt.Println(line)
		fmt.Printf("   Заявка #%d\n", i+1)
		fmt.Printf("   ID:          %d\n", inc.ID)
		fmt.Printf("   Рубрика:     %d\n", inc.RubricID)
		fmt.Printf("   Название:    %s\n", inc.Title)
		fmt.Printf("   Описание:    %s\n", inc.Description)
		fmt.Printf("   Координаты:  %.6f, %.6f\n", inc.Lat, inc.Lng)
		if inc.AddressText != nil {
			fmt.Printf("   Адрес:       %s\n", *inc.AddressText)
		}
		fmt.Printf("   Статус:      %s\n", inc.Status)
		fmt.Printf("   Создано:     %s\n", inc.CreatedAt)
	}
	fmt.Println(line)
}

// ==================== АДМИНСКИЕ ФУНКЦИИ ====================

func getAllIncidents() {
	fmt.Println("\n--- ВСЕ ЗАЯВКИ (АДМИН) ---")

	if storage.token == "" {
		fmt.Println("❌ Сначала нужно войти в систему")
		return
	}

	// Создаем GET запрос
	req, err := http.NewRequest("GET", baseURL+"/admin/incidents", nil)
	if err != nil {
		fmt.Println("❌ Ошибка создания запроса:", err)
		return
	}

	req.Header.Set("Authorization", "Bearer "+storage.token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("❌ Ошибка подключения к серверу:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == http.StatusForbidden {
		fmt.Println("❌ Доступ запрещен. Требуются права администратора.")
		return
	}

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("❌ Ошибка получения заявок (код %d): %s\n", resp.StatusCode, string(body))
		return
	}

	// Парсим ответ
	var incidents []IncidentResponse
	if err := json.Unmarshal(body, &incidents); err != nil {
		fmt.Println("❌ Ошибка обработки ответа:", err)
		return
	}

	if len(incidents) == 0 {
		fmt.Println("\n📭 Заявок пока нет")
		return
	}

	fmt.Printf("\n📋 ВСЕГО ЗАЯВОК: %d\n", len(incidents))
	line := strings.Repeat("-", 50)

	for i, inc := range incidents {
		fmt.Println(line)
		fmt.Printf("   Заявка #%d\n", i+1)
		fmt.Printf("   ID:          %d\n", inc.ID)
		fmt.Printf("   Пользователь: %d\n", inc.UserID)
		fmt.Printf("   Рубрика:     %d\n", inc.RubricID)
		fmt.Printf("   Название:    %s\n", inc.Title)
		fmt.Printf("   Описание:    %s\n", inc.Description)
		fmt.Printf("   Координаты:  %.6f, %.6f\n", inc.Lat, inc.Lng)
		if inc.AddressText != nil {
			fmt.Printf("   Адрес:       %s\n", *inc.AddressText)
		}
		fmt.Printf("   Статус:      %s\n", inc.Status)
		fmt.Printf("   Создано:     %s\n", inc.CreatedAt)
	}
	fmt.Println(line)
}

func updateIncidentStatus(scanner *bufio.Scanner) {
	fmt.Println("\n--- ИЗМЕНЕНИЕ СТАТУСА ЗАЯВКИ (АДМИН) ---")

	if storage.token == "" {
		fmt.Println("❌ Сначала нужно войти в систему")
		return
	}

	var incidentID int
	var status string
	var err error

	fmt.Print("Введите ID заявки: ")
	scanner.Scan()
	incidentID, err = strconv.Atoi(scanner.Text())
	if err != nil {
		fmt.Println("❌ Неверный ID")
		return
	}

	fmt.Println("\nДоступные статусы:")
	fmt.Println("   active - активна")
	fmt.Println("   in_progress - в работе")
	fmt.Println("   resolved - решена")
	fmt.Println("   rejected - отклонена")

	fmt.Print("Новый статус: ")
	scanner.Scan()
	status = scanner.Text()

	// Проверяем допустимость статуса
	validStatuses := map[string]bool{
		"active": true, "in_progress": true, "resolved": true, "rejected": true,
	}
	if !validStatuses[status] {
		fmt.Println("❌ Недопустимый статус")
		return
	}

	// Создаем запрос
	reqBody := UpdateStatusRequest{
		Status: status,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		fmt.Println("❌ Ошибка формирования запроса:", err)
		return
	}

	// Создаем PUT запрос
	url := fmt.Sprintf("%s/admin/incidents/%d/status", baseURL, incidentID)
	req, err := http.NewRequest("PUT", url, bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Println("❌ Ошибка создания запроса:", err)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+storage.token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("❌ Ошибка подключения к серверу:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == http.StatusForbidden {
		fmt.Println("❌ Доступ запрещен. Требуются права администратора.")
		return
	}

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("❌ Ошибка обновления статуса (код %d): %s\n", resp.StatusCode, string(body))
		return
	}

	// Парсим ответ
	var response map[string]interface{}
	json.Unmarshal(body, &response)

	fmt.Println("\n✅ СТАТУС УСПЕШНО ОБНОВЛЕН!")
	if msg, ok := response["message"]; ok {
		fmt.Printf("   %s\n", msg)
	}
	if newStatus, ok := response["status"]; ok {
		fmt.Printf("   Новый статус: %s\n", newStatus)
	}
}

// ==================== РУБРИКИ ====================

func getRubrics() []Rubric {
	req, err := http.NewRequest("GET", baseURL+"/rubrics", nil)
	if err != nil {
		fmt.Println("❌ Ошибка создания запроса для рубрик:", err)
		return nil
	}

	// Для рубрик токен не нужен (публичный эндпоинт)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("❌ Ошибка подключения к серверу для рубрик:", err)
		return nil
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("❌ Ошибка получения рубрик (код %d): %s\n", resp.StatusCode, string(body))
		return nil
	}

	var rubrics []Rubric
	if err := json.Unmarshal(body, &rubrics); err != nil {
		fmt.Println("❌ Ошибка обработки рубрик:", err)
		return nil
	}

	return rubrics
}

// ==================== ВСПОМОГАТЕЛЬНЫЕ ФУНКЦИИ ====================

func getCurrentProfile() *ProfileResponse {
	req, err := http.NewRequest("GET", baseURL+"/profile", nil)
	if err != nil {
		fmt.Println("❌ Ошибка создания запроса:", err)
		return nil
	}

	req.Header.Set("Authorization", "Bearer "+storage.token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("❌ Ошибка подключения к серверу:", err)
		return nil
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return nil
	}

	var profile ProfileResponse
	if err := json.Unmarshal(body, &profile); err != nil {
		return nil
	}

	return &profile
}

func getStringValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
