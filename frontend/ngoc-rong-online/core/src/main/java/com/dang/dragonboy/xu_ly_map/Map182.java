package com.dang.dragonboy.xu_ly_map;

public class Map182 extends MapCoBan {
    private final MapTileJ2me tileMap = new MapTileJ2me(182, "strip17.png");

    public Map182() {
        this.mapId = 182;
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
