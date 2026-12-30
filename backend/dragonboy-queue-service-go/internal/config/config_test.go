package config

import "testing"

func TestLoadRequiresEnv(t *testing.T) {
	t.Setenv("RABBIT_URL", "")
	t.Setenv("RABBIT_QUEUE", "")
	t.Setenv("RABBIT_SERVICE", "")
	t.Setenv("MAIL_USER", "")
	t.Setenv("MAIL_PASS", "")
	t.Setenv("ITEM_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("want error when required env vars missing")
	}
}

func TestLoadDefaults(t *testing.T) {
	t.Setenv("RABBIT_URL", "amqp://localhost")
	t.Setenv("RABBIT_QUEUE", "email_queue")
	t.Setenv("RABBIT_SERVICE", "email-service")
	t.Setenv("MAIL_USER", "u@example.com")
	t.Setenv("MAIL_PASS", "secret")
	t.Setenv("ITEM_URL", "localhost:50053")
	t.Setenv("PORT", "")
	t.Setenv("SMTP_HOST", "")
	t.Setenv("SMTP_PORT", "")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.HTTPPort != "3008" {
		t.Fatalf("want default PORT 3008, got %q", cfg.HTTPPort)
	}
	if cfg.SMTPHost != "smtp.gmail.com" || cfg.SMTPPort != 465 {
		t.Fatalf("want smtp.gmail.com:465, got %s:%d", cfg.SMTPHost, cfg.SMTPPort)
	}
	if cfg.ItemURL != "localhost:50053" {
		t.Fatalf("unexpected ITEM_URL %q", cfg.ItemURL)
	}
}
