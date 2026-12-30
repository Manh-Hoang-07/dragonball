package pay

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	pb "github.com/DANG-PH/pay-service-go/internal/protocol/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Handler implement pb.PayServiceServer. Embed Unimplemented... để proto
// thêm RPC mới không làm build vỡ.
type Handler struct {
	pb.UnimplementedPayServiceServer
	svc Service
}

func NewHandler(svc Service) *Handler { return &Handler{svc: svc} }

// mapErr map typed error của service layer sang mã gRPC, giữ nguyên thông điệp.
func mapErr(err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, ErrAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, ErrInvalidArgument):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, ErrPermissionDenied):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, ErrFailedPrecondition):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}

func (h *Handler) GetPayByUserId(ctx context.Context, req *pb.GetPayByUserIdRequest) (*pb.PayResponse, error) {
	res, err := h.svc.GetPayByUserID(ctx, req.UserId)
	if err != nil {
		return nil, mapErr(err)
	}
	return res.ToProto(), nil
}

func (h *Handler) UpdateMoney(ctx context.Context, req *pb.UpdateMoneyRequest) (*pb.PayResponse, error) {
	res, err := h.svc.UpdateMoney(ctx, req.UserId, req.Amount, req.IdempotencyKey)
	if err != nil {
		return nil, mapErr(err)
	}
	return res.ToProto(), nil
}

func (h *Handler) UpdateStatus(ctx context.Context, req *pb.UpdateStatusRequest) (*pb.PayResponse, error) {
	// Wire proto: "open"/"locked" -> DB/domain: "OPEN"/"LOCKED".
	dbStatus := strings.ToUpper(req.Status)
	if dbStatus != "OPEN" && dbStatus != "LOCKED" {
		return nil, status.Error(codes.InvalidArgument, "status must be open or locked")
	}
	res, err := h.svc.UpdateStatus(ctx, req.UserId, dbStatus)
	if err != nil {
		return nil, mapErr(err)
	}
	return res.ToProto(), nil
}

func (h *Handler) CreatePay(ctx context.Context, req *pb.CreatePayRequest) (*pb.PayResponse, error) {
	res, err := h.svc.CreatePay(ctx, req.UserId)
	if err != nil {
		return nil, mapErr(err)
	}
	return res.ToProto(), nil
}

func (h *Handler) CreatePayOrder(ctx context.Context, req *pb.CreatePayOrderRequest) (*pb.QrResponse, error) {
	qr, err := h.svc.CreatePayOrder(ctx, req.UserId, req.Amount, req.Username)
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.QrResponse{Qr: qr, Username: req.Username}, nil
}

// --- HTTP webhook: POST /webhook/casso (mirror payrest.controller.ts) ---

// WebhookHandler phục vụ POST /webhook/casso. Nó đọc RAW BODY TRƯỚC,
// rồi mới parse JSON — y hệt main.ts (bodyParser verify -> req.rawBody)
// và PayRestController. Chữ ký được verify trên parsedBody đã sort-key
// (xem verifyCassoSignature).
type WebhookHandler struct {
	svc       Service
	secretKey string
}

func NewWebhookHandler(svc Service, secretKey string) *WebhookHandler {
	return &WebhookHandler{svc: svc, secretKey: secretKey}
}

// HandleCassoWebhook mirror TS:
//
//	missing rawBody -> 400 {success:false, message:'Missing rawBody'}
//	invalid signature -> 403 {success:false, message:'Invalid signature'}
//	thành công -> 200 {success:true}
//	lỗi khác (JSON parse, xử lý) -> 500 {success:false}
func (h *WebhookHandler) HandleCassoWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"success": false})
		return
	}
	rawBody, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"success": false})
		return
	}
	// rawBody rỗng tương đương req.rawBody missing trong TS (bodyParser không set).
	if len(rawBody) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"success": false, "message": "Missing rawBody"})
		return
	}

	var parsedBody any
	if err := json.Unmarshal(rawBody, &parsedBody); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"success": false})
		return
	}

	sigHeader := r.Header.Get("x-casso-signature")
	if !verifyCassoSignature(sigHeader, parsedBody, h.secretKey) {
		writeJSON(w, http.StatusForbidden, map[string]any{"success": false, "message": "Invalid signature"})
		return
	}

	// TS: handleCassoTransaction(parsedBody) nhận bất kỳ giá trị nào; nếu
	// không phải object thì data undefined -> chỉ log và return (200).
	var bodyMap map[string]any
	if m, ok := parsedBody.(map[string]any); ok {
		bodyMap = m
	}
	if err := h.svc.HandleCassoTransaction(r.Context(), bodyMap); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"success": false})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// verifyCassoSignature mirror PayRestController.verifyCassoSignature:
//
//	header dạng t=<ts>,v1=<hex>, message = `${timestamp}.${JSON.stringify(sortObjByKey(data))}`,
//	HMAC-SHA512 hex với secretKey, so sánh chuỗi.
//
// sortObjByKey đệ quy sort key (giống Java TreeMap). Go dùng
// encoding/json với map[string]any: MarshalJSON của map đã sort key theo
// byte order, tương đương. Số nguyên trong JSON: Go decode thành float64,
// marshal lại 599000 -> "599000" (giống JS JSON.stringify của số nguyên).
func verifyCassoSignature(signatureHeader string, data any, secretKey string) bool {
	if signatureHeader == "" {
		return false
	}
	// /t=(\d+),v1=([a-f0-9]+)/i
	match := signatureHeaderRe.FindStringSubmatch(signatureHeader)
	if match == nil {
		return false
	}
	timestamp, receivedSig := match[1], match[2]

	sortedData := sortObjByKey(data)
	raw, err := marshalJSONNoHTMLEscape(sortedData)
	if err != nil {
		return false
	}
	message := timestamp + "." + string(raw)
	computedSig := hmacSHA512Hex(message, secretKey)
	return computedSig == receivedSig
}

// sortObjByKey đệ quy: object -> map mới với key đã sort (json.Marshal
// tự sort key của map), mảng -> map từng phần tử, scalar -> giữ nguyên.
func sortObjByKey(obj any) any {
	switch v := obj.(type) {
	case map[string]any:
		sorted := make(map[string]any, len(v))
		for k, val := range v {
			sorted[k] = sortObjByKey(val)
		}
		return sorted
	case []any:
		out := make([]any, len(v))
		for i, val := range v {
			out[i] = sortObjByKey(val)
		}
		return out
	default:
		return obj
	}
}

// marshalJSONNoHTMLEscape khớp JSON.stringify của JS: encoding/json mặc
// định escape <, >, & thành \u003c... trong khi JSON.stringify không.
// Signature Casso được tính trên chuỗi JSON.stringify nên phải tắt escape.
func marshalJSONNoHTMLEscape(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}
