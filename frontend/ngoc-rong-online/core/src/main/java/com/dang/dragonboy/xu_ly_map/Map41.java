package com.dang.dragonboy.xu_ly_map;

public class Map41 extends MapCoBan {
    private final MapTileJ2me tileMap = new MapTileJ2me(41, "strip9.png");

    public Map41() {
        this.mapId = 41;
    }

    @Override
    public void taiDuLieuMap() {
        tileMap.tai();
        tileMap.themHitboxDat(this);
    }

    @Override
    public float getChieuRongMap() {
        return tileMap.chieuRong();
    }

    @Override
    public float getChieuCaoMap() {
        return tileMap.chieuCao();
    }

    public MapTileJ2me getTileMap() {
        return tileMap;
    }
}
