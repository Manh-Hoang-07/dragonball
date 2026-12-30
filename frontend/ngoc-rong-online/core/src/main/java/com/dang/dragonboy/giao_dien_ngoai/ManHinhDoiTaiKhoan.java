package com.dang.dragonboy.giao_dien_ngoai;

import com.badlogic.gdx.Game;
import com.badlogic.gdx.graphics.glutils.ShapeRenderer;
import com.badlogic.gdx.Screen;
import com.badlogic.gdx.Gdx;
import com.badlogic.gdx.graphics.Texture;
import com.badlogic.gdx.graphics.g2d.BitmapFont;
import com.badlogic.gdx.graphics.g2d.GlyphLayout;
import com.badlogic.gdx.graphics.g2d.SpriteBatch;
import com.badlogic.gdx.graphics.g2d.freetype.FreeTypeFontGenerator;
import com.badlogic.gdx.InputAdapter;

import com.badlogic.gdx.math.MathUtils;
import com.badlogic.gdx.math.Vector2;
import com.dang.dragonboy.hien_thi.QuanLyCamera;
import com.dang.dragonboy.network.DTO.ProfileResult;
import com.dang.dragonboy.network.DTO.UserResponse;

import com.dang.dragonboy.du_lieu.State_Management;
import com.dang.dragonboy.he_thong.Main;
import com.dang.dragonboy.network.*;

enum TrangThaiManHinh {
    NONE,
    DANGKY,
    THONGBAO,
}

public class ManHinhDoiTaiKhoan implements Screen {
    // Form đăng ký: 1 màn hình duy nhất, 5 ô nhập xếp dọc theo các hàng này (tọa độ y của ĐÁY ô,
    // giống oY1/oY2 của form đăng nhập — ô chiếm từ y đến y + CHIEU_CAO_O_NHAP_DANGKY).
    private static final float[] Y_CAC_O_NHAP_DANGKY = {364f, 320f, 276f, 232f, 188f};
    private static final float CHIEU_CAO_O_NHAP_DANGKY = 36f;
    // Panel chứa 5 ô: x, y của góc dưới trái, và kích thước.
    private static final float DANGKY_PANEL_X = 327.5f;
    private static final float DANGKY_PANEL_Y = 178f;
    private static final float DANGKY_PANEL_W = 365f;
    private static final float DANGKY_PANEL_H = 240f;
    // Nút "Đăng ký" / "Quay lại" nằm dưới panel, cùng hàng với các nút của form đăng nhập.
    private static final float DANGKY_NUT_Y = 118f;
    private static final String KY_TU_HOP_LE =
        "[a-zA-Z0-9 !@#$%^&*()_+\\-=\\[\\]{};':\"\\\\|,.<>\\/?`~]";

    private TrangThaiManHinh trangThaiManHinh = TrangThaiManHinh.NONE;
    private Main game;
    private final QuanLyCamera camManager = new QuanLyCamera();
    private ShapeRenderer shapeRenderer;
    private SpriteBatch batch;
    private BitmapFont font, fontText, fontThuong;
    private GlyphLayout layout;
    private Texture sky, nuixa, nui, cayco, thap;
    private Texture logo, nutdn, nutclick;
    private Texture khungdangnhap;

    private float scrollX_cay = 0;
    private float scrollX_thap = 0;

    private boolean isOkPressed = false;
    private boolean isDongPressed = false;
    private boolean isQuenMKPressed = false;
    private boolean isDangKyPressed = false;

    private float thoiGianHienNutClick = 0;
    private boolean chuyenManHinhOK = false;
    private boolean chuyenManHinhDong = false;

    private Texture anhThongBao;
    private boolean isThongBaoOKPressed = false;
    private String noiDungThongBao = "Để lấy lại mật khẩu xin vui lòng truy cập website https://nronline.vercel.app";

    // Form đăng ký: đủ 5 trường trên 1 màn hình, bấm "Đăng ký" là gọi API luôn.
    private String tenTaiKhoanDky = "";
    private String matKhauDky = "";
    private String tenEmailDky = "";
    private String RealnameDky = "";
    private String GameNameDky = "";
    private boolean oNhapTaiKhoanDuocChonDky = false;
    private boolean oNhapMatKhauDuocChonDky = false;
    private boolean oNhapEmailDuocChonDky = false;
    private boolean oNhapRealnameDuocChonDky = false;
    private boolean oNhapGameNameDuocChonDky = false;

    private String tenTaiKhoan = "";
    private String matKhau = "";
    private boolean oNhapTaiKhoanDuocChon = false;
    private boolean oNhapMatKhauDuocChon = false;

    private int nutManHinhDangKyChon = -1;

    private boolean isGooglePressed = false;

    public ManHinhDoiTaiKhoan(Main game) {
        this.game = game;
        shapeRenderer = new ShapeRenderer();
        batch = new SpriteBatch();
        layout = new GlyphLayout();
    }

    // Dùng cho ManHinhChoiMoi khi người chơi bấm tạo mới tk, và set màn sang màn này
    public void setTenTaiKhoan(String tenNhanVat) {
        this.tenTaiKhoanDky = tenNhanVat;
        this.RealnameDky = tenNhanVat;
        this.GameNameDky = tenNhanVat;
        this.doiTrangThai(TrangThaiManHinh.DANGKY);
    }

