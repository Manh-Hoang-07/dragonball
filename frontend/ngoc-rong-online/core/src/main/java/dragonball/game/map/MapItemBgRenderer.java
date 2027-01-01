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
 * Nghia 3 field da xac dinh tu phan bo du lieu (mad.jar chi la server,
 * khong co code ve client): f0 = id asset trong item_bg_temp/x1/<f0>.png
 * (347 anh), f1 = cot tile (<= w cua grid), f2 = hang tile (<= h cua
 * grid). So sanh toan bo 4.161 record: f1/f2 luon nam trong w/h cua map,
 * f0 luon la id co asset x1. Ve anh neo day vao hang f2 (toa do the gioi
 * y = (h - f2) * 24), canh theo cot f1: x = f1 * 24 - wAnh / 2. MapTileOffline
 * tai <id>.dat ve truoc, renderer nay ve sau (tren terrain).
 */
public final class MapItemBgRenderer {
    // Cache global theo f0: null = da kiem tra, thieu asset.
    private static final Map<Integer, Texture> CACHE = new HashMap<>();

    private final int mapId;
    private int soHang;
    private MapEffectData.BgEntry[] entries;

    public MapItemBgRenderer(int mapId) {
        this.mapId = mapId;
    }

    public void tai(int soHang) {
        this.soHang = soHang;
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
        if (entries == null || entries.length == 0 || soHang <= 0) return;
        for (MapEffectData.BgEntry e : entries) {
            Texture anh = layAnh(e.f0);
            if (anh == null) continue;
            float y = (soHang - e.f2) * (float) MapTileChung.KICH_THUOC_O;
            float x = e.f1 * (float) MapTileChung.KICH_THUOC_O - anh.getWidth() / 2f;
            batch.draw(anh, x, y, anh.getWidth(), anh.getHeight());
        }
    }

    public static void giaiPhongCache() {
        for (Texture t : CACHE.values()) if (t != null) t.dispose();
        CACHE.clear();
    }
}
