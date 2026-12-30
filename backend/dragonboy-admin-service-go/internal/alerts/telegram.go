package alerts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// Telegram port src/shared/telegram.transport.ts: chỉ log level 'info' với
// nhiemVu='thongBaoRutTien' mới gửi (approveWithdraw trong cashier.service.ts).
// Giữ nguyên URL https://api.telegram.org/bot<token>/sendMessage,
// parse_mode Markdown và định dạng message, giờ Asia/Ho_Chi_Minh.
type Telegram struct {
	BotToken string
	ChatID   string
	client   *http.Client
}

func NewTelegram(botToken, chatID string) *Telegram {
	return &Telegram{BotToken: botToken, ChatID: chatID, client: &http.Client{Timeout: 10 * time.Second}}
}

type telegramBody struct {
	ChatID    string `json:"chat_id"`
	Text      string `json:"text"`
	ParseMode string `json:"parse_mode"`
}

// WithdrawNotice gửi thông báo duyệt rút tiền (TS: winstonLogger.log
// { nhiemVu: 'thongBaoRutTien', userId, amount, adminId }).
func (t *Telegram) WithdrawNotice(userID int32, amount float64, adminID int32) {
	if t == nil || t.BotToken == "" || t.ChatID == "" {
		return
	}
	loc, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		loc = time.FixedZone("ICT", 7*60*60)
	}
	now := time.Now().In(loc).Format("02/01/2006, 15:04:05")
	// TS: new Date().toLocaleString('vi-VN', { timeZone: 'Asia/Ho_Chi_Minh' })
	// → "dd/mm/yyyy, hh:mm:ss". Go dùng layout tương đương.
	msg := fmt.Sprintf("✅ Có user rút tiền\n\n*UserId:* %d\n\n*CashierId (Người phê duyệt):* %d\n\n*Số tiền rút:* %v\n\n*Thời gian:*  %s \n\n",
		userID, adminID, amount, now)
	payload, _ := json.Marshal(telegramBody{
		ChatID:    t.ChatID,
		Text:      msg,
		ParseMode: "Markdown",
	})
	req, err := http.NewRequest(http.MethodPost,
		fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", t.BotToken),
		bytes.NewReader(payload))
	if err != nil {
		slog.Error("Failed to send Telegram message:", "err", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := t.client.Do(req)
	if err != nil {
		slog.Error("Failed to send Telegram message:", "err", err)
		return
	}
	_ = resp.Body.Close()
}
