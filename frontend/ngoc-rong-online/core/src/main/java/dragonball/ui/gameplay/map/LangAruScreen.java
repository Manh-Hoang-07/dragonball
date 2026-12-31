package dragonball.ui.gameplay.map;
import dragonball.ui.gameplay.map.DarkMap;
import dragonball.ui.gameplay.map.CameraManager;
import dragonball.ui.gameplay.map.DoiHoaCucScreen;
import dragonball.ui.gameplay.map.NhaGohanScreen;
import dragonball.ui.gameplay.map.MapTileScreen;
import dragonball.ui.gameplay.map.LangAruScreen;
import dragonball.ui.gameplay.hud.PlayerSkillHUD;
import dragonball.game.monster.HieuUngDanh;
import dragonball.game.map.HitboxDat;
import dragonball.ui.gameplay.hud.GameplayHUD;
import dragonball.ui.gameplay.popup.DragonWishHUD;
import dragonball.app.Callback;
import dragonball.game.monster.Monster;
import dragonball.game.monster.MonsterRenderer;
import dragonball.game.map.MapDoiHoaCuc;
import dragonball.realtime.client.RealtimeClient;

import com.badlogic.gdx.Screen;
import com.badlogic.gdx.Input;
import com.badlogic.gdx.Gdx;
import com.badlogic.gdx.graphics.Color;
import com.badlogic.gdx.math.Vector2;
import com.badlogic.gdx.graphics.GL20;
import com.badlogic.gdx.graphics.Texture;
import com.badlogic.gdx.graphics.g2d.BitmapFont;
import com.badlogic.gdx.graphics.g2d.GlyphLayout;
import com.badlogic.gdx.graphics.g2d.SpriteBatch;
import com.badlogic.gdx.graphics.g2d.freetype.FreeTypeFontGenerator;
import com.badlogic.gdx.graphics.glutils.ShapeRenderer;
import dragonball.session.PlayerData;
import dragonball.session.SessionManager;
import dragonball.ui.login.SplashScreen;
import dragonball.app.Main;
import dragonball.app.PlayerAction;
import dragonball.app.MapTransitionInfo;
import dragonball.realtime.state.RongThanState;
import dragonball.game.player.MultiplayerRenderer;
import dragonball.game.player.PlayerCharacter;
import dragonball.game.player.PlayerConfig;
import dragonball.game.player.PlayerController;
import dragonball.realtime.client.LegacyRealtimeTransport;
import dragonball.game.map.MapCoBan;
import dragonball.game.map.MapLangAru;
import dragonball.game.map.MapNhaGohan;
import dragonball.game.npc.Npc;
import dragonball.game.npc.NpcOffset;
import dragonball.game.npc.NpcTaiAnh;

import java.util.List;
import java.util.Map;


public class LangAruScreen implements Screen {
    private Main game;
    public static final String MAP_NAME = "Làng Aru";
    private ShapeRenderer shapeRenderer;
    private MapTransitionInfo thongtin;
    private SpriteBatch batch;
    private Texture nen;
    private BitmapFont font, fontText , fontDauThan;
    private GlyphLayout layout;
    private float thoiGianTichLuy = 0;
    private PlayerCharacter nhanVat;
    private GameplayHUD hud;
    private CameraManager camManager;
    private float rongMap,caoMap;

    private Texture mapLangAru,mapLangAruSau;
    private Texture sky, nuixa, nui, nuicay, nuithap;
    private Texture[] mdtd = new Texture[5];
    private Texture[] dtd = new Texture[3];
    private Texture[] ldtd = new Texture[3];
    private Texture dochanhtinh;
    private Texture cayco, cayco1;
    private Texture caycoi1,caycoi2;
    private Texture light;
    private Texture khoi;
    private float scrollX_khoi = 0,scrollX_khoi1 = 0;
    private Texture cui_dot_lua;
    private Texture[] lua =  new Texture[4];
    private int frameLua = 0;
    private float timeLua = 0f;

    static MapCoBan map, mapNhaGohan, mapDoiHoaCuc;
    private List<Npc> danhSachNpc;
    private Map<String, NpcTaiAnh> npcTaiAnhMap;

