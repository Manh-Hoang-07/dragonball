package dragonball.game.map;

import com.badlogic.gdx.Gdx;
import com.badlogic.gdx.files.FileHandle;
import com.badlogic.gdx.graphics.Texture;
import com.badlogic.gdx.graphics.g2d.SpriteBatch;
import com.badlogic.gdx.graphics.g2d.TextureRegion;

import java.util.HashMap;
import java.util.Map;

/**
 * Renderer tile offline theo tileId (nguon: Nro-Offline src.zip
 * data/girlkun/res/x2/<tileId>$<tileValue>, 48x48 px, ve 1:1 theo
 * tile KICH_THUOC_O=24 de khong doi he toa do the gioi).
 *
 * Mo hinh (da kiem chung tu mad.jar + maps.json):
 *  - map_template.tile_id = 1..31. File .dat (tile_map_data) chi chua
 *    gia tri tile trong set (0 = trong suot, >0 = tileValue).
 *  - tile_set_info: 31 set, moi set co entry tileId == 2 la tap
 *    tileTop ("dat dung duoc") -> TileTopData / tile_top_<tileId>.dat.
 *  - Client x2 tai tung PNG theo "tileId$tileValue"; renderer nay
 *    tai tu assets/map/j2me/tile_<tileId>_<value>.png, cache theo
 *    (tileId, value). Tile thieu asset (23$42, 24$23, 25$23, 27$17
 *    va cac tile mep 48x2: 1$40, 2$36, 4$20, 8$44, 12$35) thi bo ve
 *    nhung van dung cho hitbox/yMatDat theo tileTop.
 *
 * Don vi logic van la 24px/o nhu truoc (TileGrid, Monster, HUD,
 * MapTileScreen deu tinh cot theo KICH_THUOC_O=24); chi hinh anh
 * co do phan giai cao hon va duoc ve voi kich thuoc 24x24.
 *
 * Cot bien (cot 0 va cot soCot-1) thuong la cot "tuong" cua client
 * (59/143 map co cot bien toan tileTop chay ca chieu cao, vi du map 0
 * cot 0/51 toan tile 39). Cac ham tim mat dat doi cot bien sang cot
 * ke ben (cotKeBen) thay vi lay tran/day cua cot tuong, va
 * themHitboxDat bo qua cot bien de dau/cuoi map khong bit lai nhan
 * vat nhu truoc. Tile bien 48x2 (1$40, 2$36, 4$20, 8$44, 12$35) duoc
 * ve o vi tri day cua o thay vi bi bo.
 */
public class MapTileOffline {
    public static final int KICH_THUOC_O = 24;
    public static final int TILE_IMAGE_SIZE = 48;

    // Cache global: (tileId, tileValue) -> region, null = da kiem tra, thieu.
    private static final Map<Long, TileAnh> CACHE = new HashMap<>();

    private final int mapId;
    private final int tileId;

    private int soCot;
    private int soHang;
    private int[] grid;            // w*h, gia tri tile 0..255, hang 0 = tren cung
    private boolean[] tileTopSet;  // tileTop cua tileId (boolean[256])

    public MapTileOffline(int mapId) {
        this.mapId = mapId;
        this.tileId = MapTileIds.tileIdFor(mapId);
    }

    public int getTileId() {
        return tileId;
    }

    public void tai() {
        grid = null;
        tileTopSet = null;
        try {
            byte[] raw = Gdx.files.internal("map/j2me/map" + mapId + ".dat").readBytes();
            grid = TileGrid.docGrid(raw);
            soCot = TileGrid.soCot(raw);
            soHang = TileGrid.soHang(raw);
        } catch (Exception e) {
            Gdx.app.error("MapTileOffline", "Khong doc duoc map " + mapId, e);
            soCot = 0;
            soHang = 0;
        }
        tileTopSet = tileId > 0 ? TileTopData.lay(tileId) : null;
        if (tileTopSet == null) tileTopSet = new boolean[256];
        Gdx.app.debug("MapTileOffline",
            "map " + mapId + " tileId=" + tileId + ": " + soCot + "x" + soHang
                + " tileTop=" + demTileTop());
    }

    private int demTileTop() {
        int n = 0;
        for (boolean b : tileTopSet) if (b) n++;
        return n;
    }

    /** Cache tile: region co kich thuoc texture that de ve dung tile mep 48x2. */
    private static final class TileAnh {
        final TextureRegion region;
        final int w, h;
        TileAnh(TextureRegion region, int w, int h) {
            this.region = region; this.w = w; this.h = h;
        }
    }

