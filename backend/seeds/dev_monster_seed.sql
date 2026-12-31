-- Dev seed: monster_bases / monster_spawns cho dragonball (Postgres).
-- Khớp với seed tĩnh trong backend/dragonboy-game-service-go/internal/game/monster/data.go
-- (mảng Bases/Spawns) để giai đoạn sau chỉ cần đổi Manager sang đọc DB, không
-- cần thay đổi dữ liệu. Idempotent: chạy lại an toàn.
--
-- Sprite: key sheet trong assets/quai/<key>/ (idle/run/attack/hit/death.png),
-- lấy từ D:\Source\AnPhong-App\assets\mobs, định nghĩa trong QuaiSpriteDef.
-- Spawn Y đặt đúng top mặt đất: Làng Aru 175, Đồi Hoa Cúc 175/127/223 theo
-- bậc đất; map tile dùng cao độ bề mặt tại từng cột spawn. Quái bay cao hơn
-- mặt đất 36px.
BEGIN;

INSERT INTO monster_bases (id, name, sprite, level, hp, exp, is_boss, respawn_s, speed, attack, aggro, attack_rng, created_at, updated_at) VALUES
  (1,  'Nấm độc',        'quai/mushroom',     1,   120,    12, false, 15,  55,  8, 220, 220, now(), now()),
  (2,  'Goblin rừng',    'quai/goblin',       2,   200,    20, false, 20,  70, 12, 240, 220, now(), now()),
  (3,  'Sói sói',        'quai/werewolf',    4,   380,    36, false, 25,  90, 18, 260, 220, now(), now()),
  (4,  'Sói băng',       'quai/ff_wolf',      6,   650,    60, false, 30,  85, 25, 280, 220, now(), now()),
  (5,  'Quỷ lửa',        'quai/imp',          8,   900,    80, false, 35,  95, 30, 280, 220, now(), now()),
  (6,  'Gnoll hoang',    'quai/ff_gnoll',   10,  1500,   150, false, 120, 60, 40, 300, 220, now(), now()),
  (7,  'Xương khô',      'quai/ff_skeleton', 12,  2200,   220, false, 180, 50, 55, 300, 220, now(), now()),
  (8,  'Hydra lửa',      'quai/hydra',      15,  3500,   350, false, 240, 75, 70, 320, 220, now(), now()),
  (9,  'Troll đá',       'quai/troll',       18,  6000,   600, false, 300, 45, 80, 340, 220, now(), now()),
  (10, 'Golem đá',       'quai/rock_golem', 20, 20000,  2000, true, 600, 55, 90, 400, 220, now(), now()),
  (11, 'Lão thần chết',  'quai/reaper_boss', 25, 30000,  3000, true, 600, 55, 110, 400, 220, now(), now()),
  (12, 'Rồng đen',       'quai/dragon',      30, 50000,  5000, true, 600, 60, 130, 420, 220, now(), now()),
  (13, 'Mắt đỏ',         'quai/eye',          3,   160,    16, false, 18,  80, 10, 240, 220, now(), now()),
  (14, 'Dơi đêm',        'quai/bat',          5,   300,    30, false, 22, 100, 14, 260, 220, now(), now()),
  (15, 'Dơi ma',         'quai/ff_bat',       8,   500,    50, false, 25, 105, 18, 280, 220, now(), now()),
  (16, 'Thú gai',        'quai/beast',       16,  4500,   450, false, 270, 60, 75, 330, 220, now(), now()),
  (17, 'Sâu lửa',        'quai/fire_worm',    9,  1000,    90, false, 40,  90, 32, 280, 220, now(), now()),
  (18, 'Slime xanh',     'quai/ff_slime',     1,   100,    10, false, 12,  40,  6, 200, 220, now(), now())
ON CONFLICT (id) DO UPDATE SET
  name = EXCLUDED.name, sprite = EXCLUDED.sprite, level = EXCLUDED.level,
  hp = EXCLUDED.hp, exp = EXCLUDED.exp, is_boss = EXCLUDED.is_boss,
  respawn_s = EXCLUDED.respawn_s, speed = EXCLUDED.speed,
  attack = EXCLUDED.attack, aggro = EXCLUDED.aggro,
  attack_rng = EXCLUDED.attack_rng, updated_at = now();

-- monster_spawns: map_id dùng id số (khớp map_bases), Go mapId string
-- ("Nhà Gôhan" = 1, "Làng Aru" = 2, "Đồi Hoa Cúc" = 3, "Map 39" = 39, ...).
INSERT INTO monster_spawns (monster_base_id, map_id, x, y, is_active, created_at, updated_at)
SELECT v.monster_base_id, v.map_id, v.x, v.y, true, now(), now()
FROM (VALUES
  -- Làng Aru (top 175, bay 211)
  (1, 2, 500, 175), (2, 2, 900, 175), (3, 2, 1200, 175), (4, 2, 1600, 175),
  (13, 2, 700, 211), (14, 2, 1400, 211),
  -- Đồi Hoa Cúc (bậc 175 x<864, 127 864..1728, 223 >1728)
  (1, 3, 400, 175), (2, 3, 700, 175),
  (3, 3, 1000, 127), (4, 3, 1300, 127),
  (5, 3, 2100, 223), (6, 3, 2400, 223),
  (14, 3, 1200, 163),
  -- Map 39 shares Lang Aru's ground geometry and uses its raised terrain profile.
  (1, 39, 300, 223), (2, 39, 550, 295), (13, 39, 450, 223),
  (3, 40, 400, 144), (4, 40, 650, 72), (15, 40, 550, 108),
  (5, 41, 400, 120), (6, 41, 700, 96), (17, 41, 600, 120),
  (7, 147, 500, 144), (8, 147, 900, 192), (15, 147, 700, 204),
  (8, 153, 500, 192), (16, 153, 900, 288), (7, 153, 1300, 408),
  (9, 182, 700, 168), (16, 182, 1200, 144), (8, 182, 1000, 168),
  -- Map 200 (boss)
  (10, 200, 800, 144), (16, 200, 1000, 120),
  (11, 200, 1400, 144), (12, 200, 1800, 168)
) AS v(monster_base_id, map_id, x, y)
WHERE NOT EXISTS (
  SELECT 1 FROM monster_spawns s
  WHERE s.monster_base_id = v.monster_base_id AND s.map_id = v.map_id AND s.x = v.x
);

UPDATE monster_spawns s
SET y = v.y, updated_at = now()
FROM (VALUES
  (1, 39, 300, 223), (2, 39, 550, 295), (13, 39, 450, 223),
  (3, 40, 400, 144), (4, 40, 650, 72), (15, 40, 550, 108),
  (5, 41, 400, 120), (6, 41, 700, 96), (17, 41, 600, 120),
  (7, 147, 500, 144), (8, 147, 900, 192), (15, 147, 700, 204),
  (8, 153, 500, 192), (16, 153, 900, 288), (7, 153, 1300, 408),
  (9, 182, 700, 168), (16, 182, 1200, 144), (8, 182, 1000, 168),
  (10, 200, 800, 144), (16, 200, 1000, 120),
  (11, 200, 1400, 144), (12, 200, 1800, 168)
) AS v(monster_base_id, map_id, x, y)
WHERE s.monster_base_id = v.monster_base_id
  AND s.map_id = v.map_id
  AND s.x = v.x;

COMMIT;
