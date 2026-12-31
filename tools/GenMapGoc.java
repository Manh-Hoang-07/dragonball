import java.io.*;
import java.nio.charset.StandardCharsets;
import java.nio.file.*;
import java.util.*;

public class GenMapGoc {
    static final String ROOT = "D:/Source/Dragonball/frontend/ngoc-rong-online/core/src/main/java/com/dang/dragonboy";
    static final String MAP_DIR = ROOT + "/xu_ly_map";
    static final String SCR_DIR = ROOT + "/giao_dien_trong";

    static class Spec {
        String cls, screen, name, key, planet, folder;
        int id;
        int[] xs; int[] rises;
        Spec(String cls, String screen, String name, String key, int id, String planet, String folder, int[] xs, int[] rises) {
            this.cls = cls; this.screen = screen; this.name = name; this.key = key;
            this.id = id; this.planet = planet; this.folder = folder; this.xs = xs; this.rises = rises;
        }
    }

    static final Spec[] MAPS = {
        new Spec("MapDoiHoaCucMoi", "ManHinhDoiHoaCucMoi", "Đồi Hoa Cúc Mới", "doihoacucmoi", 1001, "traidat", "doi_hoacuc_moi", new int[]{500, 1200, 1800}, new int[]{96, 192, 96}),
        new Spec("MapRungXanh", "ManHinhRungXanh", "Rừng Xanh", "rungxanh", 1002, "traidat", "rung_xanh", new int[]{640, 1600, 2100}, new int[]{96, 192, 96}),
        new Spec("MapDongCua", "ManHinhDongCua", "Động Cửa", "dongcua", 1003, "xayda", "dong_cua", new int[]{400, 1100, 1900}, new int[]{96, 192, 96}),
        new Spec("MapCaoNguyenXayda", "ManHinhCaoNguyenXayda", "Cao Nguyên Xayda", "caonguyenxayda", 1004, "xayda", "cao_nguyen_xayda", new int[]{700, 1500, 2100}, new int[]{96, 288, 96}),
        new Spec("MapBangNamek", "ManHinhBangNamek", "Băng Namek", "bangnamek", 1005, "namek", "bang_namek", new int[]{480, 1300, 2000}, new int[]{96, 192, 96}),
        new Spec("MapSonDongNamek", "ManHinhSonDongNamek", "Sơn Đồng Namek", "sondongnamek", 1006, "namek", "son_dong_namek", new int[]{600, 1400, 2050}, new int[]{96, 288, 96}),
        new Spec("MapDoiMoTraidat", "ManHinhDoiMoTraidat", "Đồi Mỏ Trái Đất", "doimotraidat", 1007, "traidat", "doi_mo_traidat", new int[]{520, 1250, 1950}, new int[]{96, 192, 96}),
        new Spec("MapRuongLua", "ManHinhRuongLua", "Ruộng Lúa", "ruonglua", 1008, "traidat", "ruong_lua", new int[]{450, 1150, 1850}, new int[]{96, 192, 96}),
        new Spec("MapSaMacXayda", "ManHinhSaMacXayda", "Sa Mạc Xayda", "samacxayda", 1009, "xayda", "sa_mac_xayda", new int[]{580, 1350, 2050}, new int[]{96, 192, 96}),
        new Spec("MapDoDongBang", "ManHinhDoDongBang", "Độ Đóng Băng", "dodongbang", 1010, "namek", "do_dong_bang", new int[]{500, 1250, 2000}, new int[]{96, 288, 96})
    };

    static String imageFile(Spec s, boolean sau) {
        return "map" + s.folder + (sau ? "sau" : "") + ".png";
    }

    static void write(String path, String content) throws Exception {
        Files.write(Paths.get(path), content.getBytes(StandardCharsets.UTF_8));
    }

    // Hitbox: segments follow rise profile. Image drawn at x=0, y=-38,
    // scaled w/2: world x = image x / 2, world ground y = 127 + rise/2
    // (BASE_TOP 1686: 970 - 1686/2 = 127, ha 2 hang so voi 175).
    // Segment tops match the first visible opaque tile in generated art.
    static String hitboxLines(Spec s) {
        StringBuilder sb = new StringBuilder();
        sb.append("        // Hitbox theo duong nang cua anh dat (draw tai 0,-38, w/2).\n");
        int prevX = 0;
        int prevRise = 0;
        for (int i = 0; i < s.xs.length; i++) {
            int nextX = (i + 1 < s.xs.length) ? s.xs[i + 1] : 2544;
            int segTop = 127 + s.rises[i] / 2;
            int width = (nextX - prevX) / 2;
            sb.append("        danhSachDat.add(new HitboxDat(").append(prevX / 2).append(", -38, ")
              .append(width).append(", ").append(segTop + 38).append(")); // yTop=").append(segTop).append("\n");
            prevX = nextX; prevRise = s.rises[i];
        }
        return sb.toString();
    }

