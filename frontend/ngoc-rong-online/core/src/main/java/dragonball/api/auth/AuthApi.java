package dragonball.api.auth;

import com.google.gson.JsonObject;
import com.google.gson.JsonParser;
import com.google.gson.Gson;
import com.google.gson.reflect.TypeToken;
import dragonball.api.user.ProfileResult;
import dragonball.api.user.UserResponse;
import dragonball.api.shared.ApiRoutes;
import dragonball.api.shared.HttpClient;
import dragonball.api.shared.ProtoJson;
import dragonball.api.disciple.DiscipleApi;
import dragonball.api.gamedata.GameDataApi;
import dragonball.game.map.MapDataCache;
import dragonball.game.map.MapIdHelper;
import dragonball.game.map.NpcServerData;
import dragonball.app.Callback;
import dragonball.session.LocalStorage;
import dragonball.session.SessionManager;

import java.util.List;

public final class AuthApi {
    private AuthApi() {}

    public static volatile boolean loiMangGanNhat = false;
    public static volatile String loiDangKyGanNhat = "";

    public static BanStatus isNotBanned(String token) {
        HttpClient.Response response = HttpClient.get(ApiRoutes.AUTH_BAN, token);
        if (response.status == 0) return BanStatus.SERVER_ERROR;
        if (response.status != 200) return BanStatus.BAN;
        try {
            JsonObject json = JsonParser.parseString(response.body).getAsJsonObject();
            if (!json.has("success")) return BanStatus.SERVER_ERROR;
            return json.get("success").getAsBoolean() ? BanStatus.PASS : BanStatus.BAN;
        } catch (Exception e) {
            return BanStatus.SERVER_ERROR;
        }
    }

    public static boolean register(String username, String password, String realname, String email, String gameName) {
        loiMangGanNhat = false;
        loiDangKyGanNhat = "";
        JsonObject body = new JsonObject();
        body.addProperty("username", username);
        body.addProperty("realname", realname);
        body.addProperty("password", password);
        body.addProperty("email", email);
        body.addProperty("gameName", gameName);
        HttpClient.Response response = HttpClient.postJson(
            ApiRoutes.AUTH_REGISTER, null, new Gson().toJson(body)
        );
        if (response.status == 200 || response.status == 201) return true;
        if (response.status == 0 || response.status >= 500) loiMangGanNhat = true;
        else if (!response.body.isEmpty()) {
            try {
                JsonObject error = JsonParser.parseString(response.body).getAsJsonObject();
                if (error.has("message")) loiDangKyGanNhat = error.get("message").getAsString();
                else if (error.has("error")) loiDangKyGanNhat = error.get("error").getAsString();
            } catch (Exception ignored) {}
        }
        return false;
    }

    public static ProfileResult login(String username, String password) {
        loiMangGanNhat = false;
        JsonObject body = new JsonObject();
        body.addProperty("username", username);
        body.addProperty("password", password);
        HttpClient.Response response = HttpClient.postJson(
            ApiRoutes.AUTH_LOGIN, null, new Gson().toJson(body)
        );
        if (response.status == 0) {
            loiMangGanNhat = true;
            return null;
        }
        if (response.status != 200 && response.status != 201) return null;
        try {
            JsonObject json = JsonParser.parseString(response.body).getAsJsonObject();
            String accessToken = json.get("access_token").getAsString();
            String refreshToken = json.get("refresh_token").getAsString();
            int authId = json.has("auth_id") ? json.get("auth_id").getAsInt() : 0;
            String role = json.has("role") ? json.get("role").getAsString() : "";
            SessionManager.setToken(accessToken);
            SessionManager.setRefresh_token(refreshToken);
            SessionManager.setAuth_id(authId);
            SessionManager.setRole(role);
            return getProfile(accessToken);
        } catch (Exception e) {
            return null;
        }
    }

