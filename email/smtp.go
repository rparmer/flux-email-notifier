package email

import (
	"crypto/tls"
	"fmt"

	"net/mail"
	"net/smtp"

	"github.com/rparmer/flux-email-notifier/config"
)

type Email struct {
	Message string
	Subject string
	From    Contact
	To      Contact
}

type Contact struct {
	Name    string
	Address string
}

func New() *Email {
	var e Email
	return &e
}

func (e *Email) Send() error {
	cfg := config.GetConfig()

	// Setup mail
	from := mail.Address{Name: e.From.Name, Address: e.From.Address}
	to := mail.Address{Name: e.To.Name, Address: e.To.Address}
	subj := e.Subject
	body := e.Message

	// Setup headers
	headers := make(map[string]string)
	headers["From"] = from.String()
	headers["To"] = to.String()
	headers["Subject"] = subj

	// Setup message
	message := ""
	for k, v := range headers {
		message += fmt.Sprintf("%s: %s\r\n", k, v)
	}
	message += "\r\n" + body

	// Connect to the SMTP Server
	server := fmt.Sprintf("%s:%d", cfg.SMTP.Address, cfg.SMTP.Port)
	auth := smtp.PlainAuth("", cfg.SMTP.Username, cfg.SMTP.Password, cfg.SMTP.Address)

	// TLS config
	tlsconfig := &tls.Config{
		ServerName: cfg.SMTP.Address,
	}

	// Setup SMTP client
	c, err := smtp.Dial(server)
	if err != nil {
		return err
	}
	defer c.Close()

	c.StartTLS(tlsconfig)

	if err = c.Auth(auth); err != nil {
		return err
	}

	if err = c.Mail(from.Address); err != nil {
		return err
	}

	if err = c.Rcpt(to.Address); err != nil {
		return err
	}

	// Send message
	w, err := c.Data()
	if err != nil {
		return err
	}

	if _, err = w.Write([]byte(message)); err != nil {
		return err
	}

	if err := w.Close(); err != nil {
		return err
	}

	if err := c.Quit(); err != nil {
		return err
	}

	return nil
}
