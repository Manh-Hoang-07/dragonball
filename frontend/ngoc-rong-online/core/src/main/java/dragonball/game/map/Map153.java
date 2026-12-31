package dragonball.game.map;
import dragonball.game.map.MapCoBan;
import dragonball.game.map.MapTileJ2me;
import dragonball.game.map.Map153;

public class Map153 extends MapCoBan {
    private final MapTileJ2me tileMap = new MapTileJ2me(153, "strip1.png");

    public Map153() {
        this.mapId = 153;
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
