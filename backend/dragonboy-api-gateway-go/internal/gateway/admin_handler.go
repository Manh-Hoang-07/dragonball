package gateway

import (
	"net/http"

	adminpb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/admin"
	authpb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/auth"
	detupb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/detu"
	itempb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/item"
	paypb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/pay"
	userpb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/user"
	"google.golang.org/protobuf/proto"
)

// Admin handler — port admin.controller.ts (auth/user/detu/item/pay/partner),
// cashier, editor, partner, player_manager.
// Role guard khớp TS: admin→ADMIN; cashier→USER,ADMIN / ADMIN,CASHIER;
// editor→EDITOR,ADMIN (all-posts chỉ JwtAuthGuard); partner→PARTNER,ADMIN
// (all-account-sell chỉ JwtAuthGuard); player_manager→ADMIN,PLAYER_MANAGER.
// player_manager temporary-ban dùng Redis trực tiếp (key temporary-ban:{id},
// set banned-users-index) — port nguyên. Cron callApi/logDoanhThu/
// baoTriHangNgay + redlock → defer (PORTING.md). profile/:id là BFF
// aggregation user + auth (auth fail → null, không block).

func (h *Handler) adminOnly(r *http.Request) (*Claims, *HTTPError) {
	claims, he := h.requireAuth(r)
	if he != nil {
		return nil, he
	}
	if he := h.requireRoles(claims, "ADMIN"); he != nil {
		return nil, he
	}
	return claims, nil
}

func (h *Handler) callAdmin(r *http.Request, fn func() (proto.Message, error)) (proto.Message, error) {
	return h.grpcCall("AdminService", fn)
}

// ---- admin.controller ----

