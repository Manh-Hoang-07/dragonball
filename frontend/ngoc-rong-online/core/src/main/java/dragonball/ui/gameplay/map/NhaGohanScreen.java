package dragonball.ui.gameplay.map;
import dragonball.ui.gameplay.map.DarkMap;
import dragonball.ui.gameplay.map.CameraManager;
import dragonball.ui.gameplay.map.NhaGohanScreen;
import dragonball.ui.gameplay.map.LangAruScreen;
import dragonball.ui.gameplay.hud.PlayerSkillHUD;
import dragonball.game.monster.HieuUngDanh;
import dragonball.ui.gameplay.hud.GameplayHUD;
import dragonball.game.map.MapLangAru;
import dragonball.ui.gameplay.popup.DragonWishHUD;
import dragonball.app.Callback;
import dragonball.game.monster.Monster;
import dragonball.game.monster.MonsterRenderer;
import dragonball.realtime.client.RealtimeClient;

import com.badlogic.gdx.Screen;
import com.badlogic.gdx.Gdx;
import com.badlogic.gdx.Input;
import com.badlogic.gdx.graphics.GL20;
import com.badlogic.gdx.graphics.glutils.ShapeRenderer;
import com.badlogic.gdx.graphics.Texture;
import com.badlogic.gdx.graphics.g2d.BitmapFont;
import com.badlogic.gdx.graphics.g2d.GlyphLayout;
import com.badlogic.gdx.graphics.g2d.SpriteBatch;
import com.badlogic.gdx.graphics.g2d.freetype.FreeTypeFontGenerator;
import com.badlogic.gdx.graphics.Color;
import com.badlogic.gdx.math.Vector2;
import java.util.List;
import java.util.Map;

//He thong
import dragonball.session.SessionManager;
import dragonball.app.Main;
import dragonball.app.PlayerAction;
import dragonball.app.MapTransitionInfo;
//Giao dien ngoai
import dragonball.ui.login.SplashScreen;
//PlayerCharacter
import dragonball.realtime.state.RongThanState;
import dragonball.game.player.MultiplayerRenderer;
import dragonball.game.player.PlayerCharacter;
import dragonball.game.player.PlayerConfig;
import dragonball.game.player.PlayerController;
//HUD
import dragonball.realtime.client.LegacyRealtimeTransport;
import dragonball.game.map.MapCoBan;
import dragonball.game.map.MapNhaGohan;
// dữ liệu
import dragonball.session.PlayerData;
//xu ly map
import dragonball.game.npc.LoaiNPC;
import dragonball.game.npc.Npc;
import dragonball.game.npc.NpcTaiAnh;
import dragonball.game.npc.NpcOffset;


public class NhaGohanScreen implements Screen {
    //quan trong
    public static final String MAP_NAME = "Nhà Gôhan";
    private final Main game;
    private final PlayerCharacter nhanVat;
    private final ShapeRenderer shapeRenderer;
    private final SpriteBatch batch;
    private BitmapFont font, fontText , fontDauThan;
    private final GlyphLayout layout;
    //camera
    private final CameraManager camManager;
    //canh vat , nguoi
    private Texture sky, nuixa, nui, nuicay, nuithap;
    private Texture cayco, cayco1;
    private Texture[] mdtd = new Texture[5];
    private Texture[] dtd = new Texture[3];
    private Texture[] ldtd = new Texture[3];
    private Texture dochanhtinh;
    private Texture caycoi1,caycoi2;
    private Texture light;
    private Texture khoi;
    private Texture ruongdo;
    private Texture nhagohan;

    private Texture[] caccaydau = new Texture[7];
    public int capcaydau;
    private Texture cui_dot_lua;
    private Texture[] lua =  new Texture[4];
    private int frameLua = 0;
    private float timeLua = 0f;
    private Texture duiga;

    private Texture muiTen;

    private Texture nutdn, nutclick;
    private float thoiGianHienNutClick = 0;
    private int HanhTinhDuocChon;
    private float thoiGianTichLuy = 0;

