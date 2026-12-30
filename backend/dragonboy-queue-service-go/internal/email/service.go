// Package email gui email qua SMTP, mirror email.module.ts / EmailController.
//
// Ban TS dung @nestjs-modules/mailer (nodemailer) voi transport hardcode
// host=smtp.gmail.com, port=465, secure=true, auth=MAIL_USER/MAIL_PASS va
// defaults.from = `"HDG Studio" <${MAIL_USER}>`. O day dung stdlib net/smtp
// thoi: port 465 la implicit TLS nen phai bam TLS truoc roi dung
// smtp.SendMail (no chi ho tro STARTTLS tren port thong thuong).
package email

import (
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"
	"net/smtp"
	"strings"
	"time"
)

type Message struct {
	To      string
	Subject string
	HTML    string
}

type Service struct {
	host string
	port int
	user string
	pass string
	from string // `"HDG Studio" <user>`
	log  *slog.Logger
}

func New(host string, port int, user, pass string, log *slog.Logger) *Service {
	return &Service{
		host: host,
		port: port,
		user: user,
		pass: pass,
		from: fmt.Sprintf(`"HDG Studio" <%s>`, user),
		log:  log,
	}
}

// SendMail gui mot email HTML. Tra loi error de handler retry theo TS:
// EmailController.handleSendEmail retry 2 lan, sleep 5s giua hai lan.
func (s *Service) SendMail(m Message) error {
	if strings.TrimSpace(m.To) == "" {
		return fmt.Errorf("email recipient is empty")
	}

	msg := []byte(
		"From: " + s.from + "\r\n" +
			"To: " + m.To + "\r\n" +
			"Subject: " + m.Subject + "\r\n" +
			"MIME-Version: 1.0\r\n" +
			"Content-Type: text/html; charset=UTF-8\r\n" +
			"\r\n" + m.HTML + "\r\n",
	)
	auth := smtp.PlainAuth("", s.user, s.pass, s.host)

	addr := net.JoinHostPort(s.host, fmt.Sprint(s.port))
	if s.port == 465 {
		// Port 465: implicit TLS (secure: true trong TS).
		dialer := &net.Dialer{Timeout: 30 * time.Second}
		conn, err := tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{ServerName: s.host, MinVersion: tls.VersionTLS12})
		if err != nil {
			return fmt.Errorf("smtp tls dial %s: %w", addr, err)
		}
		client, err := smtp.NewClient(conn, s.host)
		if err != nil {
			return fmt.Errorf("smtp new client: %w", err)
		}
		if err := client.Auth(auth); err != nil {
			_ = client.Close()
			return fmt.Errorf("smtp auth: %w", err)
		}
		if err := client.Mail(s.user); err != nil {
			_ = client.Close()
			return fmt.Errorf("smtp MAIL FROM: %w", err)
		}
		if err := client.Rcpt(m.To); err != nil {
			_ = client.Close()
			return fmt.Errorf("smtp RCPT TO: %w", err)
		}
		w, err := client.Data()
		if err != nil {
			_ = client.Close()
			return fmt.Errorf("smtp DATA: %w", err)
		}
		if _, err := w.Write(msg); err != nil {
			_ = w.Close()
			_ = client.Close()
			return fmt.Errorf("smtp write message: %w", err)
		}
		if err := w.Close(); err != nil {
			_ = client.Close()
			return fmt.Errorf("smtp close data: %w", err)
		}
		if err := client.Quit(); err != nil {
			_ = client.Close()
			return fmt.Errorf("smtp quit: %w", err)
		}
		_ = client.Close()
		return nil
	}

	// Port khac (vd. 587): smtp.SendMail tu dung STARTTLS neu server ho tro.
	if err := smtp.SendMail(addr, auth, s.user, []string{m.To}, msg); err != nil {
		return fmt.Errorf("smtp send mail: %w", err)
	}
	return nil
}
