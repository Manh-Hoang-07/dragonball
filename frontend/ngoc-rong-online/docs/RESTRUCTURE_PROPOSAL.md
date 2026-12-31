# Đề xuất thiết kế lại cấu trúc — ngoc-rong-online (frontend)

(Ngày cập nhật: 2026-12-31. Trạng thái: đã hoàn tất rà soát baseline; chưa thực hiện package move.)
Phạm vi: **toàn bộ** `frontend/ngoc-rong-online/`
(kể cả `assets/`, 4 launcher, file gốc), không chỉ `core/`.
Quy tắc bạn chốt: **các phần không hợp lý thì theo backend** (domain, tên, realtime),
**tên thư mục và tên file toàn tiếng Anh**. Chưa di chuyển file nào.

## 0. Chuẩn backend lấy làm thước đo (đã kiểm tra)

- 11 service Go trong `backend/`: `dragonboy-auth-service-go`, `-user-service-go`,
  `-detu-service-go`, `-item-service-go`, `-game-service-go`, `-game-data-service-go`,
  `-pay-service-go`, `-admin-service-go`, `-queue-service-go`,
  `-social-network-service-go`, `-api-gateway-go`.
- Cấu trúc service chuẩn: `cmd/` (điểm vào), `internal/` (logic), `proto/` (contract).
  Trong `internal/`: `app`, `config`, `protocol`, `transport`, `db` và domain
  (`auth`, `item`, `game/{player,monster,state,loop}`, `transport/ws`, `protocol/binary`).
- REST qua api-gateway theo domain: `/auth/*`, `/user/*`, `/detu/*`, `/item-web`,
  `/game-data/*`. Proto: `auth.proto`, `user.proto`, `detu.proto`, `item.proto`,
  `game-data.proto`, `game.proto` (package `game`), `pay.proto`, `admin.proto`,
  `social-network.proto`.
- Realtime duy nhất: **binary WebSocket tới `game-service`** (`transport/ws` +
  `protocol/binary`, `proto/game.proto`). Socket.IO NestJS đã chết.
  Bằng chứng ở frontend: `GameSocket.connect()` chỉ ủy quyền `GameSocketGo.connect()`,
  `connectSocketIoLegacy()` không còn caller, comment trong code ghi rõ.

Frontend được sắp theo **domain của backend**, không theo màn hình:
`auth`, `user`, `detu`, `item`, `game`, `game-data` + lớp trình bày riêng của
client (`ui`, `world`, `audio`, `input`, `session`).

## 1. Đánh giá hiện trạng (tóm tắt)

- **Giữ**: vỏ Gradle 5 module (`lwjgl3`, `html`, `core`, `android`, `ios`), Java 17,
  launcher tách riêng, `Map39`–`Map41` mẫu tốt, `ManHinhMapTile` mẫu tốt.
- **Đổi**: 15 màn hình map không có lớp cha chung; `GameSocket` (Socket.IO) là facade
  chết, 64 caller dùng `GameSocket.gui*`/`trade*` đã bị NPE; `State_Management` trong
  37 file; `VeHUD` 2.968 dòng; tên package/file tiếng Việt + gạch dưới; không có test;
  `GameProto.java` 8.643 dòng sinh tay, chưa có task protoc; `app/` (pid + mp3) và
  5 file `.md` chen ở gốc; `assets/` tên tiếng Việt và chứa dấu tiếng Việt
  (`aura sấm`, `Cađíc_base`).

## 2. Cây thư mục đề xuất — toàn bộ `ngoc-rong-online/`

### 2.1 Gốc + launcher (giữ nguyên cấu trúc, chỉ dọn file thừa)

