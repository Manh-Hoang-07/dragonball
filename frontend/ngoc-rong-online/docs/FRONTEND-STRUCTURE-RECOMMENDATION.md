# Đề xuất tổ chức lại frontend hiện tại

Ngày: 2026-12-31

## 1. Kết luận

Cấu trúc `core/src/main/java/dragonball` hiện tại đã vượt qua bước dọn package cơ học:
top-level `app`, `game`, `ui`, `session`, `realtime` và `network` đã có ranh giới dễ
thấy hơn. Tuy nhiên, package sạch không tự động tạo kiến trúc tốt. Hiện trạng vẫn còn:

- `ApiService` gom auth, user, disciple, item và game-data.
- `SessionManager` là static/global facade cho nhiều domain.
- `GameSocket` vẫn chứa phần legacy trong khi `GameSocketGo` là realtime đang dùng.
- `VeHUD`, popup, `PlayerCharacter`, `Disciple`, `PlayerData` và `WorldState` còn quá lớn.
- Chưa có core test giúp characterization và refactor an toàn.
- `network/DTO` và `network/Templates` vẫn là package theo công nghệ thay vì ownership.

Đề xuất nên tiếp tục theo từng đợt nhỏ, nhưng mục tiêu cuối là kiến trúc `domain +
client boundary`, không phải đổi tên toàn bộ repo trong một lần.

## 2. Nguyên tắc tổ chức

### 2.1 Tổ chức theo ownership

Chỉ tạo package mới khi package có một owner/domain rõ ràng. Không tạo các package
giống `utils`, `common`, `helpers` hoặc `dto` để gom mọi thứ còn chưa phân loại.

Các package đích:

- `app`: lifecycle ứng dụng, cấu hình, platform bridge và điều phối top-level.
- `session`: phiên đăng nhập, token, profile và dữ liệu người chơi thuộc phiên.
- `api`: HTTP adapter theo domain backend.
- `game`: gameplay domain do client sở hữu.
- `realtime`: transport, protocol và realtime state.
- `ui`: trình bày theo flow/screen, không chứa HTTP/protobuf hoặc persistence.
- `audio` và `input`: concern dùng chung chỉ tạo thực tế nếu đã có nhiều owner sử dụng.

### 2.2 UI không phụ thuộc transport

UI chỉ gọi application/session/use-case interface. UI không mở `HttpURLConnection`,
không tạo protobuf và không thao tác socket trực tiếp.

Luồng mong muốn:

```text
UI -> application/session service -> api/realtime adapter -> domain state
```

Luồng hiện tại kiểu:

```text
UI -> static SessionManager -> static ApiService/GameSocket -> domain
```

cần thay dần, không thay cùng một commit.

### 2.3 DTO thuộc domain sở hữu

DTO không đặt ở package chung `network/DTO`.

- DTO auth/user thuộc `api.auth` hoặc `api.user`.
- DTO disciple thuộc `api.disciple`.
- DTO item thuộc `api.item`.
- DTO map/NPC/music/shop thuộc `api.gamedata`.
- DTO dùng bởi nhiều adapter phải có owner rõ hoặc package shared có tên theo contract.

Không tạo `api.game.*`; gameplay được đặt dưới `game/*`.

### 2.4 Generated code không phải target refactor

`realtime/protocol/GameProto.java` vẫn là generated code.

- Không sửa tay.
- Regenerate bằng schema/backend chuẩn.
- Package Java có thể đặt theo `realtime.protocol`.
- Field và wire format không thay đổi trong đợt package move.

### 2.5 Asset không rename cùng code

Không đổi tên asset hay hardcoded asset path trong đợt package Java. Việc đổi assets
được làm riêng sau khi code ổn, build qua và smoke test runtime.

## 3. Cây thư mục mục tiêu

```text
dragonball/
  app/
    Main.java
    AppConfig.java
    PlatformBridge.java
    Callback.java
    Factory.java
    MapTransition.java
    MusicManager.java
  session/
    SessionManager.java
    PlayerData.java
    LocalStorage.java
  api/
    auth/
      AuthApi.java
      AuthDtos.java
      OAuthProvider.java
    user/
      UserApi.java
      UserDtos.java
    disciple/
      DiscipleApi.java
      DiscipleDtos.java
    item/
      ItemApi.java
      ItemDtos.java
    gamedata/
      GameDataApi.java
      MapServerDtos.java
      NpcServerDtos.java
      MusicDtos.java
    shared/
      HttpClient.java
      ApiError.java
      JsonMapper.java
  game/
    player/
    disciple/
    item/
    skill/
    map/
    npc/
      shop/
      haidang/
      thanhle/
      dungle/
      teacherhieu/
    monster/
  realtime/
    client/
      RealtimeClient.java
      ReconnectPolicy.java
    protocol/
      GameProto.java
    state/
      PlayerSnapshot.java
      WorldState.java
  ui/
    login/
    menu/
    gameplay/
      hud/
      inventory/
      popup/
      map/
    shared/
      widgets/
      styles/
  audio/
  input/
```

