package dragonball.game.monster;
import dragonball.game.map.MapTileChung;
import dragonball.game.monster.Monster;
import dragonball.game.monster.MonsterManager;
import dragonball.game.monster.MonsterRenderer;

import com.badlogic.gdx.graphics.g2d.BitmapFont;
import com.badlogic.gdx.graphics.g2d.SpriteBatch;

public class MonsterRenderer {
    public static void render(SpriteBatch batch, BitmapFont font, float thoiGian) {
        render(batch, font, thoiGian, null);
    }

    public static void render(SpriteBatch batch, BitmapFont font, float thoiGian,
                              MapTileChung groundProfile) {
        for (Monster q : MonsterManager.monsters.values()) {
            q.ve(batch, font, thoiGian, groundProfile);
        }
    }
}
