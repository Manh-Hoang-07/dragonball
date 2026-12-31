package dragonball.app;
import dragonball.app.PlayerAction;
import dragonball.ui.gameplay.hud.PlayerStateSnapshotcNangHUD;
import dragonball.ui.gameplay.hud.PlayerStateSnapshotcNangHUD_ChucNang;
import dragonball.ui.gameplay.map.CameraManager;
import dragonball.game.npc.NpcHUDrender;
import dragonball.game.npc.Npc;
import dragonball.game.item.Item;
import dragonball.ui.gameplay.hud.GameplayHUD;
import dragonball.ui.gameplay.hud.PlayerStateSnapshotcNangHUD_ChucNang_MiniGame;
import dragonball.realtime.client.RealtimeClient;
import dragonball.realtime.client.GoRealtimeTransport;

import com.badlogic.gdx.InputAdapter;
import com.badlogic.gdx.Input;
import com.badlogic.gdx.math.Vector2;


import dragonball.game.player.PlayerCharacter;
import dragonball.realtime.client.LegacyRealtimeTransport;
import dragonball.realtime.client.PlayerCharacterStateHanhTrangGd;
import dragonball.game.npc.dungle.PlayerStateSnapshotcNang_admin_dungle;
import dragonball.game.npc.haidang.admin_haidang;
import dragonball.game.npc.dungle.admin_dungle;
import dragonball.game.npc.thanhle.PlayerStateSnapshotcNang_admin_thanhle;

public class PlayerAction extends InputAdapter {
    private int yCuKeoPhai = 0;
    private int yCuKeoTrai = 0;
    // Điểm chạm ban đầu + cờ "đã vượt ngưỡng kéo" cho khung hành trang trái/phải — trên màn hình
    // cảm ứng, ngón tay luôn rung nhẹ vài pixel dù chỉ định tap, nếu xử lý mọi touchDragged đều
    // là "đang kéo" (như code gốc) thì tap chọn item gần như không bao giờ thành công vì touchUp
    // sẽ nghĩ là vừa kéo xong nên bỏ qua click. Cần 1 ngưỡng di chuyển tối thiểu trước khi tính là
    // kéo thật sự, giống cách camera.keoCamera() đã làm.
    private static final int NGUONG_KEO_HANH_TRANG = 8;
    private int diemBatDauKeoPhaiY = 0;
    private boolean vuotNguongKeoPhai = false;
    private int diemBatDauKeoTraiY = 0;
    private boolean vuotNguongKeoTrai = false;
    // Ngón tay nào (pointer id) đang giữ joystick ảo — -1 nghĩa là chưa có ngón nào giữ. Cần theo
    // dõi theo pointer để không lẫn với ngón tay khác đang kéo camera/kéo hành trang cùng lúc.
    private int joystickPointer = -1;
    private final PlayerCharacter nhanVat;
    private final GameplayHUD hud;
    private final CameraManager camera;

    public PlayerAction(PlayerCharacter nhanVat, GameplayHUD hud,  CameraManager camera) {
        this.nhanVat = nhanVat;
        this.hud = hud;
        this.camera = camera;
    }

