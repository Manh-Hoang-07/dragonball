package monster

import (
	"encoding/json"
	"log/slog"
	"math"
	"math/rand"
	"sync"
	"time"
)

// Manager giữ toàn bộ quái sống trong bộ nhớ, theo map.
// Phase 1: dữ liệu từ seed tĩnh (data.go), không đọc DB.
// AI: đuổi player gần nhất trong tầm Aggro (chỉ theo trục X, bám Y đất),
// quay về điểm spawn khi không có ai, đánh trúng khi đủ gần.
// HP player cũng giữ ở đây (server-authoritative): quái trừ HP, client
// đồng bộ HpHienTai theo player_hit / player_hp_sync.
type Manager struct {
	log        *slog.Logger
	broadcast  func(mapID string, data []byte)
	playersFor func(mapID string) []PlayerPos
	sendToUser func(userID int32, data []byte) // gửi 1 message về đúng 1 player

	mu       sync.RWMutex
	byMap    map[string]map[string]*Monster
	byID     map[string]*Monster
	nextID   int
	lastHit  map[int32]time.Time // chống spam: 1 user 1 đòn / 300ms
	playerHP map[int32]*playerHPState
}

const (
	// HP player khi vào map đầu tiên (khớp NhanVat.HpNhanVat mặc định
	// 500000, bắt đầu ở 50% như client). Hồi sinh thì đầy HP.
	DefaultPlayerMaxHP = 500000.0
	DefaultPlayerHP    = 250000.0
	// Quái đánh trúng khi cách player <= MeleeRange (px, khoảng cách Euclid).
	MeleeRange = 36.0
	// Mỗi con quái tối đa 1 đòn / AttackCooldown.
	AttackCooldown = 1200 * time.Millisecond
	// Player chết -> hồi sinh sau PlayerRespawnS giây.
	PlayerRespawnS = 10
	// Base.Attack trong data.go là thang nhỏ (8..130) so với HP player
	// 500k. Phase 1 nhân thêm để đòn đánh có thể nhìn thấy trên thanh HP;
	// cân lại khi có bảng chỉ số thật.
	playerDamageScale = 200.0
)

type playerHPState struct {
	HP     float64
	MaxHP  float64
	Dead   bool
	DeadAt time.Time
}

type PlayerPos struct {
	UserID int32
	X      float64
	Y      float64
}

type Monster struct {
	ID    string
	Base  Base
	MapID string

	SpawnX, SpawnY float64
	X, Y           float64
	HP             float64
	Alive          bool
	DeadAt         time.Time
	TargetUserID   int32
	LastBroadcast  time.Time
	LastAttackAt   time.Time
}

func NewManager(log *slog.Logger, broadcast func(mapID string, data []byte), sendToUser func(userID int32, data []byte), playersFor func(mapID string) []PlayerPos) *Manager {
	return &Manager{
		log:        log,
		broadcast:  broadcast,
		playersFor: playersFor,
		sendToUser: sendToUser,
		byMap:      make(map[string]map[string]*Monster),
		byID:       make(map[string]*Monster),
		nextID:     1,
		lastHit:    make(map[int32]time.Time),
		playerHP:   make(map[int32]*playerHPState),
	}
}

// EnsurePlayer tạo HP cho player lần đầu (HP = 50% max). Gọi khi xin
// snapshot hoặc khi PlayerMove tới. Không reset HP nếu đã có.
func (m *Manager) EnsurePlayer(userID int32) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.playerHP[userID]; !ok {
		m.playerHP[userID] = &playerHPState{HP: DefaultPlayerHP, MaxHP: DefaultPlayerMaxHP}
	}
}

// SyncPlayerHPBytes trả trạng thái HP hiện tại của player, gửi về chính họ.
func (m *Manager) SyncPlayerHPBytes(userID int32) []byte {
	m.EnsurePlayer(userID)
	m.mu.RLock()
	st := m.playerHP[userID]
	view := PlayerHPView{UserID: userID, HP: st.HP, MaxHP: st.MaxHP, Dead: st.Dead}
	m.mu.RUnlock()
	data, err := json.Marshal(EventEnvelope{Type: TypePlayerSync, UserID: userID, PlayerHP: &view})
	if err != nil {
		m.log.Warn("marshal player hp sync failed", "err", err)
		return nil
	}
	return data
}

