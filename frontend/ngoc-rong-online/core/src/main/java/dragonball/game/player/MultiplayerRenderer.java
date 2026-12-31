package dragonball.game.player;
import dragonball.game.player.MultiplayerRenderer;
import dragonball.game.player.PlayerCharacter;
import dragonball.ui.gameplay.hud.GameplayHUD;
import com.badlogic.gdx.Gdx;
import com.badlogic.gdx.graphics.Texture;
import com.badlogic.gdx.graphics.g2d.SpriteBatch;
import dragonball.session.SessionManager;
import dragonball.realtime.state.PlayerState;
import dragonball.realtime.state.WorldState;

import java.util.List;
import java.util.Map;

public class MultiplayerRenderer {

    public static void render(SpriteBatch batch, float thoiGian, GameplayHUD veHUD) {
        PlayerCharacter nhanVat = veHUD.getPlayerData().nhanVat;
        for (PlayerState ps : WorldState.players.values()) {

            // bỏ qua bản thân
            if (ps.userId == SessionManager.getAuth_id()) continue;

            ps.capNhat(veHUD);
            ps.ve(batch, thoiGian, veHUD);
        }
    }

    public static void checkClick(float x_check, float y_check, GameplayHUD veHUD) {
        PlayerCharacter nhanVat = veHUD.getPlayerData().nhanVat;
        for (PlayerState ps : WorldState.players.values()) {

            // bỏ qua bản thân
            if (ps.userId == SessionManager.getAuth_id()) continue;

            ps.checkClick(x_check, y_check, nhanVat);
        }
    }
}

