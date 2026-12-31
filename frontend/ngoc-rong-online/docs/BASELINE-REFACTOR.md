# Baseline refactor frontend

Ngay ghi: 2026-12-31

## Build baseline

- Java/JDK: Eclipse Adoptium 21.0.13 duoc dung de khoi dong Gradle; core toolchain chon Java 17.
- Gradle: 8.14.1.
- `:core:clean :core:compileJava :lwjgl3:compileJava`: xanh.
- `:html:compileGwt`: da di qua loi descriptor dau tien bang cach dat `GdxDefinition.gwt.xml` ke thua `dragonball.Main` va chuyen descriptor core len package root `dragonball`. Build con chac GWT khong ho tro mot so API va library dependency hien tai (Gson, Thread, java.lang.Class/reflection, Socket.IO/Java-WebSocket va cac implementation JVM). Day la blocker baseline can xu ly bang platform adapter trong Dot 6.
- `:android:compileDebugJavaWithJavac`: khong chay vi khong co `ANDROID_HOME` hoac `local.properties` voi sdk.dir tren may hien tai.
- iOS: khong chay tren Windows vi module MobiVM can Mac + Xcode; chua thu baseline trong nay.

## Trang thai sau Dot 1 mechanical

- Core va lwjgl3 compile xanh.
- 153 source Java da duoc di chuyen sang package domain/flow.
- Khong co reference con nao den package cu trong Java.
- Da dọn package nested cho flying va NPC sang ten English lowercase.
- Khong con thu muc rỗng sau dot dọn package.
- Class lon, DTO/API extraction, realtime cleanup va asset rename chua thuc hien.

## Rang buoc baseline

- Khong doi launcher package, application/OAuth identity, URL, asset path hay JSON/protobuf.
- Khong xoa Socket.IO hoac doi tach API trong Dot 0.
- `GameProto.java` giu package va wire contract hien tai cho den Dot 2.
- Class lon va data seed khong tach trong Dot 1.

## Mapping package Dot 1

| Package hien tai | Package dich |
|---|---|
| `dragonball.he_thong` | `dragonball.app` |
| `dragonball.du_lieu` | `dragonball.session` |
| `dragonball.giao_dien_ngoai` | `dragonball.ui.login` hoac `ui.menu` theo tung flow |
| `dragonball.giao_dien_trong` | `dragonball.ui.gameplay` |
| `dragonball.hien_thi` | `dragonball.ui.gameplay` |
| `dragonball.websocket` | `dragonball.realtime.client` va `realtime.state` theo file |
| `dragonball.network.proto` | `dragonball.realtime.protocol` |
| `dragonball.nhan_vat` | `dragonball.game.player` hoac `game.disciple` theo owner |
| `dragonball.quai` | `dragonball.game.monster` |
| `dragonball.item` | `dragonball.game.item` |
| `dragonball.skill` | `dragonball.game.skill` |
| `dragonball.xu_ly_map` | `dragonball.game.map` hoac `game.npc` theo file |
| `dragonball.network` va `dragonball.network.DTO` | giu den Dot 3; khong di chuyen sang API domain trong Dot 1 |

## Mapping ten Dot 1

| Ten hien tai | Ten dich |
|---|---|
| `State_Management` | `SessionManager` |
| `DuLieuNguoiChoi` | `PlayerData` |
| `DeTu` | `Disciple` |
| `NhanVat` | `PlayerCharacter` |
| `Quai` | `Monster` |
| `ManHinh*` | `Screen*` theo screen |
| `ThongTinChuyenMap` | `MapTransitionInfo` |
| `TrangThaiChu` | `PlayerStateSnapshot` |
| `ThaoTac` | `PlayerAction` |