```
ngoc-rong-online/
  build.gradle                      # giữ nguyên
  settings.gradle                   # giữ nguyên: lwjgl3, html, core, android, ios
  gradle.properties, gradlew, gradlew.bat   # giữ nguyên
  gradle/wrapper/                   # giữ nguyên
  .editorconfig, .gitattributes, .gitignore, LICENSE, README.md   # giữ nguyên
  docs/                             # <— mới: tài liệu kỹ thuật
    RESTRUCTURE_PROPOSAL.md         # file này
    Android-Port.md                 # ← chuyển từ gốc
    Networking-MMORPG-2D.md         # ← chuyển từ gốc
    NpcLoading.md, NpcShopItem.md, IOS-BUILD.md   # ← chuyển từ gốc
  assets/                           # xem 2.2 (đổi tên ở Đợt 8)
  core/                             # xem 2.3

  android/                          # giữ nguyên (launcher Android)
    AndroidManifest.xml, build.gradle, proguard-rules.pro
    res/                            # mipmap-*, values/strings.xml, values/styles.xml
    src/main/java/com/dang/dragonboy/android/
      AndroidLauncher.java
      AndroidGoogleOAuth.java

  ios/                              # giữ nguyên (launcher iOS)
    build.gradle, Info.plist
    src/main/java/com/dang/dragonboy/ios/
      IOSLauncher.java
      IOSGoogleOAuth.java

  lwjgl3/                           # giữ nguyên (launcher desktop)
    build.gradle, nativeimage.gradle
    icons/                          # logo.icns, logo.ico, logo.png
    src/main/java/com/dang/dragonboy/lwjgl3/
      Lwjgl3Launcher.java
      StartupHelper.java
    src/main/resources/             # libgdx*.png

  html/                             # giữ nguyên (launcher GWT)
    build.gradle
    src/main/java/com/dang/dragonboy/
      GdxDefinition.gwt.xml
      GdxDefinitionSuperdev.gwt.xml
      gwt/GwtLauncher.java
    webapp/                         # index.html, refresh.png, styles.css, WEB-INF/web.xml

  # XÓA: app/  (app.pid + 6 file mp3 ~26 MB, thư mục chạy, không phải source)
  # XÓA: .gradle/, build/, core/build, android/build, html/build, lwjgl3/build
  #      (tự sinh, đã có trong .gitignore)
```

> Về đường dẫn dài `core/src/main/java/com/dang/dragonboy/`: đây là quy ước bắt buộc
> của Gradle + Java (`src/main/java/<package>`), không rút được nếu không đổi build.
> Phần `com.dang.dragonboy` chỉ có thể rút thành `com.dragonboy` (bớt 1 đoạn) —
> là một thay đổi riêng, 177+ file + 4 launcher, để quyết ở mục 5. Trong cây dưới
> đây tôi chỉ ghi đường dẫn này một lần rồi liệt kê các package con bên dưới.

### 2.2 `assets/` — đổi tên tiếng Anh (Đợt 8, sau khi code ổn định)

Tên hiện tại có tiếng Việt, gạch dưới, khoảng trắng và dấu: `hieuung`, `nhanvat`,
`vatpham`, `kynang`, `nhacnen`, `hud/giaodienngoai`, `map/traidat`, `aura sấm`,
`Cađíc_base`. Đổi tên phải kèm việc grep toàn bộ chuỗi đường dẫn hardcode trong
code (`hieuung/`, `nhanvat/`, `vatpham/`, `kynang/`, `map/`, `hud/`, `nhacnen/`).

