package dragonball.session;

import dragonball.api.user.UserResponse;
import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNull;

class PlayerSessionTest {
    @Test
    void delegatesAuthDataAndProfile() {
        InMemorySessionStore store = new InMemorySessionStore();
        PlayerSession session = new PlayerSession(store);
        session.setToken("token");
        session.setRefreshToken("refresh");
        session.setRole("PLAYER");
        session.setAuthId(7);

        UserResponse profile = new UserResponse();
        profile.gameName = "Goku";
        session.setUserResponse(profile);

        assertEquals("token", session.getToken());
        assertEquals("refresh", session.getRefreshToken());
        assertEquals("PLAYER", session.getRole());
        assertEquals(7, session.getAuthId());
        assertEquals("Goku", session.getUserResponse().gameName);

        session.reset();
        assertEquals("", session.getToken());
        assertNull(session.getUserResponse());
    }
}