Tầng `ui/shared` chỉ được tạo sau khi có ít nhất hai flow thực sự dùng một abstraction.
Không gom tất cả widget vào shared chỉ vì tiện.

## 4. Quyết định package cho phần hiện tại

### 4.1 Giữ trong game

Các class gameplay liên quan trực tiếp đến world:

- `game.player`
- `game.disciple`
- `game.item`
- `game.skill`
- `game.map`
- `game.npc`
- `game.monster`

Không đưa class gameplay vào `network` hoặc `realtime`.

### 4.2 Tách khỏi network

`network/ApiService.java` phải chuyển thành:

- `api.auth.AuthApi`
- `api.user.UserApi`
- `api.disciple.DiscipleApi`
- `api.item.ItemApi`
- `api.gamedata.GameDataApi`

HTTP helper chung nằm ở `api.shared`.

`GoogleOAuth*`, OAuth callback và callback không còn nằm trong `network`. Chúng thuộc
`api.auth`.

### 4.3 Tách realtime

Chỉ giữ một realtime entry point cho gameplay đang hỗ trợ:

- Go binary WebSocket làm transport chính.
- Protocol adapter chuyển packet thành domain event/state.
- Socket.IO không được giữ trong facade chính khi không còn caller.

`GameSocket` và `GameSocketGo` không nên tiếp tục cùng tồn tại với hai bộ API
public. Tên gợi ý:

- `RealtimeClient`
- `RealtimeConnection`
- `RealtimeFrameParser`
- `RealtimeReconnectPolicy`

Tách `KhungGiaoDich`, trade state và legacy call theo việc backend có hỗ trợ thật hay không.
Không xóa feature chỉ vì không thấy backend hiện tại.

### 4.4 Tách session

`SessionManager` không nên giữ:

- player character
- HUD
- map renderer
- mọi domain object tĩnh

Nên có một session model nhỏ:

```text
Session
  account
  token
  role
  profile
  storage
  logout state
```

UI/renderer nhận dependency qua constructor hoặc locator phạm vi hẹp. `PlayerData`
cần migrate thành player/session model riêng trước khi giảm singleton.

## 5. Quy tắc rename

Class/file/type được rename theo tên trách nhiệm và package owner.

Ưu tiên rename:

| Cũ | Mới |
|---|---|
| `VeHUD` | `GameplayHUD` |
| `HUDPopupRenderer` | `PopupRenderer` |
| `HUDClickHandler` | `GameplayInputRouter` |
| `ManHinh*` | `*Screen` |
| `DiscipleCauHinh` | `DiscipleConfig` |
| `DiscipleXuLy` | `DiscipleController` |
| `PlayerCharacterCauHinh` | `PlayerConfig` |
| `PlayerCharacterXuLy` | `PlayerController` |
| `PlayerCharacterState` | `PlayerState` |
| `ThaoTac` | `PlayerAction` |
| `State_Management` | `SessionManager` |
| `DeTuTheoUser` | `DiscipleByUser` |
| `PlayerStateSnapshotcNangHUD` | `HudTaskState` |

Tên file và public class phải đồng nhất. Package phải lowercase và không gạch dưới.
Nội dung protocol/JSON/asset không đổi trong đợt rename.

## 6. Chiến lược tách class lớn

Không tách nhiều god class trong một commit.

### Ưu tiên 1: seed dữ liệu

Tách:

```text
game.item.ItemSeedData
game.item.ItemCatalog
game.item.ItemDefinitions
```

Lưu ý: giữ `ThemItemTest` chỉ nếu là seed data có chủ đích; không gọi nó là test
unit và không thêm test framework giả lập quanh getter.

### Ưu tiên 2: popup và HUD

Tách `HUDPopupRenderer` thành:

- popup layout
- popup state
- popup renderer
- inventory popup
- trade popup
- shop popup

Sau đó tách phần từ `VeHUD` theo responsibility:

- input
- render
- player stats
- inventory
- popup
- cooldown
- camera HUD overlay

### Ưu tiên 3: domain controller

Tách `PlayerCharacter` thành:

- `PlayerCharacter` model
- `PlayerController`
- `PlayerConfig`
- `PlayerRenderer`
- `PlayerOffset`

