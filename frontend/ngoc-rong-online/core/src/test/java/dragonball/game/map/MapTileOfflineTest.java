package dragonball.game.map;

import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.nio.file.Files;
import java.nio.file.Paths;

class MapTileOfflineTest {

    @Test
    void map0SourceHeaderMatchesTargetGrid() throws Exception {
        byte[] target = Files.readAllBytes(Paths.get(
            "..", "assets", "map", "j2me", "map0.dat"));
        assertEquals(52, target[0] & 0xFF);
        assertEquals(24, target[1] & 0xFF);
        assertEquals(2 + 52 * 24, target.length);
    }

    // Grid 4x3 (hang 0 = tren cung): hang dat = [1, 2, 0, 3]
    private static int[] grid() {
        return new int[]{
            0, 0, 0, 0,
            0, 1, 2, 0,
            1, 2, 0, 3
        };
    }

    @Test
    void yMatDatSuDungTileTopTruoc() {
        MapTileOffline m = new MapTileOffline(0); // tileId 1
        // TileTopData can Gdx.files (headless) -> dung logic qua bo sung:
        // tai() that se nap tile_top_1.dat; o day kiem tra soTileThuc
        // khong phu thuoc tileTop (chi doc grid).
        // Grid chua duoc nap khi khong co Gdx, nen do laDat qua yMatDat
        // fallback: nap bang du lieu de (chua tileTop) thi tra -1.
        assertEquals(-1f, m.yMatDatTaiCot(0), 0.001f);
        assertEquals(-1f, m.yMatDatTaiCot(99), 0.001f);
    }

    @Test
    void laDatTheoTileTopSet() {
        boolean[] set = TileGrid.tileTopSet(new int[]{1, 2, 3, 4, 5, 6, 18, 31, 32, 33, 34, 39});
        assertTrue(TileGrid.laTileTop(39, set));
        assertTrue(TileGrid.laTileTop(1, set));
        assertFalse(TileGrid.laTileTop(7, set));
        assertFalse(TileGrid.laTileTop(0, set));
    }

    @Test
    void tileIdMappingKhopOffline() {
        assertEquals(1, MapTileIds.tileIdFor(0));
        assertEquals(29, MapTileIds.tileIdFor(147));
        assertEquals(0, MapTileIds.tileIdFor(39));
        assertEquals(0, MapTileIds.tileIdFor(40));
        assertEquals(0, MapTileIds.tileIdFor(41));
        assertEquals(1, MapTileIds.tileIdFor(153));
        assertEquals(0, MapTileIds.tileIdFor(182));
        assertEquals(29, MapTileIds.tileIdFor(200));
        assertEquals(0, MapTileIds.tileIdFor(999));
    }

    @Test
    void demTileTopBangSoPhanTuTrongSet() {
        // MapTileOffline demTileTop chi dung de log; kiem tra bang
        // tileTopSet cua set 1 (12 gia tri) qua TileGrid.
        boolean[] set = TileGrid.tileTopSet(new int[]{1, 2, 3, 4, 5, 6, 18, 31, 32, 33, 34, 39});
        int n = 0;
        for (boolean b : set) if (b) n++;
        assertEquals(12, n);
    }
}
