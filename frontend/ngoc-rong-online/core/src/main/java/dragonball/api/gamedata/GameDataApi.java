package dragonball.api.gamedata;
import dragonball.api.gamedata.GameDataApi;
import dragonball.game.npc.Npc;
import dragonball.api.shared.ProtoJson;
import dragonball.game.item.Item;
import dragonball.game.npc.thanhle.LoaiTien;

import com.badlogic.gdx.Gdx;
import com.google.gson.JsonArray;
import com.google.gson.JsonElement;
import com.google.gson.JsonObject;
import com.google.gson.JsonParser;
import dragonball.api.shared.ApiRoutes;
import dragonball.api.shared.HttpClient;

import com.badlogic.gdx.files.FileHandle;
import dragonball.app.Callback;
import dragonball.game.map.NpcServerData;

import dragonball.api.gamedata.MusicServerData;
import dragonball.api.gamedata.ShopItemServerData;

import java.util.List;
import java.util.ArrayList;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;

public final class GameDataApi {
    private GameDataApi() {}

    public static void getNpcsForMap(int mapId, Callback<List<NpcServerData>> callback) {
        new Thread(() -> {
            HttpClient.Response response = HttpClient.get(
                ApiRoutes.GAMEDATA_MAP_NPCS + "?map_id=" + mapId,
                null
            );
            List<NpcServerData> npcs = new ArrayList<>();
            if (response.status == 200 && !response.body.isEmpty()) {
                try {
                    JsonObject root = JsonParser.parseString(response.body).getAsJsonObject();
                    JsonArray array = root.has("npcs") && root.get("npcs").isJsonArray()
                        ? root.getAsJsonArray("npcs")
                        : new JsonArray();
                    for (JsonElement element : array) {
                        JsonObject obj = element.getAsJsonObject();
                        NpcServerData npc = new NpcServerData();
                        npc.id = obj.get("id").getAsInt();
                        npc.ten_npc = obj.get("ten_npc").getAsString();
                        npc.loai_npc = obj.get("loai_npc").getAsString();
                        npc.x = obj.get("x").getAsFloat();
                        npc.y = obj.get("y").getAsFloat();
                        npc.is_active = obj.get("is_active").getAsBoolean();
                        npcs.add(npc);
                    }
                } catch (Exception ignored) {}
            }
            Gdx.app.postRunnable(() -> callback.onResult(npcs));
        }).start();
    }

    /**
     * Dot 5: lay NPC offline (map_npcs + map_npc_spawns) theo map.
     * Response: {"npcs":[{id,npc_id,name,type,head,body,leg,avatar,map_id,x,y}]}
     * map vao NpcServerData (ten_npc/loai_npc + head/body/leg/avatar,
     * is_active=true). Loi hoac gateway chua proxy -> danh sach rong,
     * MapCoBan van dung NPC legacy (getNpcsForMap) nhu cu.
     */
    public static void getOfflineNpcsForMap(int mapId, Callback<List<NpcServerData>> callback) {
        new Thread(() -> {
            List<NpcServerData> npcs = new ArrayList<>();
            try {
                HttpClient.Response response = HttpClient.get(
                    ApiRoutes.GAMEDATA_MAP_NPCS_OFFLINE + "?map_id=" + mapId, null);
                if (response.status == 200 && !response.body.isEmpty()) {
                    JsonObject root = JsonParser.parseString(response.body).getAsJsonObject();
                    JsonArray array = root.has("npcs") && root.get("npcs").isJsonArray()
                        ? root.getAsJsonArray("npcs") : new JsonArray();
                    for (JsonElement element : array) {
                        JsonObject obj = element.getAsJsonObject();
                        NpcServerData npc = new NpcServerData();
                        npc.id = obj.has("id") ? obj.get("id").getAsInt() : 0;
                        npc.npc_base_id = obj.has("npc_id") ? obj.get("npc_id").getAsInt() : 0;
                        npc.ten_npc = obj.has("name") ? obj.get("name").getAsString() : "";
                        npc.loai_npc = obj.has("type") ? obj.get("type").getAsString() : "NGUOI";
                        npc.map_id = obj.has("map_id") ? obj.get("map_id").getAsInt() : mapId;
                        npc.x = obj.has("x") ? obj.get("x").getAsFloat() : 0f;
                        npc.y = obj.has("y") ? obj.get("y").getAsFloat() : 0f;
                        npc.is_active = true;
                        npc.head = obj.has("head") ? obj.get("head").getAsInt() : -1;
                        npc.body = obj.has("body") ? obj.get("body").getAsInt() : -1;
                        npc.leg = obj.has("leg") ? obj.get("leg").getAsInt() : -1;
                        npc.avatar = obj.has("avatar") ? obj.get("avatar").getAsInt() : -1;
                        npcs.add(npc);
                    }
                }
            } catch (Exception ignored) {
                // Gateway chua proxy hoac loi parse -> tra rong (fallback legacy).
            }
            Gdx.app.postRunnable(() -> callback.onResult(npcs));
        }).start();
    }