    public LangAruScreen(Main game, MapTransitionInfo thongtin) {
        this.game = game;
        shapeRenderer = new ShapeRenderer();
        batch = new SpriteBatch();
        layout = new GlyphLayout();
        if (thongtin != null) {
            this.thongtin = thongtin;
            if ("nhagohan".equals(thongtin.mapTruoc)) {
                thongtin.nhanVat.datToaDo(675, 175);
                if (thongtin.hud.getPlayerData().coDisciple()) {
                    thongtin.hud.getPlayerData().deTu.datToaDo(675 + (thongtin.nhanVat.getFlipX() ? 50f : -50f), 175);
                }
                mapNhaGohan = thongtin.mapTr;
                RealtimeClient.guiSetMap("Nhà Gôhan", "Làng Aru", thongtin.nhanVat);
            }
            if ("vachnuiaru".equals(thongtin.mapTruoc)) {
                // Quay tu Vach nui Aru (Map 39) ve: dat o mep trai tren mat dat.
                thongtin.nhanVat.datToaDo(10, 175);
                if (thongtin.hud.getPlayerData().coDisciple()) {
                    thongtin.hud.getPlayerData().deTu.datToaDo(10 + (thongtin.nhanVat.getFlipX() ? 50f : -50f), 175);
                }
                mapDoiHoaCuc = null;
                RealtimeClient.guiSetMap("Map 39", "Làng Aru", thongtin.nhanVat);
            }
            if ("doihoacuc".equals(thongtin.mapTruoc)) {
                thongtin.nhanVat.datToaDo(2390, 175);
                if (thongtin.hud.getPlayerData().coDisciple()) {
                    thongtin.hud.getPlayerData().deTu.datToaDo(2390 + (thongtin.nhanVat.getFlipX() ? 50f : -50f), 175);
                }
                mapDoiHoaCuc = thongtin.mapTr;
                RealtimeClient.guiSetMap("Đồi Hoa Cúc", "Làng Aru", thongtin.nhanVat);
            }
            nhanVat = thongtin.nhanVat;
            hud = thongtin.hud;
            camManager = thongtin.camManager;
            // Tạo map và load địa hình
            if (thongtin.mapSau == null) {
                map = new MapLangAru();
                map.khoiTao(new Runnable() {
                    @Override
                    public void run() {
                    // callback này chạy trên GL thread khi API xong
                    // lúc này splash vẫn đang hiện → che hoàn toàn
                    LangAruScreen.this.danhSachNpc = map.LayDanhSachNpc();
                    LangAruScreen.this.npcTaiAnhMap = map.getNpcTaiAnhMap();
                    // KHÔNG setup npc.setPlayerCharacter ở đây vì nhanVat chưa chắc ready
                    // chỉ lưu data thôi
                    for (Npc npc : danhSachNpc) {
                        NpcTaiAnh taiAnhNpc = npcTaiAnhMap.get(npc.getTen());
                        NpcOffset offsetNpc = map.getNpcOffset(npc.getTen());
                        npc.setNpcTaiAnh(taiAnhNpc);
                        npc.setNpcOffset(offsetNpc);
                        npc.setPlayerCharacter(nhanVat);
                    }
                    }
                });
            } else {
                map = thongtin.mapSau;
                // Map cũ đã có NPC rồi, lấy thẳng ra dùng
                this.danhSachNpc = map.LayDanhSachNpc();
                this.npcTaiAnhMap = map.getNpcTaiAnhMap();
                for (Npc npc : danhSachNpc) {
                    NpcTaiAnh taiAnhNpc = npcTaiAnhMap.get(npc.getTen());
                    NpcOffset offsetNpc = map.getNpcOffset(npc.getTen());
                    npc.setNpcTaiAnh(taiAnhNpc);
                    npc.setNpcOffset(offsetNpc);
                    npc.setPlayerCharacter(nhanVat);
                }
            }
            this.rongMap = map.getChieuRongMap();
            this.caoMap = map.getChieuCaoMap();
            this.hud.mapHienTai = map;
        } else {
            hud = new GameplayHUD(layout);
            camManager = new CameraManager();
            PlayerConfig config = Doi_avt_ao_quan(SessionManager.getUserResponse().hanhTinh, SessionManager.getUserResponse().nhanVat + "_base", "set_base", "set_base");
            PlayerCharacter haidang = new PlayerCharacter(
                SessionManager.getUserResponse().x, SessionManager.getUserResponse().y,
                config.dau_dung, config.dau_chay,
                config.than_dung, config.than_nhay, config.than_roi, config.than_chay,
                config.chan_dung, config.chan_nhay, config.chan_roi, config.chan_chay,
                config.than_bay, config.chan_bay,
                config.chan_gong,config.than_thu,
                config.lechMap,
                config.avt,
                null, null, null, null, null, null, null, null,
                1,
                SessionManager.getUserResponse().hanhTinh, SessionManager.getUserResponse().nhanVat
            );
            nhanVat = haidang;
            nhanVat.setTen(SessionManager.getUserResponse().gameName); // set tên nhân vật trong nhanvat.java
            hud.setPlayerCharacter(nhanVat);// load cái này để đổi avt theo ct
            hud.setCamera(camManager);
            nhanVat.setHUD(hud);
            PlayerSkillHUD[] traidatIcons = loadSkillIcons("xayda");
            hud.setSkillIcons(traidatIcons);
            // load du lieu nguoi dung
            int[] capSkill = new int[9];
            for (int i = 0; i < 9; i++) {
                capSkill[i] = nhanVat.getCapSkill(i + 1); // nếu skill 1-9
            }
            String[] tenSkill = new String[9];
            for (int i = 0; i < 9; i++) {
                tenSkill[i] = nhanVat.getTenSkill(i + 1, "xayda"); // nếu skill 1-9
            }
            String[][] motaSkill = new String[9][];
            for (int i = 0; i < 9; i++) {
                motaSkill[i] = nhanVat.getMotaSkill(i + 1, "xayda");
            }
            PlayerData duLieu = new PlayerData(
                nhanVat.getTen(),
                nhanVat.getSucManh(),
                nhanVat.getTheLuc(),
                nhanVat.getHpHienTai(), nhanVat.getHpToiDa(), nhanVat.getHpGoc(),
                nhanVat.getKiHienTai(), nhanVat.getKiToiDa(), nhanVat.getKiGoc(),
                nhanVat.getSucDanhGoc(), nhanVat.getGiapGoc(),
                nhanVat.getSucDanhPlayerCharacter(), nhanVat.getGiapPlayerCharacter(),
                nhanVat.getChiMangGoc(), nhanVat.getChiMangPlayerCharacter(),
                nhanVat.getSatThuongChiMang(),
                nhanVat.getTiemNangPlayerCharacter(), nhanVat.getDiemSoiDongPlayerCharacter(),
                nhanVat.getSoDauThan(),
                nhanVat.getVang(),
                nhanVat.getNgoc(),
                nhanVat.getCapBac(),
                capSkill, tenSkill, motaSkill,
                nhanVat.getCapcaydau(),
                nhanVat.getGiamSatThuongPlayerCharacter()
            );
            hud.setPlayerData(duLieu);
            // Tạo map và load địa hình
            map = new MapLangAru();
            map.khoiTao(new Runnable() {
                @Override
                public void run() {
                // callback này chạy trên GL thread khi API xong
                // lúc này splash vẫn đang hiện → che hoàn toàn
                LangAruScreen.this.danhSachNpc = map.LayDanhSachNpc();
                LangAruScreen.this.npcTaiAnhMap = map.getNpcTaiAnhMap();
                // KHÔNG setup npc.setPlayerCharacter ở đây vì nhanVat chưa chắc ready
                // chỉ lưu data thôi
                for (Npc npc : danhSachNpc) {
                    NpcTaiAnh taiAnhNpc = npcTaiAnhMap.get(npc.getTen());
                    NpcOffset offsetNpc = map.getNpcOffset(npc.getTen());
                    npc.setNpcTaiAnh(taiAnhNpc);
                    npc.setNpcOffset(offsetNpc);
                    npc.setPlayerCharacter(nhanVat);
                }
                }
            });
            this.rongMap = map.getChieuRongMap();
            this.caoMap = map.getChieuCaoMap();
            this.hud.mapHienTai = map;
        }
    }

