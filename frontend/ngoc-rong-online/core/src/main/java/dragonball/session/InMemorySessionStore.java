package dragonball.session;

public class InMemorySessionStore implements SessionStore {
    private String token = "";
    private String refreshToken = "";
    private String role = "";
    private int authId;

    @Override
    public String getToken() {
        return token;
    }

    @Override
    public void setToken(String token) {
        this.token = token == null ? "" : token;
    }

    @Override
    public String getRefreshToken() {
        return refreshToken;
    }

    @Override
    public void setRefreshToken(String refreshToken) {
        this.refreshToken = refreshToken == null ? "" : refreshToken;
    }

    @Override
    public String getRole() {
        return role;
    }

    @Override
    public void setRole(String role) {
        this.role = role == null ? "" : role;
    }

    @Override
    public int getAuthId() {
        return authId;
    }

    @Override
    public void setAuthId(int authId) {
        this.authId = authId;
    }

    @Override
    public void reset() {
        token = "";
        refreshToken = "";
        role = "";
        authId = 0;
    }
}
