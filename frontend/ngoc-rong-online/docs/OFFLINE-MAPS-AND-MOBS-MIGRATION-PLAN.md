# Kế hoạch thay map và quái theo Nro-Offline

## Mục tiêu

Đưa toàn bộ dữ liệu map và quái của source `D:\Projects\Sources\Nro-Offline_src` vào game hiện tại, thay dữ liệu map/quái cũ, đồng thời làm cho cách vẽ, kích thước, nền, vật thể, va chạm, spawn và chuyển map dùng một pipeline thống nhất. Không chép nguyên cả ứng dụng hoặc thay các hệ thống không liên quan.

“Giống source” được nghiệm thu ở cả dữ liệu và runtime: cùng map ID/nội dung, cùng tile/asset/layer và tọa độ, cùng danh sách quái/spawn; không chỉ kiểm tra project compile được.

## Nguồn và đích

### Nguồn tham chiếu

- Database gốc: `D:\Projects\Sources\Nro-Offline_src\sql.zip`, bảng `mad.sql` bên trong:
  - `map_template`: 149 map, gồm tên, tile set, background, waypoint, NPC và danh sách mob.
  - `mob_template`: 82 template quái/boss.
- Grid map: `D:\Projects\Sources\Nro-Offline_src\src\data\girlkun\map\tile_map_data\<mapId>`.
- Lớp phụ của map: `...\src\data\girlkun\map\item_bg_map_data\<mapId>` và `...\src\data\girlkun\map\eff_map\<mapId>`.
- Ảnh tile theo độ phân giải: các entry `data/girlkun/res/x2/<tileId>$<tileValue>` (và x1/x3/x4) trong `D:\Projects\Sources\Nro-Offline_src\src.zip`.
- Tài nguyên mob: các entry `data/girlkun/mob/x1/<id>` và `data/girlkun/mobtemplate/x1/<id>` trong `src.zip`.

### Đích trong project hiện tại

- Map assets: `frontend/ngoc-rong-online/assets/map/j2me/`.
- Map renderer/parser: `frontend/ngoc-rong-online/core/src/main/java/dragonball/game/map/`.
- Renderer màn chơi: `frontend/ngoc-rong-online/core/src/main/java/dragonball/ui/gameplay/map/MapTileScreen.java`.
- Mob model/renderer: `frontend/ngoc-rong-online/core/src/main/java/dragonball/game/monster/`.
- Seed và migration: `backend/seeds/`, `backend/migrations/`.
- API game data: `backend/dragonboy-game-data-service-go/`.

## Kiểm kê đã xác minh

- `mad.sql` trong `sql.zip` có 149 dòng `map_template` và 82 dòng `mob_template`.
- Thư mục grid source có 145 file ID số; project đích có 149 file `map<id>.dat` dạng số, trong đó các ID đích thêm ngoài source là 39, 40, 41 và 182.
- Đã so byte toàn bộ 145 grid source với file đích theo đúng số byte cần dùng: cả 145 file đều khớp hoàn toàn; 22 file nguồn có byte dư sau grid hợp lệ. Không cần chép lại các grid này. Cần điều tra riêng 4 map chỉ có ở đích và các ID không có grid theo source trước khi dọn dữ liệu cũ.
- Map0 nguồn có byte đầu `34 18` (hex), tức 52×24; file nguồn 1251 byte, file đích hiện tại 1250 byte. Phần cần dùng là 2 byte header và 52×24 byte grid; byte dư cuối nguồn được bỏ.
- Map147, map153 và map200 đích cũng khớp phần grid nguồn theo phép so toàn bộ 145 file. Header là 2 byte; kết luận cũ về header 3 byte là sai và không được dùng để sửa parser.
- `mob_templates_seed.sql` hiện có 82 template source, còn `assets/quai/` chỉ có 18 nhóm sprite không phải sprite source. Source có 79 file mob từ ID 0..81; thiếu file 28, 29, 30 (cần xác minh mapping alias, dự kiến tương ứng 7, 8, 9 theo tên/type).
- Trong source có 92 ảnh `res/x1 in jar/bg/`; project hiện có 53 ảnh khớp byte, thiếu 39. Source có 64 ảnh `res/x1 in jar/mapBackGround/`; project chưa có thư mục đích tương ứng. `item_bg_temp/x1` có 346 PNG và cả 346 file đích hiện khớp byte.
- Renderer hiện không vẽ `item_bg` trong `MapTileChung.ve()` và `MapTileScreen.veNenXa()` là no-op. `Monster.fromOfflineSpawn()` đang gán sprite theo pool fantasy chung thay vì template sprite của Nro-Offline. Đây là các chênh lệch code trực tiếp cần xử lý sau khi xác thực format.
- Worktree đang có nhiều thay đổi chưa commit liên quan map, spawn và renderer. Kế hoạch phải tích hợp các thay đổi này, không ghi đè hay revert chúng hàng loạt.

