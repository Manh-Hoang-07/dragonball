package com.dang.dragonboy.xu_ly_map;

public class Map40 extends MapCoBan {
    private final MapTileJ2me tileMap = new MapTileJ2me(40, "strip5.png");

    public Map40() {
        this.mapId = 40;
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
