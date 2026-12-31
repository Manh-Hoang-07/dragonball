package dragonball.game.disciple;
import dragonball.game.disciple.Disciple;
import dragonball.game.disciple.AvatarDoOffsetDisciple;

import dragonball.game.disciple.DiscipleState;

import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashMap;
import java.util.List;
import dragonball.game.player.DoLechModular;
import java.util.Map;
public class AvatarDoOffsetDisciple {

    private static final Map<String, Map<DiscipleState, List<DoLechModular>>> OFFSET_AVATAR = new HashMap<>();
    private static final Map<String, Map<DiscipleState, List<DoLechModular>>> OFFSET_AO = new HashMap<>();
    private static final Map<String, Map<DiscipleState, List<DoLechModular>>> OFFSET_QUAN = new HashMap<>();

    static {
        // --- AVATAR ---
        OFFSET_AVATAR.put("Goku_base", taoLech(
            lechDau(-0.3f, -15.5f),
            lechDau(3.3f, -9f,3.3f, -9f,3.3f, -9f,3.3f, -9f,3.3f, -9f),
            lechDau(3f, -23.5f),
            lechDau(0.2f, -31f),
            lechDau(-0.3f, -15.5f),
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

        OFFSET_AVATAR.put("avt_vip", taoLech(
            lechDau(-2f, -13.5f),
            lechDau( 3.3f, -9f,3.3f, -9f,3.3f, -9f,3.3f, -9f,3.3f, -9f),
            lechDau( 1f, -23.5f),
            lechDau(-3.2f, -31f),
            lechDau(-0.3f, -15.5f),
            lechDau(-2f, -13.5f),
            lechDau(-2f, -13.5f)
        ));

        OFFSET_AVATAR.put("traidat_base", taoLech(
            lechDau(-4.3f, -15f),
            lechDau(3.3f, -10f,3.3f, -10f,3.3f, -10f,3.3f, -10f,3.3f, -10f),
            lechDau(-2f, -23.5f),
            lechDau(-3.8f, -31f),
            lechDau(5f, -19f),
            lechDau(2f, -15f),
            lechDau(2f, -21.5f)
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
            lechThan(0f, 0f),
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
    public static Map<DiscipleState, List<DoLechModular>> getOffset(String avatar, String ao, String quan) {
        Map<DiscipleState, List<DoLechModular>> result = new HashMap<>();

        Map<DiscipleState, List<DoLechModular>> lechAvt = OFFSET_AVATAR.containsKey(avatar) ? OFFSET_AVATAR.get(avatar) : getMacDinh();
        Map<DiscipleState, List<DoLechModular>> lechAo = OFFSET_AO.containsKey(ao) ? OFFSET_AO.get(ao) : getMacDinh();
        Map<DiscipleState, List<DoLechModular>> lechQuan = OFFSET_QUAN.containsKey(quan) ? OFFSET_QUAN.get(quan) : getMacDinh();

        for (DiscipleState tt : DiscipleState.values()) {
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
    private static Map<DiscipleState, List<DoLechModular>> taoLech(
        List<DoLechModular> dungYen,
        List<DoLechModular> diChuyen,
        List<DoLechModular> nhay,
        List<DoLechModular> roi,
        List<DoLechModular> bayNgang,
        List<DoLechModular> thu,
        List<DoLechModular> gong
    ) {
        Map<DiscipleState, List<DoLechModular>> map = new HashMap<>();
        map.put(DiscipleState.DUNG_YEN, dungYen);
        map.put(DiscipleState.DI_CHUYEN, diChuyen);
        map.put(DiscipleState.NHAY, nhay);
        map.put(DiscipleState.ROI, roi);
        map.put(DiscipleState.BAY_NGANG, bayNgang);
        map.put(DiscipleState.THU, thu);
        map.put(DiscipleState.GONG, gong);
        return map;
    }

    // ✅ Offset mặc định
    private static Map<DiscipleState, List<DoLechModular>> getMacDinh() {
        Map<DiscipleState, List<DoLechModular>> macDinh = new HashMap<>();
        List<DoLechModular> zeroList = lechChan(); // 5 phần tử 0
        for (DiscipleState tt : DiscipleState.values()) {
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
