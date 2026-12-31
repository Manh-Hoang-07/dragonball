package dragonball.xu_ly_map.npc.danhsachNpc;

import com.badlogic.gdx.graphics.g2d.SpriteBatch;
import dragonball.du_lieu.DuLieuNguoiChoi;
import dragonball.hien_thi.VeHUD;
import dragonball.nhan_vat.NhanVat;
import dragonball.xu_ly_map.npc.Npc;

public abstract class renderUInpc {
    protected NhanVat nhanVat;
    protected DuLieuNguoiChoi duLieuNguoiChoi;
    protected Npc npc;
    protected VeHUD veHUD;

    public renderUInpc(Npc npc, VeHUD veHUD, DuLieuNguoiChoi duLieuNguoiChoi, NhanVat nhanVat) {
        this.nhanVat = nhanVat;
        this.duLieuNguoiChoi = duLieuNguoiChoi;
        this.npc = npc;
        this.veHUD = veHUD;
    }

    public abstract void render(SpriteBatch batch);

    public abstract void capNhat();
}