    static MapCoBan map, mapLangAru;
    private List<Npc> danhSachNpc;
    private Map<String, NpcTaiAnh> npcTaiAnhMap;

    //HUD
    private GameplayHUD hudRenderer;

    public NhaGohanScreen(Main game , String tenPlayerCharacter, String hanhtinh , String nhanvat, MapTransitionInfo thongtin) {
        this.game = game;
        shapeRenderer = new ShapeRenderer();
        batch = new SpriteBatch();
        if (thongtin==null) {
            camManager = new CameraManager();
        } else {
            camManager = thongtin.camManager;
        }

        layout = new GlyphLayout();

        if (thongtin == null) {
            hudRenderer = new GameplayHUD(layout);
            // load skill + thuộc tính nhân vật
            //PlayerConfig config = Doi_avt_ao_quan(hanhtinh,nhanvat+"_base","set_cam","set_cam") ;
            PlayerConfig config = Doi_avt_ao_quan(hanhtinh, nhanvat + "_base", "set_base", "set_base");
            PlayerCharacter haidang = new PlayerCharacter(
                100, 175,
                config.dau_dung, config.dau_chay,
                config.than_dung, config.than_nhay, config.than_roi, config.than_chay,
                config.chan_dung, config.chan_nhay, config.chan_roi, config.chan_chay,
                config.than_bay, config.chan_bay,
                config.chan_gong,config.than_thu,
                config.lechMap,
                config.avt,
                null, null, null, null, null, null, null, null,
                1,
                hanhtinh, nhanvat
            );
            nhanVat = haidang;
            nhanVat.setTen(tenPlayerCharacter); // set tên nhân vật trong nhanvat.java
            hudRenderer.setPlayerCharacter(nhanVat);// load cái này để đổi avt theo ct
            hudRenderer.setCamera(camManager);
            nhanVat.setHUD(hudRenderer);
            PlayerSkillHUD[] traidatIcons = loadSkillIcons("xayda");
            hudRenderer.setSkillIcons(traidatIcons);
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
            hudRenderer.setPlayerData(duLieu);
            // Tạo map và load địa hình
            map = new MapNhaGohan();
            map.khoiTao(new Runnable() {
                @Override
                public void run() {
                // callback này chạy trên GL thread khi API xong
                // lúc này splash vẫn đang hiện → che hoàn toàn
                NhaGohanScreen.this.danhSachNpc = map.LayDanhSachNpc();
                NhaGohanScreen.this.npcTaiAnhMap = map.getNpcTaiAnhMap();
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
            this.hudRenderer = thongtin.hud;
            this.nhanVat = thongtin.nhanVat;
            if ("langaru".equals(thongtin.mapTruoc)){
                thongtin.nhanVat.datToaDo(875,175);
                if (thongtin.hud.getPlayerData().coDisciple()) {
                    thongtin.hud.getPlayerData().deTu.datToaDo(875 + (nhanVat.getFlipX() ? 50f : -50f), 175);
                }
                this.mapLangAru = thongtin.mapTr;
                RealtimeClient.guiSetMap( "Làng Aru", "Nhà Gôhan", thongtin.nhanVat);
            }
            if (thongtin.mapSau != null) {
                this.map = thongtin.mapSau;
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
            } else {
                this.map = new MapNhaGohan();
                map.khoiTao(new Runnable() {
                    @Override
                    public void run() {
                    // callback này chạy trên GL thread khi API xong
                    // lúc này splash vẫn đang hiện → che hoàn toàn
                    NhaGohanScreen.this.danhSachNpc = map.LayDanhSachNpc();
                    NhaGohanScreen.this.npcTaiAnhMap = map.getNpcTaiAnhMap();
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
            }
            if (daAnDuiGa()) {
                map.themNpc("dui_ga", LoaiNPC.DUIGA, 1178, 205);
            }
        }
        this.hudRenderer.mapHienTai = map;
        capcaydau = nhanVat.getCapcaydau();
    }

    @Override
    public void show() {
        Gdx.input.setInputProcessor(new PlayerAction(nhanVat, hudRenderer,camManager));

        // Load font
        FreeTypeFontGenerator generator = new FreeTypeFontGenerator(Gdx.files.internal("font/fontt.ttf"));
        FreeTypeFontGenerator.FreeTypeFontParameter param = new FreeTypeFontGenerator.FreeTypeFontParameter();
        // Bật lọc Linear thay vì Nearest (mặc định) — chữ FreeType generate ở kích thước cố định
        // rồi bị phóng to theo viewport ảo trên điện thoại (tỉ lệ luôn > 1x), Nearest filter làm chữ
        // vỡ nét/răng cưa khi phóng to, Linear cho chữ mượt hơn nhiều.
        param.minFilter = com.badlogic.gdx.graphics.Texture.TextureFilter.Linear;
        param.magFilter = com.badlogic.gdx.graphics.Texture.TextureFilter.Linear;
        param.characters = FreeTypeFontGenerator.DEFAULT_CHARS +
            "ăậâấốỐđêôơưáàảãạéèẻẽẹíìịóòỏõọúùủũụĂÂĐÊÔƠƯÁÀẢÃẠÉÈẺẼẸÍÌỊÓÒỎÕỌÚÙỦŨỤ ớ ồ ầ";
        param.size = 18;
        font = generator.generateFont(param);
        param.size = 17;
        fontText = generator.generateFont(param);
        generator.dispose();
        // Font có viền đen dành riêng cho dòng chữ "Đậu thần cấp ..."
        FreeTypeFontGenerator generator2 = new FreeTypeFontGenerator(Gdx.files.internal("font/fontchinh.ttf"));
        FreeTypeFontGenerator.FreeTypeFontParameter param2 = new FreeTypeFontGenerator.FreeTypeFontParameter();
        // Bật lọc Linear thay vì Nearest (mặc định) — chữ FreeType generate ở kích thước cố định
        // rồi bị phóng to theo viewport ảo trên điện thoại (tỉ lệ luôn > 1x), Nearest filter làm chữ
        // vỡ nét/răng cưa khi phóng to, Linear cho chữ mượt hơn nhiều.
        param2.minFilter = com.badlogic.gdx.graphics.Texture.TextureFilter.Linear;
        param2.magFilter = com.badlogic.gdx.graphics.Texture.TextureFilter.Linear;
        param2.characters = FreeTypeFontGenerator.DEFAULT_CHARS +
            "ăậâấốỐđêôơưáàảãạéèẻẽẹíìịóòỏõọúùủũụĂÂĐÊÔƠƯÁÀẢÃẠÉÈẺẼẸÍÌỊÓÒỎÕỌÚÙỦŨỤ ớ ồ ầ ể";
        param2.size = 22;
        param2.color = Color.WHITE;
        param2.borderWidth = 1f;
        param2.borderColor = new Color(0.4f, 0.4f, 0.4f, 1f);

        fontDauThan = generator2.generateFont(param2);
        generator2.dispose();

        nutdn = new Texture("hud/giaodienngoai/chung/nutdangnhap3.png");
        nutclick = new Texture("hud/giaodienngoai/chung/nutclick2.png");
        muiTen = new Texture("hud/giaodienngoai/chung/muitenvang.png");


        sky = new Texture("hud/giaodienngoai/"+"traidat"+ "/" + "sky_" + "traidat" + ".png");
        nuixa = new Texture("hud/giaodienngoai/"+"traidat"+ "/" + "nuixa_" + "traidat" + ".png");
        nui = new Texture("hud/giaodienngoai/"+"traidat"+ "/" + "nui_" +"traidat" + ".png");
        nuicay = new Texture("hud/giaodienngoai/"+"traidat"+ "/" + "nuicay_" + "traidat" + ".png");
        nuithap = new Texture("hud/giaodienngoai/"+"traidat"+ "/" + "nuithap_" + "traidat" + ".png");

        cayco = new Texture("map/"+"traidat"+ "/chung/cayco/" + "cayco3_" + "traidat" + ".png");
        cayco1 = new Texture("map/"+"traidat"+ "/chung/cayco/"  + "cayco5_" + "traidat" + ".png");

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

        light = new Texture("hieuung/hieuungmap/light.png");
        khoi = new Texture("hieuung/hieuungmap/khoimay.png");
        for (int i = 0; i < 4; i++) {
            lua[i] = new Texture( "hieuung/hieuungmap/lua"+(i+1)+".png");
        }
        cui_dot_lua = new Texture("map/"+"traidat"+"/chung/trangtri/cuinuongduiga.png");
        duiga = new Texture("map/"+"traidat"+"/chung/trangtri/duiga.png");
        for (int i = 0; i < 7; i++) {
            caccaydau[i] = new Texture( "map/"+"traidat"+"/chung/trangtri/caydau"+(i+1)+".png");
        }

        ruongdo = new Texture("map/"+"traidat"+"/chung/trangtri/ruongdo.png");
        nhagohan = new Texture("map/"+"traidat"+"/chung/nhacua/nhacua2_earth.png");

        nhanVat.setDanhSachDat(map.LayDanhSachDat());
        nhanVat.setGioiHanToaDo(map.getChieuRongMap(), map.getChieuCaoMap(),5,0);
    }
    private PlayerConfig Doicaitrang(String TenCaiTrang){
        return PlayerController.xuly_id("caitrang_"+TenCaiTrang);
    }
    private PlayerConfig Doi_avt_ao_quan(String HanhTinh, String TenAvatar , String ao, String quan){
        return PlayerController.xuly_id("avatar_"+HanhTinh+"+"+TenAvatar+"+"+ao+"+"+quan);
    }
    private void drawText(BitmapFont font, String text, float x, float y, Color color) {
        font.setColor(color);
        layout.setText(font, text);
        font.draw(batch, layout, x, y);
        font.setColor(Color.WHITE);
    }
    @Override
    public void render(float delta) {
        Gdx.gl.glClearColor(0, 0, 0, 1);
        Gdx.gl.glClear(GL20.GL_COLOR_BUFFER_BIT);
        // Cập nhật camera theo vị trí nhân vật
        float targetX = nhanVat.getX();
        float targetY = nhanVat.getY();

        // Giới hạn camera trong vùng bản đồ (1420x760)
        camManager.updateMainCamera(nhanVat.getX(), nhanVat.getY(), 1420, 760,0,0);
        // QUAN TRỌNG: viewport.apply() thật sự set vùng pixel (Gdx.gl.glViewport) sẽ render vào,
        // KHÁC với setProjectionMatrix (chỉ đổi ma trận chiếu toạ độ). world dùng ExtendViewport
        // (lấp đầy màn hình) còn UI dùng FitViewport (khung 1020x610 cố định) — 2 viewport có vùng
        // pixel khác nhau, nên phải apply() lại đúng viewport trước mỗi lượt vẽ tương ứng, nếu
        // không lượt vẽ sau sẽ bị "dính" vùng pixel của viewport gọi apply() gần nhất.
        camManager.viewport.apply();
        batch.setProjectionMatrix(camManager.camera.combined);
        shapeRenderer.setColor(5 / 255f, 194 / 255f, 168 / 255f, 1);
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);
        // Chỉnh màu shapeRenderer theo hành tinh
        HanhTinhDuocChon = 0;
        switch (HanhTinhDuocChon) {
            case 0:
                shapeRenderer.setColor(25 / 255f, 176 / 255f, 248 / 255f, 1); // Trái đất
                break;
            case 1:
                shapeRenderer.setColor(224f / 255f, 173f / 255f, 109f / 255f, 1f); // Xayda
                break;
            case 2:
                shapeRenderer.setColor(5 / 255f, 194 / 255f, 168 / 255f, 1); // Namek (xanh lá)
                break;
        }
        shapeRenderer.rect(0, 460, 1420, 400);
        shapeRenderer.end();

        //thoi gian
        thoiGianTichLuy += delta * 15f;
        if (thoiGianTichLuy > 1_000_000f) thoiGianTichLuy = 0f;
        timeLua += delta;
        if (timeLua > 0.12f){
            frameLua = (frameLua + 1)%lua.length;
            timeLua = 0;
        }

        nhanVat.capNhat();

        // 1. Vẽ thế giới (map, nhân vật,...)
        batch.begin();
        // background xa
        float camOffsetY = camManager.getOffsetY();
        float camOffsetX = camManager.getOffsetX();

        // Layer 1: Sky + nuixa
        for (int i = 0; i < 6; i++) {
            float skyY = 310 + camOffsetY * 1.0f;
            batch.draw(sky, i * 255 + camOffsetX*0.95f, skyY, 255, 150);
            batch.draw(nuixa, i * 255 + camOffsetX*0.95f, skyY, 255, 150);
        }

        // Layer 2: Nui
        for (int i = 0; i < 4; i++) {
            float nuiY = 280 + camOffsetY * 0.8f;
            batch.draw(nui, i * 510 + camOffsetX*0.9f, nuiY, 510, 170);
        }

        // Layer 3: Nuicay & Nuithap
        for (int i = 0; i < 5; i++) {
            float nuicayY = 215 + camOffsetY * 0.5f;
            float nuithapY = 145 + camOffsetY * 0.3f;
            batch.draw(nuicay, i * 340 + camOffsetX*0.8f, nuicayY, 340, 190);
            batch.draw(nuithap, i * 340 + camOffsetX*0.65f, nuithapY, 340, 190);
        }

        batch.end();

        // Vẽ map tối nếu đủ điều kiện
        DarkMap.veDarkMap(shapeRenderer, camManager, MAP_NAME);
        batch.begin();

        //background gần
        batch.draw(caycoi1,960,200,230,234);
        batch.draw(nhagohan,250,200,246,224);
        for (int i = 0; i < 24; i++) {
            batch.draw(cayco, i * 75, 200, 50, 50);
        }

        for (int i = 0; i < 28; i++) {
            batch.draw(cayco1, i * 50 , 200, 50, 12);
        }


        for (int i = 0; i < 7; i++) {
            for (int j = 0; j < 5; j++) {
                batch.draw(mdtd[j], j * 50 + i * 250, 150, 50, 50);
            }
        }
        for (int i = 0; i < 10; i++) {
            for (int j = 0; j < 3; j++) {
                batch.draw(dtd[j], j * 50 + i * 150, 100, 50, 50);
                batch.draw(ldtd[j], j * 50 + i * 150, 75, 50, 50);
                batch.draw(ldtd[2-j], j * 50 + i * 150, 25, 50, 50);
                batch.draw(ldtd[2-j], j * 50 + i * 150, 0, 50, 50);
            }
        }
        batch.draw(light,150,340,600,500);
        batch.draw(caycoi2,500,-130,200,200);
        batch.draw(caycoi2,630,-80,200,200);
        batch.draw(dochanhtinh,670,0,400,165);
        batch.draw(caycoi2,850,-130,200,200);

        for (int i = 0; i < 5; i++) {
            batch.draw(khoi, i*287, 0, 287, 170);
            batch.draw(khoi, -10+i*287, 0, 287, 200);
        }

        batch.draw(cui_dot_lua,1170,180,66,48);
        Texture luaa = lua[frameLua];
        float luaaW = luaa.getWidth() * 0.5f;
        float luaaH = luaa.getHeight() * 0.5f;
        batch.draw(luaa,1203,203,luaaW,luaaH);

        if (danhSachNpc != null) {
            map.capNhatNpc();
            for (int i = 0; i < danhSachNpc.size(); i++) {
                danhSachNpc.get(i).checkClick(nhanVat.x_check_npc, nhanVat.y_check_npc);
                danhSachNpc.get(i).ve(batch, thoiGianTichLuy);
            }
        }

        // Vẽ Rồng Thần khi đủ điều kiện
        DarkMap.veRongThan(batch, MAP_NAME);

        MultiplayerRenderer.render(batch, thoiGianTichLuy, hudRenderer);
        dragonball.game.monster.MonsterRenderer.render(batch, hudRenderer.font, thoiGianTichLuy);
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
        batch.end();
        if (targetX > 610 && targetX < 1060) {
            shapeRenderer.setProjectionMatrix(camManager.camera.combined);
            Gdx.gl.glEnable(GL20.GL_BLEND); // Câu lệnh để pha alpha tùy ý

            shapeRenderer.setColor(0f, 0f, 0f, 0.5f);
            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);
            shapeRenderer.rect(760, 300, 230, 60);
            shapeRenderer.end();

            batch.begin();
            layout.setText(fontDauThan,"Làng Aru");
            fontDauThan.draw(batch,layout,760+(230-layout.width)/2f,250+65+20);
            batch.end();
        }
        // Đứng gần cửa "Làng Aru" rồi bấm Enter (PC, như trước) HOẶC tap vào đúng khung tối
        // (mobile không có phím Enter nên thêm tap xác nhận) mới chuyển màn — không tự chuyển khi
        // chỉ đi ngang qua.
        if (targetX > 760 && targetX < 990 && targetY >= 0 && targetY <= 400) {
            boolean bamEnter = Gdx.input.isKeyJustPressed(Input.Keys.ENTER);
            boolean tapDungKhung = false;
            if (Gdx.input.justTouched()) {
                Vector2 diemTap = camManager.viewport.unproject(new Vector2(Gdx.input.getX(), Gdx.input.getY()));
                tapDungKhung = diemTap.x >= 760 && diemTap.x <= 760 + 230 && diemTap.y >= 300 && diemTap.y <= 300 + 60;
            }
            if (bamEnter || tapDungKhung) {
                MapTransitionInfo info = new MapTransitionInfo(hudRenderer.getPlayerData(),nhanVat, "nhagohan",hudRenderer,camManager, map, mapLangAru);
                game.setScreen(new SplashScreen(game, new LangAruScreen(game, info)));
            }
        }
        // 2. Vẽ UI cố định
        camManager.uiViewport.apply();
        batch.setProjectionMatrix(camManager.uiCamera.combined);
        batch.begin();
        hudRenderer.render(batch);
        hudRenderer.update(delta);
        batch.end();
    }

    public boolean daAnDuiGa() {
        List<Npc> npcs = map.LayDanhSachNpc();
        for (Npc npc : npcs) {
            if (npc.getTen().equals("dui_ga")) {
                return false;
            }
        }
        return true;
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
    @Override public void dispose() {
        shapeRenderer.dispose();
        batch.dispose();
        font.dispose();
        fontText.dispose();
        nutdn.dispose();
        nutclick.dispose();
        muiTen.dispose();
        sky.dispose();
        nuixa.dispose();
        nui.dispose();
        nuicay.dispose();
        nuithap.dispose();
        cayco.dispose();
        cayco1.dispose();
        dochanhtinh.dispose();
        caycoi1.dispose();
        caycoi2.dispose();
        light.dispose();
        khoi.dispose();
        ruongdo.dispose();
        nhagohan.dispose();
        cui_dot_lua.dispose();
        duiga.dispose();
        for (NpcTaiAnh npcTaiAnhItem : npcTaiAnhMap.values()) {
            npcTaiAnhItem.dispose();
        }

        for (Texture tex : mdtd) tex.dispose();
        for (Texture tex : dtd) tex.dispose();
        for (Texture tex : ldtd) tex.dispose();
        for (Texture tex : lua) tex.dispose();
        for (Texture tex : caccaydau) tex.dispose();
        hudRenderer.dispose();
        nhanVat.dispose();
    }
}
