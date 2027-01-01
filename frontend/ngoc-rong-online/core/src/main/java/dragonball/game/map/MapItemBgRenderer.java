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
 * Nghia 3 field: f0 = id asset trong item_bg_temp/x1/<f0>.png, f1 = cot
 * tile (<= w cua grid). f2 KHONG phai hang tile: kiem tra 86 record tren
 * map 0/1/3 cho thay f2 khong khop bat ky hang tileTop nao cua cot f1
 * (map 0: moi cot chi co mat dat o hang 18/23 nhung f2=12..21), va
 * phan bo f2 theo f0 khong lien tuc. Vi vay renderer KHONG dung f2 de
 * dinh vi. Thay vao do: neo day cua asset vao mat dat dau tien cua cot
 * f1 (tileTop, fallback tile != 0) — giong yMatDatTaiCot cua
 * MapTileOffline — x canh giua cot: x = f1*24 + 12 - wAnh/2. Asset
 * cham day pixel cuoi (kiem tra alpha) nen neo day la dung. MapTileOffline
 * ve truoc, renderer nay ve sau (tren terrain).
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
            // f2 KHONG phai toa do: 6/6 entry map 1 co f2 khong khop
            // bat ky hang tileTop nao (f2+5, h-1-f2, h-5-f2 deu sai).
            // Neo day vao tileTop CUOI CUNG cua cot f1 (hang cao nhat
            // trong file) - mat dat don gian nhat ma asset co the dung.
            // Map 1: cot 19/9/4/41/46 deu co tileTop o hang 21/23.
            float yMatDat = offline.yMatDatCuoiCuaCot(e.f1);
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
