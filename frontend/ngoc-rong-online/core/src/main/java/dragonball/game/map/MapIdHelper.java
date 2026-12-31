package dragonball.game.map;
import dragonball.game.map.MapIdHelper;

public class MapIdHelper {
    public static int layMapId(String tenMap) {
        if (tenMap == null) return 0;
        switch (tenMap) {
            case "Nhà Gôhan":   return 1;
            case "Làng Aru":    return 2;
            case "Đồi Hoa Cúc": return 3;
            case "Map 39":      return 39;
            case "Map 40":      return 40;
            case "Map 41":      return 41;
            case "Map 147":     return 147;
            case "Map 153":     return 153;
            case "Map 182":     return 182;
            case "Map 200":     return 200;
            case "Đồi Hoa Cúc Mới": return 1001;
            case "Rừng Xanh": return 1002;
            case "Động Cửa": return 1003;
            case "Cao Nguyên Xayda": return 1004;
            case "Băng Namek": return 1005;
            case "Sơn Đồng Namek": return 1006;
            case "Đồi Mỏ Trái Đất": return 1007;
            case "Ruộng Lúa": return 1008;
            case "Sa Mạc Xayda": return 1009;
            case "Độ Đóng Băng": return 1010;
            default: return 0;
        }
    }
}
