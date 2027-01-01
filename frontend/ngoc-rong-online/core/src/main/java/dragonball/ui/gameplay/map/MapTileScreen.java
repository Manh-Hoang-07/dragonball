package dragonball.ui.gameplay.map;
import dragonball.ui.gameplay.map.CameraManager;
import dragonball.ui.gameplay.map.MapTileScreen;
import dragonball.ui.gameplay.hud.PlayerSkillHUD;
import dragonball.game.monster.HieuUngDanh;
import dragonball.game.map.HitboxDat;
import dragonball.ui.gameplay.hud.GameplayHUD;
import dragonball.game.monster.Monster;
import dragonball.game.monster.MonsterRenderer;
import dragonball.api.user.UserResponse;
import dragonball.realtime.client.RealtimeClient;
import dragonball.ui.menu.MainMenuScreen;
import dragonball.ui.login.SplashScreen;

import com.badlogic.gdx.Gdx;
import com.badlogic.gdx.Screen;
import com.badlogic.gdx.graphics.GL20;
import com.badlogic.gdx.graphics.Texture;
import com.badlogic.gdx.graphics.g2d.SpriteBatch;
import com.badlogic.gdx.graphics.glutils.ShapeRenderer;
import dragonball.session.PlayerData;
import dragonball.session.SessionManager;
import dragonball.app.Main;
import dragonball.app.PlayerAction;
import dragonball.app.MapTransitionInfo;
import dragonball.game.player.MultiplayerRenderer;
import dragonball.game.player.PlayerCharacter;
import dragonball.game.player.PlayerConfig;
import dragonball.game.player.PlayerController;
import dragonball.realtime.client.LegacyRealtimeTransport;
import dragonball.game.map.MapCoBan;
import dragonball.game.map.MapTileChung;
import dragonball.game.map.MapWaypoint;
import dragonball.game.npc.Npc;
import dragonball.game.npc.NpcOffset;
import dragonball.game.npc.NpcTaiAnh;

import java.util.List;
import java.util.Map;

/**
 * Man hinh chung cho cac map tile J2ME (39, 40, 41, 147, 153, 182, 200).
 *
 * Truoc day cac map nay chi co class Map* + file .dat/.png nhung khong co
 * Screen nao mo duoc, nen ben ngoai ve hinh nhu "map khong vao duoc".
 * Man hinh nay tai du lieu tu mapSau neu co (duoc gui san tu man hinh truoc),
 * neu khong thi tu tao MapTileChung theo mapId.
 *
 * Loi thoai (PC): mui ten trai/phai/nhay, click-to-move, joystick (neu bat).
 * Chuyen map: bam ENTER o mep trai de quay lai map truoc (neu co mapTruoc);
 *             bam ENTER o mep phai de sang map tiep theo trong danh sach.
 *             Tap vao vung cong tren mat dat o mep map lam dieu tuong tu.
 */
public class MapTileScreen implements Screen {
    private final Main game;
    private final int mapId;
    private final String tenMap;
    private PlayerCharacter nhanVat;
    private GameplayHUD hud;
    private CameraManager camManager;
    private MapCoBan map;
    private MapCoBan mapTruoc;
    private float rongMap;
    private float caoMap;
    private float thoiGianTichLuy = 0f;
    private SpriteBatch batch;
    private ShapeRenderer shapeRenderer;

    // Nen xa (sky + nui) theo chu de map, dung texture co san cua game.
    private Texture nenSky, nenNuixa, nenNui, nenNuicay, nenNuithap;
    private Texture nenVachNuiAru, nenVachNuiAruSau;

    // Trang tri dat truoc terrain: cay coi, cay co, nha cua... theo chu de.
    // Moi trang tri: anh + toa do x (px the gioi) + ty le. Y duoc tinh tu
    // mat dat tai cot do (yMatDatTaiCot) nen trang tri luon dung tren dat.
    private static final class TrangTri {
        final Texture anh;
        final float x;
        final float tyLe;
        TrangTri(Texture anh, float x, float tyLe) {
            this.anh = anh;
            this.x = x;
            this.tyLe = tyLe;
        }
    }
    private final java.util.List<TrangTri> danhSachTrangTri = new java.util.ArrayList<>();

    private List<Npc> danhSachNpc;
    private Map<String, NpcTaiAnh> npcTaiAnhMap;
    // Grace period sau show(): constructor dat nhanVat o x=10 (mep trai), do
    // checkQuaMap coi x<60 la mep trai, frame dau tiep theo de splash sang
    // map moi se chuyen ngay ve map truoc (xem checkQuaMap). Doi cham mep
    // tuong lai neu chi la mep-phai -> tiep-theo, mep-trai -> map truoc
    // thuc su thay doi theo huong di chuyen.
    private boolean daVaoMap = false;
    private float thoiGianChuaMap = 0f;

