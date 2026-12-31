package dragonball.game.map;
import dragonball.game.map.Map200;
import dragonball.game.map.MapCoBan;
import dragonball.game.map.MapTileJ2me;

public class Map200 extends MapCoBan {
    private final MapTileJ2me tileMap = new MapTileJ2me(200, "strip29.png");

    public Map200() {
        this.mapId = 200;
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
