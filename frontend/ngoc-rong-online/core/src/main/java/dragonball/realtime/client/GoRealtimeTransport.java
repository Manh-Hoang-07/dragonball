package dragonball.realtime.client;
import dragonball.realtime.client.LegacyRealtimeTransport;
import dragonball.realtime.client.GoRealtimeTransport;
import dragonball.app.Main;
import dragonball.game.monster.HieuUngDanh;
import dragonball.realtime.protocol.GameProto;
import dragonball.game.monster.Monster;
import dragonball.realtime.state.PlayerState;
import dragonball.realtime.state.WorldState;

import dragonball.session.SessionManager;
import dragonball.app.AppConfig;
import dragonball.game.player.PlayerCharacter;
import dragonball.realtime.protocol.GameProto.*;
import dragonball.game.monster.MonsterManager;
import dragonball.game.map.MapIdHelper;
import org.json.JSONObject;
import org.java_websocket.client.WebSocketClient;
import org.java_websocket.handshake.ServerHandshake;

import java.net.URI;
import java.nio.ByteBuffer;

/**
 * Connection tới Go game-service (binary WebSocket).
 *
 * KIẾN TRÚC:
 * - LegacyRealtimeTransport (Socket.IO) là MASTER → connect đầu tiên, handle login/logout/trade/skill/...
 * - GoRealtimeTransport (binary WS) là SLAVE → CHỈ handle player-move (gửi) + playerSync (nhận).
 *
 * LIFECYCLE:
 * - Mất Socket.IO → kill luôn Go (do LegacyRealtimeTransport gọi disconnectGo()).
 * - Mất Go → tự retry, KHÔNG động Socket.IO.
 *
 * PROTOCOL: Protobuf (thay thế custom binary cũ).
 * - Mỗi packet là 1 Envelope serialized.
 * - Envelope.oneof payload xác định loại message (thay cho byte msgType đầu packet cũ).
 * - GameProto.java được generate từ network/proto/game.proto.
 *
 * Khi sửa game.proto, chạy lại từ root LibGDX project:
 *   protoc --java_out=core/src/main/java core/src/main/java/com/dang/dragonboy/network/proto/game.proto
 */
public class GoRealtimeTransport {

    // ---------- State ----------
    private static WebSocketClient client;
    private static volatile boolean handshakeOk = false;
    private static volatile boolean isReconnecting = false;
    private static volatile boolean isManualDisconnect = false;
    private static int retryCount = 0;
    private static final int MAX_RETRY = 5;

    // CONFIG: đổi thành URL Go server thật khi deploy
    private static final String GO_WS_URL = AppConfig.get("ws.go.url");
    // Production: "wss://ws-go.dangpham.id.vn/ws-game"

    // ---------- Clock sync ----------
    public static volatile long clockOffset = 0;
    public static long lastRtt = 40;
    // Độ dao động của RTT giữa các lần ping liên tiếp (jitter)
    // Ví dụ cùng lastRtt ~40ms nhưng:
    //   Mạng ổn: 37, 42, 41, 40, 39   → rttJitter thấp ~2ms
    //   Mạng yếu: 10, 70, 80, 65, 20  → rttJitter cao ~50ms
    //
    // lastRtt dùng để tính clockOffset (đồng bộ đồng hồ client-server).
    // rttJitter dùng để tính render delay (jitter buffer).
    // Hai mục đích khác nhau:
    //   - clockOffset trả lời: "server đang ở thời điểm nào?"
    //   - renderDelay trả lời: "cần trễ bao lâu để buffer luôn có đủ 2 snapshot?"
    // clockOffset không cover được render delay vì dù đồng hồ đồng bộ hoàn hảo,
    // packet vẫn đến không đều (lúc 10ms lúc 70ms) → nếu render delay quá nhỏ
    // thì buffer rỗng → giật, dù clockOffset hoàn toàn chính xác.
    public static long rttJitter = 10;
    private static volatile long pingSentAt = 0;
    private static long lastClockSyncAt = 0;
    public static volatile boolean clockReady = false;
    private static volatile boolean waitingPong = false;

    private static void startClockSync() {
        pingSentAt = System.currentTimeMillis();
        waitingPong = true;
        client.sendPing();
    }