    static String genMap(Spec s) {
        return "package com.dang.dragonboy.xu_ly_map;\n\n" +
            "import com.dang.dragonboy.xu_ly_map.npc.LoaiNPC;\n\n" +
            "public class " + s.cls + " extends MapCoBan {\n" +
            "    public " + s.cls + "() {\n" +
            "        this.mapId = " + s.id + ";\n" +
            "    }\n\n" +
            "    @Override\n" +
            "    public void taiDuLieuMap() {\n" +
            hitboxLines(s) +
            "        //npc\n" +
            "        //themNpc(\"admin\", LoaiNPC.NGUOI, 100, 200);\n" +
            "    }\n" +
            "    @Override\n" +
            "    public float getChieuRongMap() {\n" +
            "        return 2544f;\n" +
            "    }\n" +
            "    @Override\n" +
            "    public float getChieuCaoMap() {\n" +
            "        return 1000f;\n" +
            "    }\n" +
            "}\n";
    }

    // Screen modeled on ManHinhDoiHoaCuc: parallax sky/nui by planet,
    // foreground terrain + sau layer, NPC / multiplayer / HUD, exit left.
    static String genScreen(Spec s) {
        String base = "map/" + s.planet + "/" + s.folder + "/";
        String image = base + imageFile(s, false);
        String sauImage = base + imageFile(s, true);
        StringBuilder b = new StringBuilder();
        b.append("package com.dang.dragonboy.giao_dien_trong;\n\n");
        b.append("import com.badlogic.gdx.Input;\n");
        b.append("import com.badlogic.gdx.Screen;\n");
        b.append("import com.badlogic.gdx.Gdx;\n");
        b.append("import com.badlogic.gdx.graphics.Color;\n");
        b.append("import com.badlogic.gdx.graphics.GL20;\n");
        b.append("import com.badlogic.gdx.graphics.Texture;\n");
        b.append("import com.badlogic.gdx.graphics.g2d.TextureRegion;\n");
        b.append("import com.badlogic.gdx.graphics.g2d.BitmapFont;\n");
        b.append("import com.badlogic.gdx.graphics.g2d.GlyphLayout;\n");
        b.append("import com.badlogic.gdx.graphics.g2d.SpriteBatch;\n");
        b.append("import com.badlogic.gdx.graphics.g2d.freetype.FreeTypeFontGenerator;\n");
        b.append("import com.badlogic.gdx.graphics.glutils.ShapeRenderer;\n");
        b.append("import com.dang.dragonboy.du_lieu.DuLieuNguoiChoi;\n");
        b.append("import com.dang.dragonboy.du_lieu.State_Management;\n");
        b.append("import com.dang.dragonboy.giao_dien_ngoai.ManHinhSplash;\n");
        b.append("import com.dang.dragonboy.he_thong.Main;\n");
        b.append("import com.dang.dragonboy.he_thong.ThaoTac;\n");
        b.append("import com.dang.dragonboy.he_thong.ThongTinChuyenMap;\n");
        b.append("import com.dang.dragonboy.hien_thi.HUDRongThan;\n");
        b.append("import com.dang.dragonboy.hien_thi.SkillNhanVat;\n");
        b.append("import com.dang.dragonboy.hien_thi.VeHUD;\n");
        b.append("import com.dang.dragonboy.network.DTO.RongThanState;\n");
        b.append("import com.dang.dragonboy.nhan_vat.MultiplayerRenderer;\n");
        b.append("import com.dang.dragonboy.nhan_vat.NhanVat;\n");
        b.append("import com.dang.dragonboy.nhan_vat.NhanVatCauHinh;\n");
        b.append("import com.dang.dragonboy.nhan_vat.NhanVatXuLy;\n");
        b.append("import com.dang.dragonboy.websocket.GameSocket;\n");
        b.append("import com.dang.dragonboy.xu_ly_map.MapCoBan;\n");
        b.append("import com.dang.dragonboy.xu_ly_map.").append(s.cls).append(";\n");
        b.append("import com.dang.dragonboy.hien_thi.QuanLyCamera;\n");
        b.append("import com.dang.dragonboy.xu_ly_map.MapLangAru;\n");
        b.append("import com.dang.dragonboy.xu_ly_map.npc.Npc;\n");
        b.append("import com.dang.dragonboy.xu_ly_map.npc.NpcOffset;\n");
        b.append("import com.dang.dragonboy.xu_ly_map.npc.NpcTaiAnh;\n\n");
        b.append("import java.util.List;\n");
        b.append("import java.util.Map;\n\n\n");
        b.append("public class ").append(s.screen).append(" implements Screen {\n");
        b.append("    private Main game;\n");
        b.append("    public static final String MAP_NAME = \"").append(s.name).append("\";\n");
        b.append("    private ShapeRenderer shapeRenderer;\n");
        b.append("    private ThongTinChuyenMap thongtin;\n");
        b.append("    private SpriteBatch batch;\n");
        b.append("    private BitmapFont fontDauThan;\n");
        b.append("    private GlyphLayout layout;\n");
        b.append("    private float thoiGianTichLuy = 0;\n");
        b.append("    private NhanVat nhanVat;\n");
        b.append("    private VeHUD hud;\n");
        b.append("    private QuanLyCamera camManager;\n");
        b.append("    private float rongMap, caoMap;\n\n");
        b.append("    private Texture mapImage, mapImageSau;\n");
        b.append("    private Texture sky, nuixa, nui, nuicay, nuithap;\n");
        b.append("    private Texture light;\n");
        b.append("    private Texture khoi;\n");
        b.append("    private float scrollX_khoi = 0, scrollX_khoi1 = 0;\n\n");
        b.append("    static MapCoBan map, mapLangAru;\n");
        b.append("    private List<Npc> danhSachNpc;\n");
        b.append("    private Map<String, NpcTaiAnh> npcTaiAnhMap;\n\n");

        b.append("    public ").append(s.screen).append("(Main game, ThongTinChuyenMap thongtin) {\n");
        b.append("        this.game = game;\n");
        b.append("        this.thongtin = thongtin;\n");
        b.append("        shapeRenderer = new ShapeRenderer();\n");
        b.append("        batch = new SpriteBatch();\n");
        b.append("        layout = new GlyphLayout();\n");
        b.append("        if (thongtin != null) {\n");
        b.append("            if (\"").append(s.key).append("\".equals(thongtin.mapTruoc) || \"langaru\".equals(thongtin.mapTruoc)) {\n");
        b.append("                thongtin.nhanVat.datToaDo(5, 175);\n");
        b.append("                if (thongtin.hud.getDuLieuNguoiChoi().coDeTu()) {\n");
        b.append("                    thongtin.hud.getDuLieuNguoiChoi().deTu.datToaDo(5 + (thongtin.nhanVat.getFlipX() ? 50f : -50f), 175);\n");
        b.append("                }\n");
        b.append("                mapLangAru = thongtin.mapTr;\n");
        b.append("                GameSocket.guiSetMap(\"Làng Aru\", \"").append(s.name).append("\", thongtin.nhanVat);\n");
        b.append("            }\n");
        b.append("            nhanVat = thongtin.nhanVat;\n");
        b.append("            hud = thongtin.hud;\n");
        b.append("            camManager = thongtin.camManager;\n");
        b.append("            if (thongtin.mapSau == null) {\n");
        b.append("                map = new ").append(s.cls).append("();\n");
        b.append("                map.khoiTao(new Runnable() {\n");
        b.append("                    @Override\n");
        b.append("                    public void run() {\n");
        b.append("                        ").append(s.screen).append(".this.danhSachNpc = map.LayDanhSachNpc();\n");
        b.append("                        ").append(s.screen).append(".this.npcTaiAnhMap = map.getNpcTaiAnhMap();\n");
        b.append("                        for (Npc npc : danhSachNpc) {\n");
        b.append("                            NpcTaiAnh taiAnhNpc = npcTaiAnhMap.get(npc.getTen());\n");
        b.append("                            NpcOffset offsetNpc = map.getNpcOffset(npc.getTen());\n");
        b.append("                            npc.setNpcTaiAnh(taiAnhNpc);\n");
        b.append("                            npc.setNpcOffset(offsetNpc);\n");
        b.append("                            npc.setNhanVat(nhanVat);\n");
        b.append("                        }\n");
        b.append("                    }\n");
        b.append("                });\n");
        b.append("            } else {\n");
        b.append("                map = thongtin.mapSau;\n");
        b.append("                this.danhSachNpc = map.LayDanhSachNpc();\n");
        b.append("                this.npcTaiAnhMap = map.getNpcTaiAnhMap();\n");
        b.append("                for (Npc npc : danhSachNpc) {\n");
        b.append("                    NpcTaiAnh taiAnhNpc = npcTaiAnhMap.get(npc.getTen());\n");
        b.append("                    NpcOffset offsetNpc = map.getNpcOffset(npc.getTen());\n");
        b.append("                    npc.setNpcTaiAnh(taiAnhNpc);\n");
        b.append("                    npc.setNpcOffset(offsetNpc);\n");
        b.append("                    npc.setNhanVat(nhanVat);\n");
        b.append("                }\n");
        b.append("            }\n");
        b.append("            this.rongMap = map.getChieuRongMap();\n");
        b.append("            this.caoMap = map.getChieuCaoMap();\n");
        b.append("            this.hud.mapHienTai = map;\n");
        b.append("        } else {\n");
        b.append("            hud = new VeHUD(layout);\n");
        b.append("            camManager = new QuanLyCamera();\n");
        b.append("            NhanVatCauHinh config = Doi_avt_ao_quan(State_Management.getUserResponse().hanhTinh, State_Management.getUserResponse().nhanVat + \"_base\", \"set_base\", \"set_base\");\n");
        b.append("            NhanVat haidang = new NhanVat(\n");
        b.append("                State_Management.getUserResponse().x, State_Management.getUserResponse().y,\n");
        b.append("                config.dau_dung, config.dau_chay,\n");
        b.append("                config.than_dung, config.than_nhay, config.than_roi, config.than_chay,\n");
        b.append("                config.chan_dung, config.chan_nhay, config.chan_roi, config.chan_chay,\n");
        b.append("                config.than_bay, config.chan_bay,\n");
        b.append("                config.chan_gong, config.than_thu,\n");
        b.append("                config.lechMap,\n");
        b.append("                config.avt,\n");
        b.append("                null, null, null, null, null, null, null, null,\n");
        b.append("                1,\n");
        b.append("                State_Management.getUserResponse().hanhTinh, State_Management.getUserResponse().nhanVat\n");
        b.append("            );\n");
        b.append("            nhanVat = haidang;\n");
        b.append("            nhanVat.setTen(State_Management.getUserResponse().gameName);\n");
        b.append("            hud.setNhanVat(nhanVat);\n");
        b.append("            hud.setCamera(camManager);\n");
        b.append("            nhanVat.setHUD(hud);\n");
        b.append("            hud.setSkillIcons(loadSkillIcons(\"xayda\"));\n");
        b.append("            int[] capSkill = new int[9];\n");
        b.append("            for (int i = 0; i < 9; i++) {\n");
        b.append("                capSkill[i] = nhanVat.getCapSkill(i + 1);\n");
        b.append("            }\n");
        b.append("            String[] tenSkill = new String[9];\n");
        b.append("            for (int i = 0; i < 9; i++) {\n");
        b.append("                tenSkill[i] = nhanVat.getTenSkill(i + 1, \"xayda\");\n");
        b.append("            }\n");
        b.append("            String[][] motaSkill = new String[9][];\n");
        b.append("            for (int i = 0; i < 9; i++) {\n");
        b.append("                motaSkill[i] = nhanVat.getMotaSkill(i + 1, \"xayda\");\n");
        b.append("            }\n");
        b.append("            DuLieuNguoiChoi duLieu = new DuLieuNguoiChoi(\n");
        b.append("                nhanVat.getTen(),\n");
        b.append("                nhanVat.getSucManh(),\n");
        b.append("                nhanVat.getTheLuc(),\n");
        b.append("                nhanVat.getHpHienTai(), nhanVat.getHpToiDa(), nhanVat.getHpGoc(),\n");
        b.append("                nhanVat.getKiHienTai(), nhanVat.getKiToiDa(), nhanVat.getKiGoc(),\n");
        b.append("                nhanVat.getSucDanhGoc(), nhanVat.getGiapGoc(),\n");
        b.append("                nhanVat.getSucDanhNhanVat(), nhanVat.getGiapNhanVat(),\n");
        b.append("                nhanVat.getChiMangGoc(), nhanVat.getChiMangNhanVat(),\n");
        b.append("                nhanVat.getSatThuongChiMang(),\n");
        b.append("                nhanVat.getTiemNangNhanVat(), nhanVat.getDiemSoiDongNhanVat(),\n");
        b.append("                nhanVat.getSoDauThan(),\n");
        b.append("                nhanVat.getVang(),\n");
        b.append("                nhanVat.getNgoc(),\n");
        b.append("                nhanVat.getCapBac(),\n");
        b.append("                capSkill, tenSkill, motaSkill,\n");
        b.append("                nhanVat.getCapcaydau(),\n");
        b.append("                nhanVat.getGiamSatThuongNhanVat()\n");
        b.append("            );\n");
        b.append("            hud.setDuLieuNguoiChoi(duLieu);\n");
        b.append("            map = new ").append(s.cls).append("();\n");
        b.append("            map.khoiTao(new Runnable() {\n");
        b.append("                @Override\n");
        b.append("                public void run() {\n");
        b.append("                    ").append(s.screen).append(".this.danhSachNpc = map.LayDanhSachNpc();\n");
        b.append("                    ").append(s.screen).append(".this.npcTaiAnhMap = map.getNpcTaiAnhMap();\n");
        b.append("                    for (Npc npc : danhSachNpc) {\n");
        b.append("                        NpcTaiAnh taiAnhNpc = npcTaiAnhMap.get(npc.getTen());\n");
        b.append("                        NpcOffset offsetNpc = map.getNpcOffset(npc.getTen());\n");
        b.append("                        npc.setNpcTaiAnh(taiAnhNpc);\n");
        b.append("                        npc.setNpcOffset(offsetNpc);\n");
        b.append("                        npc.setNhanVat(nhanVat);\n");
        b.append("                    }\n");
        b.append("                }\n");
        b.append("            });\n");
        b.append("            this.rongMap = map.getChieuRongMap();\n");
        b.append("            this.caoMap = map.getChieuCaoMap();\n");
        b.append("            this.hud.mapHienTai = map;\n");
        b.append("        }\n");
        b.append("    }\n\n");

        b.append("    @Override\n");
        b.append("    public void show() {\n");
        b.append("        Gdx.input.setInputProcessor(new ThaoTac(nhanVat, hud, camManager));\n");
        b.append("        FreeTypeFontGenerator generator2 = new FreeTypeFontGenerator(Gdx.files.internal(\"font/fontchinh.ttf\"));\n");
        b.append("        FreeTypeFontGenerator.FreeTypeFontParameter param2 = new FreeTypeFontGenerator.FreeTypeFontParameter();\n");
        b.append("        param2.minFilter = com.badlogic.gdx.graphics.Texture.TextureFilter.Linear;\n");
        b.append("        param2.magFilter = com.badlogic.gdx.graphics.Texture.TextureFilter.Linear;\n");
        b.append("        param2.characters = FreeTypeFontGenerator.DEFAULT_CHARS +\n");
        b.append("            \"ăậâấốỐđêôơưáàảãạéèẻẽẹíìịóòỏõọúùủũụĂÂĐÊÔƠƯÁÀẢÃẠÉÈẺẼẸÍÌỊÓÒỎÕỌÚÙỦŨỤ ớ ồ ầ\";\n");
        b.append("        param2.size = 22;\n");
        b.append("        param2.color = Color.WHITE;\n");
        b.append("        param2.borderWidth = 1f;\n");
        b.append("        param2.borderColor = new Color(0.4f, 0.4f, 0.4f, 1f);\n");
        b.append("        fontDauThan = generator2.generateFont(param2);\n");
        b.append("        generator2.dispose();\n\n");
        b.append("        // Seamless strip: 1 dai = anh goc + ban lat ngang (SeamlessStrip.cs).\n");
        b.append("        // Lap dai la khong con duong noi o bien, ve gap doi o goc.\n");
        b.append("        sky = new Texture(\"hud/giaodienngoai/").append(s.planet).append("/sky_").append(s.planet).append("_seamless.png\");\n");
        b.append("        nuixa = new Texture(\"hud/giaodienngoai/").append(s.planet).append("/nuixa_").append(s.planet).append("_seamless.png\");\n");
        b.append("        nui = new Texture(\"hud/giaodienngoai/").append(s.planet).append("/nui_").append(s.planet).append("_seamless.png\");\n");
        b.append("        nuicay = new Texture(\"hud/giaodienngoai/").append(s.planet).append("/nuicay_").append(s.planet).append("_seamless.png\");\n");
        b.append("        nuithap = new Texture(\"hud/giaodienngoai/").append(s.planet).append("/nuithap_").append(s.planet).append("_seamless.png\");\n");
        b.append("        mapImage = new Texture(\"").append(image).append("\");\n");
        b.append("        mapImageSau = new Texture(\"").append(sauImage).append("\");\n");
        b.append("        light = new Texture(\"hieuung/hieuungmap/light.png\");\n");
        b.append("        khoi = new Texture(\"hieuung/hieuungmap/khoimay_seamless.png\");\n\n");
        b.append("        nhanVat.setDanhSachDat(map.LayDanhSachDat());\n");
        b.append("        nhanVat.setGioiHanToaDo(map.getChieuRongMap(), map.getChieuCaoMap(), 5, 0);\n");
        b.append("    }\n\n");

        b.append("    @Override\n");
        b.append("    public void render(float delta) {\n");
        b.append("        Gdx.gl.glClearColor(0, 0, 0, 1);\n");
        b.append("        Gdx.gl.glClear(GL20.GL_COLOR_BUFFER_BIT);\n");
        b.append("        thoiGianTichLuy += delta * 15f;\n");
        b.append("        if (thoiGianTichLuy > 1_000_000f) thoiGianTichLuy = 0f;\n");
        b.append("        camManager.updateMainCamera(nhanVat.getX(), nhanVat.getY(), rongMap, caoMap, 0, 38 + 96);\n");
        b.append("        nhanVat.capNhat();\n");
        b.append("        float camOffsetY = camManager.getOffsetY();\n");
        b.append("        float camOffsetX = camManager.getOffsetX();\n\n");
        b.append("        shapeRenderer.setProjectionMatrix(camManager.camera.combined);\n");
        b.append("        shapeRenderer.setColor(5 / 255f, 194 / 255f, 168 / 255f, 1);\n");
        b.append("        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);\n");
        b.append("        shapeRenderer.setColor(25 / 255f, 176 / 255f, 248 / 255f, 1);\n");
        b.append("        shapeRenderer.rect(0, 300 + camOffsetY, 3000, 800);\n");
        b.append("        shapeRenderer.end();\n\n");
        b.append("        camManager.viewport.apply();\n");
        b.append("        batch.setProjectionMatrix(camManager.camera.combined);\n");
        b.append("        batch.begin();\n");
        b.append("        // Layer 1: Sky + nuixa (dung y het ManHinhLangAru/DoiHoaCuc:\n");
        b.append("        // skyY=310, dai seamless 510x150. Phia tren 460..610 van la rect xanh\n");
        b.append("        // (25,176,248) nhu ban goc, khong them hang sky thu 2).\n");
        b.append("        for (int i = 0; i < 6; i++) {\n");
        b.append("            float skyY = 310 + camOffsetY * 0.95f;\n");
        b.append("            batch.draw(sky, i * 510 + camOffsetX * 0.98f, skyY, 510, 150);\n");
        b.append("            batch.draw(nuixa, i * 510 + camOffsetX * 0.98f, skyY, 510, 150);\n");
        b.append("        }\n");
        b.append("        // Layer 2: Nui\n");
        b.append("        for (int i = 0; i < 4; i++) {\n");
        b.append("            float nuiY = 280 + camOffsetY * 0.85f;\n");
        b.append("            batch.draw(nui, i * 1020 + camOffsetX * 0.95f, nuiY, 1020, 170);\n");
        b.append("        }\n");
        b.append("        // Layer 3: Nuicay\n");
        b.append("        for (int i = 0; i < 5; i++) {\n");
        b.append("            float nuicayY = 200 + camOffsetY * 0.75f;\n");
        b.append("            batch.draw(nuicay, i * 680 + camOffsetX * 0.9f, nuicayY, 680, 190);\n");
        b.append("        }\n");
        b.append("        batch.end();\n");
        b.append("        float nuiY = 200 + camOffsetY * 0.75f; // Y cua anh nuicay\n");
        b.append("        shapeRenderer.setColor(22f / 255f, 118f / 255f, 21f / 255f, 1f);\n");
        b.append("        shapeRenderer.setProjectionMatrix(camManager.camera.combined);\n");
        b.append("        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);\n");
        b.append("        shapeRenderer.rect(0, nuiY - 100, 3000, 100); // nam ngay duoi anh\n");
        b.append("        shapeRenderer.end();\n");
        b.append("        batch.begin();\n");
        b.append("        for (int i = 0; i < 5; i++) {\n");
        b.append("            float nuithapY = 130 + camOffsetY * 0.5f;\n");
        b.append("            batch.draw(nuithap, i * 680 + camOffsetX * 0.8f, nuithapY, 680, 190);\n");
        b.append("        }\n");
        b.append("        batch.end();\n");
        b.append("        float nuiTY = 130 + camOffsetY * 0.5f; // Y cua anh nuithap\n");
        b.append("        shapeRenderer.setColor(23f / 255f, 94f / 255f, 28f / 255f, 1f);\n");
        b.append("        shapeRenderer.setProjectionMatrix(camManager.camera.combined);\n");
        b.append("        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);\n");
        b.append("        shapeRenderer.rect(0, nuiTY - 500, 3000, 500); // nam ngay duoi anh\n");
        b.append("        shapeRenderer.end();\n");
        b.append("        batch.begin();\n");
        b.append("        batch.end();\n\n");
        b.append("        MapToi.veMapToi(shapeRenderer, camManager, MAP_NAME);\n");
        b.append("        batch.begin();\n\n");
        b.append("        batch.draw(mapImage, 0, -38, mapImage.getWidth() / 2f, mapImage.getHeight() / 2f);\n");
        b.append("        for (int i = 0; i < 3; i++) {\n");
        b.append("            batch.draw(light, 150 + i * (600 * 1.1f + 180), 515, 600 * 1.1f, 500 * 1.1f);\n");
        b.append("        }\n\n");
        b.append("        if (danhSachNpc != null) {\n");
        b.append("            for (int i = 0; i < danhSachNpc.size(); i++) {\n");
        b.append("                danhSachNpc.get(i).checkClick(nhanVat.x_check_npc, nhanVat.y_check_npc);\n");
        b.append("                danhSachNpc.get(i).ve(batch, thoiGianTichLuy);\n");
        b.append("            }\n");
        b.append("            map.capNhatNpc();\n");
        b.append("        }\n\n");
        b.append("        MapToi.veRongThan(batch, MAP_NAME);\n\n");
        b.append("        MultiplayerRenderer.render(batch, thoiGianTichLuy, hud);\n");
        b.append("        com.dang.dragonboy.quai.MonsterRenderer.render(batch, hud.font, thoiGianTichLuy);\n");
        b.append("        nhanVat.ve(batch, thoiGianTichLuy);\n");
        b.append("        com.dang.dragonboy.quai.HieuUngDanh.ve(batch);\n");
        b.append("        boolean duocVeDiemCanDen = true;\n");
        b.append("        if (danhSachNpc != null) {\n");
        b.append("            for (Npc npc : danhSachNpc) {\n");
        b.append("                if (npc.dangClickNpc) {\n");
        b.append("                    duocVeDiemCanDen = false;\n");
        b.append("                }\n");
        b.append("            }\n");
        b.append("        }\n");
        b.append("        if (duocVeDiemCanDen) {\n");
        b.append("            nhanVat.veDiemCanDen(batch);\n");
        b.append("        }\n\n");
        b.append("        batch.draw(mapImageSau, 0, -38, mapImageSau.getWidth() / 2f, mapImageSau.getHeight() / 2f);\n");
        b.append("        batch.end();\n\n");
        b.append("        renderCacMap();\n");
        b.append("        setLaiToaDoNhanVat();\n");
        b.append("        checkQuaMap();\n\n");
        b.append("        batch.begin();\n");
        b.append("        scrollX_khoi -= 40 * delta;\n");
        b.append("        scrollX_khoi1 -= 45 * delta;\n");
        b.append("        if (scrollX_khoi <= -574) scrollX_khoi += 574;\n");
        b.append("        if (scrollX_khoi1 <= -574) scrollX_khoi1 += 574;\n");
        b.append("        for (int i = 0; i < 7; i++) {\n");
        b.append("            batch.draw(khoi, i * 574 + scrollX_khoi, -38, 574, 178);\n");
        b.append("            batch.draw(khoi, -10 + i * 574 + scrollX_khoi1, -38, 574, 198);\n");
        b.append("        }\n");
        b.append("        batch.end();\n\n");
        b.append("        camManager.uiViewport.apply();\n");
        b.append("        batch.setProjectionMatrix(camManager.uiCamera.combined);\n");
        b.append("        batch.begin();\n");
        b.append("        hud.update(delta);\n");
        b.append("        hud.render(batch);\n");
        b.append("        batch.end();\n");
        b.append("    }\n\n");

        b.append("    public void renderCacMap() {\n");
        b.append("        float xLangAru = 10;\n");
        b.append("        if (nhanVat.getX() > xLangAru - 150 && nhanVat.getX() < xLangAru - 150 + 450) {\n");
        b.append("            shapeRenderer.setProjectionMatrix(camManager.camera.combined);\n");
        b.append("            Gdx.gl.glEnable(GL20.GL_BLEND);\n");
        b.append("            shapeRenderer.setColor(0f, 0f, 0f, 0.5f);\n");
        b.append("            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);\n");
        b.append("            shapeRenderer.rect(xLangAru, 300, 230, 60);\n");
        b.append("            shapeRenderer.end();\n");
        b.append("            batch.begin();\n");
        b.append("            layout.setText(fontDauThan, \"Làng Aru\");\n");
        b.append("            fontDauThan.draw(batch, layout, xLangAru + (230 - layout.width) / 2f, 250 + 65 + 20);\n");
        b.append("            batch.end();\n");
        b.append("        }\n");
        b.append("    }\n");
        b.append("    public void setLaiToaDoNhanVat() {\n");
        b.append("        if (nhanVat.getX() < 100 && nhanVat.getY() < 300) {\n");
        b.append("            nhanVat.setGioiHanToaDo(rongMap, caoMap, -200, 0);\n");
        b.append("        } else {\n");
        b.append("            nhanVat.setGioiHanToaDo(rongMap, caoMap, 5, 0);\n");
        b.append("        }\n");
        b.append("    }\n\n");
        b.append("    public void checkQuaMap() {\n");
        b.append("        if (nhanVat.getX() < -5 - nhanVat.getRong() && nhanVat.getY() < 300) {\n");
        b.append("            ThongTinChuyenMap info = new ThongTinChuyenMap(hud.getDuLieuNguoiChoi(), nhanVat, \"").append(s.key).append("\", hud, camManager, map, mapLangAru);\n");
        b.append("            game.setScreen(new ManHinhSplash(game, new ManHinhLangAru(game, info)));\n");
        b.append("        }\n");
        b.append("    }\n\n");
        b.append("    private NhanVatCauHinh Doicaitrang(String TenCaiTrang) {\n");
        b.append("        return NhanVatXuLy.xuly_id(\"caitrang_\" + TenCaiTrang);\n");
        b.append("    }\n");
        b.append("    private NhanVatCauHinh Doi_avt_ao_quan(String HanhTinh, String TenAvatar, String ao, String quan) {\n");
        b.append("        return NhanVatXuLy.xuly_id(\"avatar_\" + HanhTinh + \"+\" + TenAvatar + \"+\" + ao + \"+\" + quan);\n");
        b.append("    }\n\n");
        b.append("    private SkillNhanVat[] loadSkillIcons(String hanhTinh) {\n");
        b.append("        SkillNhanVat[] skillIcons = new SkillNhanVat[9];\n");
        b.append("        for (int i = 0; i < 9; i++) {\n");
        b.append("            String path = \"kynang/iconkynang/\" + hanhTinh + \"/skill\" + (i + 1) + \"_\" + hanhTinh.toLowerCase() + \".png\";\n");
        b.append("            skillIcons[i] = new SkillNhanVat(path);\n");
        b.append("        }\n");
        b.append("        return skillIcons;\n");
        b.append("    }\n\n");
        b.append("    @Override public void resize(int width, int height) {\n");
        b.append("        camManager.resize(width, height);\n");
        b.append("    }\n");
        b.append("    @Override public void pause() {}\n");
        b.append("    @Override public void resume() {}\n");
        b.append("    @Override public void hide() {}\n\n");
        b.append("    @Override\n");
        b.append("    public void dispose() {\n");
        b.append("        batch.dispose();\n");
        b.append("        if (mapImage != null) mapImage.dispose();\n");
        b.append("        if (mapImageSau != null) mapImageSau.dispose();\n");
        b.append("        if (sky != null) sky.dispose();\n");
        b.append("        if (nuixa != null) nuixa.dispose();\n");
        b.append("        if (nui != null) nui.dispose();\n");
        b.append("        if (nuicay != null) nuicay.dispose();\n");
        b.append("        if (nuithap != null) nuithap.dispose();\n");
        b.append("        if (light != null) light.dispose();\n");
        b.append("        if (khoi != null) khoi.dispose();\n");
        b.append("    }\n");
        b.append("}\n");
        return b.toString();
    }

    public static void main(String[] args) throws Exception {
        for (Spec s : MAPS) {
            write(MAP_DIR + "/" + s.cls + ".java", genMap(s));
            write(SCR_DIR + "/" + s.screen + ".java", genScreen(s));
            System.out.println("OK " + s.cls + " / " + s.screen + " (" + s.id + " " + s.name + ")");
        }
    }
}
