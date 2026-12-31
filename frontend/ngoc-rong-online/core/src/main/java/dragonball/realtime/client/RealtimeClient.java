package dragonball.realtime.client;
import dragonball.realtime.client.RealtimeClient;
import dragonball.realtime.client.LegacyRealtimeTransport;
import dragonball.realtime.client.GoRealtimeTransport;

import dragonball.game.item.Item;
import dragonball.game.player.PlayerCharacter;

public final class RealtimeClient {
    private RealtimeClient() {}

    public static final String FIELD_DEO_LUNG = LegacyRealtimeTransport.FIELD_DEO_LUNG;
    public static final String FIELD_HUY_HIEU = LegacyRealtimeTransport.FIELD_HUY_HIEU;
    public static final String FIELD_AURA = LegacyRealtimeTransport.FIELD_AURA;
    public static final int MAX_RETRY = LegacyRealtimeTransport.MAX_RETRY;

    public static void connect(String token) {
        LegacyRealtimeTransport.connect(token);
    }

    public static void disconnect() {
        LegacyRealtimeTransport.disconnect();
    }

    public static boolean isConnected() {
        return LegacyRealtimeTransport.isConnected();
    }

    public static void reset() {
        LegacyRealtimeTransport.reset();
    }

    public static long getPing() {
        return GoRealtimeTransport.getPing();
    }

    public static void guiPlayerMove(PlayerCharacter player) {
        try {
            LegacyRealtimeTransport.guiPlayerMove(player);
        } catch (Exception ignored) {}
    }

    public static void guiSetMap(String fromMap, String toMap, PlayerCharacter player) {
        LegacyRealtimeTransport.guiSetMap(fromMap, toMap, player);
    }

    public static void guiChat(String message) {
        try {
            LegacyRealtimeTransport.guiChat(message);
        } catch (Exception ignored) {}
    }

    public static void guiNotification(String message) {
        try {
            LegacyRealtimeTransport.guiNotification(message);
        } catch (Exception ignored) {}
    }

    public static void guiSkill(int skillId, PlayerCharacter player) {
        GoRealtimeTransport.guiSkill(skillId, player);
    }

    public static void danhMonster(PlayerCharacter player) {
        GoRealtimeTransport.danhMonster(player);
    }

    public static void tradeCheck(int playerId) {
        try {
            LegacyRealtimeTransport.tradeCheck(playerId);
        } catch (Exception ignored) {}
    }

    public static void tradeCancel(int playerId) {
        try {
            LegacyRealtimeTransport.tradeCancel(playerId);
        } catch (Exception ignored) {}
    }

    public static void tradeAccept(int playerId) {
        try {
            LegacyRealtimeTransport.tradeAccept(playerId);
        } catch (Exception ignored) {}
    }

    public static void tradeLock(int playerId) {
        try {
            LegacyRealtimeTransport.tradeLock(playerId);
        } catch (Exception ignored) {}
    }

    public static void tradeConfirm(int playerId) {
        try {
            LegacyRealtimeTransport.tradeConfirm(playerId);
        } catch (Exception ignored) {}
    }

    public static void tradeOfferAdd(int playerId, String itemUuid) {
        try {
            LegacyRealtimeTransport.tradeOfferAdd(playerId, itemUuid);
        } catch (Exception ignored) {}
    }

    public static void tradeOfferRemove(int playerId, String itemUuid) {
        try {
            LegacyRealtimeTransport.tradeOfferRemove(playerId, itemUuid);
        } catch (Exception ignored) {}
    }

    public static void guiReqTradeItem(int playerId) {
        try {
            LegacyRealtimeTransport.guiReqTradeItem(playerId);
        } catch (Exception ignored) {}
    }

    public static void guiCosmetic(String field, String itemId) {
        try {
            LegacyRealtimeTransport.guiCosmetic(field, itemId);
        } catch (Exception e) {
            throw new RuntimeException(e);
        }
    }

    public static void guiCancelCosmetic(String field) {
        try {
            LegacyRealtimeTransport.guiCancelCosmetic(field);
        } catch (Exception e) {
            throw new RuntimeException(e);
        }
    }

    public static void guiUocRongThan(String wish) {
        LegacyRealtimeTransport.guiUocRongThan(wish);
    }

    public static void guiUocXongRongThan() {
        LegacyRealtimeTransport.guiUocXongRongThan();
    }

    public static void addItem(long tmpId, Item item, String slot) {
        try {
            LegacyRealtimeTransport.addItem((int) tmpId, item, slot);
        } catch (Exception e) {
            throw new RuntimeException(e);
        }
    }

    public static boolean isReconnecting() {
        return LegacyRealtimeTransport.isReconnecting;
    }

    public static int getRetryCount() {
        return LegacyRealtimeTransport.retryCount;
    }

    public static boolean isManualDisconnect() {
        return LegacyRealtimeTransport.isManualDisconnect;
    }

    public static boolean isClockReady() {
        return GoRealtimeTransport.clockReady;
    }

    public static long getClockOffset() {
        return GoRealtimeTransport.clockOffset;
    }

    public static long getLastRtt() {
        return GoRealtimeTransport.lastRtt;
    }

    public static long getRttJitter() {
        return GoRealtimeTransport.rttJitter;
    }
}
