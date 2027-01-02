package dragonball.game.map;

import java.util.Collections;
import java.util.HashMap;
import java.util.Map;

/**
 * Ten map gui tu server ("Map 39", "Làng Aru", ...) -> mapId.
 * Cac map offline dung id trong map_bases (map_template); ten tieng Viet
 * cua cac map do duoc tra ve id qua bang nay (id thuc trong DB).
 * Id cu 1001-1010 (screen rieng) da xoa, khong tra ve nua.
 */
public final class MapIdHelper {
    private MapIdHelper() {}

    private static final Map<String, Integer> TEN_MAP = build();

    private static Map<String, Integer> build() {
        Map<String, Integer> m = new HashMap<>();
        m.put("Làng Aru", 0);
        m.put("Đồi hoa cúc", 1);
        m.put("Thung lũng tre", 2);
        m.put("Rừng nấm", 3);
        m.put("Rừng xương", 4);
        m.put("Đảo Kamê", 5);
        m.put("Đông Karin", 6);
        m.put("Làng Mori", 7);
        m.put("Đồi nấm tím", 8);
        m.put("Thị trấn Moori", 9);
        m.put("Thung lũng Namếc", 10);
        m.put("Thung lũng Maima", 11);
        m.put("Vực maima", 12);
        m.put("Đảo Guru", 13);
        m.put("Làng Kakarot", 14);
        m.put("Đồi hoang", 15);
        m.put("Làng Plant", 16);
        m.put("Rừng nguyên sinh", 17);
        m.put("Rừng thông Xayda", 18);
        m.put("Thành phố Vegeta", 19);
        m.put("Vách núi đen", 20);
        m.put("Nhà Gôhan", 21);
        m.put("Nhà Moori", 22);
        m.put("Nhà Broly", 23);
        m.put("Rừng Bamboo", 27);
        m.put("Rừng dương xỉ", 28);
        m.put("Nam Kamê", 29);
        m.put("Đảo Bulông", 30);
        m.put("Núi hoa vàng", 31);
        m.put("Núi hoa tím", 32);
        m.put("Nam Guru", 33);
        m.put("Đông Nam Guru", 34);
        m.put("Rừng cọ", 35);
        m.put("Rừng đá", 36);
        m.put("Thung lũng đen", 37);
        m.put("Bờ vực đen", 38);
        m.put("Vách núi Aru", 42);
        m.put("Vách núi Moori", 43);
        m.put("Vực Plant", 41);
        m.put("Vách núi Kakarot", 44);
        m.put("Thần điện", 45);
        m.put("Tháp Karin", 46);
        m.put("Rừng Karin", 47);
        m.put("Hành tinh Kaio", 48);
        m.put("Phòng tập thời gian", 49);
        m.put("Thánh địa Kaio", 50);
        m.put("Đấu trường", 51);
        m.put("Tường thành 1", 53);
        m.put("Tầng 3", 54);
        m.put("Tầng 1", 55);
        m.put("Tầng 2", 56);
        m.put("Tầng 4", 57);
        m.put("Đại hội võ thuật", 52);
        m.put("Tường thành 2", 58);
        m.put("Tường thành 3", 59);
        m.put("Trại độc nhãn 1", 60);
        m.put("Trại độc nhãn 2", 61);
        m.put("Trại độc nhãn 3", 62);
        m.put("Trại lính Fide", 63);
        m.put("Núi dây leo", 64);
        m.put("Núi cây quỷ", 65);
        m.put("Trại qủy già", 66);
        m.put("Mê Cung Chết Chóc", 67);
        m.put("Thung lũng Nappa", 68);
        m.put("Vực cấm", 69);
        m.put("Núi Appule", 70);
        m.put("Căn cứ Raspberry", 71);
        m.put("Thung lũng Raspberry", 72);
        m.put("Thung lũng chết", 73);
        m.put("Đồi cây Fide", 74);
        m.put("Khe núi tử thần", 75);
        m.put("Núi đá", 76);
        m.put("Núi khỉ đỏ", 79);
        m.put("Núi khỉ vàng", 80);
        m.put("Hang quỷ chim", 81);
        m.put("Núi khỉ đen", 82);
        m.put("Hang khỉ đen", 83);
        m.put("Siêu Thị", 84);
        m.put("Hành Tinh 1 Sao Đen", 85);
        m.put("Hành Tinh 2 Sao Đen", 86);
        m.put("Hành Tinh 3 Sao Đen", 87);
        m.put("Hành Tinh 4 Sao Đen", 88);
        m.put("Hành Tinh 5 Sao Đen", 89);
        m.put("Hành Tinh 6 Sao Đen", 90);
        m.put("Hành Tinh 7 Sao Đen", 91);
        m.put("Thành phố phía đông", 92);
        m.put("Thành phố phía nam", 93);
        m.put("Đảo Balê", 94);
        m.put("Cao nguyên", 96);
        m.put("Thành phố phía bắc", 97);
        m.put("Ngọn núi phía bắc", 98);
        m.put("Thung lũng phía bắc", 99);
        m.put("Thị trấn Ginder", 100);
        m.put("Nhà Bunma", 102);
        m.put("Võ đài Xên bọ hung", 103);
        m.put("Sân sau siêu thị", 104);
        m.put("Cánh đồng tuyết", 105);
        m.put("Rừng tuyết", 106);
        m.put("Núi tuyết", 107);
        m.put("Dòng sông băng", 108);
        m.put("Rừng băng", 109);
        m.put("Hang băng", 110);
        m.put("Đông Nam Karin", 111);
        m.put("Võ đài Hạt Mít", 112);
        m.put("Phòng chờ", 115);
        m.put("Cửa Ải 1", 117);
        m.put("Cửa Ải 2", 118);
        m.put("Cửa Ải 3", 119);
        m.put("Phòng chỉ huy", 120);
        m.put("Thành phố Santa", 149);
        m.put("Cổng phi thuyền", 127);
        m.put("Bụng Mabư", 128);
        m.put("Cảng hải tặc", 138);
        m.put("Hành Tinh Yardart", 131);
        m.put("Hành Tinh Yardart 2", 132);
        m.put("Hành Tinh Yardart 3", 133);
        m.put("Động hải tặc", 135);
        m.put("Hang Bạch Tuộc", 136);
        m.put("Động kho báu", 137);
        m.put("Hành tinh Potaufeu", 139);
        m.put("Hang động Potaufeu", 140);
        m.put("Hoang mạc", 144);
        m.put("Vùng Đất Hủy Diệt", 146);
        m.put("Thung Lũng Hủy Diệt", 147);
        m.put("Ngọn Đồi Hủy Diệt", 148);
        m.put("Hành tinh bóng tối", 151);
        m.put("Vùng đất băng giá", 152);
        m.put("Hành tinh Bill", 154);
        m.put("Hành tinh ngục tù", 155);
        m.put("Khu hang động", 160);
        m.put("Bìa rừng nguyên thủy", 161);
        m.put("Rừng nguyên thủy", 162);
        m.put("Làng Plant nguyên thủy", 163);
        m.put("Trăng Tuyết", 164);
        m.put("Siêu Thị", 84);
        return Collections.unmodifiableMap(m);
    }

    public static int layMapId(String tenMap) {
        if (tenMap == null) return -1;
        Integer idCu = TEN_MAP.get(tenMap);
        if (idCu != null) return idCu;
        if ("Đồi Hoa Cúc".equals(tenMap)) return 1;
        if (tenMap.startsWith("Map ")) {
            try {
                int id = Integer.parseInt(tenMap.substring(4).trim());
                if (id >= 0 && id <= 173) {
                    return id;
                }
            } catch (NumberFormatException ignored) {
            }
        }
        return -1;
    }

    public static String layTenMap(int mapId) {
        for (Map.Entry<String, Integer> entry : TEN_MAP.entrySet()) {
            if (entry.getValue().intValue() == mapId) return entry.getKey();
        }
        return "Map " + mapId;
    }
}
