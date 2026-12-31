package dragonball.realtime.client;

import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

class RealtimeFeatureSupportTest {
    @Test
    void matchesBackendImplementation() {
        assertTrue(RealtimeFeatureSupport.isSupported(RealtimeFeatureSupport.Feature.PLAYER_MOVEMENT));
        assertTrue(RealtimeFeatureSupport.isSupported(RealtimeFeatureSupport.Feature.PLAYER_SYNC));
        assertTrue(RealtimeFeatureSupport.isSupported(RealtimeFeatureSupport.Feature.MONSTER_COMBAT));
        assertFalse(RealtimeFeatureSupport.isSupported(RealtimeFeatureSupport.Feature.CHAT));
        assertFalse(RealtimeFeatureSupport.isSupported(RealtimeFeatureSupport.Feature.TRADE));
        assertFalse(RealtimeFeatureSupport.isSupported(RealtimeFeatureSupport.Feature.COSMETIC));
        assertFalse(RealtimeFeatureSupport.isSupported(RealtimeFeatureSupport.Feature.WISH));
    }
}
