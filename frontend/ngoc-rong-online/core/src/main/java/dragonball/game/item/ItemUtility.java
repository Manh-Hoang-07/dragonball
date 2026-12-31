package dragonball.game.item;
import dragonball.game.item.ItemType;
import dragonball.game.item.Item;
import dragonball.game.item.ItemUtility;

import java.util.*;
import com.badlogic.gdx.Gdx;

public class ItemUtility {

    private static final Map<ItemType, String> MOTA_ITEM;
    static {
        MOTA_ITEM = new HashMap<ItemType, String>();
        MOTA_ITEM.put(ItemType.AO, "Giúp giảm sát thương");
        MOTA_ITEM.put(ItemType.QUAN, "Giúp tăng HP");
        MOTA_ITEM.put(ItemType.GANG, "Giúp tăng sức đánh");
        MOTA_ITEM.put(ItemType.GIAY, "Giúp tăng MP");
        MOTA_ITEM.put(ItemType.RADA, "Giúp tăng Chí Mạng");
    }

    private static final Map<String, Map<ItemType, int[]>> CHISO_ITEM = new HashMap<String, Map<ItemType, int[]>>();
    private static final Map<String, Map<ItemType, Long>> SMYC_ITEM = new HashMap<String, Map<ItemType, Long>>();

    private static final class ItemInfo {
        final String id;
        final ItemType loai;
        final String hanhTinh;

        ItemInfo(String id, ItemType loai, String hanhTinh) {
            this.id = id;
            this.loai = loai;
            this.hanhTinh = hanhTinh;
        }

        String id() { return id; }
        ItemType loai() { return loai; }
        String hanhTinh() { return hanhTinh; }
    }
    private static final Map<String, ItemInfo> TEN_TO_INFO = new HashMap<String, ItemInfo>();