```
assets/
  audio/                            # ← nhacnen/ (nhạc nền)
  characters/                       # ← nhanvat/ (1.191 file)
    earth/                          # ← nhanvat/traidat
    namek/                          # ← nhanvat/namek
    xayda/                          # ← nhanvat/xayda
    detu/                           # ← nhanvat/detu
    costumes/                       # ← nhanvat/caitrang
    npc/                            # ← nhanvat/npc (admin_* → haidang, thanhle, dungle, teacher-hieu...)
  effects/                          # ← hieuung/ (hiệu ứng: aura, gacha, rong_than, tele...)
  gacha/                            # ← gacha/
  fonts/                            # ← font/
  hud/                              # ← hud/ (198 file)
    menu/                           # ← hud/giaodienngoai
    game/                           # ← hud/giaodientrong
  items/                            # ← vatpham/ (291 file: đồ, phụ trợ, cánh, vé quay...)
  maps/                             # ← map/ (134 file)
    earth/                          # ← map/traidat
    namek/                          # ← map/namek
    xayda/                          # ← map/xayda
    j2me/                           # ← map/j2me (map39, 40, 41, 147, 153, 182, 200 .dat/.png)
    overview/                       # ← map/ban_do
  monsters/                         # ← quai/ (90 file)
  skills/                           # ← kynang/ (35 file: icon kỹ năng)
  assets.txt                        # tự sinh bởi Gradle (generateAssetList) — giữ
```

### 2.3 `core/` — chi tiết từng file (theo domain backend)