// safeMaps: map an toàn, không bao giờ spawn quái (nhà).
var safeMaps = map[string]bool{
	"Nhà Gôhan": true,
	"Nhà Broly": true,
}

// EnsureMap spawn toàn bộ quái của map nếu chưa có. Gọi khi player vào map.
// Map an toàn (nhà) thì ghi nhận rỗng để không spawn lại, và client nhận
// snapshot rỗng thay vì quái.
func (m *Manager) EnsureMap(mapID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.byMap[mapID]; ok {
		return
	}
	if safeMaps[mapID] {
		m.byMap[mapID] = make(map[string]*Monster)
		return
	}
	room := make(map[string]*Monster)
	for _, s := range Spawns {
		if s.MapID != mapID {
			continue
		}
		b, ok := baseByID(s.BaseID)
		if !ok {
			m.log.Warn("monster spawn references unknown base", "baseId", s.BaseID, "mapId", mapID)
			continue
		}
		id := "m" + itoa(m.nextID)
		m.nextID++
		mo := &Monster{
			ID:    id,
			Base:  b,
			MapID: mapID,
			SpawnX: float64(s.X), SpawnY: float64(s.Y),
			X: float64(s.X), Y: float64(s.Y),
			HP:    b.HP,
			Alive: true,
		}
		room[id] = mo
		m.byID[id] = mo
	}
	m.byMap[mapID] = room
	m.log.Info("monster map spawned", "mapId", mapID, "count", len(room))
}

func (m *Manager) Snapshot(mapID string) []*MonsterView {
	m.EnsureMap(mapID)
	m.mu.RLock()
	defer m.mu.RUnlock()
	room := m.byMap[mapID]
	out := make([]*MonsterView, 0, len(room))
	for _, mo := range room {
		out = append(out, mo.view())
	}
	return out
}

// SnapshotBytes trả snapshot dạng JSON text để gửi về 1 conn duy nhất.
func (m *Manager) SnapshotBytes(mapID string) []byte {
	env := EventEnvelope{Type: TypeSnapshot, MapID: mapID, Snapshot: &SnapshotPayload{Monsters: m.Snapshot(mapID)}}
	data, err := json.Marshal(env)
	if err != nil {
		m.log.Warn("marshal monster snapshot failed", "err", err)
		return nil
	}
	return data
}

// Attack xử lý 1 đòn đánh. Trả nil khi đòn không hợp lệ (quái chết, quá xa,
// spam). Server tính lại dame, không tin client.
func (m *Manager) Attack(userID int32, mapID string, a *AttackPayload) *CombatPayload {
	if a == nil || a.MonsterID == "" {
		return nil
	}
	return m.dealDamage(userID, mapID, a.MonsterID, a.X, a.Y, a.DamageRaw,
		func(mo *Monster) float64 { return mo.Base.AttackRng })
}

// SkillAttack xử lý 1 đòn skill. Hệ số dame theo bảng, tầm theo slot.
// Trả nil khi skill không gây sát thương (slot 3/4/6/7/9 theo bảng) hoặc
// đòn không hợp lệ. Client tự biết hiệu ứng, server chỉ tính dame.
// Slot 5 (Tự phát nổ) là AoE: đánh tất cả quái sống trong tầm 260, trả
// kết quả của đòn trúng quái gần nhất (client tự vẽ nổ + floater cho từng
// quái qua broadcastUpdate HP); không dùng spam-gate chung với đòn thường
// vì nổ có cooldown 120s phía client, tránh bị nuốt khi spam skill 1/2.
func (m *Manager) SkillAttack(userID int32, mapID string, s *SkillAttackPayload) *CombatPayload {
	if s == nil {
		return nil
	}
	if s.Slot == 5 {
		return m.explode(userID, mapID, s)
	}
	mult, rng, ok := skillSpec(s.Slot)
	if !ok {
		return nil
	}
	// Không chỉ định quái thì lấy quái sống gần nhất trong tầm skill.
	monsterID := s.MonsterID
	if monsterID == "" {
		m.mu.RLock()
		var best *Monster
		bestD := math.MaxFloat64
		for _, mo := range m.byMap[mapID] {
			if !mo.Alive {
				continue
			}
			if d := math.Hypot(s.X-mo.X, s.Y-mo.Y); d <= rng && d < bestD {
				bestD, best = d, mo
			}
		}
		if best != nil {
			monsterID = best.ID
		}
		m.mu.RUnlock()
	}
	if monsterID == "" {
		return nil
	}
	return m.dealDamage(userID, mapID, monsterID, s.X, s.Y, s.DamageRaw*mult,
		func(*Monster) float64 { return rng })
}

