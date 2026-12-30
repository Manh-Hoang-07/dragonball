package com.dang.dragonboy.giao_dien_trong;

import com.badlogic.gdx.Gdx;
import com.badlogic.gdx.Screen;
import com.badlogic.gdx.graphics.GL20;
import com.badlogic.gdx.graphics.g2d.SpriteBatch;
import com.badlogic.gdx.graphics.glutils.ShapeRenderer;
import com.dang.dragonboy.du_lieu.DuLieuNguoiChoi;
import com.dang.dragonboy.du_lieu.State_Management;
import com.dang.dragonboy.he_thong.Main;
import com.dang.dragonboy.he_thong.ThaoTac;
import com.dang.dragonboy.he_thong.ThongTinChuyenMap;
import com.dang.dragonboy.hien_thi.QuanLyCamera;
import com.dang.dragonboy.hien_thi.VeHUD;
import com.dang.dragonboy.nhan_vat.MultiplayerRenderer;
import com.dang.dragonboy.nhan_vat.NhanVat;
import com.dang.dragonboy.nhan_vat.NhanVatCauHinh;
import com.dang.dragonboy.nhan_vat.NhanVatXuLy;
import com.dang.dragonboy.websocket.GameSocket;
import com.dang.dragonboy.xu_ly_map.MapCoBan;
import com.dang.dragonboy.xu_ly_map.MapTileChung;
import com.dang.dragonboy.xu_ly_map.MapTileJ2me;
import com.dang.dragonboy.xu_ly_map.npc.Npc;
import com.dang.dragonboy.xu_ly_map.npc.NpcOffset;
import com.dang.dragonboy.xu_ly_map.npc.NpcTaiAnh;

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
 *             Tap vao khung "Qua map" o mep tren cung lam dieu tuong du.
 */
public class ManHinhMapTile implements Screen {
    private final Main game;
    private final int mapId;
    private final String tenMap;
    private NhanVat nhanVat;
    private VeHUD hud;
    private QuanLyCamera camManager;
    private MapCoBan map;
    private MapCoBan mapTruoc;
    private float rongMap;
    private float caoMap;
    private float thoiGianTichLuy = 0f;
    private SpriteBatch batch;
    private ShapeRenderer shapeRenderer;

    private List<Npc> danhSachNpc;
    private Map<String, NpcTaiAnh> npcTaiAnhMap;
    // Grace period sau show(): constructor dat nhanVat o x=10 (mep trai), do
    // checkQuaMap coi x<60 la mep trai, frame dau tiep theo de splash sang
    // map moi se chuyen ngay ve map truoc (xem checkQuaMap). Doi cham mep
    // tuong lai neu chi la mep-phai -> tiep-theo, mep-trai -> map truoc
    // thuc su thay doi theo huong di chuyen.
    private boolean daVaoMap = false;
    private float thoiGianChuaMap = 0f;

    public ManHinhMapTile(Main game, int mapId, ThongTinChuyenMap thongtin) {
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
            // Di vao map tile tu map khac: dat tai mep trai, tren mat dat
            // (HitboxDat y=0..24 cua hang border) de khong roi xuong y=0.
            // Vach nui Aru (tu Lang Aru): vao o x=10, y=24 (tren mat dat).
            // Vao tu map TRUOC (mapTruoc.getMapId() == mapId - 1 trong
            // chuoi 39->40->...->200): dat tai mep PHAI de nhan vat khong
            // cham mep trai (x<60) va checkQuaMap khong chuyen ngay lai.
            // Xuat phat tu Lang Aru (mapTruoc id=2, khong thuoc chuoi tile):
            // giu mep trai nhu cu.
            if (thongtin.nhanVat != null) {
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
            }
        } else {
            // Vao truc tiep tu ManHinhMenu (login lai, mapHienTai la map tile).
            this.hud = new VeHUD(new com.badlogic.gdx.graphics.g2d.GlyphLayout());
            this.camManager = new QuanLyCamera();
            com.dang.dragonboy.network.DTO.UserResponse user = State_Management.getUserResponse();
            NhanVatCauHinh config = Doi_avt_ao_quan(user.hanhTinh, user.nhanVat + "_base", "set_base", "set_base");
            NhanVat nv = new NhanVat(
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
            hud.setNhanVat(nhanVat);
            hud.setCamera(camManager);
            nhanVat.setHUD(hud);
            hud.setSkillIcons(loadSkillIcons("xayda"));
            int[] capSkill = new int[9];
            for (int i = 0; i < 9; i++) capSkill[i] = nhanVat.getCapSkill(i + 1);
            String[] tenSkill = new String[9];
            for (int i = 0; i < 9; i++) tenSkill[i] = nhanVat.getTenSkill(i + 1, "xayda");
            String[][] motaSkill = new String[9][];
            for (int i = 0; i < 9; i++) motaSkill[i] = nhanVat.getMotaSkill(i + 1, "xayda");
            DuLieuNguoiChoi duLieu = new DuLieuNguoiChoi(
                nhanVat.getTen(), nhanVat.getSucManh(), nhanVat.getTheLuc(),
                nhanVat.getHpHienTai(), nhanVat.getHpToiDa(), nhanVat.getHpGoc(),
                nhanVat.getKiHienTai(), nhanVat.getKiToiDa(), nhanVat.getKiGoc(),
                nhanVat.getSucDanhGoc(), nhanVat.getGiapGoc(),
                nhanVat.getSucDanhNhanVat(), nhanVat.getGiapNhanVat(),
                nhanVat.getChiMangGoc(), nhanVat.getChiMangNhanVat(),
                nhanVat.getSatThuongChiMang(), nhanVat.getTiemNangNhanVat(),
                nhanVat.getDiemSoiDongNhanVat(), nhanVat.getSoDauThan(),
                nhanVat.getVang(), nhanVat.getNgoc(), nhanVat.getCapBac(),
                capSkill, tenSkill, motaSkill, nhanVat.getCapcaydau(),
                nhanVat.getGiamSatThuongNhanVat()
            );
            hud.setDuLieuNguoiChoi(duLieu);
            this.map = taoMapTuId(mapId);
            this.map.khoiTao(new Runnable() {
                @Override
                public void run() {
                    napNpcTuMapDaCo();
                }
            });
        }
        this.rongMap = map.getChieuRongMap();
        this.caoMap = map.getChieuCaoMap();
        this.hud.mapHienTai = map;
    }