    static {
        // ===== CHISO & SMYC =====
        Map<ItemType, int[]> chiSoSetCam = new HashMap<ItemType, int[]>();
        chiSoSetCam.put(ItemType.AO, new int[]{0,0,0,0,10,0,0,0,0,0,0,0,0});
        chiSoSetCam.put(ItemType.QUAN, new int[]{0,0,0,0,0,0,0,0,0,5000,0,0,0});
        chiSoSetCam.put(ItemType.GANG, new int[]{0,0,0,0,0,0,0,0,0,0,0,10,0});
        chiSoSetCam.put(ItemType.GIAY, new int[]{0,0,0,0,0,0,0,0,0,0,200,0,0});
        CHISO_ITEM.put("traidat:set_cam", chiSoSetCam);
        Map<ItemType, Long> smycSetCam = new HashMap<ItemType, Long>();
        smycSetCam.put(ItemType.AO, 150_000L);
        smycSetCam.put(ItemType.QUAN, 200_000L);
        smycSetCam.put(ItemType.GANG, 180_000L);
        smycSetCam.put(ItemType.GIAY, 175_000L);
        SMYC_ITEM.put("traidat:set_cam", smycSetCam);

        // ===== TEN_TO_INFO =====

        // Đồ thường
        TEN_TO_INFO.put("Áo võ kame",   new ItemInfo("set_cam", ItemType.AO,   "traidat"));
        TEN_TO_INFO.put("Quần võ kame", new ItemInfo("set_cam", ItemType.QUAN, "traidat"));
        TEN_TO_INFO.put("Găng võ kame", new ItemInfo("set_cam", ItemType.GANG, "traidat"));
        TEN_TO_INFO.put("Giày võ kame", new ItemInfo("set_cam", ItemType.GIAY, "traidat"));
        TEN_TO_INFO.put("Rada cấp 1",   new ItemInfo("rada1",   ItemType.RADA, "all"));

        // Bông tai
        TEN_TO_INFO.put("Bông tai Porata",       new ItemInfo("bongtaic1", ItemType.BONGTAI, "all"));
        TEN_TO_INFO.put("Bông tai Porata Cấp 2", new ItemInfo("bongtaic2", ItemType.BONGTAI, "all"));
        TEN_TO_INFO.put("Bông tai Porata Cấp 3", new ItemInfo("bongtaic3", ItemType.BONGTAI, "all"));

        // Giáp luyện tập
        TEN_TO_INFO.put("Giáp luyện tập cấp 1", new ItemInfo("gltc1", ItemType.GIAPLUYENTAP, "all"));
        TEN_TO_INFO.put("Giáp luyện tập cấp 3", new ItemInfo("gltc3", ItemType.GIAPLUYENTAP, "all"));

        // Đeo lưng
        TEN_TO_INFO.put("Lưỡi Hái Thời Không", new ItemInfo("luoi_hai",        ItemType.DEOLUNG, "all"));
        TEN_TO_INFO.put("Cánh Dơi Dracula",     new ItemInfo("canh_doi",        ItemType.DEOLUNG, "all"));
        TEN_TO_INFO.put("Cánh Ác Quỷ",          new ItemInfo("canh_ac_quy",     ItemType.DEOLUNG, "all"));
        TEN_TO_INFO.put("Kiếm Thánh Z",         new ItemInfo("kiem",            ItemType.DEOLUNG, "all"));
        TEN_TO_INFO.put("Bó Hoa Hồng",          new ItemInfo("hoa",             ItemType.DEOLUNG, "all"));
        TEN_TO_INFO.put("Cánh Thiên Sứ",        new ItemInfo("canh_thien_su",   ItemType.DEOLUNG, "all"));
        TEN_TO_INFO.put("Cánh Thiên Thần",      new ItemInfo("canh_thien_than", ItemType.DEOLUNG, "all"));
        TEN_TO_INFO.put("Gậy Như Ý",            new ItemInfo("gay_nhu_y",       ItemType.DEOLUNG, "all"));
        TEN_TO_INFO.put("Lưỡi Hái VIP",         new ItemInfo("kiem_vip",        ItemType.DEOLUNG, "all"));
        TEN_TO_INFO.put("Dao Thời Không",        new ItemInfo("dao",             ItemType.DEOLUNG, "all"));

        // Huy hiệu
        TEN_TO_INFO.put("Huy hiệu Thiên Tử",             new ItemInfo("thien_tu",           ItemType.HUYHIEU, "all"));
        TEN_TO_INFO.put("Huy hiệu Trùm cuối",            new ItemInfo("trum_cuoi",          ItemType.HUYHIEU, "all"));
        TEN_TO_INFO.put("Huy hiệu Tối Thượng Trái Đất",  new ItemInfo("traidat_toi_thuong", ItemType.HUYHIEU, "all"));
        TEN_TO_INFO.put("Huy hiệu Tối Thượng Saiyan",    new ItemInfo("xayda_toi_thuong",   ItemType.HUYHIEU, "all"));

        // Aura
        TEN_TO_INFO.put("Aura Long Hồn Thượng Giới", new ItemInfo("tan_hon_rong_namek", ItemType.AURA, "all"));
        TEN_TO_INFO.put("Aura Tiểu Đội Trưởng",      new ItemInfo("tieu_doi_truong",    ItemType.AURA, "all"));

        // Cải trang
        TEN_TO_INFO.put("Cải trang Black Goku",        new ItemInfo("goku_black",      ItemType.CAITRANG, "all"));
        TEN_TO_INFO.put("Cải trang Super Black Goku",  new ItemInfo("goku_black_rose", ItemType.CAITRANG, "all"));
        TEN_TO_INFO.put("Cải trang Gohan Beast",       new ItemInfo("gohan_beast",     ItemType.CAITRANG, "all"));
        TEN_TO_INFO.put("Cải trang Broly",             new ItemInfo("broly_lssj",      ItemType.CAITRANG, "all"));
        TEN_TO_INFO.put("Cải trang Hộ Pháp Dạ Xoa",   new ItemInfo("xiao",            ItemType.CAITRANG, "all"));
        TEN_TO_INFO.put("Cải trang tiểu thư Kamisato", new ItemInfo("ayaka",           ItemType.CAITRANG, "all"));

        // Van bay
        TEN_TO_INFO.put("Thú cưỡi cực VIP", new ItemInfo("phuong_hoang_lua", ItemType.VANBAY, "all"));

        // Vé quay
        TEN_TO_INFO.put("Vé quay Rồng Thần", new ItemInfo("ve_quay_npc_haidang", ItemType.VE_QUAY_NPC_HAIDANG, "all"));

        // Phụ trợ
        TEN_TO_INFO.put("Sinh lực",    new ItemInfo("hp",          ItemType.PHUTRO, "all"));
        TEN_TO_INFO.put("Cường công",  new ItemInfo("dame",        ItemType.PHUTRO, "all"));
        TEN_TO_INFO.put("Linh khí",    new ItemInfo("ki",          ItemType.PHUTRO, "all"));
        TEN_TO_INFO.put("Bổ huyết",    new ItemInfo("bo_huyet",    ItemType.PHUTRO, "all"));
        TEN_TO_INFO.put("Bổ khí",      new ItemInfo("bo_khi",      ItemType.PHUTRO, "all"));
        TEN_TO_INFO.put("Cuồng nộ",    new ItemInfo("cuong_no",    ItemType.PHUTRO, "all"));
        TEN_TO_INFO.put("Giáp xên bọ hung", new ItemInfo("giap_xen", ItemType.PHUTRO, "all"));
        TEN_TO_INFO.put("Trứng đệ tử", new ItemInfo("trung_de_tu", ItemType.PHUTRO, "all"));

        // Nâng skill
        TEN_TO_INFO.put("Nâng Cấp Hóa Khỉ Khổng lồ",  new ItemInfo("khi",           ItemType.NANGSKILL, "all"));
        TEN_TO_INFO.put("Nâng Cấp Kỹ Năng Huýt Sáo",   new ItemInfo("huytsao",       ItemType.NANGSKILL, "all"));
        TEN_TO_INFO.put("Nâng Cấp Tái Tạo Năng Lượng",  new ItemInfo("ttnl",          ItemType.NANGSKILL, "all"));
        TEN_TO_INFO.put("Nâng cấp Biến Hình Đệ Tử",     new ItemInfo("skill4_de_khi", ItemType.NANGSKILL, "all"));
        TEN_TO_INFO.put("Nâng Cấp Kỹ Năng 1 Đệ Tử",    new ItemInfo("skill1_de",     ItemType.NANGSKILL, "all"));
        TEN_TO_INFO.put("Nâng Cấp Kỹ Năng 2 Đệ Tử",    new ItemInfo("skill2_de",     ItemType.NANGSKILL, "all"));
        TEN_TO_INFO.put("Nâng Cấp Kỹ Năng 3 Đệ Tử",    new ItemInfo("skill3_de",     ItemType.NANGSKILL, "all"));
        TEN_TO_INFO.put("Nâng Cấp Kỹ Năng 4 Đệ Tử",    new ItemInfo("skill4_de",     ItemType.NANGSKILL, "all"));

        // Ngọc rồng thường
        for (int i = 1; i <= 7; i++) {
            TEN_TO_INFO.put("Ngọc rồng " + i + " sao", new ItemInfo("nr"+i+"s", ItemType.NGOCRONG, "all"));
        }
        // Ngọc rồng đen
        for (int i = 1; i <= 7; i++) {
            TEN_TO_INFO.put("Ngọc rồng đen " + i + " sao", new ItemInfo("nr"+i+"sd", ItemType.NGOCRONG, "all"));
        }
    }

