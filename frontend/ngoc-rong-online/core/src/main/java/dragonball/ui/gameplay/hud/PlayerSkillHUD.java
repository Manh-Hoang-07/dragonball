package dragonball.ui.gameplay.hud;
import dragonball.ui.gameplay.hud.PlayerSkillHUD;

import com.badlogic.gdx.graphics.Texture;

public class PlayerSkillHUD {
    public Texture icon;

    public PlayerSkillHUD(String path) {
        this.icon = new Texture(path);
        this.icon.setFilter(Texture.TextureFilter.Linear, Texture.TextureFilter.Linear);
    }

    public void dispose() {
        if (icon != null) icon.dispose();
    }
}
