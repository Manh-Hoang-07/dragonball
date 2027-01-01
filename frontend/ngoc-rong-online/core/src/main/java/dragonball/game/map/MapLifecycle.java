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
     * 21/22/23 (nha) + 57. map 39/40/41 dung chuoi portal ve nha nay,
     * khong co spawn offline. Map khong co trong danh sach nay thi
     * MapNen.khoiTao bo qua goi getOfflineNpcsForMap.
     */
    public static boolean coDuLieuOffline(int mapId) {
        return mapId == 21 || mapId == 22 || mapId == 23 || mapId == 57;
    }
}
