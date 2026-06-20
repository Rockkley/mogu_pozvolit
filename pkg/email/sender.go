// Package email sends transactional messages via SMTP.
// When no SMTP host is configured the sender operates in dev mode
// and writes the generated password to the application log instead
// of delivering email.
package email

import (
	"crypto/tls"
	"fmt"
	"log/slog"
	"mogu_pozvolit/internal/config"
	"net"
	"net/smtp"
	"strings"
)

// ---------- Sender ----------

// Sender delivers transactional emails via SMTP.
// The zero value is a sender in dev mode that logs messages.
type Sender struct {
	cfg  config.SMTPConfig
	addr string // host:port
	auth smtp.Auth
	log  *slog.Logger
}

// NewSender creates a sender from the supplied config and logger.
// If cfg.Host is empty the returned sender operates in dev mode
// and writes emails to the log instead of sending them.
func NewSender(cfg config.SMTPConfig, log *slog.Logger) *Sender {
	host := strings.TrimSpace(cfg.Host)
	if host == "" {
		return &Sender{log: log}
	}

	port := cfg.Port
	if port == 0 {
		port = 587
	}
	addr := fmt.Sprintf("%s:%d", host, port)

	auth := smtp.PlainAuth("", cfg.Username, cfg.Password, host)

	return &Sender{
		cfg:  cfg,
		addr: addr,
		auth: auth,
		log:  log,
	}
}

// IsConfigured returns true if an SMTP host has been set and the
// sender will actually attempt to deliver emails.
func (s *Sender) IsConfigured() bool {
	return s.cfg.Host != ""
}

// ---------- Public API ----------

// SendPasswordReset delivers an email containing the newly generated
// password. In dev mode the credentials are logged instead.
func (s *Sender) SendPasswordReset(to, newPassword string) error {
	if !s.IsConfigured() {
		s.log.Info("dev mode – password reset not sent",
			"to", to,
			"new_password", newPassword,
		)
		return nil
	}

	subject := "Восстановление пароля — Могу Позволить"
	body := "Здравствуйте!\r\n\r\n" +
		"Вы запросили сброс пароля в приложении «Могу Позволить».\r\n\r\n" +
		"Ваш новый временный пароль: " + newPassword + "\r\n\r\n" +
		"Войдите с этим паролем и смените его в настройках " +
		"(раздел «Безопасность → Изменить пароль»).\r\n\r\n" +
		"Если вы не запрашивали сброс — немедленно войдите и установите " +
		"новый пароль самостоятельно.\r\n\r\n" +
		"С уважением,\r\nКоманда «Могу Позволить»"

	return s.sendMail(to, subject, body)
}

// ---------- Internal ----------

func (s *Sender) sendMail(to, subject, body string) error {
	from := s.cfg.From
	if from == "" {
		from = s.cfg.Username
	}

	header := fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\n"+
			"Content-Type: text/plain; charset=UTF-8\r\n"+
			"MIME-Version: 1.0\r\n\r\n",
		from, to, subject,
	)
	msg := []byte(header + body)

	switch s.cfg.TLSMode {
	case "tls":
		return s.sendTLS(from, to, msg)
	default: // "starttls", "plain", or empty → starttls
		return smtp.SendMail(s.addr, s.auth, from, []string{to}, msg)
	}
}

// sendTLS opens an implicit TLS connection (typically port 465) before
// the SMTP handshake.
func (s *Sender) sendTLS(from, to string, msg []byte) error {
	host, _, err := net.SplitHostPort(s.addr)
	if err != nil {
		return fmt.Errorf("email: split host: %w", err)
	}

	conn, err := tls.Dial("tcp", s.addr, &tls.Config{ServerName: host})
	if err != nil {
		return fmt.Errorf("email: tls dial: %w", err)
	}
	defer conn.Close()

	c, err := smtp.NewClient(conn, host)
	if err != nil {
		return fmt.Errorf("email: smtp client: %w", err)
	}
	defer c.Close()

	if err = c.Auth(s.auth); err != nil {
		return fmt.Errorf("email: auth: %w", err)
	}
	if err = c.Mail(from); err != nil {
		return fmt.Errorf("email: mail from: %w", err)
	}
	if err = c.Rcpt(to); err != nil {
		return fmt.Errorf("email: rcpt to: %w", err)
	}

	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("email: data: %w", err)
	}
	if _, err = w.Write(msg); err != nil {
		return fmt.Errorf("email: write: %w", err)
	}
	return w.Close()
}
