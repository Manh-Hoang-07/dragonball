package dragonball.realtime.state;
import dragonball.game.npc.NpcHUDrender;
import dragonball.game.npc.Npc;
import dragonball.ui.gameplay.hud.GameplayHUD;
import dragonball.realtime.client.RealtimeClient;
import dragonball.api.item.ItemApi;
import dragonball.api.gamedata.GameDataApi;
import dragonball.realtime.state.PlayerState;
import dragonball.realtime.client.LegacyRealtimeTransport;
import dragonball.realtime.state.WorldState;
import dragonball.realtime.client.KhungGiaoDich;

import com.badlogic.gdx.Gdx;
import dragonball.session.PlayerData;
import dragonball.session.SessionManager;
import dragonball.app.Callback;
import dragonball.api.gamedata.ShopItemServerData;
import dragonball.game.item.Item;
import dragonball.game.item.ItemData;
import dragonball.game.item.ItemType;


import dragonball.api.item.ItemCanLuu;
import dragonball.realtime.state.RongThanState;
import dragonball.game.skill.SkillCatalog;
import dragonball.game.skill.SkillDef;
import dragonball.game.npc.ShopCache;
import com.google.gson.Gson;
import org.json.JSONArray;
import org.json.JSONObject;
import dragonball.game.npc.thanhle.admin_thanhle;

import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

/**
 * WorldState
 * ----------
 * Lưu toàn bộ trạng thái player trong map hiện tại.
 * Được cập nhật hoàn toàn từ WebSocket.
 *
 * Thread-safe vì WebSocket != render thread.
 */
public class WorldState {

    /**
     * Danh sách player trong world
     * key   : userId
     * value : PlayerState
     */
    private static final ExecutorService tradeExecutor = Executors.newSingleThreadExecutor();
    private static final Gson gson = new Gson();

    public static ConcurrentHashMap<Integer, PlayerState> players =
        new ConcurrentHashMap<>();

