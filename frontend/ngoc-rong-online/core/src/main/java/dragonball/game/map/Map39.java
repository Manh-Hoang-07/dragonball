package dragonball.game.map;

public class Map39 extends MapCoBan {
    // The grid defines the walkable profile; the terrain artwork is precomposed from Earth sprites.
    private final MapTileJ2me tileMap = new MapTileJ2me(39, "strip1.png");

    public Map39() {
        this.mapId = 39;
    }

    @Override
    public void taiDuLieuMap() {
        tileMap.tai();
        danhSachDat.add(new HitboxDat(
            MapLangAru.GROUND_LEFT, MapLangAru.GROUND_BOTTOM,
            MapLangAru.GROUND_WIDTH, MapLangAru.GROUND_HEIGHT));
        int soCot = Math.round(tileMap.chieuRong() / MapTileJ2me.KICH_THUOC_O);
        int column = 0;
        while (column < soCot) {
            float surfaceY = tileMap.yMatDatTaiCot(column);
            if (surfaceY <= MapLangAru.GROUND_SURFACE_Y) {
                column++;
                continue;
            }

            int start = column;
            while (column < soCot
                    && tileMap.yMatDatTaiCot(column) == surfaceY) {
                column++;
            }
            danhSachDat.add(new HitboxDat(
                start * MapTileJ2me.KICH_THUOC_O,
                MapLangAru.GROUND_SURFACE_Y,
                (column - start) * MapTileJ2me.KICH_THUOC_O,
                surfaceY - MapLangAru.GROUND_SURFACE_Y));
        }
    }

    @Override
    public float getChieuRongMap() {
        return MapLangAru.MAP_WIDTH;
    }

    @Override
    public float getChieuCaoMap() {
        return MapLangAru.MAP_HEIGHT;
    }

    public MapTileJ2me getTileMap() {
        return tileMap;
    }
}
