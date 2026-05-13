package utils

import (
	"errors"
	"fmt"
	"net/smtp"
	"strings"
)

func SendEmail(settings map[string]string, to []string, subject, body string) error {
	host := strings.TrimSpace(settings["smtp_host"])
	port := strings.TrimSpace(settings["smtp_port"])
	username := strings.TrimSpace(settings["smtp_username"])
	password := settings["smtp_password"]
	fromEmail := strings.TrimSpace(settings["smtp_from_email"])
	fromName := strings.TrimSpace(settings["smtp_from_name"])

	if host == "" || port == "" || fromEmail == "" {
		return errors.New("smtp settings are incomplete")
	}

	addr := fmt.Sprintf("%s:%s", host, port)
	fromHeader := fromEmail
	if fromName != "" {
		fromHeader = fmt.Sprintf("%s <%s>", fromName, fromEmail)
	}

	headers := []string{
		fmt.Sprintf("From: %s", fromHeader),
		fmt.Sprintf("To: %s", strings.Join(to, ", ")),
		fmt.Sprintf("Subject: %s", subject),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		body,
	}

	var auth smtp.Auth
	if username != "" && password != "" {
		auth = smtp.PlainAuth("", username, password, host)
	}

	return smtp.SendMail(addr, auth, fromEmail, to, []byte(strings.Join(headers, "\r\n")))
}
