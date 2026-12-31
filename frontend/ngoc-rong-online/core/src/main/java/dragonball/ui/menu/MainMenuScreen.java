package dragonball.ui.menu;
import dragonball.ui.menu.ServerSelectionScreen;
import dragonball.ui.menu.NewGameScreen;
import dragonball.ui.menu.AccountSwitchScreen;
import dragonball.ui.gameplay.map.DoiMoTraiDatScreen;
import dragonball.ui.gameplay.map.RuongLuaScreen;
import dragonball.ui.gameplay.map.BangNamekScreen;
import dragonball.ui.gameplay.map.CameraManager;
import dragonball.ui.gameplay.map.DoiHoaCucScreenMoi;
import dragonball.ui.gameplay.map.DoiHoaCucScreen;
import dragonball.ui.gameplay.map.DoDongBangScreen;
import dragonball.ui.gameplay.map.DongCuaScreen;
import dragonball.ui.gameplay.map.NhaGohanScreen;
import dragonball.ui.gameplay.map.SaMacXaydaScreen;
import dragonball.ui.gameplay.map.CaoNguyenXaydaScreen;
import dragonball.ui.gameplay.map.SonDongNamekScreen;
import dragonball.ui.gameplay.map.RungXanhScreen;
import dragonball.game.map.MapIdHelper;
import dragonball.ui.gameplay.map.MapTileScreen;
import dragonball.ui.gameplay.map.LangAruScreen;
import dragonball.realtime.client.RealtimeClient;
import dragonball.api.auth.AuthApi;
import dragonball.ui.menu.MainMenuScreen;
import dragonball.ui.login.SplashScreen;

import com.badlogic.gdx.Screen;
import com.badlogic.gdx.Gdx;
import com.badlogic.gdx.graphics.GL20;
import com.badlogic.gdx.graphics.Texture;
import com.badlogic.gdx.graphics.g2d.BitmapFont;
import com.badlogic.gdx.graphics.g2d.GlyphLayout;
import com.badlogic.gdx.graphics.g2d.SpriteBatch;
import com.badlogic.gdx.graphics.glutils.ShapeRenderer;
import com.badlogic.gdx.graphics.g2d.freetype.FreeTypeFontGenerator;

import dragonball.session.LocalStorage;
import dragonball.session.SessionManager;
import dragonball.app.AppConfig;
import dragonball.app.Factory;
import dragonball.app.Main;
import dragonball.app.MusicManager;
import com.badlogic.gdx.math.Vector2;

import dragonball.api.user.UserResponse;
import dragonball.api.auth.BanStatus;
import dragonball.realtime.client.LegacyRealtimeTransport;
import org.json.JSONObject;

import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.util.Map;
import java.util.Scanner;

public class MainMenuScreen implements Screen {
    public enum PlayerCharacterState {
        NONE,
        BAN,
        SERVER_ERROR,
        FORCE_LOGOUT
    }

    private PlayerCharacterState trangThaiManHinh = PlayerCharacterState.NONE;
    private Main game;
    private SpriteBatch batch;
    private ShapeRenderer shapeRenderer;
    // Màn hình này chưa từng dùng camera/viewport nào — vẽ theo hệ pixel THẬT của thiết bị
    // (mặc định của SpriteBatch/ShapeRenderer), trong khi toàn bộ toạ độ trong file là hằng số
    // ảo 1020x610. Trên PC trùng khớp vì cửa sổ luôn đúng 1020x610, nhưng vỡ layout/bắt sai click
    // trên điện thoại. Thêm 1 viewport ảo cố định để cả vẽ lẫn chạm đều đúng trên mọi màn hình.
    private final CameraManager camManager = new CameraManager();

    private Texture anhThongBao;
    private float timeClickNutThongBao = 0f;
    private Texture sky, nuixa, nui, nuicay, nuithap;
    private Texture logo, nutdn, nutclick, nutdn1, nutclick1;
    private BitmapFont font, fontSplash, fontThuong;
    private GlyphLayout layout;

    private float scrollX_cay = 0;
    private float scrollX_thap = 0;
    private boolean[] nutDangDuocBam = new boolean[4];
    private float nutClickTimer = 0f;
    private int nutDuocChon = -1;

