// Package mail thay @nestjs-modules/mailer (SMTP smtp.gmail.com:465, secure TLS).
// Dùng stdlib net/smtp + crypto/tls, không thêm dependency.
package mail

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"time"
)

type Config struct {
	User string
	Pass string
	Host string
	Port int
}

type Mailer struct {
	cfg Config
}

func New(cfg Config) *Mailer { return &Mailer{cfg: cfg} }

// SendMail khớp mailerService.sendMail({to, subject, html}) với defaults.from
// `"HDG Studio" <MAIL_USER>`. Chạy đồng bộ; caller quyết định fire-and-forget.
func (m *Mailer) SendMail(to, subject, html string) error {
	if m == nil || m.cfg.User == "" {
		return errors.New("MAIL_USER not configured")
	}
	from := fmt.Sprintf(`"HDG Studio" <%s>`, m.cfg.User)
	msg := []byte(fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s",
		from, to, subject, html,
	))

	addr := fmt.Sprintf("%s:%d", m.cfg.Host, m.cfg.Port)
	auth := smtp.PlainAuth("", m.cfg.User, m.cfg.Pass, m.cfg.Host)

	// smtp.SendMail không hỗ trợ TLS implicit (465) -> dial TLS trước rồi SendMail qua conn.
	conn, err := tls.DialWithDialer(
		&net.Dialer{Timeout: 15 * time.Second},
		"tcp", addr,
		&tls.Config{ServerName: m.cfg.Host, MinVersion: tls.VersionTLS12},
	)
	if err != nil {
		return fmt.Errorf("smtp dial tls: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, m.cfg.Host)
	if err != nil {
		return fmt.Errorf("smtp new client: %w", err)
	}
	defer client.Quit()

	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("smtp auth: %w", err)
	}
	if err := client.Mail(m.cfg.User); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	return w.Close()
}