    @Override
    public void show() {
        Gdx.input.setInputProcessor(new PlayerAction(nhanVat, hud,camManager));
        // Font có viền đen dành riêng cho dòng chữ "Đậu thần cấp ..."
        FreeTypeFontGenerator generator2 = new FreeTypeFontGenerator(Gdx.files.internal("font/fontchinh.ttf"));
        FreeTypeFontGenerator.FreeTypeFontParameter param2 = new FreeTypeFontGenerator.FreeTypeFontParameter();
        // Bật lọc Linear thay vì Nearest (mặc định) — chữ FreeType generate ở kích thước cố định
        // rồi bị phóng to theo viewport ảo trên điện thoại (tỉ lệ luôn > 1x), Nearest filter làm chữ
        // vỡ nét/răng cưa khi phóng to, Linear cho chữ mượt hơn nhiều.
        param2.minFilter = com.badlogic.gdx.graphics.Texture.TextureFilter.Linear;
        param2.magFilter = com.badlogic.gdx.graphics.Texture.TextureFilter.Linear;
        param2.characters = FreeTypeFontGenerator.DEFAULT_CHARS +
            "ăậâấốỐđêôơưáàảãạéèẻẽẹíìịóòỏõọúùủũụĂÂĐÊÔƠƯÁÀẢÃẠÉÈẺẼẸÍÌỊÓÒỎÕỌÚÙỦŨỤ ớ ồ ầ";
        param2.size = 22;
        param2.color = Color.WHITE;
        param2.borderWidth = 1f;
        param2.borderColor = new Color(0.4f, 0.4f, 0.4f, 1f);
        fontDauThan = generator2.generateFont(param2);
        generator2.dispose();

        sky = new Texture("hud/giaodienngoai/"+"traidat"+ "/" + "sky_" + "traidat" + ".png");
        nuixa = new Texture("hud/giaodienngoai/"+"traidat"+ "/" + "nuixa_" + "traidat" + ".png");
        nui = new Texture("hud/giaodienngoai/"+"traidat"+ "/" + "nui_" +"traidat" + ".png");
        nuicay = new Texture("hud/giaodienngoai/"+"traidat"+ "/" + "nuicay_" + "traidat" + ".png");
        nuithap = new Texture("hud/giaodienngoai/"+"traidat"+ "/" + "nuithap_" + "traidat" + ".png");

        cayco = new Texture("map/"+"traidat"+ "/chung/cayco/" + "cayco3_" + "traidat" + ".png");
        cayco1 = new Texture("map/"+"traidat"+ "/chung/cayco/"  + "cayco5_" + "traidat" + ".png");

        mapLangAru = new Texture("map/"+"traidat"+"/lang_aru/maparu.png");
        mapLangAruSau = new Texture("map/"+"traidat"+"/lang_aru/maparusau.png");

        for (int i = 0; i < 5; i++) {
            mdtd[i] = new Texture("map/"+"traidat"+ "/chung/dat/"  + "matdat_" + "traidat" + (i + 1) + ".png");
        }
        for (int i = 0; i < 3; i++) {
            dtd[i] = new Texture("map/"+"traidat"+ "/chung/dat/"  + "dat_" + "traidat"+ (i + 1) + ".png");
            ldtd[i] = new Texture("map/"+"traidat"+ "/chung/dat/"  + "longdat_" + "traidat"+ (i + 1) + ".png");
        }
        dochanhtinh = new Texture("map/"+"traidat"+ "/chung/dat/"  + "doc_" + "traidat" + ".png");

        caycoi1 = new Texture("map/"+"traidat"+ "/chung/caycoi/"  + "caycoi1_"+"traidat" + ".png") ;
        caycoi2 = new Texture("map/"+"traidat"+ "/chung/caycoi/" + "caycoi2_"+"traidat" + ".png");

        cui_dot_lua = new Texture("map/"+"traidat"+"/chung/trangtri/cuinuongduiga.png");
        for (int i = 0; i < 4; i++) {
            lua[i] = new Texture( "hieuung/hieuungmap/lua"+(i+1)+".png");
        }

        light = new Texture("hieuung/hieuungmap/light.png");
        khoi = new Texture("hieuung/hieuungmap/khoimay.png");

        nhanVat.setDanhSachDat(map.LayDanhSachDat());
        nhanVat.setGioiHanToaDo(map.getChieuRongMap(), map.getChieuCaoMap(),5,0);
    }