    private Boolean serverOnline = null; // null = chưa check

    private volatile boolean dangKetNoi = false;
    private float dotTimer = 0f;
    private int soCham = 1; // 1, 2, hoặc 3
    private volatile BanStatus ketQuaKiemTraBan = null; // null = chưa có kết quả
    private float thoiGianChoHttp = 0f;
    private static final float NGUONG_HIEN_CHAM = 0.3f; // chờ 0.3s mới hiện
    private String tenHienThi = "";

    private Object mayChu; // biến lưu máy chủ đc chọn
    public MainMenuScreen(Main game ,Object mayChu, PlayerCharacterState trangThaiBanDau) {
        this.game = game;
        this.mayChu = (mayChu != null) ? mayChu : 1; // Nếu null thì mặc định là 1
        batch = new SpriteBatch();
        shapeRenderer = new ShapeRenderer();
        layout = new GlyphLayout();

        if (trangThaiBanDau != null) {
            this.trangThaiManHinh = trangThaiBanDau;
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
        if (dangKetNoi) {
            if (thoiGianChoHttp >= NGUONG_HIEN_CHAM) {
                // Chỉ chạy animation sau 0.3s
                dotTimer += delta;
                if (dotTimer >= 0.4f) {
                    dotTimer = 0f;
                    soCham = (soCham % 3) + 1;
                }
                tenHienThi = "Đang kiểm tra" + layChuoiLap(".", soCham);
            }

            // Kiểm tra kết quả từ background thread
            if (ketQuaKiemTraBan != null) {
                dangKetNoi = false;
                BanStatus kq = ketQuaKiemTraBan;
                ketQuaKiemTraBan = null;

                UserResponse user = SessionManager.getUserResponse();
                String token = SessionManager.getToken();
                if (kq == BanStatus.PASS) {
                    if (!user.daVaoTaiKhoanLanDau) {
                        game.setScreen(new SplashScreen(game, new Factory<Screen>() {
                            @Override
                            public Screen create() {
                                return new NhaGohanScreen(game, "admin", "traidat", "Goku", null);
                            }
                        }));
                    } else {
                        if (user.mapHienTai.equals("Nhà Gôhan")) {
                            game.setScreen(new SplashScreen(game, new Factory<Screen>() {
                                @Override
                                public Screen create() {
                                    return new NhaGohanScreen(game, "admin", "traidat", "Goku", null);
                                }
                            }));
                        } else if (user.mapHienTai.equals("Làng Aru")) {
                            game.setScreen(new SplashScreen(game, new Factory<Screen>() {
                                @Override
                                public Screen create() {
                                    return new LangAruScreen(game, null);
                                }
                            }));
                        } else if (user.mapHienTai.equals("Đồi Hoa Cúc")) {
                            game.setScreen(new SplashScreen(game, new Factory<Screen>() {
                                @Override
                                public Screen create() {
                                    return new DoiHoaCucScreen(game, null);
                                }
                            }));
                        } else if (user.mapHienTai.equals("Đồi Hoa Cúc Mới")) {
                            game.setScreen(new SplashScreen(game, new Factory<Screen>() {
                                @Override
                                public Screen create() {
                                    return new dragonball.ui.gameplay.map.DoiHoaCucScreenMoi(game, null);
                                }
                            }));
                        } else if (user.mapHienTai.equals("Rừng Xanh")) {
                            game.setScreen(new SplashScreen(game, new Factory<Screen>() {
                                @Override
                                public Screen create() {
                                    return new dragonball.ui.gameplay.map.RungXanhScreen(game, null);
                                }
                            }));
                        } else if (user.mapHienTai.equals("Động Cửa")) {
                            game.setScreen(new SplashScreen(game, new Factory<Screen>() {
                                @Override
                                public Screen create() {
                                    return new dragonball.ui.gameplay.map.DongCuaScreen(game, null);
                                }
                            }));
                        } else if (user.mapHienTai.equals("Cao Nguyên Xayda")) {
                            game.setScreen(new SplashScreen(game, new Factory<Screen>() {
                                @Override
                                public Screen create() {
                                    return new dragonball.ui.gameplay.map.CaoNguyenXaydaScreen(game, null);
                                }
                            }));
                        } else if (user.mapHienTai.equals("Băng Namek")) {
                            game.setScreen(new SplashScreen(game, new Factory<Screen>() {
                                @Override
                                public Screen create() {
                                    return new dragonball.ui.gameplay.map.BangNamekScreen(game, null);
                                }
                            }));
                        } else if (user.mapHienTai.equals("Sơn Đồng Namek")) {
                            game.setScreen(new SplashScreen(game, new Factory<Screen>() {
                                @Override
                                public Screen create() {
                                    return new dragonball.ui.gameplay.map.SonDongNamekScreen(game, null);
                                }
                            }));
                        } else if (user.mapHienTai.equals("Đồi Mỏ Trái Đất")) {
                            game.setScreen(new SplashScreen(game, new Factory<Screen>() {
                                @Override
                                public Screen create() {
                                    return new dragonball.ui.gameplay.map.DoiMoTraiDatScreen(game, null);
                                }
                            }));
                        } else if (user.mapHienTai.equals("Ruộng Lúa")) {
                            game.setScreen(new SplashScreen(game, new Factory<Screen>() {
                                @Override
                                public Screen create() {
                                    return new dragonball.ui.gameplay.map.RuongLuaScreen(game, null);
                                }
                            }));
                        } else if (user.mapHienTai.equals("Sa Mạc Xayda")) {
                            game.setScreen(new SplashScreen(game, new Factory<Screen>() {
                                @Override
                                public Screen create() {
                                    return new dragonball.ui.gameplay.map.SaMacXaydaScreen(game, null);
                                }
                            }));
                        } else if (user.mapHienTai.equals("Độ Đóng Băng")) {
                            game.setScreen(new SplashScreen(game, new Factory<Screen>() {
                                @Override
                                public Screen create() {
                                    return new dragonball.ui.gameplay.map.DoDongBangScreen(game, null);
                                }
                            }));
                        } else if (user.mapHienTai != null && user.mapHienTai.startsWith("Map ")) {
                            // Map tile J2ME (39, 40, 41, 147, 153, 182, 200) — trước đây
                            // rơi vào đây thì KHÔNG setScreen gì, màn hình đứng yên.
                            final int mapId = dragonball.game.map.MapIdHelper.layMapId(user.mapHienTai);
                            if (mapId != 0) {
                                game.setScreen(new SplashScreen(game, new Factory<Screen>() {
                                    @Override
                                    public Screen create() {
                                        return new dragonball.ui.gameplay.map.MapTileScreen(game, mapId, null);
                                    }
                                }));
                            } else {
                                System.out.println("MapHienTai khong ho tro, quay ve Nha Gohan: " + user.mapHienTai);
                                game.setScreen(new SplashScreen(game, new Factory<Screen>() {
                                    @Override
                                    public Screen create() {
                                        return new NhaGohanScreen(game, "admin", "traidat", "Goku", null);
                                    }
                                }));
                            }
                        } else {
                            System.out.println("MapHienTai khong ho tro, quay ve Nha Gohan: " + user.mapHienTai);
                            game.setScreen(new SplashScreen(game, new Factory<Screen>() {
                                @Override
                                public Screen create() {
                                    return new NhaGohanScreen(game, "admin", "traidat", "Goku", null);
                                }
                            }));
                        }
                    }
                    if (!RealtimeClient.isConnected()) {
                        new Thread(new Runnable() {
                            @Override
                            public void run() {
                            try {
                                URL url = new URL(AppConfig.get("api.base.url")+"/game/play");
                                HttpURLConnection conn = (HttpURLConnection) url.openConnection();
                                conn.setRequestMethod("POST");
                                conn.setRequestProperty("Authorization", "Bearer " + token);
                                conn.setRequestProperty("Content-Type", "application/json");
                                conn.setDoOutput(true);

                                int responseCode = conn.getResponseCode();

                                if (responseCode == 200 || responseCode == 201) {
                                    Scanner scanner = new Scanner(conn.getInputStream());
                                    StringBuilder responseBody = new StringBuilder();
                                    while (scanner.hasNextLine())
                                        responseBody.append(scanner.nextLine());
                                    scanner.close();

                                    JSONObject json = new JSONObject(responseBody.toString());
                                    String gameSessionId = json.getString("gameSessionId");
                                    SessionManager.gameSessionId = gameSessionId;

                                    conn.disconnect();
                                    RealtimeClient.reset();
                                    RealtimeClient.connect(token);
                                } else {
                                    // K cần xét 403 vì isNotBan được gọi trước và đã check user có đang bị ban chưa rồi
                                    System.out.println("/play thất bại: " + responseCode);
                                    conn.disconnect();

                                    // Fail fast cho case 503 bảo trì — user đang ở loading splash hoặc vừa vào màn game,
                                    // chuyển về menu ngay để hiển thị message bảo trì
                                    if (responseCode == 503) {
                                        Gdx.app.postRunnable(new Runnable() {
                                            @Override
                                            public void run() {
                                                SessionManager.setForceLogoutMessage("Server đang bảo trì, vui lòng quay lại sau");
                                                game.setScreen(new MainMenuScreen(game, mayChu, MainMenuScreen.PlayerCharacterState.FORCE_LOGOUT));
                                            }
                                        });
                                    }
                                }
                            } catch (Exception e) {
                                e.printStackTrace();
                            }
                            }
                        }).start();
                    }
                } else if (kq == BanStatus.BAN) {
                    trangThaiManHinh = PlayerCharacterState.BAN;
                } else if (kq == BanStatus.SERVER_ERROR) {
                    serverOnline = false;
                }
            }
        } else {
            // Set tên bình thường khi không kết nối
            UserResponse userResponse = SessionManager.getUserResponse();
            if (userResponse != null) {
                String username = userResponse.username;
                tenHienThi = "TK. " + username;
            }
        }
        if (serverOnline != null && !serverOnline && trangThaiManHinh != PlayerCharacterState.SERVER_ERROR) trangThaiManHinh = PlayerCharacterState.SERVER_ERROR;
        if (Gdx.input.justTouched() && !dangKetNoi) {
            Vector2 diem = camManager.uiViewport.unproject(new Vector2(Gdx.input.getX(), Gdx.input.getY()));
            int mouseX = (int) diem.x;
            int mouseY = (int) diem.y;
            if (trangThaiManHinh == PlayerCharacterState.NONE) {
                int[] ys = {320, 255, 190, 125};

                int soNut = ys.length;

                if (SessionManager.getUserResponse() == null) soNut = 3;

                for (int i = 0; i < soNut; i++) {
                    int btnX = 352, btnY = ys[i], btnWidth = 325, btnHeight = 50;
                    if (mouseX >= btnX && mouseX <= btnX + btnWidth &&
                        mouseY >= btnY && mouseY <= btnY + btnHeight) {
                        nutDangDuocBam[i] = true;
                        nutClickTimer = 0.1f;
                        nutDuocChon = i;
                    }
                }
            } else if (trangThaiManHinh == PlayerCharacterState.BAN) {
                float nutX = (CameraManager.VIRTUAL_WIDTH - 140) / 2f;
                float nutY = 70;
                if (mouseX >= nutX && mouseX <= nutX + 140 &&
                    mouseY >= nutY && mouseY <= nutY + 50) {
                    timeClickNutThongBao = 0.1f;
                }
            } else if (trangThaiManHinh == PlayerCharacterState.SERVER_ERROR) {
                float nutX = (CameraManager.VIRTUAL_WIDTH - 140) / 2f;
                float nutY = 70;
                if (mouseX >= nutX && mouseX <= nutX + 140 &&
                    mouseY >= nutY && mouseY <= nutY + 50) {
                    timeClickNutThongBao = 0.1f;
                }
            } else if (trangThaiManHinh == PlayerCharacterState.FORCE_LOGOUT) {
                float nutX = (CameraManager.VIRTUAL_WIDTH - 140) / 2f;
                float nutY = 70;
                if (mouseX >= nutX && mouseX <= nutX + 140 &&
                    mouseY >= nutY && mouseY <= nutY + 50) {
                    timeClickNutThongBao = 0.1f;
                }
            }
        }

        if (timeClickNutThongBao > 0) {
            timeClickNutThongBao -= delta;
            if (timeClickNutThongBao <= 0) {
                if (trangThaiManHinh == PlayerCharacterState.SERVER_ERROR) {
                    serverOnline = true;
                }
                trangThaiManHinh = PlayerCharacterState.NONE;
            }
        }

        if (nutClickTimer > 0) {
            nutClickTimer -= delta;
            if (nutClickTimer <= 0) {
                for (int i = 0; i < nutDangDuocBam.length; i++) {
                    nutDangDuocBam[i] = false;
                }
            }
        }
        if (nutClickTimer <= 0 && nutDuocChon != -1) {
            Screen nextScreen = null;
            String token = SessionManager.getToken();
            UserResponse user = SessionManager.getUserResponse();
            if (user != null) {
                switch (nutDuocChon) {
                    case 0:
                        // Thay vì gọi AuthApi.isNotBanned(token) trực tiếp:
                        dangKetNoi = true;
                        ketQuaKiemTraBan = null;
                        dotTimer = 0f;
                        soCham = 1;

                        new Thread(new Runnable() {
                            @Override
                            public void run() {
                                BanStatus kq = AuthApi.isNotBanned(token);
                                ketQuaKiemTraBan = kq; // render thread đọc biến này
                            }
                        }).start();
                        break;
                    case 1:
                        nextScreen = new NewGameScreen(game);
                        break;
                    case 2:
                        nextScreen = new AccountSwitchScreen(game);
                        break;
                    case 3:
                        nextScreen = new ServerSelectionScreen(game);
                        break;
                }
                nutDuocChon = -1;
                if (nextScreen != null) {
                    game.setScreen(new SplashScreen(game, nextScreen));
                }
            } else {
                switch (nutDuocChon) {
                    case 0:
                        nextScreen = new NewGameScreen(game);
                        break;
                    case 1:
                        nextScreen = new AccountSwitchScreen(game);
                        break;
                    case 2:
                        nextScreen = new ServerSelectionScreen(game);
                        break;
                }
                nutDuocChon = -1;
                if (nextScreen != null) {
                    game.setScreen(new SplashScreen(game, nextScreen));
                }
            }
        }
        scrollX_cay -= 30 * delta;
        scrollX_thap -= 60 * delta;
        if (scrollX_cay <= -340) scrollX_cay += 340;
        if (scrollX_thap <= -340) scrollX_thap += 340;

        Gdx.gl.glClearColor(0, 0, 0, 1);
        Gdx.gl.glClear(GL20.GL_COLOR_BUFFER_BIT);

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
            batch.draw(nuicay, scrollX_cay + i * 340, 140, 340, 220);
        }
        for (int i = 0; i < 4; i++) {
            batch.draw(nuithap, scrollX_thap + i * 340, 0, 340, 280);
        }

        if (trangThaiManHinh == PlayerCharacterState.NONE) {
            batch.draw(logo, 355, 360, 320, 200);
            String[] labels;
            if (SessionManager.getUserResponse() != null) {
                labels = new String[]{
                    tenHienThi,
                    "Chơi mới",
                    "Đổi tài khoản",
                    "Máy chủ: Vũ trụ " + mayChu
                };
                if ("HAIDANG1".equals(mayChu)) {
                    labels[2] = "Máy chủ: HAIDANG1";
                }
                int[] ys = {320, 255, 190, 125};
                int[] textYs = {350, 284, 219, 154};

                font.setColor(83 / 255f, 41 / 255f, 5 / 255f, 1);
                for (int i = 0; i < labels.length; i++) {
                    Texture tex = nutDangDuocBam[i] ? nutclick : nutdn;
                    batch.draw(tex, 352, ys[i], 325, 50);
                    layout.setText(font, labels[i]);
                    float textX = 352 + (325 - layout.width) / 2;
                    font.draw(batch, layout, textX, textYs[i]);
                }
            } else {
                labels = new String[]{
                    "Chơi mới",
                    "Đổi tài khoản",
                    "Máy chủ: Vũ trụ " + mayChu
                };

                if ("HAIDANG1".equals(mayChu)) {
                    labels[2] = "Máy chủ: HAIDANG1";
                }
                int[] ys = {320, 255, 190};
                int[] textYs = {350, 284, 219};

                font.setColor(83 / 255f, 41 / 255f, 5 / 255f, 1);
                for (int i = 0; i < labels.length; i++) {
                    Texture tex = nutDangDuocBam[i] ? nutclick : nutdn;
                    batch.draw(tex, 352, ys[i], 325, 50);
                    layout.setText(font, labels[i]);
                    float textX = 352 + (325 - layout.width) / 2;
                    font.draw(batch, layout, textX, textYs[i]);
                }
            }
        } else if (trangThaiManHinh == PlayerCharacterState.BAN) {
            font.setColor(83 / 255f, 41 / 255f, 5 / 255f, 1);
            batch.draw(anhThongBao, (CameraManager.VIRTUAL_WIDTH - 740) / 2f, 85, 740, 168);
            layout.setText(font, "Tài khoản đã bị khóa, vui lòng liên hệ admin để được hỗ trợ");
            font.draw(batch, layout, (CameraManager.VIRTUAL_WIDTH - layout.width) / 2, 180);
            float nutX = (CameraManager.VIRTUAL_WIDTH - 140) / 2f;
            float nutY = 70;
            batch.draw(timeClickNutThongBao > 0 ? nutclick1 : nutdn1, nutX, nutY, 140, 50);
            layout.setText(font, "OK");
            font.draw(batch, layout, nutX + (140 - layout.width) / 2f, nutY + 30);
        } else if (trangThaiManHinh == PlayerCharacterState.SERVER_ERROR) {
            batch.draw(anhThongBao, (CameraManager.VIRTUAL_WIDTH - 740) / 2f, 85, 740, 168);
            font.setColor(83 / 255f, 41 / 255f, 5 / 255f, 1);
            layout.setText(font, "Máy chủ mất kết nối, vui lòng thử lại sau");
            font.draw(batch, layout, (CameraManager.VIRTUAL_WIDTH - layout.width) / 2, 180);
            float nutX = (CameraManager.VIRTUAL_WIDTH - 140) / 2f;
            float nutY = 70;
            batch.draw(timeClickNutThongBao > 0 ? nutclick1 : nutdn1, nutX, nutY, 140, 50);
            layout.setText(font, "OK");
            font.draw(batch, layout, nutX + (140 - layout.width) / 2f, nutY + 30);
        } else if (trangThaiManHinh == PlayerCharacterState.FORCE_LOGOUT) {  // THÊM
            batch.draw(anhThongBao, (CameraManager.VIRTUAL_WIDTH - 740) / 2f, 85, 740, 168);
            font.setColor(83 / 255f, 41 / 255f, 5 / 255f, 1);
            layout.setText(font, SessionManager.getForceLogoutMessage());
            font.draw(batch, layout, (CameraManager.VIRTUAL_WIDTH - layout.width) / 2, 180);
            float nutX = (CameraManager.VIRTUAL_WIDTH - 140) / 2f;
            float nutY = 70;
            batch.draw(timeClickNutThongBao > 0 ? nutclick1 : nutdn1, nutX, nutY, 140, 50);
            layout.setText(font, "OK");
            font.draw(batch, layout, nutX + (140 - layout.width) / 2f, nutY + 30);
        }

        layout.setText(fontSplash, "Xóa dữ liệu");
        fontSplash.setColor(1, 1, 1, 1);
        fontSplash.draw(batch, layout, CameraManager.VIRTUAL_WIDTH - layout.width - 10, 30);

        layout.setText(fontThuong, "nronline.vercel.app");
        fontThuong.setColor(1, 1, 1, 1);
        fontThuong.draw(batch, layout, CameraManager.VIRTUAL_WIDTH - layout.width - 10, 600);

        layout.setText(fontThuong, "V0.0.0");
        fontThuong.draw(batch, layout, CameraManager.VIRTUAL_WIDTH - layout.width - 10, 580);
        batch.end();
    }

