package dragonball.game.map;
import dragonball.game.map.Map41;
import dragonball.game.map.MapCoBan;
import dragonball.game.map.MapTileJ2me;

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
