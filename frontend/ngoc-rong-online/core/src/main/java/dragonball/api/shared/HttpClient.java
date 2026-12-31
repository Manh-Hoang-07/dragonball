package dragonball.api.shared;
import dragonball.api.shared.HttpClient;

import dragonball.app.AppConfig;

import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.io.OutputStream;
import java.net.ConnectException;
import java.net.HttpURLConnection;
import java.net.NoRouteToHostException;
import java.net.SocketTimeoutException;
import java.net.URL;
import java.net.UnknownHostException;
import java.nio.charset.StandardCharsets;

public final class HttpClient {
    private HttpClient() {}

    public static final class Response {
        public final int status;
        public final String body;
        public final boolean networkError;

        public Response(int status, String body, boolean networkError) {
            this.status = status;
            this.body = body;
            this.networkError = networkError;
        }
    }

    public static Response get(String path, String token) {
        return request(path, "GET", token, null, 10000, 10000);
    }

    public static Response postJson(String path, String token, String jsonBody) {
        return request(path, "POST", token, jsonBody, 10000, 10000);
    }

    public static Response request(String path, String method, String token, String body, int connectTimeout, int readTimeout) {
        HttpURLConnection conn = null;
        try {
            String baseUrl = AppConfig.get("api.base.url");
            conn = (HttpURLConnection) new URL(baseUrl + path).openConnection();
            conn.setRequestMethod(method);
            conn.setConnectTimeout(connectTimeout);
            conn.setReadTimeout(readTimeout);
            conn.setRequestProperty("Accept", "application/json");
            if (token != null && !token.isEmpty()) {
                conn.setRequestProperty("Authorization", "Bearer " + token);
            }
            if (body != null) {
                conn.setRequestProperty("Content-Type", "application/json; charset=UTF-8");
                conn.setDoOutput(true);
                try (OutputStream out = conn.getOutputStream()) {
                    out.write(body.getBytes(StandardCharsets.UTF_8));
                }
            }

            int status = conn.getResponseCode();
            java.io.InputStream stream = status >= 200 && status < 300
                ? conn.getInputStream()
                : conn.getErrorStream();
            String responseBody = readBody(stream);
            return new Response(status, responseBody, false);
        } catch (Exception e) {
            return new Response(0, "", isNetworkError(e));
        } finally {
            if (conn != null) conn.disconnect();
        }
    }

    private static String readBody(java.io.InputStream stream) {
        if (stream == null) return "";
        try (BufferedReader reader = new BufferedReader(new InputStreamReader(stream, StandardCharsets.UTF_8))) {
            StringBuilder body = new StringBuilder();
            String line;
            while ((line = reader.readLine()) != null) body.append(line.trim());
            return body.toString();
        } catch (Exception e) {
            return "";
        }
    }

    public static boolean isNetworkError(Exception e) {
        return e instanceof UnknownHostException
            || e instanceof ConnectException
            || e instanceof SocketTimeoutException
            || e instanceof NoRouteToHostException;
    }
}