    // ===== METHODS =====

    private static <V> Map<ItemType, V> chiSoCuaKey(Map<String, Map<ItemType, V>> bang, String key) {
        Map<ItemType, V> ketQua = bang.get(key);
        return ketQua == null ? new HashMap<ItemType, V>() : ketQua;
    }

    public static Item taoItemThuong(String id, ItemType loaiItem, String hanhTinh) {
        String subStringItem;
        switch (loaiItem) {
            case AO:
                subStringItem = "ao";
                break;
            case QUAN:
                subStringItem = "quan";
                break;
            case GANG:
                subStringItem = "gang";
                break;
            case GIAY:
                subStringItem = "giay";
                break;
            default:
                subStringItem = "";
                break;
        }

        if (!subStringItem.isEmpty()) {
            String key = hanhTinh + ":" + id;
            return new Item(
                id, layTenItem(hanhTinh, id, loaiItem), loaiItem,
                "vatpham/do/" + hanhTinh + "/" + id + "/" + subStringItem + ".png",
                MOTA_ITEM.get(loaiItem), 1,
                chiSoCuaKey(CHISO_ITEM, key).get(loaiItem),
                hanhTinh,
                chiSoCuaKey(SMYC_ITEM, key).containsKey(loaiItem) ? chiSoCuaKey(SMYC_ITEM, key).get(loaiItem) : -1L,
                null, 0, 0, 0, -1
            );
        } else {
            int chiSo = Integer.parseInt(id.substring(4, 5));
            return new Item(
                id, "Rada cấp " + chiSo, ItemType.RADA,
                "vatpham/do/rada/" + id + ".png",
                MOTA_ITEM.get(ItemType.RADA), 1,
                new int[]{0,0,0,chiSo,0,0,0,0,0,0,0,0,0},
                "all", laySucManhYeuCauItemRada(chiSo),
                null, 0, 0, 0, -1
            );
        }
    }

