package dragonball.game.monster;
import dragonball.game.monster.Monster;
import dragonball.game.monster.MonsterManager;
import dragonball.session.PlayerData;
import dragonball.session.SessionManager;
import dragonball.realtime.client.GoRealtimeTransport;

import org.json.JSONArray;
import org.json.JSONObject;

import java.util.concurrent.ConcurrentHashMap;

/**
 * Lưu toàn bộ quái của map hiện tại, cập nhật từ GoRealtimeTransport (WS text).
 * Thread-safe: WS thread ghi, render thread đọc.
 */
public class MonsterManager {
    public static final ConcurrentHashMap<String, Monster> monsters = new ConcurrentHashMap<>();

    private static volatile String currentMapId;
    private static volatile String lastCombatMonsterId;
    private static volatile float lastCombatDamage;
    private static volatile boolean lastCombatKilled;
    private static volatile long lastCombatAt;

    /**
     * Dot E: nap qua offline (map_mob_spawns) cho map hien tai. Thay the
     * toan bo danh sach hien tai; neu server realtime gui snapshot sau do
     * (onSnapshot) thi snapshot thay the lai — qua offline chi la hien thi
     * khi server chua push. Chi goi khi map co tile offline.
     */
    public static void napOfflineTheoMap(int mapId) {
        dragonball.api.gamedata.GameDataApi.getMobsForMap(mapId,
            new dragonball.app.Callback<java.util.List<MapMobSpawn>>() {
                @Override
                public void onResult(java.util.List<MapMobSpawn> danhSach) {
                    if (danhSach == null || danhSach.isEmpty()) return;
                    monsters.clear();
                    for (MapMobSpawn spawn : danhSach) {
                        Monster q = Monster.fromOfflineSpawn(spawn);
                        if (q.id != null) monsters.put(q.id, q);
                    }
                    currentMapId = String.valueOf(mapId);
                }
            });
    }

    public static void onSnapshot(JSONObject env) {
        try {
            String mapId = env.optString("mapId", null);
            if (mapId != null) currentMapId = mapId;
            // Server gửi: {"snapshot":{"monsters":[...]}} (SnapshotPayload lồng trong envelope).
            JSONObject snap = env.optJSONObject("snapshot");
            if (snap == null) return;
            JSONArray arr = snap.optJSONArray("monsters");
            if (arr == null) return;
            monsters.clear();
            for (int i = 0; i < arr.length(); i++) {
                JSONObject obj = arr.getJSONObject(i);
                Monster q = Monster.fromJson(obj);
                if (q.id != null) monsters.put(q.id, q);
            }
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public static void onUpdate(JSONObject env) {
        try {
            JSONObject obj = env.optJSONObject("monster");
            if (obj == null) return;
            Monster q = monsters.get(obj.optString("id", ""));
            if (q == null) {
                q = Monster.fromJson(obj);
                if (q.id != null) monsters.put(q.id, q);
            } else {
                q.apply(obj);
            }
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    public static void onCombat(JSONObject env) {
        try {
            JSONObject obj = env.optJSONObject("combat");
            if (obj == null) return;
            lastCombatMonsterId = obj.optString("monsterId", null);
            lastCombatDamage = (float) obj.optDouble("damage", 0);
            lastCombatKilled = obj.optBoolean("killed", false);
            lastCombatAt = System.currentTimeMillis();

            Monster q = monsters.get(obj.optString("monsterId", ""));
            if (q != null) {
                q.themFloater(lastCombatDamage, obj.optInt("exp", 0), lastCombatKilled);
            }
            // Chết quái -> cộng sức mạnh (game chưa có EXP/level riêng, dùng sucManh).
            if (lastCombatKilled) {
                int exp = obj.optInt("exp", 0);
                if (exp > 0) {
                    try {
                        dragonball.session.PlayerData duLieu =
                            dragonball.session.SessionManager.getPlayerData();
                        if (duLieu != null) duLieu.tangSucManh(exp);
                    } catch (Exception ignored) {
                    }
                }
            }
        } catch (Exception ignored) {
        }
    }

    // Quái đánh trúng player: đồng bộ HP còn lại từ server (authoritative).
    public static void onPlayerHit(JSONObject env) {
        try {
            JSONObject obj = env.optJSONObject("playerHit");
            if (obj == null) return;
            float hp = (float) obj.optDouble("hp", -1);
            float maxHp = (float) obj.optDouble("maxHp", 0);
            boolean dead = obj.optBoolean("dead", false);
            Monster q = monsters.get(obj.optString("monsterId", ""));
            if (q != null) {
                q.themFloaterDo((float) obj.optDouble("damage", 0));
            }
            dongBoHpPlayer(hp, maxHp, dead);
        } catch (Exception ignored) {
        }
    }

    // Đồng bộ HP khi vào map / hồi sinh (server gửi player_hp_sync).
    public static void onPlayerHpSync(JSONObject env) {
        try {
            JSONObject obj = env.optJSONObject("playerHp");
            if (obj == null) return;
            dongBoHpPlayer((float) obj.optDouble("hp", -1),
                (float) obj.optDouble("maxHp", 0), obj.optBoolean("dead", false));
        } catch (Exception ignored) {
        }
    }

    // hp = -1 nghĩa là server không gửi: giữ nguyên. Chỉ gán HpHienTai,
    // không động vào HpPlayerCharacter/HpHopThe (thừa hưởng từ trang bị).
    private static void dongBoHpPlayer(float hp, float maxHp, boolean dead) {
        if (hp < 0) return;
        try {
            dragonball.session.PlayerData duLieu =
                dragonball.session.SessionManager.getPlayerData();
            if (duLieu == null) return;
            float moi = Math.min(hp, Math.max(duLieu.getHpToiDa(), 1f));
            duLieu.setHpHienTai(moi);
        } catch (Exception ignored) {
        }
    }

    public static Monster nearestAlive(float x, float y, float maxDist) {
        Monster best = null;
        double bestD = maxDist * maxDist;
        for (Monster q : monsters.values()) {
            if (!q.alive) continue;
            double dx = q.x - x;
            double dy = q.y - y;
            double d = dx * dx + dy * dy;
            if (d <= bestD) {
                bestD = d;
                best = q;
            }
        }
        return best;
    }

    public static String getCurrentMapId() { return currentMapId; }
    public static String getLastCombatMonsterId() { return lastCombatMonsterId; }
    public static float getLastCombatDamage() { return lastCombatDamage; }
    public static boolean isLastCombatKilled() { return lastCombatKilled; }
    public static long getLastCombatAt() { return lastCombatAt; }
}
