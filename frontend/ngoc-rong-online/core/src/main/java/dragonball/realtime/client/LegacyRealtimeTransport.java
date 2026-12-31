package dragonball.realtime.client;
import dragonball.realtime.client.RealtimeClient;
import dragonball.realtime.client.LegacyRealtimeTransport;
import dragonball.realtime.client.GoRealtimeTransport;
import dragonball.realtime.state.PlayerState;
import dragonball.realtime.state.WorldState;
import dragonball.realtime.client.KhungGiaoDich;
import dragonball.realtime.client.MOD_SERVER;

import com.badlogic.gdx.Gdx;
import dragonball.session.PlayerData;
import dragonball.session.SessionManager;
import dragonball.app.AppConfig;
import dragonball.game.item.Item;
import dragonball.api.item.ItemCanLuu;
import dragonball.game.player.PlayerCharacter;
import dragonball.game.skill.SkillCatalog;

import io.socket.client.IO;
import io.socket.client.Socket;
import io.socket.emitter.Emitter;
import org.json.JSONObject;
import java.util.*;
import com.google.gson.Gson;
import java.net.URL;
import java.net.HttpURLConnection;

public class LegacyRealtimeTransport {

    public static Socket socket;
    private static boolean eventsRegistered = false;
    public static boolean isReconnecting = false;
    public static boolean isManualDisconnect = false;
    public static final int MAX_RETRY = 5;
    public static int retryCount = 0;

    public static void connect(String token) {
        // Go game-service (dragonboy-game-service-go, ws-game :3012) là server
        // realtime duy nhất còn chạy. Socket.IO NestJS production
        // (ws.dangpham.id.vn) không còn dùng nữa nên kết nối thẳng Go.
        GoRealtimeTransport.connect(token);
    }

