# Porting notes: api-gateway (NestJS) → api-gateway-go

Gateway Go này là REST → gRPC proxy, không mở DB. Downstream giữ MySQL/Postgres,
gateway chỉ gọi gRPC + Redis (cache/leaderboard/temporary-ban) + RabbitMQ (emit cho game-service).

## Đã port

- 120 REST routes: `auth`, `user`, `pay`, `finance`, `item`, `detu`, `game-data`,
  `social_network`, `admin`, `cashier`, `editor`, `partner`, `player_manager`, `app`/`/health`.
- JWT guard: verify HS256 với `JWT_SECRET`, claims `{userId, username, role, platform, tokenVersion}`.
- `x-platform` header → metadata gRPC `platform`.
- gRPC → HTTP error mapping theo `grpcToHttp` TS; circuit breaker 5 lỗi liên tiếp → OPEN 30s → 503.
- protojson `UseProtoNames: true` để giữ tên field proto (`npc_base_id`, `auth_id`, `sucManh`).
- Redis: cache profile 120s, leaderboard TTL 35s + cron `CacheTop` 30s, `dirty:{id}` gate cho save-game,
  temporary-ban (`temporary-ban:{id}`, `banned-users-index`).
- RMQ emit fire-and-forget: `auth.revoke_all_token`, `user.nap_tien`, `game.reload_shop`.
- `POST /game-data/music`: hash MD5 + gọi `ThemMusic` (status PROCESSING); upload S3 defer.
- `GET /partner/confirm-sell`: HTML xác nhận (thay `confirmSell.template` TS).
- `player_manager/profile/:id`: BFF merge user + auth (auth fail → `username: null`).

## Defer (chưa port, cần quyết định riêng)

| Phần TS | Vì sao defer |
|---|---|
| OpenAI / Gemini RAG, pdf-parse, unpdf | Cần provider key + retrieval pipeline; không thuộc luồng gRPC |
| WebSocket chat (`ws-chat.controller`, socket.io + Redis adapter) | `/chat/*` trả 501 trong bản Go; cần thay bằng WS gateway Go riêng |
| MongoDB (`server.controller.ts` HTML pages) | Gateway Go không mở DB; các trang HTML defer |
| MySQL (mysql2) trong gateway | Không còn trong gateway Go |
| Jaeger tracing, Prometheus metrics app (`METRICS_PORT`) | Observability; Go chưa có exporter |
| S3/R2 upload nhạc (`POST /game-data/music`) | Cần AWS SDK; hiện chỉ `ThemMusic` + no-op upload |
| BullMQ job `scheduleStartItem`/`removeStartJob` (shop item) | Queue job; defer |
| Cron player_manager: `callApi`, `logDoanhThu`, `baoTriHangNgay` + redlock | Công việc nền; defer |
| Discord/Telegram alert (shop item, circuit breaker) | Defer |
| `GET /game/status` | Stub tối thiểu, chỉ báo redis có/không |

## Verify

```powershell
$env:PATH="C:\Program Files\Go\bin;$env:PATH"
go mod tidy
go build ./...
go vet ./...
go test ./... -count=1
```

Chưa chạy được `/health` + gọi thật gRPC trên máy này (không có DB/Redis/RabbitMQ/downstream đang chạy).
Cần set `.env` đủ `*_URL`, `JWT_SECRET`, `REDIS_URL`, `RABBIT_URL` rồi chạy 8 downstream trước.

## Cut-over

Chưa đổi `services.list`/deploy. Khi verify xong: đổi gateway NestJS → `dragonboy-api-gateway-go`,
build + `pm2 start` với `--cwd` đúng thư mục (binary đọc `.env` từ thư mục làm việc).