    @Override public void show() {
        sky = new Texture("hud/giaodienngoai/"+"traidat"+ "/" + "sky_" + "traidat" + ".png");
        nuixa = new Texture("hud/giaodienngoai/"+"traidat"+ "/" + "nuixa_" + "traidat" + ".png");
        nui = new Texture("hud/giaodienngoai/" + "traidat" + "/" + "nui_" + "traidat" + ".png");
        cayco = new Texture("hud/giaodienngoai/"+"traidat"+ "/" + "nuicay_" + "traidat" + ".png");
        thap = new Texture("hud/giaodienngoai/"+"traidat"+ "/" + "nuithap_" + "traidat" + ".png");

        logo = new Texture("hud/giaodienngoai/chung/chuberong.png");
        nutdn = new Texture("hud/giaodienngoai/chung/nutdangnhap3.png");
        nutclick = new Texture("hud/giaodienngoai/chung/nutclick2.png");
        khungdangnhap = new Texture("hud/giaodienngoai/chung/khungdangnhap.png");
        anhThongBao = new Texture("hud/giaodienngoai/chung/khungthongbao.png");

        FreeTypeFontGenerator generator = new FreeTypeFontGenerator(Gdx.files.internal("font/fontt.ttf"));
        FreeTypeFontGenerator.FreeTypeFontParameter param = new FreeTypeFontGenerator.FreeTypeFontParameter();
        // Bật lọc Linear thay vì Nearest (mặc định) — chữ FreeType generate ở kích thước cố định
        // rồi bị phóng to theo viewport ảo trên điện thoại (tỉ lệ luôn > 1x), Nearest filter làm chữ
        // vỡ nét/răng cưa khi phóng to, Linear cho chữ mượt hơn nhiều.
        param.minFilter = com.badlogic.gdx.graphics.Texture.TextureFilter.Linear;
        param.magFilter = com.badlogic.gdx.graphics.Texture.TextureFilter.Linear;
        param.characters = FreeTypeFontGenerator.DEFAULT_CHARS + "ăậâấốỐđêôơưáàảãạéèẻẽẹíìịóòỏõọúùủũụĂÂĐÊÔƠƯÁÀẢÃẠÉÈẺẼẸÍÌỊÓÒỎÕỌÚÙỦŨỤ" + "ớờởỡợắằẳẵặấầẩẫậếềểễệốồổỗộứừửữựíìỉĩịóòỏõọúùủũụ" + "ỚỜỞỠỢẮẰẲẴẶẤẦẨẪẬẾỀỂỄỆỐỒỔỖỘỨỪỬỮỰÍÌỈĨỊÓÒỎÕỌÚÙỦŨỤ" + ".,;:!?'\"-()[]{}/@#$%^&*+=<>|\\~`" + "http://https://www._" + " —–·•…" + "0123456789";
        param.size = 18;
        font = generator.generateFont(param);
        param.size = 17;
        fontText = generator.generateFont(param);
        generator.dispose();

        FreeTypeFontGenerator genThuong = new FreeTypeFontGenerator(Gdx.files.internal("font/fontthuong.ttf"));
        FreeTypeFontGenerator.FreeTypeFontParameter paramThuong = new FreeTypeFontGenerator.FreeTypeFontParameter();
        // Bật lọc Linear thay vì Nearest (mặc định) — chữ FreeType generate ở kích thước cố định
        // rồi bị phóng to theo viewport ảo trên điện thoại (tỉ lệ luôn > 1x), Nearest filter làm chữ
        // vỡ nét/răng cưa khi phóng to, Linear cho chữ mượt hơn nhiều.
        paramThuong.minFilter = com.badlogic.gdx.graphics.Texture.TextureFilter.Linear;
        paramThuong.magFilter = com.badlogic.gdx.graphics.Texture.TextureFilter.Linear;
        paramThuong.size = 25;
        paramThuong.characters = param.characters;
        fontThuong = genThuong.generateFont(paramThuong);
        genThuong.dispose();
        Gdx.input.setInputProcessor(new InputAdapter() {
            @Override
            public boolean keyTyped(char character) {
                // Bàn phím ảo Android gửi ký tự '\n' khi bấm Enter/Done — coi như bấm nút xác nhận
                // chính của màn hình hiện tại (OK / Đăng ký / Xác nhận), giống hệt lúc tap chuột.
                if (character == '\n' || character == '\r') {
                    if (trangThaiManHinh == TrangThaiManHinh.NONE) {
                        chuyenManHinhOK = true;
                        thoiGianHienNutClick = 0.1f;
                    } else if (trangThaiManHinh == TrangThaiManHinh.DANGKY) {
                        nutManHinhDangKyChon = 0;
                        thoiGianHienNutClick = 0.1f;
                    }
                    return true;
                }
                if (trangThaiManHinh == TrangThaiManHinh.NONE) {
                    if (oNhapTaiKhoanDuocChon) {
                        if (character == '\b') {
                            tenTaiKhoan = xoaKyTuCuoi(tenTaiKhoan);
                        } else {
                            tenTaiKhoan = themKyTuVaoOnhap(tenTaiKhoan, character, 30);
                        }
                    } else if (oNhapMatKhauDuocChon) {
                        if (character == '\b') {
                            matKhau = xoaKyTuCuoi(matKhau);
                        } else {
                            matKhau = themKyTuVaoOnhap(matKhau, character, 30);
                        }
                    }
                } else if (trangThaiManHinh == TrangThaiManHinh.DANGKY) {
                    if (oNhapTaiKhoanDuocChonDky) {
                        if (character == '\b') {
                            tenTaiKhoanDky = xoaKyTuCuoi(tenTaiKhoanDky);
                        } else {
                            tenTaiKhoanDky = themKyTuVaoOnhap(tenTaiKhoanDky, character, 30);
                        }
                    } else if (oNhapMatKhauDuocChonDky) {
                        if (character == '\b') {
                            matKhauDky = xoaKyTuCuoi(matKhauDky);
                        } else {
                            matKhauDky = themKyTuVaoOnhap(matKhauDky, character, 30);
                        }
                    } else if (oNhapEmailDuocChonDky) {
                        if (character == '\b') {
                            tenEmailDky = xoaKyTuCuoi(tenEmailDky);
                        } else {
                            tenEmailDky = themKyTuVaoOnhap(tenEmailDky, character, 50);
                        }
                    } else if (oNhapRealnameDuocChonDky) {
                        if (character == '\b') {
                            RealnameDky = xoaKyTuCuoi(RealnameDky);
                        } else {
                            RealnameDky = themKyTuVaoOnhap(RealnameDky, character, 30);
                        }
                    } else if (oNhapGameNameDuocChonDky) {
                        if (character == '\b') {
                            GameNameDky = xoaKyTuCuoi(GameNameDky);
                        } else {
                            GameNameDky = themKyTuVaoOnhap(GameNameDky, character, 50);
                        }
                    }
                }
                return true;
            }
        });
    }