    private TileAnh layTile(int tile) {
        if (tile <= 0 || tileId <= 0) return null;
        long key = ((long) tileId << 8) | (tile & 0xFF);
        if (CACHE.containsKey(key)) return CACHE.get(key);
        FileHandle h = Gdx.files.internal("map/j2me/tile_" + tileId + "_" + tile + ".png");
        if (!h.exists()) {
            CACHE.put(key, null);
            return null;
        }
        try {
            Texture tex = new Texture(h);
            int w = tex.getWidth();
            int hh = tex.getHeight();
            if (w != TILE_IMAGE_SIZE || (hh != TILE_IMAGE_SIZE && hh != 2)) {
                // Kich thuoc ngoai 48x48/48x2 khong thuoc he tile; bo.
                tex.dispose();
                CACHE.put(key, null);
                return null;
            }
            TileAnh a = new TileAnh(new TextureRegion(tex, 0, 0, w, hh), w, hh);
            CACHE.put(key, a);
            return a;
        } catch (Exception e) {
            Gdx.app.error("MapTileOffline", "Khong nap duoc tile " + tileId + "$" + tile, e);
            CACHE.put(key, null);
            return null;
        }
    }

    public void ve(SpriteBatch batch) {
        if (grid == null) return;
        for (int r = 0; r < soHang; r++) {
            for (int c = 0; c < soCot; c++) {
                int tile = grid[r * soCot + c];
                if (tile == 0) continue;
                TileAnh anh = layTile(tile);
                if (anh == null) continue;
                float yDay = (soHang - 1 - r) * (float) KICH_THUOC_O;
                if (anh.h == TILE_IMAGE_SIZE) {
                    batch.draw(anh.region, c * (float) KICH_THUOC_O, yDay,
                        KICH_THUOC_O, KICH_THUOC_O);
                } else {
                    // Tile mep 48x2: dai ngang o, cao 1px logic; neo
                    // day o day cua o de khong lam mat day bien.
                    batch.draw(anh.region, c * (float) KICH_THUOC_O,
                        yDay + KICH_THUOC_O - 1f, KICH_THUOC_O, 1f);
                }
            }
        }
    }

    public void themHitboxDat(MapCoBan map) {
        if (grid == null || soCot == 0 || soHang == 0) return;
        boolean[][] laBuc = napBucMotChieu(map);
        // Cot bien (0 va soCot-1) la "tuong" cua client: bo qua khi tao
        // hitbox dat. Khong bo thi cot bien toan tileTop tro thanh tuong
        // dat chieu cao = chieu cao map (map 0: cot 0/51), nhan vat
        // khong the cham mep map.
        for (int c = 1; c < soCot - 1; c++) {
            int r = 0;
            while (r < soHang) {
                if (!laDat(r, c) || laBuc[r][c]) {
                    r++;
                    continue;
                }
                int rTop = r;
                while (r < soHang && laDat(r, c) && !laBuc[r][c]) r++;
                float y = (soHang - r) * (float) KICH_THUOC_O;
                float h = (r - rTop) * (float) KICH_THUOC_O;
                map.LayDanhSachDat().add(new HitboxDat(
                    c * (float) KICH_THUOC_O, y, (float) KICH_THUOC_O, h));
            }
        }
    }

    /** Dat = tileTop cua tile set; fallback byte != 0 khi tileTop rong. */
    private boolean laDat(int r, int c) {
        int tile = grid[r * soCot + c];
        if (tile <= 0) return false;
        if (tileTopSet == null || demTileTop() == 0) return true;
        return tile < 256 && tileTopSet[tile];
    }

    private boolean[][] napBucMotChieu(MapCoBan map) {
        boolean[][] laBuc = new boolean[soHang][soCot];
        try {
            FileHandle h = Gdx.files.internal("map/j2me/map" + mapId + "_buc.dat");
            if (!h.exists()) return laBuc;
            byte[] d = h.readBytes();
            if (d.length < 1) return laBuc;
            int soRun = d[0] & 0xFF;
            for (int i = 0; i < soRun && 1 + i * 3 + 2 < d.length; i++) {
                int row = d[1 + i * 3] & 0xFF;
                int c0 = d[2 + i * 3] & 0xFF;
                int len = d[3 + i * 3] & 0xFF;
                if (row < 0 || row >= soHang || c0 < 0 || c0 + len > soCot) continue;
                for (int c = c0; c < c0 + len; c++) laBuc[row][c] = true;
                float y = (soHang - 1 - row) * (float) KICH_THUOC_O;
                HitboxDat buc = new HitboxDat(
                    c0 * (float) KICH_THUOC_O, y,
                    len * (float) KICH_THUOC_O, (float) KICH_THUOC_O);
                buc.motChieu = true;
                map.LayDanhSachDat().add(buc);
            }
        } catch (Exception e) {
            Gdx.app.error("MapTileOffline", "Khong doc duoc map" + mapId + "_buc.dat", e);
        }
        return laBuc;
    }