    public MapTileScreen(Main game, int mapId, MapTransitionInfo thongtin) {
        this.game = game;
        this.mapId = mapId;
        this.tenMap = "Map " + mapId;
        batch = new SpriteBatch();
        shapeRenderer = new ShapeRenderer();

        if (thongtin != null) {
            this.nhanVat = thongtin.nhanVat;
            this.hud = thongtin.hud;
            this.camManager = thongtin.camManager;
            this.mapTruoc = thongtin.mapTr;
            // Dat tai mep map; Y se duoc neo vao mat dat cua cot sau khi map duoc nap.
            // Vao tu map TRUOC (mapTruoc.getMapId() == mapId - 1 trong
            // chuoi 39->40->...->200): dat tai mep PHAI de nhan vat khong
            // cham mep trai (x<60) va checkQuaMap khong chuyen ngay lai.
            // Xuat phat tu Lang Aru (mapTruoc id=2, khong thuoc chuoi tile):
            // giu mep trai nhu cu.
            if (thongtin.nhanVat != null) {
                if (thongtin.goX >= 0) {
                    // Den theo waypoint DB: spawn dung (goX, goY) cua waypoint.
                    thongtin.nhanVat.datToaDo(thongtin.goX, thongtin.goY);
                } else {
                    boolean tuMapTruocTrongChuoi = thongtin.mapTr != null
                        && thongtin.mapTr.getMapId() == mapId - 1;
                    if (tuMapTruocTrongChuoi) {
                        float rongMoi = mapSauRong(mapId);
                        if (rongMoi > 0) {
                            thongtin.nhanVat.datToaDo(Math.max(60f, rongMoi - 60f), 24);
                        } else {
                            thongtin.nhanVat.datToaDo(10, 24);
                        }
                    } else {
                        thongtin.nhanVat.datToaDo(10, 24);
                    }
                }
                thongtin.nhanVat.vy = 0f;
                thongtin.nhanVat.dangDungDat = true;
            }
            if (thongtin.mapSau != null) {
                this.map = thongtin.mapSau;
                napNpcTuMapDaCo();
            } else {
                this.map = taoMapTuId(mapId);
                this.map.khoiTao(new Runnable() {
                    @Override
                    public void run() {
                        napNpcTuMapDaCo();
                    }
                });
                taiWaypoints();
                napQuaOffline();
            }
        } else {
            // Vao truc tiep tu MainMenuScreen (login lai, mapHienTai la map tile).
            this.hud = new GameplayHUD(new com.badlogic.gdx.graphics.g2d.GlyphLayout());
            this.camManager = new CameraManager();
            dragonball.api.user.UserResponse user = SessionManager.getUserResponse();
            PlayerConfig config = Doi_avt_ao_quan(user.hanhTinh, user.nhanVat + "_base", "set_base", "set_base");
            PlayerCharacter nv = new PlayerCharacter(
                user.x, user.y,
                config.dau_dung, config.dau_chay,
                config.than_dung, config.than_nhay, config.than_roi, config.than_chay,
                config.chan_dung, config.chan_nhay, config.chan_roi, config.chan_chay,
                config.than_bay, config.chan_bay,
                config.chan_gong, config.than_thu,
                config.lechMap,
                config.avt,
                null, null, null, null, null, null, null, null,
                1,
                user.hanhTinh, user.nhanVat
            );
            nv.setTen(user.gameName);
            this.nhanVat = nv;
            hud.setPlayerCharacter(nhanVat);
            hud.setCamera(camManager);
            nhanVat.setHUD(hud);
            hud.setSkillIcons(loadSkillIcons("xayda"));
            int[] capSkill = new int[9];
            for (int i = 0; i < 9; i++) capSkill[i] = nhanVat.getCapSkill(i + 1);
            String[] tenSkill = new String[9];
            for (int i = 0; i < 9; i++) tenSkill[i] = nhanVat.getTenSkill(i + 1, "xayda");
            String[][] motaSkill = new String[9][];
            for (int i = 0; i < 9; i++) motaSkill[i] = nhanVat.getMotaSkill(i + 1, "xayda");
            PlayerData duLieu = new PlayerData(
                nhanVat.getTen(), nhanVat.getSucManh(), nhanVat.getTheLuc(),
                nhanVat.getHpHienTai(), nhanVat.getHpToiDa(), nhanVat.getHpGoc(),
                nhanVat.getKiHienTai(), nhanVat.getKiToiDa(), nhanVat.getKiGoc(),
                nhanVat.getSucDanhGoc(), nhanVat.getGiapGoc(),
                nhanVat.getSucDanhPlayerCharacter(), nhanVat.getGiapPlayerCharacter(),
                nhanVat.getChiMangGoc(), nhanVat.getChiMangPlayerCharacter(),
                nhanVat.getSatThuongChiMang(), nhanVat.getTiemNangPlayerCharacter(),
                nhanVat.getDiemSoiDongPlayerCharacter(), nhanVat.getSoDauThan(),
                nhanVat.getVang(), nhanVat.getNgoc(), nhanVat.getCapBac(),
                capSkill, tenSkill, motaSkill, nhanVat.getCapcaydau(),
                nhanVat.getGiamSatThuongPlayerCharacter()
            );
            hud.setPlayerData(duLieu);
            this.map = taoMapTuId(mapId);
            this.map.khoiTao(new Runnable() {
                @Override
                public void run() {
                    napNpcTuMapDaCo();
                }
            });
            taiWaypoints();
            napQuaOffline();
        }
        this.rongMap = map.getChieuRongMap();
        this.caoMap = map.getChieuCaoMap();
        this.hud.mapHienTai = map;
        datNhanVatTrenMatDat(thongtin != null);
        napNenXa();
    }

