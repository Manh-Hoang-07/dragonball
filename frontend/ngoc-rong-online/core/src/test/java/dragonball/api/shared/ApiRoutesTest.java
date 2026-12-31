package dragonball.api.shared;

import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertEquals;

class ApiRoutesTest {
    @Test
    void routesMatchGatewayContracts() {
        assertEquals("/detu/get", ApiRoutes.DISCIPLE_GET);
        assertEquals("/detu/save-game", ApiRoutes.DISCIPLE_SAVE_GAME);
        assertEquals("/detu/create", ApiRoutes.DISCIPLE_CREATE);

        assertEquals("/item/user-items", ApiRoutes.ITEM_USER_ITEMS);
        assertEquals("/item/add-items", ApiRoutes.ITEM_ADD_ITEMS);
        assertEquals("/item/by-uuids", ApiRoutes.ITEM_BY_UUIDS);

        assertEquals("/user/save-game", ApiRoutes.USER_SAVE_GAME);
        assertEquals("/game-data/map/npcs", ApiRoutes.GAMEDATA_MAP_NPCS);
    }
}
