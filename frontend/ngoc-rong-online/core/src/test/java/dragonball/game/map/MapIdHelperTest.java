package dragonball.game.map;

import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertEquals;

class MapIdHelperTest {
    @Test
    void mapsKnownNamesToStableIds() {
        assertEquals(21, MapIdHelper.layMapId("Nhà Gôhan"));
        assertEquals(0, MapIdHelper.layMapId("Làng Aru"));
        assertEquals(1, MapIdHelper.layMapId("Đồi Hoa Cúc"));
        assertEquals(39, MapIdHelper.layMapId("Map 39"));
        assertEquals(147, MapIdHelper.layMapId("Map 147"));
        assertEquals(173, MapIdHelper.layMapId("Map 173"));
        // Cac ten cu 1001-1010 (screen rieng) da xoa: khong tra id nua.
        assertEquals(-1, MapIdHelper.layMapId("Sa Mạc Xayda"));
        assertEquals(-1, MapIdHelper.layMapId("Map 1009"));
    }

    @Test
    void unknownNameReturnsZero() {
        assertEquals(-1, MapIdHelper.layMapId("Map Không Tồn Tại"));
        assertEquals(-1, MapIdHelper.layMapId(null));
    }
}