    /**
     * Cot bien (0 / soCot-1) la "tuong" cua client: mac dinh toan bo
     * cac hang deu la tileTop. Doi cot bien sang cot ke ben de cac
     * ham tim mat dat khong lay duoc tran/day cua cot tuong lam
     * mat dat. Cot 0 -> 1, cot soCot-1 -> soCot-2; soCot <= 1 tra
     * nguyen cot (map 1 cot khong co cot ke ben).
     */
    static int cotKeBen(int cot, int soCot) {
        if (soCot <= 1 || cot < 0 || cot >= soCot) return cot;
        if (cot == 0) return 1;
        if (cot == soCot - 1) return soCot - 2;
        return cot;
    }

    /**
     * Toa do Y (the gioi, goc duoi-trai) cua mat dat tren cung cua cot:
     * o tileTop dau tien theo cot (tu tren xuong), fallback o != 0.
     * Cot khong co dat thi tra -1.
     */
    public float yMatDatTaiCot(int cot) {
        if (grid == null) return -1f;
        cot = cotKeBen(cot, soCot);
        if (cot < 0 || cot >= soCot) return -1f;
        return tinhYMatDatTaiCot(grid, soCot, soHang, tileTopSet, cot);
    }

    /** Logic tinh yMatDat (thuần Java, de test khong can Gdx). */
    static float tinhYMatDatTaiCot(int[] grid, int soCot, int soHang,
                                   boolean[] tileTopSet, int cot) {
        if (grid == null || cot < 0 || cot >= soCot) return -1f;
        for (int r = 0; r < soHang; r++) {
            int tile = grid[r * soCot + cot];
            if (tile > 0 && tile < 256 && tileTopSet[tile]) {
                return (soHang - r) * (float) KICH_THUOC_O;
            }
        }
        for (int r = 0; r < soHang; r++) {
            if (grid[r * soCot + cot] != 0) {
                return (soHang - r) * (float) KICH_THUOC_O;
            }
        }
        return -1f;
    }

    /**
     * Y cua day tileTop tai hang r (0-indexed tu tren file) cua cot cot,
     * tra -1 neu hang/cot khong hop le. Dung cho MapItemBgRenderer:
     * item_bg f2 la hang tile trong he DB (f2 + 5 = hang file), nen
     * day asset phai nam o day tileTop cua hang do, khong phai tileTop
     * dau tien hay cuoi cung cua cot.
     */
    public float yDayTileTopTaiHang(int cot, int hang) {
        if (grid == null) return -1f;
        return tinhYDayTileTopTaiHang(grid, soCot, soHang, tileTopSet, cot, hang);
    }

    /** Logic tinh yDayTileTopTaiHang (thuần Java, de test khong can Gdx). */
    static float tinhYDayTileTopTaiHang(int[] grid, int soCot, int soHang,
                                        boolean[] tileTopSet, int cot, int hang) {
        if (grid == null || cot < 0 || cot >= soCot || hang < 0 || hang >= soHang) {
            return -1f;
        }
        int tile = grid[hang * soCot + cot];
        if (tile <= 0 || tile >= 256 || !tileTopSet[tile]) return -1f;
        return (soHang - hang) * (float) KICH_THUOC_O;
    }

    /**
     * Mat dat cuoi cung cua cot (hang cao nhat trong file). Chi dung
     * lam fallback khi f2 khong tro vao tileTop tai hang f2+5.
     */
    public float yMatDatCuoiCuaCot(int cot) {
        if (grid == null) return -1f;
        cot = cotKeBen(cot, soCot);
        if (cot < 0 || cot >= soCot) return -1f;
        return tinhYMatDatCuoiCuaCot(grid, soCot, soHang, tileTopSet, cot);
    }

    /** Logic tinh yMatDatCuoiCuaCot (thuần Java, de test khong can Gdx). */
    static float tinhYMatDatCuoiCuaCot(int[] grid, int soCot, int soHang,
                                       boolean[] tileTopSet, int cot) {
        if (grid == null || cot < 0 || cot >= soCot) return -1f;
        for (int r = soHang - 1; r >= 0; r--) {
            int tile = grid[r * soCot + cot];
            if (tile > 0 && tile < 256 && tileTopSet[tile]) {
                return (soHang - r) * (float) KICH_THUOC_O;
            }
        }
        return -1f;
    }

    /** Hang file (0-indexed tu tren) tu f2 cua item_bg: f2 + 5. */
    static int hangFileTuF2(int f2) {
        return f2 + 5;
    }

    public float chieuRong() {
        return soCot * (float) KICH_THUOC_O;
    }

    public float chieuCao() {
        return soHang * (float) KICH_THUOC_O;
    }

    public int soHang() {
        return soHang;
    }

    /** So tile co ban dung trong file .dat (chi de log/kiem tra). */
    public int soTileThuc() {
        int max = 0;
        if (grid != null) for (int v : grid) if (v > max) max = v;
        return max;
    }

    public static void giaiPhongCache() {
        for (TileAnh a : CACHE.values()) {
            if (a != null) a.region.getTexture().dispose();
        }
        CACHE.clear();
    }
}
