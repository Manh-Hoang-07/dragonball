package dragonball.game.map;

/**
 * Parse/validate du lieu tile grid (.dat) theo dinh dang offline:
 * byte 0 = so cot (w), byte 1 = so hang (h), tiep theo h*w byte grid
 * (doc theo hang, hang 0 la hang tren cung). 1 byte = 1 tile, 0 = trong.
 *
 * Converter (tools/offline-map-migration/Convert-TileData.ps1) cat file
 * offline ve dung 2 + w*h byte (22 file offline co 1 byte thua o cuoi,
 * server cu doc dung h*w byte dau roi bo qua). Lop nay chi cho phep
 * dung du do: len >= 2 + w*h, w/h > 0; byte thua o cuoi duoc bo qua.
 *
 * TileTop: tap tile "đứng được" cua tile set (entry tileId == 2 trong
 * tile_set_info). File map/j2me/tile_top_<tileId>.dat: byte 0 = so luong,
 * tiep theo la cac byte gia tri tile.
 */
public final class TileGrid {
    public static final int KICH_THUOC_O = 24;

    private TileGrid() {}

    /**
     * Doc grid tu raw bytes. Tra ve mang w*h (copy, chi w*h byte dau sau
     * header). Throw IllegalArgumentException neu raw null, qua ngan,
     * w/h <= 0, hoac len < 2 + w*h.
     */
    public static int[] docGrid(byte[] raw) {
        if (raw == null) {
            throw new IllegalArgumentException("tile data null");
        }
        if (raw.length < 2) {
            throw new IllegalArgumentException("tile data qua ngan: " + raw.length + " byte");
        }
        int w = raw[0] & 0xFF;
        int h = raw[1] & 0xFF;
        if (w <= 0 || h <= 0) {
            throw new IllegalArgumentException("kich thuoc tile khong hop le: w=" + w + " h=" + h);
        }
        if (raw.length < 2 + w * h) {
            throw new IllegalArgumentException(
                "tile data thieu byte: can " + (2 + w * h) + ", co " + raw.length);
        }
        int[] grid = new int[w * h];
        for (int i = 0; i < grid.length; i++) {
            grid[i] = raw[2 + i] & 0xFF;
        }
        return grid;
    }

    /** So cot tu header (khong validate body). */
    public static int soCot(byte[] raw) {
        return raw == null || raw.length < 2 ? 0 : (raw[0] & 0xFF);
    }

    /** So hang tu header (khong validate body). */
    public static int soHang(byte[] raw) {
        return raw == null || raw.length < 2 ? 0 : (raw[1] & 0xFF);
    }

    /** Doc tile_top_<tileId>.dat: byte 0 = count, tiep theo count byte. */
    public static int[] docTileTop(byte[] raw) {
        if (raw == null || raw.length < 1) {
            throw new IllegalArgumentException("tile_top data qua ngan");
        }
        int count = raw[0] & 0xFF;
        if (raw.length < 1 + count) {
            throw new IllegalArgumentException(
                "tile_top thieu byte: can " + (1 + count) + ", co " + raw.length);
        }
        int[] out = new int[count];
        for (int i = 0; i < count; i++) {
            out[i] = raw[1 + i] & 0xFF;
        }
        return out;
    }

    /** tile > 0 va thuoc tap tileTop. */
    public static boolean laTileTop(int tile, int[] tileTop) {
        if (tile <= 0 || tileTop == null) return false;
        for (int v : tileTop) {
            if (v == tile) return true;
        }
        return false;
    }

    /** tile thuoc bang tra nhanh tileTopSet (0 khong bao gio la tileTop). */
    public static boolean laTileTop(int tile, boolean[] tileTopSet) {
        return tile > 0 && tileTopSet != null && tile < tileTopSet.length && tileTopSet[tile];
    }

    /** Bang tra nhanh tileTop -> boolean[256]. */
    public static boolean[] tileTopSet(int[] tileTop) {
        boolean[] set = new boolean[256];
        if (tileTop != null) {
            for (int v : tileTop) {
                if (v >= 0 && v < 256) set[v] = true;
            }
        }
        return set;
    }
}
