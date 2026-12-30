package user

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// service là implementation của Service. Constructor trả về interface.
type service struct {
	repo     Repository
	pay      PayClient
	redisDel RedisDel
	log      *slog.Logger
}

func NewService(repo Repository, pay PayClient, redisDel RedisDel, log *slog.Logger) Service {
	return &service{repo: repo, pay: pay, redisDel: redisDel, log: log}
}

const (
	defaultAvatar = "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcQ_kwJh8vqmnSIbpOpY3sAGdIP4B7gEUnnYrQ&s"
	defaultMap    = "Nhà Gôhan"
)

// Register mirror TS: đã tồn tại (existsByAuthId) → coi như thành công,
// idempotent. Giá trị khởi tạo: vang 1000, ngoc 20, sucManh 2000,
// vangNapTuWeb/ngocNapTuWeb 0, daVaoTaiKhoanLanDau=false, coDeTu=false,
// x=100, y=175, mapHienTai="Nhà Gôhan", gameName fallback "user".
func (s *service) Register(ctx context.Context, authID int32, gameName string) error {
	exists, err := s.repo.ExistsByAuthId(ctx, authID)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	if gameName == "" {
		gameName = "user"
	}
	stats := &GameStats{
		Vang: 1000, Ngoc: 20, SucManh: 2000,
		VangNapTuWeb: 0, NgocNapTuWeb: 0,
		DaVaoTaiKhoanLanDau: false, CoDeTu: false,
	}
	pos := &Position{X: 100, Y: 175, MapHienTai: defaultMap}
	u := &User{AuthID: authID, GameName: gameName, AvatarURL: defaultAvatar, Stats: stats, Position: pos}
	if err := s.repo.Register(ctx, u, stats, pos); err != nil {
		return err
	}
	// Fast path: gọi pay ngay, không chờ cron. Không block response về auth.
	// Lỗi chỉ được log — cron pollCreatePayOutbox sẽ retry.
	go func() {
		if err := s.HandlePayCreate(context.Background(), authID); err != nil {
			s.log.Warn("[pay] fast path fail", "userId", authID, "err", err)
		}
	}()
	return nil
}

func (s *service) GetProfile(ctx context.Context, authID int32) (*User, error) {
	u, err := s.repo.FindByAuthIdFull(ctx, authID)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrUserNotFound
	}
	return u, nil
}

// SaveGame mirror TS: copy vang/ngoc/sucManh/x/y/mapHienTai/coDeTu,
// daVaoTaiKhoanLanDau chỉ set true lần đầu (không bao giờ reset về false).
// DEL dirty flag sau khi write DB thành công.
func (s *service) SaveGame(ctx context.Context, u *User) error {
	found, err := s.repo.FindByAuthIdWithStatsAndPosition(ctx, u.AuthID)
	if err != nil {
		return err
	}
	if found == nil {
		return ErrUserNotFound
	}
	found.Stats.Vang = u.Stats.Vang
	found.Stats.Ngoc = u.Stats.Ngoc
	found.Stats.SucManh = u.Stats.SucManh
	found.Stats.CoDeTu = u.Stats.CoDeTu
	if !found.Stats.DaVaoTaiKhoanLanDau {
		found.Stats.DaVaoTaiKhoanLanDau = true
	}
	found.Position.X = float64(u.Position.X)
	found.Position.Y = float64(u.Position.Y)
	found.Position.MapHienTai = u.Position.MapHienTai
	if err := s.repo.Save(ctx, found); err != nil {
		return err
	}
	if s.redisDel != nil {
		if err := s.redisDel(ctx, fmt.Sprintf("dirty:%d", u.AuthID)); err != nil {
			s.log.Warn("redis del dirty flag fail", "authId", u.AuthID, "err", err)
		}
	}
	return nil
}

func (s *service) mustStats(ctx context.Context, authID int32) (*User, error) {
	u, err := s.repo.FindByAuthIdWithStats(ctx, authID)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrUserNotFound
	}
	return u, nil
}