    @Override
    public void render(float delta) {
        Gdx.gl.glClearColor(0, 0, 0, 1);
        Gdx.gl.glClear(GL20.GL_COLOR_BUFFER_BIT);
        thoiGianTichLuy += delta * 15f;
        if (thoiGianTichLuy > 1_000_000f) thoiGianTichLuy = 0f;
        timeLua += delta;
        if (timeLua > 0.12f){
            frameLua = (frameLua + 1)%lua.length;
            timeLua = 0;
        }
        camManager.updateMainCamera(nhanVat.getX(), nhanVat.getY(), rongMap, caoMap,0,38);

        nhanVat.capNhat();
        float camOffsetY = camManager.getOffsetY();
        float camOffsetX = camManager.getOffsetX();
        shapeRenderer.setProjectionMatrix(camManager.camera.combined);
        shapeRenderer.setColor(5 / 255f, 194 / 255f, 168 / 255f, 1);
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);
        shapeRenderer.setColor(25 / 255f, 176 / 255f, 248 / 255f, 1); // Trái đất
        shapeRenderer.rect(0, 300 + camOffsetY, 2542, 800);
        shapeRenderer.end();

        camManager.viewport.apply();
        batch.setProjectionMatrix(camManager.camera.combined);
        batch.begin();
        // background xa