    /* =========================================================
     * MAP SNAPSHOT
     * ---------------------------------------------------------
     * Server gửi toàn bộ danh sách player khi:
     * - Vào map
     * - Reload map
     * - Reconnect
     * ========================================================= */
    public static void onMapSnapshot(Object... args) {
        players.clear();
        if (args.length == 0) return;

        try {
            JSONArray arr = toJsonArray(args[0]);

            for (int i = 0; i < arr.length(); i++) {
                JSONObject obj = arr.getJSONObject(i);
                PlayerState ps = parsePlayer(obj);
                if (ps != null) {
                    players.put(ps.userId, ps);
//                    System.out.println("[MapSnapshot] Thêm player userId=" + ps.userId
//                        + " gameName=" + ps.gameName
//                        + " x=" + ps.x + " y=" + ps.y
//                        + " trangthai=" + ps.trangthai
//                        + " chan=" + ps.chan
//                        + " than=" + ps.than
//                        + " dau=" + ps.dau);
                }
            }
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    /* =========================================================
     * PLAYER SPAWN
     * ---------------------------------------------------------
     * Khi 1 player mới xuất hiện trong map
     * ========================================================= */
    public static void onPlayerSpawn(Object... args) {
        if (args.length == 0) return;

        try {
            JSONObject obj = toJsonObject(args[0]);
            PlayerState ps = parsePlayer(obj);
            if (ps != null) {
                players.put(ps.userId, ps);
            }
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    /* =========================================================
     * PLAYER DESPAWN
     * ---------------------------------------------------------
     * Khi player rời map / disconnect
     * ========================================================= */
    public static void onPlayerDespawn(Object... args) {
        if (args.length == 0) return;

        try {
            JSONObject obj = toJsonObject(args[0]);
            int userId = obj.optInt("userId", -1);
            if (userId != -1) {
                PlayerState player = players.get(userId);
                if (player != null) {
                    GameplayHUD veHUD = SessionManager.getGameplayHUD();
                    if (veHUD != null) {
                        veHUD.listHieuUngBienMat.them(player.x, player.y, player.rong, player.cao, 0f);
                    }
                }
                players.remove(userId);
            }
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    /* =========================================================
     * PLAYER SYNC (REALTIME UPDATE)
     * ---------------------------------------------------------
     * Update liên tục vị trí, trạng thái, frame animation
     * ========================================================= */
    public static void onPlayerSync(Object... args) {
        if (args.length == 0) return;

        try {
            JSONObject obj = toJsonObject(args[0]);
            int userId = obj.optInt("userId", -1);
            if (userId == -1) return;

            PlayerState ps = players.get(userId);
            if (ps == null) return;

            // ===== Transform =====
            ps.serverX = (float) obj.optDouble("x", ps.serverX);
            ps.serverY = (float) obj.optDouble("y", ps.serverY);
            ps.dir = obj.optInt("dir", ps.dir);

            // ===== State =====
            ps.trangthai = obj.optString("trangthai", ps.trangthai);

            // ===== Skin =====
            ps.dau = obj.optString("dau", ps.dau);
            ps.than = obj.optString("than", ps.than);
            ps.chan = obj.optString("chan", ps.chan);

            // ===== Animation =====
            ps.timeChoHienBay = (float) obj.optDouble("timeChoHienBay", ps.timeChoHienBay);
            ps.dangMangVanBay = (boolean) obj.optBoolean("dangMangVanBay", ps.dangMangVanBay);
            ps.tenVanBay = obj.optString("tenVanBay", ps.tenVanBay);

            // ===== Offset =====
            ps.lechThanX = (float) obj.optDouble("lechThanX", ps.lechThanX);
            ps.lechThanY = (float) obj.optDouble("lechThanY", ps.lechThanY);
            ps.lechDauX  = (float) obj.optDouble("lechDauX", ps.lechDauX);
            ps.lechDauY  = (float) obj.optDouble("lechDauY", ps.lechDauY);
            ps.lechChanX = (float) obj.optDouble("lechChanX", ps.lechChanX);
            ps.lechChanY = (float) obj.optDouble("lechChanY", ps.lechChanY);

            ps.rong = (float) obj.optDouble("rong", ps.rong);
            ps.cao = (float) obj.optDouble("cao", ps.cao);

            ps.avatar = obj.optString("avatar", ps.avatar);

        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public static void onPlayerSyncBinary(
        int userId, float x, float y, String trangthai, int dir,
        String dau, String than, String chan, float timeChoHienBay,
        float lechDauX, float lechDauY, float lechThanX, float lechThanY,
        float lechChanX, float lechChanY,
        boolean dangMangVanBay, String tenVanBay,
        float rong, float cao, String avatar, long serverTime
    ) {
        if (userId == -1) return;

        PlayerState ps = players.get(userId);
        if (ps == null) return;

        // lerp snapshot
        ps.applyServerSync(
            x, y, trangthai, dir,
            dau, than, chan, timeChoHienBay,
            lechDauX, lechDauY, lechThanX, lechThanY,
            lechChanX, lechChanY,
            dangMangVanBay, tenVanBay,
            rong, cao, avatar, serverTime
        );
    }

    public static void onPlayerUseCosmetic(Object... args) {
        if (args.length == 0) return;
        try {
            JSONObject obj = toJsonObject(args[0]);
            int userId = obj.optInt("userId", -1);
            if (userId == -1) return;

            PlayerState ps = players.get(userId);
            if (ps == null) return;

            String field = obj.optString("field");
            String value = obj.optString("value");

            System.out.println("COSMETIC: "+field+", VALUE: "+value);
            applyCosmetic(ps, field, value);
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public static void onPlayerCancelCosmetic(Object... args) {
        if (args.length == 0) return;
        try {
            JSONObject obj = toJsonObject(args[0]);
            int userId = obj.optInt("userId", -1);
            if (userId == -1) return;

            PlayerState ps = players.get(userId);
            if (ps == null) return;

            String field = obj.optString("field");

            clearCosmetic(ps, field);
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public static void onPlayerChat(Object... args) {
        if (args.length == 0) return;

        try {
            JSONObject obj = toJsonObject(args[0]);
            int userId = obj.optInt("userId", -1);
            if (userId == -1) return;

            PlayerState ps = players.get(userId);
            if (ps == null) return;

            ps.dangHienTinNhan = true;
            ps.timeHienTinNhan = 0f;
            ps.tinNhanHien = obj.optString("message", ps.tinNhanHien);
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public static void onNotification(Object... args) {
        if (args.length == 0) return;

        try {
            JSONObject obj = toJsonObject(args[0]);

            String type = obj.optString("type", "");

            if ("NAP_TIEN".equals(type)) {
                handleNapTien(obj);
            } else {
                // fallback: chỉ hiển thị message
                String tinNhan = obj.optString("tinNhan", "");
                SessionManager.getPlayerData()
                    .veHUD.setTinNhanPet(tinNhan, 2f);
            }

        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public static void onRongThanResult(Object... args) {
        if (args.length == 0) return;

        try {
            JSONObject obj = toJsonObject(args[0]);
            boolean duocGoiRong = obj.optBoolean("duocGoiRong", false);
            String message = obj.optString("message", "Ngọc rồng cần hồi phục");
            float timeHienRongThan = (float) obj.optDouble("timeHienRongThan");
            GameplayHUD veHUD = SessionManager.getGameplayHUD();
            ArrayList<Item> danhSach = veHUD.getPlayerData().getHanhTrang();

            if (duocGoiRong) {
                for (String idCanTim : veHUD.idsCanTim) {
                    for (Item item : danhSach) {
                        if (item != null && idCanTim.equals(item.getId())) {
                            item.giamSoLuong(1);
                            if (item.getSoLuong() == 0) {
                                danhSach.remove(item);
                            }
                            break;
                        }
                    }
                }
                veHUD.dangHienDieuUocRongThan = true;
                veHUD.TIME_HIEN_RONG_THAN_MAX = timeHienRongThan;
                veHUD.timeHienRongThan = veHUD.TIME_HIEN_RONG_THAN_MAX;
                veHUD.dangHienPopup = false;
                // Chỉ hiện popup, k hiện rồng
                // Vẽ rồng và map tối ở hàm dưới
            } else {
                veHUD.setTinNhanPet(message, 2f);
            }
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public static void onRongThan(Object... args) {
        if (args.length == 0) return;

        try {
            JSONObject obj = toJsonObject(args[0]);
            String type = obj.optString("type", "");

            switch (type) {
                case "KET_THUC":
                case "HET_HAN":
                case "KHONG_ACTIVE":
                    SessionManager.setRongThanState(null);
                    break;

                case "BAT_DAU":
                case "DANG_ACTIVE":
                    RongThanState state = new RongThanState();
                    state.x          = obj.optDouble("x");
                    state.y          = obj.optDouble("y");
                    state.map        = obj.optString("map");
                    state.nguoiUocId = obj.optInt("nguoiUoc");
                    state.gameNameNguoiUoc = obj.optString("gameNameNguoiUoc", "");
                    state.ngocRongUoc      = obj.optString("ngocRongUoc");
                    SessionManager.setRongThanState(state);
                    break;
            }
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public static void onReloadShop(Object... args) {
        if (args.length == 0) return;
        try {
            JSONObject obj = toJsonObject(args[0]);
            int npcId = obj.optInt("npcId",-1);

            ShopCache.getInstance().xoa(npcId);

            GameplayHUD veHUD = SessionManager.getGameplayHUD();
            if (veHUD != null && veHUD.daClickVaoNpc && veHUD.npcHienTai != null) {
                if (veHUD.npcHienTai.npcHUDrender.ui_npc instanceof admin_thanhle) {
                    final admin_thanhle ui = (admin_thanhle) veHUD.npcHienTai.npcHUDrender.ui_npc;
                    final int npcIdFinal = npcId;
                    GameDataApi.getShopForNpc(npcId, new Callback<List<ShopItemServerData>>() {
                        @Override
                        public void onResult(final List<ShopItemServerData> data) {
                            ShopCache.getInstance().luu(npcIdFinal, data);
                            Gdx.app.postRunnable(new Runnable() {
                                @Override
                                public void run() {
                                    ui.apDungDuLieuShop(data);
                                }
                            });
                        }
                    });
                }
            }
            // Nếu NPC shop không đang mở → không cần gọi API ngay,
            // lần sau mở shop sẽ tự fetch vì cache đã bị xóa

        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public static void onTradeItem(Object... args) {
        if (args.length == 0) return;
        try {
            JSONObject obj = toJsonObject(args[0]);
            int fromUserId = obj.optInt("fromUserId",-1);
            PlayerState ps = players.get(fromUserId);
            if (ps == null) return;

            GameplayHUD veHUD = SessionManager.getGameplayHUD();
            veHUD.dangCoYeuCauGiaoDich = true;
            veHUD.timeChapNhanGiaoDich = 20f;
            veHUD.playerGiaoDich = ps;
            veHUD.scrollX_trade = 0f;
            veHUD.tradeTextDone = false;

        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public static void onTradeOpen(Object... args) {
        if (args.length == 0) return;
        try {
            JSONObject obj = toJsonObject(args[0]);
            int fromUserId = obj.optInt("with",-1);
            PlayerState ps = players.get(fromUserId);
            if (ps == null) return;

            GameplayHUD veHUD = SessionManager.getGameplayHUD();
            // Set thông tin giao dịch
            veHUD.scrollYPhai = 0;
            veHUD.oChiSoDangChon = -1;
            veHUD.dangHienKhungChung = false;

            veHUD.dangGiaoDich = true;
            veHUD.scrollYTrai = 0;
            veHUD.scrollYPhai = 0;

        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public static void onTradeCancel(Object... args) {
        if (args.length == 0) return;
        try {
            JSONObject obj = toJsonObject(args[0]);

            GameplayHUD veHUD = SessionManager.getGameplayHUD();
            PlayerData duLieuNguoiChoi = veHUD.getPlayerData();

            veHUD.dangGiaoDich = false;
            veHUD.scrollYTrai = 0;
            veHUD.scrollYPhai = 0;

            // Copy ra list mới trước, rồi mới xử lý
            List<Item> itemsToReturn = new ArrayList<>(duLieuNguoiChoi.hanhTrangGiaoDich);
            duLieuNguoiChoi.hanhTrangGiaoDich.clear(); // xóa sạch trước

            for (Item item : itemsToReturn) {
                duLieuNguoiChoi.themItemVaoHanhTrangNoSave(item); // rồi trả về hành trang
            }

            duLieuNguoiChoi.hanhTrangGiaoDichPlayer2.clear();

            KhungGiaoDich.textNutGiaoDich = "Khóa";

        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public static void onTradeUpdate(Object... args) {
        if (args.length == 0) return;
        try {
            JSONObject obj = toJsonObject(args[0]);

            GameplayHUD veHUD = SessionManager.getGameplayHUD();
            PlayerData duLieuNguoiChoi = veHUD.getPlayerData();

            String action = obj.optString("action", "");
            String itemUuid = obj.optString("itemUuid", "");

            System.out.println("Item UUID nhận: " + itemUuid );

            if (action.isEmpty() || itemUuid.isEmpty()) return;

            switch (action) {
                case "add": {
                    final String itemUuidFinal = itemUuid;
                    final PlayerData duLieuFinal = duLieuNguoiChoi;
                    tradeExecutor.submit(new Runnable() {
                        @Override
                        public void run() {
                            List<String> listt = new ArrayList<>();
                            listt.add(itemUuidFinal);
                            List<ItemCanLuu> itemData = ItemApi.getItemsByItemUuids(listt);
                            // Check cả null lẫn empty trước khi get(0)
                            if (itemData == null || itemData.isEmpty()) return;
                            System.out.println("Item UUID nhận: " + itemData.toArray());

                            final List<ItemCanLuu> itemDataFinal = itemData;
                            Gdx.app.postRunnable(new Runnable() {
                                @Override
                                public void run() {
                                    boolean exists = false;
                                    for (Item i : duLieuFinal.hanhTrangGiaoDichPlayer2) {
                                        if (i.uuid.equals(itemUuidFinal)) {
                                            exists = true;
                                            break;
                                        }
                                    }
                                    if (exists) return;

                                    duLieuFinal.hanhTrangGiaoDichPlayer2.add(buildItem(itemDataFinal.get(0)));
                                }
                            });
                        }
                    });
                }
                    break;
                case "remove": {
                    final String itemUuidFinal = itemUuid;
                    final PlayerData duLieuFinal = duLieuNguoiChoi;
                    // Không cần gọi API
                    Gdx.app.postRunnable(new Runnable() {
                        @Override
                        public void run() {
                            for (int i = duLieuFinal.hanhTrangGiaoDichPlayer2.size() - 1; i >= 0; i--) {
                                if (duLieuFinal.hanhTrangGiaoDichPlayer2.get(i).uuid.equals(itemUuidFinal)) {
                                    duLieuFinal.hanhTrangGiaoDichPlayer2.remove(i);
                                }
                            }
                        }
                    });
                }
                    break;
            }

        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public static void onTradeBothLock(Object... args) {
        try {
            GameplayHUD veHUD = SessionManager.getGameplayHUD();
            PlayerData duLieuNguoiChoi = veHUD.getPlayerData();

            KhungGiaoDich.textNutGiaoDich = "Check...";
            RealtimeClient.tradeCheck(veHUD.playerGiaoDich.userId);
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public static void onTradeCheckOk(Object... args) {
        try {
            GameplayHUD veHUD = SessionManager.getGameplayHUD();
            PlayerData duLieuNguoiChoi = veHUD.getPlayerData();

            KhungGiaoDich.textNutGiaoDich = "Gửi";
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public static void onTradeSuccess(Object... args) {
        try {
            GameplayHUD veHUD = SessionManager.getGameplayHUD();
            PlayerData duLieuNguoiChoi = veHUD.getPlayerData();

            veHUD.dangGiaoDich = false;
            veHUD.scrollYTrai = 0;
            veHUD.scrollYPhai = 0;

            duLieuNguoiChoi.hanhTrangGiaoDich.clear(); // xóa sạch item đã gửi player2

            for (Item item : duLieuNguoiChoi.hanhTrangGiaoDichPlayer2) {
                duLieuNguoiChoi.themItemVaoHanhTrangNoSave(item);
            }

            duLieuNguoiChoi.hanhTrangGiaoDichPlayer2.clear();

            KhungGiaoDich.textNutGiaoDich = "Khóa";
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    private static Item buildItem(ItemCanLuu item) {
        Item itemClient = new Item(
            item.maItem, item.ten, ItemType.valueOf(item.loai),
            item.linkTexture, item.moTa, item.soLuong,
            gson.fromJson(item.chiso, int[].class),
            item.hanhTinh, Long.parseLong(item.sucManhYeuCau),
            item.setKichHoat, item.soSaoPhaLe,
            item.soSaoPhaLeCuongHoa, item.soCap, item.hanSuDung
        );
        itemClient.uuid = item.uuid;
        return itemClient;
    }

    public static void onAddItem(Object... args) {
        if (args.length == 0) return;
        try {
            JSONObject obj = toJsonObject(args[0]);

            GameplayHUD veHUD = SessionManager.getGameplayHUD();
            PlayerData duLieuNguoiChoi = veHUD.getPlayerData();

            int tmpId = obj.optInt("tmpId", -1);
            String uuid = obj.optString("uuid", "");

            for (Item item : duLieuNguoiChoi.getHanhTrang()) {
                if (item != null) {
                    if (item.tmpId == tmpId) {
                        item.uuid = uuid;
                        item.tmpId = -1;
                    }
                }
            }
            for (Item item : duLieuNguoiChoi.getHanhTrangDangMac()) {
                if (item != null) {
                    if (item.tmpId == tmpId) {
                        item.uuid = uuid;
                        item.tmpId = -1;
                    }
                }
            }
            for (Item item : duLieuNguoiChoi.getHanhTrangRuongDo()) {
                if (item != null) {
                    if (item.tmpId == tmpId) {
                        item.uuid = uuid;
                        item.tmpId = -1;
                    }
                }
            }
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public static void onUseSkill(Object... args) {
        if (args.length == 0) return;
        try {
            JSONObject obj = toJsonObject(args[0]);
            int userId = obj.optInt("userId",-1);
            String skillId = obj.optString("skillId");

            if (SessionManager.getAuth_id() == userId) return;
            PlayerState ps = players.get(userId);
            if (ps == null) return;

            SkillDef def = SkillCatalog.byCode(skillId);
            if (def == null) return;
            switch (def.code) {
                case "xd-3": // Tái tạo năng lượng
                    ps.dangTtnl = true;
                    break;
                case "xd-4": // Biến hình
                    ps.timeChoBienKhi = 2f;
                    break;
                case "xd-6": // Huýt sáo
//                    ps.timeHuytSao = 45f;
                    ps.dangHuytSao = true;
                    ps.chuaSetTimeHuytSao = true;
                    break;
                default:
                    break;
            }

            System.out.println("Vẽ animation skill");
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public static void onCancelSkill(Object... args) {
        if (args.length == 0) return;
        try {
            JSONObject obj = toJsonObject(args[0]);
            int userId = obj.optInt("userId",-1);
            String skillId = obj.optString("skillId");

            if (SessionManager.getAuth_id() == userId) return;
            PlayerState ps = players.get(userId);
            if (ps == null) return;

            SkillDef def = SkillCatalog.byCode(skillId);
            if (def == null) return;
            switch (def.code) {
                case "xd-3":
                    ps.huyTtnl();
                    break;
                case "xd-4":
                    ps.huyBienKhi();
                    break;
                case "xd-6":
                    ps.huyHuytSao();
                    break;
                default:
                    break;
            }

            System.out.println("Hủy animation skill");
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public static void onSyncSkills(Object... args) {
        if (args.length == 0) return;
        try {
            JSONArray arr = toJsonArray(args[0]);

            for (int i = 0; i < arr.length(); i++) {
                JSONObject obj = arr.getJSONObject(i);
                int userId    = obj.optInt("userId", -1);
                String skillId = obj.optString("skillId");
                long startedAt = obj.optLong("startedAt");
                long now = System.currentTimeMillis();
                long elapsedMs = now - startedAt;
                float elapsed = elapsedMs / 1000f;

                if (SessionManager.getAuth_id() == userId) return;
                PlayerState ps = players.get(userId);
                if (ps == null) return;

                SkillDef def = SkillCatalog.byCode(skillId);
                if (def == null) return;
                switch (def.code) {
                    case "xd-3":
                        ps.dangTtnl = true;
                        break;
                    case "xd-4": {
                        float totalTime = 2f;
                        float remaining = totalTime - elapsed;
                        if (remaining > 0) {
                            ps.timeChoBienKhi = remaining;
                        }
                    }
                        break;
                    case "xd-6": {
//                        ps.timeHuytSao = 45f;
                        ps.dangHuytSao = true;
                        ps.chuaSetTimeHuytSao = true;
                    }
                        break;
                    default:
                        break;
                }
            }
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    /* ================= HELPER ================= */

    /** Convert dữ liệu WebSocket → JSONArray an toàn */
    private static JSONArray toJsonArray(Object data) {
        try {
            if (data instanceof JSONArray) return (JSONArray) data;
            if (data instanceof String) return new JSONArray((String) data);
        } catch (Exception e) {
            e.printStackTrace();
        }
        return new JSONArray();
    }

    /** Convert dữ liệu WebSocket → JSONObject an toàn */
    private static JSONObject toJsonObject(Object data) {
        try {
            if (data instanceof JSONObject) return (JSONObject) data;
            if (data instanceof String) return new JSONObject((String) data);
        } catch (Exception e) {
            e.printStackTrace();
        }
        return new JSONObject();
    }

    /** Parse JSON → PlayerState (dùng cho snapshot / spawn) */
    private static PlayerState parsePlayer(JSONObject obj) {
        if (obj == null) return null;

        PlayerState ps = new PlayerState();
        ps.userId = obj.optInt("userId", -1);
        if (ps.userId == -1) return null;

        ps.x = (float) obj.optDouble("x", 0);
        ps.y = (float) obj.optDouble("y", 0);
        ps.serverX = ps.x;
        ps.serverY = ps.y;
        ps.dir = obj.optInt("dir", 1);
        ps.trangthai = obj.optString("trangthai", "DUNG_YEN");

        ps.dau = obj.optString("dau", "");
        ps.than = obj.optString("than", "");
        ps.chan = obj.optString("chan", "");

        // ===== Animation =====
        ps.timeChoHienBay = (float) obj.optDouble("timeChoHienBay", ps.timeChoHienBay);
        ps.dangMangVanBay = (boolean) obj.optBoolean("dangMangVanBay", ps.dangMangVanBay);
        ps.tenVanBay = obj.optString("tenVanBay", ps.tenVanBay);

        // ===== Offset =====
        ps.lechThanX = (float) obj.optDouble("lechThanX", ps.lechThanX);
        ps.lechThanY = (float) obj.optDouble("lechThanY", ps.lechThanY);
        ps.lechDauX  = (float) obj.optDouble("lechDauX", ps.lechDauX);
        ps.lechDauY  = (float) obj.optDouble("lechDauY", ps.lechDauY);
        ps.lechChanX = (float) obj.optDouble("lechChanX", ps.lechChanX);
        ps.lechChanY = (float) obj.optDouble("lechChanY", ps.lechChanY);

        ps.rong = (float) obj.optDouble("rong", ps.rong);
        ps.cao = (float) obj.optDouble("cao", ps.cao);

        ps.gameName = (String) obj.optString("gameName", ps.gameName);

        ps.avatar = obj.optString("avatar", ps.avatar);

        applyOrClearFromSnapshot(ps, obj, RealtimeClient.FIELD_DEO_LUNG);
        applyOrClearFromSnapshot(ps, obj, RealtimeClient.FIELD_HUY_HIEU);
        applyOrClearFromSnapshot(ps, obj, RealtimeClient.FIELD_AURA);

        return ps;
    }

    private static void handleNapTien(JSONObject obj) {
        JSONObject data = obj.optJSONObject("data");
        if (data == null) return;

        PlayerData duLieu = SessionManager.getPlayerData();
        String loai = data.optString("loai", "");

        // Có 2 cách
        // Cách 1(đang dùng): lấy data từ socket và thêm trực tiếp
        // => ưu: server giảm tải, client tốc độ cực nhanh
        // => nhược: phải sync lại khi cần để tránh mất data hoặc sai UX/UI
        // Cách 2: lấy data từ backend thay vì websocket
        // => ưu: data có thể đúng hơn ở vài trường hợp
        // => nhược: tốc độ chậm hơn rõ rệt, server phải chịu tải nhiều hơn
        if ("ITEM".equals(loai)) {
            int itemId = data.optInt("itemId", -1);
            int quantity = data.optInt("quantity", 1);

            for (int i = 0; i < quantity; i++) {
                duLieu.danhSachVatPhamWeb.add(itemId);
            }

        } else {
            long soLuong = data.optLong("soLuong", 0);

            if ("VANG".equals(loai)) {
                duLieu.vangNapTuWeb += soLuong;
            } else if ("NGOC".equals(loai)) {
                duLieu.ngocNapTuWeb += soLuong;
            }
        }

        // hiển thị message
        String tinNhan = obj.optString("tinNhan", "");
        duLieu.veHUD.setTinNhanPet(tinNhan, 2f);
    }

    public static Item layItemTheoMaItem(Item[] danhSachItem, String maItem){
        if (maItem == null) return null;

        for (Item item : danhSachItem) {
            if (item.getId().equals(maItem)) {
                return item;
            }
        }

        return null;
    }

    private static void applyCosmetic(PlayerState ps, String field, String value) {
        switch (field) {
            case RealtimeClient.FIELD_DEO_LUNG:
                ps.dangDungDeoLung = true;
                ps.deoLungDangDung = layItemTheoMaItem(ItemData.danhSachItemDeoLung, value);
                break;
            case RealtimeClient.FIELD_HUY_HIEU:
                ps.dangDungHuyHieu = true;
                ps.huyHieuDangDung = layItemTheoMaItem(ItemData.danhSachItemHuyHieu, value);
                break;
            case RealtimeClient.FIELD_AURA:
                ps.dangDungAura = true;
                ps.auraDangDung = layItemTheoMaItem(ItemData.danhSachItemAura, value);
                break;
        }
    }

    private static void clearCosmetic(PlayerState ps, String field) {
        switch (field) {
            case RealtimeClient.FIELD_DEO_LUNG:
                ps.dangDungDeoLung = false;
                ps.deoLungDangDung = null;
                ps.chuaSetUpAnhDeoLung = true;
                ps.framesDeoLung = 0;
                break;
            case RealtimeClient.FIELD_HUY_HIEU:
                ps.dangDungHuyHieu = false;
                ps.huyHieuDangDung = null;
                ps.chuaSetUpAnhHuyHieu = true;
                ps.framesHuyHieu = 0;
                break;
            case RealtimeClient.FIELD_AURA:
                ps.dangDungAura = false;
                ps.auraDangDung = null;
                ps.chuaSetUpAnhAura = true;
                ps.framesAura = 0;
                break;
        }
    }

    private static void applyOrClearFromSnapshot(PlayerState ps, JSONObject obj, String field) {
        String value = obj.optString(field, null);
        if (value != null && !value.isEmpty()) {
            applyCosmetic(ps, field, value);
        } else {
            clearCosmetic(ps, field);
        }
    }
}