func (s *service) GetBalance(ctx context.Context, authID int32) (*GameStats, error) {
	u, err := s.mustStats(ctx, authID)
	if err != nil {
		return nil, err
	}
	return u.Stats, nil
}

// UseVangNapTuWeb: amount == 0 → lỗi; thiếu → lỗi kèm số hiện có.
func (s *service) UseVangNapTuWeb(ctx context.Context, authID int32, amount int64) (*GameStats, error) {
	u, err := s.mustStats(ctx, authID)
	if err != nil {
		return nil, err
	}
	if amount == 0 {
		return nil, fmt.Errorf("vàng bị trừ phải > 0")
	}
	if u.Stats.VangNapTuWeb < amount {
		return nil, fmt.Errorf("Không đủ vàng nạp, vàng nạp hiện có: %d", u.Stats.VangNapTuWeb)
	}
	u.Stats.VangNapTuWeb -= amount
	if err := s.repo.Save(ctx, u); err != nil {
		return nil, err
	}
	return u.Stats, nil
}

func (s *service) UseNgocNapTuWeb(ctx context.Context, authID int32, amount int64) (*GameStats, error) {
	u, err := s.mustStats(ctx, authID)
	if err != nil {
		return nil, err
	}
	if amount == 0 {
		return nil, fmt.Errorf("ngọc bị trừ phải > 0")
	}
	if u.Stats.NgocNapTuWeb < amount {
		return nil, fmt.Errorf("Không đủ ngọc nạp, ngọc nạp hiện có: %d", u.Stats.NgocNapTuWeb)
	}
	u.Stats.NgocNapTuWeb -= amount
	if err := s.repo.Save(ctx, u); err != nil {
		return nil, err
	}
	return u.Stats, nil
}

func (s *service) UpdateBalance(ctx context.Context, authID int32, typ string, amount int64) (*GameStats, error) {
	u, err := s.mustStats(ctx, authID)
	if err != nil {
		return nil, err
	}
	switch typ {
	case "vangNapTuWeb":
		u.Stats.VangNapTuWeb = amount
	case "ngocNapTuWeb":
		u.Stats.NgocNapTuWeb = amount
	default:
		return nil, ErrInvalidBalanceType
	}
	if err := s.repo.Save(ctx, u); err != nil {
		return nil, err
	}
	return u.Stats, nil
}

func (s *service) AddVangNapTuWeb(ctx context.Context, authID int32, amount int64) (*GameStats, error) {
	u, err := s.mustStats(ctx, authID)
	if err != nil {
		return nil, err
	}
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}
	u.Stats.VangNapTuWeb += amount
	if err := s.repo.Save(ctx, u); err != nil {
		return nil, err
	}
	return u.Stats, nil
}

func (s *service) AddNgocNapTuWeb(ctx context.Context, authID int32, amount int64) (*GameStats, error) {
	u, err := s.mustStats(ctx, authID)
	if err != nil {
		return nil, err
	}
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}
	u.Stats.NgocNapTuWeb += amount
	if err := s.repo.Save(ctx, u); err != nil {
		return nil, err
	}
	return u.Stats, nil
}

func (s *service) GetTop10BySucManh(ctx context.Context) ([]TopEntry, error) {
	return s.repo.Top10BySucManh(ctx)
}
func (s *service) GetTop10ByVang(ctx context.Context) ([]TopEntry, error) {
	return s.repo.Top10ByVang(ctx)
}

var itemPrices = map[int32]int64{
	1: 10000, 2: 20000, 3: 30000, 4: 40000, 5: 50000, 6: 60000, 7: 70000,
}

