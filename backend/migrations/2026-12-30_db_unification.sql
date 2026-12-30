-- 2026-12-30: thống nhất schema PostgreSQL theo backend/DB-STANDARDS.md.
-- snake_case, bảng số nhiều, tiền bigint, status uppercase, jsonb.
-- Idempotent: chạy lại không lỗi (dùng IF EXISTS / DO ... WHEN NOT EXISTS).
-- Các bảng chưa từng AutoMigrate (social-network) thì chỉ rename cột khi cột cũ tồn tại.
-- Chạy TRƯỚC khi deploy bản code mới. Sau khi chạy xong, PG_AUTOMIGRATE không cần bật.
--
-- Bật trong psql: \timing on

BEGIN;

-- =====================================================================
-- 1. AUTH: bảng "auth" -> "auth_users" (dùng chung với idempotency_keys)
-- =====================================================================
DO $$ BEGIN
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'auth') THEN
    ALTER TABLE "auth" RENAME TO auth_users;
  END IF;
END $$;

ALTER TABLE auth_users RENAME COLUMN IF EXISTS "biBan" TO is_banned;
ALTER TABLE auth_users RENAME COLUMN IF EXISTS "tokenVersion" TO token_version;
ALTER TABLE auth_users RENAME COLUMN IF EXISTS "avatarUrl" TO avatar_url;
ALTER TABLE auth_users RENAME COLUMN IF EXISTS "createdAt" TO created_at;
ALTER TABLE auth_users RENAME COLUMN IF EXISTS "updatedAt" TO updated_at;

-- Register outbox của auth: dùng tên cột camelCase cũ.
ALTER TABLE register_outbox RENAME COLUMN IF EXISTS "nextRetryAt" TO next_retry_at;
ALTER TABLE register_outbox RENAME COLUMN IF EXISTS "lastError" TO last_error;
ALTER TABLE register_outbox RENAME COLUMN IF EXISTS "maxRetries" TO max_retries;
ALTER TABLE register_outbox RENAME COLUMN IF EXISTS "createdAt" TO created_at;
ALTER TABLE register_outbox RENAME COLUMN IF EXISTS "updatedAt" TO updated_at;
ALTER TABLE register_outbox RENAME COLUMN IF EXISTS "sagaType" TO saga_type;

-- Register outbox: số ít -> số nhiều (theo DB-STANDARDS.md §1).
DO $$ BEGIN
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'register_outbox') THEN
    ALTER TABLE register_outbox RENAME TO register_outboxes;
  END IF;
END $$;

-- =====================================================================
-- 2. ADMIN: outbox_events, posts, withdraw_money, accounts_sell, saga_states
-- =====================================================================
ALTER TABLE outbox_events RENAME COLUMN IF EXISTS "sagaType" TO saga_type;
ALTER TABLE outbox_events RENAME COLUMN IF EXISTS "maxRetries" TO max_retries;
ALTER TABLE outbox_events RENAME COLUMN IF EXISTS "nextRetryAt" TO next_retry_at;
ALTER TABLE outbox_events RENAME COLUMN IF EXISTS "lastError" TO last_error;
ALTER TABLE outbox_events RENAME COLUMN IF EXISTS "createdAt" TO created_at;
ALTER TABLE outbox_events RENAME COLUMN IF EXISTS "updatedAt" TO updated_at;
ALTER TABLE outbox_events ALTER COLUMN payload TYPE jsonb USING payload::jsonb;
ALTER TABLE outbox_events ALTER COLUMN payload SET NOT NULL;

ALTER TABLE posts RENAME COLUMN IF EXISTS "url_anh" TO image_url;
ALTER TABLE posts RENAME COLUMN IF EXISTS "create_at" TO created_at;
ALTER TABLE posts RENAME COLUMN IF EXISTS "update_at" TO updated_at;

-- amount: float8 (dump ghi integer, TS ghi number) -> bigint (VND, không thập phân).
ALTER TABLE withdraw_money ALTER COLUMN amount TYPE bigint USING ROUND(amount)::bigint;
ALTER TABLE withdraw_money ALTER COLUMN amount SET NOT NULL;
ALTER TABLE withdraw_money ALTER COLUMN amount SET DEFAULT 0;
ALTER TABLE withdraw_money ALTER COLUMN status SET DEFAULT 'PENDING';
ALTER TABLE withdraw_money ALTER COLUMN status SET NOT NULL;