    @Override
    public boolean keyDown(int keycode) {
        if (RealtimeClient.isReconnecting() || RealtimeClient.getRetryCount() > 0) return true;
        if (hud.timeChoHopThe == 0 && !hud.dangHienDauThan && !hud.daClickVaoNpc && !hud.dangHienPopup && !hud.dangHienRuongDo && !hud.dangHienDieuUocRongThan && hud.timeChoBienKhi == 0) {
            switch (keycode) {
                case Input.Keys.LEFT:
                case Input.Keys.A:
                    if (nhanVat.diChuyenDenMucTieu) {
                        nhanVat.diChuyenDenMucTieu = false;
                        nhanVat.phimTraiDangGiu = false;
                        nhanVat.phimPhaiDangGiu = false;
                        nhanVat.phimNhayDangGiu = false;
                    }
                    nhanVat.diTrai();
                    nhanVat.setFlipTrai();
                    break;
                case Input.Keys.RIGHT:
                case Input.Keys.D:
                    if (nhanVat.diChuyenDenMucTieu) {
                        nhanVat.diChuyenDenMucTieu = false;
                        nhanVat.phimTraiDangGiu = false;
                        nhanVat.phimPhaiDangGiu = false;
                        nhanVat.phimNhayDangGiu = false;
                    }
                    nhanVat.diPhai();
                    nhanVat.setFlipPhai();
                    break;
                case Input.Keys.UP:
                case Input.Keys.W:
                case Input.Keys.SPACE:
                    if (nhanVat.diChuyenDenMucTieu) {
                        nhanVat.diChuyenDenMucTieu = false;
                        nhanVat.phimTraiDangGiu = false;
                        nhanVat.phimPhaiDangGiu = false;
                        nhanVat.phimNhayDangGiu = false;
                    }
                    nhanVat.nhanNhay();
                    break;

                // Phím số 1–5 dùng skill ngay, không cần chọn ô trước
                // (trước đây lần bấm đầu chỉ gọi chonSkill, phải bấm lần 2
                // mới dungSkill, nên trông như skill không có hiệu ứng).
                case Input.Keys.NUM_1:
                    hud.dungSkill(0);
                    break;
                case Input.Keys.NUM_2:
                    hud.dungSkill(1);
                    break;
                case Input.Keys.NUM_3:
                    hud.dungSkill(2);
                    break;
                case Input.Keys.NUM_4:
                    hud.dungSkill(3);
                    break;
                case Input.Keys.NUM_5:
                    hud.dungSkill(4);
                    break;
                case Input.Keys.J:
                    RealtimeClient.danhMonster(nhanVat);
                    break;
            }
        }
        return true;
    }


