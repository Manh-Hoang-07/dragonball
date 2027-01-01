package dragonball.game.map;

import com.badlogic.gdx.Gdx;
import com.badlogic.gdx.files.FileHandle;

/**
 * Bang tileTop theo tileId (tileId 1..31, index = tileId - 1).
 * Tai tu assets/map/j2me/tile_top_<tileId>.dat (sinh tu tile_set_info,
 * entry tileId == 2 cua tung set) bang {@link TileGrid#docTileTop}.
 * Chi load 1 lan; tileId khong co file thi tra null (hanh vi cu: hitbox
 * theo byte != 0, yMatDat theo cot dau tien co byte != 0).
 */
public final class TileTopData {
    private static final boolean[][] cache = new boolean[32][];

    private TileTopData() {}

    public static boolean[] lay(int tileId) {
        if (tileId < 1 || tileId > 31) return null;
        boolean[] cached = cache[tileId];
        if (cached != null) return cached;
        try {
            FileHandle h = Gdx.files.internal("map/j2me/tile_top_" + tileId + ".dat");
            if (!h.exists()) {
                cache[tileId] = new boolean[0];
                return cache[tileId];
            }
            boolean[] set = TileGrid.tileTopSet(TileGrid.docTileTop(h.readBytes()));
            cache[tileId] = set;
            return set;
        } catch (Exception ignored) {
            return null;
        }
    }

    public static boolean laTileTop(int tileId, int tile) {
        boolean[] set = lay(tileId);
        return set != null && tile >= 0 && tile < 256 && set[tile];
    }
}
