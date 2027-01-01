package dragonball.game.map;

import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertTrue;

class MapNenOfflineTest {
    @Test
    void chiMapCoSpawnOfflineMoiNapNpcOffline() {
        assertTrue(MapLifecycle.coDuLieuOffline(21));
        assertTrue(MapLifecycle.coDuLieuOffline(22));
        assertTrue(MapLifecycle.coDuLieuOffline(23));
        assertTrue(MapLifecycle.coDuLieuOffline(57));
        assertFalse(MapLifecycle.coDuLieuOffline(39));
        assertFalse(MapLifecycle.coDuLieuOffline(147));
        assertFalse(MapLifecycle.coDuLieuOffline(1));
    }

    @Test
    void chiTenCoAssetMoiMapSangKhoa() {
        assertEquals("ong_gohan", MapNen.khoaAssetTuTenOffline("Ông Gôhan"));
        assertEquals("ruong_do", MapNen.khoaAssetTuTenOffline("Rương đồ"));
        assertNull(MapNen.khoaAssetTuTenOffline("Đậu thần"));
        assertNull(MapNen.khoaAssetTuTenOffline("Karin"));
        assertNull(MapNen.khoaAssetTuTenOffline(null));
        assertNull(MapNen.khoaAssetTuTenOffline(""));
    }
}
