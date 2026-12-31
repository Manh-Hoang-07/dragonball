package dragonball.session;

import dragonball.api.user.UserResponse;

public class PlayerSession {
    private final SessionStore sessionStore;
    private UserResponse userResponse;

    public PlayerSession(SessionStore sessionStore) {
        this.sessionStore = sessionStore;
    }

    public String getToken() {
        return sessionStore.getToken();
    }

    public void setToken(String token) {
        sessionStore.setToken(token);
    }

    public String getRefreshToken() {
        return sessionStore.getRefreshToken();
    }

    public void setRefreshToken(String refreshToken) {
        sessionStore.setRefreshToken(refreshToken);
    }

    public String getRole() {
        return sessionStore.getRole();
    }

    public void setRole(String role) {
        sessionStore.setRole(role);
    }

    public int getAuthId() {
        return sessionStore.getAuthId();
    }

    public void setAuthId(int authId) {
        sessionStore.setAuthId(authId);
    }

    public UserResponse getUserResponse() {
        return userResponse;
    }

    public void setUserResponse(UserResponse userResponse) {
        this.userResponse = userResponse;
    }

    public void reset() {
        sessionStore.reset();
        userResponse = null;
    }
}
