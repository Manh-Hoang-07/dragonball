package dragonball.game.map;
import dragonball.game.map.Map147;
import dragonball.game.map.MapCoBan;
import dragonball.game.map.MapTileJ2me;

public class Map147 extends MapCoBan {
    private final MapTileJ2me tileMap = new MapTileJ2me(147, "strip3.png");

    public Map147() {
        this.mapId = 147;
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
