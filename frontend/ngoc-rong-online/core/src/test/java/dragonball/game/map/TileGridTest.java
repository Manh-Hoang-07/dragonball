package dragonball.game.map;

import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertArrayEquals;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

class TileGridTest {
    @Test
    void readsGridHeaderAndKeepsFirstWTimesHBytes() {
        // w=2 h=2, grid [1,0, 3,4] + 1 byte thua o cuoi (nhu 22 file offline)
        byte[] raw = new byte[] { 2, 2, 1, 0, 3, 4, (byte) 99 };
        assertArrayEquals(new int[] { 1, 0, 3, 4 }, TileGrid.docGrid(raw));
        assertEquals(2, TileGrid.soCot(raw));
        assertEquals(2, TileGrid.soHang(raw));
    }

    @Test
    void rejectsShortOrBadHeader() {
        assertThrows(IllegalArgumentException.class, () -> TileGrid.docGrid(null));
        assertThrows(IllegalArgumentException.class, () -> TileGrid.docGrid(new byte[] { 2 }));
        assertThrows(IllegalArgumentException.class, () -> TileGrid.docGrid(new byte[] { 0, 2, 1, 2 }));
        assertThrows(IllegalArgumentException.class, () -> TileGrid.docGrid(new byte[] { 2, 2, 1, 0, 3 })); // thieu 1 byte
    }

    @Test
    void readsTileTopHeader() {
        assertArrayEquals(new int[] { 1, 2, 39 }, TileGrid.docTileTop(new byte[] { 3, 1, 2, 39 }));
        assertThrows(IllegalArgumentException.class, () -> TileGrid.docTileTop(new byte[] { 2, 1 }));
        assertThrows(IllegalArgumentException.class, () -> TileGrid.docTileTop(new byte[0]));
    }

    @Test
    void tileTopSetLookup() {
        boolean[] set = TileGrid.tileTopSet(new int[] { 1, 2, 39 });
        assertTrue(TileGrid.laTileTop(39, set));
        assertTrue(TileGrid.laTileTop(1, set));
        assertFalse(TileGrid.laTileTop(0, set));
        assertFalse(TileGrid.laTileTop(3, set));
        assertFalse(TileGrid.laTileTop(300, set));
    }

    @Test
    void tileIdMappingCoversOfflineMaps() {
        assertEquals(1, MapTileIds.tileIdFor(0));   // Lang Aru
        assertEquals(29, MapTileIds.tileIdFor(147)); // Thung Lung Huy Diet
        assertEquals(0, MapTileIds.tileIdFor(39));
        assertEquals(0, MapTileIds.tileIdFor(41));
        assertEquals(1, MapTileIds.tileIdFor(153));
        assertEquals(0, MapTileIds.tileIdFor(9999));
    }
}
