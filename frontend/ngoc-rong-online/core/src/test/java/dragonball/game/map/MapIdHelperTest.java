package dragonball.game.map;

import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertEquals;

class MapIdHelperTest {
    @Test
    void mapsKnownNamesToStableIds() {
        assertEquals(1, MapIdHelper.layMapId("Nhà Gôhan"));
        assertEquals(2, MapIdHelper.layMapId("Làng Aru"));
        assertEquals(3, MapIdHelper.layMapId("Đồi Hoa Cúc"));
        assertEquals(39, MapIdHelper.layMapId("Map 39"));
        assertEquals(147, MapIdHelper.layMapId("Map 147"));
        assertEquals(200, MapIdHelper.layMapId("Map 200"));
        // Cac ten cu 1001-1010 (screen rieng) da xoa: khong tra id nua.
        assertEquals(0, MapIdHelper.layMapId("Sa Mạc Xayda"));
        assertEquals(0, MapIdHelper.layMapId("Map 1009"));
    }

    @Test
    void unknownNameReturnsZero() {
        assertEquals(0, MapIdHelper.layMapId("Map Không Tồn Tại"));
        assertEquals(0, MapIdHelper.layMapId(null));
    }
}