    /**
     * Dot 5: lay waypoint offline (map_waypoints) theo map.
     * Response: {"waypoints":[{id,map_id,name,min_x,min_y,max_x,max_y,
     * is_enter,is_offline,go_map,go_x,go_y}]}. Loi hoac gateway chua
     * proxy -> danh sach rong (MapNen khong chuyen map theo waypoint).
     */
    public static void getWaypointsForMap(int mapId,
                                         Callback<List<dragonball.game.map.MapWaypoint>> callback) {
        new Thread(() -> {
            List<dragonball.game.map.MapWaypoint> waypoints = new ArrayList<>();
            try {
                HttpClient.Response response = HttpClient.get(
                    ApiRoutes.GAMEDATA_MAP_WAYPOINTS + "?map_id=" + mapId, null);
                if (response.status == 200 && !response.body.isEmpty()) {
                    JsonObject root = JsonParser.parseString(response.body).getAsJsonObject();
                    JsonArray array = root.has("waypoints") && root.get("waypoints").isJsonArray()
                        ? root.getAsJsonArray("waypoints") : new JsonArray();
                    for (JsonElement element : array) {
                        JsonObject obj = element.getAsJsonObject();
                        waypoints.add(new dragonball.game.map.MapWaypoint(
                            obj.has("map_id") ? obj.get("map_id").getAsInt() : mapId,
                            obj.has("name") ? obj.get("name").getAsString() : "",
                            obj.has("min_x") ? obj.get("min_x").getAsInt() : 0,
                            obj.has("min_y") ? obj.get("min_y").getAsInt() : 0,
                            obj.has("max_x") ? obj.get("max_x").getAsInt() : 0,
                            obj.has("max_y") ? obj.get("max_y").getAsInt() : 0,
                            obj.has("is_enter") && obj.get("is_enter").getAsBoolean(),
                            obj.has("is_offline") && obj.get("is_offline").getAsBoolean(),
                            obj.has("go_map") ? obj.get("go_map").getAsInt() : 0,
                            obj.has("go_x") ? obj.get("go_x").getAsInt() : 0,
                            obj.has("go_y") ? obj.get("go_y").getAsInt() : 0));
                    }
                }
            } catch (Exception ignored) {
                // Gateway chua proxy hoac loi parse -> tra rong.
            }
            Gdx.app.postRunnable(() -> callback.onResult(waypoints));
        }).start();
    }

    /**
     * Dot E: lay qua offline (map_mob_spawns) theo map.
     * Response: {"mobs":[{id,map_id,mob_template,level,hp,x,y}]}.
     * Loi hoac gateway chua proxy -> danh sach rong.
     */
    public static void getMobsForMap(int mapId,
                                     Callback<List<dragonball.game.monster.MapMobSpawn>> callback) {
        new Thread(() -> {
            List<dragonball.game.monster.MapMobSpawn> mobs = new ArrayList<>();
            try {
                HttpClient.Response response = HttpClient.get(
                    ApiRoutes.GAMEDATA_MAP_MOBS + "?map_id=" + mapId, null);
                if (response.status == 200 && !response.body.isEmpty()) {
                    JsonObject root = JsonParser.parseString(response.body).getAsJsonObject();
                    JsonArray array = root.has("mobs") && root.get("mobs").isJsonArray()
                        ? root.getAsJsonArray("mobs") : new JsonArray();
                    for (JsonElement element : array) {
                        JsonObject obj = element.getAsJsonObject();
                        mobs.add(new dragonball.game.monster.MapMobSpawn(
                            obj.has("id") ? obj.get("id").getAsInt() : 0,
                            obj.has("map_id") ? obj.get("map_id").getAsInt() : mapId,
                            obj.has("mob_template") ? obj.get("mob_template").getAsInt() : 0,
                            obj.has("level") ? obj.get("level").getAsInt() : 1,
                            obj.has("hp") ? obj.get("hp").getAsInt() : 0,
                            obj.has("x") ? obj.get("x").getAsInt() : 0,
                            obj.has("y") ? obj.get("y").getAsInt() : 0,
                            obj.has("type") ? obj.get("type").getAsInt() : 1,
                            obj.has("range_move") ? obj.get("range_move").getAsInt() : 33,
                            obj.has("speed") ? obj.get("speed").getAsInt() : 1));
                    }
                }
            } catch (Exception ignored) {
                // Loi -> tra rong, MonsterManager giu qua realtime nhu cu.
            }
            Gdx.app.postRunnable(() -> callback.onResult(mobs));
        }).start();
    }

