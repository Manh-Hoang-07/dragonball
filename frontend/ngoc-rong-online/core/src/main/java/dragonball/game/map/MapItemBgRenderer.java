package dragonball.game.map;

import com.badlogic.gdx.Gdx;
import com.badlogic.gdx.files.FileHandle;
import com.badlogic.gdx.graphics.Texture;
import com.badlogic.gdx.graphics.g2d.SpriteBatch;

import java.util.HashMap;
import java.util.Map;

/**
 * Render trang tri offline tu item_bg_map_data/<id> (Dot C).
 *
 * Nghia 3 field: f0 = id asset trong item_bg_temp/x1/<f0>.png,
 * f1 = cot tile, f2 = toa do y (px, he duoi-trai) cua DINH cua
 * asset. Ve: batch.draw(anh, x, f2*24 - hAnh, wAnh, hAnh) — dinh
 * asset nam o f2*24, day asset nam o f2*24 - hAnh. x canh giua
 * cot: x = f1*24 + 12 - wAnh/2.
 *
 * Da xac dinh bang render offline map 0: variant C (neo dinh) la
 * duy nhat dung — cay/thap/cot da dung tren mat dat, khong lọt
 * xuong duoi; neo day vao mat dat dau tien (A/B) hoac neo day
 * o f2*24 (D) deu lam trang tri lọt/dui vao mat dat. f2 KHONG
 * la hang tile: tren toan bo 3330 entry co tileTop, f2*24 chi
 * la mat dat dau tien cua cot o 97 entry, nen mo hinh "neo vao
 * mat dat" bat buoc sai. PNG item_bg co alpha day (341/346 anh
 * khong co pad trong suot o tren/duoi), nen chieu cao anh dung
 * de tinh dinh.
 */
public final class MapItemBgRenderer {
    // Cache global theo f0: null = da kiem tra, thieu asset.
    private static final Map<Integer, Texture> CACHE = new HashMap<>();

    private final int mapId;
    private final MapTileOffline offline;
    private MapEffectData.BgEntry[] entries;

    public MapItemBgRenderer(int mapId, MapTileOffline offline) {
        this.mapId = mapId;
        this.offline = offline;
    }

    public void tai(int soHang) {
        entries = new MapEffectData.BgEntry[0];
        try {
            FileHandle h = Gdx.files.internal("map/j2me/item_bg_" + mapId + ".dat");
            if (!h.exists()) return;
            entries = MapEffectData.docItemBg(h.readBytes());
        } catch (Exception e) {
            Gdx.app.error("MapItemBgRenderer", "Khong doc item_bg map " + mapId, e);
            entries = new MapEffectData.BgEntry[0];
        }
    }

    public boolean coDuLieu() {
        return entries != null && entries.length > 0;
    }

    private Texture layAnh(int f0) {
        if (CACHE.containsKey(f0)) return CACHE.get(f0);
        FileHandle h = Gdx.files.internal("map/item_bg/" + f0 + ".png");
        if (!h.exists()) {
            CACHE.put(f0, null);
            return null;
        }
        try {
            Texture t = new Texture(h);
            CACHE.put(f0, t);
            return t;
        } catch (Exception e) {
            Gdx.app.error("MapItemBgRenderer", "Khong nap item_bg " + f0, e);
            CACHE.put(f0, null);
            return null;
        }
    }

    /** Y ve (duoi-trai) cua asset: dinh asset nam o f2*24. */
    static float yVe(int f2, int chieuCaoAnh) {
        return f2 * (float) MapTileChung.KICH_THUOC_O - chieuCaoAnh;
    }

    /** X ve cua asset: canh giua cot f1. */
    static float xVe(int f1, int chieuRongAnh) {
        return f1 * (float) MapTileChung.KICH_THUOC_O + MapTileChung.KICH_THUOC_O / 2f
            - chieuRongAnh / 2f;
    }

    public void ve(SpriteBatch batch) {
        if (entries == null || entries.length == 0 || offline == null) return;
        for (MapEffectData.BgEntry e : entries) {
            Texture anh = layAnh(e.f0);
            if (anh == null) continue;
            // Neo DINH asset o f2*24 (he duoi-trai); x canh giua cot f1.
            batch.draw(anh, xVe(e.f1, anh.getWidth()), yVe(e.f2, anh.getHeight()),
                anh.getWidth(), anh.getHeight());
        }
    }

    public static void giaiPhongCache() {
        for (Texture t : CACHE.values()) if (t != null) t.dispose();
        CACHE.clear();
    }
}