    // Trên Android không có bàn phím vật lý — tap vào ô nhập chỉ set cờ "đang chọn" chứ không tự
    // hiện bàn phím ảo như desktop. Phải chủ động gọi setOnscreenKeyboardVisible mỗi khi có ô nào
    // đang được chọn, nếu không người dùng sẽ thấy như "không bấm được" vào ô nhập trên điện thoại.
    private boolean coOnhapDangDuocChon() {
        return oNhapTaiKhoanDuocChon || oNhapMatKhauDuocChon
            || oNhapTaiKhoanDuocChonDky || oNhapMatKhauDuocChonDky
            || oNhapEmailDuocChonDky || oNhapRealnameDuocChonDky
            || oNhapGameNameDuocChonDky;
    }

    // Reset toàn bộ cờ chọn ô nhập khi chuyển trạng thái, nếu không cờ cũ của màn hình trước còn
    // dính sang màn hình mới: gõ phím rơi vào ô không tồn tại, bàn phím ảo ở trạng thái lạ.
    private void resetOnhapDangChon() {
        oNhapTaiKhoanDuocChon = false;
        oNhapMatKhauDuocChon = false;
        oNhapTaiKhoanDuocChonDky = false;
        oNhapMatKhauDuocChonDky = false;
        oNhapEmailDuocChonDky = false;
        oNhapRealnameDuocChonDky = false;
        oNhapGameNameDuocChonDky = false;
    }

    private void doiTrangThai(TrangThaiManHinh trangThaiMoi) {
        resetOnhapDangChon();
        trangThaiManHinh = trangThaiMoi;
    }

    // Chọn 1 trong 5 ô của form đăng ký theo thứ tự hàng: 0=tài khoản, 1=mật khẩu, 2=email,
    // 3=tên thật, 4=tên nhân vật. Hàng ngoài khoảng thì bỏ chọn tất cả.
    private void chonOnhapDangKy(int hang) {
        resetOnhapDangChon();
        switch (hang) {
            case 0: oNhapTaiKhoanDuocChonDky = true; break;
            case 1: oNhapMatKhauDuocChonDky = true; break;
            case 2: oNhapEmailDuocChonDky = true; break;
            case 3: oNhapRealnameDuocChonDky = true; break;
            case 4: oNhapGameNameDuocChonDky = true; break;
            default: break;
        }
    }

    private int hangDangChonDangKy() {
        if (oNhapTaiKhoanDuocChonDky) return 0;
        if (oNhapMatKhauDuocChonDky) return 1;
        if (oNhapEmailDuocChonDky) return 2;
        if (oNhapRealnameDuocChonDky) return 3;
        if (oNhapGameNameDuocChonDky) return 4;
        return -1;
    }

    private static String xoaKyTuCuoi(String chuoi) {
        if (chuoi != null && !chuoi.isEmpty()) {
            return chuoi.substring(0, chuoi.length() - 1);
        }
        return chuoi;
    }

    private static String themKyTuVaoOnhap(String chuoi, char kyTu, int gioiHan) {
        if (chuoi != null && chuoi.length() < gioiHan
            && Character.toString(kyTu).matches(KY_TU_HOP_LE)) {
            return chuoi + kyTu;
        }
        return chuoi;
    }

