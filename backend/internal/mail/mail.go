package mail

import (
	"fmt"
	"net/smtp"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	From     string
}

func configFromEnv() Config {
	port, _ := strconv.Atoi(os.Getenv("SMTP_PORT"))
	if port == 0 {
		port = 587
	}
	return Config{
		Host:     os.Getenv("SMTP_HOST"),
		Port:     port,
		User:     os.Getenv("SMTP_USER"),
		Password: os.Getenv("SMTP_PASS"),
		From:     os.Getenv("SMTP_FROM"),
	}
}

func SendNewLaundryNotification(recipients []string, reporterName string) error {
	cfg := configFromEnv()
	if cfg.Host == "" {
		// Mail nicht konfiguriert – nur loggen
		fmt.Printf("[MAIL] Neue Wäsche von %s – Empfänger: %s\n", reporterName, strings.Join(recipients, ", "))
		return nil
	}

	subject := "🧺 Neue Wäsche ist da!"
	body := fmt.Sprintf(`Hallo,

%s hat neue Wäsche bereitgestellt.

Bitte sortiere deine Wäsche weg und bestätige es in der App.

Direkt zur App: %s

Viele Grüße,
Deine Wäsche-App
`, reporterName, appURL())

	return sendMail(cfg, recipients, subject, body)
}

func sendMail(cfg Config, to []string, subject, body string) error {
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		cfg.From, strings.Join(to, ", "), subject, body)

	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	auth := smtp.PlainAuth("", cfg.User, cfg.Password, cfg.Host)
	return smtp.SendMail(addr, auth, cfg.From, to, []byte(msg))
}

func appURL() string {
	u := os.Getenv("APP_URL")
	if u == "" {
		return "http://localhost:3000"
	}
	return u
}
