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

// Структуры для запросов и ответов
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
}

type UpdateProfileRequest struct {
	FirstName  *string `json:"first_name,omitempty"`
	LastName   *string `json:"last_name,omitempty"`
	Patronymic *string `json:"patronymic,omitempty"`
	Phone      *string `json:"phone,omitempty"`
	City       *string `json:"city,omitempty"`
	AvatarURL  *string `json:"avatar_url,omitempty"`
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
	fmt.Println("5. 🚪 Выход")
	fmt.Println(line)
}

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

	// Создаем PUT запрос
	req, err := http.NewRequest("PUT", baseURL+"/protected/profile", bytes.NewBuffer(jsonData))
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
	fmt.Printf("   Имя:       %s\n", getStringValue(profile.FirstName))
	fmt.Printf("   Фамилия:   %s\n", getStringValue(profile.LastName))
	fmt.Printf("   Отчество:  %s\n", getStringValue(profile.Patronymic))
	fmt.Printf("   Телефон:   %s\n", getStringValue(profile.Phone))
	fmt.Printf("   Город:     %s\n", profile.City)
	fmt.Printf("   Аватар:    %s\n", getStringValue(profile.AvatarURL))
	fmt.Println("   " + line)
}

// getCurrentProfile получает текущий профиль (внутренняя функция)
func getCurrentProfile() *ProfileResponse {
	req, err := http.NewRequest("GET", baseURL+"/protected/profile", nil)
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

// getStringValue возвращает строку или пустую строку для nil указателя
func getStringValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