    // Vẽ 1 ô nhập của form đăng ký: nền trong suốt (panel đã vẽ nền), chữ căn giữa theo chiều cao
    // của ô (y là đáy ô). Ô mật khẩu ẩn bằng dấu *.
    private void veOnhapDangKy(String giaTri, String placeholder, float x, float y, boolean anMatKhau) {
        if (giaTri == null || giaTri.isEmpty()) {
            fontText.setColor(1.0f, 0.956f, 0.863f, 1f);
            layout.setText(fontText, placeholder);
        } else {
            fontText.setColor(83 / 255f, 41 / 255f, 5 / 255f, 1f);
            layout.setText(fontText, anMatKhau ? layChuoiLap("*", giaTri.length()) : giaTri);
        }
        fontText.draw(batch, layout, x + 10, y + CHIEU_CAO_O_NHAP_DANGKY - 8);
    }

    private void dangKy() {
        if (tenTaiKhoanDky.isEmpty() || matKhauDky.isEmpty() || tenEmailDky.isEmpty()
            || RealnameDky.isEmpty() || GameNameDky.isEmpty()) {
            noiDungThongBao = "Vui lòng điền đầy đủ thông tin đăng ký.";
            doiTrangThai(TrangThaiManHinh.THONGBAO);
            return;
        }
        final String ten = tenTaiKhoanDky;
        final String mk = matKhauDky;
        final String email = tenEmailDky;
        final String tenThat = RealnameDky;
        final String gameName = GameNameDky;
        new Thread(new Runnable() {
            @Override
            public void run() {
                final boolean ok = ApiService.register(ten, mk, tenThat, email, gameName);
                Gdx.app.postRunnable(new Runnable() {
                    @Override
                    public void run() {
                        xuLyKetQuaDangKy(ok);
                    }
                });
            }
        }).start();
    }

    private void xuLyKetQuaDangKy(boolean ok) {
        if (ok) {
            System.out.println("Đăng ký thành công!");
            tenTaiKhoan = tenTaiKhoanDky; // điền sẵn để đăng nhập ngay sau khi đăng ký
            tenTaiKhoanDky = "";
            matKhauDky = "";
            tenEmailDky = "";
            RealnameDky = "";
            GameNameDky = "";
            doiTrangThai(TrangThaiManHinh.NONE);
        } else if (ApiService.loiMangGanNhat) {
            noiDungThongBao = "Mất kết nối mạng, vui lòng kiểm tra Internet rồi thử lại.";
            doiTrangThai(TrangThaiManHinh.THONGBAO);
        } else if (!ApiService.loiDangKyGanNhat.isEmpty()) {
            noiDungThongBao = ApiService.loiDangKyGanNhat;
            doiTrangThai(TrangThaiManHinh.THONGBAO);
        } else {
            System.out.println("Đăng ký thất bại!");
        }
    }

    // Thay the String.repeat (Java 11) de bien dich duoc tren Java 7.
    private static String layChuoiLap(String chuoi, int soLan) {
        StringBuilder sb = new StringBuilder();
        for (int i = 0; i < soLan; i++) {
            sb.append(chuoi);
        }
        return sb.toString();
    }