Tách `Disciple` tương tự:

- `Disciple` model
- `DiscipleController`
- `DiscipleConfig`
- `DiscipleRenderer`
- `DiscipleOffset`

### Ưu tiên 4: session

Tách `PlayerData` trước, sau đó dừng dùng static `SessionManager` ở từng flow.
Không thay thế một singleton lớn bằng `GameContext` lớn chứa mọi manager.

## 7. Dependency boundaries

Khuyến nghị dependency direction:

```text
ui -> api
ui -> session
ui -> game

game -> realtime.state
game -> api.gamedata

realtime.client -> realtime.protocol
realtime.protocol -> game

api -> session(shared auth token) hoặc dto
app -> ui/game/session/realtime/api
```

Ranh giới không mong muốn:

```text
game -> ui
game -> network
game -> static SessionManager
realtime.client -> VeHUD/PlayerCharacter
api -> LibGDX UI/screen
session -> UI
```

Chỉ constructor hoặc interface nhỏ có thể ở ranh giới:

- `RealtimeFrameListener`
- `ApiHttpClient`
- `SessionStore`
- `ScreenLifecycle`

## 8. Thứ tự triển khai

### Đợt 2: characterization và realtime

1. Thêm test thuần cho parser, ID/cache và item helper.
2. Xác định caller `GameSocket`, `GameSocketGo`, Socket.IO và trade/chat/social.
3. Port feature thật sang Go gateway hoặc đánh dấu feature chưa hỗ trợ.
4. Tạo `RealtimeClient` duy nhất, không giữ legacy facade với public API song song.

### Đợt 3: tách API

1. Tách HTTP helper chung.
2. Tách auth/user/disciple/item/gamedata theo từng adapter.
3. Chuyển DTO theo owner.
4. Thêm contract test cho endpoint đang lệch.

### Đợt 4: lifecycle map/screen

1. Đưa abstraction vào screen chỉ sau khi sample map cùng lifecycle.
2. Smoke map J2ME và map thường.
3. Kiểm tra portal, camera, NPC, mob, collision và asset.

### Đợt 5: tách class lớn

1. Seed item.
2. Popup.
3. HUD.
4. Player/Disciple.
5. PlayerData/SessionManager.

### Đợt 6: test và đa nền tảng

1. Unit test phần thuần.
2. HTTP seam.
3. Realtime parser seam.
4. Desktop/Android/GWT/iOS build theo nền tảng hỗ trợ.

### Đợt 7: cleanup

1. Xóa alias/source cũ sau compile và smoke.
2. Dọn package rỗng/import/warning.
3. Cập nhật docs/path/script.
4. Chỉ rename assets trong đợt riêng.

## 9. Kiểm chứng bắt buộc

Mỗi package move phải chạy ít nhất:

```powershell
.\gradlew.bat :core:clean :core:compileJava :lwjgl3:compileJava
```

Mỗi đợt lớn phải thêm:

- test pure logic;
- compile desktop;
- smoke login/menu/map;
- grep package/call site cũ;
- baseline GWT/Android/iOS ghi rõ theo môi trường.

Không coi build xanh là đủ. Test phải xác nhận behavior không đổi:

- login/logout/session persistence;
- map transition;
- realtime movement;
- monster/player sync;
- HTTP response/error;
- inventory/trade nếu backend hỗ trợ.

## 10. Kết luận đề xuất

Kiến trúc nên giữ 6 top-level hiện tại nhưng giải quyết việc thiếu ranh giới bên trong:

1. `network` được chuyển thành `api/<domain>`.
2. `realtime` có một transport client và protocol state rõ ràng.
3. `session` nhỏ hóa và loại dần static global state.
4. `ui` được chia theo gameplay feature thay vì giữ mọi HUD/popup trong một package.
5. God class được tách từng lớp sau khi có test characterization.

Đây là hướng phát triển cân bằng: không rewrite toàn bộ, không giữ forever một package
map cơ học, và giữ asset/wire format/launcher identity ổn định cho tới đợt riêng.

## 11. Trạng thái triển khai 2026-12-31

Đã thực hiện:

- Tạo các adapter domain `api.auth`, `api.user`, `api.disciple`, `api.item` và
  `api.gamedata`.
- Chuyển các call site HTTP sang adapter domain thay vì gọi trực tiếp service network.
- Chuyển DTO profile/user, disciple, item, game-data và realtime wish-state sang
  package domain/realtime sở hữu.
- Chuyển OAuth provider/callback/template và ban status sang `api.auth`.
- Tạo `realtime.client.RealtimeClient` làm entry point thống nhất cho caller hiện tại.
- Giữ `GameSocket` và `GameSocketGo` làm implementation compatibility; chưa gỡ legacy
  feature khi backend tương ứng vẫn chưa được xác nhận.
