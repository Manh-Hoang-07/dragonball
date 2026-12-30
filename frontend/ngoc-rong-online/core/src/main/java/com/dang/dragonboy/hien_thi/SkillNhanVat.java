package com.dang.dragonboy.hien_thi;

import com.badlogic.gdx.graphics.Texture;

public class SkillNhanVat {
    public Texture icon;

    public SkillNhanVat(String path) {
        this.icon = new Texture(path);
        this.icon.setFilter(Texture.TextureFilter.Linear, Texture.TextureFilter.Linear);
    }

    public void dispose() {
        if (icon != null) icon.dispose();
    }
}
