package com.dang.dragonboy.quai;

import com.badlogic.gdx.graphics.g2d.BitmapFont;
import com.badlogic.gdx.graphics.g2d.SpriteBatch;

public class MonsterRenderer {
    public static void render(SpriteBatch batch, BitmapFont font, float thoiGian) {
        for (Quai q : QuaiManager.monsters.values()) {
            q.ve(batch, font, thoiGian);
        }
    }
}
