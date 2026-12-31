package dragonball.api.gamedata;
import dragonball.game.npc.Npc;
import dragonball.game.npc.thanhle.LoaiTien;
import dragonball.api.gamedata.ShopItemServerData;

public class ShopItemServerData {
    public int id;
    public int item_base_id;
    public String ten_item;  // ← dùng để mapping TEN_TO_INFO
    public String ma_item;
    public long gia;
    public String loaiTien;
    public String tab;
    public boolean is_active;
    public Long start_at;  // null = bán ngay (không giới hạn thời gian bắt đầu)
    public Long end_at;    // null = vô thời hạn
}
