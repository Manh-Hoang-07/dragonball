package dragonball.game.map;
import dragonball.game.map.MapLifecycle;

public final class MapLifecycle {
    private MapLifecycle() {}

    public enum MapKind {
        STANDARD,
        J2ME_TILE
    }

    public static MapKind kindForMapId(int mapId) {
        switch (mapId) {
            case 39:
            case 40:
            case 41:
            case 147:
            case 153:
            case 182:
            case 200:
                return MapKind.J2ME_TILE;
            default:
                return MapKind.STANDARD;
        }
    }

    public static boolean shouldLoadServerData(int mapId) {
        return mapId != 0;
    }

    public static boolean isPortalMap(int mapId) {
        return mapId == 39 || mapId == 40 || mapId == 41;
    }

    /**
     * Map co NPC offline trong map_npc_spawns (seed offline_maps_seed.sql):
     * Dot D: moi map co tile offline (MapTileIds.tileIdFor > 0) deu duoc
     * goi getOfflineNpcsForMap. Map strip fallback 39/40/41/153/182/200
     * khong co trong map_template (tileId == 0) nen khong goi. Map khong
     * co spawn thi server tra [].
     */
    public static boolean coDuLieuOffline(int mapId) {
        return MapTileIds.tileIdFor(mapId) > 0;
    }
}
