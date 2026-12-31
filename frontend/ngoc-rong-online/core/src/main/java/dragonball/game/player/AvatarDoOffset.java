package dragonball.game.player;
import dragonball.game.player.AvatarDoOffset;
import dragonball.game.player.DoLechModular;

import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
public class AvatarDoOffset {

    private static final Map<String, Map<PlayerCharacterState, List<DoLechModular>>> OFFSET_AVATAR = new HashMap<>();
    private static final Map<String, Map<PlayerCharacterState, List<DoLechModular>>> OFFSET_AO = new HashMap<>();
    private static final Map<String, Map<PlayerCharacterState, List<DoLechModular>>> OFFSET_QUAN = new HashMap<>();

    static {
        // --- AVATAR ---
        OFFSET_AVATAR.put("Goku_base", taoLech(
            lechDau(-0.3f, -15.5f),
            lechDau(3.3f, -9f,3.3f, -9f,3.3f, -9f,3.3f, -9f,3.3f, -9f),
            lechDau(3f, -23.5f),
            lechDau(0.2f, -31f),
            lechDau(12f, -22f),
            lechDau(6f, -15.5f),
            lechDau(6f, -22f)
        ));
        OFFSET_AVATAR.put("Krillin_base", taoLech(
            lechDau(-0.3f, -15.5f),
            lechDau(3.3f, -9f,3.3f, -9f,3.3f, -9f,3.3f, -9f,3.3f, -9f),
            lechDau(3f, -23.5f),
            lechDau(0.2f, -31f),
            lechDau(-0.3f, -15.5f),
            lechDau(-0.3f, -15.5f),
            lechDau(-0.3f, -15.5f)
        ));
        OFFSET_AVATAR.put("Yamcha_base", taoLech(
            lechDau(-0.3f, -21f),
            lechDau(3.3f, -14.5f,3.3f, -14.5f,3.3f, -14.5f,3.3f, -14.5f,3.3f, -14.5f),
            lechDau(3f, -29f),
            lechDau(0.2f, -36.5f),
            lechDau(-0.3f, -21f),
            lechDau(-0.3f, -21f),
            lechDau(-0.3f, -21f)
        ));

        // 3 avatar mặc định của hành tinh. Trước đây không có entry nên
        // AvatarDoOffset.getOffset() rơi về getMacDinh() (toàn 0): dauY
        // không được hạ xuống khớp than (than vẽ thấp hơn thanY 10.2f),
        // tạo khoảng trống 10.2px giữa đầu và thân. Giá trị DUNG_YEN
        // lấy từ Goku_base (cùng than/chan 72x48 / 68x48, scale 0.5f):
        // than vẽ ở y+chanH-10.2f-0.4f (set_base), đầu phải nằm ở
        // chanH+thanH+lechDauY = thanTop+thanH-0.4f nên lechDauY = -10.6f.
        // Trạng thái khác dùng giá trị tương tự Goku (DI_CHUYEN -9, NHAY
        // -23.5, ROI -31, BAY_NGANG -22, THU -15.5, GONG -22).
        OFFSET_AVATAR.put("traidat_base", taoLech(
            lechDau(0f, -10.6f),
            lechDau(3.3f, -9f, 3.3f, -9f, 3.3f, -9f, 3.3f, -9f, 3.3f, -9f),
            lechDau(3f, -23.5f),
            lechDau(0.2f, -31f),
            lechDau(12f, -22f),
            lechDau(0f, -15.5f),
            lechDau(0f, -22f)
        ));
        OFFSET_AVATAR.put("xayda_base", taoLech(
            lechDau(0f, -10.6f),
            lechDau(3.3f, -9f, 3.3f, -9f, 3.3f, -9f, 3.3f, -9f, 3.3f, -9f),
            lechDau(3f, -23.5f),
            lechDau(0.2f, -31f),
            lechDau(12f, -22f),
            lechDau(0f, -15.5f),
            lechDau(0f, -22f)
        ));
        OFFSET_AVATAR.put("namek_base", taoLech(
            lechDau(0f, -10.6f),
            lechDau(3.3f, -9f, 3.3f, -9f, 3.3f, -9f, 3.3f, -9f, 3.3f, -9f),
            lechDau(3f, -23.5f),
            lechDau(0.2f, -31f),
            lechDau(12f, -22f),
            lechDau(0f, -15.5f),
            lechDau(0f, -22f)
        ));

        OFFSET_AVATAR.put("avt_vip", taoLech(
            lechDau(-2f, -13.5f),
            lechDau( 3.3f, -9f,3.3f, -9f,3.3f, -9f,3.3f, -9f,3.3f, -9f),
            lechDau( 1f, -23.5f),
            lechDau(-3.2f, -31f),
            lechDau(-0.3f, -15.5f),
            lechDau(-2f, -13.5f),
            lechDau(-2f, -13.5f)
        ));

        // --- ÁO ---
        OFFSET_AO.put("set_base", taoLech(
            lechThan(0f, -0.4f),
            lechThan(1.5f, 5.2f,1.5f, 5.2f,1.5f, 5.2f,1.5f, 5.2f,1.5f, 5.2f ),
            lechThan(-4f, 6f),
            lechThan(-6f, 7f ),
            lechThan(5f, 8f),
            lechThan(8f, 8f),
            lechThan(-1f, 8f)
        ));

        OFFSET_AO.put("set_cam", taoLech(
            lechThan(0f, 0f),
            lechThan(1.5f, 5.2f,1.5f, 5.2f,1.5f, 5.2f,1.5f, 5.2f,1.5f, 5.2f ),
            lechThan(-4f, 6f),
            lechThan(-5.5f, 6.5f ),
            lechThan(5f, 8f),
            lechThan(8f, 8f),
            lechThan(-1f, 8f)
        ));

        OFFSET_AO.put("set_huy_diet", taoLech(
            lechThan(-1f, 3.5f),
            lechThan(1.5f, 7f,1.5f, 7f,1.5f, 7f,1.5f, 7f,1.5f, 7f),
            lechThan(0f, 2f),
            lechThan(-4f, 2f),
            lechThan(-1f, 4f),
            lechThan(-1f, 3.5f),
            lechThan(-1f, 3.5f)
        ));

        // --- QUẦN ---
        OFFSET_QUAN.put("set_cam", taoLech(
            lechChan(),
            lechChan(),
            lechChan(),
            lechChan(),
            lechChan(),
            lechChan(),
            lechChan()
        ));

        OFFSET_QUAN.put("set_huy_diet", taoLech(
            lechChan(),
            lechChan(),
            lechChan(),
            lechChan(),
            lechChan(),
            lechChan(),
            lechChan()
        ));
    }