    /**
     * Connect tới Go server. Gọi SAU KHI Socket.IO connect thành công và đã có gameSessionId.
     */
    public static void connect(String token) {
        if (isConnected()) return;
        if (isReconnecting) return;

        try {
            isManualDisconnect = false;
            handshakeOk = false;

            URI uri = new URI(GO_WS_URL);
            client = new WebSocketClient(uri) {
                @Override
                public void onOpen(ServerHandshake handshake) {
                    System.out.println("GO WS CONNECTED, sending handshake...");
                    sendHandshake(token);
                }

                @Override
                public void onMessage(String message) {
                    // Kênh quái: server -> client bằng TEXT JSON
                    // (monster_snapshot / monster_update / monster_combat).
                    handleTextMessage(message);
                }

                @Override
                public void onMessage(ByteBuffer bytes) {
                    handleBinaryMessage(bytes);
                }

                @Override
                public void onClose(int code, String reason, boolean remote) {
                    System.out.println("GO WS CLOSED: code=" + code + " reason=" + reason);
                    handshakeOk = false;
                    if (!isManualDisconnect) {
                        scheduleReconnect();
                    }
                }

                @Override
                public void onWebsocketPong(org.java_websocket.WebSocket conn, org.java_websocket.framing.Framedata f) {
                    if (!waitingPong) return;
                    long rtt = System.currentTimeMillis() - pingSentAt;
                    if (rtt > 0 && rtt < 5000) {
                        if (lastRtt == 40) lastRtt = rtt;        // lần đầu
                        else lastRtt = (lastRtt * 7 + rtt * 3) / 10;  // EMA smooth
                    }

                    //  rttDiff = độ dao động giữa 2 lần ping liên tiếp:
                    //  lần 1: 40ms
                    //  lần 2: 42ms → rttDiff = |42 - 40| = 2ms
                    //  lần 3: 80ms → rttDiff = |80 - 42| = 38ms  ← spike
                    //  lần 4: 45ms → rttDiff = |45 - 80| = 35ms
                    //  rttJitter = EMA của rttDiff, tức là mức dao động trung bình của ping theo thời gian.
                    long rttDiff = Math.abs(rtt - lastRtt);
                    rttJitter = (rttJitter * 7 + rttDiff * 3) / 10; // EMA giống lastRtt
                    waitingPong = false;
                    PlayerState.updateRenderDelay();
                }

                @Override
                public void onError(Exception ex) {
                    System.out.println("GO WS ERROR: " + ex.getMessage());
                }
            };

            client.connect();
        } catch (Exception e) {
            e.printStackTrace();
            scheduleReconnect();
        }
    }

    /**
     * Disconnect chủ động — KHÔNG retry. Gọi khi Socket.IO disconnect (master mất).
     */
    public static void disconnect() {
        isManualDisconnect = true;
        handshakeOk = false;
        retryCount = 0;
        if (client != null) {
            try {
                client.close();
            } catch (Exception ignored) {}
            client = null;
        }
    }

    public static boolean isConnected() {
        return client != null && client.isOpen() && handshakeOk;
    }

    private static void scheduleReconnect() {
        if (isReconnecting || isManualDisconnect) return;
        if (retryCount >= MAX_RETRY) return;
        isReconnecting = true;
        retryCount++;

        final long delay = 5_000L; // 5s, giống Socket.IO retry

        new Thread(new Runnable() {
            @Override
            public void run() {
                try { Thread.sleep(delay); } catch (InterruptedException ignored) {}
                isReconnecting = false;
                if (isManualDisconnect) return;

                // Dev/local: gameSessionId do POST /game/play cấp qua Redis
                // (TTL 2h), Go là đường duy nhất. Không cần Socket.IO master.
                connect(SessionManager.getToken());
            }
        }, "GoRealtimeTransport-Reconnect").start();
    }

    // ====================================================================
    // SEND - Client → Server
    // ====================================================================

