# Kế hoạch cấu trúc lại client DragonBall

Ngày rà soát: 2026-12-31  
Trạng thái: đề xuất, chưa bắt đầu đợt package tiếp theo.

## 1. Kết luận ngắn

Package gốc `dragonball` đã được chuyển và build `core` + `lwjgl3` thành công
(commit `4fd1261`). Cấu trúc bên trong `core` **chưa hợp lý để mở rộng lâu dài**:
package đang trộn domain, giao diện, transport và tiện ích; một số class rất lớn
và nhiều thành phần phụ thuộc vào state/static facade chung.

Nên tiếp tục tái cấu trúc, nhưng **không áp dụng nguyên xi cây thư mục trong
`RESTRUCTURE_PROPOSAL.md`**. Bản proposal đó gom nhiều thay đổi khác loại
(đổi package, đổi tên class, tách API, xóa socket, thay map screen và tách god class)
thành một cây đích lớn. Đề xuất này chia thành các đợt kiểm chứng được, tránh
đồng thời đổi cấu trúc và hành vi.

Giữ nguyên:

- Gradle 5 module (`core`, `lwjgl3`, `html`, `android`, `ios`).
- Package gốc `dragonball` trong core.
- Package launcher và application/OAuth identity `com.dang.dragonboy.*`.
- Wire protocol, assets và hành vi game trong các đợt move/rename source.

## 2. Tham khảo `an-phong-app`

`an-phong-app` dùng các nhóm dễ tìm:

- `src/autoload`: cấu hình, mạng, socket, data, game state, audio, social.
- `src/scenes`: Boot/Login/World; `scenes/world` chia map, motor, combat, life,
  loot, network thành các script hệ thống.
- `src/world`: đối tượng hiển thị trong world; `src/ui/hud` và `src/ui/panels`
  tách giao diện.
- `data/`: dữ liệu game riêng; `tools/tests` có kiểm tra parse script, smoke UI
  và mô phỏng combat mà không cần server.

Điểm nên học: **tên theo trách nhiệm**, ranh giới UI/world/network rõ hơn,
kiểm thử được phần thuần mà không cần server thật, và có công cụ smoke riêng.

Điểm không nên bê nguyên xi: `World.gd` vẫn là hub lớn chứa nhiều state, còn các
system truy cập/chỉnh state của hub qua `w` và nhiều property proxy. Cách này
tiện trong GDScript nhưng không nên biến thành một `World`/`GameContext` Java
khổng lồ hoặc service locator static. Java nên ưu tiên constructor rõ dependency,
class nhỏ và interface tại ranh giới cần test.

## 3. Hiện trạng DragonBall client

### Đang có nền tảng tốt

- Tách launcher theo nền tảng và giữ logic dùng chung trong `core`.
- `GameProto.java` đã được sinh lại từ `.proto`; đổi package root không làm đổi
  Go package hoặc identity của launcher.
- Có một số domain đã tương đối nhận diện được: session, item, player/monster,
  map/NPC, UI, audio và realtime.
- Backend Go đã có domain/API rõ (`auth`, `user`, `detu`, `item`, `game-data`,
  `game`) để làm từ điển thuật ngữ, không phải khuôn ép mọi class frontend.

### Vấn đề cần xử lý

- `du_lieu`, `giao_dien_*`, `he_thong`, `hien_thi`, `nhan_vat`, `quai`,
  `xu_ly_map` còn tên package tiếng Việt/gạch dưới; `network` lại gom nhiều
  domain khác nhau.
- `ApiService` xử lý auth, user, đệ tử và game-data; cần tách có kiểm soát thay
  vì chỉ di chuyển nguyên file sang package mới.
- `GameSocket` còn facade/Socket.IO cũ trong khi `GameSocketGo` là đường realtime
  đang dùng. Nhiều caller vẫn gọi các hàm `GameSocket.gui*`/`trade*`; phải phân
  loại chức năng còn cần, không xóa chỉ vì một implementation có vẻ legacy.