    @Override public void dispose() {
        batch.dispose();
        shapeRenderer.dispose();
        sky.dispose(); nuixa.dispose(); nui.dispose();
        nuicay.dispose(); nuithap.dispose(); logo.dispose();
        nutdn.dispose(); nutclick.dispose();
        font.dispose(); fontSplash.dispose(); fontThuong.dispose();
        anhThongBao.dispose();
    }

    @Override public void show() {
        sky = new Texture("hud/giaodienngoai/"+"traidat"+ "/" + "sky_" + "traidat" + ".png");
        nuixa = new Texture("hud/giaodienngoai/"+"traidat"+ "/" + "nuixa_" + "traidat" + ".png");
        nui = new Texture("hud/giaodienngoai/" + "traidat" + "/" + "nui_" + "traidat" + ".png");
        nuicay = new Texture("hud/giaodienngoai/"+"traidat"+ "/" + "nuicay_" + "traidat" + ".png");
        nuithap = new Texture("hud/giaodienngoai/"+"traidat"+ "/" + "nuithap_" + "traidat" + ".png");

        logo = new Texture("hud/giaodienngoai/chung/chuberong.png");
        nutdn = new Texture("hud/giaodienngoai/chung/nutdangnhap2.png");
        nutclick = new Texture("hud/giaodienngoai/chung/nutclick.png");

        nutdn1 = new Texture("hud/giaodienngoai/chung/nutdangnhap3.png");
        nutclick1 = new Texture("hud/giaodienngoai/chung/nutclick2.png");

        anhThongBao = new Texture("hud/giaodienngoai/chung/khungthongbao.png");

        FreeTypeFontGenerator generator = new FreeTypeFontGenerator(Gdx.files.internal("font/fontt.ttf"));
        FreeTypeFontGenerator.FreeTypeFontParameter parameter = new FreeTypeFontGenerator.FreeTypeFontParameter();
        // Bật lọc Linear thay vì Nearest (mặc định) — chữ FreeType generate ở kích thước cố định
        // rồi bị phóng to theo viewport ảo trên điện thoại (tỉ lệ luôn > 1x), Nearest filter làm chữ
        // vỡ nét/răng cưa khi phóng to, Linear cho chữ mượt hơn nhiều.
        parameter.minFilter = com.badlogic.gdx.graphics.Texture.TextureFilter.Linear;
        parameter.magFilter = com.badlogic.gdx.graphics.Texture.TextureFilter.Linear;
        parameter.size = 18;
        parameter.characters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!?.,  @ ! , % # Xóa dữ liệu Đă ậ ở ớ ổ à ả á ế ủ vũ trụ ơ : ị ò ê đ ư ợ ỗ ợ ể ã máy chủ mất kết nối vui lòng thử lại sau tài khoản được đăng nhập tại nơi khác kết nối bị gián đoạn quay về màn hình chính";
        font = generator.generateFont(parameter);
        parameter.size = 14;
        fontSplash = generator.generateFont(parameter);
        generator.dispose();

        FreeTypeFontGenerator genThuong = new FreeTypeFontGenerator(Gdx.files.internal("font/fontthuong.ttf"));
        FreeTypeFontGenerator.FreeTypeFontParameter paramThuong = new FreeTypeFontGenerator.FreeTypeFontParameter();
        // Bật lọc Linear thay vì Nearest (mặc định) — chữ FreeType generate ở kích thước cố định
        // rồi bị phóng to theo viewport ảo trên điện thoại (tỉ lệ luôn > 1x), Nearest filter làm chữ
        // vỡ nét/răng cưa khi phóng to, Linear cho chữ mượt hơn nhiều.
        paramThuong.minFilter = com.badlogic.gdx.graphics.Texture.TextureFilter.Linear;
        paramThuong.magFilter = com.badlogic.gdx.graphics.Texture.TextureFilter.Linear;
        paramThuong.size = 25;
        paramThuong.characters = parameter.characters;
        fontThuong = genThuong.generateFont(paramThuong);
        genThuong.dispose();
    }
    @Override public void resize(int width, int height) {
        camManager.resize(width, height);
    }
    @Override public void pause() {}
    @Override public void resume() {}
    @Override public void hide() {}
}
