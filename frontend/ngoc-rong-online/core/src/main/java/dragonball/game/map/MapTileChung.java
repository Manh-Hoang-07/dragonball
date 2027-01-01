package dragonball.game.map;

import com.badlogic.gdx.graphics.g2d.SpriteBatch;

/**
 * Map tile duy nhat: moi map id dung 1 trong 2 renderer.
 *
 * - tileId > 0 (143 map offline, tile_map_data + tile_set_info): renderer
 *   per-tile theo tileId, asset tile_<tileId>_<value>.png (48px, res/x2).
 *   Xem {@link MapTileOffline}.
 * - tileId == 0 (map repo-only khong co trong map_template: 39, 40, 41,
 *   153, 182, 200): renderer strip cu, asset strip1/5/9/17/29.png.
 *   Xem {@link MapTileJ2me}. Map 39/40/41 khong co tile grid offline,
 *   153/182/200 la repo-only.
 *
 * Map khong con tenStrip: strip duoc quy uoc theo mapId trong
 * STRIP_THEO_MAP_ID. MapTileScreen chi can taoMapTuId(mapId) -> class
 * nay; NPC, waypoint, hitbox deu di qua MapNen (MapCoBan la subclass).
 */
public class MapTileChung extends MapCoBan {
    /** Don vi logic 24px/o: dung chung cho renderer offline va strip. */
    public static final int KICH_THUOC_O = 24;

    // Strip cu cho cac map repo-only (khong co tileId offline).
    private static final String STRIP_39 = "strip1.png";
    private static final String STRIP_40 = "strip5.png";
    private static final String STRIP_41 = "strip9.png";
    private static final String STRIP_153 = "strip1.png";
    private static final String STRIP_182 = "strip17.png";
    private static final String STRIP_200 = "strip29.png";

    private final MapTileOffline offline;
    private final MapTileJ2me strip;
    private final MapItemBgRenderer itemBg;

    public MapTileChung(int mapId) {
        this.mapId = mapId;
        if (MapTileIds.tileIdFor(mapId) > 0) {
            this.offline = new MapTileOffline(mapId);
            this.strip = null;
            this.itemBg = new MapItemBgRenderer(mapId, this.offline);
        } else {
            this.offline = null;
            this.strip = new MapTileJ2me(mapId, stripTheoMapId(mapId));
            this.itemBg = null;
        }
    }

    /**
     * Map 39 (Vach nui Aru): profile dat theo grid, nhung kich thuoc the
     * gioi van la cua Lang Aru (xem MapTileScreen).
     */
    public static final float GROUND_LEFT = -70f;
    public static final float GROUND_BOTTOM = -38f;
    public static final float GROUND_WIDTH = 2540f;
    public static final float GROUND_HEIGHT = 213f;
    public static final float GROUND_SURFACE_Y = 175f;
    public static final float MAP_WIDTH = 2400f;
    public static final float MAP_HEIGHT = 1000f;

    private static String stripTheoMapId(int mapId) {
        switch (mapId) {
            case 39: return STRIP_39;
            case 40: return STRIP_40;
            case 41: return STRIP_41;
            case 153: return STRIP_153;
            case 182: return STRIP_182;
            case 200: return STRIP_200;
            default: return STRIP_39;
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
        strip.tai();
        if (mapId == 39) {
            // Profile dat theo grid nhung kich thuoc the gioi giu cua
            // Lang Aru; nen map39 ve bang artwork rieng trong MapTileScreen.
            danhSachDat.add(new HitboxDat(
                GROUND_LEFT, GROUND_BOTTOM, GROUND_WIDTH, GROUND_HEIGHT));
            int soCot = Math.round(strip.chieuRong() / KICH_THUOC_O);
            int column = 0;
            while (column < soCot) {
                float surfaceY = strip.yMatDatTaiCot(column);
                if (surfaceY <= GROUND_SURFACE_Y) {
                    column++;
                    continue;
                }
                int start = column;
                while (column < soCot
                        && strip.yMatDatTaiCot(column) == surfaceY) {
                    column++;
                }
                danhSachDat.add(new HitboxDat(
                    start * KICH_THUOC_O,
                    GROUND_SURFACE_Y,
                    (column - start) * KICH_THUOC_O,
                    surfaceY - GROUND_SURFACE_Y));
            }
            return;
        }
        strip.themHitboxDat(this);
    }

    @Override
    public float getChieuRongMap() {
        if (offline != null) return offline.chieuRong();
        return mapId == 39 ? MAP_WIDTH : strip.chieuRong();
    }

    @Override
    public float getChieuCaoMap() {
        if (offline != null) return offline.chieuCao();
        return mapId == 39 ? MAP_HEIGHT : strip.chieuCao();
    }

    public void ve(SpriteBatch batch) {
        if (offline != null) {
            offline.ve(batch);
            // Trang tri offline (item_bg) ve tren terrain; MapTileScreen
            // chi dung hardcode napTrangTri khi coDuLieuItemBg() == false.
            if (itemBg != null) itemBg.ve(batch);
        } else {
            strip.ve(batch);
        }
    }

    /** True khi map offline co item_bg de ve (Dot C). */
    public boolean coDuLieuItemBg() {
        return itemBg != null && itemBg.coDuLieu();
    }

    public float yMatDatTaiCot(int cot) {
        if (offline != null) return offline.yMatDatTaiCot(cot);
        if (mapId == 39) {
            // Map 39 khong co tile grid offline; strip chi ve nen
            // (hien thi o GROUND_SURFACE_Y). Neu tra ve gia tri grid
            // thi datNhanVatTrenMatDat/itemBg/map-trang-tri se dat sai.
            return GROUND_SURFACE_Y;
        }
        return strip.yMatDatTaiCot(cot);
    }

    public boolean coNuocTaiCot(int cot) {
        return offline != null ? false : strip.coNuocTaiCot(cot);
    }

    public MapTileOffline getOffline() {
        return offline;
    }

    public MapTileJ2me getTileMap() {
        return strip;
    }
}
