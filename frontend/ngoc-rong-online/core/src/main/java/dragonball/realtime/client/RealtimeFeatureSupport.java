package dragonball.realtime.client;

public final class RealtimeFeatureSupport {
    private RealtimeFeatureSupport() {}

    public enum Feature {
        PLAYER_MOVEMENT,
        PLAYER_SYNC,
        MONSTER_COMBAT,
        CHAT,
        TRADE,
        COSMETIC,
        WISH
    }

    public static boolean isSupported(Feature feature) {
        switch (feature) {
            case PLAYER_MOVEMENT:
            case PLAYER_SYNC:
            case MONSTER_COMBAT:
                return true;
            case CHAT:
            case TRADE:
            case COSMETIC:
            case WISH:
                return false;
            default:
                return false;
        }
    }
}
