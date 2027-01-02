package dragonball.game.map;
import dragonball.game.map.MapLifecycle;

public final class MapLifecycle {
    private MapLifecycle() {}

    public enum MapKind {
        STANDARD,
        J2ME_TILE
    }

    public static MapKind kindForMapId(int mapId) {
        return MapTileIds.tileIdFor(mapId) > 0
            ? MapKind.J2ME_TILE : MapKind.STANDARD;
    }

    public static boolean shouldLoadServerData(int mapId) {
        return mapId >= 0;
    }

    public static boolean isPortalMap(int mapId) {
        return false;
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