func (h *Handler) adminChangeRole(w http.ResponseWriter, r *http.Request) {
	if _, he := h.adminOnly(r); he != nil {
		writeError(w, r, he)
		return
	}
	var req authpb.ChangeRoleRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Auth.ChangeRole(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) adminBanUser(w http.ResponseWriter, r *http.Request) {
	if _, he := h.adminOnly(r); he != nil {
		writeError(w, r, he)
		return
	}
	var req authpb.BanUserRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Auth.BanUser(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	if br, ok := resp.(*authpb.BanUserResponse); ok && br.GetSuccess() {
		h.emitAuthRevoke(br.GetUserId())
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) adminUnbanUser(w http.ResponseWriter, r *http.Request) {
	if _, he := h.adminOnly(r); he != nil {
		writeError(w, r, he)
		return
	}
	var req authpb.UnbanUserRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Auth.UnbanUser(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) adminUpdateBalance(w http.ResponseWriter, r *http.Request) {
	if _, he := h.adminOnly(r); he != nil {
		writeError(w, r, he)
		return
	}
	var req userpb.UpdateBalanceRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.User.UpdateBalance(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) adminAddItemWeb(w http.ResponseWriter, r *http.Request) {
	if _, he := h.adminOnly(r); he != nil {
		writeError(w, r, he)
		return
	}
	var req userpb.AddItemRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.User.AddItemWeb(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	if mr, ok := resp.(*userpb.MessageResponse); ok && mr.GetMessage() != "" {
		h.emitUserNapTien(req.GetId(), "ITEM", 0, req.GetItemId())
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) adminUseItemWeb(w http.ResponseWriter, r *http.Request) {
	if _, he := h.adminOnly(r); he != nil {
		writeError(w, r, he)
		return
	}
	var req userpb.UseItemRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.User.UseItemWeb(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) adminCreateDeTu(w http.ResponseWriter, r *http.Request) {
	if _, he := h.adminOnly(r); he != nil {
		writeError(w, r, he)
		return
	}
	var req detupb.CreateDeTuRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.DeTu.CreateDeTu(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) adminUpdateMoney(w http.ResponseWriter, r *http.Request) {
	if _, he := h.adminOnly(r); he != nil {
		writeError(w, r, he)
		return
	}
	var req paypb.UpdateMoneyRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	// TS: idempotencyKey = "API_GATEWAY: " + randomUUID()
	req.IdempotencyKey = "API_GATEWAY: " + randomUUID()
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Pay.UpdateMoney(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) adminUpdateStatus(w http.ResponseWriter, r *http.Request) {
	if _, he := h.adminOnly(r); he != nil {
		writeError(w, r, he)
		return
	}
	var req paypb.UpdateStatusRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Pay.UpdateStatus(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) adminGetAllAccountBuyer(w http.ResponseWriter, r *http.Request) {
	if _, he := h.adminOnly(r); he != nil {
		writeError(w, r, he)
		return
	}
	// TS: handleGetAllAccountBuyer({buyer_id: query.partner_id}) — field lạ
	// partner_id, giữ nguyên.
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Partner.GetAllAccountByBuyer(r.Context(), &adminpb.GetAllAccountByBuyerRequest{BuyerId: queryInt(r, "partner_id", 0)})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

// ---- cashier ----

func (h *Handler) cashierCreateWithdraw(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	if he := h.requireRoles(claims, "USER", "ADMIN"); he != nil {
		writeError(w, r, he)
		return
	}
	var req adminpb.CreateWithdrawRequestt
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.UserId = claims.UserID
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Cashier.CreateWithdrawRequest(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) cashierUserWithdraw(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	if he := h.requireRoles(claims, "USER", "ADMIN"); he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Cashier.GetWithdrawsByUser(r.Context(), &adminpb.GetWithdrawsByUserRequest{UserId: claims.UserID})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) cashierAllWithdraw(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	if he := h.requireRoles(claims, "ADMIN", "CASHIER"); he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Cashier.GetAllWithdrawRequests(r.Context(), &adminpb.Empty{})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) cashierApproveWithdraw(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	if he := h.requireRoles(claims, "ADMIN", "CASHIER"); he != nil {
		writeError(w, r, he)
		return
	}
	var req adminpb.UpdateWithdrawStatusRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Cashier.ApproveWithdraw(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) cashierRejectWithdraw(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	if he := h.requireRoles(claims, "ADMIN", "CASHIER"); he != nil {
		writeError(w, r, he)
		return
	}
	var req adminpb.UpdateWithdrawStatusRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Cashier.RejectWithdraw(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

// ---- editor ----

func (h *Handler) editorCreatePost(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	if he := h.requireRoles(claims, "EDITOR", "ADMIN"); he != nil {
		writeError(w, r, he)
		return
	}
	var req adminpb.CreatePostRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.EditorId = claims.UserID
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Editor.CreatePost(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) editorGetAllPosts(w http.ResponseWriter, r *http.Request) {
	// TS: chỉ JwtAuthGuard, không role check.
	if _, he := h.requireAuth(r); he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Editor.GetAllPosts(r.Context(), &adminpb.Empty{})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) editorGetPostById(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	if he := h.requireRoles(claims, "ADMIN", "EDITOR", "USER"); he != nil {
		writeError(w, r, he)
		return
	}
	id, err := pathInt(r, "id")
	if err != nil {
		writeError(w, r, err)
		return
	}
	resp, cerr := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Editor.GetPostById(r.Context(), &adminpb.GetPostByIdRequest{Id: id})
	})
	if cerr != nil {
		writeError(w, r, cerr)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) editorUpdatePost(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	if he := h.requireRoles(claims, "EDITOR", "ADMIN"); he != nil {
		writeError(w, r, he)
		return
	}
	var req adminpb.UpdatePostRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Editor.UpdatePost(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) editorDeletePost(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	if he := h.requireRoles(claims, "EDITOR", "ADMIN"); he != nil {
		writeError(w, r, he)
		return
	}
	var req adminpb.DeletePostRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Editor.DeletePost(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) editorLockPost(w http.ResponseWriter, r *http.Request) {
	if _, he := h.adminOnly(r); he != nil {
		writeError(w, r, he)
		return
	}
	var req adminpb.UpdatePostStatusRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Editor.LockPost(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) editorUnlockPost(w http.ResponseWriter, r *http.Request) {
	if _, he := h.adminOnly(r); he != nil {
		writeError(w, r, he)
		return
	}
	var req adminpb.UpdatePostStatusRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Editor.UnlockPost(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) editorGetPostsByEditor(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	if he := h.requireRoles(claims, "EDITOR", "ADMIN"); he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Editor.GetPostsByEditor(r.Context(), &adminpb.GetPostsByEditorRequest{EditorId: queryInt(r, "editor_id", 0)})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

// ---- partner ----

func (h *Handler) partnerPagination(r *http.Request) *adminpb.PaginationRequest {
	page := r.URL.Query().Get("page")
	if page == "" {
		page = "1"
	}
	ipp := r.URL.Query().Get("itemPerPage")
	if ipp == "" {
		ipp = "10"
	}
	return &adminpb.PaginationRequest{Page: page, ItemPerPage: ipp, Search: r.URL.Query().Get("search")}
}

func (h *Handler) partnerCreateAccountSell(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	if he := h.requireRoles(claims, "PARTNER", "ADMIN"); he != nil {
		writeError(w, r, he)
		return
	}
	var req adminpb.CreateAccountSellRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.PartnerId = claims.UserID
	req.PartnerUsername = claims.Username
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Partner.CreateAccountSell(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) partnerConfirmSell(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	_, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Partner.ConfirmAccountSell(r.Context(), &adminpb.ConfirmAccountSellRequest{Token: token})
	})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err != nil {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(confirmSellHTML(false, "Link không hợp lệ hoặc đã hết hạn")))
		return
	}
	w.WriteHeader(200)
	_, _ = w.Write([]byte(confirmSellHTML(true, "Tài khoản của bạn đã được đăng bán.")))
}

// confirmSellHTML thay confirmSell.template TS (SUCCESS_PAGE / ERROR_PAGE).
func confirmSellHTML(success bool, message string) string {
	title := "Xác nhận đăng bán"
	color := "#57ff80"
	if !success {
		color = "#ff6b6b"
	}
	return `<!DOCTYPE html><html lang="vi"><head><meta charset="UTF-8"><title>` + title + `</title>` +
		`<style>body{font-family:"Segoe UI",sans-serif;display:flex;justify-content:center;align-items:center;min-height:100vh;margin:0;background:#0b0b0b;color:#fff}` +
		`.card{background:rgba(255,255,255,.08);border-radius:14px;padding:30px 40px;text-align:center;max-width:420px}` +
		`h1{color:` + color + `}</style></head><body><div class="card"><h1>` + title + `</h1><p>` + message + `</p></div></body></html>`
}

func (h *Handler) partnerUpdateAccountSell(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	if he := h.requireRoles(claims, "PARTNER", "ADMIN"); he != nil {
		writeError(w, r, he)
		return
	}
	var req adminpb.UpdateAccountSellRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Partner.UpdateAccountSell(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) partnerDeleteAccountSell(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	if he := h.requireRoles(claims, "PARTNER", "ADMIN"); he != nil {
		writeError(w, r, he)
		return
	}
	var req adminpb.DeleteAccountSellRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Partner.DeleteAccountSell(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) partnerGetAllAccountSell(w http.ResponseWriter, r *http.Request) {
	// TS: chỉ JwtAuthGuard, không role check.
	if _, he := h.requireAuth(r); he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Partner.GetAllActiveAccounts(r.Context(), &adminpb.ListAccountSellRequest{PaginationRequest: h.partnerPagination(r)})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) partnerGetAccountsByPartner(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	if he := h.requireRoles(claims, "PARTNER", "ADMIN"); he != nil {
		writeError(w, r, he)
		return
	}
	var partnerID int32
	if claims.Role == "ADMIN" {
		partnerID = queryInt(r, "partner_id", 0)
	} else {
		partnerID = claims.UserID
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Partner.GetAccountsByPartner(r.Context(), &adminpb.GetAccountsByPartnerRequest{
			PartnerId:         partnerID,
			PaginationRequest: h.partnerPagination(r),
		})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) partnerGetAccountById(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	if he := h.requireRoles(claims, "PARTNER", "ADMIN", "USER"); he != nil {
		writeError(w, r, he)
		return
	}
	id, err := pathInt(r, "id")
	if err != nil {
		writeError(w, r, err)
		return
	}
	resp, cerr := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Partner.GetAccountById(r.Context(), &adminpb.GetAccountByIdRequest{Id: id})
	})
	if cerr != nil {
		writeError(w, r, cerr)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) partnerBuyAccount(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	if he := h.requireRoles(claims, "PARTNER", "ADMIN", "USER"); he != nil {
		writeError(w, r, he)
		return
	}
	var req adminpb.BuyAccountRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.UserId = claims.UserID
	req.Username = claims.Username
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Partner.BuyAccount(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) partnerGetAllAccountBuyer(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callAdmin(r, func() (proto.Message, error) {
		return h.clients.Partner.GetAllAccountByBuyer(r.Context(), &adminpb.GetAllAccountByBuyerRequest{BuyerId: claims.UserID})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

var _ = itempb.Item{}
