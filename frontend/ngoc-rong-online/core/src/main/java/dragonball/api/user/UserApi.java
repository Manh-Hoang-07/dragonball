package dragonball.api.user;
import dragonball.api.user.UserApi;
import dragonball.game.item.Item;

import dragonball.api.user.UserResponse;
import dragonball.api.item.ItemWeb;
import dragonball.api.item.UseItemResponse;
import dragonball.api.shared.ApiRoutes;
import dragonball.api.shared.HttpClient;
import dragonball.api.shared.ProtoJson;
import dragonball.session.SessionManager;
import com.google.gson.Gson;
import com.google.gson.JsonArray;
import com.google.gson.JsonObject;
import com.google.gson.JsonParser;

import java.util.List;

public final class UserApi {
    private UserApi() {}

    public static boolean saveGame(UserResponse user) {
        if (user == null) return false;
        JsonObject userJson = new JsonObject();
        userJson.addProperty("vang", user.vang);
        userJson.addProperty("ngoc", user.ngoc);
        userJson.addProperty("sucManh", user.sucManh);
        userJson.addProperty("vangNapTuWeb", user.vangNapTuWeb);
        userJson.addProperty("ngocNapTuWeb", user.ngocNapTuWeb);
        userJson.addProperty("x", (int) user.x);
        userJson.addProperty("y", (int) user.y);
        userJson.addProperty("mapHienTai", user.mapHienTai);
        userJson.addProperty("daVaoTaiKhoanLanDau", user.daVaoTaiKhoanLanDau);
        userJson.addProperty("coDisciple", user.coDisciple);
        userJson.addProperty("gameName", user.gameName);
        JsonArray itemIds = new JsonArray();
        if (user.danhSachVatPhamWeb != null) {
            for (Integer id : user.danhSachVatPhamWeb) itemIds.add(id);
        }
        userJson.add("danhSachVatPhamWeb", itemIds);
        JsonObject root = new JsonObject();
        root.add("user", userJson);
        HttpClient.Response response = HttpClient.postJson(
            ApiRoutes.USER_SAVE_GAME,
            SessionManager.getToken(),
            new Gson().toJson(root)
        );
        return response.status == 200 || response.status == 201;
    }

    public static void saveGameAsync(UserResponse user) {
        new Thread(() -> saveGame(user)).start();
    }

    public static long[] getBalance() {
        HttpClient.Response response = HttpClient.get(ApiRoutes.USER_BALANCE_WEB, SessionManager.getToken());
        if (response.status != 200 || response.body.isEmpty()) return null;
        try {
            JsonObject root = JsonParser.parseString(response.body).getAsJsonObject();
            long vang = ProtoJson.parseLong(root, "vangNapTuWeb");
            long ngoc = ProtoJson.parseLong(root, "ngocNapTuWeb");
            return new long[] { vang, ngoc };
        } catch (Exception e) {
            return null;
        }
    }

    public static boolean useVangNapTuWeb(long amount) {
        JsonObject body = new JsonObject();
        body.addProperty("amount", amount);
        HttpClient.Response response = HttpClient.postJson(
            ApiRoutes.USER_USE_VANG_WEB,
            SessionManager.getToken(),
            new Gson().toJson(body)
        );
        return response.status == 200 || response.status == 201;
    }

    public static boolean useNgocNapTuWeb(long amount) {
        JsonObject body = new JsonObject();
        body.addProperty("amount", amount);
        HttpClient.Response response = HttpClient.postJson(
            ApiRoutes.USER_USE_NGOC_WEB,
            SessionManager.getToken(),
            new Gson().toJson(body)
        );
        return response.status == 200 || response.status == 201;
    }

    public static List<Integer> getItemsWeb() {
        HttpClient.Response response = HttpClient.get(ApiRoutes.USER_ITEM_WEB, SessionManager.getToken());
        if (response.status != 200 && response.status != 201) return new java.util.ArrayList<>();
        try {
            JsonObject root = JsonParser.parseString(response.body).getAsJsonObject();
            if (!root.has("itemWebs") || !root.get("itemWebs").isJsonArray()) return new java.util.ArrayList<>();
            ItemWeb[] items = new Gson().fromJson(root.getAsJsonArray("itemWebs"), ItemWeb[].class);
            java.util.List<Integer> ids = new java.util.ArrayList<>();
            if (items != null) {
                for (ItemWeb item : items) ids.add(item.itemId);
            }
            return ids;
        } catch (Exception e) {
            return new java.util.ArrayList<>();
        }
    }

    public static List<Integer> useItemWeb(List<Integer> itemIds) {
        JsonObject body = new JsonObject();
        JsonArray ids = new JsonArray();
        if (itemIds != null) {
            for (Integer id : itemIds) ids.add(id);
        }
        body.add("itemIds", ids);
        HttpClient.Response response = HttpClient.postJson(
            ApiRoutes.USER_USE_ITEM_WEB,
            SessionManager.getToken(),
            new Gson().toJson(body)
        );
        if (response.status != 200) return new java.util.ArrayList<>();
        try {
            UseItemResponse result = new Gson().fromJson(response.body, UseItemResponse.class);
            return result != null && result.successItemIds != null
                ? result.successItemIds
                : new java.util.ArrayList<>();
        } catch (Exception e) {
            return new java.util.ArrayList<>();
        }
    }
}