    @Override
    public void render(float delta) {
        Gdx.input.setOnscreenKeyboardVisible(coOnhapDangDuocChon());
        thoiGianHienNutClick -= delta;
        if (thoiGianHienNutClick <= 0) {
            if (trangThaiManHinh == TrangThaiManHinh.NONE) {
                if (chuyenManHinhOK) {
                    chuyenManHinhOK = false;

                    new Thread(new Runnable() {
                        @Override
                        public void run() {
                            // chạy ở thread phụ
                            final ProfileResult profileResult = ApiService.login(tenTaiKhoan, matKhau);

                            // gửi nhiệm vụ về main thread
                            Gdx.app.postRunnable(new Runnable() {
                                @Override
                                public void run() {
                                    if (profileResult != null && profileResult.status == ProfileResult.Status.OK) {
                                        System.out.println("Đăng nhập thành công!");
                                        State_Management.setUserResponse(profileResult.user);
                                        game.setScreen(new ManHinhMenu(game, null, null));
                                    } else if (ApiService.loiMangGanNhat) {
                                        noiDungThongBao = "Mất kết nối mạng, vui lòng kiểm tra Internet rồi thử lại.";
                                        doiTrangThai(TrangThaiManHinh.THONGBAO);
                                    } else {
                                        System.out.println("Đăng nhập thất bại!");
                                    }
                                }
                            });
                        }
                    }).start();
                }
                else if (chuyenManHinhDong) {
                    game.setScreen(new ManHinhMenu(game, null, null));
                    chuyenManHinhDong = false;
                } else if (isQuenMKPressed) {
                    doiTrangThai(TrangThaiManHinh.THONGBAO);
                } else if (isDangKyPressed) {
                    doiTrangThai(TrangThaiManHinh.DANGKY);
                }
            }

            if (trangThaiManHinh == TrangThaiManHinh.DANGKY) {
                if (nutManHinhDangKyChon == 1) {
                    nutManHinhDangKyChon = -1;
                    doiTrangThai(TrangThaiManHinh.NONE);
                }
                if (nutManHinhDangKyChon == 0) {
                    nutManHinhDangKyChon = -1;
                    dangKy();
                }
            }

            if (trangThaiManHinh == TrangThaiManHinh.THONGBAO) {
                if (isThongBaoOKPressed) {
                    doiTrangThai(TrangThaiManHinh.NONE);
                    isThongBaoOKPressed = false;
                }
            }

            isOkPressed = false;
            isDongPressed = false;
            isQuenMKPressed = false;
            isDangKyPressed = false;
            isGooglePressed = false;
        }

        if (Gdx.input.justTouched()) {
            Vector2 diem = camManager.uiViewport.unproject(new Vector2(Gdx.input.getX(), Gdx.input.getY()));
            int mouseX = (int) diem.x;
            int mouseY = (int) diem.y;
            float oX = (QuanLyCamera.VIRTUAL_WIDTH - 320) / 2f ;
            float oY1 = 272;
            float oY2 = 196;

            // Bấm chọn ô nhập. Form đăng ký có 5 hàng, mỗi hàng cao 36, cách nhau 8px.
            if (trangThaiManHinh == TrangThaiManHinh.DANGKY) {
                int hang = -1;
                for (int i = 0; i < Y_CAC_O_NHAP_DANGKY.length; i++) {
                    float y = Y_CAC_O_NHAP_DANGKY[i];
                    if (mouseX >= oX && mouseX <= oX + 340
                        && mouseY >= y && mouseY <= y + CHIEU_CAO_O_NHAP_DANGKY) {
                        hang = i;
                        break;
                    }
                }
                chonOnhapDangKy(hang);
            } else if (mouseX >= oX && mouseX <= oX + 340 && mouseY >= oY1 && mouseY <= oY1 + 40) {
                if (trangThaiManHinh == TrangThaiManHinh.NONE) {
                    oNhapTaiKhoanDuocChon = true;
                    oNhapMatKhauDuocChon = false;
                }
            } else if (mouseX >= oX && mouseX <= oX + 340 && mouseY >= oY2 && mouseY <= oY2 + 40) {
                if (trangThaiManHinh == TrangThaiManHinh.NONE) {
                    oNhapTaiKhoanDuocChon = false;
                    oNhapMatKhauDuocChon = true;
                }
            } else {
                if (trangThaiManHinh == TrangThaiManHinh.NONE) {
                    oNhapTaiKhoanDuocChon = false;
                    oNhapMatKhauDuocChon = false;
                }
            }
            if (trangThaiManHinh == TrangThaiManHinh.THONGBAO) {
                float nutX = (QuanLyCamera.VIRTUAL_WIDTH - 140) / 2f;
                float nutY = 70;
                if (mouseX >= nutX && mouseX <= nutX + 140 &&
                    mouseY >= nutY && mouseY <= nutY + 50) {
                    isThongBaoOKPressed = true;
                    thoiGianHienNutClick = 0.1f;
                }
                return;
            }

            float kdnW = 365;
            float kdnH = 210;
            float okX = (QuanLyCamera.VIRTUAL_WIDTH - kdnW) / 2f + 18;
            float okY = kdnH - 110;
            float quenX = (QuanLyCamera.VIRTUAL_WIDTH - kdnW) / 2f + 200;
            float quenY = kdnH - 110;

            if (mouseX >= 20 && mouseX <= 155 && mouseY >= 20 && mouseY <= 70) {
                isDongPressed = true;
                thoiGianHienNutClick = 0.1f;
                chuyenManHinhDong = true;
            }

            if (mouseX >= okX && mouseX <= okX + 142 && mouseY >= okY && mouseY <= okY + 48) {
                if (trangThaiManHinh == TrangThaiManHinh.NONE) {
                    isOkPressed = true;
                    thoiGianHienNutClick = 0.1f;
                    chuyenManHinhOK = true;
                }
                if (trangThaiManHinh == TrangThaiManHinh.DANGKY) {
                    // okX/okY của form đăng nhập rơi vào ô nhập của form đăng ký, nên form
                    // đăng ký dùng tọa độ riêng (DANGKY_PANEL_X + 18, DANGKY_NUT_Y).
                    if (mouseX >= DANGKY_PANEL_X + 18 && mouseX <= DANGKY_PANEL_X + 160
                        && mouseY >= DANGKY_NUT_Y && mouseY <= DANGKY_NUT_Y + 48) {
                        thoiGianHienNutClick = 0.1f;
                        nutManHinhDangKyChon = 0;
                    }
                }
            }

            if (mouseX >= quenX && mouseX <= quenX + 142 && mouseY >= quenY && mouseY <= quenY + 48) {
                if (trangThaiManHinh == TrangThaiManHinh.NONE) {
                    isQuenMKPressed = true;
                    thoiGianHienNutClick = 0.1f;
                }
                if (trangThaiManHinh == TrangThaiManHinh.DANGKY) {
                    if (mouseX >= DANGKY_PANEL_X + 200 && mouseX <= DANGKY_PANEL_X + 342
                        && mouseY >= DANGKY_NUT_Y && mouseY <= DANGKY_NUT_Y + 48) {
                        thoiGianHienNutClick = 0.1f;
                        nutManHinhDangKyChon = 1;
                    }
                }
            }

            if (mouseX >= 1020-20-135 && mouseX <= 1020-20 && mouseY >= 20 && mouseY <= 70) {
                isDangKyPressed = true;
                thoiGianHienNutClick = 0.1f;
            }

            if (trangThaiManHinh == TrangThaiManHinh.NONE) {
                float nutGoogleX = (QuanLyCamera.VIRTUAL_WIDTH - 200) / 2f;
                float nutGoogleY = 20;
                if (mouseX >= nutGoogleX && mouseX <= nutGoogleX + 200
                    && mouseY >= nutGoogleY && mouseY <= nutGoogleY + 50) {
                    isGooglePressed = true;
                    thoiGianHienNutClick = 0.1f;

                    // Mỗi nền tảng đăng ký sẵn 1 GoogleOAuthProvider phù hợp vào PlatformBridge lúc
                    // khởi động (Lwjgl3Launcher / AndroidLauncher) — core chỉ cần gọi qua interface.
                    if (com.dang.dragonboy.he_thong.PlatformBridge.googleOAuth == null) {
                        System.out.println("Đăng nhập Google chưa hỗ trợ trên nền tảng này");
                        return;
                    }

                    com.dang.dragonboy.he_thong.PlatformBridge.googleOAuth.login(new GoogleLoginCallback() {
                        @Override
                        public void onSuccess(final String idToken) {
                            new Thread(new Runnable() {
                                @Override
                                public void run() {
                                    ApiService.LoginWithGoogleResponse res =
                                        ApiService.loginWithGoogle(idToken);

                                    if (res != null) {
                                        State_Management.setToken(res.accessToken);
                                        State_Management.setAuth_id(res.authId);
                                        State_Management.setRefresh_token(res.refreshToken);

                                        // Gọi getProfile
                                        final ProfileResult user = ApiService.getProfile(res.accessToken);

                                        Gdx.app.postRunnable(new Runnable() {
                                            @Override
                                            public void run() {
                                                if (user != null && user.status == ProfileResult.Status.OK) {
                                                    game.setScreen(new ManHinhMenu(game, null, null));
                                                } else if (user != null && user.status == ProfileResult.Status.BANNED) {
                                                    game.setScreen(new ManHinhMenu(game, null, ManHinhMenu.TrangThai.BAN));
                                                } else if (ApiService.loiMangGanNhat) {
                                                    noiDungThongBao = "Mất kết nối mạng, vui lòng kiểm tra Internet rồi thử lại.";
                                                    doiTrangThai(TrangThaiManHinh.THONGBAO);
                                                } else {
                                                    System.out.println("Google login thất bại: không lấy được profile");
                                                }
                                            }
                                        });
                                    } else if (ApiService.loiMangGanNhat) {
                                        Gdx.app.postRunnable(new Runnable() {
                                            @Override
                                            public void run() {
                                                noiDungThongBao = "Mất kết nối mạng, vui lòng kiểm tra Internet rồi thử lại.";
                                                doiTrangThai(TrangThaiManHinh.THONGBAO);
                                            }
                                        });
                                    } else {
                                        Gdx.app.postRunnable(new Runnable() {
                                            @Override
                                            public void run() {
                                                System.out.println("Google login thất bại: server từ chối idToken");
                                                // Nếu Android dùng Credential Manager thì idToken có "aud" là
                                                // Web Client ID (google.client.id.web), khác với Desktop client
                                                // ID cũ — backend cần chấp nhận CẢ HAI client ID làm audience
                                                // hợp lệ, nếu không mọi lượt đăng nhập Google từ Android sẽ luôn
                                                // bị từ chối ở bước này dù chọn tài khoản thành công.
                                                noiDungThongBao = "Đăng nhập Google thất bại: server từ chối token. " +
                                                    "Có thể backend chưa chấp nhận audience của client Android/Web.";
                                                doiTrangThai(TrangThaiManHinh.THONGBAO);
                                            }
                                        });
                                    }
                                }
                            }).start();
                        }

                        @Override
                        public void onFailure(final String error) {
                            Gdx.app.postRunnable(new Runnable() {
                                @Override
                                public void run() {
                                    System.out.println("Lỗi đăng nhập Google: " + error);
                                    noiDungThongBao = "Đăng nhập Google thất bại: " + error;
                                    doiTrangThai(TrangThaiManHinh.THONGBAO);
                                }
                            });
                        }
                    });
                }
            }
        }

        scrollX_cay -= 30 * delta;
        scrollX_thap -= 60 * delta;
        if (scrollX_cay <= -340) scrollX_cay += 340;
        if (scrollX_thap <= -340) scrollX_thap += 340;

        batch.setProjectionMatrix(camManager.uiCamera.combined);
        shapeRenderer.setProjectionMatrix(camManager.uiCamera.combined);
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);
        shapeRenderer.setColor(25 / 255f, 176 / 255f, 248 / 255f, 1);
        shapeRenderer.rect(0, 460, 1020, 150);
        shapeRenderer.end();