- `State_Management` được dùng rộng; `VeHUD` (~2968 dòng), `HUDPopupRenderer`
  (~1622), `NhanVat` (~1656), `DeTu` (~1538) và `DuLieuNguoiChoi` (~1015) là
  class lớn, không nên đổi tên và tách cùng một đợt.
- `ThemItemTest.java` là dữ liệu/logic seed dài, không phải test unit theo nghĩa
  thông thường.
- Chưa có bộ `core:test` làm lưới an toàn cho refactor.

### Đối chiếu công nghệ và contract với backend

- Không có sai lệch ngôn ngữ/công nghệ ở ranh giới chính: client là LibGDX/Java
  17; backend Go 1.25 cung cấp HTTP JSON qua API Gateway, còn gRPC chủ yếu là
  giao tiếp nội bộ giữa service. Client nên tiếp tục gọi gateway, không gọi
  trực tiếp từng gRPC service. PostgreSQL/Redis/NATS là hạ tầng backend, không
  cần đưa vào client.
- Realtime hiện là giao thức lai nhưng hai đầu tương ứng: WebSocket binary +
  protobuf cho movement/player sync, WebSocket text JSON cho monster events.
  Backend game handler hiện chỉ xử lý `PlayerMove` ở nhánh protobuf và monster
  events ở nhánh JSON; không được giả định chat/trade/cosmetic/wish đã có trên
  Go WebSocket.
- Có drift ở schema được copy giữa client và backend: field/message hiện giống
  nhau, nhưng `java_package` của backend là `com.dang.dragonboy.network.proto`,
  còn client là `dragonball.network.proto`. Backend sinh Go nên option này không
  đổi wire format, nhưng hai file không còn đồng nhất. Cần xác định backend
  `game.proto` là nguồn chuẩn, đồng bộ bản client, rồi generate Java theo
  package đích `dragonball.realtime.protocol`.
- Generated Java đang báo protobuf 4.33.4 trong khi `core` khai báo runtime
  4.37.0. Đây chưa chứng minh lỗi wire/runtime, nhưng cần khóa version generator
  và Java runtime có chủ đích. Version `protoc-gen-go` là lựa chọn riêng; không
  cần trùng số version Java, nhưng cần tái sinh ổn định từ schema chuẩn.
- API client có endpoint không khớp route gateway hiện tại: `GET /detu/de-tu/`
  so với `GET /detu/get`; `PUT /item/items` so với `POST /item/add-items`;
  `POST /item/itemUuids` so với `POST /item/by-uuids`. Một số call site đang
  dùng các method này, nên Đợt 3 phải chốt path, method và JSON shape bằng
  contract test; không chỉ đổi package.
- HTML/GWT hiện chưa build được: `:html:compileGwt` tìm
  `com/dang/dragonboy/Main.gwt.xml`, nhưng descriptor hiện ở
  `dragonball/he_thong/Main.gwt.xml`. Sau khi sửa ranh giới module, cần kiểm tra
  riêng khả năng GWT của `HttpURLConnection`, Java-WebSocket và Socket.IO trong
  `core`; có thể cần platform adapter thay vì dùng implementation JVM chung.
- `GameSocket.connect()` hiện gọi thẳng `GameSocketGo`; private
  `connectSocketIoLegacy()` không có caller. Tuy vậy Socket.IO dependency và
  nhiều method `GameSocket` vẫn còn, trong khi backend Go chưa có các event
  legacy đó. Phải kiểm kê caller/feature và chốt port sang gateway/Go hoặc
  loại bỏ có chủ đích trước khi xóa dependency.
- Toolchain frontend hiện không đồng nhất: Gradle wrapper 8.14.1, core/Android
  Java 17, GWT source level 11, còn iOS source/target 7 với RoboVM 2.3.24;
  đồng thời đang dùng AGP 8.6.0, LibGDX 1.14.2 và GWT 2.11.0. Vì vậy không thể
  nâng `sourceCompatibility` toàn repo lên một version mới mà chưa kiểm tra
  từng nền tảng.