    private void napNpcTuMapDaCo() {
        if (map == null || nhanVat == null) return;
        this.danhSachNpc = map.LayDanhSachNpc();
        this.npcTaiAnhMap = map.getNpcTaiAnhMap();
        if (danhSachNpc == null) return;
        for (Npc npc : danhSachNpc) {
            npc.setNpcTaiAnh(npcTaiAnhMap.get(npc.getTen()));
            npc.setNpcOffset(map.getNpcOffset(npc.getTen()));
            npc.setNhanVat(nhanVat);
        }
    }

    private static MapTileChung taoMapTuId(int mapId) {
        switch (mapId) {
            case 39:  return new MapTileChung(39, "strip1.png");
            case 40:  return new MapTileChung(40, "strip5.png");
            case 41:  return new MapTileChung(41, "strip9.png");
            case 147: return new MapTileChung(147, "strip3.png");
            case 153: return new MapTileChung(153, "strip1.png");
            case 182: return new MapTileChung(182, "strip17.png");
            case 200: return new MapTileChung(200, "strip29.png");
            default:  return new MapTileChung(mapId, "strip1.png");
        }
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
        Gdx.input.setInputProcessor(new ThaoTac(nhanVat, hud, camManager));
        nhanVat.setDanhSachDat(map.LayDanhSachDat());
        nhanVat.setGioiHanToaDo(rongMap, caoMap, 5, 0);
        daVaoMap = false;
        thoiGianChuaMap = 0f;
    }

    @Override
    public void render(float delta) {
        thoiGianChuaMap += delta;
        Gdx.gl.glClearColor(0, 0, 0, 1);
        Gdx.gl.glClear(GL20.GL_COLOR_BUFFER_BIT);
        thoiGianTichLuy += delta * 15f;
        if (thoiGianTichLuy > 1_000_000f) thoiGianTichLuy = 0f;

        camManager.updateMainCamera(nhanVat.getX(), nhanVat.getY(), rongMap, caoMap, 0, 38);
        nhanVat.capNhat();

        camManager.viewport.apply();
        batch.setProjectionMatrix(camManager.camera.combined);
        batch.begin();
        if (map instanceof MapTileChung) {
            ((MapTileChung) map).getTileMap().ve(batch);
        }
        if (danhSachNpc != null) {
            for (int i = 0; i < danhSachNpc.size(); i++) {
                danhSachNpc.get(i).checkClick(nhanVat.x_check_npc, nhanVat.y_check_npc);
                danhSachNpc.get(i).ve(batch, thoiGianTichLuy);
            }
            map.capNhatNpc();
        }
        MultiplayerRenderer.render(batch, thoiGianTichLuy, hud);
        com.dang.dragonboy.quai.MonsterRenderer.render(batch, hud.font, thoiGianTichLuy);
        nhanVat.ve(batch, thoiGianTichLuy);
        com.dang.dragonboy.quai.HieuUngDanh.ve(batch);
        nhanVat.veDiemCanDen(batch);
        batch.end();

        // Khung "Qua map" o tren mép: tap de chuyen (mobile/PC dung chuot).
        veKhungQuaMap();

        camManager.uiViewport.apply();
        batch.setProjectionMatrix(camManager.uiCamera.combined);
        batch.begin();
        hud.update(delta);
        hud.render(batch);
        batch.end();

        checkQuaMap(delta);
    }

