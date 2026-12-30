package com.dang.dragonboy.ios;

import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.net.HttpURLConnection;
import java.net.URL;
import java.net.URLEncoder;
import java.security.MessageDigest;
import java.util.HashMap;
import java.util.Map;
import java.util.UUID;

import com.badlogic.gdx.Gdx;
import com.dang.dragonboy.he_thong.AppConfig;
import com.dang.dragonboy.network.GoogleLoginCallback;
import com.dang.dragonboy.network.GoogleOAuthProvider;

/**
 * Đăng nhập Google trên iOS theo luồng Authorization Code + PKCE.
 *
 * <p>OS không có SDK Google Sign-In trong runtime MobiVM này, nên dùng
 * luồng "iOS client" của Google Cloud Console: mở trình duyệt hệ thống,
 * nhận kết quả qua URL scheme {@code com.dang.dragonboy.ios:/oauth2redirect}
 * (đăng ký trong Info.plist) và đổi code lấy {@code id_token} bằng HTTP
 * thuần (không cần {@code client_secret}).</p>
 *
 * <p>Setup bắt buộc trên Google Cloud Console (thực hiện 1 lần, trước khi
 * build): tạo OAuth Client ID loại "iOS" với bundle ID
 * {@code com.dang.dragonboy.ios}, authorized redirect URI
 * {@code com.dang.dragonboy.ios:/oauth2redirect}, rồi đặt client ID vào
 * {@code secrets.properties} ở key {@code google.client.id.ios}.</p>
 *
 * <p>Nhận redirect: {@link IOSLauncher} override {@code openURL(...)} và
 * gọi {@link #nhanRedirect(String)} với URL đầy đủ.</p>
 */
public class IOSGoogleOAuth implements GoogleOAuthProvider {

    /** Redirect URI đăng ký trên Google Cloud Console (loại iOS client). */
    private static final String REDIRECT_URI = "com.dang.dragonboy.ios:/oauth2redirect";
    /** Scheme dùng để nhận kết quả, khớp với Info.plist. */
    private static final String URL_SCHEME = "com.dang.dragonboy.ios";
    /** Key config chứa OAuth Client ID loại "iOS". */
    private static final String CLIENT_ID_KEY = "google.client.id.ios";

    private static String clientIdChuaHoanThanh;
    private static String codeVerifierChuaHoanThanh;
    private static GoogleLoginCallback callbackChuaHoanThanh;

    @Override
    public void login(final GoogleLoginCallback callback) {
        final String clientId;
        try {
            clientId = AppConfig.get(CLIENT_ID_KEY);
        } catch (RuntimeException e) {
            callback.onFailure("Chua cau hinh Google Client ID iOS "
                + "(" + CLIENT_ID_KEY + ")");
            return;
        }

        String codeVerifier = taoNonce();
        String codeChallenge = taoCodeChallenge(codeVerifier);
        String authUrl = "https://accounts.google.com/o/oauth2/v2/auth"
            + "?client_id=" + maHoa(clientId)
            + "&redirect_uri=" + maHoa(REDIRECT_URI)
            + "&response_type=code"
            + "&scope=" + maHoa("openid email profile")
            + "&code_challenge=" + maHoa(codeChallenge)
            + "&code_challenge_method=S256";

        clientIdChuaHoanThanh = clientId;
        codeVerifierChuaHoanThanh = codeVerifier;
        callbackChuaHoanThanh = callback;

        Gdx.net.openURI(authUrl);
    }

    /**
     * Xử lý URL redirect khi OS đưa app trở lại. Gọi từ {@link IOSLauncher}.
     * Trả về {@code true} nếu URL thuộc luồng đăng nhập Google.
     */
    public static boolean nhanRedirect(final String urlChuyenDe) {
        if (urlChuyenDe == null || !urlChuyenDe.startsWith(URL_SCHEME + ":")
                || callbackChuaHoanThanh == null) {
            return false;
        }
        Map<String, String> thamSo = parseQuery(urlChuyenDe);
        if (thamSo.containsKey("error")) {
            String loi = thamSo.get("error");
            GoogleLoginCallback callback = callbackChuaHoanThanh;
            callbackChuaHoanThanh = null;
            codeVerifierChuaHoanThanh = null;
            clientIdChuaHoanThanh = null;
            if (callback != null) {
                callback.onFailure("Google tu choi: " + loi);
            }
            return true;
        }
        final String code = thamSo.get("code");
        if (code == null || code.isEmpty()) {
            return false;
        }
        final String clientId = clientIdChuaHoanThanh;
        final String codeVerifier = codeVerifierChuaHoanThanh;
        final GoogleLoginCallback callback = callbackChuaHoanThanh;
        callbackChuaHoanThanh = null;
        codeVerifierChuaHoanThanh = null;
        clientIdChuaHoanThanh = null;
        if (callback == null) {
            return true;
        }
        new Thread(new Runnable() {
            @Override
            public void run() {
                try {
                    final String idToken = doiCodeLayIdToken(
                        code, clientId, codeVerifier);
                    Gdx.app.postRunnable(new Runnable() {
                        @Override
                        public void run() {
                            callback.onSuccess(idToken);
                        }
                    });
                } catch (final Exception e) {
                    Gdx.app.postRunnable(new Runnable() {
                        @Override
                        public void run() {
                            callback.onFailure("Doi code lay id_token that bai: "
                                + e.getMessage());
                        }
                    });
                }
            }
        }).start();
        return true;
    }