    @Override
    public boolean keyUp(int keycode) {
        if (RealtimeClient.isReconnecting() || RealtimeClient.getRetryCount() > 0) return true;
        switch (keycode) {
            case Input.Keys.LEFT:
            case Input.Keys.A:
                nhanVat.dungTrai();
                break;
            case Input.Keys.RIGHT:
            case Input.Keys.D:
                nhanVat.dungPhai();
                break;
            case Input.Keys.UP:
            case Input.Keys.W:
            case Input.Keys.SPACE:
                nhanVat.thaNhay();
                break;
        }
        return true;
    }
    @Override
    public boolean touchDown(int screenX, int screenY, int pointer, int button) {
        if (RealtimeClient.isReconnecting() || RealtimeClient.getRetryCount() > 0) return true;
        // Toạ độ chạm/chuột đến từ libGDX ở hệ pixel THẬT của thiết bị, còn toàn bộ hit-test bên
        // dưới được viết theo hệ toạ độ ảo cố định 1020x610 (khớp cửa sổ PC cũ). Phải unproject
        // qua uiViewport trước, nếu không mọi vùng bấm sẽ sai lệch trên màn hình có độ phân giải khác.
        Vector2 diem = camera.uiViewport.unproject(new Vector2(screenX, screenY));
        int vx = (int) diem.x;
        int vy = (int) diem.y;
        // Tự dọn joystickPointer nếu bị "kẹt": 1 pointer không thể có 2 lần touchDown liên tiếp mà
        // thiếu touchUp ở giữa, nên nếu thấy touchDown MỚI trên đúng pointer đang được ghi nhận là
        // đang giữ joystick thì chắc chắn phiên giữ trước đó đã kết thúc ngoài ý muốn (mất sự kiện
        // touchUp, ví dụ app bị gián đoạn giữa lúc đang kéo) — không dọn thì touchUp/touchDragged
        // của lần bấm KẾ TIẾP trên cùng pointer đó sẽ bị nhầm là vẫn thuộc về joystick cũ và bị
        // nuốt mất (đúng hiện tượng bấm lần đầu không ăn, bấm lần 2 mới ăn).
        if (pointer == joystickPointer) {
            joystickPointer = -1;
            hud.dangKeoJoystick = false;
            hud.joystickDx = 0f;
            hud.joystickDy = 0f;
        }
        // Ngón tay bấm vào trong vòng ngoài joystick ảo thì không được tính là kéo camera, nếu
        // không camera sẽ bị pan theo cùng lúc nhân vật di chuyển.
        float dxJoy = vx - GameplayHUD.JOYSTICK_CX;
        float dyJoy = vy - GameplayHUD.JOYSTICK_CY;
        boolean chamVaoJoystick = hud.dangHienNutDieuKhien
            && dxJoy * dxJoy + dyJoy * dyJoy <= GameplayHUD.JOYSTICK_R_NGOAI * GameplayHUD.JOYSTICK_R_NGOAI;
        if (button == Input.Buttons.LEFT && !hud.dangGiaoDich && !hud.dangHienKhungChung && !hud.dangHienPopup && !hud.dangHienRuongDo && !hud.daClickVaoNpc && !chamVaoJoystick) {
            camera.batDauKeoCamera(vx, vy);
        }

        // Joystick ảo (mobile): bấm trong vòng ngoài để bắt đầu kéo di chuyển nhân vật — chỉ nhận
        // khi không có popup/khung nào đang mở, giống điều kiện cho phép click-to-move ở touchUp.
        if (chamVaoJoystick && joystickPointer == -1 &&
            !hud.dangGiaoDich && !hud.dangHienKhungChung && !hud.dangHienPopup && !hud.dangHienRuongDo &&
            !hud.daClickVaoNpc && !hud.dangHienDauThan && !hud.dangHienKhungChat && !hud.dangHienDieuUocRongThan &&
            hud.timeChoBienKhi == 0 && hud.timeChoHopThe == 0) {
            joystickPointer = pointer;
            hud.dangKeoJoystick = true;
            if (nhanVat.diChuyenDenMucTieu) {
                nhanVat.diChuyenDenMucTieu = false;
            }
            capNhatJoystick(vx, vy);
        }

        if (hud.trangThaiChucNangHUDChucNang == PlayerStateSnapshotcNangHUD_ChucNang.DE_TU ||
            hud.dangHienRuongDo ||
            hud.dangHienPopupPlayerCharacterPhai ||
            hud.dangGiaoDich
        )
        {
            if (!hud.DangHienPopupThongTin1 && !hud.DangHienPopupThongTin2 && !hud.DangHienPopupThongTin3) {
                if (vx >= 1020 - 360 && vx <= 1020 && vy > 0 && vy <= 444) {
                    hud.dangChonHanhTrangTrai = false;
                    hud.dangChonHanhTrangPhai = true;
                }
                if (vx > 0 && vx <= 350 && vy > 0 && vy <= 444) {
                    hud.dangChonHanhTrangTrai = true;
                    hud.dangChonHanhTrangPhai = false;
                }
            }
        }
        // Kéo hành trang sư phụ bên trái (chỉ khi không mở đệ tử)
        if (button == Input.Buttons.LEFT &&
            (hud.trangThaiChucNangHUD == PlayerStateSnapshotcNangHUD.HANH_TRANG || hud.trangThaiChucNangHUD == PlayerStateSnapshotcNangHUD.KY_NANG || hud.trangThaiChucNangHUD == PlayerStateSnapshotcNangHUD.CHUC_NANG) &&
            !(hud.trangThaiChucNangHUDChucNang == PlayerStateSnapshotcNangHUD_ChucNang.DE_TU) &&
            !(hud.trangThaiChucNangHUDChucNang == PlayerStateSnapshotcNangHUD_ChucNang.MINIGAME) &&
            !hud.dangHienRuongDo &&
            !hud.daClickVaoNpc &&
            vx > 0 && vx <= 350 &&
            vy > 0 && vy <= 444) {

            hud.keoHanhTrangPhai = true;
            hud.keoHanhTrangTrai = false;
            yCuKeoPhai = vy;
            diemBatDauKeoPhaiY = vy;
            vuotNguongKeoPhai = false;
        }

        // Kéo hành trang đệ tử bên trái
        if (button == Input.Buttons.LEFT &&
            hud.trangThaiChucNangHUDChucNang == PlayerStateSnapshotcNangHUD_ChucNang.DE_TU &&
            hud.dangChonHanhTrangTrai &&
            vx > 0 && vx <= 350 &&
            vy > 0 && vy <= 444) {

            hud.keoHanhTrangTrai = true;
            yCuKeoTrai = vy;
            diemBatDauKeoTraiY = vy;
            vuotNguongKeoTrai = false;
        }

        // Kéo hành trang ruong do bên trái
        if (button == Input.Buttons.LEFT &&
            hud.dangHienRuongDo &&
            hud.dangChonHanhTrangTrai &&
            vx > 0 && vx <= 350 &&
            vy > 0 && vy <= 444) {

            hud.keoHanhTrangTrai = true;
            yCuKeoTrai = vy;
            diemBatDauKeoTraiY = vy;
            vuotNguongKeoTrai = false;
        }

        // Kéo hành trang sư phụ bên phải (chỉ khi mở popup đệ tử hoac ruong do, và đang chọn sư phụ)
        if (button == Input.Buttons.LEFT &&
            (hud.trangThaiChucNangHUDChucNang == PlayerStateSnapshotcNangHUD_ChucNang.DE_TU || hud.dangHienRuongDo || hud.dangHienPopupPlayerCharacterPhai) &&
            hud.dangChonHanhTrangPhai &&
            !hud.DangHienPopupThongTin1 &&
            vx >= 1020 - 360 && vx <= 1020 &&
            vy > 0 && vy <= 444) {

            hud.keoHanhTrangPhai = true;
            hud.keoHanhTrangTrai = false;
            yCuKeoPhai = vy;
            diemBatDauKeoPhaiY = vy;
            vuotNguongKeoPhai = false;
        }

        // Kéo hành trang player1 bên trái
        if (button == Input.Buttons.LEFT &&
            (hud.trangThaiHanhTrangGd == PlayerCharacterStateHanhTrangGd.HANH_TRANG && hud.dangGiaoDich) &&
            hud.dangChonHanhTrangTrai &&
            vx > 0 && vx <= 350 &&
            vy > 0 && vy <= 444) {

            hud.keoHanhTrangTrai = true;
            yCuKeoTrai = vy;
            diemBatDauKeoTraiY = vy;
            vuotNguongKeoTrai = false;
        }

        // Kéo hành trang player2 bên phải
        if (button == Input.Buttons.LEFT &&
            hud.dangGiaoDich &&
            hud.dangChonHanhTrangPhai &&
            !hud.DangHienPopupThongTin1 &&
            vx >= 1020 - 360 && vx <= 1020 &&
            vy > 0 && vy <= 444) {

            hud.keoHanhTrangPhai = true;
            hud.keoHanhTrangTrai = false;
            yCuKeoPhai = vy;
            diemBatDauKeoPhaiY = vy;
            vuotNguongKeoPhai = false;
        }

        //npc keo duoc
        if (button == Input.Buttons.LEFT &&
            hud.daClickVaoNpc &&
            hud.dangHienPopupPlayerCharacterPhai &&
            vx > 0 && vx <= 350 &&
            vy > 0 && vy <= 444) {

            hud.keoHanhTrangTrai = true;
            yCuKeoTrai = vy;
            diemBatDauKeoTraiY = vy;
            vuotNguongKeoTrai = false;
        }

        return true;
    }
    @Override
    public boolean touchDragged(int screenX, int screenY, int pointer) {
        if (RealtimeClient.isReconnecting() || RealtimeClient.getRetryCount() > 0) return true;
        Vector2 diem = camera.uiViewport.unproject(new Vector2(screenX, screenY));
        int vx = (int) diem.x;
        int vy = (int) diem.y;
        if (pointer == joystickPointer) {
            capNhatJoystick(vx, vy);
            return true;
        }
        camera.keoCamera(vx, vy);
        if (!hud.DangHienPopupThongTin1 && !hud.DangHienPopupThongTin2 && !hud.DangHienPopupThongTin3) {
            if (hud.keoHanhTrangPhai) {
                if (!vuotNguongKeoPhai && Math.abs(vy - diemBatDauKeoPhaiY) > NGUONG_KEO_HANH_TRANG) {
                    vuotNguongKeoPhai = true;
                }
                if (vuotNguongKeoPhai) {
                    // yCuKeoPhai lưu toạ độ ảo (gốc dưới-trái) nên delta bị đảo dấu so với screenY gốc
                    int deltaY = yCuKeoPhai - vy;
                    hud.scrollYPhai -= deltaY * 1.5f;
                    // giới hạn scrollY
                    if (hud.scrollYPhai < 0) hud.scrollYPhai = 0;
                    if (hud.scrollYPhai > hud.maxScrollPhai) hud.scrollYPhai = hud.maxScrollPhai;
                    hud.vuaKeoHanhTrangPhai = true;
                }
                yCuKeoPhai = vy;
            }
            if (hud.keoHanhTrangTrai && vx > 0 && vx <= 350 && vy > 0 && vy <= 444) {
                if (!vuotNguongKeoTrai && Math.abs(vy - diemBatDauKeoTraiY) > NGUONG_KEO_HANH_TRANG) {
                    vuotNguongKeoTrai = true;
                }
                if (vuotNguongKeoTrai) {
                    int deltaY = yCuKeoTrai - vy;
                    hud.scrollYTrai -= deltaY * 1.5f;
                    // giới hạn scrollYTrai
                    if (hud.scrollYTrai < 0) hud.scrollYTrai = 0;
                    if (hud.scrollYTrai > hud.maxScrollTrai) hud.scrollYTrai = hud.maxScrollTrai;
                    hud.vuaKeoHanhTrangTrai = true;
                }
                yCuKeoTrai = vy;
            } else {
                hud.keoHanhTrangTrai = false;
            }
        }
        return true;
    }