        // Layer 1: Sky + nuixa
        for (int i = 0; i < 10; i++) {
            float skyY = 310 + camOffsetY * 0.95f;
            batch.draw(sky, i * 255 + camOffsetX*0.95f, skyY, 255, 150);
            batch.draw(nuixa, i * 255 + camOffsetX*0.95f, skyY, 255, 150);
        }

        // Layer 2: Nui
        for (int i = 0; i < 9; i++) {
            float nuiY = 280 + camOffsetY * 0.85f;
            batch.draw(nui, i * 510 + camOffsetX*0.9f, nuiY, 510, 170);
        }
        // Layer 3: Nuicay & Nuithap
        for (int i = 0; i < 10; i++) {
            float nuicayY = 200 + camOffsetY * 0.75f;
            batch.draw(nuicay, i * 340 + camOffsetX*0.8f, nuicayY, 340, 190);
        }
        batch.end();
        float nuiY = 200 + camOffsetY * 0.75f; // Y của ảnh núi
        shapeRenderer.setColor(22f / 255f, 118f / 255f, 21f / 255f, 1f);
        shapeRenderer.setProjectionMatrix(camManager.camera.combined);
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);
        shapeRenderer.rect(0, nuiY - 100, 2542, 100); // nằm ngay dưới ảnh
        shapeRenderer.end();
        batch.begin();
        for (int i = 0; i < 10; i++) {
            float nuithapY = 130 + camOffsetY * 0.5f;
            batch.draw(nuithap, i * 340 + camOffsetX*0.65f, nuithapY, 340, 190);
        }
        batch.end();
        float nuiTY = 130 + camOffsetY * 0.5f; // Y của ảnh núi
        shapeRenderer.setColor(23f / 255f, 94f / 255f, 28f / 255f, 1f);
        shapeRenderer.setProjectionMatrix(camManager.camera.combined);
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);
        shapeRenderer.rect(0, nuiTY - 500, 2542, 500); // nằm ngay dưới ảnh
        shapeRenderer.end();
        batch.begin();
        batch.end();

        // Vẽ map tối nếu đủ điều kiện
        DarkMap.veDarkMap(shapeRenderer, camManager, MAP_NAME);
        batch.begin();

        //background gần
        batch.draw(mapLangAru,-96f,-38,mapLangAru.getWidth()/2f,mapLangAru.getHeight()/2f);
        for (int i = 0; i < 3; i++) {
            batch.draw(light,150+i*(600*1.1f+180),515,600*1.1f,500*1.1f);
        }
        batch.draw(cui_dot_lua,240,170,66,48);
        Texture luaa = lua[frameLua];
        float luaaW = luaa.getWidth() * 0.5f;
        float luaaH = luaa.getHeight() * 0.5f;
        batch.draw(luaa,273,190,luaaW,luaaH);

        if (danhSachNpc != null) {
            for (int i = 0; i < danhSachNpc.size(); i++) {
                danhSachNpc.get(i).checkClick(nhanVat.x_check_npc, nhanVat.y_check_npc);
                danhSachNpc.get(i).ve(batch, thoiGianTichLuy);
            }
            map.capNhatNpc();
        }

        // Vẽ Rồng Thần khi đủ điều kiện
        DarkMap.veRongThan(batch, MAP_NAME);

        MultiplayerRenderer.render(batch, thoiGianTichLuy, hud);
        dragonball.game.monster.MonsterRenderer.render(batch, hud.font, thoiGianTichLuy);
        nhanVat.ve(batch, thoiGianTichLuy);
        dragonball.game.monster.HieuUngDanh.ve(batch);
        boolean duocVeDiemCanDen = true;
        if (danhSachNpc != null) {
            for (Npc npc : danhSachNpc) {
                if (npc.dangClickNpc) {
                    duocVeDiemCanDen = false;
                }
            }
        }
        if (duocVeDiemCanDen) {
            nhanVat.veDiemCanDen(batch);
        }

        batch.draw(mapLangAruSau,-96f,-38,mapLangAruSau.getWidth()/2f,mapLangAruSau.getHeight()/2f);
        batch.end();

        renderCacMap();
        setLaiToaDoPlayerCharacter();
        checkQuaMap();

        batch.begin();
        batch.draw(caycoi1,650-camOffsetX*0.5f,-90);
        batch.draw(caycoi1,800-camOffsetX*0.5f,-40);
        batch.draw(caycoi1,1600-camOffsetX*0.5f,-40);
        batch.draw(caycoi1,2100-camOffsetX*0.5f,-90);
        scrollX_khoi -= 40 * delta;
        scrollX_khoi1 -= 45 * delta;
        if (scrollX_khoi <= -287) scrollX_khoi += 287;
        if (scrollX_khoi1 <= -287) scrollX_khoi1 += 287;
        for (int i = 0; i < 10; i++) {
            batch.draw(khoi, i*287 + scrollX_khoi, -38, 287, 140+38);
            batch.draw(khoi, -10+i*287 + scrollX_khoi1, -38, 287, 160+38);
        }
        batch.end();

        camManager.uiViewport.apply();
        batch.setProjectionMatrix(camManager.uiCamera.combined);
        batch.begin();
        hud.update(delta); // cập nhật trạng thái HUD
        hud.render(batch);        // vẽ HUD
        batch.end();
    }

    public void renderCacMap() {
        float xNhaGohan = 560;
        float xDoiHoaCuc = 2160;
        float xVachNuiAru = 10;
        if (nhanVat.getX()> xNhaGohan-150 && nhanVat.getX()< xNhaGohan-150+450) {
            shapeRenderer.setProjectionMatrix(camManager.camera.combined);
            Gdx.gl.glEnable(GL20.GL_BLEND); // Câu lệnh để pha alpha tùy ý

            shapeRenderer.setColor(0f, 0f, 0f, 0.5f);
            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);
            shapeRenderer.rect(xNhaGohan, 300, 230, 60);
            shapeRenderer.end();

            batch.begin();
            layout.setText(fontDauThan,"Nhà Gôhan");
            fontDauThan.draw(batch,layout,xNhaGohan+(230-layout.width)/2f,250+65+20);
            batch.end();
        }
        if (nhanVat.getX()> xDoiHoaCuc-150 && nhanVat.getX()< xDoiHoaCuc-150+450) {
            shapeRenderer.setProjectionMatrix(camManager.camera.combined);
            Gdx.gl.glEnable(GL20.GL_BLEND); // Câu lệnh để pha alpha tùy ý

            shapeRenderer.setColor(0f, 0f, 0f, 0.5f);
            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);
            shapeRenderer.rect(xDoiHoaCuc, 300, 230, 60);
            shapeRenderer.end();

            batch.begin();
            layout.setText(fontDauThan,"Đồi hoa cúc");
            fontDauThan.draw(batch,layout,xDoiHoaCuc+(230-layout.width)/2f,250+65+20);
            batch.end();
        }
        if (nhanVat.getX()> xVachNuiAru-150 && nhanVat.getX()< xVachNuiAru-150+450) {
            shapeRenderer.setProjectionMatrix(camManager.camera.combined);
            Gdx.gl.glEnable(GL20.GL_BLEND); // Câu lệnh để pha alpha tùy ý

            shapeRenderer.setColor(0f, 0f, 0f, 0.5f);
            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);
            shapeRenderer.rect(xVachNuiAru, 300, 230, 60);
            shapeRenderer.end();

            batch.begin();
            layout.setText(fontDauThan,"Vách núi aru");
            fontDauThan.draw(batch,layout,xVachNuiAru+(230-layout.width)/2f,250+65+20);
            batch.end();
        }
        batch.begin();
        // Đứng gần cửa "Nhà Gôhan" rồi bấm Enter (PC, như trước) HOẶC tap vào đúng khung tối
        // (mobile không có phím Enter nên thêm tap xác nhận) mới chuyển màn — không tự chuyển khi
        // chỉ đi ngang qua.
        if (nhanVat.getX() > 560 && nhanVat.getX() < 790 && nhanVat.getY() >= 0 && nhanVat.getY() <= 400) {
            boolean bamEnter = Gdx.input.isKeyJustPressed(Input.Keys.ENTER);
            boolean tapDungKhung = false;
            if (Gdx.input.justTouched()) {
                Vector2 diemTap = camManager.viewport.unproject(new Vector2(Gdx.input.getX(), Gdx.input.getY()));
                tapDungKhung = diemTap.x >= 560 && diemTap.x <= 560 + 230 && diemTap.y >= 300 && diemTap.y <= 300 + 60;
            }
            if (bamEnter || tapDungKhung) {
                MapTransitionInfo info = new MapTransitionInfo(hud.getPlayerData(),nhanVat, "langaru",hud,camManager, map, mapNhaGohan);
                game.setScreen(new SplashScreen(game, new NhaGohanScreen(game,nhanVat.getTen(),nhanVat.getHanhtinh(),nhanVat.getNhanvat(),info)));
            }
        }
        // Cửa "Vách núi aru" ở mép trái (x=10): trước đây chỉ vẽ nhãn, chưa có
        // handler nên bấm ENTER không vào được. Sang Map 39 (chuỗi tile đầu).
        if (nhanVat.getX() > -70 && nhanVat.getX() < 240 && nhanVat.getY() >= 0 && nhanVat.getY() <= 400) {
            boolean bamEnterVach = Gdx.input.isKeyJustPressed(Input.Keys.ENTER);
            boolean tapDungKhungVach = false;
            if (Gdx.input.justTouched()) {
                Vector2 diemTapVach = camManager.viewport.unproject(new Vector2(Gdx.input.getX(), Gdx.input.getY()));
                tapDungKhungVach = diemTapVach.x >= 10 && diemTapVach.x <= 10 + 230 && diemTapVach.y >= 300 && diemTapVach.y <= 300 + 60;
            }
            if (bamEnterVach || tapDungKhungVach) {
                MapTransitionInfo info = new MapTransitionInfo(hud.getPlayerData(),nhanVat, "langaru",hud,camManager, map, null);
                RealtimeClient.guiSetMap("Làng Aru", "Map 39", nhanVat);
                game.setScreen(new SplashScreen(game, new MapTileScreen(game, 39, info)));
            }
        }
        batch.end();
    }
    public void setLaiToaDoPlayerCharacter() {
        if (nhanVat.getX()>2300 && nhanVat.getY()<300) {
            nhanVat.setGioiHanToaDo(rongMap+200,caoMap,5,0);
        } else if (nhanVat.getX()<100 && nhanVat.getY()<300) {
            // Mặt đất của MapLangAru chỉ bắt đầu ở x=-70 (HitboxDat(-70,-38,2540,213)).
            // Trước đây cho tới -195 (5-200) nên chạy quá mép đất rơi thẳng xuống y=0.
            nhanVat.setGioiHanToaDo(rongMap,caoMap,-70,0);
        } else {
            nhanVat.setGioiHanToaDo(rongMap,caoMap,5,0);
        }
    }
    public void checkQuaMap() {
        if (nhanVat.getX()>2405 && nhanVat.getY()<300) {
            MapTransitionInfo info = new MapTransitionInfo(hud.getPlayerData(),nhanVat, "langaru",hud,camManager, map, mapDoiHoaCuc);
            game.setScreen(new SplashScreen(game, new DoiHoaCucScreen(game, info)));
        }
    }

    private PlayerConfig Doicaitrang(String TenCaiTrang){
        return PlayerController.xuly_id("caitrang_"+TenCaiTrang);
    }
    private PlayerConfig Doi_avt_ao_quan(String HanhTinh, String TenAvatar , String ao, String quan){
        return PlayerController.xuly_id("avatar_"+HanhTinh+"+"+TenAvatar+"+"+ao+"+"+quan);
    }

    private PlayerSkillHUD[] loadSkillIcons(String hanhTinh) {
        PlayerSkillHUD[] skillIcons = new PlayerSkillHUD[9];
        for (int i = 0; i < 9; i++) {
            String path = "kynang/iconkynang/"+hanhTinh+"/skill" + (i + 1) + "_" + hanhTinh.toLowerCase() + ".png";
            skillIcons[i] = new PlayerSkillHUD(path);
        }
        return skillIcons;
    }

    @Override public void resize(int width, int height) {
        camManager.resize(width, height);
    }
    @Override public void pause() {}
    @Override public void resume() {}
    @Override public void hide() {}

    @Override
    public void dispose() {
        batch.dispose();
    }
}
