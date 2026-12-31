package dragonball.game.map;

import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertEquals;

class MapIdHelperTest {
    @Test
    void mapsKnownNamesToStableIds() {
        assertEquals(1, MapIdHelper.layMapId("Nhà Gôhan"));
        assertEquals(39, MapIdHelper.layMapId("Map 39"));
        assertEquals(1009, MapIdHelper.layMapId("Sa Mạc Xayda"));
    }

    @Test
    void unknownNameReturnsZero() {
        assertEquals(0, MapIdHelper.layMapId("Map Không Tồn Tại"));
        assertEquals(0, MapIdHelper.layMapId(null));
    }
}
