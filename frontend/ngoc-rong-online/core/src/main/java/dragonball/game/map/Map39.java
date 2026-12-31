package dragonball.game.map;
import dragonball.game.map.Map39;
import dragonball.game.map.MapCoBan;
import dragonball.game.map.MapTileJ2me;

public class Map39 extends MapCoBan {
    private final MapTileJ2me tileMap = new MapTileJ2me(39, "strip1.png");

    public Map39() {
        this.mapId = 39;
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
