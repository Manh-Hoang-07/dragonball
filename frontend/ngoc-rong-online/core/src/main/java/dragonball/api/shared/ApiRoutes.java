package dragonball.api.shared;
import dragonball.api.shared.ApiRoutes;
import dragonball.game.npc.Npc;
import dragonball.game.item.Item;

public final class ApiRoutes {
    private ApiRoutes() {}

    public static final String AUTH_BAN = "/auth/ban";
    public static final String AUTH_REGISTER = "/auth/register";
    public static final String AUTH_LOGIN = "/auth/login";
    public static final String AUTH_LOGIN_GOOGLE = "/auth/login-google";
    public static final String AUTH_PROFILE = "/auth/profile";

    public static final String USER_PROFILE = "/user/profile";
    public static final String USER_SAVE_GAME = "/user/save-game";
    public static final String USER_BALANCE_WEB = "/user/balance-web";
    public static final String USER_USE_VANG_WEB = "/user/use-vang-web";
    public static final String USER_USE_NGOC_WEB = "/user/use-ngoc-web";
    public static final String USER_ITEM_WEB = "/user/item-web";
    public static final String USER_USE_ITEM_WEB = "/user/use-item-web";

    public static final String DISCIPLE_GET = "/detu/get";
    public static final String DISCIPLE_SAVE_GAME = "/detu/save-game";
    public static final String DISCIPLE_CREATE = "/detu/create";

    public static final String ITEM_USER_ITEMS = "/item/user-items";
    public static final String ITEM_ADD_ITEMS = "/item/add-items";
    public static final String ITEM_BY_UUIDS = "/item/by-uuids";

    public static final String GAMEDATA_MAP_NPCS = "/game-data/map/npcs";
    // Dot 5: NPC offline (map_npcs/map_npc_spawns). Gateway chua proxy
    // route nay sang gRPC — endpoint nay dang o game-data HTTP server,
    // client moi dung khi gateway co proxy. De co fallback: loi -> [].
    public static final String GAMEDATA_MAP_NPCS_OFFLINE = "/game-data/map/npcs/offline";
    public static final String GAMEDATA_MAP_WAYPOINTS = "/game-data/map/waypoints";
    // Dot E: qua offline (map_mob_spawns). Gateway proxy sang game-data
    // :3007 (gdProxyOffline). Loi -> [].
    public static final String GAMEDATA_MAP_MOBS = "/game-data/map/mobs";
    public static final String GAMEDATA_NPC_SHOP = "/game-data/npc-shop";
    public static final String GAMEDATA_MUSIC = "/game-data/music";
}