```
core/
  build.gradle                      # + task protoc sinh GameProto từ proto/game.proto
  src/main/java/com/dang/dragonboy/
    app/                            # điểm vào + cấu hình + điều phối
      Main.java                     # ← he_thong/Main.java
      AppConfig.java                # ← he_thong/AppConfig.java
      PlatformBridge.java           # ← he_thong/PlatformBridge.java
      MapTransitionInfo.java        # ← he_thong/ThongTinChuyenMap.java
      Callback.java                 # ← he_thong/Callback.java
      Factory.java                  # ← he_thong/Factory.java
      PlayerStateSnapshot.java      # ← he_thong/TrangThaiChu.java (x, y, state)
    session/                        # phiên người dùng, thay State_Management
      Session.java                  # ← du_lieu/State_Management.java
      LocalStorage.java             # ← du_lieu/LocalStorage.java
      PlayerSession.java            # ← du_lieu/DuLieuNguoiChoi.java (tách phần session)
      PlayerStats.java              # ← phần stats trong DuLieuNguoiChoi
    auth/                           # domain auth-service
      AuthApi.java                  # ← ApiService: /auth/register, login, login-google, profile, ban
      GoogleOAuthProvider.java      # ← network/GoogleOAuthProvider.java
      GoogleOAuth2Desktop.java      # ← network/GoogleOAuth2Desktop.java
      GoogleLoginCallback.java      # ← network/GoogleLoginCallback.java
      BanStatus.java                # ← network/TrangThaiApiGetBan.java
    user/                           # domain user-service
      UserApi.java                  # ← ApiService: /user/profile, save-game, balance-web, use-*-web
      UserResponse.java             # ← network/DTO/UserResponse.java
      ProfileResult.java            # ← network/DTO/ProfileResult.java
    detu/                           # domain detu-service (tên đúng proto detu.proto)
      Detu.java                     # ← du_lieu/DeTu.java (1.538 dòng — tách tiếp ở Đợt 4)
      DetuApi.java                  # ← ApiService: /detu/de-tu/, save-game, create-de-tu
      DetuState.java                # ← du_lieu/TrangThaiDeTu.java
      DetuConfig.java               # ← nhan_vat/DeTuCauHinh.java
      DetuController.java           # ← nhan_vat/DeTuXuLy.java
      DetuOffset.java               # ← nhan_vat/AvatarDoOffsetDeTu.java
      DetuCostumeOffset.java        # ← nhan_vat/CaiTrangOffsetDeTu.java
      DetuByUser.java               # ← network/DTO/DeTuTheoUser.java
    item/                           # domain item-service
      Item.java                     # ← item/Item.java
      ItemData.java                 # ← item/ItemData.java
      ItemType.java                 # ← item/LoaiItem.java
      ItemUseService.java           # ← item/ItemThuongXuLi.java
      ItemApi.java                  # ← network/ApiItemService.java (+ /user/item-web, use-item-web)
      ItemPayload.java              # ← network/DTO/ItemCanLuu.java
      WebItem.java                  # ← network/DTO/ItemWeb.java
      UseItemResponse.java          # ← network/DTO/UseItemResponse.java
      ItemPrice.java                # ← network/DTO/Price.java
      testdata/                     # <— dữ liệu seed, không phải test
        ItemSeedData.java           # ← item/ThemItemTest.java
    game-data/                      # domain game-data-service
      GameDataApi.java              # ← ApiService: /game-data/map/npcs, npc-shop, music
      MapServerData.java            # ← xu_ly_map/MapServerData.java
      NpcServerData.java            # ← xu_ly_map/NpcServerData.java
      ShopItemServerData.java       # ← network/DTO/ShopItemServerData.java
      MusicServerData.java          # ← network/DTO/MusicServerData.java
    game/                           # domain game-service (realtime, theo backend)
      realtime/                     # ← websocket/ (xóa Socket.IO, chỉ còn WS binary)
        GameClient.java              # ← websocket/GameSocketGo.java (WS binary duy nhất)
        GameClientEvents.java        # ← phần còn lại của GameSocket.java sau khi bỏ Socket.IO
        PlayerState.java             # ← websocket/PlayerState.java
        PlayerSnapshot.java          # ← websocket/PlayerSnapshot.java
        WorldState.java              # ← websocket/WorldState.java
        PlayerActions.java           # ← websocket/ChucNangPlayer.java
        Frame.java                   # ← websocket/KhungChung.java
        TradeFrame.java              # ← websocket/KhungGiaoDich.java
        TradeState.java              # ← websocket/TrangThaiHanhTrangGd.java
        ServerMode.java              # ← websocket/MOD_SERVER.java
        protocol/
          GameProto.java             # sinh từ game.proto (Đợt 0: thêm task protoc)
          game.proto                 # ← network/proto/game.proto (đúng tên backend)
      player/                       # ← backend game/player
        Player.java                  # ← nhan_vat/NhanVat.java (1.656 dòng — tách tiếp Đợt 4)
        PlayerConfig.java            # ← nhan_vat/NhanVatCauHinh.java
        PlayerController.java        # ← nhan_vat/NhanVatXuLy.java
        PlayerState.java             # ← nhan_vat/TrangThai.java (enum: IDLE, MOVING, JUMPING...)
        PlayerOffset.java            # ← nhan_vat/AvatarDoOffset.java
        CostumeOffset.java           # ← nhan_vat/CaiTrangOffset.java
        ModularOffset.java           # ← nhan_vat/DoLechModular.java
        MultiplayerRenderer.java     # ← nhan_vat/MultiplayerRenderer.java
        FlyingConfig.java            # ← nhan_vat/van_bay/VanBayCauHinh.java
        asset/
          AssetMulti.java            # ← nhan_vat/AssetMulti.java
          AssetsDemo.java            # ← nhan_vat/AssetsDemo.java
      monster/                      # ← backend game/monster
        Monster.java                 # ← quai/Quai.java
        MonsterManager.java          # ← quai/QuaiManager.java
        MonsterRenderer.java         # ← quai/MonsterRenderer.java
        MonsterSpriteDef.java        # ← quai/QuaiSpriteDef.java
        HitEffect.java               # ← quai/HieuUngDanh.java
      skill/
        SkillCatalog.java            # ← skill/SkillCatalog.java
        SkillDef.java                # ← skill/SkillDef.java
        PlayerSkills.java            # ← hien_thi/SkillNhanVat.java
    world/                          # map + NPC (lớp client, không có backend riêng)
      Map.java                      # ← xu_ly_map/MapCoBan.java (abstract)
      MapRegistry.java              # <— mới: id → MapDef (thay 15 ManHinh* + 24 Map*)
      MapDef.java                   # <— mới: metadata 1 map (id, tên, background, NPC, lối vào)
      MapIdHelper.java              # ← xu_ly_map/MapIdHelper.java
      MapDataCache.java             # ← xu_ly_map/MapDataCache.java
      MapTileJ2me.java              # ← xu_ly_map/MapTileJ2me.java
      MapTileCommon.java            # ← xu_ly_map/MapTileChung.java
      GroundHitbox.java             # ← xu_ly_map/HitboxDat.java
      maps/                         # ← 24 class Map*: chỉ giữ id + strip
        Map39.java, Map40.java, Map41.java, Map147.java, Map153.java,
        Map182.java, Map200.java
        IceNamekMap.java             # ← MapBangNamek.java
        XaydaHighlandsMap.java       # ← MapCaoNguyenXayda.java
        FrozenLakeMap.java           # ← MapDoDongBang.java
        FlowerValleyMap.java        # ← MapDoiHoaCuc.java
        NewFlowerValleyMap.java      # ← MapDoiHoaCucMoi.java
        EarthMeadowMap.java          # ← MapDoiMoTraidat.java
        EntranceMap.java            # ← MapDongCua.java
        AruVillageMap.java           # ← MapLangAru.java
        BrolyHouseMap.java           # ← MapNhaBroly.java
        GohanHouseMap.java           # ← MapNhaGohan.java
        KirinForestMap.java          # ← MapRungKirin.java
        GreenForestMap.java          # ← MapRungXanh.java
        LavaCaveMap.java             # ← MapRuongLua.java
        XaydaDesertMap.java          # ← MapSaMacXayda.java
        NamekCaveMap.java            # ← MapSonDongNamek.java
      npc/
        Npc.java                     # ← xu_ly_map/npc/Npc.java
        NpcType.java                # ← xu_ly_map/npc/LoaiNPC.java
        NpcOffset.java               # ← xu_ly_map/npc/NpcOffset.java
        NpcImageLoader.java          # ← xu_ly_map/npc/NpcTaiAnh.java
        NpcDataOffset.java           # ← xu_ly_map/npc/DuLieuOffsetNpc.java
        NpcDialogueService.java      # ← xu_ly_map/npc/LoiThoai_ChucNang_Npc.java
        NpcHudRenderer.java          # ← xu_ly_map/npc/NpcHUDrender.java
        NpcClickHandler.java         # ← xu_ly_map/npc/NpcHUDClickHandler.java
        ShopCache.java               # ← xu_ly_map/npc/ShopCache.java
        base/
          NpcBase.java               # ← xu_ly_map/npc/danhsachNpc/renderUInpc.java
          ShopNpc.java               # ← danhsachNpc/a_PHAN_LOAI_NPC/NPC_CUA_HANG.java
          CommonNpc.java             # ← danhsachNpc/a_PHAN_LOAI_NPC/NPC_KHUNG_CHUNG.java
        definitions/
          HaidangNpc.java            # ← danhsachNpc/admin_haidang/admin_haidang.java (38 KB)
          HaidangUtils.java          # ← danhsachNpc/admin_haidang/ham_tien_ich.java
          HaidangState.java          # ← danhsachNpc/admin_haidang/TrangThaiChucNang_admin_haidang.java
          ThanhleNpc.java            # ← danhsachNpc/admin_thanhle/admin_thanhle.java
          ThanhleState.java          # ← danhsachNpc/admin_thanhle/TrangThaiChucNang_admin_thanhle.java
          ThanhleShopState.java      # ← danhsachNpc/admin_thanhle/TrangThaiChucNang_CUA_HANG_admin_thanhle.java
          ItemPrice.java             # ← danhsachNpc/admin_thanhle/ItemGia.java
          CurrencyType.java          # ← danhsachNpc/admin_thanhle/LoaiTien.java
          ShopItemTime.java          # ← danhsachNpc/admin_thanhle/ShopItemTime.java
          DungleNpc.java             # ← danhsachNpc/admin_dungle/admin_dungle.java
          DungleState.java           # ← danhsachNpc/admin_dungle/TrangThaiChucNang_admin_dungle.java
          TeacherHieuNpc.java        # ← danhsachNpc/thay_hieu/thay_hieu.java
          TeacherHieuState.java      # ← danhsachNpc/thay_hieu/TrangThaiChucNang_thay_hieu.java
          CrystalState.java          # ← danhsachNpc/thay_hieu/TrangThaiChucNang_PHA_LE_thay_hieu.java
          CrystalCostumeState.java   # ← danhsachNpc/thay_hieu/TrangThaiChucNang_PHA_LE_HOA_TRANG_BI_thay_hieu.java
    ui/
      screen/                       # ← giao_dien_ngoai + giao_dien_trong (gộp, bỏ phân ngoài/trong)
        BaseGameScreen.java          # <— mới: lớp cha duy nhất cho mọi map (render/input/camera/HUD)
        TileMapScreen.java           # ← giao_dien_trong/ManHinhMapTile.java (dùng BaseGameScreen)
        MenuScreen.java              # ← giao_dien_ngoai/ManHinhMenu.java
        LoginScreen.java             # ← giao_dien_ngoai/ManHinhDoiTaiKhoan.java
        ServerSelectScreen.java      # ← giao_dien_ngoai/ManHinhChonMayChu.java
        BootScreen.java              # ← giao_dien_ngoai/ManHinhKhoiDong.java
        SplashScreen.java            # ← giao_dien_ngoai/ManHinhSplash.java
        NewGameScreen.java           # ← giao_dien_ngoai/ManHinhChoiMoi.java
        DarkMapOverlay.java          # ← giao_dien_trong/MapToi.java
        # 15 ManHinh* map cũ → xóa sau khi BaseGameScreen + MapRegistry chạy ổn (Đợt 3)
      hud/                          # ← hien_thi/
        Hud.java                     # ← hien_thi/VeHUD.java (2.968 dòng — tách tiếp Đợt 4)
        HudClickHandler.java          # ← hien_thi/HUDClickHandler.java
        HudRenderer.java             # ← hien_thi/HUDPopupRenderer.java (1.622 dòng — tách Đợt 4)
        InventoryPopup.java          # ← hien_thi/HUDPopupHanhTrang.java
        InfoPopup.java               # ← hien_thi/HUDPopupThongTin.java
        CharacterPopup.java          # ← hien_thi/HUDFormPopupNhanVatPhai.java
        DragonBallHud.java           # ← hien_thi/HUDRongThan.java
        LootChestHud.java            # ← hien_thi/HUDRuongDo.java
        TradeHud.java                # ← hien_thi/HUDTradeItem.java
        ItemUseHandler.java          # ← hien_thi/HUDXulyitem.java
        StatCalculator.java          # ← hien_thi/HUDTinhToanChiSo.java
        ItemTimerHud.java            # ← hien_thi/HUDThoiGianItemPhuTro.java
        MiniGameTimerHud.java        # ← hien_thi/HUDThoiGianMiniGame.java
        GlowRenderer.java            # ← hien_thi/HUDVeGlow.java
        CameraManager.java           # ← hien_thi/QuanLyCamera.java
        FadingEffectList.java        # ← hien_thi/ListHieuUngBienMat.java
        HudState.java                # ← hien_thi/TrangThaiChucNangHUD.java
        HudFunctionState.java        # ← hien_thi/TrangThaiChucNangHUD_ChucNang.java
        MiniGameHudState.java        # ← hien_thi/TrangThaiChucNangHUD_ChucNang_MiniGame.java
        NotificationHudState.java    # ← hien_thi/TrangThaiChucNangHUD_ChucNang_ThongBao.java
    audio/
      MusicManager.java             # ← he_thong/MusicManager.java
    input/
      InputHandler.java             # ← he_thong/ThaoTac.java (571 dòng — tách tiếp Đợt 4)
    util/
      GameTemplates.java            # ← network/Templates/GameTemplates.java
  src/test/java/com/dang/dragonboy/   # <— mới (Đợt 7): MapRegistryTest, ItemTest, GameClientParseTest...
```

