package dragonball.game.player;
import dragonball.game.player.PlayerController;
import dragonball.game.player.PlayerConfig;
import dragonball.game.player.AssetMulti;

import java.util.HashMap;
import java.util.Map;

import com.badlogic.gdx.graphics.Texture;
import dragonball.game.player.flying.VanBayCauHinh;

public class AssetMulti {

    // ===== CACHE =====
    private static final Map<String, PlayerConfig> SKIN_CACHE = new HashMap<>();
    private static final Map<String, Texture> TEXTURE_CACHE = new HashMap<>();
    private static final Map<String, VanBayCauHinh> VAN_BAY_CACHE = new HashMap<>();
    private static final Map<String, Texture[]> DEO_LUNG_CACHE = new HashMap<>();
    private static final Map<String, Texture[]> HUY_HIEU_CACHE = new HashMap<>();
    private static final Map<String, Texture[]> AURA_CACHE = new HashMap<>();

    // =====================================================
    // ===================== PUBLIC API ====================
    // =====================================================

    /** Lấy cấu hình skin nhân vật */
    public static PlayerConfig getSkin(String skinId) {
        if (SKIN_CACHE.containsKey(skinId)) {
            return SKIN_CACHE.get(skinId);
        }
        PlayerConfig value = loadSkin(skinId);
        SKIN_CACHE.put(skinId, value);
        return value;
    }

    /** Lấy texture (BẮT BUỘC dùng hàm này) */
    public static Texture getTexture(String path) {
        if (TEXTURE_CACHE.containsKey(path)) {
            return TEXTURE_CACHE.get(path);
        }
        Texture value = new Texture(path);
        value.setFilter(Texture.TextureFilter.Linear, Texture.TextureFilter.Linear);
        TEXTURE_CACHE.put(path, value);
        return value;
    }

    /** Lấy cấu hình ván bay */
    public static VanBayCauHinh getVanBay(String ten) {
        if (VAN_BAY_CACHE.containsKey(ten)) {
            return VAN_BAY_CACHE.get(ten);
        }
        VanBayCauHinh value = loadVanBay(ten);
        VAN_BAY_CACHE.put(ten, value);
        return value;
    }

    // =====================================================
    // ==================== INTERNAL =======================
    // =====================================================

    private static PlayerConfig loadSkin(String skinId) {
        // Tái sử dụng logic cũ
        return PlayerController.xuly_id(skinId);
    }

    private static VanBayCauHinh loadVanBay(String ten) {
        Texture[] frames;

        if (!"base".equals(ten)) {
            frames = new Texture[]{
                getTexture("vatpham/vanbay/" + ten + "/" + ten + "1.png"),
                getTexture("vatpham/vanbay/" + ten + "/" + ten + "2.png"),
                getTexture("vatpham/vanbay/" + ten + "/" + ten + "3.png"),
                getTexture("vatpham/vanbay/" + ten + "/" + ten + "4.png")
            };
        } else {
            frames = new Texture[]{
                getTexture("hieuung/hieuunggame/aura_bay/1.png"),
                getTexture("hieuung/hieuunggame/aura_bay/2.png"),
                getTexture("hieuung/hieuunggame/aura_bay/3.png"),
                getTexture("hieuung/hieuunggame/aura_bay/4.png")
            };
        }

        switch (ten) {
            case "phuong_hoang_lua":
                return new VanBayCauHinh(frames, 0.5f, false, 0f, -40f);

            case "candauvan":
                return new VanBayCauHinh(frames, 0.1f, false, -1f, -20f);

            case "base":
                return new VanBayCauHinh(frames, 0.5f, false, -50f, -20f);

            default:
                throw new IllegalArgumentException("Không tồn tại ván bay: " + ten);
        }
    }

    public static Texture[] getDeoLung(String itemId, int soAnh) {
        if (DEO_LUNG_CACHE.containsKey(itemId)) {
            return DEO_LUNG_CACHE.get(itemId);
        }
        Texture[] textures = new Texture[soAnh];
        for (int i = 0; i < soAnh; i++) {
            textures[i] = getTexture("vatpham/vatphamgame/deo_lung/" + itemId + "/" + (i + 1) + ".png");
            // Dùng getTexture() có sẵn → TEXTURE_CACHE lo, không new Texture trực tiếp
        }
        DEO_LUNG_CACHE.put(itemId, textures);
        return textures;
    }

    public static Texture[] getHuyHieu(String itemId) {
        if (HUY_HIEU_CACHE.containsKey(itemId)) {
            return HUY_HIEU_CACHE.get(itemId);
        }
        Texture[] textures = new Texture[6];
        for (int i = 0; i < 6; i++) {
            textures[i] = getTexture("vatpham/vatphamgame/huy_hieu/" + itemId + "/" + (i + 1) + ".png");
        }
        HUY_HIEU_CACHE.put(itemId, textures);
        return textures;
    }

    public static Texture[] getAura(String itemId) {
        if (AURA_CACHE.containsKey(itemId)) {
            return AURA_CACHE.get(itemId);
        }
        Texture[] textures = new Texture[4];
        for (int i = 0; i < 4; i++) {
            textures[i] = getTexture("vatpham/vatphamgame/aura/" + itemId + "/" + (i + 1) + ".png");
        }
        AURA_CACHE.put(itemId, textures);
        return textures;
    }

    // =====================================================
    // ===================== DISPOSE =======================
    // =====================================================

    public static void disposeAll() {
        for (Texture texture : TEXTURE_CACHE.values()) {
            texture.dispose();
        }
        TEXTURE_CACHE.clear();
        VAN_BAY_CACHE.clear();
        SKIN_CACHE.clear();
        DEO_LUNG_CACHE.clear();
        HUY_HIEU_CACHE.clear();
        AURA_CACHE.clear();
    }
}
