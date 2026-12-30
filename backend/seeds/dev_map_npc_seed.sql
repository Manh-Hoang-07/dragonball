-- Dev seed: map_bases / npc_bases / npc_spawns cho dragonball (Postgres).
-- Nguồn tên + loại: tài nguyên client (assets/nhanvat/npc/*) và các
-- themNpc() cũ đã bị comment trong MapNhaGohan/MapLangAru/MapDoiHoaCuc.
-- Idempotent: chạy lại an toàn (INSERT ... ON CONFLICT DO NOTHING, spawn
-- chỉ thêm khi chưa có cặp npc_base_id+map_id).
-- Chạy: psql -h localhost -U postgres -d dragonball -f backend/seeds/dev_map_npc_seed.sql
-- Lưu ý: KHÔNG có loại quái (monster) trong LoaiNPC của client hiện tại
-- (chỉ NGUOI, CAYDAU, RUONGDO, DUIGA). "Quái" ở đây là NPC có thể tương
-- tác; kinh nghiệm phải do game-service (Go) tính khi tương tác, chưa có.
BEGIN;

INSERT INTO map_bases (id, name, created_at, updated_at) VALUES
  (1, 'Nhà Gôhan',   now(), now()),
  (2, 'Làng Aru',     now(), now()),
  (3, 'Đồi Hoa Cúc',  now(), now()),
  (39, 'Map 39',      now(), now()),
  (40, 'Map 40',      now(), now()),
  (41, 'Map 41',      now(), now()),
  (147, 'Map 147',    now(), now()),
  (153, 'Map 153',    now(), now()),
  (182, 'Map 182',    now(), now()),
  (200, 'Map 200',    now(), now())
ON CONFLICT (id) DO NOTHING;

-- npc_bases: id cố định để spawn tham chiếu chắc chắn.
INSERT INTO npc_bases (id, name, type, created_at, updated_at) VALUES
  (1,  'admin_dungle',  'NGUOI',   now(), now()),
  (2,  'admin_thanhle', 'NGUOI',   now(), now()),
  (3,  'admin_haidang', 'NGUOI',   now(), now()),
  (4,  'admin_huykhoi', 'NGUOI',   now(), now()),
  (5,  'thay_hieu',    'NGUOI',   now(), now()),
  (6,  'ong_gohan',     'NGUOI',   now(), now()),
  (7,  'dau_traidat_1', 'CAYDAU',  now(), now()),
  (8,  'ruong_do',      'RUONGDO', now(), now()),
  (9,  'dui_ga',        'DUIGA',   now(), now())
ON CONFLICT (id) DO NOTHING;

INSERT INTO npc_spawns (npc_base_id, map_id, x, y, is_active, created_at, updated_at)
SELECT v.npc_base_id, v.map_id, v.x, v.y, true, now(), now()
FROM (VALUES
  -- Map 1 Nhà Gôhan (đất y=175, NPC đứng y≈188-190 — theo code cũ)
  (1, 1, 250, 188),
  (6, 1, 400, 188),
  (7, 1, 600, 192),
  (8, 1, 120, 190),
  (9, 1, 1178, 205),
  -- Map 2 Làng Aru (đất y=175, NPC y≈188 — theo code cũ)
  (2, 2, 320, 188),
  (3, 2, 1400, 188),
  -- Map 3 Đồi Hoa Cúc (đất y=175, NPC y≈188-236 — theo code cũ)
  (5, 3, 1728, 236),
  (4, 3, 1566, 140),
  (1, 3, 250, 188),
  (9, 3, 900, 205)
) AS v(npc_base_id, map_id, x, y)
WHERE NOT EXISTS (
  SELECT 1 FROM npc_spawns s
  WHERE s.npc_base_id = v.npc_base_id AND s.map_id = v.map_id
);

COMMIT;