-- accounts_sell: price float8 -> bigint; created_at đã được quote khi tạo.
ALTER TABLE accounts_sell ALTER COLUMN price TYPE bigint USING ROUND(price)::bigint;
ALTER TABLE accounts_sell ALTER COLUMN price SET NOT NULL;
ALTER TABLE accounts_sell ALTER COLUMN price SET DEFAULT 0;
ALTER TABLE accounts_sell ALTER COLUMN status SET DEFAULT 'ACTIVE';
ALTER TABLE accounts_sell ALTER COLUMN status SET NOT NULL;

-- saga_state -> saga_states (số nhiều) + enum saga_state_phase_enum ->
-- saga_states_phase_enum (repo GORM trỏ vào tên mới). Chạy được nhiều lần.
DO $$ BEGIN
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'saga_state') THEN
    ALTER TABLE saga_state RENAME TO saga_states;
  END IF;
  IF EXISTS (SELECT 1 FROM pg_type WHERE typname = 'saga_state_phase_enum')
     AND NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'saga_states_phase_enum') THEN
    ALTER TYPE saga_state_phase_enum RENAME TO saga_states_phase_enum;
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'saga_states_phase_enum') THEN
    CREATE TYPE saga_states_phase_enum AS ENUM ('FORWARD', 'COMPENSATING', 'DONE', 'FAILED');
  END IF;
END $$;
ALTER TABLE saga_states ALTER COLUMN phase TYPE saga_states_phase_enum USING phase::saga_states_phase_enum;
ALTER TABLE saga_states ALTER COLUMN phase SET DEFAULT 'FORWARD';
ALTER TABLE saga_states ALTER COLUMN phase SET NOT NULL;

-- =====================================================================
-- 3. PAY: "pay" -> "wallets", tien string -> balance bigint, status uppercase
--    "cash-flow-management" -> "cash_flows"
-- =====================================================================
DO $$ BEGIN
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'pay') THEN
    ALTER TABLE "pay" RENAME TO wallets;
  END IF;
END $$;

ALTER TABLE wallets RENAME COLUMN IF EXISTS "userId" TO user_id;
ALTER TABLE wallets RENAME COLUMN IF EXISTS "updatedAt" TO updated_at;

-- tien: varchar '0'/'12345' -> balance bigint. Dữ liệu rác -> 0.
ALTER TABLE wallets ALTER COLUMN tien TYPE bigint USING COALESCE(NULLIF(regexp_replace(TRIM(tien), '[^0-9-]', '', 'g'), ''), '0')::bigint;
ALTER TABLE wallets RENAME COLUMN tien TO balance;
ALTER TABLE wallets ALTER COLUMN balance SET NOT NULL;
ALTER TABLE wallets ALTER COLUMN balance SET DEFAULT 0;

-- status: 'open'/'locked' -> 'OPEN'/'LOCKED' (proto vẫn giữ wire cũ, handler map).
UPDATE wallets SET status = UPPER(status);
ALTER TABLE wallets ALTER COLUMN status TYPE varchar(16) USING status::varchar(16);
ALTER TABLE wallets ALTER COLUMN status SET DEFAULT 'OPEN';
ALTER TABLE wallets ALTER COLUMN status SET NOT NULL;
DO $$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_wallets_status') THEN
    ALTER TABLE wallets ADD CONSTRAINT chk_wallets_status CHECK (status IN ('OPEN', 'LOCKED'));
  END IF;
END $$;

-- idempotency_keys (pay): response json -> jsonb.
ALTER TABLE idempotency_keys ALTER COLUMN response TYPE jsonb USING response::jsonb;

DO $$ BEGIN
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'cash-flow-management') THEN
    ALTER TABLE "cash-flow-management" RENAME TO cash_flows;
  END IF;
