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
