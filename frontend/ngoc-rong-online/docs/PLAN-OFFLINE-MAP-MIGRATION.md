# Kế hoạch 1: thay toàn bộ map bằng dữ liệu từ Nro-Offline

Ngày: 2027-01-01

> Mục tiêu: thay toàn bộ map game hiện tại bằng 149 map trong
> `D:\Projects\Sources\Nro-Offline_src`, đồng thời viết lại lớp map, dữ liệu
> tile, hitbox, transition, NPC, effect và spawn để phù hợp hệ thống mới.
>
> Phạm vi: không thực hiện trong kế hoạch này. Tài liệu chỉ mô tả các đợt
> implementation, migration và nghiệm thu.

---

## 1. Tình trạng đã xác nhận

### Nguồn có thể dùng trực tiếp

| Loại nguồn | Đường dẫn/thành phần | Mục đích |
|---|---|---|
| Database offline | `D:\Projects\Sources\Nro-Offline_src\sql.zip\mad.sql` | Map, NPC, waypoint, mob, item, kỹ năng và shop |
| Tile map offline | `D:\Projects\Sources\Nro-Offline_src\src\data\girlkun\map\tile_map_data\` | Dữ liệu lưới map nguồn |
| Tile set offline | `...\map\tile_set_info`, `tile_set_info1` | Mô tả tile và loại tile |
| Effect offline | `...\map\eff_map\` | Effect theo map |
| Item nền/offline | `...\map\item_bg_map_data\` | Vật phẩm nền theo map |
| Ảnh nền offline | `...\res\x1 in jar\mapBackGround\` | Ảnh nền/vật nền theo ID |
| Ảnh tile/background offline | `...\res\x1 in jar\bg\`, `img\`, `mainImage\`, `t\` | Nguồn ảnh để ánh xạ và thử nghiệm |
| Jar server offline | `...\src\dist\mad.jar` | Code compiled tham khảo loader/model |
| Jar network/database offline | `...\src\dist\lib\GirlkunNetwork.jar`, `girlkundb-1.0.0.jar` | Tham chiếu protocol và database |

Các thư mục `.java` nguồn không nằm trực tiếp trong `Nro-Offline_src`. Khi kế
hoạch cần đọc code offline, lấy compiled class bằng `javap` từ `mad.jar`, rồi
ghi lại bằng Java/Gradle mới của source hiện; không decompile thành mã thay thế
chính thức nếu chưa xác nhận license hoặc origin.

### Nguồn offline

- `map_template`: 149 map, ID từ `0` đến `173`, có khoảng trống trong chuỗi ID.
- `tile_map_data`: 145 file dữ liệu tile.
- `item_bg_map_data`: dữ liệu nền/vật phẩm nền theo từng map.
- `eff_map`: dữ liệu effect theo từng map.
- `tile_set_info` và `tile_set_info1`: mô tả tile set.
- `npc_template`: 103 loại NPC.
- SQL và tài nguyên offline chứa tên map, NPC, waypoint, mob, tile và tọa độ.

### Source hiện tại

- Chỉ đăng ký khoảng 10 map tile/J2ME và khoảng 10 map ảnh riêng.
- Map đọc qua `.dat` có header `width,height` rồi đọc byte tile.
- Tile được cắt thành band `24x24` từ strip PNG.
- Hitbox dựa trên `MapCoBan`, `HitboxDat`, `MapTileJ2me`.
- Transition điều hướng từ tên map sang class/map ID.
- NPC và quái lấy server data/API theo `mapId`.

Kết luận: không copy nguyên thư mục map vì:

- Định dạng `.dat` offline và source hiện không hoàn toàn giống.
- Số chiều offline có thể khác chiều target.
- Tile index cần ánh xạ sang tile set riêng.
- Map ảnh, nền xa, hiệu ứng và hitbox không có trong `.dat` tile đơn thuần.
- Tên map offline và ID nội bộ cần dùng ID ổn định một nguồn.

---

## 2. Quy tắc dữ liệu đích

### 2.1 Không giữ hai cơ chế map

Yêu cầu bắt buộc: **thay toàn bộ map và code map bằng một source map thống nhất**,
không tạo thêm state trong đó map A dùng `MapScreen` riêng, map B dùng `MapTileJ2me`,
map C dùng ảnh riêng còn map D dùng loader khác.

Sau migration:

- Tất cả map 0–173 đều đi qua cùng `MapRegistry -> MapData -> MapRenderer ->
  MapCollision -> MapInteraction`.
- Không giữ cấu trúc chuyên biệt như `LangAruScreen`, `CaoNguyenXaydaScreen`,
  `BangNamekScreen`, `Map39`, `Map147`, `Map200` làm cơ chế render độc lập.
- Các class cũ chỉ được giữ tạm để chạy transition; sau khi migration xong phải
  xóa hoặc biến thành adapter không chứa collision/render/hitbox riêng.
- Tài nguyên map mới lấy toàn bộ từ offline là nguồn chính; tài nguyên của source
  cũ chỉ được dùng làm fallback tạm và không được để fallback che phủ dữ liệu map
  mới thiếu.

### Nguồn code tham khảo

**Source offline cần tham khảo:**

- Jar compiled: `D:\Projects\Sources\Nro-Offline_src\src\dist\mad.jar`.
- Class quan trọng:
  `com.girlkun.models.Template$MapTemplate`;
  `com.girlkun.models.map.Map`;
  `com.girlkun.models.map.Zone`;
  `com.girlkun.models.map.WayPoint`;
  `com.girlkun.services.MapService`;
  `com.girlkun.consts.ConstMap`.
- SQL: `mad.sql` là source của tên map, planet, waypoints, zones, mob và NPC.

Không sử dụng source offline hiện chỉ để copy class; các class trên chỉ là
contract/reference để xây lại hệ thống mới theo kiến trúc dragonball.

**Code hiện tại phải thay:**

- [MapTileJ2me.java](/D:/Projects/Sources/dragonball/frontend/ngoc-rong-online/core/src/main/java/dragonball/game/map/MapTileJ2me.java):
  loader `.dat` cũ, strip 24px và nước.
- [MapCoBan.java](/D:/Projects/Sources/dragonball/frontend/ngoc-rong-online/core/src/main/java/dragonball/game/map/MapCoBan.java):
  lifecycle và API dữ liệu map cũ.
- [MapTileScreen.java](/D:/Projects/Sources/dragonball/frontend/ngoc-rong-online/core/src/main/java/dragonball/ui/gameplay/map/MapTileScreen.java):
  factory map và switch `mapId`.
- [MapIdHelper.java](/D:/Projects/Sources/dragonball/frontend/ngoc-rong-online/core/src/main/java/dragonball/game/map/MapIdHelper.java):
  ánh xạ tên map cũ.
- [MapLifecycle.java](/D:/Projects/Sources/dragonball/frontend/ngoc-rong-online/core/src/main/java/dragonball/game/map/MapLifecycle.java):
  phân loại `J2ME_TILE`/`STANDARD` phải loại bỏ.
- Các file `ui/gameplay/map/*Screen.java`: renderer, bounds và transition riêng
  phải thay bằng renderer registry chung.
- [MainMenuScreen.java](/D:/Projects/Sources/dragonball/frontend/ngoc-rong-online/core/src/main/java/dragonball/ui/menu/MainMenuScreen.java):
  resume và chuyển map theo tên cũ phải đổi sang `mapId`.

### 2.1 Map ID là contract chính

- Giữ map ID từ SQL `map_template` là ID duy nhất.
- Không dùng lại danh mục ID cũ hỗn hợp trong source hiện như `39`, `40`,
  `1001`, `1002`.
- Bảng ánh xạ bắt buộc:

```text
offline map_template.id -> dragonball map_bases.id
offline map name        -> dragonball map_bases.name
```

- Tên hiển thị lấy từ `map_template.name`.
- Tên kỹ thuật như `lang-aru`, `doi-hoa-cuc` chỉ dùng nội bộ để đặt class/asset.

### 2.2 Mô hình map mới

Viết lại registry thay vì nhiều `if/else` hoặc nhiều screen riêng:

- `MapBase`: metadata, kích thước, tên, nền, tile set, planet.
- `MapRenderer`: vẽ tile, background, effect và lớp nước.
- `MapCollision`: sinh hitbox từ tile map và dữ liệu bục.
- `MapTransition`: waypoint vào/ra.
- `MapNpcRegistry`: NPC spawn.
- `MapMobRegistry`: spawn quái/boss.
- `MapItemRegistry`: item background/rương.

Tầng cũ `MapCoBan`, các screen `*Screen` dùng ảnh riêng, `MapTileChung`,
`MapTileJ2me` có thể:

- giữ làm adapter trong đợt 1,
- rồi tách/gộp sau khi toàn bộ 149 map chạy ổn;
- không giữ song song hai contract không rõ ràng sau đợt migration.

### 2.3 Hình ảnh

Nguồn ảnh bắt buộc và thứ tự chọn:

1. `src\data\girlkun\res\x1 in jar\mapBackGround\`:
   nền/map background theo ID.
2. `src\data\girlkun\res\x1 in jar\bg\`:
   tile/nền theo ID `b...`.
3. `src\data\girlkun\res\x1 in jar\img\`:
   tile, vật phẩm nền, NPC và sprite nhỏ theo phần còn lại.
4. `src\data\girlkun\res\x1 in jar\mainImage\`:
   sprite sheet lớn/ảnh total nếu được xác nhận.
5. `src\data\girlkun\res\x1 in jar\t\`:
   tile hoặc icon phụ, chỉ dùng sau khi mapping được kiểm tra.
6. `tile_map_data` và `tile_set_info` quyết định tile nào là geometry;
   không dùng tên file ảnh để đoán map.

Đối với asset hiện tại, các thư mục sau được xem là đích render, không phải
nguồn dữ liệu offline:

- `frontend/ngoc-rong-online/assets/map/j2me\`;
- `frontend/ngoc-rong-online/assets/map/traidat\`;
- `frontend/ngoc-rong-online/assets/map/xayda\`;
- `frontend/ngoc-rong-online/assets/map/namek\`;
- `frontend/ngoc-rong-online/assets/hieuung\`;
- `frontend/ngoc-rong-online/assets/nhanvat\npc\`.

Nếu offline có file nhưng không có bản ghi map tương ứng, không tự copy sang
asset cuối; phải thêm mapping vào metadata và tạo được map/load test trước.

Mỗi map cần các lớp tài nguyên:

- tile grid;
- tile strip/tileset;
- nền trước;
- nền sau;
- nền xa;
- water;
- item background;
- effect;
- hitbox/bục.

Tài nguyên offline `x1 in jar` có thể dùng làm nguồn. Phải xếp lại theo cấu trúc
asset dragonball hiện tại và cập nhật manifest `assets.txt`.

---

## 3. Công việc chuẩn bị

### Đợt 0 - Baseline

1. Chạy core, test và smoke test map hiện tại trước.
2. Chụp danh sách 149 map offline:
   - ID;
   - tên;
   - kích thước tile;
   - planet;
   - loại map;
   - cách thức dẫn qua.
3. Chụp danh sách 145 tile grid hiện có.
4. Đánh dấu ID offline không có `tile_map_data`.
5. Mã hóa source của hai bên thành:
   - `.dat` hiện tại;
   - `.dat` offline đã chuyển.
6. Commit riêng working tree bẩn hiện tại; không gộp map migration với package refactor.

### Đợt 1 - Công cụ chuyển dữ liệu

Viết tool kiểm tra và chuyển dữ liệu offline thành format client:

1. Đọc `map_template`.
2. Đọc `tile_map_data/<mapId>`.
3. Đọc header offline:
   - width;
   - height;
   - tile bytes.
4. Đọc `tile_set_info` và ánh xạ index sang strip.
5. Sinh `.dat` client nếu kích thước/binary khớp.
6. Sinh JSON metadata tạm để review:
   - map ID;
   - tên;
   - kích thước;
   - tile set;
   - plane;
   - waypoint.

Tool phải xuất báo cáo thay đổi khi một map:

- không có tile grid;
- kích thước không khớp;
- tile index vượt strip;
- không có background;
- không có NPC;
- không có waypoint.

Không ghi đè tài nguyên đích trước khi báo cáo cho từng map.

---

## 4. Migration theo từng lớp

### Đợt 2 - Dữ liệu map server

Thêm/thay PostgreSQL:

- `map_bases`: 149 bản ghi.
- `map_zones`: số zone từ `map_template.zones`.
- `map_waypoints`: chuyển từ cột `waypoints`.
- `map_npcs`: chuyển từ `npc_template` và spawn tọa độ.
- `map_spawn_items`: chuyển `item_bg_map_data` nếu cần.
- `map_effects`: chuyển `eff_map`.
- `map_tilesets`: metadata tile strip.

Giữ migration idempotent; chạy lại không tạo trùng waypoint/NPC/map.

### Đợt 3 - Tile và collision

1. Chuyển 145 file `tile_map_data` sang format client thực tế.
2. Ghép mỗi map với tile set từ `tile_set_info`.
3. Sinh:
   - `map/j2me/map<id>.dat`;
   - `map/j2me/map<id>_water.dat` nếu dữ liệu nước tồn tại;
   - `map/j2me/map<id>_buc.dat` nếu dữ liệu bục tồn tại.
4. Viết lại `MapTileJ2me.tai()` để:
   - đọc width/height an toàn;
   - validate độ dài byte;
   - validate tile ID;
   - không log success khi strip thiếu.
5. Viết lại collision:
   - tile đặc;
   - bục;
   - nước;
   - nền không đi qua;
   - kích thước pixel và tile đồng nhất.

Không dựa vào test profile riêng từng map cũ. Thay bằng kiểm tra từ dữ liệu grid.

### Đợt 4 - Background và effect

1. Extract asset offline theo map và loại.
2. Ánh xạ file sang `assets/map/<planet>/<map>/`.
3. Lưu metadata từng map:
   - background trước;
   - background sau;
   - sky;
   - effect;
   - parallax.
4. Viết renderer chung.
5. Xóa renderer riêng của 10 screen map cũ sau khi từng map được thay bằng registry.

### Đợt 5 - NPC và waypoint

1. Import 103 NPC template.
2. Chuẩn hóa tên và owner asset.
3. Sinh spawn vị trí từ SQL map.
4. Viết lại `MapTransition` theo waypoint.
5. Kiểm tra mọi cặp route hai chiều và portal.
6. Tạo fallback có log rõ khi NPC/asset không tồn tại.

Khởi tạo không được mặc định qua màn hình ảnh cũ để tránh map không khớp `mapId`.

### Đợt 6 - Rewrite registry và screen

Viết lại:

- `MapIdHelper`;
- `MapLifecycle`;
- `MapTileScreen`;
- `MapTransitionInfo`;
- `MainMenuScreen` map restore;
- realtime map update;
- camera/world bounds;
- monster spawn theo map;
- API NPC theo map.

Quy tắc runtime:

```text
mapId -> map_bases
      -> tile metadata
      -> renderer
      -> collision
      -> npc/effect/spawn
```

Không tra tên map để chọn map trong 149 trường hợp.

---

## 5. Thứ tự migration map

Ưu tiên theo risk:

1. Map 0–20: core Earth/Namek/Xayda.
2. Map có tile và waypoint đầy đủ.
3. Map chỉ có data tile, chưa có renderer riêng.
4. Map event, instance, arena, boss.
5. Map không có tile grid nhưng vẫn có template.

Mỗi đợt map cần chạy smoke test trước khi sang đợt tiếp:

- tải map;
- đứng trên mặt đất;
- chạm left/right boundary;
- jump/fall;
- waypoint;
- NPC;
- chuyển vùng;
- reconnect/relogin;
- resize màn hình.

---

## 6. Dữ liệu cần đối chiếu thủ công

Một số map có tên trùng hoặc gần trùng như `Trạm tàu vũ trụ`,
`Vách núi Aru`, `Đại hội võ thuật`, `Cổng phi thuyền`.

Quy tắc đối chiếu:

- ID và zone là khóa chính;
- tên không được là khóa duy nhất;
- map cùng tên ở planet khác giữ asset và planet riêng;
- không merge map chỉ vì tên giống nhau.

---

## 7. Testing

Thêm test:

- SQL offline: số map template bằng migration.
- 149 map đều có metadata.
- Mọi map có ít nhất width/height hợp lệ hoặc được đánh dấu không có tile.
- Mọi tile byte nằm trong phạm vi tile set.
- Mọi waypoint trỏ tới map tồn tại.
- Không có `mapId` trùng.
- Map 0–173 không mặc định sai map.
- MainMenu resume đúng map sau login.
- Realtime map sync trùng `mapId`, tên và bounds.
- `MapTileJ2me` validate kích thước trước khi System.arraycopy.
- Rendering không crash khi strip thiếu.
- Collision không dùng lớp nước để tạo đất.
- Chuyển 149 map không memory leak hoặc texture leak.

Build bắt buộc:

```powershell
cd frontend/ngoc-rong-online
.\gradlew.bat clean :core:compileJava :lwjgl3:compileJava --console=plain
```

---

## 8. Tiêu chí hoàn thành

- 149 map offline được đăng ký trong registry.
- Map tile có file `.dat` tương thích hoặc được renderer mới hỗ trợ trực tiếp.
- Không còn nhiều screen map viết collision riêng.
- `Map 39/40/41/147/153/182/200` không còn dùng class đặc biệt nếu đã được
  thay bằng registry chung.
- Transition, NPC, effect, tile, background và hitbox tải theo map ID.
- Re-login và chuyển map không quay về map cũ.
- Không còn fallback mặc định thành `MapLangAru` hoặc `strip1.png` trừ trường hợp
  dữ liệu thật sự thiếu.
- Toàn bộ test và smoke test 149 map pass.

---

## 9. Rủi ro

| Rủi ro | Giảm thiểu |
|---|---|
| Định dạng tile offline khác source hiện | Viết converter và validator, không copy binary |
| Thiếu 4 tile grid so với 149 map | Tạo metadata thiếu và renderer fallback có log |
| Tile set ID không khớp strip | Sinh bảng ánh xạ và kiểm tra tile index |
| Screen cũ hardcode tên map | Rewrite registry theo ID |
| 149 map làm build tăng đáng kể | Lazy-load texture/room, kiểm tra assets trước build |
| NPC/waypoint lệch tọa độ | Validation spawn, test từng map |
| Hitbox sai làm rơi nhân vật | Sinh collision từ tile và test surface từng cột |
| Ghép effect/item background thiếu format | Tách metadata riêng và implement loader sau tile |