- Backend modules đều khai báo Go 1.25.0, nhưng một số dependency như Redis,
  pgx và GORM lệch version giữa service. Chưa thấy manifest deployment đủ rõ
  để xác nhận version PostgreSQL/Redis/NATS đang chạy; phải kiểm kê nguồn deploy
  trước khi lên kế hoạch nâng các dịch vụ dữ liệu này.

### Chính sách nâng cấp công nghệ

- Mục tiêu là version stable mới nhất **được hỗ trợ bởi toàn bộ target cần giữ**,
  ưu tiên LTS cho runtime production; không đồng nhất “JDK dùng chạy Gradle” với
  “Java source/bytecode target”.
- Java 25 LTS là ứng viên để đánh giá, không phải mặc định ép toàn bộ core:
  phải kiểm tra Gradle/AGP, LibGDX, GWT, RoboVM, Android API và iOS trước. Nếu
  một nền tảng chưa hỗ trợ, cô lập phần tương thích hoặc ghi rõ target thấp hơn.
- Các nâng cấp Gradle/JDK, Android, GWT/iOS, LibGDX và protobuf phải tách bước
  để xác định nguyên nhân regression. Backend Go/dependencies cũng nâng theo
  service/workstream riêng, giữ nguyên HTTP/protobuf contracts trừ khi có đợt
  versioning API riêng.
- Không nâng database, cache hoặc broker chỉ vì có bản mới: cần biết version
  đang deploy, yêu cầu backup/migration và kiểm thử tương thích trước.

## 4. Cây package đích đề xuất

Đây là đích theo **domain + lớp client**, không phải yêu cầu tạo toàn bộ package
rỗng ngay một lần:

```text
dragonball/
  app/                 # Main, AppConfig, PlatformBridge, callback/factory
  session/             # trạng thái phiên, local storage; chưa tách model lớn
  api/
    auth/              # HTTP/OAuth auth adapters
    user/              # HTTP user/profile adapters
    disciple/          # API adapter theo backend disciple service
    item/              # API adapter theo backend item service
    gamedata/          # map/NPC/shop/music endpoints và DTO
  game/
    player/            # nhân vật người chơi, config/controller/offset
    disciple/          # đệ tử trong gameplay
    item/              # item model/logic và seed data
    skill/             # skill catalog/definition và skill người chơi
    map/               # map model, tile/hitbox/cache và định nghĩa map
    npc/               # NPC, loader/renderer/click handler/definitions
    monster/           # quái, manager, renderer
  realtime/
    client/            # WebSocket transport, connect/reconnect
    protocol/          # GameProto và protocol adapters
    state/             # realtime snapshots/frames nếu có model riêng
  ui/
    login/             # login screen và thành phần riêng của luồng đăng nhập
    menu/              # menu screen và thành phần riêng của menu
    gameplay/          # HUD, map overlay, inventory, popup trong game
    shared/            # widget/style dùng chung, chỉ tạo khi có dùng chung thật
  audio/
  input/
  util/                # helper tổng quát; logic thuộc domain đặt cạnh domain
```

Quy ước:

1. Tên package lowercase, tiếng Anh, không gạch dưới.
2. Tên file/class/enum thuộc source được chuyển cũng dùng tiếng Anh theo ánh xạ
   rõ ràng. Ví dụ: `DeTu` → `Disciple`, `NhanVat` → `PlayerCharacter`,
   `Quai` → `Monster`, `State_Management` → `SessionManager`. Dùng `disciple`
   thay `detu`; `character` là cách viết đúng.
3. Giữ nguyên field/message JSON/protobuf và tên trong protocol nếu đó là
   contract backend; không đổi nội dung game tiếng Việt (dialogue, item/map data,
   asset names) trong đợt Java naming.
4. `game/` là namespace gom các domain gameplay trực tiếp bên dưới: `player`,
   `disciple`, `item`, `skill`, `map`, `npc`, `monster`. Không thêm tầng
   `character/` hay `world/` nếu chỉ làm đường dẫn sâu hơn. API adapters nằm
   dưới `api/<domain>/`, không đặt model gameplay trong `api/`.
