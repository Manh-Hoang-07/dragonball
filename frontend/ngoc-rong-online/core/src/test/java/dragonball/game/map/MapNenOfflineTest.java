package dragonball.game.map;

import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

class MapNenOfflineTest {
    @Test
    void dotDMoiMapCoTileOfflineDeuNapNpcOffline() {
        // Map co tileId > 0 (trong map_template) deu goi getOfflineNpcsForMap;
        // map khong co spawn thi server tra [].
        assertTrue(MapLifecycle.coDuLieuOffline(21));
        assertTrue(MapLifecycle.coDuLieuOffline(22));
        assertTrue(MapLifecycle.coDuLieuOffline(23));
        assertTrue(MapLifecycle.coDuLieuOffline(57));
        assertTrue(MapLifecycle.coDuLieuOffline(1));
        assertTrue(MapLifecycle.coDuLieuOffline(147));
        // Map repo-only khong co tileId (153/182/200) thi khong goi.
        assertFalse(MapLifecycle.coDuLieuOffline(153));
        assertFalse(MapLifecycle.coDuLieuOffline(182));
        assertFalse(MapLifecycle.coDuLieuOffline(200));
    }
}
