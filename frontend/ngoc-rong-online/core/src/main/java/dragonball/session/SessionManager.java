package dragonball.session;
import dragonball.session.PlayerData;
import dragonball.ui.gameplay.hud.GameplayHUD;
import dragonball.session.SessionManager;

import dragonball.app.Main;
import dragonball.realtime.state.RongThanState;
import dragonball.api.user.UserResponse;
import dragonball.game.player.PlayerCharacter;

public class SessionManager {
    private static SessionStore sessionStore = new InMemorySessionStore();
    private static PlayerSession playerSession = new PlayerSession(sessionStore);
    private static String tenTaiKhoan = null;
    private static boolean dangDangNhap = false;
    private static PlayerData duLieuNguoiChoi = null;
    private static GameplayHUD veHUD = null;
    private static PlayerCharacter nhanVat = null;
    private static boolean forceLogout = false;
    private static String forceLogoutMessage = "";
    public static Main game;
    public static String gameSessionId;
    private static RongThanState rongThanState = null;

    public static void setDuLieuStateManagement(PlayerCharacter nhanvatt, GameplayHUD veHUDD,PlayerData duLieuNguoiChoii) {
        duLieuNguoiChoi = duLieuNguoiChoii;
        veHUD = veHUDD;
        nhanVat = nhanvatt;
    }

    public static void setUserResponse(UserResponse userResponsee) {
        playerSession.setUserResponse(userResponsee);
    }

    public static PlayerData getPlayerData() {
        return duLieuNguoiChoi;
    }

    public static void resetAll() {
        veHUD = null;
        nhanVat = null;
        duLieuNguoiChoi = null;
        gameSessionId = null;
        rongThanState = null;
        sessionStore.reset();
        playerSession.reset();
    }

    public static GameplayHUD getGameplayHUD() {
        return veHUD;
    }

    public static PlayerCharacter getPlayerCharacter() {
        return nhanVat;
    }

    public static boolean getDangDangNhap() {
        return dangDangNhap;
    }

    public static String getTenTaiKhoan() {
        return tenTaiKhoan;
    }

    public static UserResponse getUserResponse() {
        return playerSession.getUserResponse();
    }

    public static String getToken() {
        return playerSession.getToken();
    }

    public static void setToken(String tokenn) {
        playerSession.setToken(tokenn);
    }

    public static String getRefresh_token() {
        return playerSession.getRefreshToken();
    }

    public static void setRefresh_token(String refresh_tokenn) {
        playerSession.setRefreshToken(refresh_tokenn);
    }

    public static String getRole() {
        return playerSession.getRole();
    }

    public static void setRole(String rolee) {
        playerSession.setRole(rolee);
    }

    public static int getAuth_id() {
        return playerSession.getAuthId();
    }

    public static void setAuth_id(int auth_idd) {
        playerSession.setAuthId(auth_idd);
    }

    public static RongThanState getRongThanState() {
        return rongThanState;
    }

    public static void setRongThanState(RongThanState state) {
        rongThanState = state;
    }

    public static void setPlayerData(PlayerData duLieuNguoiChoii) {
        duLieuNguoiChoi = duLieuNguoiChoii;
    }

    public static boolean isForceLogout() { return forceLogout; }
    public static void setForceLogout(boolean value) { forceLogout = value; }
    public static String getForceLogoutMessage() { return forceLogoutMessage; }
    public static void setForceLogoutMessage(String msg) { forceLogoutMessage = msg; }

    public static String getCurrentMap() {
        return veHUD.layTenMap();
    }
}