// AddItemWeb: kiểm tra pay balance trước; item + outbox trong 1 transaction;
// fast-path trừ tiền không block response.
func (s *service) AddItemWeb(ctx context.Context, authID int32, itemID int32) (string, error) {
	if authID == 0 || itemID == 0 {
		return "", ErrInvalidRequest
	}
	u, err := s.repo.FindByAuthIdWithItems(ctx, authID)
	if err != nil {
		return "", err
	}
	if u == nil {
		return "", ErrUserNotFound
	}
	balance, err := s.pay.GetPayBalance(ctx, u.AuthID)
	if err != nil {
		return "", err
	}
	price := itemPrices[itemID] // TS: itemPrices[itemId] ?? 0
	if price > balance {
		return "", ErrInsufficientBalance
	}
	savedID, err := s.repo.InsertWebItemAndOutbox(ctx, u, itemID, price)
	if err != nil {
		return "", err
	}
	// Fast path trừ tiền, lỗi đã được log trong handler, cron sẽ lo.
	go func() {
		if err := s.HandleBuyItemPayment(context.Background(), BuyItemPayload{
			UserID: u.AuthID, Amount: -price,
			IdempotencyKey: fmt.Sprintf("MUA_ITEM:%d", savedID),
		}); err != nil {
			s.log.Warn("[buy-item] fast path fail", "err", err)
		}
	}()
	return fmt.Sprintf("Đã thêm item %d cho user %d", itemID, authID), nil
}

func (s *service) GetItemsWeb(ctx context.Context, authID int32) ([]*WebItem, error) {
	u, err := s.repo.FindByAuthIdWithItems(ctx, authID)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrUserNotFound
	}
	return u.Items, nil
}

func (s *service) UseItemWeb(ctx context.Context, authID int32, itemIDs []int32) error {
	u, err := s.repo.FindByAuthIdWithItems(ctx, authID)
	if err != nil {
		return err
	}
	if u == nil {
		return ErrUserNotFound
	}
	requested := map[int32]int{}
	for _, id := range itemIDs {
		requested[id]++
	}
	var toDelete []int64
	for itemID, count := range requested {
		var matching []*WebItem
		for _, it := range u.Items {
			if it.ItemID == int64(itemID) {
				matching = append(matching, it)
			}
		}
		if len(matching) < count {
			return fmt.Errorf("User không đủ item %d: cần %d, có %d", itemID, count, len(matching))
		}
		for _, r := range matching[:count] {
			toDelete = append(toDelete, r.ID)
		}
	}
	if len(toDelete) > 0 {
		if err := s.repo.DeleteWebItemsByIDs(ctx, toDelete); err != nil {
			return err
		}
	}
	return nil
}

func (s *service) GetPosition(ctx context.Context, userID int32) (*Position, string, error) {
	pos, err := s.repo.GetPositionByUserID(ctx, userID)
	if err != nil {
		return nil, "", err
	}
	if pos == nil {
		return nil, "", ErrPositionNotFound
	}
	u, err := s.repo.FindByAuthIdWithStatsAndPosition(ctx, userID)
	if err != nil {
		return nil, "", err
	}
	gameName := ""
	if u != nil {
		gameName = u.GameName
	}
	return pos, gameName, nil
}

func (s *service) SavePosition(ctx context.Context, userID int32, x, y int32, mapName string) error {
	pos, err := s.repo.GetPositionByUserID(ctx, userID)
	if err != nil {
		return err
	}
	if pos == nil {
		return ErrPositionNotFound
	}
	pos.X = float64(x)
	pos.Y = float64(y)
	pos.MapHienTai = mapName
	return s.repo.SavePositionByUserID(ctx, pos)
}

func (s *service) UpdateAvatar(ctx context.Context, authID int32, avatarURL string) error {
	return s.repo.UpdateAvatar(ctx, authID, avatarURL)
}

// HandlePayCreate mirror @OnEvent('pay.create'): thành công → DONE;
// ALREADY_EXISTS → DONE luôn; lỗi khác → log, cron retry.
func (s *service) HandlePayCreate(ctx context.Context, userID int32) error {
	if s.pay == nil {
		return fmt.Errorf("pay client not configured")
	}
	if err := s.pay.CreatePay(ctx, userID); err != nil {
		if status.Code(err) == codes.AlreadyExists {
			return s.repo.MarkCreatePayDoneByUserID(ctx, userID)
		}
		return err
	}
	return s.repo.MarkCreatePayDoneByUserID(ctx, userID)
}

