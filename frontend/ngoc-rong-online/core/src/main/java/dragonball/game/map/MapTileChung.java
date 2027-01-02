package dragonball.game.map;

import com.badlogic.gdx.graphics.g2d.SpriteBatch;

/**
 * Map tile duy nhat cho toan bo map offline.
 * Moi map co tileId trong map_template dung renderer per-tile
 * MapTileOffline. Map thieu tile grid khong dung renderer/strip cu.
 */
public class MapTileChung extends MapCoBan {
    /** Don vi logic 24px/o: dung chung cho renderer offline va strip. */
    public static final int KICH_THUOC_O = 24;

    private final MapTileOffline offline;
    private final MapItemBgRenderer itemBg;

    public MapTileChung(int mapId) {
        this.mapId = mapId;
        if (MapTileIds.tileIdFor(mapId) > 0) {
            this.offline = new MapTileOffline(mapId);
            this.itemBg = new MapItemBgRenderer(mapId, this.offline);
        } else {
            this.offline = null;
            this.itemBg = null;
        }
    }

    /** True khi map dung renderer offline (tileId > 0). */
    public boolean laMapOffline() {
        return offline != null;
    }

    @Override
    public void taiDuLieuMap() {
        if (offline != null) {
            offline.tai();
            offline.themHitboxDat(this);
            itemBg.tai(offline.soHang());
            return;
        }
    }

    @Override
    public float getChieuRongMap() {
        if (offline != null) return offline.chieuRong();
        return 1020f;
    }

    @Override
    public float getChieuCaoMap() {
        if (offline != null) return offline.chieuCao();
        return 610f;
    }

    public void ve(SpriteBatch batch) {
        if (offline != null) {
            offline.ve(batch);
            // item_bg: cay/co/hoa trang tri cua map. Neo theo f2+5 (hang
            // tileTop trong he file) + fallback tileTop cuoi cot, xac
            // thuc tren map 1 (6/6 entry hang f2+5 la tileTop).
            if (itemBg != null) itemBg.ve(batch);
        }
    }

    /** True khi map offline co item_bg de ve (Dot C). */
    public boolean coDuLieuItemBg() {
        return itemBg != null && itemBg.coDuLieu();
    }

    public float yMatDatTaiCot(int cot) {
        if (offline != null) return offline.yMatDatTaiCot(cot);
        return -1f;
    }

    public boolean coNuocTaiCot(int cot) {
        return false;
    }

    public MapTileOffline getOffline() {
        return offline;
    }

}
