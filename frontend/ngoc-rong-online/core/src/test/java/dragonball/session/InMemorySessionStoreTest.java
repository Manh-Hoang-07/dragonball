package dragonball.session;

import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertEquals;

class InMemorySessionStoreTest {
    @Test
    void storesAndResetAuthenticationState() {
        SessionStore store = new InMemorySessionStore();
        store.setToken("access-token");
        store.setRefreshToken("refresh-token");
        store.setRole("PLAYER");
        store.setAuthId(42);

        assertEquals("access-token", store.getToken());
        assertEquals("refresh-token", store.getRefreshToken());
        assertEquals("PLAYER", store.getRole());
        assertEquals(42, store.getAuthId());

        store.reset();

        assertEquals("", store.getToken());
        assertEquals("", store.getRefreshToken());
        assertEquals("", store.getRole());
        assertEquals(0, store.getAuthId());
    }
}