END $$;
ALTER TABLE cash_flows RENAME COLUMN IF EXISTS "userId" TO user_id;
ALTER TABLE cash_flows RENAME COLUMN IF EXISTS "create_at" TO created_at;
-- amount: float8 -> bigint (VND).
ALTER TABLE cash_flows ALTER COLUMN amount TYPE bigint USING ROUND(amount)::bigint;
ALTER TABLE cash_flows ALTER COLUMN amount SET NOT NULL;
ALTER TABLE cash_flows ALTER COLUMN amount SET DEFAULT 0;

-- =====================================================================
-- 4. USER: users, user_game_stats, user_positions, user_web_items, outbox
-- =====================================================================
ALTER TABLE users RENAME COLUMN IF EXISTS "gameName" TO game_name;
ALTER TABLE users RENAME COLUMN IF EXISTS "avatarUrl" TO avatar_url;
ALTER TABLE users RENAME COLUMN IF EXISTS "createdAt" TO created_at;
ALTER TABLE users RENAME COLUMN IF EXISTS "updatedAt" TO updated_at;
ALTER TABLE users ALTER COLUMN auth_id TYPE bigint USING auth_id::bigint;

DO $$ BEGIN
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'user-game-stats') THEN
    ALTER TABLE "user-game-stats" RENAME TO user_game_stats;
  END IF;
END $$;
ALTER TABLE user_game_stats RENAME COLUMN IF EXISTS "vang" TO gold;
ALTER TABLE user_game_stats RENAME COLUMN IF EXISTS "ngoc" TO gems;
ALTER TABLE user_game_stats RENAME COLUMN IF EXISTS "sucManh" TO power;
ALTER TABLE user_game_stats RENAME COLUMN IF EXISTS "vangNapTuWeb" TO web_gold;
ALTER TABLE user_game_stats RENAME COLUMN IF EXISTS "ngocNapTuWeb" TO web_gems;
ALTER TABLE user_game_stats RENAME COLUMN IF EXISTS "daVaoTaiKhoanLanDau" TO has_logged_in;
ALTER TABLE user_game_stats RENAME COLUMN IF EXISTS "coDeTu" TO has_disciple;
ALTER TABLE user_game_stats RENAME COLUMN IF EXISTS "userId" TO user_id;

DO $$ BEGIN
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'users-position') THEN
    ALTER TABLE "users-position" RENAME TO user_positions;
  END IF;
END $$;
ALTER TABLE user_positions RENAME COLUMN IF EXISTS "mapHienTai" TO current_map;
ALTER TABLE user_positions RENAME COLUMN IF EXISTS "userId" TO user_id;

DO $$ BEGIN
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'users-web-item') THEN
    ALTER TABLE "users-web-item" RENAME TO user_web_items;
  END IF;
END $$;
ALTER TABLE user_web_items RENAME COLUMN IF EXISTS "userId" TO user_id;
ALTER TABLE user_web_items RENAME COLUMN IF EXISTS "createdAt" TO created_at;
ALTER TABLE user_web_items RENAME COLUMN IF EXISTS "updatedAt" TO updated_at;

DO $$ BEGIN
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'create_pay_outbox') THEN
    ALTER TABLE create_pay_outbox RENAME TO create_pay_outboxes;
  END IF;
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'buy_item_outbox') THEN
    ALTER TABLE buy_item_outbox RENAME TO buy_item_outboxes;
  END IF;
END $$;
ALTER TABLE create_pay_outboxes RENAME COLUMN IF EXISTS "nextRetryAt" TO next_retry_at;
ALTER TABLE create_pay_outboxes RENAME COLUMN IF EXISTS "lastError" TO last_error;
ALTER TABLE create_pay_outboxes RENAME COLUMN IF EXISTS "createdAt" TO created_at;
ALTER TABLE create_pay_outboxes RENAME COLUMN IF EXISTS "updatedAt" TO updated_at;
ALTER TABLE create_pay_outboxes ALTER COLUMN payload TYPE jsonb USING payload::jsonb;
ALTER TABLE buy_item_outboxes RENAME COLUMN IF EXISTS "nextRetryAt" TO next_retry_at;
ALTER TABLE buy_item_outboxes RENAME COLUMN IF EXISTS "lastError" TO last_error;
ALTER TABLE buy_item_outboxes RENAME COLUMN IF EXISTS "createdAt" TO created_at;
ALTER TABLE buy_item_outboxes RENAME COLUMN IF EXISTS "updatedAt" TO updated_at;
ALTER TABLE buy_item_outboxes ALTER COLUMN payload TYPE jsonb USING payload::jsonb;

