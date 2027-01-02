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
 * Nghia 3 field (da kiem chung tren toan bo 4043 entry, 137 map):
 * f0 = id asset trong item_bg_temp/x1/<f0>.png, f1 = cot tile.
 * f2 KHONG phai chi so hang dung duoc: hang f2+5 chi la tileTop
 * 1055/4043 (26%), hang f2+2 la tileTop dau tien cua cot 589/4043
 * (15%). Dung f2 de neo lam trang tri roi xuong duoi mat dat
 * (fallback tileTop cuoi cot cho y=24 tren map 0). Vi vay renderer
 * neo day asset vao MAT DAT DAU TIEN cua cot f1
 * (MapTileOffline.yMatDatTaiCot, 4030/4043 cot co tileTop), x canh
 * giua cot: x = f1*24 + 12 - wAnh/2. Cot bien 0/soCot-1 doi sang
 * cot ke ben trong yMatDatTaiCot.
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

    public void ve(SpriteBatch batch) {
        if (entries == null || entries.length == 0 || offline == null) return;
        for (MapEffectData.BgEntry e : entries) {
            Texture anh = layAnh(e.f0);
            if (anh == null) continue;
            // Neo day vao mat dat dau tien cua cot f1 (tileTop).
            // KHONG dung f2 va KHONG fallback tileTop cuoi cot: hang
            // f2+5 chi la tileTop 26% tren toan bo 4043 entry, fallback
            // tileTop cuoi cot cho y=24 tren map 0 nen trang tri roi
            // xuong duoi mat dat (hinh anh user 20:26). Cot bien
            // 0/soCot-1 do yMatDatTaiCot doi sang cot ke ben.
            float yMatDat = offline.yMatDatTaiCot(e.f1);
            if (yMatDat < 0f) continue;
            float x = e.f1 * (float) MapTileChung.KICH_THUOC_O + MapTileChung.KICH_THUOC_O / 2f
                - anh.getWidth() / 2f;
            batch.draw(anh, x, yMatDat - anh.getHeight(), anh.getWidth(), anh.getHeight());
        }
    }

    public static void giaiPhongCache() {
        for (Texture t : CACHE.values()) if (t != null) t.dispose();
        CACHE.clear();
    }
}
