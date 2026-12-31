package dragonball.game.map;
import dragonball.game.map.MapCoBan;
import dragonball.game.map.MapTileJ2me;
import dragonball.game.map.Map182;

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