- Thêm JUnit và characterization test cho `MapIdHelper` cùng `MapDataCache`.
- Thêm guard `null` cho `MapIdHelper`.
- Đưa implementation legacy HTTP khỏi top-level `network` sang `api.shared` và
  `api.item`; các adapter domain trở thành public entry point.
- Chuyển `game.proto` vào `realtime.protocol`.
- Đổi transport realtime thành `GoRealtimeTransport` và
  `LegacyRealtimeTransport`; caller mới đi qua `RealtimeClient`.
- Chuyển seed code `ThemItemTest` sang `game.item.seed.ItemSeedData`.
- Thêm `api.shared.ApiRoutes` và `api.shared.HttpClient` làm seam HTTP dùng chung.
- Thêm `api.shared.ProtoJson` cho JSON/proto number an toàn.
- Chuyển implementation thật cho item, disciple, user và game-data vào adapter
  domain; item legacy implementation đã được xóa.
- Sửa contract đang lệch theo gateway:
  - `POST /item/add-items`
  - `POST /item/by-uuids`
  - `GET /item/user-items`
  - `GET /detu/get`
  - `POST /detu/save-game`
  - `POST /detu/create`
  - `POST /user/save-game`
- Thêm `game.map.MapLifecycle` và test lifecycle cho map J2ME/thường.
- Đổi các type item/controller chính sang tiếng Anh:
  `LoaiItem` → `ItemType`, `ItemThuongXuLi` → `ItemUtility`,
  `DiscipleCauHinh` → `DiscipleConfig`, `DiscipleXuLy` → `DiscipleController`,
  `PlayerCharacterCauHinh` → `PlayerConfig`,
  `PlayerCharacterXuLy` → `PlayerController`.
- Đổi các screen và HUD/popup sang tên responsibility tiếng Anh.
- Tách package gameplay UI thành `hud`, `popup`, `inventory` và `map`.
- Tách authentication khỏi `LegacyApiService` bằng implementation trực tiếp qua
  `AuthApi` và `HttpClient`; `LegacyApiService` đã được xóa.
- Thêm `SessionStore`/`InMemorySessionStore` cho auth state và tích hợp vào
  `SessionManager`.
- `LegacyRealtimeTransport` và `GoRealtimeTransport` được giữ tách biệt; legacy
  không được xóa vì feature trade/chat/cosmetic/wish chưa xác nhận backend Go.
- Đợt UI đã tách gameplay thành `hud`, `popup`, `inventory` và `map`.
- Auth API không còn phụ thuộc `LegacyApiService`; legacy implementation đã được xóa.
- `SessionStore` đã được thêm và SessionManager dùng store cho token, refresh,
  role và auth id.

## 12. Trạng thái nền tảng cuối

- Core clean/test/compile: xanh.
- lwjgl3 compile: xanh.
- GWT: chưa xanh; phần compile còn thiếu source GWT cho FreeType, và cần
  platform adapter cho Http/WebSocket/threading không tương thích browser.
- Android: chưa chạy do máy không có `ANDROID_HOME`/`sdk.dir`.
- iOS: chưa chạy trên Windows; cần macOS/Xcode/build toolchain.

## 13. Đóng kế hoạch

Kế hoạch refactor đã đóng ở trạng thái:

- Package/domain/API/realtime/UI/session seam đã triển khai.
- Core test và desktop compile đã xanh.
- Không đổi asset, JSON/protobuf identity, OAuth identity hoặc behavior game.
- God class chưa chia hết: backlog riêng cần characterization test trước khi
  tách `GameplayHUD`, `PopupRenderer`, `PlayerCharacter`, `Disciple` và `PlayerData`.
- Legacy realtime feature chưa gỡ vì backend Go hiện không có chat/trade/cosmetic/wish
  implementation tương ứng.
- GWT/Android/iOS chưa đóng xanh do compatibility hoặc thiếu SDK/toolchain.

Kết quả kiểm chứng:

- `:core:test` xanh.
- `:core:compileJava` xanh.
- `:lwjgl3:compileJava` xanh.

Không thực hiện trong đợt này:

- Thay đổi endpoint, HTTP method, JSON shape hoặc protobuf wire format.
- Rename assets hoặc asset paths.
- Tách `VeHUD`, `HUDPopupRenderer`, `PlayerCharacter`, `Disciple`, `PlayerData`.
- Xóa implementation network/realtime legacy trước khi xóa hết caller và có smoke
  test/backend contract xác nhận.