    /**
     * Handshake: first packet ngay sau khi WS open.
     *
     * THAY ĐỔI SO VỚI CUSTOM BINARY:
     *   - Cũ: tự build ByteBuffer [0x00][version uint16][userId int32][token string][sessionId string]
     *   - Mới: Envelope.newBuilder().setHandshake(...).build().toByteArray()
     */
    private static void sendHandshake(String token) {
        try {
            int userId = SessionManager.getUserResponse().id.intValue();
            String sessionId = SessionManager.gameSessionId;

            Envelope env = Envelope.newBuilder()
                .setHandshake(Handshake.newBuilder()
                    .setProtocolVersion(1)
                    .setUserId(userId)
                    .setToken(token)
                    .setGameSessionId(sessionId)
                    .build())
                .build();

            client.send(ByteBuffer.wrap(env.toByteArray()));
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    /**
     * Gửi player-move tới Go.
     *
     * Flow: client A move → Go → broadcast tới các client cùng map → các client nhận PlayerSyncBatch.
     *
     * THAY ĐỔI SO VỚI CUSTOM BINARY:
     *   - Cũ: tự tính size, allocate ByteBuffer, writeString thủ công
     *   - Mới: PlayerMove.newBuilder() → proto lo hết serialization
     *   - chanPath → setChanField() vì "chan" là keyword Go trong proto
     */
    public static void guiPlayerMove(PlayerCharacter nhanVat) {
        if (!isConnected()) return;

        try {
            String mapId = SessionManager.getCurrentMap();
            if (mapId == null) return;

            Envelope env = Envelope.newBuilder()
                .setPlayerMove(PlayerMove.newBuilder()
                    .setMapId(mapId)
                    .setX((float) nhanVat.getX())
                    .setY((float) nhanVat.getY())
                    .setTrangthai(trangthaiToInt(nhanVat.getPlayerCharacterState().name()))
                    .setDir(nhanVat.getFlipX() ? -1 : 1)
                    .setDau(nhanVat.dauPath != null ? nhanVat.dauPath : "")
                    .setThan(nhanVat.thanPath != null ? nhanVat.thanPath : "")
                    .setChanField(nhanVat.chanPath != null ? nhanVat.chanPath : "") // ← "chan" → chanField trong proto
                    .setTimeChoHienBay((float) nhanVat.timeChoHienBay)
                    .setLechDauX((float) nhanVat.lechDauX)
                    .setLechDauY((float) nhanVat.lechDauY)
                    .setLechThanX((float) nhanVat.lechThanX)
                    .setLechThanY((float) nhanVat.lechThanY)
                    .setLechChanX((float) nhanVat.lechChanX)
                    .setLechChanY((float) nhanVat.lechChanY)
                    .setDangMangVanBay(nhanVat.dangMangVanBay)
                    .setTenVanBay(nhanVat.tenVanBay != null ? nhanVat.tenVanBay : "")
                    .setRong((float) nhanVat.rong)
                    .setCao((float) nhanVat.cao)
                    .setAvatar(nhanVat.doiavatar() != null ? nhanVat.doiavatar() : "")
                    .build())
                .build();

            client.send(ByteBuffer.wrap(env.toByteArray()));
            // Map đổi thì xin lại snapshot quái của map mới.
            xinSnapshotMonster();
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    // Kênh quái (TEXT JSON, server -> client). Phân loại theo trường "type".
    private static void handleTextMessage(String message) {
        try {
            if (message == null || message.isEmpty()) return;
            JSONObject env = new JSONObject(message);
            String type = env.optString("type", "");
            switch (type) {
                case "monster_snapshot":
                    MonsterManager.onSnapshot(env);
                    break;
                case "monster_update":
                    MonsterManager.onUpdate(env);
                    break;
                case "monster_combat":
                    MonsterManager.onCombat(env);
                    break;
                case "player_hit":
                    MonsterManager.onPlayerHit(env);
                    break;
                case "player_hp_sync":
                    MonsterManager.onPlayerHpSync(env);
                    break;
                default:
                    break;
            }
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    // Xin snapshot quái của map hiện tại. Gọi khi vừa handshake xong hoặc
    // khi đổi map (guiPlayerMove phát hiện mapId khác map đã xin).
    private static volatile String lastSyncMapId = null;

    public static void xinSnapshotMonster() {
        if (!isConnected()) return;
        String tenMap = SessionManager.getCurrentMap();
        if (tenMap == null) return;
        int mapId = MapIdHelper.layMapId(tenMap);
        if (mapId == 0) return;
        if (tenMap.equals(lastSyncMapId)) return;
        lastSyncMapId = tenMap;
        try {
            JSONObject env = new JSONObject();
            env.put("type", "monster_sync");
            env.put("mapId", tenMap);
            client.send(env.toString());
        } catch (Exception ignored) {
        }
    }

    // Đánh quái gần nhất trong tầm. Server tính lại dame và chặn spam.
    public static void danhMonster(PlayerCharacter nhanVat) {
        if (!isConnected() || nhanVat == null) return;
        String tenMap = SessionManager.getCurrentMap();
        if (tenMap == null) return;
        dragonball.game.monster.Monster q =
            dragonball.game.monster.MonsterManager.nearestAlive(
                nhanVat.getX(), nhanVat.getY(), 220f);
        if (q == null) return;
        // Động tác đấm của chính nhân vật + tia nổ ngay khi gửi đòn
        // (không đợi monster_combat): server tính dame rồi mới gửi lại,
        // còn client cần thấy hiệu ứng tức thì. Server vẫn là nguồn
        // chính, floater số dame vẫn đi theo combat.
        try {
            nhanVat.damThuong();
        } catch (Exception ignored) {
        }
        try {
            dragonball.game.monster.HieuUngDanh.hit(q.x, q.y + 20f);
        } catch (Exception ignored) {
        }
        try {
            JSONObject attack = new JSONObject();
            attack.put("monsterId", q.id);
            attack.put("damageRaw", nhanVat.getSucDanhPlayerCharacter());
            attack.put("x", nhanVat.getX());
            attack.put("y", nhanVat.getY());
            attack.put("dir", nhanVat.getFlipX() ? -1 : 1);
            JSONObject env = new JSONObject();
            env.put("type", "monster_attack");
            env.put("mapId", tenMap);
            env.put("attack", attack);
            client.send(env.toString());
        } catch (Exception ignored) {
        }
    }

    // Đánh quái bằng skill (slot 1..9). Server tính lại dame theo hệ số
    // bảng. Skill 5 (Tự phát nổ) là AoE quanh player nên không cần quái
    // trong tầm mới gửi được.
    // Lưu ý: hiệu ứng phải vẽ ngay khi ấn, KHÔNG chờ server hay quái trong
    // tầm — nếu không, ở map không có quái thì skill trông như không làm gì.
    // Slot 1/2 không có quái thì bắn về hướng nhân vật đang quay (flipX).
    public static void guiSkill(int slot, PlayerCharacter nhanVat) {
        if (nhanVat == null || slot < 1 || slot > 9) return;
        String tenMap = SessionManager.getCurrentMap();
        if (tenMap == null) return;
        dragonball.game.monster.Monster q =
            dragonball.game.monster.MonsterManager.nearestAlive(
                nhanVat.getX(), nhanVat.getY(), 400f);
        // Hiệu ứng hình ảnh ngay khi gửi: slot 1 = tia nổ tại quái,
        // slot 2 = đạn Ki bay tới quái, slot 5 = nổ lớn tại player.
        // Server vẫn tính dame, floater số dame đi theo monster_combat.
        try {
            if (slot == 1) {
                if (q != null) {
                    dragonball.game.monster.HieuUngDanh.hit(q.x, q.y + 20f);
                } else {
                    float dir = nhanVat.getFlipX() ? -1f : 1f;
                    dragonball.game.monster.HieuUngDanh.hit(
                        nhanVat.getX() + dir * 60f, nhanVat.getY() + 28f);
                }
            } else if (slot == 2) {
                float tx = q != null ? q.x : nhanVat.getX() + (nhanVat.getFlipX() ? -1f : 1f) * 180f;
                float ty = q != null ? q.y + 20f : nhanVat.getY() + 28f;
                dragonball.game.monster.HieuUngDanh.banDanKi(
                    nhanVat.getX(), nhanVat.getY() + 28f, tx, ty);
            } else if (slot == 5) {
                dragonball.game.monster.HieuUngDanh.noLon(nhanVat.getX(), nhanVat.getY() + 24f);
            }
        } catch (Exception ignored) {
        }
        if (!isConnected()) return;
        if (q == null && slot != 5) return;
        try {
            JSONObject skill = new JSONObject();
            skill.put("monsterId", q == null ? "" : q.id);
            skill.put("slot", slot);
            skill.put("damageRaw", nhanVat.getSucDanhPlayerCharacter());
            skill.put("x", nhanVat.getX());
            skill.put("y", nhanVat.getY());
            skill.put("dir", nhanVat.getFlipX() ? -1 : 1);
            JSONObject env = new JSONObject();
            env.put("type", "monster_skill");
            env.put("mapId", tenMap);
            env.put("skill", skill);
            client.send(env.toString());
        } catch (Exception ignored) {
        }
    }

    // ====================================================================
    // RECEIVE - Server → Client
    // ====================================================================

    /**
     * THAY ĐỔI SO VỚI CUSTOM BINARY:
     *   - Cũ: đọc byte đầu làm msgType, switch(msgType)
     *   - Mới: Envelope.parseFrom(data), switch(env.getPayloadCase())
     */
    private static void handleBinaryMessage(ByteBuffer bytes) {
        try {
            byte[] data = new byte[bytes.remaining()];
            bytes.get(data);
            Envelope env = Envelope.parseFrom(data);

            switch (env.getPayloadCase()) {
                case HANDSHAKE_ACK:
                    System.out.println("GO handshake OK");
                    handshakeOk = true;
                    retryCount = 0;
                    startClockSync();
                    try {
                        PlayerCharacter nv = SessionManager.getPlayerCharacter();
                        if (nv != null && SessionManager.getGameplayHUD() != null) {
                            guiPlayerMove(nv);
                        }
                        xinSnapshotMonster();
                    } catch (Exception ignored) {}
                    break;

                case HANDSHAKE_NACK:
                    int reason = env.getHandshakeNack().getReason().getNumber();
                    System.out.println("GO handshake REJECTED, reason=" + reason);
                    handshakeOk = false;
                    // Reason = 3 (session) → master Socket.IO chắc chắn đã invalid → đừng retry.
                    // Reason khác → có thể retry.
                    if (reason == NackReason.NACK_REASON_SESSION_VALUE) {
                        isManualDisconnect = true;
                    }
                    break;

                case PLAYER_SYNC_BATCH:
                    handlePlayerSyncBatch(env.getPlayerSyncBatch());
                    break;

                default:
                    System.out.println("GO unknown payload case: " + env.getPayloadCase());
                    break;
            }
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    /**
     * THAY ĐỔI SO VỚI CUSTOM BINARY:
     *   - Cũ: nhận ByteBuffer, đọc thủ công từng field (getInt, getFloat, readString...)
     *   - Mới: nhận PlayerSyncBatch đã parse sẵn, gọi getter trực tiếp
     *   - count không cần đọc thủ công — batch.getPlayersCount() tự có
     *   - chan → getChanField()
     *   - trangthai: int → intToTrangthai() thay vì byteToTrangthai()
     */
    private static void handlePlayerSyncBatch(PlayerSyncBatch batch) {
        try {
            for (int i = 0; i < batch.getPlayersCount(); i++) {
                PlayerSync p = batch.getPlayers(i);

                WorldState.onPlayerSyncBinary(
                    p.getUserId(),
                    p.getX(),
                    p.getY(),
                    intToTrangthai(p.getTrangthai()),
                    (byte) p.getDir(),
                    p.getDau(),
                    p.getThan(),
                    p.getChanField(), // ← getChanField() thay vì "chan"
                    p.getTimeChoHienBay(),
                    p.getLechDauX(), p.getLechDauY(),
                    p.getLechThanX(), p.getLechThanY(),
                    p.getLechChanX(), p.getLechChanY(),
                    p.getDangMangVanBay(),
                    p.getTenVanBay(),
                    p.getRong(),
                    p.getCao(),
                    p.getAvatar(),
                    p.getServerTime()
                );

                // Chỉ calibrate clock 1 lần cho cả batch
                if (i == 0) {
                    long now = System.currentTimeMillis();
                    long newOffset = p.getServerTime() + lastRtt / 2 - now;

                    if (!clockReady) {
                        clockOffset = newOffset;
                        lastClockSyncAt = now;
                        clockReady = true;
                        if (client != null && client.isOpen() && !waitingPong) {
                            startClockSync();
                        }
                    } else if (now - lastClockSyncAt > 5_000) {
                        long delta = Math.abs(newOffset - clockOffset);
                        if (delta > 200) {
                            // Hard reset - giống Unity Netcode hardResetThresholdSec=0.2
                            clockOffset = newOffset;
                        } else if (delta > 100) {
                            clockOffset = (long)(clockOffset * 0.2 + newOffset * 0.8); // nhanh hơn
                        } else if (delta > 50) {
                            clockOffset = (long)(clockOffset * 0.4 + newOffset * 0.6); // nhanh hơn
                        } else {
                            clockOffset = (long)(clockOffset * 0.6 + newOffset * 0.4); // ổn định
                        }
                        lastClockSyncAt = now;
                        if (client != null && client.isOpen() && !waitingPong) {
                            startClockSync();
                        }
                    }
                }
            }
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    // Hiển thị ms như game moba/fps
    public static long getPing() {
        return lastRtt;
    }

    // ====================================================================
    // Trangthai enum mapping (khớp Go trangthai.go)
    //
    // THAY ĐỔI SO VỚI CUSTOM BINARY:
    //   - trangthaiToByte(String) → trangthaiToInt(String)  (proto dùng int32, không có uint8)
    //   - byteToTrangthai(byte)   → intToTrangthai(int)
    // ====================================================================

    private static int trangthaiToInt(String name) {
        switch (name) {
            case "DUNG_YEN":   return 0;
            case "DI_CHUYEN":  return 1;
            case "NHAY":       return 2;
            case "ROI":        return 3;
            case "BAY_NGANG":  return 4;
            case "THU":        return 5;
            case "GONG":       return 6;
            default:           return 0;
        }
    }

    private static String intToTrangthai(int v) {
        switch (v) {
            case 0: return "DUNG_YEN";
            case 1: return "DI_CHUYEN";
            case 2: return "NHAY";
            case 3: return "ROI";
            case 4: return "BAY_NGANG";
            case 5: return "THU";
            case 6: return "GONG";
            default: return "DUNG_YEN";
        }
    }
}
