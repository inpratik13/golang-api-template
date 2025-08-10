package services

import (
	"crypto/tls"
	"cuset/config"
	"fmt"
	"log"
	"net/smtp"
)

// EmailService is an interface for sending emails.
type EmailService interface {
	SendEmail(to []string, subject string, body string) error
}

// emailServiceImpl is the implementation of EmailService.
type emailServiceImpl struct {
	SMTPConfig config.SMTPConfig
}

// NewEmailService creates a new instance of EmailService.
func NewEmailService(smtpConfig config.SMTPConfig) EmailService {
	return &emailServiceImpl{
		SMTPConfig: smtpConfig,
	}
}

// SendEmail sends an email using the configured SMTP server.
func (s *emailServiceImpl) SendEmail(to []string, subject string, body string) error {
	if !s.SMTPConfig.Enable {
		log.Printf("EmailService is disabled, dropping email with subject '%s'", subject)
		return nil
	}

	auth := smtp.PlainAuth("", s.SMTPConfig.Username, s.SMTPConfig.Password, s.SMTPConfig.Host)

	msg := "From: " + s.SMTPConfig.Sender + "\r\n" +
		"To: " + to[0] + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"\r\n" +
		body + "\r\n"

	addr := fmt.Sprintf("%s:%d", s.SMTPConfig.Host, s.SMTPConfig.Port)

	// Check if the port is 465 (SMTPS)
	if s.SMTPConfig.Port == 465 {
		tlsconfig := &tls.Config{
			ServerName: s.SMTPConfig.Host,
		}

		conn, err := tls.Dial("tcp", addr, tlsconfig)
		if err != nil {
			return err
		}

		client, err := smtp.NewClient(conn, s.SMTPConfig.Host)
		if err != nil {
			return err
		}

		if err = client.Auth(auth); err != nil {
			return err
		}

		if err = client.Mail(s.SMTPConfig.Sender); err != nil {
			return err
		}

		for _, recipient := range to {
			if err = client.Rcpt(recipient); err != nil {
				return err
			}
		}

		w, err := client.Data()
		if err != nil {
			return err
		}

		_, err = w.Write([]byte(msg))
		if err != nil {
			return err
		}

		err = w.Close()
		if err != nil {
			return err
		}

		return client.Quit()
	}

	return smtp.SendMail(addr, auth, s.SMTPConfig.Sender, to, []byte(msg))
}
