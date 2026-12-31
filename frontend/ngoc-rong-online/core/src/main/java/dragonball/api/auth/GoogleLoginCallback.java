package dragonball.api.auth;
import dragonball.api.auth.GoogleLoginCallback;

public interface GoogleLoginCallback {
    void onSuccess(String idToken);
    void onFailure(String error);
}