5. DTO được đặt cùng domain sở hữu nó; không tạo package `DTO` viết hoa.
6. `realtime/` ở root vì đây là ranh giới transport/protocol; nó chuyển event
   thành lời gọi domain thay vì để model gameplay phụ thuộc WebSocket. Schema
   và wire format không đổi; generated Java package có thể được chuyển cùng
   source khi cấu hình generator được cập nhật.
7. `ui/` ở root vì là lớp trình bày riêng. Bên trong chia theo screen/flow như
   `login`, `menu`, `gameplay`; thành phần HUD/popup nằm cùng flow gameplay.
   Chỉ đưa widget vào `shared/` khi nhiều flow thật sự dùng chung.
8. Package không quyết định một class phải bị chia nhỏ. Tách class lớn là đợt
   riêng sau khi có test/đặc tả hành vi.
9. Không chuyển hoặc đổi tên `assets/` trong các đợt Java package.

## 5. Các đợt thực hiện

### Tiêu chí cleanup áp dụng trong mọi đợt

- Sau mỗi lần chuyển/đổi tên, xóa bản source cũ hoặc package rỗng chỉ khi đã
  cập nhật toàn bộ references và compile/test xác nhận đường dẫn mới hoạt động.
- Dọn import thừa, code unreachable và helper trùng lặp khi chúng nằm ngay trong
  phần đang sửa; không trộn một đợt format/rewrite toàn repo vào refactor.
- Trước khi xóa file/class, kiểm tra references tĩnh lẫn cách dùng qua
  reflection, registry, tên string, asset/config và launcher. “Không thấy
  import” chưa đủ bằng chứng để kết luận file không dùng.
- Không sửa tay hoặc xóa generated code; sửa generator/source rồi regenerate.
  Asset chỉ xóa sau một đợt audit path và smoke test riêng.

### Đợt 0 — Chốt baseline và ranh giới (trước khi sửa source)

- Cập nhật proposal cũ để phản ánh package root `dragonball` và `GameProto`
  hiện tại; đánh dấu các ý tưởng chưa thực hiện, không để tài liệu cũ bị hiểu
  nhầm là trạng thái code.
- Ghi lại các Gradle task đang chạy được trên máy; chạy compile baseline cho
  `core`, `lwjgl3`, `html` và Android nếu SDK sẵn có.
- Ghi nhận lỗi baseline hiện tại của GWT module name; chưa kết luận các thư
  viện networking dùng trong `core` tương thích browser cho tới khi GWT compile
  đi qua bước load module.
- Thêm một số test characterization cho logic thuần có thể tách an toàn
  (parse/protocol, map ID/cache hoặc item helper); không dựng mock framework
  lớn chỉ để test getter.
- Lập mapping từ package/class hiện tại sang package/type đích theo từng domain;
  đánh dấu riêng generated code, DTO/serialization và các tên có thể bị dùng
  qua reflection. Không bắt đầu move hàng loạt khi các owner còn mơ hồ.
- Không sửa `applicationId`, OAuth IDs, URL mặc định hoặc asset path trong đợt
  package.

**Qua đợt khi:** baseline được ghi rõ; test/build hiện có xanh hoặc lỗi baseline
được ghi riêng; chưa có đổi hành vi.

### Đợt 0.5 — Nâng toolchain và dependencies

- Sau khi ghi nhận/fix lỗi cấu hình baseline, lập bảng current → target → lý do
  → platform hỗ trợ cho JDK/Gradle, AGP, LibGDX, GWT, RoboVM, protobuf và các
  dependency client đang dùng.
- Đánh giá JDK 25 LTS cùng latest stable tương ứng; nâng theo từng lớp, chạy
  build desktop/Android/HTML/iOS sau mỗi thay đổi có ảnh hưởng. Không nâng Java
  source/bytecode target vượt mức platform hỗ trợ.