// explode: skill 5 "Tự phát nổ" — AoE tầm 260, hệ số 5.0, đánh mọi quái
// sống trong tầm. Trả CombatPayload của quái gần nhất để client hiện
// floater chính; các quái khác chỉ nhận broadcastUpdate HP. Không dùng
// m.lastHit (spam-gate 300ms) vì nổ tự có cooldown 120s ở client.
func (m *Manager) explode(userID int32, mapID string, s *SkillAttackPayload) *CombatPayload {
	const rng = 260.0
	const mult = 5.0
	now := time.Now()
	m.mu.Lock()
	var targets []*Monster
	var best *Monster
	bestD := math.MaxFloat64
	for _, mo := range m.byMap[mapID] {
		if !mo.Alive {
			continue
		}
		if d := math.Hypot(s.X-mo.X, s.Y-mo.Y); d <= rng {
			targets = append(targets, mo)
			if d < bestD {
				bestD, best = d, mo
			}
		}
	}
	if len(targets) == 0 {
		m.mu.Unlock()
		return nil
	}
	m.lastHit[userID] = now
	type hit struct {
		mo     *Monster
		dmg    float64
		killed bool
	}
	var hits []hit
	for _, mo := range targets {
		dmg := math.Min(math.Max(s.DamageRaw*mult, 1), 5000)
		dmg *= 0.9 + rand.Float64()*0.2
		mo.HP -= dmg
		mo.TargetUserID = userID
		killed := mo.HP <= 0
		if killed {
			mo.HP = 0
			mo.Alive = false
			mo.DeadAt = now
			mo.TargetUserID = 0
		}
		hits = append(hits, hit{mo, dmg, killed})
	}
	m.mu.Unlock()
	for _, h := range hits {
		m.broadcastUpdate(h.mo)
	}
	var result *CombatPayload
	for _, h := range hits {
		if h.mo == best {
			if h.killed {
				result = &CombatPayload{MonsterID: h.mo.ID, Damage: h.dmg, HP: 0, MaxHP: h.mo.Base.HP, Killed: true, Exp: h.mo.Base.Exp}
			} else {
				result = &CombatPayload{MonsterID: h.mo.ID, Damage: h.dmg, HP: h.mo.HP, MaxHP: h.mo.Base.HP, Killed: false}
			}
		}
	}
	return result
}

// dealDamage: kiểm tra spam/tầm, trừ HP, broadcast và trả kết quả.
// rngFor trả tầm tối đa cho đòn này (đòn thường: AttackRng của quái;
// skill: tầm của slot).
func (m *Manager) dealDamage(userID int32, mapID, monsterID string, x, y, rawDamage float64, rngFor func(*Monster) float64) *CombatPayload {
	now := time.Now()
	m.mu.Lock()
	if last, ok := m.lastHit[userID]; ok && now.Sub(last) < 300*time.Millisecond {
		m.mu.Unlock()
		return nil
	}
	mo, ok := m.byID[monsterID]
	if !ok || mo.MapID != mapID || !mo.Alive {
		m.mu.Unlock()
		return nil
	}
	dx := x - mo.X
	dy := y - mo.Y
	if math.Hypot(dx, dy) > rngFor(mo) {
		m.log.Debug("monster attack out of range", "userID", userID, "monster", mo.ID, "dist", math.Hypot(dx, dy))
		m.mu.Unlock()
		return nil
	}
	m.lastHit[userID] = now

	// Dame: lấy sức đánh client báo nhưng kẹp, cộng dao động ±10%.
	dmg := math.Min(math.Max(rawDamage, 1), 5000)
	dmg *= 0.9 + rand.Float64()*0.2
	mo.HP -= dmg
	mo.TargetUserID = userID
	killed := mo.HP <= 0
	if killed {
		mo.HP = 0
		mo.Alive = false
		mo.DeadAt = now
		mo.TargetUserID = 0
	}
	m.mu.Unlock()

	// Broadcast HP / trạng thái mới cho cả map, kể cả người vừa đánh.
	m.broadcastUpdate(mo)
	if !killed {
		return &CombatPayload{MonsterID: mo.ID, Damage: dmg, HP: mo.HP, MaxHP: mo.Base.HP, Killed: false}
	}
	return &CombatPayload{MonsterID: mo.ID, Damage: dmg, HP: 0, MaxHP: mo.Base.HP, Killed: true, Exp: mo.Base.Exp}
}

