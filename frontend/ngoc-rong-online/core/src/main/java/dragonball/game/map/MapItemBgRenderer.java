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
 * Nghia 3 field (da xac thuc tren map 1: 6/6 entry hang f2+5 cua cot
 * f1 la tileTop): f0 = id asset trong item_bg_temp/x1/<f0>.png,
 * f1 = cot tile, f2 = hang tile trong he DB cua item_bg. File
 * tile_map_data co them 5 hang "khong gian" tren cung nen hang file
 * = f2 + 5. Day asset nam o day tileTop cua hang do
 * (MapTileOffline.yDayTileTopTaiHang); neu hang f2+5 khong phai
 * tileTop thi fallback ve tileTop cuoi cung cua cot
 * (yMatDatCuoiCuaCot). x canh giua cot: x = f1*24 + 12 - wAnh/2.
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
            // Neo day vao day tileTop cua hang f2+5 (xac thuc 6/6 tren
            // map 1); hang khong phai tileTop thi fallback tileTop cuoi
            // cua cot. Cot 0/soCot-1 (cot bien toan tileTop) khong dung
            // lam neo: yDayTileTopTaiHang/yMatDatCuoiCuaCot loai cot bien.
            float yMatDat = offline.yDayTileTopTaiHang(e.f1, MapTileOffline.hangFileTuF2(e.f2));
            if (yMatDat < 0f) yMatDat = offline.yMatDatCuoiCuaCot(e.f1);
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
