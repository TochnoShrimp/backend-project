package email

import (
	"crypto/rand"
	"fmt"
	"log"
	"math/big"

	"gopkg.in/gomail.v2"
)

type EmailService struct {
	host     string
	port     int
	username string
	password string
	from     string
}

func NewEmailService(host string, port int, username, password, from string) *EmailService {
	return &EmailService{
		host:     host,
		port:     port,
		username: username,
		password: password,
		from:     from,
	}
}

// GenerateCode генерирует 6-значный код
func (s *EmailService) GenerateCode() string {
	max := big.NewInt(1000000)
	n, _ := rand.Int(rand.Reader, max)
	return fmt.Sprintf("%06d", n.Int64())
}

// SendResetCode отправляет код восстановления на email
func (s *EmailService) SendResetCode(to, code string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", s.from)
	m.SetHeader("To", to)
	m.SetHeader("Subject", "Восстановление пароля - Сознательный гражданин")

	body := fmt.Sprintf(`
		<!DOCTYPE html>
		<html>
		<head><meta charset="UTF-8"></head>
		<body style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto; padding: 20px;">
			<h2 style="color: #2563eb;">Сознательный гражданин</h2>
			<h3>Восстановление пароля</h3>
			<p>Вы запросили восстановление пароля в приложении "Сознательный гражданин".</p>
			<p>Ваш код для восстановления: <strong style="font-size: 24px; color: #2563eb;">%s</strong></p>
			<p>Код действителен в течение <strong>15 минут</strong>.</p>
			<p>Если вы не запрашивали восстановление пароля, проигнорируйте это письмо.</p>
			<hr>
			<p style="color: #6b7280; font-size: 12px;">С уважением,<br>Команда "Сознательный гражданин"</p>
		</body>
		</html>
	`, code)

	m.SetBody("text/html", body)

	dialer := gomail.NewDialer(s.host, s.port, s.username, s.password)

	if err := dialer.DialAndSend(m); err != nil {
		log.Printf("❌ Ошибка отправки email: %v", err)
		return err
	}

	log.Printf("✅ Email отправлен на %s с кодом %s", to, code)
	return nil
}