    @Override
    public boolean touchUp(int screenX, int screenY, int pointer, int button) {
        if (RealtimeClient.isReconnecting() || RealtimeClient.getRetryCount() > 0) return true;
        if (pointer == joystickPointer) {
            joystickPointer = -1;
            ketThucJoystick();
            return true;
        }
        Vector2 diem = camera.uiViewport.unproject(new Vector2(screenX, screenY));
        int vx = (int) diem.x;
        int vy = (int) diem.y;
        // Toạ độ thế giới (world) phải unproject qua camera.viewport (viewport của map), KHÔNG phải
        // qua uiViewport — 2 viewport này có thể khác kích thước ảo (map dùng ExtendViewport để
        // lấp đầy màn hình rộng, UI vẫn giữ FitViewport cố định 1020x610), nên không thể suy world
        // từ vx/vy của UI như công thức thủ công cũ.
        if (!hud.vuaKeoHanhTrangPhai && !hud.vuaKeoHanhTrangTrai) {
            Vector2 diemTheGioi = camera.viewport.unproject(new Vector2(screenX, screenY));
            hud.xuLyClick(vx, vy, diemTheGioi.x, diemTheGioi.y);
        }
//        if (hud.daClickVaoNpc) {
//            hud.npcHienTai.xuLyClick(screenX, y);
//        }
        if (button == Input.Buttons.LEFT) {
            camera.ketThucKeoCamera();
            hud.keoHanhTrangPhai = false;
            hud.vuaKeoHanhTrangPhai = false;
            hud.keoHanhTrangTrai = false;
            hud.vuaKeoHanhTrangTrai = false;
        }
        if (!hud.dangGiaoDich && !hud.dangHienKhungChung && !hud.dangHienPopup && !hud.dangHienRuongDo && !hud.daClickVaoNpc && !hud.dangHienDauThan && hud.timeChoBienKhi == 0 && !laClickTrenHUD(vx, vy) && !camera.vuaKeoCamera &&!hud.vuaThoatNpc && !hud.vuaTatPopup && !hud.vuaTatRuongDo && !hud.dangHienKhungChat && hud.timeChoHopThe == 0 && !hud.dangHienDieuUocRongThan ) {
            Vector2 diemTheGioi = camera.viewport.unproject(new Vector2(screenX, screenY));
            nhanVat.diChuyenDenMucTieu = true;
            nhanVat.setToaDoMucTieu(diemTheGioi.x, diemTheGioi.y);
        }
        hud.vuaTatPopup = false;
        hud.vuaTatRuongDo = false;
        hud.vuaThoatNpc = false;
        return true;
    }
    @Override
    public boolean scrolled(float amountX, float amountY) {
        if (RealtimeClient.isReconnecting() || RealtimeClient.getRetryCount() > 0) return true;
        // chỉ xử lý khi đang mở popup và chọn mục hành trang
        if (hud.dangHienPopup && (hud.trangThaiChucNangHUD == PlayerStateSnapshotcNangHUD.HANH_TRANG || hud.trangThaiChucNangHUD == PlayerStateSnapshotcNangHUD.KY_NANG || hud.trangThaiChucNangHUD == PlayerStateSnapshotcNangHUD.CHUC_NANG) && !hud.dangHienThongBao && !hud.DangHienPopupThongTin1 && !hud.DangHienPopupThongTin && !hud.DangHienPopupThongTin2 && !(hud.trangThaiChucNangHUDChucNang == PlayerStateSnapshotcNangHUD_ChucNang.MINIGAME)) {
            if (!(hud.trangThaiChucNangHUDChucNang == PlayerStateSnapshotcNangHUD_ChucNang.DE_TU)) {
                hud.scrollPhai((int) amountY); // amountY là số lần lăn bánh (thường là ±1)
                return true;
            } else {
                if (hud.dangChonHanhTrangPhai) {
                    hud.scrollPhai((int) amountY); // amountY là số lần lăn bánh (thường là ±1)
                    return true;
                }
                if (hud.dangChonHanhTrangTrai) {
                    hud.scrollTrai((int) amountY); // amountY là số lần lăn bánh (thường là ±1)
                    return true;
                }
            }
        }
        if (hud.dangHienRuongDo && !hud.dangHienThongBao && !hud.DangHienPopupThongTin1 && !hud.DangHienPopupThongTin && !hud.DangHienPopupThongTin3 && !(hud.trangThaiChucNangHUDChucNang == PlayerStateSnapshotcNangHUD_ChucNang.MINIGAME)) {
            if (hud.dangChonHanhTrangPhai) {
                hud.scrollPhai((int) amountY); // amountY là số lần lăn bánh (thường là ±1)
                return true;
            }
            if (hud.dangChonHanhTrangTrai) {
                hud.scrollTrai((int) amountY); // amountY là số lần lăn bánh (thường là ±1)
                return true;
            }
        }
        if (hud.dangHienPopupPlayerCharacterPhai && !hud.dangHienThongBao && !hud.DangHienPopupThongTin1 && !hud.DangHienPopupThongTin && !hud.DangHienPopupThongTin3 && !(hud.trangThaiChucNangHUDChucNang == PlayerStateSnapshotcNangHUD_ChucNang.MINIGAME)) {
            if (hud.dangChonHanhTrangPhai) {
                hud.scrollPhai((int) amountY); // amountY là số lần lăn bánh (thường là ±1)
                return true;
            }
            if (hud.dangChonHanhTrangTrai) {
                hud.scrollTrai((int) amountY); // amountY là số lần lăn bánh (thường là ±1)
                return true;
            }
        }
        if (hud.dangHienKhungChung) {
            hud.scrollPhai((int) amountY); // amountY là số lần lăn bánh (thường là ±1)
            return true;
        }
        return false;
    }
    @Override
    public boolean keyTyped(char character) {
        if (RealtimeClient.isReconnecting() || RealtimeClient.getRetryCount() > 0) return true;
        if (hud.dangHienKhungChat) {
            if (character == '\b') {
                if (!hud.tinNhanChat.isEmpty()) {
                    hud.tinNhanChat = hud.tinNhanChat.substring(0, hud.tinNhanChat.length() - 1);
                }
            } else if (character == '\n' || character == '\r') {
                // Bàn phím ảo Android gửi ký tự '\n' khi bấm nút Enter/Done — coi như bấm nút Gửi.
                hud.guiTinNhanChat();
            } else if (Character.toString(character).matches("[a-zA-Z0-9 :]")) {
                if (hud.tinNhanChat.length() < 100) {
                    hud.tinNhanChat += character;
                }
            }
        }
        if (hud.trangThaiChucNangHUDChucNangMiniGame == PlayerStateSnapshotcNangHUD_ChucNang_MiniGame.THAM_GIA_CSMM) {
            if (character == '\b') {
                if (!hud.soNgocNguoiChoiNhap.isEmpty()) {
                    hud.soNgocNguoiChoiNhap = hud.soNgocNguoiChoiNhap.substring(0, hud.soNgocNguoiChoiNhap.length() - 1);
                }
            } else if (character == '\n' || character == '\r') {
                hud.xuLyGuiCSMM();
            } else if (Character.toString(character).matches("[a-zA-Z0-9 /]")) {
                if (hud.soNgocNguoiChoiNhap.length() < 100) {
                    hud.soNgocNguoiChoiNhap += character;
                }
            }
        }
        if (hud.trangThaiChucNangHUDChucNangMiniGame == PlayerStateSnapshotcNangHUD_ChucNang_MiniGame.THAM_GIA_CHAN_LE) {
            if (character == '\b') {
                if (!hud.soVangNguoiChoiNhapChanLe.isEmpty()) {
                    hud.soVangNguoiChoiNhapChanLe = hud.soVangNguoiChoiNhapChanLe.substring(0, hud.soVangNguoiChoiNhapChanLe.length() - 1);
                }
            } else if (character == '\n' || character == '\r') {
                hud.xuLyGuiChanLe();
            } else if (Character.toString(character).matches("[a-zA-Z0-9 /]")) {
                if (hud.soVangNguoiChoiNhapChanLe.length() < 100) {
                    hud.soVangNguoiChoiNhapChanLe += character;
                }
            }
        }
        if (hud.npcHienTai != null) {
            if (hud.npcHienTai.npcHUDrender.ui_npc instanceof admin_haidang) {
                admin_haidang ui = (admin_haidang) hud.npcHienTai.npcHUDrender.ui_npc;
                if (ui.dangHienChatDoiVeQuay) {
                    if (character == '\b') {
                        if (!ui.tinNhanChat.isEmpty()) {
                            ui.tinNhanChat = ui.tinNhanChat.substring(0, ui.tinNhanChat.length() - 1);
                        }
                    } else if (character == '\n' || character == '\r') {
                        ui.xuLyEnterChatDoiVeQuay();
                    } else if (Character.toString(character).matches("[a-zA-Z0-9]")) {
                        if (ui.tinNhanChat.length() < 100) {
                            ui.tinNhanChat += character;
                        }
                    }
                }
            }
            if (hud.npcHienTai.npcHUDrender.ui_npc instanceof admin_dungle) {
                admin_dungle ui = (admin_dungle) hud.npcHienTai.npcHUDrender.ui_npc;
                if (ui.trangThai == PlayerStateSnapshotcNang_admin_dungle.DOI_GIFT_CODE) {
                    if (character == '\b') {
                        if (!ui.tinNhanChat.isEmpty()) {
                            ui.tinNhanChat = ui.tinNhanChat.substring(0, ui.tinNhanChat.length() - 1);
                        }
                    } else if (character == '\n' || character == '\r') {
                        ui.xuLyEnterGiftCode();
                    } else if (Character.toString(character).matches("[a-zA-Z0-9]")) {
                        if (ui.tinNhanChat.length() < 100) {
                            ui.tinNhanChat += character;
                        }
                    }
                }
            }
        }
        return true;
    }
    // Cập nhật vị trí vòng trong joystick theo ngón tay đang kéo (kẹp trong bán kính vòng ngoài),
    // rồi suy ra hướng trái/phải/nhảy giữ phím kiểu cũ (phimTraiDangGiu/phimPhaiDangGiu/phimNhayDangGiu)
    // để tái dùng nguyên logic di chuyển hiện có của PlayerCharacter — chỉ đổi nguồn input, không đổi cách di chuyển.
    private void capNhatJoystick(float vx, float vy) {
        float dx = vx - GameplayHUD.JOYSTICK_CX;
        float dy = vy - GameplayHUD.JOYSTICK_CY;
        float dist = (float) Math.sqrt(dx * dx + dy * dy);
        if (dist > GameplayHUD.JOYSTICK_R_NGOAI) {
            dx = dx / dist * GameplayHUD.JOYSTICK_R_NGOAI;
            dy = dy / dist * GameplayHUD.JOYSTICK_R_NGOAI;
        }
        hud.joystickDx = dx;
        hud.joystickDy = dy;

        boolean traiGiu = dx < -GameplayHUD.JOYSTICK_NGUONG;
        boolean phaiGiu = dx > GameplayHUD.JOYSTICK_NGUONG;
        boolean nhayGiu = dy > GameplayHUD.JOYSTICK_NGUONG;

        if (traiGiu && !nhanVat.phimTraiDangGiu) {
            nhanVat.diTrai();
            nhanVat.setFlipTrai();
        } else if (!traiGiu && nhanVat.phimTraiDangGiu) {
            nhanVat.dungTrai();
        }
        if (phaiGiu && !nhanVat.phimPhaiDangGiu) {
            nhanVat.diPhai();
            nhanVat.setFlipPhai();
        } else if (!phaiGiu && nhanVat.phimPhaiDangGiu) {
            nhanVat.dungPhai();
        }
        if (nhayGiu && !nhanVat.phimNhayDangGiu) {
            nhanVat.nhanNhay();
        } else if (!nhayGiu && nhanVat.phimNhayDangGiu) {
            nhanVat.thaNhay();
        }
    }