-- =====================================================================
-- 5. DISCIPLE: "detu" -> "disciples"
-- =====================================================================
DO $$ BEGIN
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'detu') THEN
    ALTER TABLE "detu" RENAME TO disciples;
  END IF;
END $$;
ALTER TABLE disciples RENAME COLUMN IF EXISTS "userId" TO user_id;
ALTER TABLE disciples RENAME COLUMN IF EXISTS "sucManh" TO power;

-- =====================================================================
-- 6. ITEM: items (tên bảng giữ nguyên)
-- =====================================================================
ALTER TABLE items RENAME COLUMN IF EXISTS "maItem" TO item_code;
ALTER TABLE items RENAME COLUMN IF EXISTS "ten" TO name;
ALTER TABLE items RENAME COLUMN IF EXISTS "loai" TO type;
ALTER TABLE items RENAME COLUMN IF EXISTS "moTa" TO description;
ALTER TABLE items RENAME COLUMN IF EXISTS "soLuong" TO quantity;
ALTER TABLE items RENAME COLUMN IF EXISTS "hanhTinh" TO planet;
ALTER TABLE items RENAME COLUMN IF EXISTS "setKichHoat" TO activation_set;
ALTER TABLE items RENAME COLUMN IF EXISTS "soSaoPhaLe" TO crystal_stars;
ALTER TABLE items RENAME COLUMN IF EXISTS "soSaoPhaLeCuongHoa" TO crystal_stars_enhance;
ALTER TABLE items RENAME COLUMN IF EXISTS "soCap" TO level;
-- hanSuDung: float (timestamp epoch) -> expires_at timestamptz.
ALTER TABLE items ALTER COLUMN "hanSuDung" TYPE timestamptz USING to_timestamp("hanSuDung");
ALTER TABLE items RENAME COLUMN "hanSuDung" TO expires_at;
-- sucManhYeuCau: string -> required_power bigint.
ALTER TABLE items ALTER COLUMN "sucManhYeuCau" TYPE bigint USING COALESCE(NULLIF(TRIM("sucManhYeuCau"), ''), '0')::bigint;
ALTER TABLE items RENAME COLUMN "sucManhYeuCau" TO required_power;
ALTER TABLE items ALTER COLUMN required_power SET DEFAULT 0;
ALTER TABLE items RENAME COLUMN IF EXISTS "linkTexture" TO texture_url;
ALTER TABLE items RENAME COLUMN IF EXISTS "viTri" TO position;
ALTER TABLE items RENAME COLUMN IF EXISTS "chiso" TO stats;
ALTER TABLE items RENAME COLUMN IF EXISTS "userId" TO user_id;

-- =====================================================================
-- 7. GAME-DATA: map_base, npc_base, npc_spawn, item_base, npc_shop_item, music
-- =====================================================================
DO $$ BEGIN
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'map_base') THEN ALTER TABLE map_base RENAME TO map_bases; END IF;
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'npc_base') THEN ALTER TABLE npc_base RENAME TO npc_bases; END IF;
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'npc_spawn') THEN ALTER TABLE npc_spawn RENAME TO npc_spawns; END IF;
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'item_base') THEN ALTER TABLE item_base RENAME TO item_bases; END IF;
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'npc_shop_item') THEN ALTER TABLE npc_shop_item RENAME TO npc_shop_items; END IF;
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'music') THEN ALTER TABLE music RENAME TO musics; END IF;
END $$;
ALTER TABLE map_bases RENAME COLUMN IF EXISTS "ten" TO name;
ALTER TABLE npc_bases RENAME COLUMN IF EXISTS "ten" TO name;
ALTER TABLE npc_bases RENAME COLUMN IF EXISTS "loai" TO type;
ALTER TABLE item_bases RENAME COLUMN IF EXISTS "ten" TO name;
ALTER TABLE item_bases RENAME COLUMN IF EXISTS "ma" TO code;
ALTER TABLE npc_shop_items RENAME COLUMN IF EXISTS "gia" TO price;
ALTER TABLE npc_shop_items RENAME COLUMN IF EXISTS "loaiTien" TO currency_type;
ALTER TABLE npc_shop_items ALTER COLUMN price TYPE bigint USING price::bigint;
ALTER TABLE npc_shop_items ALTER COLUMN price SET DEFAULT 0;
ALTER TABLE musics RENAME COLUMN IF EXISTS "fileUrl" TO file_url;
-- music.status: giữ dạng chuỗi số '0'..'4' vì domain/proto vẫn dùng int32
-- (MusicStatusProcessing=1, Active=2, Inactive=3, Failed=4). Chuyển sang
-- enum text là việc riêng sau khi proto đổi, không làm trong migration này.
ALTER TABLE musics ALTER COLUMN status SET NOT NULL;

