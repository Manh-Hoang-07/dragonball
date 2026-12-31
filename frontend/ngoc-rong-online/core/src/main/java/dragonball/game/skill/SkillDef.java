package dragonball.game.skill;
import dragonball.game.skill.SkillDef;
import dragonball.game.skill.SkillCatalog;

/**
 * Một skill. Nguồn duy nhất của skill, chỉ có trong {@link SkillCatalog}.
 *
 * <p>Mã {@link #code} là khóa duy nhất, không đổi khi đổi tên hiển thị.
 * {@link #name} chỉ để vẽ chữ. Mọi nơi khác (gửi/nhận socket, icon, hiệu
 * ứng, tra cứu) đều đi qua mã, không qua tên hay qua bảng phụ.</p>
 */
public final class SkillDef {

    /** Hành tinh gốc của nhân vật: traidat, xayda, namek. */
    public static final class HanhTinh {
        public static final String TRAI_DAT = "traidat";
        public static final String XAYDA = "xayda";
        public static final String NAMEK = "namek";
    }

    /** Class của skill: loại hình hiệu ứng + cách gắn hiệu ứng lên nhân vật. */
    public enum SkillClass {
        /** Đòn tay/phân thân, hiệu ứng theo hướng nhìn. */
        MELEE,
        /** Quả cầu, tia, tên bay, hiệu ứng theo hướng bay. */
        PROJECTILE,
        /** Chùm tia xuyên, hiệu ứng tại vị trí bắn. */
        BEAM,
        /** Hiệu ứng kèm nhân vật, quay quanh thân. */
        AURA,
        /** Tăng cường tự thân. */
        BUFF,
        /** Bất động, giam giữ. */
        DEBUFF,
        /** Dịch chuyển, hiện lại chỗ khác. */
        TELEPORT,
        /** Nổ diện rộng. */
        EXPLOSION,
        /** Hỗ trợ đồng đội, gọi vật. */
        SUPPORT
    }

    /** Loại hiệu ứng trong recipe của hệ skillfx AnPhong. */
    public enum FxType {
        melee, projectile, dash, backstep, buff, guard, aoe, manaburst, ultimate, none
    }

    /** Primitive vẽ hiệu ứng (khớp kind trong JSON skillfx). */
    public enum FxKind {
        glow, ring, burst, stream, beam, bolt, arc, pillar, sigil, runeDisc,
        cracks, debris, swirl, ghost, flash, shake, fall, arrowZone, meteor
    }

    public final String code;
    /** Số thứ tự 1..9 trong bảng skill của hành tinh (khớp CapSkillN). */
    public final int slot;
    public final String hanhTinh;
    public final String name;
    public final SkillClass skillClass;
    /** Loại hiệu ứng của hệ skillfx; recipe lấy trực tiếp theo {@link #code}. */
    public final FxType fxType;
    public final String icon;

    public SkillDef(String code, int slot, String hanhTinh, String name,
                    SkillClass skillClass, FxType fxType, String icon) {
        this.code = code;
        this.slot = slot;
        this.hanhTinh = hanhTinh;
        this.name = name;
        this.skillClass = skillClass;
        this.fxType = fxType;
        this.icon = icon == null ? "" : icon;
    }

    @Override
    public String toString() {
        return code;
    }
}