    // ✅ Lấy offset tổng hợp
    public static Map<PlayerCharacterState, List<DoLechModular>> getOffset(String avatar, String ao, String quan) {
        Map<PlayerCharacterState, List<DoLechModular>> result = new HashMap<>();

        Map<PlayerCharacterState, List<DoLechModular>> lechAvt = OFFSET_AVATAR.containsKey(avatar) ? OFFSET_AVATAR.get(avatar) : getMacDinh();
        Map<PlayerCharacterState, List<DoLechModular>> lechAo = OFFSET_AO.containsKey(ao) ? OFFSET_AO.get(ao) : getMacDinh();
        Map<PlayerCharacterState, List<DoLechModular>> lechQuan = OFFSET_QUAN.containsKey(quan) ? OFFSET_QUAN.get(quan) : getMacDinh();

        for (PlayerCharacterState tt : PlayerCharacterState.values()) {
            List<DoLechModular> la = lechAvt.get(tt);
            List<DoLechModular> lb = lechAo.get(tt);
            List<DoLechModular> lc = lechQuan.get(tt);

            int size = Math.min(Math.min(la.size(), lb.size()), lc.size());

            List<DoLechModular> resultList = new ArrayList<>();
            for (int i = 0; i < size; i++) {
                resultList.add(la.get(i).cong(lb.get(i)).cong(lc.get(i)));
            }

            result.put(tt, resultList);
        }

        return result;
    }


    // ✅ Hàm tạo offset theo trạng thái
    private static Map<PlayerCharacterState, List<DoLechModular>> taoLech(
        List<DoLechModular> dungYen,
        List<DoLechModular> diChuyen,
        List<DoLechModular> nhay,
        List<DoLechModular> roi,
        List<DoLechModular> bayNgang,
        List<DoLechModular> thu,
        List<DoLechModular> gong
    ) {
        Map<PlayerCharacterState, List<DoLechModular>> map = new HashMap<>();
        map.put(PlayerCharacterState.DUNG_YEN, dungYen);
        map.put(PlayerCharacterState.DI_CHUYEN, diChuyen);
        map.put(PlayerCharacterState.NHAY, nhay);
        map.put(PlayerCharacterState.ROI, roi);
        map.put(PlayerCharacterState.BAY_NGANG, bayNgang);
        map.put(PlayerCharacterState.THU, thu);
        map.put(PlayerCharacterState.GONG, gong);
        return map;
    }

    // ✅ Offset mặc định
    private static Map<PlayerCharacterState, List<DoLechModular>> getMacDinh() {
        Map<PlayerCharacterState, List<DoLechModular>> macDinh = new HashMap<>();
        List<DoLechModular> zeroList = lechChan(); // 5 phần tử 0
        for (PlayerCharacterState tt : PlayerCharacterState.values()) {
            macDinh.put(tt, zeroList);
        }
        return macDinh;
    }

    // Chỉ cần đầu (2 số sau)
    private static List<DoLechModular> lechDau(float... values) {
        List<DoLechModular> list = new ArrayList<>();
        for (int i = 0; i < values.length; i += 2) {
            list.add(new DoLechModular(0f, 0f, values[i], values[i + 1],0,0));
        }
        return list;
    }

    private static List<DoLechModular> lechThan(float... values) {
        List<DoLechModular> list = new ArrayList<>();
        for (int i = 0; i < values.length; i += 2) {
            list.add(new DoLechModular(values[i], values[i + 1], 0f, 0f,0,0));
        }
        return list;
    }

    private static List<DoLechModular> lechChan() {
        return Arrays.asList(
            new DoLechModular(0f, 0f, 0f, 0f,0,0),
            new DoLechModular(0f, 0f, 0f, 0f,0,0),
            new DoLechModular(0f, 0f, 0f, 0f,0,0),
            new DoLechModular(0f, 0f, 0f, 0f,0,0),
            new DoLechModular(0f, 0f, 0f, 0f,0,0)
        );
    }
}