        batch.begin();
        for (int i = 0; i < 4; i++) {
            batch.draw(sky, i * 255, 310, 255, 150);
            batch.draw(nuixa, i * 255, 310, 255, 150);
        }
        for (int i = 0; i < 2; i++) {
            batch.draw(nui, i * 510, 280, 510, 170);
        }
        for (int i = 0; i < 4; i++) {
            batch.draw(cayco, scrollX_cay + i * 340, 140, 340, 220);
        }
        for (int i = 0; i < 4; i++) {
            batch.draw(thap, scrollX_thap + i * 340, 0, 340, 280);
        }
        batch.end();

        if (trangThaiManHinh == TrangThaiManHinh.THONGBAO) {
            batch.begin();
            batch.draw(anhThongBao, (QuanLyCamera.VIRTUAL_WIDTH - 740) / 2f, 85, 740, 168);
            layout.setText(font, noiDungThongBao, font.getColor(), 700, com.badlogic.gdx.utils.Align.center, true);
            font.draw(batch, layout, (QuanLyCamera.VIRTUAL_WIDTH - 700) / 2f, 180 + layout.height / 2f);
            float nutX = (QuanLyCamera.VIRTUAL_WIDTH - 140) / 2f;
            float nutY = 70;
            batch.draw(isThongBaoOKPressed ? nutclick : nutdn, nutX, nutY, 140, 50);
            layout.setText(font, "OK");
            font.draw(batch, layout, nutX + (140 - layout.width) / 2f, nutY + 30);
            batch.end();
        }