-- =====================================================================
-- 8. SOCIAL-NETWORK: social_network -> friendships, chat -> chat_messages,
--    notification -> notifications; cột camelCase -> snake_case.
--    Bảng chưa từng tạo (chưa AutoMigrate) thì khối này không lỗi.
-- =====================================================================
DO $$ BEGIN
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'social_network') THEN ALTER TABLE social_network RENAME TO friendships; END IF;
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'chat') THEN ALTER TABLE chat RENAME TO chat_messages; END IF;
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'notification') THEN ALTER TABLE notification RENAME TO notifications; END IF;
END $$;
ALTER TABLE friendships RENAME COLUMN IF EXISTS "userId" TO user_id;
ALTER TABLE friendships RENAME COLUMN IF EXISTS "friendId" TO friend_id;
ALTER TABLE friendships RENAME COLUMN IF EXISTS "createdAt" TO created_at;
ALTER TABLE chat_messages RENAME COLUMN IF EXISTS "roomId" TO room_id;
ALTER TABLE chat_messages RENAME COLUMN IF EXISTS "userId" TO user_id;
ALTER TABLE chat_messages RENAME COLUMN IF EXISTS "createdAt" TO created_at;
ALTER TABLE chat_groups RENAME COLUMN IF EXISTS "avatarUrl" TO avatar_url;
ALTER TABLE chat_groups RENAME COLUMN IF EXISTS "ownerId" TO owner_id;
ALTER TABLE chat_groups RENAME COLUMN IF EXISTS "maxMember" TO max_member;
ALTER TABLE chat_groups RENAME COLUMN IF EXISTS "createdAt" TO created_at;
ALTER TABLE chat_groups RENAME COLUMN IF EXISTS "updatedAt" TO updated_at;
ALTER TABLE chat_group_members RENAME COLUMN IF EXISTS "groupId" TO group_id;
ALTER TABLE chat_group_members RENAME COLUMN IF EXISTS "userId" TO user_id;
ALTER TABLE chat_group_members RENAME COLUMN IF EXISTS "joinedAt" TO joined_at;
ALTER TABLE comments RENAME COLUMN IF EXISTS "postId" TO post_id;
ALTER TABLE comments RENAME COLUMN IF EXISTS "parentId" TO parent_id;
ALTER TABLE comments RENAME COLUMN IF EXISTS "userId" TO user_id;
ALTER TABLE comments RENAME COLUMN IF EXISTS "likeCount" TO like_count;
ALTER TABLE comments RENAME COLUMN IF EXISTS "isDelete" TO is_deleted;
ALTER TABLE comments RENAME COLUMN IF EXISTS "createdAt" TO created_at;
ALTER TABLE comment_likes RENAME COLUMN IF EXISTS "commentId" TO comment_id;
ALTER TABLE comment_likes RENAME COLUMN IF EXISTS "userId" TO user_id;
ALTER TABLE comment_likes RENAME COLUMN IF EXISTS "createdAt" TO created_at;
ALTER TABLE notifications RENAME COLUMN IF EXISTS "userId" TO user_id;
ALTER TABLE notifications RENAME COLUMN IF EXISTS "createdAt" TO created_at;

