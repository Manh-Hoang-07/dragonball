package dragonball.game.map;

import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

class MapLifecycleTest {
    @Test
    void distinguishesJ2meAndStandardMaps() {
        assertEquals(MapLifecycle.MapKind.J2ME_TILE, MapLifecycle.kindForMapId(39));
        assertEquals(MapLifecycle.MapKind.J2ME_TILE, MapLifecycle.kindForMapId(200));
        assertEquals(MapLifecycle.MapKind.STANDARD, MapLifecycle.kindForMapId(2));
    }

    @Test
    void serverDataAndMapTransitionRulesStayStable() {
        assertFalse(MapLifecycle.shouldLoadServerData(0));
        assertTrue(MapLifecycle.shouldLoadServerData(39));
        assertTrue(MapLifecycle.isPortalMap(39));
        assertFalse(MapLifecycle.isPortalMap(147));
    }
}
