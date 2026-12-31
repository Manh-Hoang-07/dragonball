package dragonball.session;

public interface SessionStore {
    String getToken();
    void setToken(String token);
    String getRefreshToken();
    void setRefreshToken(String refreshToken);
    String getRole();
    void setRole(String role);
    int getAuthId();
    void setAuthId(int authId);
    void reset();
}