    /** Đổi authorization code lấy {@code id_token} bằng HTTP thuần. */
    private static String doiCodeLayIdToken(String code, String clientId,
            String codeVerifier) throws Exception {
        String body = "code=" + maHoa(code)
            + "&client_id=" + maHoa(clientId)
            + "&redirect_uri=" + maHoa(REDIRECT_URI)
            + "&grant_type=authorization_code"
            + "&code_verifier=" + maHoa(codeVerifier);

        HttpURLConnection conn = (HttpURLConnection) new URL(
            "https://oauth2.googleapis.com/token").openConnection();
        try {
            conn.setRequestMethod("POST");
            conn.setDoOutput(true);
            conn.setRequestProperty("Content-Type",
                "application/x-www-form-urlencoded");
            conn.getOutputStream().write(body.getBytes("UTF-8"));
            conn.getOutputStream().close();

            BufferedReader reader = new BufferedReader(
                new InputStreamReader(conn.getInputStream(), "UTF-8"));
            StringBuilder response = new StringBuilder();
            String line;
            while ((line = reader.readLine()) != null) {
                response.append(line);
            }
            reader.close();

            Map<String, String> json = parseJson(response.toString());
            String idToken = json.get("id_token");
            if (idToken == null) {
                throw new Exception("Khong tim thay id_token: " + response);
            }
            return idToken;
        } finally {
            conn.disconnect();
        }
    }

    /** Parse query string thành map, tự decode URL. */
    static Map<String, String> parseQuery(String url) {
        Map<String, String> params = new HashMap<String, String>();
        int batDau = url.indexOf('?');
        if (batDau < 0) return params;
        String query = url.substring(batDau + 1);
        for (String pair : query.split("&")) {
            int dauBang = pair.indexOf('=');
            if (dauBang > 0) {
                params.put(giaGiaiMa(pair.substring(0, dauBang)),
                    giaGiaiMa(pair.substring(dauBang + 1)));
            }
        }
        return params;
    }

    /** Parse JSON phẳng {@code {"k":"v",...}} thành map (không cần thư viện). */
    private static Map<String, String> parseJson(String json) {
        Map<String, String> params = new HashMap<String, String>();
        String trimmed = json.trim();
        if (trimmed.startsWith("{")) trimmed = trimmed.substring(1);
        if (trimmed.endsWith("}")) trimmed = trimmed.substring(0, trimmed.length() - 1);
        for (String part : trimmed.split(",")) {
            String[] kv = part.split(":", 2);
            if (kv.length == 2) {
                params.put(kv[0].trim().replace("\"", ""),
                    kv[1].trim().replace("\"", ""));
            }
        }
        return params;
    }

    /** PKCE S256: {@code base64url(SHA-256(codeVerifier))}, không padding. */
    private static String taoCodeChallenge(String codeVerifier) {
        try {
            byte[] hash = MessageDigest.getInstance("SHA-256")
                .digest(codeVerifier.getBytes("UTF-8"));
            return maHoaBase64Url(hash);
        } catch (Exception e) {
            // Không tính được thì fallback plain (kém an toàn, vẫn chạy).
            return codeVerifier;
        }
    }

    /** Mã hoá base64url theo chuẩn RFC 4648 §5, không dùng java.util.Base64. */
    private static String maHoaBase64Url(byte[] bytes) {
        String bang = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_";
        StringBuilder ketQua = new StringBuilder();
        for (int i = 0; i < bytes.length; i += 3) {
            int soByteCon = bytes.length - i;
            int so1 = bytes[i] & 0xFF;
            int so2 = soByteCon > 1 ? bytes[i + 1] & 0xFF : 0;
            int so3 = soByteCon > 2 ? bytes[i + 2] & 0xFF : 0;
            ketQua.append(bang.charAt(so1 >>> 2));
            ketQua.append(bang.charAt(((so1 & 0x03) << 4) | (so2 >>> 4)));
            if (soByteCon > 1) {
                ketQua.append(bang.charAt(((so2 & 0x0F) << 2) | (so3 >>> 6)));
            }
            if (soByteCon > 2) {
                ketQua.append(bang.charAt(so3 & 0x3F));
            }
        }
        return ketQua.toString();
    }

    private static String taoNonce() {
        return UUID.randomUUID().toString().replace("-", "");
    }

    private static String maHoa(String giaTri) {
        try {
            return URLEncoder.encode(giaTri, "UTF-8");
        } catch (Exception e) {
            return giaTri;
        }
    }

    private static String giaGiaiMa(String giaTri) {
        try {
            return java.net.URLDecoder.decode(giaTri, "UTF-8");
        } catch (Exception e) {
            return giaTri;
        }
    }
}
