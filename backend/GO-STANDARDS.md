# Go backend standards (Dragonboy)

Áp dụng cho mọi service trong `backend/dragonboy-*-service-go` và
`backend/dragonboy-api-gateway-go`. Đây là chuẩn đã được rà soát và áp dụng
ngày 2026-12-30 (không phải chuẩn lý thuyết, mà là chuẩn thực tế của repo).

## 1. Cấu trúc service

```
cmd/api/main.go            # bootstrap: godotenv, logger, config.Load, app.New, signal handling
internal/app/app.go        # wiring: tạo DB, repo, service, handler, transport; Run(ctx), Shutdown(ctx)
internal/config/config.go # Load() (*Config, error), PGConfig, DSN() postgres
internal/<domain>/         # một package cho mỗi bounded context
  handler.go               # gRPC handler, map request proto → domain input
  service.go               # interface Service (domain DTO, không rò *pb.*)
  service_impl.go          # struct service, NewService(...) Service
  repository.go            # interface Repository
  model.go                 # domain struct + ToProto()/FromProto()
  proto.go                 # map domain <-> proto (nếu có)
  postgres/repository.go   # NewRepository(db), Migrate(db); GORM chỉ ở đây
internal/transport/grpcserver/server.go
internal/transport/httpserver/server.go
```

Quy tắc:

- `main.go` chỉ làm bootstrap; toàn bộ wiring nằm ở `internal/app`.
- `Run(ctx context.Context) error` — luôn nhận `ctx`. Signal handling bằng
  `signal.NotifyContext` (không tự làm `sigCh`/`select` thủ công), `defer stop()`.
- Package transport đặt tên `grpcserver` / `httpserver` (không đặt `grpc` /
  `http` vì trùng stdlib và gây nhầm khi import cùng file).
- `internal/redis` → `redisstore`; `internal/protocol/custom-binary` →
  `internal/protocol/binary`. Tên package phải khớp tên thư mục, không chứa
  dấu gạch ngang.

## 2. Đặt tên

### Identifier

- Tiếng Anh thuần, camelCase/PascalCase. Không dùng identifier phiên âm
  tiếng Việt trong code tự viết: `Trangthai` → `State`, `Ten` → `Name`,
  `Ma` → `Code`, `Gia` → `Price`, `Vang` → `Gold`, `Ngoc` → `Gems`,
  `SucManh` → `Power`, `BiBan` → `IsBanned`, `Dau`/`Than`/`Chan` →
  `Head`/`Body`/`Leg`.
- `ID` viết hoa toàn phần: `UserID`, `FindMapByID`. Không dùng `UserId`.
- Bool dạng câu hỏi: `IsBanned`, `IsCarryingFlying`, `HasDisciple`,
  `HasLoggedInBefore`.
- Method repo dạng `Find<Entity>By<Key>`: `FindMapByName`,
  `FindItemBaseByCode`, `FindMusicByHash`.

### Constructor

| Đối tượng | Tên |
|---|---|
| Handler | `NewHandler(...)` |
| Service | `NewService(...) Service` (trả interface, không trả `*service`) |
| Repository | `NewRepository(db)` — chỉ `postgres/repository.go` (MySQL đã bỏ hẳn, không còn driver) |
| App | `app.New(cfg, log)` |
| Client | `New...Client(...)` trả interface, không trả concrete impl |

### File

- `handler.go`, `service.go`, `service_impl.go`, `repository.go`, `model.go`,
  `proto.go`, `*_test.go`. Không dùng tên dính nhau:
  `playermanager_handler.go` → `player_manager_handler.go`.
- `Run`, `Shutdown` đều nhận `ctx`.

## 3. Error handling

- Sentinel error chuẩn: `ErrNotFound`, `ErrAlreadyExists` (không phải
  `ErrAlreadyExist`), `ErrInvalidArgument` (không phải `ErrInvalidArg`),
  `ErrInsufficientGold` / `ErrInsufficientGems`, `ErrForbidden`, `ErrConflict`.
- Message của sentinel dùng tiếng Anh. Handler map sentinel → gRPC status
  code bằng `errors.Is` (xem `internal/item` và `internal/user`).
- Admin dùng package `internal/errs` (`RPCError`, `NotFound()`, `Translate()`)
  vì admin là service duy nhất tự tạo RPCError; các service còn lại không
  dùng `internal/errs` — nếu cần, import riêng hoặc map bằng sentinel.
- Không dùng message tiếng Việt làm sentinel key; chỉ dùng để hiển thị.

## 4. Proto, GORM, Redis — không đổi theo rename

Khi đổi tên identifier, **không** đổi:

- Field của `*.proto` và key trong struct literal `pb.*`: `pb.GetProfileReponse{BiBan: ...}`,
  `pb.SaveGameResponse{CoDeTu: ...}`. Proto key giữ nguyên theo bản TS.
- GORM tag `column:...`, `json:...` và tên cột DB.
- Redis key: `rut_tien:`, `ACCOUNT:SELL:PENDING:`, ...
- Wire string dùng chung với client (`"phut"`, `"Vang"`, ...).

`model.go` / `proto.go` là nơi duy nhất map giữa tên domain và tên proto.

## 5. Dependency injection