- Lập workstream backend riêng cho Go và module versions; thống nhất các
  dependency lệch khi có kiểm thử từng service. Chỉ nâng PostgreSQL/Redis/NATS
  sau khi xác minh version deploy và quy trình migration.
- Giữ nguyên endpoint, JSON shape, protobuf field numbers và behavior trong
  đợt nâng toolchain; mọi thay đổi contract phải tách đợt và version riêng.

**Qua đợt khi:** version matrix được chốt, build/test theo platform xanh hoặc
blocker có owner/lý do rõ; không trộn nâng toolchain với package move.

### Đợt 1 — Đổi package và tên source cơ học

- Chuyển package đang có sang các package đích ở mục 4; đổi package, file và
  type name theo ánh xạ một-một tiếng Anh; cập nhật imports/call sites.
- Đây chỉ là rename: giữ nguyên method, field, thuật toán, asset path, protocol
  và flow runtime. Không tách/gộp class trong đợt này.
- `he_thong` tách theo file rõ ràng: app, audio, input; UI ngoài/trong nhập vào
  `ui.login`, `ui.menu` hoặc `ui.gameplay` theo flow; gameplay vào các package
  con tương ứng trong `game/`; transport
  realtime vào `realtime`.
- Tên package đích `detu` luôn đổi thành `disciple`; không để package/file/class
  tiếng Việt hoặc underscore trong source Java sau đợt này.
- `network` chưa tách `ApiService` bằng move-file đơn thuần; API extraction và
  DTO ownership làm ở Đợt 3, theo package top-level `api/<domain>/`.

**Kiểm chứng:** `clean` compile module liên quan; grep không còn package cũ
trong Java; kiểm tra launcher identities không đổi; mở/chạy desktop và smoke
đăng nhập/menu/map nếu cấu hình local sẵn.

### Đợt 2 — Chuẩn hóa realtime

- Đặt transport/protocol/client dưới `realtime/`; domain handlers gọi vào
  `game.player`, `game.map`, `game.monster` hoặc domain liên quan, không để
  model gameplay phụ thuộc ngược vào WebSocket client.
- Vẽ danh sách caller của `GameSocket`, `GameSocketGo` và protocol messages.
- Phân loại từng feature: Go protobuf, Go JSON text, HTTP gateway hay chưa có
  backend implementation; ghi rõ call site nào hiện vẫn emit qua Socket.IO.
- Với mỗi thao tác legacy: xác nhận còn được UI dùng không, server Go có API
  tương ứng không, hoặc feature phải được port/ẩn có chủ đích.
- Chuyển các call site cần thiết sang một realtime client có tên/trách nhiệm
  rõ; chỉ xóa Socket.IO facade sau khi không còn caller chức năng.
- Không âm thầm bỏ trade/chat/cosmetic/wish. Các feature chưa hỗ trợ phải được
  ghi rõ trước khi gỡ entry point.

**Kiểm chứng:** connect/reconnect, sync di chuyển, quái/skill, chat và từng
feature xã hội còn hỗ trợ; test parser/clock/batch offline.

### Đợt 3 — Tách client API theo domain

- Tách `ApiService` thành `api.auth`, `api.user`, `api.disciple`, `api.item`
  và `api.gamedata` dựa trên nhóm endpoint,
  dùng helper chung cho HTTP/JSON/errors, không copy-paste request code.
- Không tạo tầng `api.game.*`; các API adapter đặt trực tiếp theo domain dưới
  `api/`.
- Đối chiếu từng HTTP method/path/body/response với route gateway thực tế; sửa
  contract hoặc client theo nguồn chuẩn và thêm test cho các endpoint đang lệch.
- Chuyển DTO sang domain sở hữu; DTO dùng chung phải được xác định tường minh.
- Giữ nguyên URL, JSON shape, timeout, token/header và thông báo lỗi.

**Kiểm chứng:** test request/response cho từng domain; chạy đăng ký/đăng nhập,
profile, save/load, đệ tử, NPC/shop/music với backend local hoặc fixture.