// skillSpec: hệ số dame và tầm (px) theo slot skill 1-based (SkillCatalog).
// Chỉ slot gây sát thương trực tiếp mới có entry; các slot còn lại
// (3 tái tạo, 4 biến hình, 6 huýt sáo, 7 trói, 9 khiên)
// do client tự xử lý, không gửi server. Slot 5 (Tự phát nổ) có đường
// riêng ở explode().
var skillSpecs = map[int]struct {
	mult float64
	rng  float64
}{
	1: {mult: 2.0, rng: 220}, // xd-1 Chiêu đấm Galick (cận chiến) — khớp nearestAlive(220) ở client
	2: {mult: 2.5, rng: 400}, // xd-2 Chiêu Antomic (đạn Ki) — khớp nearestAlive(400) ở client
	8: {mult: 3.5, rng: 300}, // xd-8 Cađíc liên hoàn chưởng
}

func skillSpec(slot int) (mult, rng float64, ok bool) {
	s, found := skillSpecs[slot]
	if !found {
		return 0, 0, false
	}
	return s.mult, s.rng, true
}

// Tick: hồi sinh quái chết đủ thời gian + AI đuổi player / về spawn.
// dt tính theo giây (tick interval).
func (m *Manager) Tick(now time.Time, dt float64) {
	if dt <= 0 {
		return
	}
	m.mu.Lock()
	// Hồi sinh.
	var respawned []*Monster
	for _, room := range m.byMap {
		for _, mo := range room {
			if !mo.Alive && now.Sub(mo.DeadAt) >= time.Duration(mo.Base.RespawnS)*time.Second {
				mo.Alive = true
				mo.HP = mo.Base.HP
				mo.X, mo.Y = mo.SpawnX, mo.SpawnY
				mo.TargetUserID = 0
				respawned = append(respawned, mo)
			}
		}
	}
	// Hồi sinh player chết đủ thời gian.
	var revived []int32
	for userID, st := range m.playerHP {
		if st.Dead && now.Sub(st.DeadAt) >= time.Duration(PlayerRespawnS)*time.Second {
			st.Dead = false
			st.HP = st.MaxHP
			revived = append(revived, userID)
		}
	}
	// AI chỉ tính cho map có player.
	type move struct {
		mo    *Monster
		newX  float64
		newY  float64
		moved bool
	}
	type hit struct {
		monsterID string
		userID    int32
		damage    float64
	}
	var moves []move
	var hits []hit
	for mapID, room := range m.byMap {
		players := m.playersFor(mapID)
		for _, mo := range room {
			if !mo.Alive {
				continue
			}
			// Mục tiêu: player gần nhất trong tầm Aggro (ưu tiên TargetUserID).
			var target *PlayerPos
			best := math.MaxFloat64
			for i := range players {
				p := &players[i]
				if mo.TargetUserID != 0 && p.UserID != mo.TargetUserID {
					continue
				}
				d := math.Hypot(p.X-mo.X, p.Y-mo.Y)
				if d <= mo.Base.Aggro && d < best {
					best, target = d, p
				}
			}
			if target == nil && mo.TargetUserID != 0 {
				// Player mục tiêu đã rời map: tìm lại bất kỳ ai gần nhất.
				mo.TargetUserID = 0
				best = math.MaxFloat64
				for i := range players {
					p := &players[i]
					if d := math.Hypot(p.X-mo.X, p.Y-mo.Y); d <= mo.Base.Aggro && d < best {
						best, target = d, p
					}
				}
			}
			// Game là nền đất phẳng: quái luôn bám Y đất (Y spawn). Chỉ di
			// chuyển theo trục X, không đuổi theo Y của player (player có thể
			// nhảy/bay, quái bám theo sẽ trôi khỏi mặt đất).
			newX := mo.X
			moved := false
			if target != nil {
				// Đuổi tới khi cách player khoảng 30px.
				if best > 30 {
					step := mo.Base.Speed * dt
					if step > best {
						step = best
					}
					dir := 1.0
					if target.X < mo.X {
						dir = -1
					}
					newX = mo.X + dir*step
					moved = true
				}
			} else if math.Abs(mo.SpawnX-mo.X) > 4 {
				// Về điểm spawn chậm hơn khi không có ai.
				d := math.Abs(mo.SpawnX - mo.X)
				step := mo.Base.Speed * 0.5 * dt
				if step > d {
					step = d
				}
				dir := 1.0
				if mo.SpawnX < mo.X {
					dir = -1
				}
				newX = mo.X + dir*step
				moved = true
			}
			if moved {
				mo.X = newX
			}
			// Đủ gần thì đánh trúng player. Player đã chết thì bỏ qua.
			if target != nil && best <= MeleeRange && now.Sub(mo.LastAttackAt) >= AttackCooldown {
				st := m.playerHP[target.UserID]
				if st == nil {
					st = &playerHPState{HP: DefaultPlayerHP, MaxHP: DefaultPlayerMaxHP}
					m.playerHP[target.UserID] = st
				}
				if !st.Dead {
					mo.LastAttackAt = now
					dmg := mo.Base.Attack * playerDamageScale * (0.9 + rand.Float64()*0.2)
					st.HP -= dmg
					if st.HP <= 0 {
						st.HP = 0
						st.Dead = true
						st.DeadAt = now
					}
					hits = append(hits, hit{monsterID: mo.ID, userID: target.UserID, damage: dmg})
				}
			}
			moves = append(moves, move{mo: mo, moved: moved})
		}
	}
	m.mu.Unlock()

	for _, userID := range revived {
		if data := m.SyncPlayerHPBytes(userID); len(data) > 0 && m.sendToUser != nil {
			m.sendToUser(userID, data)
		}
	}
	for _, h := range hits {
		m.mu.RLock()
		st := m.playerHP[h.userID]
		view := PlayerHitPayload{MonsterID: h.monsterID, Damage: h.damage, HP: st.HP, MaxHP: st.MaxHP, Dead: st.Dead}
		m.mu.RUnlock()
		data, err := json.Marshal(EventEnvelope{Type: TypePlayerHit, UserID: h.userID, PlayerHit: &view})
		if err != nil {
			m.log.Warn("marshal player hit failed", "err", err)
			continue
		}
		if m.sendToUser != nil {
			m.sendToUser(h.userID, data)
		}
	}

	for _, rp := range respawned {
		m.broadcastUpdate(rp)
	}
	// Giới hạn broadcast di chuyển: tối đa 10 lần/giây/con, HP thay đổi đã
	// được broadcast ngay trong Attack.
	for _, mv := range moves {
		if !mv.moved {
			continue
		}
		m.mu.Lock()
		throttle := now.Sub(mv.mo.LastBroadcast) < 100*time.Millisecond
		if !throttle {
			mv.mo.LastBroadcast = now
		}
		m.mu.Unlock()
		if !throttle {
			m.broadcastUpdate(mv.mo)
		}
	}
}

