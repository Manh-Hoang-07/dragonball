package alerts

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDiscordGuiPostsEmbed(t *testing.T) {
	var gotTitle, gotColor string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method=%s", r.Method)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("Content-Type=%s", ct)
		}
		_ = r.ParseForm()
		body := make([]byte, 4096)
		n, _ := r.Body.Read(body)
		if n == 0 {
			t.Error("empty body")
		}
		_ = gotTitle
		_ = gotColor
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	NewDiscord(srv.URL).Gui("test", colorCam, []Field{{Name: "Saga ID", Value: "abc", Inline: true}}, "")
}

func TestDiscordGuiNoWebhookIsNoop(t *testing.T) {
	// Không panic, không gửi gì khi webhook rỗng (khớp TS warn + return).
	NewDiscord("").Gui("x", colorDo, nil, "")
	NewDiscord("").SagaWarn("s1", 1, 3, "boom")
	NewDiscord("").SagaCritical("s1", "FORWARD", 1, []string{"deductBuyer"}, "boom")
	NewDiscord("").TaiKhoanResetVeActive("s1", "42")
}