    // Phần Socket.IO master cũ đã bị loại bỏ: cần Socket.IO thì khôi phục từ
    // git history (RealtimeClient.java, trước commit này).
    private static void connectSocketIoLegacy(String token) {
        if (isConnected()) return;
        if (isReconnecting) return;

        try {
            IO.Options opts = new IO.Options();
            opts.transports = new String[]{"websocket"};
            opts.reconnection = false;

            // Gửi token + gameSessionId qua auth thay vì extraHeaders
            Map<String, String> auth = new HashMap<>();
            auth.put("token", token);
            auth.put("gameSessionId", SessionManager.gameSessionId);
            opts.auth = auth;

            socket = IO.socket(AppConfig.get("ws.nestjs.url"), opts);

            socket.on(Socket.EVENT_CONNECT, new Emitter.Listener() {
                @Override
                public void call(Object... args) {
                    System.out.println("WS CONNECTED");
                    retryCount = 0;
                    isReconnecting = false;
                    if (!eventsRegistered) {
                        // Lần đầu connect
                        registerGameEvents();
                        eventsRegistered = true;
                        isManualDisconnect = false;
                    } else {
                        // Reconnect (dưới hoặc trên 10s)
                        // Push lại state thật vì A, C, D có thể đang thấy state cũ
                        syncMyState();
                        try {
                            guiPlayerMove(SessionManager.getPlayerCharacter());
                        } catch (Exception e) {

                        }
                    }

                    // === connect Go sau khi Socket.IO master OK ===
                    GoRealtimeTransport.connect(token);
                }
            });

            socket.on(Socket.EVENT_CONNECT_ERROR, new Emitter.Listener() {
                @Override
                public void call(Object... args) {
                    System.out.println("WS CONNECT ERROR: " + args[0]);
                    scheduleReconnect();
                }
            });

            socket.on(Socket.EVENT_DISCONNECT, new Emitter.Listener() {
                @Override
                public void call(Object... args) {
                    String reason = args.length > 0 ? args[0].toString() : "";
                    if (!reason.equals("io server disconnect")) {
                        scheduleReconnect();
                    }

                    // === master mất → kill luôn slave ===
                    GoRealtimeTransport.disconnect();
                }
            });

            socket.connect();

        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    private static void scheduleReconnect() {
        if (isReconnecting || isManualDisconnect) return;
        if (retryCount >= MAX_RETRY) return;

        isReconnecting = true;
        retryCount++;

//        long delay = (long) Math.pow(2, retryCount) * 1000L;
        final long delay = 5 * 1000L;

        new Thread(new Runnable() {
            @Override
            public void run() {
                try {
                    Thread.sleep(delay);
                } catch (InterruptedException ignored) {}

                if (isManualDisconnect) return;

                callPlayThenConnect();
            }
        }).start();
    }

    private static void callPlayThenConnect() {
        new Thread(new Runnable() {
            @Override
            public void run() {
                try {
                    if (isManualDisconnect) return;

                    URL url = new URL(AppConfig.get("api.base.url")+"/game/play");
                    HttpURLConnection conn = (HttpURLConnection) url.openConnection();
                    conn.setRequestMethod("POST");
                    conn.setRequestProperty("Authorization", "Bearer " + SessionManager.getToken());
                    conn.setRequestProperty("Content-Type", "application/json");
                    conn.setDoOutput(true);

                    int responseCode = conn.getResponseCode();

                    if (responseCode == 200 || responseCode == 201) {
                        // Đọc gameSessionId từ response
                        Scanner scanner = new Scanner(conn.getInputStream());
                        StringBuilder responseBody = new StringBuilder();
                        while (scanner.hasNextLine()) responseBody.append(scanner.nextLine());
                        scanner.close();

                        JSONObject json = new JSONObject(responseBody.toString());
                        String gameSessionId = json.getString("gameSessionId");
                        SessionManager.gameSessionId = gameSessionId;

                        System.out.println("/play success → gameSessionId: " + gameSessionId);
                        isReconnecting = false;

                        if (socket != null) {
                            socket.off();
                            socket.close();
                        }
                        eventsRegistered = false;
                        connect(SessionManager.getToken());

                    } else if (responseCode == 401) {
                        System.out.println("Token expired, need re-login");
                        handleTokenExpired();
                    } else {
                        System.out.println("/play failed: " + responseCode);
                        isReconnecting = false;
                        scheduleReconnect();
                    }

                    conn.disconnect();
                } catch (Exception e) {
                    e.printStackTrace();
                    isReconnecting = false;
                    scheduleReconnect();
                }
            }
        }).start();
    }

    public static void disconnect() {
        eventsRegistered = false;
        isManualDisconnect = true;
        GoRealtimeTransport.disconnect();
        if (socket != null) socket.disconnect();
    }

    /**
     * Dùng khi muốn HOÀN TOÀN reset socket để chuẩn bị connect lại (ví dụ: login acc mới, MAX_RETRY).
     *
     * Tại sao KHÔNG dùng disconnect() trong các trường hợp này?
     * → disconnect() set isManualDisconnect = true — flag này block MỌI reconnect/retry về sau.
     * → retryCount KHÔNG được reset → khi acc mới connect, nếu lỗi xảy ra,
     *   scheduleReconnect() check (retryCount >= MAX_RETRY) → return luôn, không retry được.
     * → Tóm lại: disconnect() chỉ phù hợp khi thoát game hẳn, KHÔNG phù hợp khi
     *   còn muốn connect lại (dù là acc khác).
     *
     * reset() khác disconnect() ở chỗ:
     * → Xóa sạch toàn bộ state tĩnh (retryCount, isManualDisconnect, isReconnecting, eventsRegistered)
     * → Đảm bảo lần connect() tiếp theo hoạt động hoàn toàn như lần đầu tiên.
     */
    public static void reset() {
        eventsRegistered = false;
        isManualDisconnect = false;
        isReconnecting = false;
        retryCount = 0;
        if (socket != null) {
            socket.off();
            socket.close();
            socket = null;
        }
        GoRealtimeTransport.disconnect();
    }

    private static void handleTokenExpired() {
        isManualDisconnect = true;
        SessionManager.setForceLogout(true);
        SessionManager.setForceLogoutMessage("Phiên đăng nhập đã hết hạn hoặc bị thu hồi");
    }

    private static void registerGameEvents() {
        // ===== PLAYER STATE (đụng Texture → postRunnable) =====
        socket.on("mapSnapshot", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                Gdx.app.postRunnable(new Runnable() {
                    @Override
                    public void run() {
                        WorldState.onMapSnapshot(args);
                    }
                });
            }
        });

        socket.on("playerSpawn", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                Gdx.app.postRunnable(new Runnable() {
                    @Override
                    public void run() {
                        System.out.println("===== playerSpawn =====");
                        System.out.println(args[0]);
                        WorldState.onPlayerSpawn(args);
                    }
                });
            }
        });

        socket.on("playerDespawn", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                Gdx.app.postRunnable(new Runnable() {
                    @Override
                    public void run() {
                        System.out.println("===== playerDespawn =====");
                        System.out.println(args[0]);
                        WorldState.onPlayerDespawn(args);
                    }
                });
            }
        });

        // Race condition không đáng kể với game → không cần postRunnable
        if (PlayerState.modServer == MOD_SERVER.NESTJS) {
            socket.on("playerSync", new Emitter.Listener() {
                @Override
                public void call(Object... args) {
                    WorldState.onPlayerSync(args);
                }
            }); // PlayerSync giờ đến từ Go k phải NestJS nữa
        }
        socket.on("playerChat", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                WorldState.onPlayerChat(args);
            }
        });

        // ===== SKILL (không đụng Texture) =====
        socket.on("useSkill", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                WorldState.onUseSkill(args);
            }
        });
        socket.on("cancelSkill", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                WorldState.onCancelSkill(args);
            }
        });
        socket.on("syncSkills", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                WorldState.onSyncSkills(args);
            }
        });

        // ===== DEO LUNG (đụng Texture → postRunnable) =====
        socket.on("useCosmetic", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                Gdx.app.postRunnable(new Runnable() {
                    @Override
                    public void run() {
                        WorldState.onPlayerUseCosmetic(args);
                    }
                });
            }
        });
        socket.on("cancelCosmetic", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                Gdx.app.postRunnable(new Runnable() {
                    @Override
                    public void run() {
                        WorldState.onPlayerCancelCosmetic(args);
                    }
                });
            }
        });

        // ===== ITEM (không đụng Texture) =====
        socket.on("addItem", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                WorldState.onAddItem(args);
            }
        });

        // ===== TRADE (không đụng Texture) =====
        socket.on("trade:request", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                WorldState.onTradeItem(args);
            }
        });
        socket.on("trade:open", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                WorldState.onTradeOpen(args);
            }
        });
        socket.on("trade:cancelled", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                WorldState.onTradeCancel(args);
            }
        });
        socket.on("trade:offer:update", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                WorldState.onTradeUpdate(args);
            }
        });
        socket.on("trade:bothLocked", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                WorldState.onTradeBothLock(args);
            }
        });
        socket.on("trade:check:ok", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                WorldState.onTradeCheckOk(args);
            }
        });
        socket.on("trade:success", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                WorldState.onTradeSuccess(args);
            }
        });

        // ===== NOTIFICATION (không đụng Texture) =====
        socket.on("notification", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                WorldState.onNotification(args);
            }
        });

        // ===== Gọi Rồng Thần =====
        socket.on("uocRongThanResult", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                WorldState.onRongThanResult(args);
            }
        });
        socket.on("uocRongThan", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                WorldState.onRongThan(args);
            }
        });

        // ===== FORCE LOGOUT =====
        socket.on("force_logout", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                try {
                    JSONObject data = (JSONObject) args[0];
                    String message = data.getString("message");

                    System.out.println("FORCE LOGOUT: " + message);

                    SessionManager.setForceLogout(true);
                    SessionManager.setForceLogoutMessage(message);

                    retryCount = MAX_RETRY;
                    eventsRegistered = false;
                } catch (Exception e) {
                    e.printStackTrace();
                }
            }
        });

        socket.on("reloadShop", new Emitter.Listener() {
            @Override
            public void call(Object... args) {
                WorldState.onReloadShop(args);
            }
        });
    }

    public static boolean isConnected() {
        return socket != null && socket.connected();
    }

    public static void guiSetMap(String oldMap, String newMap, PlayerCharacter nhanVat) {
        // Đường realtime hiện tại là Go (GoRealtimeTransport, chỉ sync player-move);
        // Socket.IO đã bỏ nên không emit setMap nữa. Chuyển map vẫn chạy
        // ở client; guard này tránh NPE/stack trace khi socket == null.
        if (socket == null || !socket.connected()) return;
        try {
            JSONObject data = new JSONObject();
            data.put("oldMap", oldMap);
            data.put("map", newMap);
            data.put("x", nhanVat.getX());
            data.put("y", nhanVat.getY());
            data.put("trangthai", nhanVat.getPlayerCharacterState().name());
            data.put("dir", nhanVat.getFlipX() ? -1 : 1);
            data.put("dau", nhanVat.dauPath);
            data.put("than", nhanVat.thanPath);
            data.put("chan", nhanVat.chanPath);
            data.put("lechDauX", nhanVat.lechDauX);
            data.put("lechDauY", nhanVat.lechDauY);
            data.put("lechThanX", nhanVat.lechThanX);
            data.put("lechThanY", nhanVat.lechThanY);
            data.put("lechChanX", nhanVat.lechChanX);
            data.put("lechChanY", nhanVat.lechChanY);
            data.put("timeChoHienBay", nhanVat.timeChoHienBay);
            data.put("dangMangVanBay", nhanVat.dangMangVanBay);
            data.put("tenVanBay", nhanVat.tenVanBay);
            data.put("rong", nhanVat.rong);
            data.put("cao", nhanVat.cao);
            data.put("avatar", nhanVat.doiavatar());

            socket.emit("setMap", data);
        } catch (Exception e) {
            e.printStackTrace();
        }
    }


    public static void guiPlayerMove(PlayerCharacter nhanVat) throws Exception {
        if (PlayerState.modServer == MOD_SERVER.NESTJS) {
            // Cách cho NestJS + socketIO + json
            JSONObject data = new JSONObject();
            data.put("x", nhanVat.getX());
            data.put("y", nhanVat.getY());
            data.put("trangthai", nhanVat.getPlayerCharacterState().name());
            data.put("dir", nhanVat.getFlipX() ? -1 : 1);
            data.put("dau", nhanVat.dauPath);
            data.put("than", nhanVat.thanPath);
            data.put("chan", nhanVat.chanPath);
            data.put("lechDauX", nhanVat.lechDauX);
            data.put("lechDauY", nhanVat.lechDauY);
            data.put("lechThanX", nhanVat.lechThanX);
            data.put("lechThanY", nhanVat.lechThanY);
            data.put("lechChanX", nhanVat.lechChanX);
            data.put("lechChanY", nhanVat.lechChanY);
            data.put("timeChoHienBay", nhanVat.timeChoHienBay);
            data.put("dangMangVanBay", nhanVat.dangMangVanBay);
            data.put("tenVanBay", nhanVat.tenVanBay);
            data.put("rong", nhanVat.rong);
            data.put("cao", nhanVat.cao);
            data.put("avatar", nhanVat.doiavatar());

            socket.emit("player-move", data);
        }

        if (PlayerState.modServer == MOD_SERVER.GOLANG) {
            // Cách mới: Go + websocket thuần + binary data (chỉ move cần vì đây là hot path và cần mượt)
            GoRealtimeTransport.guiPlayerMove(nhanVat);
        }
    }

    // Gộp 3 loại vào 1 event, field tương ứng enum CosmeticField
    public static final String FIELD_DEO_LUNG = "deoLungDung";
    public static final String FIELD_HUY_HIEU = "huyHieuDung";
    public static final String FIELD_AURA     = "auraDung";

    public static void guiCosmetic(String field, String maItem) throws Exception {
        JSONObject data = new JSONObject();
        data.put("field", field);
        data.put("value", maItem);
        socket.emit("use-cosmetic", data);
    }

    public static void guiCancelCosmetic(String field) throws Exception {
        JSONObject data = new JSONObject();
        data.put("field", field);
        socket.emit("cancel-cosmetic", data);
    }

    public static void guiChat(String tinNhan) throws Exception {
        JSONObject data = new JSONObject();
        data.put("message", tinNhan);

        socket.emit("player-chat", data);
    }

    public static void guiNotification(String tinNhan) throws Exception {
        JSONObject data = new JSONObject();
        data.put("tinNhan", tinNhan);

        socket.emit("send-notification", data);
    }

    public static void guiUocRongThan(String ngocRongUoc) {
        try {
            JSONObject data = new JSONObject();
            data.put("ngocRongUoc", ngocRongUoc);

            socket.emit("uoc-rong-than", data);
        } catch (Exception e) {
            // log, alert
        }
    }

    public static void guiUocXongRongThan() {
        try {
            socket.emit("uoc-xong");
        } catch (Exception e) {
            // log, alert
        }
    }

    public static void guiReqTradeItem(int targetId) throws Exception {
        JSONObject data = new JSONObject();
        data.put("targetId", targetId);

        socket.emit("trade:request", data);
    }

    public static void tradeAccept(int fromUserId) throws Exception {
        JSONObject data = new JSONObject();
        data.put("fromUserId", fromUserId);

        socket.emit("trade:accept", data);
    }

    public static void tradeCancel(int withUserId) throws Exception {
        JSONObject data = new JSONObject();
        data.put("withUserId", withUserId);

        socket.emit("trade:cancel", data);
    }

    public static void tradeOfferAdd(int withUserId, String itemUuid) throws Exception {
        JSONObject data = new JSONObject();
        data.put("withUserId", withUserId);
        data.put("itemUuid", itemUuid);

        socket.emit("trade:offer:add", data);
    }

    public static void tradeOfferRemove(int withUserId, String itemUuid) throws Exception {
        JSONObject data = new JSONObject();
        data.put("withUserId", withUserId);
        data.put("itemUuid", itemUuid);

        socket.emit("trade:offer:remove", data);
    }

    public static void tradeLock(int withUserId) throws Exception {
        KhungGiaoDich.textNutGiaoDich = "Đợi...";
        JSONObject data = new JSONObject();
        data.put("withUserId", withUserId);

        socket.emit("trade:lock", data);
    }

    public static void tradeCheck(int withUserId) throws Exception {
        PlayerData duLieuNguoiChoi = SessionManager.getPlayerData();
        JSONObject data = new JSONObject();
        data.put("withUserId", withUserId);
        data.put("oConTrongBanThan", duLieuNguoiChoi.MAXHANHTRANG - duLieuNguoiChoi.getHanhTrang().size());

        socket.emit("trade:check", data);
    }

    public static void tradeConfirm(int withUserId) throws Exception {
        PlayerData duLieuNguoiChoi = SessionManager.getPlayerData();
        JSONObject data = new JSONObject();
        data.put("withUserId", withUserId);

        socket.emit("trade:confirm", data);
    }

    public static void addItem(int tmpId, Item item, String viTri) throws Exception {
        ItemCanLuu converted = SessionManager.getPlayerData().convertItem(item, viTri);

        Gson gson = new Gson();
        JSONObject itemJson = new JSONObject(gson.toJson(converted)); // ← fix chỗ này

        JSONObject data = new JSONObject();
        data.put("tmpId", tmpId);
        data.put("item", itemJson);

        socket.emit("add-item", data);
    }

    /** Gửi skill theo mã duy nhất (vd {@code "td-2"}). */
    // useSkill/cancelSkill đã bị loại bỏ: Socket.IO đã bị gỡ khỏi game
    // (RealtimeClient.connect chỉ còn gọi GoRealtimeTransport), socket luôn null nên
    // mọi emit đều ném NPE. Skill đánh quái đi qua RealtimeClient.guiSkill
    // (kênh JSON text tới game-service Go).

    private static void syncMyState() {
        try {
            JSONObject data = new JSONObject();

            String deoLung = SessionManager.getGameplayHUD().deoLungDangDung != null
                ? SessionManager.getGameplayHUD().deoLungDangDung.getId() : null;
            data.put(FIELD_DEO_LUNG, deoLung != null ? deoLung : JSONObject.NULL);

            String huyHieu = SessionManager.getGameplayHUD().huyHieuDangDung != null
                ? SessionManager.getGameplayHUD().huyHieuDangDung.getId() : null;
            data.put(FIELD_HUY_HIEU, huyHieu != null ? huyHieu : JSONObject.NULL);

            String aura = SessionManager.getGameplayHUD().auraDangDung != null
                ? SessionManager.getGameplayHUD().auraDangDung.getId() : null;
            data.put(FIELD_AURA, aura != null ? aura : JSONObject.NULL);

            socket.emit("sync-my-state", data);
        } catch (Exception e) {
            e.printStackTrace();
        }
    }
}