    public static Item taoItemTuTen(String tenItem) {
        ItemInfo info = TEN_TO_INFO.get(tenItem);
        if (info == null) {
            Gdx.app.error("ItemUtility", "Không tìm thấy item: " + tenItem);
            return null;
        }

        switch (info.loai()) {
            case BONGTAI: {
                String path = "vatpham/vatphamgame/bongtai/" + info.id() + ".png";
                String mota = info.id().equals("bongtaic1")
                    ? "Sử dụng để hợp thể với đệ tử"
                    : info.id().equals("bongtaic2")
                    ? "Sử dụng để hợp thể với đệ tử và tăng tổng 10% chỉ số"
                    : "Sử dụng để hợp thể với đệ tử và tăng tổng 20% chỉ số";
                long gia = info.id().equals("bongtaic1") ? 1_500_000L
                    : info.id().equals("bongtaic2") ? 150_000_000L : 1_500_000_000L;
                return new Item(info.id(), tenItem, ItemType.BONGTAI, path, mota, 1,
                    new int[]{0,0,0,0,0,0,0,0,0,0,0,0,0}, "all", gia, null, 0, 0, 0, -1);
            }
            case GIAPLUYENTAP: {
                boolean c1 = info.id().equals("glt_c1");
                return new Item(info.id(), tenItem, ItemType.GIAPLUYENTAP,
                    "vatpham/vatphamgame/giapluyentap/" + info.id() + ".png",
                    c1 ? "Khi mặc vào sẽ tích lũy thời gian luyện tập, khi cởi ra nếu sẽ tăng sức đánh 10% và Crit 15%, ST Crit 30%"
                        : "Khi mặc vào sẽ tích lũy thời gian luyện tập, khi cởi ra sẽ tăng sức đánh 30% và Crit 15%, ST Crit 30%",
                    1, new int[]{0,0,0,0,0,0,0,0,0,0,0,0,0}, "all",
                    c1 ? 10_000_000L : 1_000_000_000L, null, c1 ? 0 : 3, 0, 0, 0);
            }
            case DEOLUNG: {
                Map<String, Object[]> deolungData = new HashMap<>();
                deolungData.put("luoi_hai",        new Object[]{"Lưỡi hái mang sức mạnh xé tan thời không. [Hiệu ứng] Khi trang bị cùng Black Goku Rose: +4% Sức đánh, HP, KI.", new int[]{0,0,0,0,0,0,1,1,1,0,0,0,0}});
                deolungData.put("canh_doi",         new Object[]{"Đôi cánh dơi huyền bí. [Hiệu ứng] Khi HP ≤ 50%: +10% Chí mạng.", new int[]{0,0,0,1,0,0,0,0,1,0,0,0,0}});
                deolungData.put("canh_ac_quy",      new Object[]{"Cánh ác quỷ tỏa ra khí tức u tối. [Hiệu ứng] KI > 80%: +5% Chí mạng.", new int[]{0,0,0,1,0,1,0,0,0,0,0,0,0}});
                deolungData.put("kiem",             new Object[]{"Thanh kiếm huyền thoại của Future Trunks. [Hiệu ứng] Khi HP ≤ 40%: +15% Sức đánh.", new int[]{0,0,0,0,0,1,0,0,1,0,0,0,0}});
                deolungData.put("hoa",              new Object[]{"Bó hoa chứa nguồn sức mạnh huyền ảo.", new int[]{0,0,0,0,0,0,1,0,1,0,0,0,1}});
                deolungData.put("canh_thien_su",    new Object[]{"Đôi cánh của thiên sứ, thuần khiết và sáng ngời.", new int[]{0,0,0,0,0,0,1,0,0,0,0,0,1}});
                deolungData.put("canh_thien_than",  new Object[]{"Đôi cánh tỏa sáng rực rỡ của thiên thần.", new int[]{0,0,0,1,0,0,0,1,1,0,0,0,0}});
                deolungData.put("gay_nhu_y",        new Object[]{"Gậy Như Ý của Son Goku.", new int[]{0,0,0,0,0,0,10,10,10,0,0,0,0}});
                deolungData.put("kiem_vip",         new Object[]{"Lưỡi hái mang sức mạnh xé tan thời không.", new int[]{0,0,0,0,0,0,20,0,0,0,0,0,10}});
                deolungData.put("dao",              new Object[]{"Lưỡi hái mang sức mạnh xé tan thời không.", new int[]{0,0,0,0,0,0,20,0,0,0,0,0,10}});

                Object[] d = deolungData.get(info.id());
                if (d == null) return null;
                return new Item(info.id(), tenItem, ItemType.DEOLUNG,
                    "vatpham/vatphamgame/deo_lung/" + info.id() + "/icon.png",
                    (String) d[0], 1, (int[]) d[1], "all", 10_000_000L, null, 0, 0, 0, -1);
            }
            case HUYHIEU: {
                Map<String, int[]> hhData = new HashMap<>();
                hhData.put("thien_tu",           new int[]{0,0,0,0,0,0,10,10,10,0,0,0,0});
                hhData.put("trum_cuoi",          new int[]{0,0,0,5,0,5,0,0,10,0,0,0,0});
                hhData.put("traidat_toi_thuong", new int[]{0,0,0,10,0,10,0,0,0,0,0,0,0});
                hhData.put("xayda_toi_thuong",   new int[]{0,0,0,0,0,0,20,0,0,0,0,0,10});

                int[] chiso = hhData.get(info.id());
                if (chiso == null) return null;
                return new Item(info.id(), tenItem, ItemType.HUYHIEU,
                    "vatpham/vatphamgame/huy_hieu/" + info.id() + "/icon.png",
                    "Huy hiệu đặc biệt", 1, chiso, "all", 10_000_000L, null, 0, 0, 0, -1);
            }
            case AURA: {
                Map<String, int[]> auraData = new HashMap<>();
                auraData.put("tan_hon_rong_namek", new int[]{0,0,0,8,0,8,8,0,0,0,0,0,8});
                auraData.put("tieu_doi_truong",    new int[]{0,0,0,0,0,0,10,10,10,0,0,0,0});

                int[] chiso = auraData.get(info.id());
                if (chiso == null) return null;
                return new Item(info.id(), tenItem, ItemType.AURA,
                    "vatpham/vatphamgame/aura/" + info.id() + "/icon.png",
                    "Aura đặc biệt", 1, chiso, "all", 10_000_000L, null, 0, 0, 0, -1);
            }
            case CAITRANG: {
                Map<String, int[]> ctData = new HashMap<>();
                ctData.put("goku_black",      new int[]{0,0,0,0,0,0,35,35,35,0,0,0,0});
                ctData.put("goku_black_rose", new int[]{0,0,0,0,0,0,45,45,45,0,0,0,0});
                ctData.put("gohan_beast",     new int[]{0,0,0,10,0,0,30,0,40,0,0,0,0});
                ctData.put("broly_lssj",      new int[]{0,0,0,50,0,100,100,0,100,0,0,0,0});
                ctData.put("xiao",            new int[]{0,0,0,50,0,100,100,0,100,0,0,0,0});
                ctData.put("ayaka",           new int[]{0,0,0,0,0,0,40,50,60,0,0,0,0});

                Map<String, Long> ctGia = new HashMap<>();
                ctGia.put("goku_black",      40_000_000_000L);
                ctGia.put("goku_black_rose", 40_000_000_000L);
                ctGia.put("gohan_beast",     10_000_000L);
                ctGia.put("broly_lssj",      9_999_999_999L);
                ctGia.put("xiao",            9_999_999_999L);
                ctGia.put("ayaka",           9_999_999_999L);

                int[] chiso = ctData.get(info.id());
                if (chiso == null) return null;
                return new Item(info.id(), tenItem, ItemType.CAITRANG,
                    "nhanvat/caitrang/" + info.id() + "/daudung.png",
                    "Cải trang đặc biệt", 1, chiso,
                    "all", ctGia.containsKey(info.id()) ? ctGia.get(info.id()) : 10_000_000L, null, 0, 0, 0, -1);
            }
            case VANBAY:
                return new Item("phuong_hoang_lua", tenItem, ItemType.VANBAY,
                    "vatpham/vanbay/phuong_hoang_lua/phuonghoanglua.png",
                    "Dùng để bay và hồi phục HP, KI", 1,
                    new int[]{0,0,0,0,0,0,0,0,0,0,0,0,0}, "all", 1_500_000L, null, 0, 0, 0, -1);

            case VE_QUAY_NPC_HAIDANG:
                return new Item("ve_quay_npc_haidang", tenItem, ItemType.VE_QUAY_NPC_HAIDANG,
                    "vatpham/vatphamgame/ve_quay_npc_haidang/vequay.png",
                    "Vé quay ẩn chứa tiềm năng vô hạn.", 1,
                    new int[]{0,0,0,0,0,0,0,0,0,0,0,0,0}, "all", 0, null, 0, 0, 0, -1);

            case PHUTRO: {
                Map<String, String[]> ptData = new HashMap<>();
                ptData.put("hp",          new String[]{"vatpham/vatphamgame/phu_tro/hp.png",       "Trong vòng tối đa 2 phút +10% HP"});
                ptData.put("dame",        new String[]{"vatpham/vatphamgame/phu_tro/dame.png",     "Trong vòng tối đa 2 phút +10% Sức đánh gốc"});
                ptData.put("ki",          new String[]{"vatpham/vatphamgame/phu_tro/ki.png",       "Trong vòng tối đa 2 phút +10% KI"});
                ptData.put("bo_huyet",    new String[]{"vatpham/vatphamgame/phu_tro/bo_huyet.png", "Trong vòng tối đa 10 phút +100% HP"});
                ptData.put("bo_khi",      new String[]{"vatpham/vatphamgame/phu_tro/bo_khi.png",   "Trong vòng tối đa 10 phút +100% KI"});
                ptData.put("cuong_no",    new String[]{"vatpham/vatphamgame/phu_tro/cuong_no.png", "Trong vòng tối đa 10 phút +100% Sức đánh gốc"});
                ptData.put("giap_xen",    new String[]{"vatpham/vatphamgame/phu_tro/giap_xen.png", "Trong vòng tối đa 10 phút giảm 50% sát thương"});
                ptData.put("trung_de_tu", new String[]{"vatpham/vatphamgame/phu_tro/trung_de_tu.png", "Sử dụng vật phẩm có thể giúp người chơi sở hữu đệ tử."});

                String[] d = ptData.get(info.id());
                if (d == null) return null;
                return new Item(info.id(), tenItem, ItemType.PHUTRO, d[0], d[1], 1,
                    new int[]{0,0,0,0,0,0,0,0,0,0,0,0,0}, "all", 0, null, 0, 0, 0, -1);
            }
            case NANGSKILL: {
                Map<String, String> nsPath = new HashMap<>();
                nsPath.put("khi",           "vatpham/vatphamgame/nang_skill/khi.png");
                nsPath.put("huytsao",       "vatpham/vatphamgame/nang_skill/huytsao.png");
                nsPath.put("ttnl",          "vatpham/vatphamgame/nang_skill/ttnl.png");
                nsPath.put("skill4_de_khi", "kynang/iconkynang/xayda/skill4_xayda.png");
                nsPath.put("skill1_de",     "vatpham/vatphamgame/nang_skill_de_tu/skill1.png");
                nsPath.put("skill2_de",     "vatpham/vatphamgame/nang_skill_de_tu/skill2.png");
                nsPath.put("skill3_de",     "vatpham/vatphamgame/nang_skill_de_tu/skill3.png");
                nsPath.put("skill4_de",     "vatpham/vatphamgame/nang_skill_de_tu/skill4.png");

                String path = nsPath.get(info.id());
                if (path == null) return null;
                return new Item(info.id(), tenItem, ItemType.NANGSKILL, path,
                    "Sử dụng để nâng cấp kỹ năng.", 8,
                    new int[]{0,0,0,0,0,0,0,0,0,0,0,0,0}, "all", 1_500_000L, null, 0, 0, 0, -1);
            }
            case NGOCRONG: {
                // id dạng "nr1s" hoặc "nr1sd"
                boolean den = info.id().contains("sd");
                String soSao = den ? info.id().substring(2, 3) : info.id().substring(2, 3);
                String path = den
                    ? "vatpham/vatphamgame/ngocrongden/" + info.id() + ".png"
                    : "vatpham/vatphamgame/ngocrong/" + info.id() + ".png";
                String mota = den
                    ? "Thu thập đủ 7 viên để triệu hồi Rồng Thần Hắc Ám."
                    : "Thu thập để ước rồng thần";
                return new Item(info.id(), tenItem, ItemType.NGOCRONG, path, mota, 99,
                    new int[]{0,0,0,0,0,0,0,0,0,0,0,0,0}, "all", 0, null, 0, 0, 0, -1);
            }
            default:
                return taoItemThuong(info.id(), info.loai(), info.hanhTinh());
        }
    }

    private static long laySucManhYeuCauItemRada(int chiSo) {
        switch (chiSo) {
            case 1: return 1_300L;
            case 2: return 13_000L;
            case 3: return 28_000L;
            case 4: return 86_000L;
            case 5: return 260_000L;
            case 6: return 780_000L;
            case 7: return 2_300_000L;
            case 8: return 7_000_000L;
            case 9: return 42_000_000L;
            case 10: return 200_000_000L;
            case 11: return 1_000_000_000L;
            case 12: return 1_500_000_000L;
            default: return -1L;
        }
    }

    private static String layTenItem(String hanhTinh, String id, ItemType loaiItem) {
        if ("traidat".equals(hanhTinh) && "set_cam".equals(id)) {
            switch (loaiItem) {
                case AO: return "Áo võ kame";
                case QUAN: return "Quần võ kame";
                case GANG: return "Găng võ kame";
                case GIAY: return "Giày võ kame";
                default: return null;
            }
        }
        return null;
    }
}