    private void datNhanVatTrenMatDat(boolean batBuoc) {
        if (nhanVat == null) return;
        MapTileChung tileMap = layTileMap();
        if (tileMap == null) return;
        int cot = (int) ((nhanVat.getX() + nhanVat.getRong() / 2f)
            / MapTileChung.KICH_THUOC_O);
        float yMatDat = tileMap.yMatDatTaiCot(cot);
        if (yMatDat < 0f) return;

        if (batBuoc || nhanVat.getY() <= yMatDat + 5f) {
            nhanVat.datToaDo(nhanVat.getX(), yMatDat);
            nhanVat.vy = 0f;
            nhanVat.dangDungDat = true;
        }
    }

    private MapTileChung layTileMap() {
        return map instanceof MapTileChung ? (MapTileChung) map : null;
    }

    /** Dot E: nap qua offline (map_mob_spawns) cho map co tile offline. */
    private void napQuaOffline() {
        if (dragonball.game.map.MapLifecycle.coDuLieuOffline(mapId)) {
            dragonball.game.monster.MonsterManager.napOfflineTheoMap(mapId);
        }
    }

    /** Nap waypoint offline (map_waypoints) de checkQuaMap di theo DB. */
    private void taiWaypoints() {
        if (map instanceof MapCoBan) {
            map.taiWaypoints(new Runnable() {
                @Override
                public void run() {
                    // Waypoint da nap xong; checkQuaMap dung ngay.
                }
            });
        }
    }

    private void napNpcTuMapDaCo() {
        if (map == null || nhanVat == null) return;
        this.danhSachNpc = map.LayDanhSachNpc();
        this.npcTaiAnhMap = map.getNpcTaiAnhMap();
        if (danhSachNpc == null) return;
        for (Npc npc : danhSachNpc) {
            npc.setNpcTaiAnh(npcTaiAnhMap.get(npc.getTen()));
            npc.setNpcOffset(map.getNpcOffset(npc.getTen()));
            npc.setPlayerCharacter(nhanVat);
        }
    }

    private String layFolderNenXa() {
        switch (mapId) {
            case 41:
            case 182:
                return "xayda";
            case 200:
                return "namek";
            default:
                return "traidat";
        }
    }

    /**
     * Nap bo nen xa theo chu de cua map tu cac asset san co trong game.
     * Nap loi thi bo qua (render van chay, chi khong co nen).
     */
    private void napNenXa() {
        String folder = layFolderNenXa();
        try {
            nenSky = new Texture("hud/giaodienngoai/" + folder + "/sky_" + folder + ".png");
        } catch (Exception ignored) {
        }
        try {
            nenNuixa = new Texture("hud/giaodienngoai/" + folder + "/nuixa_" + folder + ".png");
        } catch (Exception ignored) {
        }
        try {
            nenNui = new Texture("hud/giaodienngoai/" + folder + "/nui_" + folder + ".png");
        } catch (Exception ignored) {
        }
        try {
            nenNuicay = new Texture("hud/giaodienngoai/" + folder + "/nuicay_" + folder + ".png");
        } catch (Exception ignored) {
        }
        try {
            nenNuithap = new Texture("hud/giaodienngoai/" + folder + "/nuithap_" + folder + ".png");
        } catch (Exception ignored) {
        }
        if (mapId == 39) {
            nenVachNuiAru = new Texture("map/traidat/vach_nui_aru/mapvachnuiaru.png");
            nenVachNuiAruSau = new Texture("map/traidat/vach_nui_aru/mapvachnuiarusau.png");
        }
    }

