// Package alerts port src/shared/discord.alert.ts (Discord) và
// src/shared/telegram.transport.ts (Telegram) sang Go, gửi qua net/http.
// Giữ nguyên webhook URL/env, title, màu embed, field và định dạng message.
package alerts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type Field struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline,omitempty"`
}

type Embed struct {
	Title       string  `json:"title"`
	Color       int     `json:"color"`
	Description string  `json:"description,omitempty"`
	Timestamp   string  `json:"timestamp"`
	Fields      []Field `json:"fields"`
}

type discordPayload struct {
	Embeds []Embed `json:"embeds"`
}

const (
	colorRed   = 0xFF0000 // critical / failed
	colorOrange  = 0xFFA500 // warning / retry
	colorGreen = 0x00AA00 // success
)

// Discord gửi alert qua webhook. Nil-safe: webhook rỗng → warn + bỏ qua
// (khớp TS: if (!webhookUrl) warn + return). Lỗi gửi → log, không throw
// (khớp TS .catch(console.error)).
type Discord struct {
	WebhookURL string
	client     *http.Client
}

func NewDiscord(webhookURL string) *Discord {
	return &Discord{WebhookURL: webhookURL, client: &http.Client{Timeout: 10 * time.Second}}
}

// Gui gửi alert thô (TS: DiscordAlert.gui).
func (d *Discord) Send(title string, color int, fields []Field, description string) {
	if d == nil || d.WebhookURL == "" {
		slog.Warn("[DiscordAlert] DISCORD_WEBHOOK_URL chưa được cấu hình, bỏ qua alert")
		return
	}
	payload := discordPayload{Embeds: []Embed{{
		Title:       title,
		Color:       color,
		Description: description,
		Timestamp:   time.Now().UTC().Format(time.RFC3339Nano),
		Fields:      fields,
	}}}
	buf, err := json.Marshal(payload)
	if err != nil {
		slog.Error("[DiscordAlert] Gửi alert thất bại:", "err", err)
		return
	}
	req, err := http.NewRequest(http.MethodPost, d.WebhookURL, bytes.NewReader(buf))
	if err != nil {
		slog.Error("[DiscordAlert] Gửi alert thất bại:", "err", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := d.client.Do(req)
	if err != nil {
		slog.Error("[DiscordAlert] Gửi alert thất bại:", "err", err)
		return
	}
	_ = resp.Body.Close()
}

// SagaCritical — saga thất bại hoàn toàn sau maxRetries, có side effect dở dang.
func (d *Discord) SagaCritical(sagaID, phase string, attempt int, completedSteps []string, lastError string) {
	completed := strings.Join(completedSteps, " → ")
	if completed == "" {
		completed = "Chưa có bước nào hoàn thành"
	}
	need := "Forward dở dang — kiểm tra và credit/rollback thủ công cho các bước đã chạy"
	if phase != "FORWARD" {
		need = "Compensation dở dang — review và ép hoàn thành hoặc rollback hoàn toàn"
	}
	d.Send("🚨 CRITICAL: Saga thất bại — cần xử lý thủ công", colorRed, []Field{
		{Name: "Saga ID", Value: sagaID, Inline: true},
		{Name: "Phase", Value: phase, Inline: true},
		{Name: "Số lần thử", Value: fmt.Sprintf("%d", attempt), Inline: true},
		{Name: "Các bước đã chạy", Value: completed},
		{Name: "Lỗi cuối", Value: truncate(lastError, 1024)},
		{Name: "Cần làm gì", Value: need},
	}, "")
}

// SagaWarn — saga đang retry.
func (d *Discord) SagaWarn(sagaID string, retry, maxRetries int, lastError string) {
	d.Send("⚠️ Saga đang retry", colorOrange, []Field{
		{Name: "Saga ID", Value: sagaID, Inline: true},
		{Name: "Lần thử", Value: fmt.Sprintf("%d/%d", retry, maxRetries), Inline: true},
		{Name: "Lỗi", Value: truncate(lastError, 1024)},
	}, "")
}

// AccountResetToActive — saga fail nhưng chưa có side effect, đã reset ACTIVE.
func (d *Discord) AccountResetToActive(sagaID, accountID string) {
	d.Send("✅ Saga thất bại — tài khoản đã được reset về ACTIVE", colorGreen, []Field{
		{Name: "Saga ID", Value: sagaID, Inline: true},
		{Name: "Account ID", Value: accountID, Inline: true},
		{Name: "Ghi chú", Value: "Chưa có bước nào chạy nên tự reset an toàn, không cần xử lý thủ công"},
	}, "")
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
