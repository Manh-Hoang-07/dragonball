package dragonball.game.npc.thanhle;
import dragonball.game.npc.thanhle.ShopItemTime;
import dragonball.game.npc.Npc;

public class ShopItemTime {
    public final Long startAt;
    public final Long endAt;

    public ShopItemTime(Long startAt, Long endAt) {
        this.startAt = startAt;
        this.endAt = endAt;
    }

    public long thoiGianConLai(long now) {
        if (endAt == null) return -1;
        return Math.max(0, endAt - now);
    }
}