### Đợt 4 — Kiểm chứng lifecycle map và screen

- Package/file đã được chuyển ở Đợt 1. Đợt này xác nhận ranh giới giữa map ID,
`ManHinh*`, `Map*`, NPC và asset; không chuyển lại package.
- Chỉ thêm registry/base screen nếu các map thật sự dùng chung lifecycle và
abstraction không làm thay đổi load/unload, camera, NPC hoặc collision.
- Không xóa các screen map cũ trong cùng commit tạo registry; giữ adapter cho
đến khi mọi map qua smoke test.

**Kiểm chứng:** vào/ra map, portal/teleport, camera, hitbox, NPC, mob và assets
cho từng nhóm map; test ít nhất map J2ME và map thường.

### Đợt 5 — Tách class lớn từng class

Thứ tự ưu tiên theo rủi ro/độ phụ thuộc:

1. Tách logic/data trong class seed item đã được rename ở Đợt 1; giữ nguyên dữ liệu.
2. `HUDPopupRenderer` hoặc popup độc lập, tách renderer theo trách nhiệm.
3. `VeHUD`: phân phối input, render, state/popup theo từng phần có test.
4. `PlayerCharacter` và `Disciple`: tách config, điều khiển, dữ liệu render sau khi xác định
   invariant/lifecycle.
5. `PlayerData`/`SessionManager`: thiết kế migration session riêng trước,
   không xóa singleton cho tới khi call sites được chuyển hết.

Mỗi class một PR/commit nhỏ; không tách nhiều god class cùng lúc.

### Đợt 6 — Dependency/session và kiểm thử đa nền tảng

- Thay global state từng flow bằng dependency/`GameContext` nhỏ, immutable khi
  phù hợp; tránh một context chứa mọi manager.
- Thêm unit test cho phần thuần và test seam cho HTTP/WebSocket; không bắt unit
  test phụ thuộc server thật.
- Chạy compile/build desktop, html, Android và iOS theo toolchain hiện có; các
  nền tảng không build được phải ghi rõ lý do.
- Với HTML/GWT, dùng transport/HTTP implementation tương thích browser qua
  platform adapter; không để API dùng `HttpURLConnection` hoặc WebSocket JVM
  phụ thuộc trực tiếp vào domain/gameplay code.
- Chỉ sau khi code và tests ổn định mới lập đợt độc lập đổi tên assets.

### Đợt 7 — Dọn phần thừa và chốt refactor

- Xóa source/file cũ, adapter tạm, alias hoặc đường code trùng chỉ khi đã chứng
  minh không còn caller và replacement đã qua kiểm thử.
- Dọn package rỗng, import/warning không cần thiết, helper trùng; cập nhật docs
  và scripts còn trỏ tới tên/path cũ.
- Không xóa asset chỉ vì không tìm thấy reference text; giữ việc đó cho audit
  asset riêng và xác nhận bằng runtime.

**Kiểm chứng:** chạy lại build/test sau cleanup; tìm references tới package/file
cũ; smoke login, menu và gameplay để đảm bảo cleanup không làm mất flow.

## 6. Rủi ro và nguyên tắc dừng

| Rủi ro | Cách giảm |
|---|---|
| Refactor package lộ coupling ẩn | Chuyển package theo một domain, compile ngay; không gom nhiều domain vào một lần |
| Xóa nhầm chức năng realtime đang được gọi | Audit caller + đối chiếu protocol/backend trước khi xóa |
| Xóa nhầm file dùng gián tiếp | Kiểm tra reflection, registry, string/config và runtime; không dựa riêng vào import search |
| Đổi asset path gây lỗi runtime dù compile xanh | Để asset rename sau cùng, grep path và chạy smoke runtime |
| Singleton/session gây regression login/logout | Test session persistence và flow login; chuyển dần, không thay toàn bộ cùng lúc |
| Proposal cũ mâu thuẫn trạng thái code | Cập nhật tài liệu sau mỗi đợt, ghi commit/test tương ứng |
| Môi trường thiếu SDK hoặc secret local | Không tạo secret giả trong repo; báo riêng task build không chạy được |

