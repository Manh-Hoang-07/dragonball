package dragonball.game.npc;
import dragonball.game.npc.NpcHUDrender;
import dragonball.game.npc.Npc;
import dragonball.game.npc.renderUInpc;
import dragonball.ui.gameplay.hud.GameplayHUD;

import com.badlogic.gdx.graphics.g2d.SpriteBatch;
import dragonball.session.PlayerData;
import dragonball.game.player.PlayerCharacter;
import dragonball.game.npc.*;
import dragonball.game.npc.dungle.admin_dungle;
import dragonball.game.npc.thanhle.admin_thanhle;
import dragonball.game.npc.haidang.admin_haidang;
import dragonball.game.npc.teacherhieu.thay_hieu;

public class NpcHUDrender {
    public renderUInpc ui_npc;
    public PlayerData duLieuNguoiChoi;
    public GameplayHUD veHUD;
    public PlayerCharacter nhanVat;
    public Npc npc;

    public NpcHUDrender(Npc npc, GameplayHUD veHUD, PlayerData duLieuNguoiChoi, PlayerCharacter nhanVat) {
        this.npc = npc;
        this.nhanVat = nhanVat;
        this.veHUD = veHUD;
        this.duLieuNguoiChoi = duLieuNguoiChoi;
    }

    public void renderHUDnpc(SpriteBatch batch) {
        if (ui_npc == null) {
            switch (npc.getTen()) {
                case "admin_haidang":
                    ui_npc = new admin_haidang(npc, veHUD, duLieuNguoiChoi, nhanVat);
                    break;
                case "admin_thanhle":
                    ui_npc = new admin_thanhle(npc, veHUD, duLieuNguoiChoi, nhanVat);
                    break;
                case "admin_dungle":
                    ui_npc = new admin_dungle(npc, veHUD, duLieuNguoiChoi, nhanVat);
                    break;
                case "thay_hieu":
                    ui_npc = new thay_hieu(npc, veHUD, duLieuNguoiChoi, nhanVat);
                    break;
                default:
                    return;
            }
        }
        ui_npc.render(batch);
        ui_npc.capNhat();
    }
}