## 3. Quy ước đặt tên

- Package: `lowercase`, không gạch dưới, không tiếng Việt. Một domain = một package.
- Class: `PascalCase` tiếng Anh, tên phản ánh backend: `detu` (không phải `DeTu`),
  `GameClient` (không phải `GameSocketGo`), `Map` (không phải `MapCoBan`),
  `Player` (không phải `NhanVat`), `Monster` (không phải `Quai`).
- NPC: tên định danh theo vai trò thật, không `admin_*`:
  `HaidangNpc` (gacha), `ThanhleNpc` (shop), `DungleNpc` (admin), `TeacherHieuNpc`
  (pha lê). Thư mục `admin_dungle`... bị bỏ.
- Enum: giá trị tiếng Anh, `UPPER_SNAKE` — `PlayerState.IDLE`, `NpcType.HUMAN`...
- File map: tên theo id cho map tile (`Map39.java`) và tên tiếng Anh cho map đồ họa
  (`IceNamekMap.java`). Không còn `ManHinh*` cho map.
- Không dùng wildcard import (`import ...*`); chỉ import đúng class.

## 4. Kế hoạch thực hiện

| Đợt | Việc | Kiểm chứng |
|-----|------|------------|
| 0 | Dọn vệ sinh: `app/` ra khỏi git; chuyển `.md` ở gốc vào `docs/`; thêm task protoc sinh `GameProto` từ `proto/game.proto` | `git status` sạch; `./gradlew :core:compileJava` |
| 1 | Đổi tên package + file thuần túy (theo bảng mapping ở mục 2.3), không đổi logic | Compile 5 module |
| 2 | Gộp realtime: xóa `GameSocket` Socket.IO (đã chết), `GameSocketGo` → `game/realtime/GameClient`; 64 caller của `GameSocket.gui*` chuyển sang `GameClient` | Đăng nhập, di chuyển, đánh quái, skill |
| 3 | `BaseGameScreen` + `MapRegistry`: 15 `ManHinh*` → `MapDef`; xóa bản sao | Chạy từng map: vào/ra, NPC, quái |
| 4 | Tách god class: `Hud`, `HudRenderer`, `Player`, `Detu`, `InputHandler` | Chơi thử HUD, hành trang, shop |
| 5 | Bỏ `Session` global: truyền qua constructor / `GameContext` | Compile + chơi thử |
| 6 | NPC: `NpcBase` + registry, gom enum trạng thái | Test 4 NPC chính |
| 7 | Thêm `src/test` + JUnit cho phần thuần | `./gradlew :core:test` |
| 8 | Đổi tên `assets/` sang tiếng Anh + cập nhật mọi chuỗi đường dẫn hardcode | Compile + chạy thử từng map/HUD |

Mỗi đợt một commit, giữ build xanh. Không đổi tên package + gộp socket + viết lại HUD
cùng lúc.

## 5. Chưa quyết được / cần bạn chốt

1. `pay` / `social-network` / `admin`: chưa có client tương ứng trong frontend — để
   trống trong cây, chỉ thêm khi có feature.
2. `DuLieuNguoiChoi` vừa là session vừa chứa `deTu`, `nhanVat`, `veHUD` → tách thành
   `session.PlayerSession` + `session.PlayerStats` như đã ghi, hay giữ nguyên 1 class?
3. `GameSocket.gui*` (trade, chat, cosmetic, wish) đã bị NPE vì `socket` luôn null —
   các tính năng này có còn cần, hay bỏ khỏi `GameClient`?
4. Rút package gốc `com.dang.dragonboy` → `com.dragonboy` hay giữ nguyên?
5. Đổi tên `assets/` (Đợt 8) làm ngay sau Đợt 1, hay đợi hết Đợt 7?