        if (trangThaiManHinh == TrangThaiManHinh.NONE) {

            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);
            shapeRenderer.setColor(108f / 255f, 74f / 255f, 0f, 1f);
            shapeRenderer.rect((QuanLyCamera.VIRTUAL_WIDTH - 369) / 2f, 214 - 49, 369, 214);
            shapeRenderer.end();

            batch.begin();
            float kdnW = 365;
            float kdnH = 210;
            batch.draw(khungdangnhap, (QuanLyCamera.VIRTUAL_WIDTH - kdnW) / 2f, kdnH - 43, kdnW, kdnH);
            // Hiển thị ô tên tài khoản
            float oX = (QuanLyCamera.VIRTUAL_WIDTH - 320) / 2f;
            float oY1 = 272;
            float oY2 = 196;
            if (tenTaiKhoan.isEmpty()) {
                fontText.setColor(1.0f, 0.956f, 0.863f, 1f);
                layout.setText(fontText, "Tên tài khoản");
            } else {
                fontText.setColor(83 / 255f, 41 / 255f, 5 / 255f, 1); // nâu
                layout.setText(fontText, tenTaiKhoan);
            }
            fontText.draw(batch, layout, oX + 10, oY1 + 25);

            // Hiển thị ô mật khẩu (ẩn bằng ***)
            if (matKhau.isEmpty()) {
                fontText.setColor(1.0f, 0.956f, 0.863f, 1f); // xám
                layout.setText(fontText, "Mật khẩu");
            } else {
                fontText.setColor(83 / 255f, 41 / 255f, 5 / 255f, 1); // nâu
                layout.setText(fontText, layChuoiLap("*", matKhau.length()));
            }
            fontText.draw(batch, layout, oX + 10, oY2 + 25);

            batch.draw(logo, 355, 325, 320, 210);

            layout.setText(fontThuong, "nronline.vercel.app");
            fontThuong.setColor(1, 1, 1, 1);
            fontThuong.draw(batch, layout, QuanLyCamera.VIRTUAL_WIDTH - layout.width - 10, 600);
            layout.setText(fontThuong, "V0.0.0");
            fontThuong.draw(batch, layout, QuanLyCamera.VIRTUAL_WIDTH - layout.width - 10, 580);

            font.setColor(83 / 255f, 41 / 255f, 5 / 255f, 1);
            float nutOkX = (QuanLyCamera.VIRTUAL_WIDTH - kdnW) / 2f + 18;
            float nutOkY = kdnH - 110;
            float nutQuenX = (QuanLyCamera.VIRTUAL_WIDTH - kdnW) / 2f + 200;
            float nutQuenY = kdnH - 110;
            int nutDongX = 20;
            int nutDongY = 20;

            batch.draw(isOkPressed ? nutclick : nutdn, nutOkX, nutOkY, 142, 48);
            layout.setText(font, "OK");
            font.draw(batch, layout, nutOkX + (142 - layout.width) / 2, nutOkY + 30);

            batch.draw(isDongPressed ? nutclick : nutdn, nutDongX, nutDongY, 135, 50);
            layout.setText(font, "Đóng");
            font.draw(batch, layout, nutDongX + (135 - layout.width) / 2, nutDongY + 30);

            batch.draw(isDangKyPressed ? nutclick : nutdn, 1020 - nutDongX - 135, nutDongY, 135, 50);
            layout.setText(font, "Đăng ký");
            font.draw(batch, layout, 1020 - nutDongX - 135 + (135 - layout.width) / 2, nutDongY + 30);

