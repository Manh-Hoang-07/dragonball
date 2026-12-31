package dragonball.game.skill;
import dragonball.game.skill.SkillDef;
import dragonball.game.skill.SkillCatalog;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Nguồn duy nhất của bộ skill. Tên, mã, class, icon và loại hiệu ứng đều nằm
 * trong đây, không có bảng map phụ, không trỏ sang id của bộ skill khác.
 *
 * <p>Quy tắc mã: {@code <prefix>-<slot>}, ví dụ {@code td-2} là skill 2 của
 * Trái Đất. Mã không đổi khi đổi tên hiển thị, và là khóa duy nhất khi
 * gửi/nhận socket, tra icon và tra recipe hiệu ứng (tệp
 * {@code assets/skillfx/<code>.json}).</p>
 */
public final class SkillCatalog {

    private static final Map<String, SkillDef> BY_CODE = new LinkedHashMap<>();
    private static final Map<String, List<SkillDef>> BY_PLANET = new LinkedHashMap<>();

    private SkillCatalog() {}

    private static void reg(SkillDef def) {
        BY_CODE.put(def.code, def);
        List<SkillDef> list = BY_PLANET.get(def.hanhTinh);
        if (list == null) {
            list = new ArrayList<>();
            BY_PLANET.put(def.hanhTinh, list);
        }
        list.add(def);
    }