- Handler phụ thuộc vào interface `Service`, không phụ thuộc `service_impl`.
- Service phụ thuộc vào interface `Repository` và interface client.
- Client trả về interface: `auth.NewPayClient(...)` và `user.NewPayClient(...)`
  đều trả `PayClient`, không trả `*payClientImpl` / `*PayClientImpl`.

## 6. Chưa thống nhất (đang để ngỏ — cần quyết định)

| Vấn đề | Trạng thái |
|---|---|
| Service interface rò rỉ `*pb.*` ở admin (cashier/editor/partner), `user`, `game/player`, `queue/item` | Chưa sửa — cần quyết định chọn mẫu domain-DTO (auth/detu/gamedata/item/pay) cho toàn hệ |
| 3 mô hình error: admin `internal/errs`, auth sentinel, còn lại sentinel + typed error | Chưa hợp nhất |
| Layout proto: 7 service một `pb` duy nhất, 3 service tách theo service (`adminpb`, `authpb`), game thêm `binary` | Chưa thống nhất alias |
| Auth `internal/auth/repository.go` phơi `*gorm.DB` (`DB()`, `Begin()`, `Commit()`) | Chưa gói vào `postgres/` |
| `parseTien` đã gom vào `internal/parseutil` (admin) | Đã xong |

## 6b. PostgreSQL (chuẩn đã áp dụng cho cả hệ)

- **Không còn MySQL.** Không `gorm.io/driver/mysql`, không thư mục `mysql/`,
  không env `DB_HOST/DB_PORT/DB_USER/DB_PASS/DB_NAME`, không DSN dạng
  `user:pass@tcp(host:port)/db`. Chỉ dùng `gorm.io/driver/postgres` (pgx).
- Config dùng `PGConfig` + field `PG` trong `config.Config`, env
  `PG_HOST` (localhost), `PG_PORT` (5432), `PG_USER` (postgres),
  `PG_PASSWORD`, `PG_NAME` (bắt buộc). DSN dạng keyword:
  `host=... port=... user=... password=... dbname=... sslmode=disable`.
- Mở DB qua `internal/db.Open(dsn, log)` — điểm mở DB duy nhất của service
  (pool 50 open / 10 idle, `LogMode(Warn)`). `app.New` không tự gọi
  `gorm.Open` nữa. `Shutdown` gọi `internal/db.Close(db)`.
- Repo sống ở `internal/<domain>/postgres/` với `NewRepository(db)` và
  `Migrate(db)` (AutoMigrate các model). `app.New` chỉ gọi `Migrate` khi
  `PG_AUTOMIGRATE=true` (config field `PGMigrate`); mặc định false để không
  tự sửa schema khi schema đã được quản lý riêng.
- Khi thêm service mới: copy mẫu `internal/db/db.go`, `config` dùng
  `PGConfig`, và `postgres/repository.go` có `NewRepository` + `Migrate`.

## 6c. gRPC nội bộ — xác thực bằng `GRPC_INTERNAL_TOKEN`

- Mọi service gRPC chạy `internal/grpcinternal` (copy mẫu từ `pay-service-go`):
  server đăng ký `grpc.ChainUnaryInterceptor(grpcinternal.UnaryServerInterceptor(token))`
  qua `grpcserver.NewServer(..., internalToken)`. Interceptor so sánh token
  trong metadata `x-internal-token` bằng `crypto/subtle.ConstantTimeCompare`;
  thiếu hoặc sai → `codes.Unauthenticated` (401), handler không chạy.
- Client dial qua `grpcinternal.DialOptions(token)` (chỉ `insecure` +
  `WithUnaryInterceptor`) — không còn `insecure.NewCredentials()` trực tiếp.
  Game-service không có gRPC downstream nên không dùng gói này.
- `GRPC_INTERNAL_TOKEN` là env **bắt buộc**: `config.Load()` trả lỗi nếu rỗng.
  Cả 11 service dùng chung một giá trị, đổi qua secret manager.
- Đây là lớp chặn gọi thẳng downstream (VD: `pay.UpdateMoney`) ngoài gateway.
  Transport vẫn plaintext — nếu cần TLS/mTLS thì thêm vào `DialOptions` và
  `grpcserver.NewServer`, không thay token.
- Gateway (`requireAuth`) không chỉ verify chữ ký + `exp`: gọi thêm
  `Auth.GetTokenVersion` (cache Redis `TOKEN_VER:<id>`, TTL 10 phút, khớp
  auth-service) và `Auth.GetBan` mỗi request. Token cũ sau khi đổi mật khẩu /
  logout / đổi role / bị ban không còn được chấp nhận; auth-service không trả
  lời thì fail-closed (503), user không tồn tại thì 401, bị ban thì 403.
  Có test trong `internal/gateway/http_test.go`.

## 7. Kiểm chứng trước khi commit

```powershell
go build ./...
go vet ./internal/...
```

Mọi service đều build sạch sau khi chuyển sang PostgreSQL. `go build ./...`
và `go vet ./...` đều exit 0 cho cả 11 service (kể cả 3 service đã chuyển
sang postgres: disciple, game-data, item). Chỉ còn comment lịch sử nhắc
"MySQL cũ" trong `gamedata/postgres/repository.go` — ghi chú về dữ liệu
hiện hữu, không phải code.
