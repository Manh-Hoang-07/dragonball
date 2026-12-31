package dragonball.game.npc;
import dragonball.game.npc.renderUInpc;
import dragonball.ui.gameplay.hud.GameplayHUD;

import com.badlogic.gdx.graphics.g2d.SpriteBatch;
import dragonball.session.PlayerData;
import dragonball.game.player.PlayerCharacter;
import dragonball.game.npc.Npc;

public abstract class renderUInpc {
    protected PlayerCharacter nhanVat;
    protected PlayerData duLieuNguoiChoi;
    protected Npc npc;
    protected GameplayHUD veHUD;

    public renderUInpc(Npc npc, GameplayHUD veHUD, PlayerData duLieuNguoiChoi, PlayerCharacter nhanVat) {
        this.nhanVat = nhanVat;
        this.duLieuNguoiChoi = duLieuNguoiChoi;
        this.npc = npc;
        this.veHUD = veHUD;
    }

    public abstract void render(SpriteBatch batch);

    public abstract void capNhat();
}
