package dragonball.game.map;

import org.junit.jupiter.api.Test;

import java.util.Collections;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

class MapDataCacheTest {
    @Test
    void storesAndReturnsNpcDataByMapId() {
        MapDataCache cache = new MapDataCache();
        assertFalse(cache.daCo(39));

        cache.luu(39, Collections.emptyList());

        assertTrue(cache.daCo(39));
        assertEquals(Collections.emptyList(), cache.lay(39));
    }
}
