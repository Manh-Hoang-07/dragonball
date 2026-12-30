package gateway

import (
	"net/http"

	paypb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/pay"
	"google.golang.org/protobuf/proto"
)

// Pay + Finance handler — port pay.controller.ts / finance.controller.ts.
// Chỉ route đang bật trong TS: GET /pay/pay, POST /pay/create-pay (ADMIN),
// GET /pay/qr; finance: by-user/all-record/system-cash-flow (ADMIN, FINANCE).
// Các route PATCH money/status của admin.controller dùng payService.updateMoney
// với idempotencyKey "API_GATEWAY: " + randomUUID — xem admin_handler.go.

func (h *Handler) callPay(r *http.Request, fn func() (proto.Message, error)) (proto.Message, error) {
	if h.clients == nil || h.clients.Pay == nil {
		return nil, &HTTPError{Status: 503, Message: "Pay service unavailable"}
	}
	return h.grpcCall("PayService", fn)
}

func (h *Handler) callFinance(r *http.Request, fn func() (proto.Message, error)) (proto.Message, error) {
	if h.clients == nil || h.clients.Finance == nil {
		return nil, &HTTPError{Status: 503, Message: "Pay service unavailable"}
	}
	return h.grpcCall("FinanceService", fn)
}

func (h *Handler) payGetPay(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callPay(r, func() (proto.Message, error) {
		return h.clients.Pay.GetPayByUserId(r.Context(), &paypb.GetPayByUserIdRequest{UserId: claims.UserID})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) payCreatePay(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	if he := h.requireRoles(claims, "ADMIN"); he != nil {
		writeError(w, r, he)
		return
	}
	var req paypb.CreatePayRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callPay(r, func() (proto.Message, error) {
		return h.clients.Pay.CreatePay(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) payGetQr(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	// TS: request = {userId, username, ...query}
	req := &paypb.CreatePayOrderRequest{
		UserId:   claims.UserID,
		Username: claims.Username,
		Amount:   int64(queryInt(r, "amount", 0)),
	}
	resp, err := h.callPay(r, func() (proto.Message, error) {
		return h.clients.Pay.CreatePayOrder(r.Context(), req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) financeByUser(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	if he := h.requireRoles(claims, "ADMIN", "FINANCE"); he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callFinance(r, func() (proto.Message, error) {
		return h.clients.Finance.GetFinanceByUser(r.Context(), &paypb.GetFinanceByUserRequest{UserId: queryInt(r, "userId", 0)})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) financeAllRecord(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	if he := h.requireRoles(claims, "ADMIN", "FINANCE"); he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callFinance(r, func() (proto.Message, error) {
		return h.clients.Finance.GetAllFinance(r.Context(), &paypb.Empty{})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) financeSystemCashFlow(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	if he := h.requireRoles(claims, "ADMIN", "FINANCE"); he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callFinance(r, func() (proto.Message, error) {
		return h.clients.Finance.GetFinanceSummary(r.Context(), &paypb.Empty{})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}