func (m *Manager) broadcastUpdate(mo *Monster) {
	if m.broadcast == nil {
		return
	}
	m.mu.RLock()
	v := mo.view()
	m.mu.RUnlock()
	data, err := json.Marshal(EventEnvelope{Type: TypeUpdate, MapID: mo.MapID, Update: v})
	if err != nil {
		m.log.Warn("marshal monster update failed", "err", err)
		return
	}
	m.broadcast(mo.MapID, data)
}

func (mo *Monster) view() *MonsterView {
	respawnLeft := 0
	if !mo.Alive {
		respawnLeft = mo.Base.RespawnS - int(time.Since(mo.DeadAt).Seconds())
		if respawnLeft < 0 {
			respawnLeft = 0
		}
	}
	return &MonsterView{
		ID: mo.ID, BaseID: mo.Base.ID, Name: mo.Base.Name,
		MapID: mo.MapID, X: mo.X, Y: mo.Y,
		SpawnX: mo.SpawnX, SpawnY: mo.SpawnY,
		HP: mo.HP, MaxHP: mo.Base.HP, Level: mo.Base.Level,
		Exp: mo.Base.Exp, IsBoss: mo.Base.IsBoss, Alive: mo.Alive,
		Sprite: mo.Base.Sprite, RespawnLeft: respawnLeft,
		ServerTime: time.Now().UnixMilli(),
	}
}

func itoa(n int) string {
	// Tránh import strconv chỉ cho 1 chỗ; số lượng quái nhỏ.
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
