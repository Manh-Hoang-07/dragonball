package dragonball.game.map;

import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

class MapWaypointTest {
    // Waypoint that map 0 (Lang Aru) -> map 1 (Doi hoa cuc) trong mad.sql.
    private final MapWaypoint doiHoaCuc =
        new MapWaypoint(0, "Doi hoa cuc", 1224, 408, 1248, 432, false, false, 1, 60, 384);

    @Test
    void chuaRectTheoSql() {
        assertTrue(doiHoaCuc.chua(1224, 408));
        assertTrue(doiHoaCuc.chua(1248, 432));
        assertTrue(doiHoaCuc.chua(1230, 420));
        assertFalse(doiHoaCuc.chua(1223, 420));
        assertFalse(doiHoaCuc.chua(1249, 420));
        assertFalse(doiHoaCuc.chua(1230, 433));
    }

    @Test
    void dinhDenDungMapsJson() {
        assertEquals(1, doiHoaCuc.goMap);
        assertEquals(60, doiHoaCuc.goX);
        assertEquals(384, doiHoaCuc.goY);
        assertFalse(doiHoaCuc.laOffline());
    }

    @Test
    void waypointOfflineCuaMap39() {
        // Map 39 (Vach nui Aru) -> Nha Gohan (21), isOffline=1 trong mad.sql.
        MapWaypoint wp = new MapWaypoint(39, "Nha Gohan", 744, 360, 768, 384,
            false, true, 21, 60, 336);
        assertTrue(wp.laOffline());
        assertTrue(wp.chua(750, 370));
    }
}