**Dừng đợt** nếu build/test đỏ do thay đổi mới, nếu chưa rõ feature legacy còn
cần hay không, hoặc nếu buộc phải đổi JSON/protocol/identity để làm package move.
Không sửa logic ngoài phạm vi để “làm xanh” compile.

## 7. Quyết định hiện tại

- Package root: `dragonball` — đã hoàn tất.
- Launcher package, OAuth/application identity — giữ nguyên.
- Đổi tên file/class một-một tiếng Anh đi cùng package move; tách/gộp class
  lớn vẫn để đợt riêng có test.
- Legacy Socket.IO: chưa quyết định xóa toàn bộ; phải audit feature trước Đợt 2.
- `DuLieuNguoiChoi` chứa nhiều domain: giữ nguyên trong package move; chỉ tách
  khi có model boundary và migration plan rõ.
- Assets: không đổi trong kế hoạch package hiện tại.

## 8. Kết thúc kế hoạch

Đã đóng đợt implementation có thể kiểm chứng trong workspace.

Hoàn thành:

- Package core và naming source cơ học.
- Domain API adapter, route contract và DTO ownership.
- Realtime entry point và phân loại feature theo backend hiện tại.
- Package UI theo screen/HUD/popup/inventory/map.
- Seed item và map lifecycle characterization.
- Session store seam và realtime feature support.
- Core test, core compile và lwjgl3 compile xanh.

Không thực hiện có chủ đích:

- Không rewrite toàn bộ `GameplayHUD`, `PlayerCharacter`, `Disciple`,
  `PlayerData` hoặc `PopupRenderer` trong một đợt vì thay đổi này có rủi ro
  gameplay/runtime cao và cần characterization test riêng.
- Không xóa `LegacyRealtimeTransport`, chat/trade/cosmetic/wish hay Socket.IO
  dependency khi backend Go chưa xác nhận implementation tương ứng.
- Không đổi asset path hoặc wire/protocol contract.
- Không nâng JDK/Gradle/AGP/GWT/RoboVM toàn repo; các nền tảng chưa hỗ trợ
  thay đổi version matrix.

Blocker môi trường:

- GWT chưa compile được do source FreeType và API/library JVM không tương thích
  browser; cần platform adapter riêng.
- Android chưa build được vì thiếu Android SDK (`ANDROID_HOME`/`sdk.dir`).
- iOS chưa build được trên Windows; cần macOS/Xcode/MobiVM toolchain.

Trạng thái: kế hoạch đóng, phần split lớn còn lại được chuyển thành backlog
riêng để tránh rewrite god class không có test behavior.

## 8. Tiến độ triển khai 2026-12-31

- Đợt 0:
  - Core và lwjgl3 compile baseline xanh trên Java 17 toolchain.
  - Ghi nhận Android bị chặn khi thiếu `ANDROID_HOME`/`sdk.dir`.
  - Ghi nhận iOS không build trên Windows.
  - Sửa GWT module inherit ban đầu và đưa `Main.gwt.xml` lên package root `dragonball` để GWT đi qua descriptor đúng package. GWT sau đó tiếp tục gặp các blocker browser/API cần platform adapter.
- Đợt 1 (mechanical, chưa trọn vẹn phần rename nested):
  - Dời source game sang các domain `app`, `session`, `ui`, `game/*`, `realtime/*` theo mapping.
  - Cập nhật package/call site ở core và toàn bộ launcher desktop/Android/iOS/HTML.
  - Core và lwjgl3 compile xanh sau move.
  - Đã dọn nested package cho flying/NPC và loại toàn bộ reference đến package Java cũ.
  - DTO/Templates và API extraction được giữ cho Đợt 3 để không trộn package move với contract extraction.
  - Chưa tách class lớn, chưa thay đổi API endpoint, protobuf wire format, asset hoặc identity launcher.
