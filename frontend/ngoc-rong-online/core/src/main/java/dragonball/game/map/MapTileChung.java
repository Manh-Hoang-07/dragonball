package dragonball.game.map;
import dragonball.game.map.MapTileJ2me;
import dragonball.game.map.MapTileChung;
import dragonball.game.npc.Npc;

import dragonball.game.map.MapCoBan;

/**
 * Map tile J2ME generically: moi map id co file map<id>.dat + strip dung chung.
 * Dung cho cac map da co du lieu tile (39, 40, 41, 147, 153, 182, 200) nhung
 * chua co screen rieng. MapCoBan.khoiTao() van fetch NPC theo mapId nhu binh thuong.
 */
public class MapTileChung extends MapCoBan {
    private final MapTileJ2me tileMap;

    public MapTileChung(int mapId, String tenStrip) {
        this.mapId = mapId;
        this.tileMap = new MapTileJ2me(mapId, tenStrip);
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