func (s *service) HandleBuyItemPayment(ctx context.Context, payload BuyItemPayload) error {
	if s.pay == nil {
		return fmt.Errorf("pay client not configured")
	}
	if err := s.pay.UpdateMoney(ctx, payload.UserID, payload.Amount, payload.IdempotencyKey); err != nil {
		return err
	}
	return s.repo.MarkBuyItemDoneByKey(ctx, payload.IdempotencyKey)
}

func backoff(retries int) time.Duration {
	return time.Duration(math.Pow(2, float64(min(retries, 10)))) * 5 * time.Second
}

// PollCreatePayOutbox mirror @Cron(EVERY_5_SECONDS): claim PENDING→PROCESSING,
// lỗi khác ALREADY_EXISTS → PENDING + retries++ + backoff 2^min(retries,10)*5s.
// Không có FAILED — retry mãi.
func (s *service) PollCreatePayOutbox(ctx context.Context) error {
	events, err := s.repo.ListPendingCreatePay(ctx, 20)
	if err != nil {
		return err
	}
	for _, ev := range events {
		claimed, err := s.repo.ClaimCreatePay(ctx, ev.ID)
		if err != nil || !claimed {
			continue
		}
		if err := s.pay.CreatePay(ctx, ev.Payload.UserID); err != nil {
			if status.Code(err) == codes.AlreadyExists {
				_ = s.repo.MarkCreatePayDoneByID(ctx, ev.ID)
				continue
			}
			_ = s.repo.MarkCreatePayRetry(ctx, ev.ID, ev.Retries+1,
				time.Now().Add(backoff(ev.Retries)), err.Error())
			s.log.Warn("[pay] retry", "retries", ev.Retries+1, "userId", ev.Payload.UserID)
			if ev.Retries >= 10 {
				s.log.Error("[pay] CRITICAL retry — Pay Service có vấn đề?",
					"retries", ev.Retries, "userId", ev.Payload.UserID, "err", err.Error())
			}
			continue
		}
		_ = s.repo.MarkCreatePayDoneByID(ctx, ev.ID)
	}
	return nil
}

func (s *service) PollBuyItemOutbox(ctx context.Context) error {
	events, err := s.repo.ListPendingBuyItem(ctx, 20)
	if err != nil {
		return err
	}
	for _, ev := range events {
		claimed, err := s.repo.ClaimBuyItem(ctx, ev.ID)
		if err != nil || !claimed {
			continue
		}
		if err := s.pay.UpdateMoney(ctx, ev.Payload.UserID, ev.Payload.Amount, ev.Payload.IdempotencyKey); err != nil {
			_ = s.repo.MarkBuyItemRetry(ctx, ev.ID, ev.Retries+1,
				time.Now().Add(backoff(ev.Retries)), err.Error())
			s.log.Warn("[buy-item] retry", "retries", ev.Retries+1, "key", ev.Payload.IdempotencyKey)
			if ev.Retries >= 10 {
				s.log.Error("[buy-item] CRITICAL retry — Pay Service có vấn đề?",
					"retries", ev.Retries, "key", ev.Payload.IdempotencyKey, "err", err.Error())
			}
			continue
		}
		_ = s.repo.MarkBuyItemDoneByID(ctx, ev.ID)
	}
	return nil
}

// RecoverStuckProcessing: cả 2 outbox, PROCESSING quá 5 phút → PENDING.
func (s *service) RecoverStuckProcessing(ctx context.Context) error {
	threshold := time.Now().Add(-5 * time.Minute)
	if err := s.repo.RecoverStuckCreatePay(ctx, threshold); err != nil {
		return err
	}
	return s.repo.RecoverStuckBuyItem(ctx, threshold)
}