    public static ProfileResult getProfile(String token) {
        loiMangGanNhat = false;
        HttpClient.Response response = HttpClient.get(ApiRoutes.USER_PROFILE, token);
        if (response.status == 401) return ProfileResult.tokenInvalid();
        if (response.status == 403) {
            String message = "Tài khoản đang bị tạm khóa";
            try {
                JsonObject error = JsonParser.parseString(response.body).getAsJsonObject();
                if (error.has("message")) message = error.get("message").getAsString();
            } catch (Exception ignored) {}
            return ProfileResult.banned(message);
        }
        if (response.status != 200) {
            if (response.networkError) loiMangGanNhat = true;
            return ProfileResult.serverError();
        }
        try {
            JsonObject root = JsonParser.parseString(response.body).getAsJsonObject();
            if (!root.has("user") || !root.get("user").isJsonObject()) return ProfileResult.serverError();
            JsonObject u = root.getAsJsonObject("user");
            UserResponse user = new UserResponse();
            user.id = ProtoJson.parseLong(u, "id");
            user.vang = ProtoJson.parseLong(u, "vang");
            user.ngoc = ProtoJson.parseLong(u, "ngoc");
            user.sucManh = ProtoJson.parseLong(u, "sucManh");
            user.vangNapTuWeb = ProtoJson.parseLong(u, "vangNapTuWeb");
            user.ngocNapTuWeb = ProtoJson.parseLong(u, "ngocNapTuWeb");
            user.x = u.has("x") ? u.get("x").getAsFloat() : 0f;
            user.y = u.has("y") ? u.get("y").getAsFloat() : 0f;
            user.mapHienTai = u.has("mapHienTai") ? u.get("mapHienTai").getAsString() : "";
            user.gameName = u.has("gameName") ? u.get("gameName").getAsString() : "";
            user.daVaoTaiKhoanLanDau = u.has("daVaoTaiKhoanLanDau") && u.get("daVaoTaiKhoanLanDau").getAsBoolean();
            user.coDisciple = u.has("coDisciple") && u.get("coDisciple").getAsBoolean();
            if (user.coDisciple) user.deTu = DiscipleApi.getDisciple(token);
            if (u.has("danhSachVatPhamWeb") && u.get("danhSachVatPhamWeb").isJsonArray()) {
                user.danhSachVatPhamWeb = new Gson().fromJson(
                    u.getAsJsonArray("danhSachVatPhamWeb"),
                    new TypeToken<List<Integer>>(){}.getType()
                );
            }
            String[] authProfile = getProfileAuth(token);
            if (authProfile != null) {
                user.role = authProfile[0];
                user.biBan = "true".equals(authProfile[1]);
                user.username = authProfile[2];
            }
            SessionManager.setUserResponse(user);
            LocalStorage.saveLastUser(user.username, token);

            int mapId = MapIdHelper.layMapId(user.mapHienTai);
            if ("admin".equalsIgnoreCase(user.gameName)) {
                // Map 0 (Lang Aru) da thay bang du lieu NRO: mat dat o
                // y=432 (tileTop hang 18 x 24) — dung y spawn cua qua/NPC
                // trong maps.json. x=780 nam giua 3 qua template 0 (780/900/1020).
                mapId = 0;
                user.mapHienTai = "Làng Aru";
                user.x = 780;
                user.y = 432;
            }
            final int mapIdOffline = mapId;
            if (mapIdOffline >= 0) {
                GameDataApi.getNpcsForMap(mapIdOffline, new Callback<List<NpcServerData>>() {
                    @Override
                    public void onResult(List<NpcServerData> data) {
                        MapDataCache.getInstance().luu(mapIdOffline, data);
                    }
                });
            }
            return ProfileResult.ok(user);
        } catch (Exception e) {
            return ProfileResult.serverError();
        }
    }

    public static String[] getProfileAuth(String token) {
        HttpClient.Response response = HttpClient.get(ApiRoutes.AUTH_PROFILE, token);
        if (response.status != 200 || response.body.isEmpty()) return null;
        try {
            JsonObject json = JsonParser.parseString(response.body).getAsJsonObject();
            String role = json.has("role") ? json.get("role").getAsString() : "";
            String banned = json.has("biBan") ? json.get("biBan").getAsString() : "false";
            String username = json.has("username") ? json.get("username").getAsString() : "";
            return new String[] { role, banned, username };
        } catch (Exception e) {
            return null;
        }
    }

    public static LoginWithGoogleResponse loginWithGoogle(String idToken) {
        JsonObject body = new JsonObject();
        body.addProperty("tokenFromGoogle", idToken);
        HttpClient.Response response = HttpClient.postJson(
            ApiRoutes.AUTH_LOGIN_GOOGLE, null, new Gson().toJson(body)
        );
        if (response.status == 0) loiMangGanNhat = true;
        if (response.status != 200 && response.status != 201) return null;
        try {
            JsonObject json = JsonParser.parseString(response.body).getAsJsonObject();
            LoginWithGoogleResponse result = new LoginWithGoogleResponse();
            result.accessToken = json.get("access_token").getAsString();
            result.refreshToken = json.get("refresh_token").getAsString();
            result.authId = json.has("auth_id") ? json.get("auth_id").getAsInt() : 0;
            result.register = json.has("register") && json.get("register").getAsBoolean();
            return result;
        } catch (Exception e) {
            return null;
        }
    }

    public static class LoginWithGoogleResponse {
        public String accessToken;
        public String refreshToken;
        public int authId;
        public boolean register;
    }
}
