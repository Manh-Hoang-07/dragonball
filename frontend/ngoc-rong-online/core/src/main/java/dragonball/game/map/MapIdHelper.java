package dragonball.game.map;

/**
 * Ten map gui tu server ("Map 39", "Làng Aru", ...) -> mapId.
 * Cac map offline dung id trong map_bases (map_template); ten tieng Viet
 * cua cac map do duoc tra ve id qua bang nay (id thuc trong DB).
 * Id cu 1001-1010 (screen rieng) da xoa, khong tra ve nua.
 */
public final class MapIdHelper {
    private MapIdHelper() {}

    public static int layMapId(String tenMap) {
        if (tenMap == null) return 0;
        switch (tenMap) {
            case "Nhà Gôhan":   return 1;
            case "Làng Aru":    return 2;
            case "Đồi Hoa Cúc": return 3;
            default: break;
        }
        if (tenMap.startsWith("Map ")) {
            try {
                int id = Integer.parseInt(tenMap.substring(4).trim());
                if (MapTileIds.tileIdFor(id) > 0 || id == 39 || id == 40
                        || id == 41 || id == 153 || id == 182 || id == 200) {
                    return id;
                }
            } catch (NumberFormatException ignored) {
            }
        }
        return 0;
    }
}