## Kế hoạch triển khai

### 0. Chốt quyền sử dụng và tạo điểm quay lui

1. Người dùng xác nhận sở hữu/kiểm soát quyền sử dụng và phân phối lại source code/tài nguyên map, mob và hình ảnh từ source tham chiếu.
2. Tạo nhánh/commit checkpoint riêng sau khi người dùng duyệt, đồng thời lưu hash và bản sao ngoài DB của các file sẽ bị thay.
3. Ghi snapshot database, map IDs, mob IDs, spawn counts và các thay đổi hiện có trong worktree. Không đưa dữ liệu production vào seed thử nghiệm.

### 1. Lập inventory chính xác từ source

1. Đọc `mad.sql` và xuất manifest có kiểm tra được cho toàn bộ 149 `map_template` và 82 `mob_template`.
2. Liệt kê grid, `item_bg_map_data`, `eff_map`, tile set và ảnh theo ID; báo rõ map nào thiếu grid/layer/ảnh.
3. So sánh source manifest với `docs/_baseline/offline-maps/`, assets đích, `offline_maps_seed.sql`, `mob_templates_seed.sql` và database hiện tại.
4. Chốt danh sách map thay thế và phần asset legacy cần bỏ, giữ hay chuyển đổi. Các map thiếu grid phải giữ đúng hành vi source (không tự dựng tile grid); giữ riêng manifest bằng chứng 145/145 grid trùng để tránh chuyển đổi lại dữ liệu đúng.

**Điều kiện qua bước:** danh sách khác biệt theo ID và nguyên nhân từng khác biệt được lưu trong report; không có map hoặc mob bị bỏ sót âm thầm.

### 2. Chuẩn hóa grid và tile renderer

1. Giữ định dạng runtime đã xác minh: `[width, height, width*height bytes tile]`; chỉ bỏ byte dư cuối nếu kiểm tra được chính xác kích thước.
2. Sửa converter để đọc byte nguồn, validate `width > 0`, `height > 0`, đủ body, không cắt thiếu; ghi file đích và report số byte nguồn/đích, kích thước và hash.
3. Thêm test cho header/body/byte dư và test tích hợp so sánh grid map0/map147/map153/map200 với source (không thêm bản sao tài nguyên có bản quyền vào test fixture).
4. Đối chiếu `mapId -> tileId`, `tile_top`, kích thước PNG, alpha, tile animation/variant và quy tắc scale. Không suy ra mapping từ tên file nếu chưa khớp `map_template.tile_id`/`tile_set_info`.
5. Đảm bảo map width/height, trục Y, camera, collision, one-way blocks, waypoint, tọa độ NPC/quái và giới hạn map cùng dùng một hệ pixel/tile.

**Điều kiện qua bước:** từng grid được xác thực tự động; map0 render đúng toàn chiều rộng 52×24 tile, không mất hàng/cột, không méo tỷ lệ hoặc lệch tọa độ.

### 3. Đồng bộ nền và các lớp trang trí

1. Dùng `map_template.bg_type/bg_id` để chọn đúng background từ resource nguồn; không tự đoán ID background hoặc reuse background theo nhóm map.
2. Chuyển `item_bg_map_data` và `eff_map` sang format đích có kiểm tra, giữ thứ tự bản ghi, trường tọa độ, layer và thời điểm vẽ.
3. Đưa parallax, vật thể foreground/background và hiệu ứng vào cùng pipeline render theo thứ tự đúng; kiểm tra alpha, scale và tọa độ trước khi bật cho toàn bộ map.
4. Bảo toàn hitbox và điểm đứng từ tileTop/one-way data; visual decoration không được làm đổi collision.

**Điều kiện qua bước:** screenshot so sánh source và game đích trên các map mẫu có đủ loại nền, item-bg, effect, tileTop và one-way platform; không có vật thể bay/lệch hoặc mất lớp.

### 4. Thay toàn bộ dữ liệu mob và boss

