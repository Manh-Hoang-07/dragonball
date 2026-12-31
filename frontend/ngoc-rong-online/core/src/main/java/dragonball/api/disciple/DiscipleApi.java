package dragonball.api.disciple;
import dragonball.api.disciple.DiscipleTheoUser;
import dragonball.api.disciple.DiscipleApi;
import dragonball.game.disciple.Disciple;

import com.google.gson.Gson;
import com.google.gson.JsonObject;
import com.google.gson.JsonParser;
import dragonball.api.shared.ApiRoutes;
import dragonball.api.shared.HttpClient;
import dragonball.api.shared.ProtoJson;
import dragonball.session.SessionManager;

public final class DiscipleApi {
    private DiscipleApi() {}

    public static DiscipleTheoUser getDisciple(String token) {
        HttpClient.Response response = HttpClient.get(ApiRoutes.DISCIPLE_GET, token);
        if (response.status != 200 || response.body.isEmpty()) return null;
        try {
            JsonObject root = JsonParser.parseString(response.body).getAsJsonObject();
            JsonObject discipleJson = root.has("detu") && root.get("detu").isJsonObject()
                ? root.getAsJsonObject("detu")
                : root;
            DiscipleTheoUser disciple = new DiscipleTheoUser();
            disciple.sucManh = ProtoJson.parseLong(discipleJson, "sucManh");
            return disciple;
        } catch (Exception e) {
            return null;
        }
    }

    public static boolean saveGameDisciple(DiscipleTheoUser disciple) {
        if (disciple == null) return false;
        JsonObject body = new JsonObject();
        body.addProperty("sucManh", disciple.sucManh);
        HttpClient.Response response = HttpClient.postJson(
            ApiRoutes.DISCIPLE_SAVE_GAME,
            SessionManager.getToken(),
            new Gson().toJson(body)
        );
        return response.status == 200 || response.status == 201 || response.status == 204;
    }

    public static void taoDisciple() {
        HttpClient.postJson(ApiRoutes.DISCIPLE_CREATE, SessionManager.getToken(), "{}");
    }
}
