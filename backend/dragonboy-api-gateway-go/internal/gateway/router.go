package gateway

import (
	"net/http"
	"strings"
)

// Router — port app.module / controllers TS sang stdlib http.ServeMux
// (Go 1.22+ pattern {id}). Không có global prefix (main.ts TS).
// Route pattern khớp 120 route đã inventory từ TS gateway.

func (h *Handler) Routes() *http.ServeMux {
	m := http.NewServeMux()
	// Middleware: CORS + security headers (TS: cors + helmet).
	m.HandleFunc("/", corsWrap(h.appRoot))

	// ---- app / health ----
	m.HandleFunc("GET /health", corsWrap(h.appHealth))
	m.HandleFunc("GET /health/circuit-breakers", corsWrap(h.appHealthCircuitBreakers))

	// ---- auth ----
	m.HandleFunc("POST /auth/register", corsWrap(h.authRegister))
	m.HandleFunc("POST /auth/login", corsWrap(h.authLogin))
	m.HandleFunc("POST /auth/login-google", corsWrap(h.authLoginWithGoogle))
	m.HandleFunc("POST /auth/verify-otp", corsWrap(h.authVerifyOtp))
	m.HandleFunc("POST /auth/logout", corsWrap(h.authLogout))
	m.HandleFunc("POST /auth/refresh", corsWrap(h.authRefresh))
	m.HandleFunc("POST /auth/request-reset-password", corsWrap(h.authRequestResetPassword))
	m.HandleFunc("POST /auth/reset-password", corsWrap(h.authResetPassword))
	m.HandleFunc("GET /auth/ban", corsWrap(h.authGetBan))
	m.HandleFunc("POST /auth/change-password", corsWrap(h.authChangePassword))
	m.HandleFunc("POST /auth/change-email", corsWrap(h.authChangeEmail))
	m.HandleFunc("POST /auth/change-avatar", corsWrap(h.authChangeAvatar))
	m.HandleFunc("POST /auth/change-role-partner", corsWrap(h.authChangeRolePartner))
	m.HandleFunc("GET /auth/profile", corsWrap(h.authProfile))
	m.HandleFunc("GET /auth/all-user", corsWrap(h.authGetAllUser))

	// ---- user ----
	m.HandleFunc("GET /user/profile", corsWrap(h.userProfile))
	m.HandleFunc("POST /user/save-game", corsWrap(h.userSaveGame))
	m.HandleFunc("GET /user/balance-web", corsWrap(h.userBalanceWeb))
	m.HandleFunc("POST /user/add-vang-web", corsWrap(h.userAddVangWeb))
	m.HandleFunc("POST /user/add-ngoc-web", corsWrap(h.userAddNgocWeb))
	m.HandleFunc("POST /user/use-vang-web", corsWrap(h.userUseVangWeb))
	m.HandleFunc("POST /user/use-ngoc-web", corsWrap(h.userUseNgocWeb))
	m.HandleFunc("POST /user/add-item-web", corsWrap(h.userAddItemWeb))
	m.HandleFunc("POST /user/use-item-web", corsWrap(h.userUseItemWeb))
	m.HandleFunc("GET /user/item-web", corsWrap(h.userItemWeb))
	m.HandleFunc("GET /user/top10-sucmanh", corsWrap(h.userTop10SucManh))
	m.HandleFunc("GET /user/top10-vang", corsWrap(h.userTop10Vang))

	// ---- item ----
	m.HandleFunc("GET /item/user-items", corsWrap(h.itemUserItems))
	m.HandleFunc("POST /item/add-items", corsWrap(h.itemAddItems))
	m.HandleFunc("POST /item/add-item", corsWrap(h.itemAddItem))
	m.HandleFunc("POST /item/by-uuids", corsWrap(h.itemGetByUuids))

	// ---- detu ----
	m.HandleFunc("POST /detu/save-game", corsWrap(h.detuSaveGame))
	m.HandleFunc("POST /detu/create", corsWrap(h.detuCreate))
	m.HandleFunc("GET /detu/get", corsWrap(h.detuGet))

	// ---- pay ----
	m.HandleFunc("GET /pay/pay", corsWrap(h.payGetPay))
	m.HandleFunc("POST /pay/create-pay", corsWrap(h.payCreatePay))
	m.HandleFunc("GET /pay/qr", corsWrap(h.payGetQr))

	// ---- finance ----
	m.HandleFunc("GET /finance/by-user", corsWrap(h.financeByUser))
	m.HandleFunc("GET /finance/all-record", corsWrap(h.financeAllRecord))
	m.HandleFunc("GET /finance/system-cash-flow", corsWrap(h.financeSystemCashFlow))

	// ---- game-data ----
	m.HandleFunc("GET /game-data/map", corsWrap(h.gdGetAllMap))
	m.HandleFunc("GET /game-data/map/npcs", corsWrap(h.gdGetNpcTheoMap))
	// Offline: proxy HTTP sang game-data :3007 (waypoints, NPC offline, mobs)
	m.HandleFunc("GET /game-data/map/waypoints", corsWrap(h.gdProxyOffline))
	m.HandleFunc("GET /game-data/map/npcs/offline", corsWrap(h.gdProxyOffline))
	m.HandleFunc("GET /game-data/map/mobs", corsWrap(h.gdProxyOffline))
	m.HandleFunc("GET /game-data/npc-base", corsWrap(h.gdGetAllNpcBase))
	m.HandleFunc("POST /game-data/npc-spawn", corsWrap(h.gdThemNpcSpawn))
	m.HandleFunc("PATCH /game-data/npc-spawn", corsWrap(h.gdSuaNpcSpawn))
	m.HandleFunc("DELETE /game-data/npc-spawn", corsWrap(h.gdXoaNpcSpawn))
	m.HandleFunc("GET /game-data/npc-shop", corsWrap(h.gdGetShopTheoNpc))
	m.HandleFunc("POST /game-data/npc-shop", corsWrap(h.gdThemShopItem))
	m.HandleFunc("PATCH /game-data/npc-shop", corsWrap(h.gdSuaShopItem))
	m.HandleFunc("DELETE /game-data/npc-shop", corsWrap(h.gdXoaShopItem))
	m.HandleFunc("GET /game-data/item-base", corsWrap(h.gdGetAllItemBase))
	m.HandleFunc("GET /game-data/music", corsWrap(h.gdGetAllMusic))
	m.HandleFunc("POST /game-data/music", corsWrap(h.gdThemMusic))
	m.HandleFunc("PATCH /game-data/music", corsWrap(h.gdSuaMusic))
	m.HandleFunc("DELETE /game-data/music", corsWrap(h.gdXoaMusic))

	// ---- social_network ----
	m.HandleFunc("POST /social_network/add-friend", corsWrap(h.socialAddFriend))
	m.HandleFunc("GET /social_network/sent-friend", corsWrap(h.socialSentFriend))
	m.HandleFunc("GET /social_network/incoming-friend", corsWrap(h.socialIncomingFriend))
	m.HandleFunc("POST /social_network/accept-friend", corsWrap(h.socialAcceptFriend))
	m.HandleFunc("POST /social_network/reject-friend", corsWrap(h.socialRejectFriend))
	m.HandleFunc("GET /social_network/all-friend", corsWrap(h.socialAllFriend))
	m.HandleFunc("POST /social_network/unfriend", corsWrap(h.socialUnfriend))
	m.HandleFunc("POST /social_network/block-user", corsWrap(h.socialBlockUser))
	m.HandleFunc("POST /social_network/create-comment", corsWrap(h.socialCreateComment))
	m.HandleFunc("GET /social_network/all-comment", corsWrap(h.socialGetAllComment))
	m.HandleFunc("POST /social_network/update-comment", corsWrap(h.socialUpdateComment))
	m.HandleFunc("DELETE /social_network/delete-comment", corsWrap(h.socialDeleteComment))
	m.HandleFunc("POST /social_network/like-comment", corsWrap(h.socialLikeComment))
	m.HandleFunc("POST /social_network/unlike-comment", corsWrap(h.socialUnlikeComment))
	m.HandleFunc("POST /social_network/notification", corsWrap(h.socialCreateNotification))
	m.HandleFunc("GET /social_network/notification", corsWrap(h.socialGetNotification))

	// ---- admin ----
	m.HandleFunc("PATCH /admin/change-role", corsWrap(h.adminChangeRole))
	m.HandleFunc("POST /admin/ban-user", corsWrap(h.adminBanUser))
	m.HandleFunc("POST /admin/unban-user", corsWrap(h.adminUnbanUser))
	m.HandleFunc("PATCH /admin/update-balance", corsWrap(h.adminUpdateBalance))
	m.HandleFunc("POST /admin/add-item-web", corsWrap(h.adminAddItemWeb))
	m.HandleFunc("POST /admin/use-item-web", corsWrap(h.adminUseItemWeb))
	m.HandleFunc("POST /admin/create-de-tu", corsWrap(h.adminCreateDeTu))
	m.HandleFunc("PATCH /admin/update-money", corsWrap(h.adminUpdateMoney))
	m.HandleFunc("PATCH /admin/update-status", corsWrap(h.adminUpdateStatus))
	m.HandleFunc("GET /admin/all-account-buyer", corsWrap(h.adminGetAllAccountBuyer))

	// ---- cashier ----
	m.HandleFunc("POST /cashier/create-withdraw", corsWrap(h.cashierCreateWithdraw))
	m.HandleFunc("GET /cashier/user-withdraw", corsWrap(h.cashierUserWithdraw))
	m.HandleFunc("GET /cashier/all-withdraw", corsWrap(h.cashierAllWithdraw))
	m.HandleFunc("POST /cashier/approve-withdraw", corsWrap(h.cashierApproveWithdraw))
	m.HandleFunc("POST /cashier/reject-withdraw", corsWrap(h.cashierRejectWithdraw))

	// ---- editor ----
	m.HandleFunc("POST /editor/create-post", corsWrap(h.editorCreatePost))
	m.HandleFunc("GET /editor/all-posts", corsWrap(h.editorGetAllPosts))
	m.HandleFunc("GET /editor/post/{id}", corsWrap(h.editorGetPostById))
	m.HandleFunc("PATCH /editor/update-post", corsWrap(h.editorUpdatePost))
	m.HandleFunc("DELETE /editor/delete-post", corsWrap(h.editorDeletePost))
	m.HandleFunc("POST /editor/lock-post", corsWrap(h.editorLockPost))
	m.HandleFunc("POST /editor/unlock-post", corsWrap(h.editorUnlockPost))
	m.HandleFunc("GET /editor/posts-by-editor", corsWrap(h.editorGetPostsByEditor))

	// ---- partner ----
	m.HandleFunc("POST /partner/create-account-sell", corsWrap(h.partnerCreateAccountSell))
	m.HandleFunc("GET /partner/confirm-sell", corsWrap(h.partnerConfirmSell))
	m.HandleFunc("PATCH /partner/update-account-sell", corsWrap(h.partnerUpdateAccountSell))
	m.HandleFunc("DELETE /partner/delete-account-sell", corsWrap(h.partnerDeleteAccountSell))
	m.HandleFunc("GET /partner/all-account-sell", corsWrap(h.partnerGetAllAccountSell))
	m.HandleFunc("GET /partner/accounts-by-partner", corsWrap(h.partnerGetAccountsByPartner))
	m.HandleFunc("GET /partner/account/{id}", corsWrap(h.partnerGetAccountById))
	m.HandleFunc("POST /partner/buy-account", corsWrap(h.partnerBuyAccount))
	m.HandleFunc("GET /partner/all-account-buyer", corsWrap(h.partnerGetAllAccountBuyer))

	// ---- player_manager ----
	m.HandleFunc("GET /player_manager/profile/{id}", corsWrap(h.pmProfile))
	m.HandleFunc("GET /player_manager/user-items", corsWrap(h.pmUserItems))
	m.HandleFunc("GET /player_manager/de-tu", corsWrap(h.pmDeTu))
	m.HandleFunc("GET /player_manager/pay", corsWrap(h.pmPay))
	m.HandleFunc("POST /player_manager/send-email", corsWrap(h.pmSendEmail))
	m.HandleFunc("POST /player_manager/temporary-ban", corsWrap(h.pmTemporaryBan))
	m.HandleFunc("POST /player_manager/unban/{userId}", corsWrap(h.pmUnban))
	m.HandleFunc("GET /player_manager/temporary-ban-all", corsWrap(h.pmTemporaryBanAll))

	// ---- game (status) ----
	m.HandleFunc("GET /game/status", corsWrap(h.gameStatus))
	m.HandleFunc("POST /game/play", corsWrap(h.gamePlay))

	// ---- chat: WebSocket defer — REST trả 501 ----
	m.HandleFunc("GET /chat/", corsWrap(h.chatNotImplemented))
	m.HandleFunc("POST /chat/", corsWrap(h.chatNotImplemented))

	return m
}

// corsWrap: CORS + helmet headers cơ bản (TS: cors() + helmet()).
// Chấp nhận mọi origin như TS (CORS mở — prod nên thu hẹp, xem PORTING.md).
func corsWrap(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, x-platform")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}

var _ = strings.TrimSpace