    private void veKhungQuaMap() {
        // Cổng chuyển map vẽ ở MẶT ĐẤT (y=24, hàng border) để người chơi nhìn
        // thấy khi đứng dưới đất. Trước đây vẽ ở caoMap - 60 (đầu trên của map,
        // map 39 cao 528) nên đứng dưới đất không thấy cổng và tưởng kẹt map.
        if (mapTruoc != null) {
            shapeRenderer.setProjectionMatrix(camManager.camera.combined);
            shapeRenderer.setColor(0f, 0f, 0f, 0.5f);
            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);
            shapeRenderer.rect(10, 24, 230, 40);
            shapeRenderer.end();
        }
        shapeRenderer.setProjectionMatrix(camManager.camera.combined);
        shapeRenderer.setColor(0f, 0f, 0f, 0.5f);
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);
        shapeRenderer.rect(rongMap - 240, 24, 230, 40);
        shapeRenderer.end();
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
        boolean tapCongTrai = diem != null && diem.x >= 10 && diem.x <= 240 && diem.y >= 24 && diem.y <= 64;
        boolean tapCongPhai = diem != null && diem.x >= rongMap - 240 && diem.x <= rongMap - 10 && diem.y >= 24 && diem.y <= 64;
        if (mapTruoc != null && (nhanVat.getX() < 60 || (nhanVat.getX() < 240 && (bamEnter || tapCongTrai)))) {
            // mapTruoc co the la MapLangAru (id 2) khi vao tu Vach nui Aru:
            // ManHinhMapTile khong render duoc map thuong, phai mo lai
            // ManHinhLangAru de dat lai toa do 10,175 (tren mat dat Lang Aru).
            if (mapTruoc.getMapId() == 2) {
                ThongTinChuyenMap info = new ThongTinChuyenMap(
                    hud.getDuLieuNguoiChoi(), nhanVat, "vachnuiaru", hud, camManager, map, mapTruoc);
                GameSocket.guiSetMap(tenMap, "Làng Aru", nhanVat);
                game.setScreen(new com.dang.dragonboy.giao_dien_ngoai.ManHinhSplash(game, new ManHinhLangAru(game, info)));
                return;
            }
            ThongTinChuyenMap info = new ThongTinChuyenMap(
                hud.getDuLieuNguoiChoi(), nhanVat, tenMap, hud, camManager, map, mapTruoc);
            game.setScreen(new com.dang.dragonboy.giao_dien_ngoai.ManHinhSplash(game, new ManHinhMapTile(game, mapTruoc.getMapId(), info)));
            return;
        }
        int tiepTheo = mapTiepTheo(mapId);
        if (tiepTheo > 0 && (nhanVat.getX() > rongMap - 60 || (nhanVat.getX() > rongMap - 240 && (bamEnter || tapCongPhai)))) {
            // Gui map hien tai (map) lam mapTruoc de vao map tiep theo
            // biet minh den tu map truoc trong chuoi (xem constructor).
            ThongTinChuyenMap info = new ThongTinChuyenMap(
                hud.getDuLieuNguoiChoi(), nhanVat, tenMap, hud, camManager, map, null);
            GameSocket.guiSetMap(tenMap, "Map " + tiepTheo, nhanVat);
            game.setScreen(new com.dang.dragonboy.giao_dien_ngoai.ManHinhSplash(game, new ManHinhMapTile(game, tiepTheo, info)));
        }
    }

    private static int mapTiepTheo(int id) {
        switch (id) {
            case 39:  return 40;
            case 40:  return 41;
            case 41:  return 147;
            case 147: return 153;
            case 153: return 182;
            case 182: return 200;
            default:  return -1;
        }
    }

    private NhanVatCauHinh Doi_avt_ao_quan(String HanhTinh, String TenAvatar, String ao, String quan) {
        return NhanVatXuLy.xuly_id("avatar_" + HanhTinh + "+" + TenAvatar + "+" + ao + "+" + quan);
    }

    private com.dang.dragonboy.hien_thi.SkillNhanVat[] loadSkillIcons(String hanhTinh) {
        com.dang.dragonboy.hien_thi.SkillNhanVat[] skillIcons = new com.dang.dragonboy.hien_thi.SkillNhanVat[9];
        for (int i = 0; i < 9; i++) {
            String path = "kynang/iconkynang/" + hanhTinh + "/skill" + (i + 1) + "_" + hanhTinh.toLowerCase() + ".png";
            skillIcons[i] = new com.dang.dragonboy.hien_thi.SkillNhanVat(path);
        }
        return skillIcons;
    }

    @Override public void resize(int width, int height) { camManager.resize(width, height); }
    @Override public void pause() {}
    @Override public void resume() {}
    @Override public void hide() {}
    @Override public void dispose() { batch.dispose(); shapeRenderer.dispose(); }
}