    static {
        // Trái Đất
        reg(new SkillDef("td-1", 1, SkillDef.HanhTinh.TRAI_DAT, "Chiêu đấm Dragon",
                SkillDef.SkillClass.MELEE, SkillDef.FxType.melee,
                "kynang/iconkynang/traidat/skill1_traidat.png"));
        reg(new SkillDef("td-2", 2, SkillDef.HanhTinh.TRAI_DAT, "Chiêu Kamejoko",
                SkillDef.SkillClass.BEAM, SkillDef.FxType.projectile,
                "kynang/iconkynang/traidat/skill2_traidat.png"));
        reg(new SkillDef("td-3", 3, SkillDef.HanhTinh.TRAI_DAT, "Thái Dương Hạ San",
                SkillDef.SkillClass.DEBUFF, SkillDef.FxType.melee,
                "kynang/iconkynang/traidat/skill3_traidat.png"));
        reg(new SkillDef("td-4", 4, SkillDef.HanhTinh.TRAI_DAT, "Kaioken",
                SkillDef.SkillClass.BUFF, SkillDef.FxType.buff,
                "kynang/iconkynang/traidat/skill4_traidat.png"));
        reg(new SkillDef("td-5", 5, SkillDef.HanhTinh.TRAI_DAT, "Quả cầu khinh khi",
                SkillDef.SkillClass.PROJECTILE, SkillDef.FxType.projectile,
                "kynang/iconkynang/traidat/skill5_traidat.png"));
        reg(new SkillDef("td-6", 6, SkillDef.HanhTinh.TRAI_DAT, "Dịch chuyển tức thời",
                SkillDef.SkillClass.TELEPORT, SkillDef.FxType.backstep,
                "kynang/iconkynang/traidat/skill6_traidat.png"));
        reg(new SkillDef("td-7", 7, SkillDef.HanhTinh.TRAI_DAT, "Thôi miên",
                SkillDef.SkillClass.DEBUFF, SkillDef.FxType.melee,
                "kynang/iconkynang/traidat/skill7_traidat.png"));
        reg(new SkillDef("td-8", 8, SkillDef.HanhTinh.TRAI_DAT, "Super Kamehameha",
                SkillDef.SkillClass.BEAM, SkillDef.FxType.ultimate,
                "kynang/iconkynang/traidat/skill8_traidat.png"));
        reg(new SkillDef("td-9", 9, SkillDef.HanhTinh.TRAI_DAT, "Khiên năng lượng",
                SkillDef.SkillClass.AURA, SkillDef.FxType.guard,
                "kynang/iconkynang/traidat/skill9_traidat.png"));

        // Xayda
        reg(new SkillDef("xd-1", 1, SkillDef.HanhTinh.XAYDA, "Chiêu đấm Galick",
                SkillDef.SkillClass.MELEE, SkillDef.FxType.melee,
                "kynang/iconkynang/xayda/skill1_xayda.png"));
        reg(new SkillDef("xd-2", 2, SkillDef.HanhTinh.XAYDA, "Chiêu Antomic",
                SkillDef.SkillClass.BEAM, SkillDef.FxType.projectile,
                "kynang/iconkynang/xayda/skill2_xayda.png"));
        reg(new SkillDef("xd-3", 3, SkillDef.HanhTinh.XAYDA, "Tái tạo năng lượng",
                SkillDef.SkillClass.BUFF, SkillDef.FxType.buff,
                "kynang/iconkynang/xayda/skill3_xayda.png"));
        reg(new SkillDef("xd-4", 4, SkillDef.HanhTinh.XAYDA, "Biến hình",
                SkillDef.SkillClass.BUFF, SkillDef.FxType.buff,
                "kynang/iconkynang/xayda/skill4_xayda.png"));
        reg(new SkillDef("xd-5", 5, SkillDef.HanhTinh.XAYDA, "Tự phát nổ",
                SkillDef.SkillClass.EXPLOSION, SkillDef.FxType.aoe,
                "kynang/iconkynang/xayda/skill5_xayda.png"));
        reg(new SkillDef("xd-6", 6, SkillDef.HanhTinh.XAYDA, "Huýt sáo",
                SkillDef.SkillClass.SUPPORT, SkillDef.FxType.buff,
                "kynang/iconkynang/xayda/skill6_xayda.png"));
        reg(new SkillDef("xd-7", 7, SkillDef.HanhTinh.XAYDA, "Trói",
                SkillDef.SkillClass.DEBUFF, SkillDef.FxType.melee,
                "kynang/iconkynang/xayda/skill7_xayda.png"));
        reg(new SkillDef("xd-8", 8, SkillDef.HanhTinh.XAYDA, "Cađíc liên hoàn chưởng",
                SkillDef.SkillClass.MELEE, SkillDef.FxType.melee,
                "kynang/iconkynang/xayda/skill8_xayda.png"));
        reg(new SkillDef("xd-9", 9, SkillDef.HanhTinh.XAYDA, "Khiên năng lượng",
                SkillDef.SkillClass.AURA, SkillDef.FxType.guard,
                "kynang/iconkynang/xayda/skill9_xayda.png"));

        // Namek
        reg(new SkillDef("nk-1", 1, SkillDef.HanhTinh.NAMEK, "Chiêu đấm Demon",
                SkillDef.SkillClass.MELEE, SkillDef.FxType.melee,
                "kynang/iconkynang/namek/skill1_namek.png"));
        reg(new SkillDef("nk-2", 2, SkillDef.HanhTinh.NAMEK, "Chiêu Masenko",
                SkillDef.SkillClass.BEAM, SkillDef.FxType.projectile,
                "kynang/iconkynang/namek/skill2_namek.png"));
        reg(new SkillDef("nk-3", 3, SkillDef.HanhTinh.NAMEK, "Trị thương",
                SkillDef.SkillClass.BUFF, SkillDef.FxType.buff,
                "kynang/iconkynang/namek/skill3_namek.png"));
        reg(new SkillDef("nk-4", 4, SkillDef.HanhTinh.NAMEK, "Makankosappo",
                SkillDef.SkillClass.PROJECTILE, SkillDef.FxType.projectile,
                "kynang/iconkynang/namek/skill4_namek.png"));
        reg(new SkillDef("nk-5", 5, SkillDef.HanhTinh.NAMEK, "Đẻ trứng",
                SkillDef.SkillClass.SUPPORT, SkillDef.FxType.none,
                "kynang/iconkynang/namek/skill5_namek.png"));
        reg(new SkillDef("nk-6", 6, SkillDef.HanhTinh.NAMEK, "Biến Sôcôla",
                SkillDef.SkillClass.BUFF, SkillDef.FxType.buff,
                "kynang/iconkynang/namek/skill6_namek.png"));
        reg(new SkillDef("nk-7", 7, SkillDef.HanhTinh.NAMEK, "Đấm liên hoàn",
                SkillDef.SkillClass.MELEE, SkillDef.FxType.melee,
                "kynang/iconkynang/namek/skill7_namek.png"));
        reg(new SkillDef("nk-8", 8, SkillDef.HanhTinh.NAMEK, "Ma phong ba",
                SkillDef.SkillClass.PROJECTILE, SkillDef.FxType.projectile,
                "kynang/iconkynang/namek/skill8_namek.png"));
        reg(new SkillDef("nk-9", 9, SkillDef.HanhTinh.NAMEK, "Khiên năng lượng",
                SkillDef.SkillClass.AURA, SkillDef.FxType.guard,
                "kynang/iconkynang/namek/skill9_namek.png"));
    }

    /** Tra theo mã, ví dụ {@code "td-2"}. */
    public static SkillDef byCode(String code) {
        return code == null ? null : BY_CODE.get(code);
    }

    /** Tra theo hành tinh + slot 1..9. */
    public static SkillDef bySlot(String hanhTinh, int slot) {
        List<SkillDef> list = BY_PLANET.get(hanhTinh);
        if (list == null || slot < 1 || slot > list.size()) return null;
        return list.get(slot - 1);
    }

    /** Mã duy nhất của một slot. Trả về null nếu không có. */
    public static String codeOf(String hanhTinh, int slot) {
        SkillDef def = bySlot(hanhTinh, slot);
        return def == null ? null : def.code;
    }

    public static List<SkillDef> byPlanet(String hanhTinh) {
        List<SkillDef> list = BY_PLANET.get(hanhTinh);
        return list != null ? list : new ArrayList<>();
    }

    public static int count() {
        return BY_CODE.size();
    }
}