    // Nhả joystick: vòng trong bật về giữa và thả hết các hướng đang giữ.
    private void ketThucJoystick() {
        hud.joystickDx = 0f;
        hud.joystickDy = 0f;
        hud.dangKeoJoystick = false;
        if (nhanVat.phimTraiDangGiu) nhanVat.dungTrai();
        if (nhanVat.phimPhaiDangGiu) nhanVat.dungPhai();
        if (nhanVat.phimNhayDangGiu) nhanVat.thaNhay();
    }

    public boolean laClickTrenHUD(float x, float y) {
        // === VÙNG Ô SKILL === (dời ra giữa khi bật nút điều khiển ảo, khớp với chỗ vẽ trong GameplayHUD)
        int oskillW = 50;
        int oskillH = 50;
        float skillBaseX = hud.dangHienNutDieuKhien ? (CameraManager.VIRTUAL_WIDTH - (4 * 65f + oskillW)) / 2f : 30;
        float skillY = 25f;
        for (int i = 0; i < 5; i++) {
            float x_ve = skillBaseX + i * 65f;
            if (x >= x_ve && x <= x_ve + oskillW && y >= skillY && y <= skillY + oskillH) {
                return true;
            }
        }

        // === NÚT ĐIỀU KHIỂN ẢO (mobile): joystick trái dưới, tấn công + đổi mục tiêu phải ===
        if (hud.dangHienNutDieuKhien) {
            float dx = x - GameplayHUD.JOYSTICK_CX;
            float dy = y - GameplayHUD.JOYSTICK_CY;
            if (dx * dx + dy * dy <= GameplayHUD.JOYSTICK_R_NGOAI * GameplayHUD.JOYSTICK_R_NGOAI) {
                return true;
            }
            if (x >= GameplayHUD.NUT_ATTACK_X && x <= GameplayHUD.NUT_ATTACK_X + GameplayHUD.NUT_ATTACK_W
                && y >= GameplayHUD.NUT_ATTACK_Y && y <= GameplayHUD.NUT_ATTACK_Y + GameplayHUD.NUT_ATTACK_H) {
                return true;
            }
            if (x >= GameplayHUD.NUT_CHANGE_X && x <= GameplayHUD.NUT_CHANGE_X + GameplayHUD.NUT_CHANGE_W
                && y >= GameplayHUD.NUT_CHANGE_Y && y <= GameplayHUD.NUT_CHANGE_Y + GameplayHUD.NUT_CHANGE_H) {
                return true;
            }
        }

        // === VÙNG Ô CHAT ===
        int ochatW = 60;
        int ochatH = 60;
        float ochatX = CameraManager.VIRTUAL_WIDTH - ochatW - 15;
        float ochatY = CameraManager.VIRTUAL_HEIGHT - 10 - ochatH;
        if (x >= ochatX && x <= ochatX + ochatW && y >= ochatY && y <= ochatY + ochatH) {
            return true;
        }

        // === VÙNG Ô ĐẬU THẦN === (thu nhỏ khi bật cụm nút điều khiển mobile, khớp với GameplayHUD)
        float odauthanW = hud.dangHienNutDieuKhien ? GameplayHUD.NUT_DAUTHAN_NHO_W : 75;
        float odauthanH = hud.dangHienNutDieuKhien ? GameplayHUD.NUT_DAUTHAN_NHO_H : 75;
        float odauthanX = hud.dangHienNutDieuKhien ? GameplayHUD.NUT_DAUTHAN_NHO_X : (CameraManager.VIRTUAL_WIDTH - odauthanW - 10);
        float odauthanY = hud.dangHienNutDieuKhien ? GameplayHUD.NUT_DAUTHAN_NHO_Y : 10;
        if (x >= odauthanX && x <= odauthanX + odauthanW && y >= odauthanY && y <= odauthanY + odauthanH) {
            return true;
        }

        // === VÙNG MỞ POPUP ===
        float nutPopupX = 0f;
        float nutPopupY = CameraManager.VIRTUAL_HEIGHT / 4f * 3;
        if (x >= nutPopupX && x <= nutPopupX + 25 && y >= nutPopupY && y <= nutPopupY + 35) {
            return true;
        }

        return false; // không trúng vùng nào
    }
}
