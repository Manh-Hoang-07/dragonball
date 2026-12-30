package pay

import (
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// signForTest tính chữ ký như Casso/TS: t.<JSON.stringify(sorted)> HMAC-SHA512.
func signForTest(t *testing.T, ts string, body any, secret string) string {
	t.Helper()
	sorted := sortObjByKey(body)
	raw, err := marshalJSONNoHTMLEscape(sorted)
	if err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha512.New, []byte(secret))
	_, _ = mac.Write([]byte(ts + "." + string(raw)))
	return "t=" + ts + ",v1=" + hex.EncodeToString(mac.Sum(nil))
}

func TestVerifyCassoSignature(t *testing.T) {
	secret := "test-secret-key"
	body := map[string]any{
		"error": float64(0),
		"data": map[string]any{
			"id":          float64(12345),
			"description": "HDG STUDIO 7 dang123 50000",
			"amount":      float64(50000),
			"accountName": "Pham <Hai> & Dang",
		},
	}
	sig := signForTest(t, "1700000000", body, secret)
	if !verifyCassoSignature(sig, body, secret) {
		t.Fatal("valid signature rejected")
	}
	// Sai secret -> reject.
	if verifyCassoSignature(sig, body, "wrong-secret") {
		t.Fatal("wrong secret accepted")
	}
	// Thứ tự key trong JSON không quan trọng (sort đệ quy) — kiểm tra
	// TRƯỚC khi sửa body, vì chữ ký được tính trên body gốc.
	reordered := map[string]any{"data": body["data"], "error": float64(0)}
	if !verifyCassoSignature(sig, reordered, secret) {
		t.Fatal("key-order independent signature rejected")
	}
	// Sửa field sau khi ký -> reject.
	body["data"].(map[string]any)["amount"] = float64(999999)
	if verifyCassoSignature(sig, body, secret) {
		t.Fatal("tampered body accepted")
	}
	// Header thiếu / sai định dạng -> reject.
	if verifyCassoSignature("", body, secret) || verifyCassoSignature("v1=abc", body, secret) {
		t.Fatal("malformed header accepted")
	}
}

// TestWebhookHandlerRawBodyFirst: handler phải đọc rawBody trước rồi parse,
// verify trên parsedBody; chữ ký sai -> 403, đúng -> 200, rawBody rỗng -> 400.
func TestWebhookHandlerRawBodyFirst(t *testing.T) {
	h := NewWebhookHandler(fakePayService{}, "test-secret-key")

	raw := `{"error":0,"data":{"id":12345,"description":"HDG STUDIO 7 dang123 50000","amount":50000}}`
	var parsed any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		t.Fatal(err)
	}
	sig := signForTest(t, "1700000000", parsed, "test-secret-key")

	// Đúng chữ ký.
	req := httptest.NewRequest(http.MethodPost, "/webhook/casso", strings.NewReader(raw))
	req.Header.Set("x-casso-signature", sig)
	rec := httptest.NewRecorder()
	h.HandleCassoWebhook(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid webhook: got %d body=%s", rec.Code, rec.Body.String())
	}

	// Sai chữ ký (rawBody vẫn hợp lệ).
	req2 := httptest.NewRequest(http.MethodPost, "/webhook/casso", strings.NewReader(raw))
	req2.Header.Set("x-casso-signature", "t=1700000000,v1="+"0"+strings.Repeat("0", 127))
	rec2 := httptest.NewRecorder()
	h.HandleCassoWebhook(rec2, req2)
	if rec2.Code != http.StatusForbidden {
		t.Fatalf("bad signature: got %d want 403", rec2.Code)
	}
	if !strings.Contains(rec2.Body.String(), "Invalid signature") {
		t.Fatalf("bad signature body: %s", rec2.Body.String())
	}

	// Raw body rỗng -> 400 Missing rawBody (kể cả khi có header).
	req3 := httptest.NewRequest(http.MethodPost, "/webhook/casso", strings.NewReader(""))
	req3.Header.Set("x-casso-signature", sig)
	rec3 := httptest.NewRecorder()
	h.HandleCassoWebhook(rec3, req3)
	if rec3.Code != http.StatusBadRequest || !strings.Contains(rec3.Body.String(), "Missing rawBody") {
		t.Fatalf("empty body: got %d body=%s", rec3.Code, rec3.Body.String())
	}
}

type fakePayService struct{}

func (fakePayService) GetPayByUserID(context.Context, int32) (*PayResult, error) {
	return nil, nil
}
func (fakePayService) UpdateMoney(context.Context, int32, int64, string) (*PayResult, error) {
	return nil, nil
}
func (fakePayService) UpdateStatus(context.Context, int32, string) (*PayResult, error) {
	return nil, nil
}
func (fakePayService) CreatePay(context.Context, int32) (*PayResult, error) {
	return nil, nil
}
func (fakePayService) CreatePayOrder(context.Context, int32, int64, string) (string, error) {
	return "", nil
}
func (fakePayService) HandleCassoTransaction(context.Context, map[string]any) error { return nil }

var _ Service = fakePayService{}