-- Unique constraints bị thiếu ở audit (chỉ thêm khi bảng đã tồn tại).
DO $$ BEGIN
  IF to_regclass('public.friendships') IS NOT NULL THEN
    BEGIN
      ALTER TABLE friendships ADD CONSTRAINT uq_friendships_pair UNIQUE (user_id, friend_id);
    EXCEPTION WHEN duplicate_object THEN NULL; END;
  END IF;
  IF to_regclass('public.comment_likes') IS NOT NULL THEN
    BEGIN
      ALTER TABLE comment_likes ADD CONSTRAINT uq_comment_likes UNIQUE (comment_id, user_id);
    EXCEPTION WHEN duplicate_object THEN NULL; END;
  END IF;
  IF to_regclass('public.chat_group_members') IS NOT NULL THEN
    BEGIN
      ALTER TABLE chat_group_members ADD CONSTRAINT uq_chat_group_members UNIQUE (group_id, user_id);
    EXCEPTION WHEN duplicate_object THEN NULL; END;
  END IF;
END $$;

-- =====================================================================
-- 9. View tên cũ (chỉ để đối tác cũ đọc được 1 release; xóa ở release sau)
-- =====================================================================
DROP VIEW IF EXISTS v_pay CASCADE;
CREATE VIEW v_pay AS SELECT id, balance AS tien, user_id, status, updated_at FROM wallets;

DROP VIEW IF EXISTS v_cash_flow_management CASCADE;
CREATE VIEW v_cash_flow_management AS SELECT * FROM cash_flows;

DROP VIEW IF EXISTS v_detu CASCADE;
CREATE VIEW v_detu AS SELECT id, user_id, power FROM disciples;

DROP VIEW IF EXISTS v_music CASCADE;
CREATE VIEW v_music AS SELECT id, name, file_url, status_code, hash FROM musics;

-- =====================================================================
-- 10. Dò cuối (2026-12-30): các bảng/cột đổi tên sau vòng rà soát cuối
--     withdrawals, account_sales, status_code, chat_group_id,
--     PENDING/ACCEPTED/BLOCKED, ADMIN/MEMBER, created_at/updated_at.
--     Chạy sau §1-§9; tất cả IF EXISTS để idempotent.
-- =====================================================================
DO $$ BEGIN
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'withdraw_money') THEN
    ALTER TABLE withdraw_money RENAME TO withdrawals;
  END IF;
  IF EXISTS (SELECT FROM pg_tables WHERE tablename = 'accounts_sell') THEN
    ALTER TABLE accounts_sell RENAME TO account_sales;
  END IF;
END $$;

-- withdrawals: thêm created_at/updated_at (autoCreateTime/autoUpdateTime ở GORM).
ALTER TABLE withdrawals ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE withdrawals ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

-- account_sales: thêm updated_at (autoUpdateTime ở GORM) nếu chưa có.
ALTER TABLE account_sales ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();
-- (status vẫn PENDING/ACTIVE/SOLD; không đổi dữ liệu.)

-- wallets: thêm created_at (updated_at đã có từ §1).
ALTER TABLE wallets ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();

-- cash_flows: thêm updated_at (created_at đã có từ §2).
ALTER TABLE cash_flows ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

-- items: thêm created_at/updated_at.
ALTER TABLE items ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE items ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

-- idempotency_keys (pay + auth cùng bảng): thêm updated_at (created_at đã có từ §1).
ALTER TABLE idempotency_keys ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

-- social-network: thêm updated_at cho các bảng chỉ có created_at.
ALTER TABLE friendships ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE chat_messages ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE chat_group_members ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE chat_group_members ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE comments ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE comment_likes ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE notifications ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

-- disciples: thêm created_at/updated_at.
ALTER TABLE disciples ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE disciples ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

