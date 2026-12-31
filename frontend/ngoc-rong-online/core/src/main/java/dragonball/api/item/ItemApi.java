package dragonball.api.item;
import dragonball.api.item.ItemCanLuu;
import dragonball.api.item.ItemApi;
import dragonball.game.item.Item;

import java.util.List;

import com.google.gson.Gson;
import com.google.gson.JsonArray;
import com.google.gson.JsonObject;
import dragonball.api.shared.ApiRoutes;
import dragonball.api.shared.HttpClient;
import dragonball.session.SessionManager;

import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

public final class ItemApi {
    private ItemApi() {}
    private static final Gson GSON = new Gson();

    public static List<ItemCanLuu> saveItems(List<ItemCanLuu> items) {
        Map<String, Object> payload = new HashMap<>();
        payload.put("items", items == null ? new ArrayList<ItemCanLuu>() : items);
        HttpClient.Response response = HttpClient.postJson(
            ApiRoutes.ITEM_ADD_ITEMS,
            SessionManager.getToken(),
            GSON.toJson(payload)
        );
        if (response.status < 200 || response.status >= 300) return null;
        return parseItems(response.body);
    }

    public static List<ItemCanLuu> getItems() {
        HttpClient.Response response = HttpClient.get(ApiRoutes.ITEM_USER_ITEMS, SessionManager.getToken());
        if (response.status < 200 || response.status >= 300) return new ArrayList<>();
        return parseItems(response.body);
    }

    public static List<ItemCanLuu> getItemsByItemUuids(List<String> itemUuids) {
        JsonObject body = new JsonObject();
        JsonArray uuids = new JsonArray();
        if (itemUuids != null) {
            for (String uuid : itemUuids) uuids.add(uuid);
        }
        body.add("itemUuids", uuids);
        HttpClient.Response response = HttpClient.postJson(
            ApiRoutes.ITEM_BY_UUIDS,
            SessionManager.getToken(),
            GSON.toJson(body)
        );
        if (response.status < 200 || response.status >= 300) return new ArrayList<>();
        return parseItems(response.body);
    }

    private static List<ItemCanLuu> parseItems(String body) {
        try {
            JsonObject root = GSON.fromJson(body, JsonObject.class);
            if (root == null || !root.has("items") || !root.get("items").isJsonArray()) {
                return new ArrayList<>();
            }
            ItemCanLuu[] items = GSON.fromJson(root.getAsJsonArray("items"), ItemCanLuu[].class);
            return items == null ? new ArrayList<ItemCanLuu>() : new ArrayList<>(Arrays.asList(items));
        } catch (Exception e) {
            return new ArrayList<>();
        }
    }
}