1. Upsert đầy đủ 82 `mob_template` từ `mad.sql`; xác thực ID, tên, type, HP, speed, range và thông số chiến đấu.
2. Parse cột `map_template.mobs` thành spawn theo map, giữ đúng template ID, level, HP và tọa độ. Làm rõ boss/spawn đặc biệt; không nhân đôi spawn khi seed chạy lại.
3. Cung cấp manifest sprite mapping cho toàn bộ template. Chuyển animation, frame bounds và scale theo đúng resource mob/mobtemplate; không để template thiếu ảnh rơi về sprite của quái khác mà không báo lỗi.
4. Cập nhật backend endpoint/repository/seed và frontend `Monster`/`MonsterRenderer` để dùng cùng source of truth. Loại spawn/quái cũ sau khi đã xác nhận snapshot và rollback.
5. Kiểm tra respawn, chuyển map, death state, collision và các hành vi boss riêng; chỉ thay ngoại hình không được làm sai state chiến đấu.

**Điều kiện qua bước:** 82 template được đối chiếu; số spawn theo từng map khớp source; mọi spawn hiển thị đúng sprite hoặc được ghi rõ là thiếu resource.

### 5. Thay dữ liệu map trong backend và nối client

1. Sinh seed idempotent từ manifest đã duyệt cho map metadata, waypoint, NPC spawn, mob spawn, zone, tile set và lớp map phụ.
2. Chạy trong transaction: backup → nạp bảng staging → kiểm tra khóa/foreign key/count → swap/upsert → xác nhận số lượng → mới dọn dữ liệu cũ.
3. Không đổi ID map tùy ý; cập nhật map mặc định/spawn user chỉ khi nó nằm trong yêu cầu migration và có test riêng.
4. Đảm bảo client chỉ nhận một map ID nhất quán qua auth, realtime, game-data, waypoint và DB; ngăn phản hồi cũ kích hoạt vòng lặp load map.

### 6. Nghiệm thu runtime và rollback

1. Chạy test parser/converter, `.\gradlew.bat :core:test :core:compileJava :lwjgl3:compileJava` và `go test ./...` cho các service thay đổi.
2. Smoke test ít nhất map0, map nhiều tile set, map có background/layer đặc biệt, map trong nhà, map có waypoint và map có boss; sau đó duyệt toàn bộ map ID.
3. Chụp ảnh runtime ở cùng viewport/zoom với source; kiểm tra đầu/cuối map, camera, vị trí spawn, collision, NPC, mob, background và không load lặp map.
4. Chỉ công bố migration hoàn tất khi report không còn map/mob thiếu hoặc có ngoại lệ được duyệt. Nếu lỗi, rollback asset/code/DB từ snapshot; không giữ trạng thái nửa source nửa legacy.

## Các file dự kiến cần thay khi triển khai

- `tools/offline-map-migration/Convert-OfflineMaps.ps1`, `Convert-TileData.ps1`, `Convert-TilePngs.ps1` và các script chuyển layer: parse/validate/manifest/hash, idempotency và báo lỗi.
- `frontend/ngoc-rong-online/core/src/main/java/dragonball/game/map/`: grid, tileset, tileTop, background, item-bg/effect, collision và map ID mapping.
- `frontend/ngoc-rong-online/core/src/main/java/dragonball/ui/gameplay/map/MapTileScreen.java`: thứ tự render/camera/map lifecycle.
- `frontend/ngoc-rong-online/core/src/main/java/dragonball/game/monster/`: sprite map, spawn, animation và state mob.
- `backend/seeds/`, `backend/migrations/`, `backend/dragonboy-game-data-service-go/`: dữ liệu và API map/mob.
- Các test tương ứng trong `frontend/ngoc-rong-online/core/src/test/` và test backend Go.

Danh sách cuối cùng chỉ chốt sau inventory ở Bước 1; không thay toàn bộ file ngoài phạm vi map/mob.

## Rủi ro và nguyên tắc

- Dữ liệu 145 grid đã khớp byte nhưng vẫn có thể hiển thị sai do tileId/ảnh/scale/layer/camera khác; build xanh không thay thế kiểm tra runtime.
- Nguồn có 149 map template nhưng 145 grid file; đối soát theo ID và xử lý map không có grid theo đúng source, không suy diễn map còn thiếu.
- Nguồn có 82 mob template và chỉ 79 file sprite; xác minh alias 28-30, frame metadata và spawn riêng biệt.
- Không ghi đè các thay đổi chưa commit hiện tại bằng thao tác copy hàng loạt.