-- musics: status (chuỗi số) -> status_code (int).
DO $$ BEGIN
  IF EXISTS (SELECT 1 FROM information_schema.columns
             WHERE table_name = 'musics' AND column_name = 'status')
     AND NOT EXISTS (SELECT 1 FROM information_schema.columns
                     WHERE table_name = 'musics' AND column_name = 'status_code') THEN
    ALTER TABLE musics ADD COLUMN status_code INTEGER NOT NULL DEFAULT 1;
    UPDATE musics SET status_code = CASE status
      WHEN '-1' THEN -1 WHEN '0' THEN 0 WHEN '1' THEN 1
      WHEN '2' THEN 2 WHEN '3' THEN 3 WHEN '4' THEN 4 ELSE 1 END;
    ALTER TABLE musics DROP COLUMN status;
  END IF;
END $$;
DO $$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_musics_status_code') THEN
    ALTER TABLE musics ADD CONSTRAINT chk_musics_status_code
      CHECK (status_code IN (-1, 0, 1, 2, 3, 4)) NOT VALID;
  END IF;
END $$;
ALTER TABLE musics ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE musics ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

-- gamedata còn lại: thêm created_at/updated_at cho các bảng chưa có.
DO $$ BEGIN
  IF to_regclass('public.map_bases') IS NOT NULL THEN
    ALTER TABLE map_bases ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();
    ALTER TABLE map_bases ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();
  END IF;
  IF to_regclass('public.npc_bases') IS NOT NULL THEN
    ALTER TABLE npc_bases ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();
    ALTER TABLE npc_bases ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();
  END IF;
  IF to_regclass('public.npc_spawns') IS NOT NULL THEN
    ALTER TABLE npc_spawns ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();
    ALTER TABLE npc_spawns ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();
  END IF;
  IF to_regclass('public.item_bases') IS NOT NULL THEN
    ALTER TABLE item_bases ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();
    ALTER TABLE item_bases ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();
  END IF;
  IF to_regclass('public.npc_shop_items') IS NOT NULL THEN
    ALTER TABLE npc_shop_items ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();
    ALTER TABLE npc_shop_items ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();
  END IF;
END $$;

-- user_game_stats / user_positions: thêm created_at/updated_at.
ALTER TABLE user_game_stats ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE user_game_stats ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE user_positions ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE user_positions ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

-- friendships.status (int 0/1/2) -> string PENDING/ACCEPTED/BLOCKED.
DO $$ BEGIN
  IF to_regclass('public.friendships') IS NOT NULL
     AND EXISTS (SELECT 1 FROM information_schema.columns
                 WHERE table_name = 'friendships' AND column_name = 'status'
                   AND data_type = 'integer') THEN
    ALTER TABLE friendships ALTER COLUMN status TYPE VARCHAR(20)
      USING CASE status WHEN 0 THEN 'PENDING' WHEN 1 THEN 'ACCEPTED' WHEN 2 THEN 'BLOCKED' ELSE 'PENDING' END;
    ALTER TABLE friendships ALTER COLUMN status SET DEFAULT 'PENDING';
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_friendships_status') THEN
      ALTER TABLE friendships ADD CONSTRAINT chk_friendships_status
        CHECK (status IN ('PENDING', 'ACCEPTED', 'BLOCKED')) NOT VALID;
    END IF;
  END IF;
END $$;

-- chat_group_members: role (int 0/1) -> ADMIN/MEMBER; group_id -> chat_group_id.
DO $$ BEGIN
  IF to_regclass('public.chat_group_members') IS NOT NULL THEN
    ALTER TABLE chat_group_members RENAME COLUMN IF EXISTS group_id TO chat_group_id;
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name = 'chat_group_members' AND column_name = 'role'
                 AND data_type = 'integer') THEN
      ALTER TABLE chat_group_members ALTER COLUMN role TYPE VARCHAR(20)
        USING CASE role WHEN 0 THEN 'ADMIN' ELSE 'MEMBER' END;
      ALTER TABLE chat_group_members ALTER COLUMN role SET DEFAULT 'MEMBER';
      IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_chat_group_members_role') THEN
        ALTER TABLE chat_group_members ADD CONSTRAINT chk_chat_group_members_role
          CHECK (role IN ('ADMIN', 'MEMBER')) NOT VALID;
      END IF;
    END IF;
  END IF;
END $$;

COMMIT;