    /**
    /**
     * Ve nen xa TRUOC tile, neo theo TRANH viewport nhu AnPhong-App
     * (Background.gd): moi layer chi parallax theo X (camX * factor,
     * lay theo modulo de lap lien tuc), khong keo theo Y. Truoc day
     * cac layer gan vao toa do the gioi co dinh (y=310/280/200/130
     * + camOffsetY*parallax) nen sky de lai 150px mau clear o tran
     * man hinh va stack nen nam giua map thay vi phia sau cac o
     * trong suot (tile 0).
     *
     * Layer dung asset traidat cua game hien tai (khong dung anh
     * AnPhong), ve o kich thuoc CHUAN cua LangAruScreen
     * (255x150, 510x170, 340x190, 340x190). nuixa KHONG ve: file
     * nuixa_traidat.png cung mau tran nhu sky, ve cung vi tri thi
     * chi thay nuixa va khong them thong tin gi.
     */
    private void veNenXa() {
        if (nenSky == null) return;
        if (mapId == 39) {
            veNenXaTheoLangAru();
            return;
        }
        float camX = camManager.camera.position.x;
        float camY = camManager.camera.position.y;
        float viewLeft = camX - CameraManager.VIRTUAL_WIDTH / 2f;
        float viewBottom = camY - CameraManager.VIRTUAL_HEIGHT / 2f;
        float viewTop = camY + CameraManager.VIRTUAL_HEIGHT / 2f;
        // Lot nen phia sau viewport (AnPhong-App Background.gd: flat gradient
        // chi khac la game co san set traidat nen lot mau troi xanh truoc).
        batch.end();
        shapeRenderer.setProjectionMatrix(camManager.camera.combined);
        if (mapId == 41 || mapId == 182) {
            shapeRenderer.setColor(0.91f, 0.86f, 0.65f, 1f);
        } else if (mapId == 200) {
            shapeRenderer.setColor(0.08f, 0.74f, 0.63f, 1f);
        } else if (mapId == 39) {
            shapeRenderer.setColor(192f / 255f, 176f / 255f, 112f / 255f, 1f);
        } else {
            shapeRenderer.setColor(0.53f, 0.81f, 0.98f, 1f);
        }
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);
        shapeRenderer.rect(viewLeft, viewBottom, CameraManager.VIRTUAL_WIDTH, CameraManager.VIRTUAL_HEIGHT);
        shapeRenderer.end();
        batch.begin();
        // Cac layer lap ngang tu tran viewport xuong, chi parallax theo X
        // (nhu AnPhong-App: SCROLL sky 0.08, far 0.16, mid 0.30, near 0.50
        // trong _apply; day la anh traidat cua game, chi map factor lai).
        // Sky (255x150) o tran man hinh: y = viewTop - 150. sky_traidat.png
        // la dai phang 258x120, ve 1 lan chi cao 150px nen phai ve 2 lan
        // de phu het khoang tu viewTop xuong viewBottom+460 (chan nui).
        // Lan 1: y = viewTop - 150, lan 2: y = viewTop - 300.
        if (mapId != 41 && mapId != 182) {
            veNenLayer(nenSky, viewTop - 150f, 255, 150, 0.08f, viewLeft, camX);
        }
        // Nui (510x170): dinh o viewBottom+460, gap sky o viewTop-150.
        veNenLayer(nenNui, viewBottom + 320f, 510, 170, 0.16f, viewLeft, camX);
        // Nuicay (340x190): dinh o viewBottom+390, che nui 100px.
        veNenLayer(nenNuicay, viewBottom + 200f, 340, 190, 0.30f, viewLeft, camX);
        // Nuithap (340x190): dinh o viewBottom+320, che nuicay 120px.
        if (mapId != 39) {
            veNenLayer(nenNuithap, viewBottom + 130f, 340, 190, 0.50f, viewLeft, camX);
        }
        // Day xanh duoi nuithap den duoi viewport (tuong duong rect cua
        // LangAruScreen, nhung neo theo viewport thay vi toa do the gioi).
        batch.end();
        shapeRenderer.setProjectionMatrix(camManager.camera.combined);
        if (mapId == 39) {
            shapeRenderer.setColor(192f / 255f, 176f / 255f, 112f / 255f, 1f);
        } else {
            shapeRenderer.setColor(23f / 255f, 94f / 255f, 28f / 255f, 1f);
        }
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);
        shapeRenderer.rect(viewLeft, viewBottom, CameraManager.VIRTUAL_WIDTH, 130f);
        shapeRenderer.end();
        batch.begin();
    }

    private void veNenXaTheoLangAru() {
        float camOffsetX = camManager.getOffsetX();
        float camOffsetY = camManager.getOffsetY();
        batch.end();
        shapeRenderer.setProjectionMatrix(camManager.camera.combined);
        shapeRenderer.setColor(25f / 255f, 176f / 255f, 248f / 255f, 1f);
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);
        shapeRenderer.rect(0, 300 + camOffsetY, 2542, 800);
        shapeRenderer.end();
        batch.begin();

        for (int i = 0; i < 10; i++) {
            float skyY = 310 + camOffsetY * 0.95f;
            batch.draw(nenSky, i * 255 + camOffsetX * 0.95f, skyY, 255, 150);
            batch.draw(nenNuixa, i * 255 + camOffsetX * 0.95f, skyY, 255, 150);
        }
        for (int i = 0; i < 9; i++) {
            float nuiY = 280 + camOffsetY * 0.85f;
            batch.draw(nenNui, i * 510 + camOffsetX * 0.9f, nuiY, 510, 170);
        }
        for (int i = 0; i < 10; i++) {
            float nuicayY = 200 + camOffsetY * 0.75f;
            batch.draw(nenNuicay, i * 340 + camOffsetX * 0.8f, nuicayY, 340, 190);
        }

        batch.end();
        float nuiY = 200 + camOffsetY * 0.75f;
        shapeRenderer.setProjectionMatrix(camManager.camera.combined);
        shapeRenderer.setColor(22f / 255f, 118f / 255f, 21f / 255f, 1f);
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);
        shapeRenderer.rect(0, nuiY - 100, 2542, 100);
        shapeRenderer.end();
        batch.begin();
        for (int i = 0; i < 10; i++) {
            float nuithapY = 130 + camOffsetY * 0.5f;
            batch.draw(nenNuithap, i * 340 + camOffsetX * 0.65f, nuithapY, 340, 190);
        }
        batch.end();

        float nuiTY = 130 + camOffsetY * 0.5f;
        shapeRenderer.setProjectionMatrix(camManager.camera.combined);
        shapeRenderer.setColor(23f / 255f, 94f / 255f, 28f / 255f, 1f);
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);
        shapeRenderer.rect(0, nuiTY - 500, 2542, 500);
        shapeRenderer.end();
        batch.begin();
    }

    /**
     * Ve 1 layer nen lap ngang theo chieu rong viewport. off lay theo
     * modulo de layer di chuyen lien tuc theo camera.x ma khong phai
     * ve tu i=0 nhu truoc day (i*width + camOffsetX*parallax de ho
     * tran/ra khoang trong khi camera di chuyen xa).
     */
    private void veNenLayer(Texture tex, float y, int w, int h, float factor, float viewLeft, float camX) {
        if (tex == null) return;
        float off = ((camX * factor) % w + w) % w;
        for (float x = viewLeft - off; x < viewLeft + CameraManager.VIRTUAL_WIDTH; x += w) {
            batch.draw(tex, x, y, w, h);
        }
    }

    /**
     * Nap trang tri theo chu de map, dung asset san co (traidat/xayda/namek).
     * - Tham co (cayco) lap lien tuc tren mat dat nhu NhaGohanScreen.
     * - Cay/nha lon rai deu theo buoc x, y lay tu mat dat that cua map
     *   (yMatDatTaiCot) nen trang tri di theo dia hinh; cot co nuoc thi bo.
     * Trang tri chi la hinh anh, khong tao hitbox.
     */
    private void napTrangTri() {
        String folder = layFolderNenXa();
        // Tham co: (file, ty le, buoc x px) — lap tren toan bo chieu rong map.
        String[][] thamCo;
        // Cay/nha lon: (file, buoc x, ty le) — rai deu, khong lap mot choi.
        String[][] vatLon;
        if (mapId == 39) {
            thamCo = new String[0][];
            vatLon = new String[0][];
        } else if ("xayda".equals(folder)) {
            thamCo = new String[][]{
                {"map/xayda/chung/cayco/cayco1_xayda.png", "0.5", "60"},
            };
            vatLon = new String[][]{
                {"map/xayda/chung/caycoi/caycoi1_xayda.png", "300", "0.55"},
                {"map/xayda/chung/caycoi/caycoi2_xayda.png", "520", "0.8"},
                {"map/xayda/chung/nhacua/nhacua1_xayda.png", "900", "0.9"},
                {"map/xayda/chung/trangtri/caydau1.png", "1400", "0.7"},
                {"map/xayda/chung/caycoi/caycoi1_xayda.png", "1800", "0.6"},
                {"map/xayda/chung/caycoi/caycoi2_xayda.png", "2200", "0.85"},
            };
        } else if ("namek".equals(folder)) {
            thamCo = new String[][]{
                {"map/namek/371.png", "0.35", "90"},
            };
            vatLon = new String[][]{
                {"map/namek/372.png", "560", "0.65"},
                {"map/namek/373.png", "880", "0.7"},
                {"map/namek/374.png", "1300", "0.75"},
                {"map/namek/375.png", "1700", "0.8"},
                {"map/namek/376.png", "2100", "0.85"},
                {"map/namek/377.png", "2300", "0.9"},
            };
        } else {
            thamCo = new String[][]{
                {"map/traidat/chung/cayco/cayco3_traidat.png", "0.5", "75"},
                {"map/traidat/chung/cayco/cayco5_traidat.png", "0.45", "50"},
            };
            vatLon = new String[][]{
                {"map/traidat/chung/caycoi/caycoi1_traidat.png", "260", "0.55"},
                {"map/traidat/chung/caycoi/caycoi2_traidat.png", "520", "0.7"},
                {"map/traidat/chung/nhacua/nhacua1_earth.png", "860", "0.85"},
                {"map/traidat/chung/trangtri/caydau4.png", "1250", "0.7"},
                {"map/traidat/chung/caycoi/caycoi1_traidat.png", "1600", "0.6"},
                {"map/traidat/chung/caycoi/caycoi2_traidat.png", "1950", "0.75"},
                {"map/traidat/chung/trangtri/caydau1.png", "2300", "0.65"},
            };
        }
        // Tham co lap tren toan bo chieu rong map.
        for (String[] tc : thamCo) {
            try {
                Texture anh = new Texture(tc[0]);
                float tyLe = Float.parseFloat(tc[1]);
                float buoc = Float.parseFloat(tc[2]);
                for (float x = 0; x < rongMap; x += buoc) {
                    danhSachTrangTri.add(new TrangTri(anh, x, tyLe));
                }
            } catch (Exception e) {
                Gdx.app.error("MapTileScreen", "Khong nap duoc tham co " + tc[0], e);
            }
        }
        for (String[] tt : vatLon) {
            try {
                Texture anh = new Texture(tt[0]);
                danhSachTrangTri.add(new TrangTri(anh, Float.parseFloat(tt[1]), Float.parseFloat(tt[2])));
            } catch (Exception e) {
                Gdx.app.error("MapTileScreen", "Khong nap duoc trang tri " + tt[0], e);
            }
        }
    }

    /**
     * Ve trang tri: moi vat neo day vao mat dat cua cot chua x cua no.
     * Ve TRUOC terrain de than dat che chan than duoi cua cay/nha,
     * tao cam giac moc vao dat thay vi bay tren khong. Cot co nuoc
     * thi bo qua de khong trong cay giua ho.
     */
    private void veTrangTri() {
        MapTileChung tileMap = layTileMap();
        if (tileMap != null) {
            for (TrangTri tt : danhSachTrangTri) {
                int cot = (int) (tt.x / MapTileChung.KICH_THUOC_O);
                if (tileMap.coNuocTaiCot(cot)) continue;
                float yDat = tileMap.yMatDatTaiCot(cot);
                if (yDat < 0) continue; // cot khong co dat, bo qua
                float w = tt.anh.getWidth() * tt.tyLe;
                float h = tt.anh.getHeight() * tt.tyLe;
                batch.draw(tt.anh, tt.x - w / 2f, yDat, w, h);
            }
        }
    }

    private void giaiPhongTrangTri() {
        // Tham co dung chung 1 Texture cho nhieu vi tri — chi dispose 1 lan
        // (dispose lap lai cung 1 Texture se xoa nham handle GL da cap lai).
        java.util.Set<Texture> daDispose = new java.util.HashSet<>();
        for (TrangTri tt : danhSachTrangTri) {
            if (daDispose.add(tt.anh)) tt.anh.dispose();
        }
        danhSachTrangTri.clear();
    }

    private static MapCoBan taoMapTuId(int mapId) {
        // Moi map id dung MapTileChung: renderer offline theo tileId,
        // strip fallback cho 39/40/41/153/182/200.
        return new MapTileChung(mapId);
    }

    /**
     * Chieu rong map tile theo byte 0 cua file .dat (so cot * 24).
     * Doc nhanh de dat nhan vat o mep phai khi vao tu map truoc trong
     * chuoi; loi doc thi tra -1 (dat mep trai nhu cu).
     */
    private static float mapSauRong(int mapId) {
        try {
            com.badlogic.gdx.files.FileHandle h =
                com.badlogic.gdx.Gdx.files.internal("map/j2me/map" + mapId + ".dat");
            byte[] b = h.readBytes();
            if (b.length >= 2) return (b[0] & 0xFF) * 24f;
        } catch (Exception ignored) {
        }
        return -1f;
    }

    @Override
    public void show() {
        Gdx.input.setInputProcessor(new PlayerAction(nhanVat, hud, camManager));
        nhanVat.setDanhSachDat(map.LayDanhSachDat());
        nhanVat.setGioiHanToaDo(rongMap, caoMap, 5, 0);
        // Dot C: map offline co item_bg -> MapTileChung.ve() da ve trang
        // tri that (item_bg_temp). Hardcode chi fallback khi khong co du
        // lieu item_bg (map strip 39/40/41/153/182/200).
        MapTileChung tileMap = layTileMap();
        if (tileMap == null || !tileMap.coDuLieuItemBg()) {
            if (danhSachTrangTri.isEmpty()) napTrangTri();
        }
        daVaoMap = false;
        thoiGianChuaMap = 0f;
    }

    @Override
    public void render(float delta) {
        thoiGianChuaMap += delta;
        // Mau troi du phong khi sky chua phu day khung (camera o cao /
        // nen chua nap). Xanh troi nhat, khong phai den nua.
        Gdx.gl.glClearColor(0.53f, 0.81f, 0.98f, 1);
        Gdx.gl.glClear(GL20.GL_COLOR_BUFFER_BIT);
        thoiGianTichLuy += delta * 15f;
        if (thoiGianTichLuy > 1_000_000f) thoiGianTichLuy = 0f;

        camManager.updateMainCamera(nhanVat.getX(), nhanVat.getY(), rongMap, caoMap, 0, 38);
        nhanVat.capNhat();

        camManager.viewport.apply();
        batch.setProjectionMatrix(camManager.camera.combined);
        batch.begin();
        veNenXa();
        if (nenVachNuiAru != null) {
            batch.draw(nenVachNuiAru, -96f, -38f,
                nenVachNuiAru.getWidth() / 2f, nenVachNuiAru.getHeight() / 2f);
        }
        veTrangTri();
        MapTileChung tileMap = layTileMap();
        // Map 39's terrain is already composed into its background artwork.
        if (tileMap != null && mapId != 39) tileMap.ve(batch);
        batch.end();

        if (mapId != 39) veKhungQuaMap();

        batch.begin();
        if (danhSachNpc != null) {
            for (int i = 0; i < danhSachNpc.size(); i++) {
                danhSachNpc.get(i).checkClick(nhanVat.x_check_npc, nhanVat.y_check_npc);
                danhSachNpc.get(i).ve(batch, thoiGianTichLuy);
            }
            map.capNhatNpc();
        }
        MultiplayerRenderer.render(batch, thoiGianTichLuy, hud);
        // Dot E: qua moi map, qua offline neo vao mat dat theo tile grid
        // (Monster.ve tu kiem tra yMatDatTaiCot >= 0 truoc khi neo).
        dragonball.game.monster.MonsterRenderer.render(batch, hud.font, thoiGianTichLuy,
            tileMap);
        nhanVat.ve(batch, thoiGianTichLuy);
        dragonball.game.monster.HieuUngDanh.ve(batch);
        nhanVat.veDiemCanDen(batch);
        if (nenVachNuiAruSau != null) {
            batch.draw(nenVachNuiAruSau, -96f, -38f,
                nenVachNuiAruSau.getWidth() / 2f, nenVachNuiAruSau.getHeight() / 2f);
        }
        batch.end();
        if (mapId == 39) veKhungQuaMap();

        camManager.uiViewport.apply();
        batch.setProjectionMatrix(camManager.uiCamera.combined);
        batch.begin();
        hud.update(delta);
        hud.render(batch);
        batch.end();

        checkQuaMap(delta);
    }

    private void veKhungQuaMap() {
        MapTileChung tileMap = layTileMap();
        if (tileMap == null) return;
        Gdx.gl.glEnable(GL20.GL_BLEND);
        Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA);
        shapeRenderer.setProjectionMatrix(camManager.camera.combined);
        // Marker cong: KHONG ve theo rect DB (he tren-trai, chenh 120px
        // so voi he client). Thay vao do ve "cong" gan mat dat:
        // - Map 1: waypoint o mep trai (minX=0) va mep phai (maxX=1248).
        //   Cong nam o 2 mep map, day cong = yMatDatTaiCot cua cot dau
        //   tien cua cot 1..8 (360px), khong phai tileTop o hang 0 cua
        //   cot 0 (576px) hay rect DB (32px).
        // - Nhung waypoint giua map (minX=600, 1149) thi ve khung 72x24
        //   gan mat dat cua cot giua rect.
        // Ve 1 lan duy nhat theo goMap de khong trung "Rung Karin".
        java.util.Set<Integer> daVe = new java.util.HashSet<>();
        for (MapWaypoint wp : map.getDanhSachWaypoint()) {
            if (!daVe.add(wp.goMap)) continue;
            int cot = (int) ((wp.minX + wp.maxX) / 2f / MapTileChung.KICH_THUOC_O);
            float surface = tileMap.yMatDatTaiCot(cot);
            if (surface < 0f) surface = 24f;
            float cx = wp.minX + (wp.maxX - wp.minX) / 2f;
            float w = Math.max(48f, wp.maxX - wp.minX);
            shapeRenderer.setColor(0.1f, 0.5f, 1f, 0.45f);
            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);
            shapeRenderer.rect(cx - w / 2f, surface - 24f, w, 24f);
            shapeRenderer.end();
            shapeRenderer.setColor(1f, 0.85f, 0.2f, 0.9f);
            shapeRenderer.begin(ShapeRenderer.ShapeType.Line);
            shapeRenderer.rect(cx - w / 2f, surface - 24f, w, 24f);
            shapeRenderer.end();
        }
        Gdx.gl.glDisable(GL20.GL_BLEND);
        // Ten cong: ve o tren surface, cach 30px, de khong bi chon.
        batch.begin();
        java.util.Set<Integer> daVeTen = new java.util.HashSet<>();
        for (MapWaypoint wp : map.getDanhSachWaypoint()) {
            if (!daVeTen.add(wp.goMap)) continue;
            int cot = (int) ((wp.minX + wp.maxX) / 2f / MapTileChung.KICH_THUOC_O);
            float surface = tileMap.yMatDatTaiCot(cot);
            if (surface < 0f) surface = 24f;
            String label = wp.name != null && !wp.name.isEmpty()
                ? wp.name : ("Map " + wp.goMap);
            if (hud != null && hud.font != null) {
                hud.font.setColor(1f, 0.9f, 0.3f, 1f);
                hud.font.draw(batch, label, wp.minX + 4f, surface + 30f);
                hud.font.setColor(1f, 1f, 1f, 1f);
            }
        }
        batch.end();
    }

    private float yMatDatChoCong(MapTileChung tileMap, float x, float width) {
        int cot = (int) ((x + width / 2f) / MapTileChung.KICH_THUOC_O);
        float yMatDat = tileMap.yMatDatTaiCot(cot);
        return yMatDat >= 0f ? Math.max(0f, yMatDat - 40f) : 24f;
    }

    private void checkQuaMap(float delta) {
        // Vua vao map: constructor dat nhanVat o mep trai (x=10) hoac mep
        // phai (x=rongMap-60) de khong roi xuong y=0, trong khi nguong
        // mep-trai la x<60 / mep-phai la x>rongMap-60 -> frame dau tiep theo
        // sau splash se coi nhu cham mep va chuyen ngay ve map truoc/tiep
        // theo. Doi nhan vat di ra khoi vung mep (x>=60 va x<=rongMap-60)
        // hoac 1.5 giay truoc khi cho phep chuyen map theo mep.
        if (!daVaoMap) {
            if ((nhanVat.getX() >= 60f && nhanVat.getX() <= rongMap - 60f)
                    || thoiGianChuaMap > 1.5f) {
                daVaoMap = true;
            } else {
                return;
            }
        }
        // Cham mep map la chuyen ngay (gioi han setGioiHanToaDo(..., 5, 0) da
        // dung nhan vat o x=5 / x=rongMap-rong, nen nguong <60 / >rongMap-60
        // bat duoc muc do "cham mep"). ENTER va tap vao khung cong giu lai
        // de chuyen duoc khi con nam trong vung cong (x < 240 / x > rongMap-240)
        // ma chua cham den mep.
        boolean bamEnter = Gdx.input.isKeyJustPressed(com.badlogic.gdx.Input.Keys.ENTER);
        com.badlogic.gdx.math.Vector2 diem = null;
        if (Gdx.input.justTouched()) {
            diem = camManager.viewport.unproject(new com.badlogic.gdx.math.Vector2(Gdx.input.getX(), Gdx.input.getY()));
        }
        MapTileChung tileMap = layTileMap();
        float yCongTrai = tileMap == null ? 24f : yMatDatChoCong(tileMap, 10, 230);
        float yCongPhai = tileMap == null ? 24f : yMatDatChoCong(tileMap, rongMap - 240, 230);
        boolean tapCongTrai = diem != null && diem.x >= 10 && diem.x <= 240
            && diem.y >= yCongTrai && diem.y <= yCongTrai + 40;
        boolean tapCongPhai = diem != null && diem.x >= rongMap - 240 && diem.x <= rongMap - 10
            && diem.y >= yCongPhai && diem.y <= yCongPhai + 40;
        MapWaypoint wp = map.waypointDienRa(nhanVat.getX() + nhanVat.getRong() / 2f, nhanVat.getY());
        if (wp != null) {
            // Waypoint cua map nay chi vao duoc khi map den co MapTileChung
            // (moi mapId deu co). isOffline da loc truoc trong waypointDienRa.
            if (wp.goMap == 2) {
                // Làng Aru (id 2) render qua MapTileChung nhu cac map khac.
                MapTransitionInfo info = new MapTransitionInfo(
                    hud.getPlayerData(), nhanVat, tenMap, hud, camManager, map, null,
                    wp.goX, wp.goY);
                RealtimeClient.guiSetMap(tenMap, "Làng Aru", nhanVat);
                game.setScreen(new dragonball.ui.login.SplashScreen(game, new MapTileScreen(game, 2, info)));
                return;
            }
            MapTransitionInfo info = new MapTransitionInfo(
                hud.getPlayerData(), nhanVat, tenMap, hud, camManager, map, null,
                wp.goX, wp.goY);
            RealtimeClient.guiSetMap(tenMap, "Map " + wp.goMap, nhanVat);
            game.setScreen(new dragonball.ui.login.SplashScreen(game, new MapTileScreen(game, wp.goMap, info)));
            return;
        }

        // Quay lai mapTruoc o mep trai khi khong co waypoint nao khop
        // (39/40/41 chi co waypoint isOffline -> da loc; mapTruoc==2 la
        // LangAru, MapTileScreen khong render duoc, mo lai LangAruScreen).
        if (mapTruoc != null && (nhanVat.getX() < 60
                || (nhanVat.getX() < 240 && (bamEnter || tapCongTrai)))) {
            if (mapTruoc.getMapId() == 2) {
                // Làng Aru (id 2) render qua MapTileChung nhu cac map khac.
                MapTransitionInfo info = new MapTransitionInfo(
                    hud.getPlayerData(), nhanVat, "vachnuiaru", hud, camManager, map, mapTruoc);
                RealtimeClient.guiSetMap(tenMap, "Làng Aru", nhanVat);
                game.setScreen(new dragonball.ui.login.SplashScreen(game, new MapTileScreen(game, 2, info)));
                return;
            }
            MapTransitionInfo info = new MapTransitionInfo(
                hud.getPlayerData(), nhanVat, tenMap, hud, camManager, map, mapTruoc);
            game.setScreen(new dragonball.ui.login.SplashScreen(game, new MapTileScreen(game, mapTruoc.getMapId(), info)));
            return;
        }

        // Fallback khi DB chua co waypoint (39/40/41 chua co trong
        // map_waypoints nen khong dung cho chuoi nay): chi mep phai cua
        // 39->40, 40->41. Chuoi cu 41->147->153->182->200 da xoa.
        int tiepTheo = mapTiepTheo(mapId);
        if (tiepTheo > 0 && (nhanVat.getX() > rongMap - 60
                || (nhanVat.getX() > rongMap - 240 && (bamEnter || tapCongPhai)))) {
            MapTransitionInfo info = new MapTransitionInfo(
                hud.getPlayerData(), nhanVat, tenMap, hud, camManager, map, null);
            RealtimeClient.guiSetMap(tenMap, "Map " + tiepTheo, nhanVat);
            game.setScreen(new dragonball.ui.login.SplashScreen(game, new MapTileScreen(game, tiepTheo, info)));
        }
    }

    /** Fallback mep-phai khi DB chua co waypoint: chi 39->40 va 40->41. */
    private static int mapTiepTheo(int id) {
        switch (id) {
            case 39:  return 40;
            case 40:  return 41;
            default:  return -1;
        }
    }

    private PlayerConfig Doi_avt_ao_quan(String HanhTinh, String TenAvatar, String ao, String quan) {
        return PlayerController.xuly_id("avatar_" + HanhTinh + "+" + TenAvatar + "+" + ao + "+" + quan);
    }

    private dragonball.ui.gameplay.hud.PlayerSkillHUD[] loadSkillIcons(String hanhTinh) {
        dragonball.ui.gameplay.hud.PlayerSkillHUD[] skillIcons = new dragonball.ui.gameplay.hud.PlayerSkillHUD[9];
        for (int i = 0; i < 9; i++) {
            String path = "kynang/iconkynang/" + hanhTinh + "/skill" + (i + 1) + "_" + hanhTinh.toLowerCase() + ".png";
            skillIcons[i] = new dragonball.ui.gameplay.hud.PlayerSkillHUD(path);
        }
        return skillIcons;
    }

    @Override public void resize(int width, int height) { camManager.resize(width, height); }
    @Override public void pause() {}
    @Override public void resume() {}
    @Override public void hide() {}
    @Override public void dispose() {
        batch.dispose();
        shapeRenderer.dispose();
        if (nenSky != null) nenSky.dispose();
        if (nenNuixa != null) nenNuixa.dispose();
        if (nenNui != null) nenNui.dispose();
        if (nenNuicay != null) nenNuicay.dispose();
        if (nenNuithap != null) nenNuithap.dispose();
        if (nenVachNuiAru != null) nenVachNuiAru.dispose();
        if (nenVachNuiAruSau != null) nenVachNuiAruSau.dispose();
        giaiPhongTrangTri();
    }
}