            batch.draw(isQuenMKPressed ? nutclick : nutdn, nutQuenX, nutQuenY, 142, 48);
            layout.setText(font, "Quên M.Khẩu");
            font.draw(batch, layout, nutQuenX + (142 - layout.width) / 2, nutQuenY + 30);

            float nutGoogleX = (QuanLyCamera.VIRTUAL_WIDTH - 200) / 2f;
            float nutGoogleY = nutDongY;
            batch.draw(isGooglePressed ? nutclick : nutdn, nutGoogleX, nutGoogleY, 200, 48);
            layout.setText(font, "Đăng nhập Google");
            font.draw(batch, layout, nutGoogleX + (200 - layout.width) / 2, nutGoogleY + 30);
            batch.end();
        }

        if (trangThaiManHinh == TrangThaiManHinh.DANGKY) {
            // Panel + 5 ô vẽ bằng ShapeRenderer, không dùng ảnh khungdangnhap: ảnh đó có sẵn 2 ô
            // nhập vẽ sẵn trong ảnh, kéo dãn lên cao hơn 210px sẽ làm 2 ô phình to và che form.
            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);
            // Viền nâu đậm quanh panel.
            shapeRenderer.setColor(108f / 255f, 74f / 255f, 0f, 1f);
            shapeRenderer.rect(DANGKY_PANEL_X - 2, DANGKY_PANEL_Y - 2, DANGKY_PANEL_W + 4, DANGKY_PANEL_H + 4);
            // Thân panel: nền kem nhạt, giống nền của ảnh khung đăng nhập.
            shapeRenderer.setColor(245f / 255f, 231f / 255f, 196f / 255f, 1f);
            shapeRenderer.rect(DANGKY_PANEL_X, DANGKY_PANEL_Y, DANGKY_PANEL_W, DANGKY_PANEL_H);
            // Nền từng ô nhập: kem đậm hơn, cách đều nhau.
            shapeRenderer.setColor(238f / 255f, 213f / 255f, 158f / 255f, 1f);
            float oX = (QuanLyCamera.VIRTUAL_WIDTH - 320) / 2f;
            for (int i = 0; i < Y_CAC_O_NHAP_DANGKY.length; i++) {
                shapeRenderer.rect(oX, Y_CAC_O_NHAP_DANGKY[i], 320, CHIEU_CAO_O_NHAP_DANGKY);
            }
            shapeRenderer.end();

            batch.begin();
            veOnhapDangKy(tenTaiKhoanDky, "Tên tài khoản", oX, Y_CAC_O_NHAP_DANGKY[0], false);
            veOnhapDangKy(matKhauDky, "Mật khẩu", oX, Y_CAC_O_NHAP_DANGKY[1], true);
            veOnhapDangKy(tenEmailDky, "Email", oX, Y_CAC_O_NHAP_DANGKY[2], false);
            veOnhapDangKy(RealnameDky, "Tên thật", oX, Y_CAC_O_NHAP_DANGKY[3], false);
            veOnhapDangKy(GameNameDky, "Tên nhân vật trong game", oX, Y_CAC_O_NHAP_DANGKY[4], false);

            batch.draw(logo, 355, 325, 320, 210);

            layout.setText(fontThuong, "nronline.vercel.app");
            fontThuong.setColor(1, 1, 1, 1);
            fontThuong.draw(batch, layout, QuanLyCamera.VIRTUAL_WIDTH - layout.width - 10, 600);
            layout.setText(fontThuong, "V0.0.0");
            fontThuong.draw(batch, layout, QuanLyCamera.VIRTUAL_WIDTH - layout.width - 10, 580);

            font.setColor(83 / 255f, 41 / 255f, 5 / 255f, 1);
            float nutOkX = DANGKY_PANEL_X + 18;
            float nutQuenX = DANGKY_PANEL_X + 200;

            batch.draw(thoiGianHienNutClick > 0 && nutManHinhDangKyChon == 0 ? nutclick : nutdn, nutOkX, DANGKY_NUT_Y, 142, 48);
            layout.setText(font, "Đăng ký");
            font.draw(batch, layout, nutOkX + (142 - layout.width) / 2, DANGKY_NUT_Y + 30);

            batch.draw(thoiGianHienNutClick > 0 && nutManHinhDangKyChon == 1 ? nutclick : nutdn, nutQuenX, DANGKY_NUT_Y, 142, 48);
            layout.setText(font, "Quay lại");
            font.draw(batch, layout, nutQuenX + (142 - layout.width) / 2, DANGKY_NUT_Y + 30);

            batch.end();
        }
    }

    @Override public void resize(int width, int height) {
        camManager.resize(width, height);
    }
    @Override public void pause() {}
    @Override public void resume() {}
    @Override public void hide() {}

    @Override
    public void dispose() {
        shapeRenderer.dispose();
        batch.dispose();
        font.dispose();
        fontText.dispose();
        fontThuong.dispose();
        sky.dispose();
        nuixa.dispose();
        nui.dispose();
        cayco.dispose();
        thap.dispose();
        logo.dispose();
        nutdn.dispose();
        nutclick.dispose();
        khungdangnhap.dispose();
        anhThongBao.dispose();
    }
}