    public static void getShopForNpc(int npcBaseId, Callback<List<ShopItemServerData>> callback) {
        new Thread(() -> {
            HttpClient.Response response = HttpClient.get(
                ApiRoutes.GAMEDATA_NPC_SHOP + "?npc_base_id=" + npcBaseId,
                null
            );
            List<ShopItemServerData> items = new ArrayList<>();
            if (response.status == 200 && !response.body.isEmpty()) {
                try {
                    JsonObject root = JsonParser.parseString(response.body).getAsJsonObject();
                    JsonArray array = root.has("items") && root.get("items").isJsonArray()
                        ? root.getAsJsonArray("items")
                        : new JsonArray();
                    for (JsonElement element : array) {
                        JsonObject obj = element.getAsJsonObject();
                        ShopItemServerData item = new ShopItemServerData();
                        item.id = obj.get("id").getAsInt();
                        item.item_base_id = obj.get("item_base_id").getAsInt();
                        item.ten_item = obj.get("ten_item").getAsString();
                        item.ma_item = obj.get("ma_item").getAsString();
                        item.gia = dragonball.api.shared.ProtoJson.parseLong(obj, "gia");
                        item.loaiTien = obj.get("loaiTien").getAsString();
                        item.tab = obj.get("tab").getAsString();
                        item.is_active = obj.get("is_active").getAsBoolean();
                        item.start_at = obj.has("start_at") && !obj.get("start_at").isJsonNull()
                            ? dragonball.api.shared.ProtoJson.parseLong(obj, "start_at")
                            : null;
                        item.end_at = obj.has("end_at") && !obj.get("end_at").isJsonNull()
                            ? dragonball.api.shared.ProtoJson.parseLong(obj, "end_at")
                            : null;
                        items.add(item);
                    }
                } catch (Exception ignored) {}
            }
            Gdx.app.postRunnable(() -> callback.onResult(items));
        }).start();
    }

    public static void getMusic(Callback<List<MusicServerData>> callback) {
        new Thread(() -> {
            HttpClient.Response response = HttpClient.get(ApiRoutes.GAMEDATA_MUSIC, null);
            List<MusicServerData> music = new ArrayList<>();
            if (response.status == 200 && !response.body.isEmpty()) {
                try {
                    JsonObject root = JsonParser.parseString(response.body).getAsJsonObject();
                    JsonArray array = root.has("musics") && root.get("musics").isJsonArray()
                        ? root.getAsJsonArray("musics")
                        : new JsonArray();
                    for (JsonElement element : array) {
                        JsonObject obj = element.getAsJsonObject();
                        MusicServerData track = new MusicServerData();
                        track.id = obj.get("id").getAsInt();
                        track.name = obj.get("name").getAsString();
                        track.file_url = obj.get("file_url").getAsString();
                        track.hash = obj.get("hash").getAsString();
                        track.status = obj.get("status").getAsInt();
                        music.add(track);
                    }
                } catch (Exception ignored) {}
            }
            Gdx.app.postRunnable(() -> callback.onResult(music));
        }).start();
    }

    public static boolean downloadMusic(String fileUrl, FileHandle destination) {
        if (fileUrl == null || destination == null) return false;
        try {
            HttpURLConnection conn = (HttpURLConnection) new URL(fileUrl).openConnection();
            conn.setRequestMethod("GET");
            conn.setConnectTimeout(10000);
            conn.setReadTimeout(60000);
            if (conn.getResponseCode() != 200) return false;
            try (InputStream input = conn.getInputStream();
                 OutputStream output = destination.write(false)) {
                byte[] buffer = new byte[8192];
                int length;
                while ((length = input.read(buffer)) > 0) output.write(buffer, 0, length);
            }
            return true;
        } catch (Exception e) {
            return false;
        }
    }
}
