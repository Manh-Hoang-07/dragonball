package dragonball.game.map;
import dragonball.game.map.MapCoBan;
import dragonball.game.map.HitboxDat;
import dragonball.game.map.MapRuongLua;
import dragonball.game.npc.Npc;

import dragonball.game.npc.LoaiNPC;

public class MapRuongLua extends MapCoBan {
    public MapRuongLua() {
        this.mapId = 1008;
    }

    @Override
    public void taiDuLieuMap() {
        // Hitbox theo duong nang cua anh dat (draw tai 0,-38, w/2).
        danhSachDat.add(new HitboxDat(0, -38, 575, 213)); // yTop=175
        danhSachDat.add(new HitboxDat(575, -38, 350, 261)); // yTop=223
        danhSachDat.add(new HitboxDat(925, -38, 347, 213)); // yTop=175
        //npc
        //themNpc("admin", LoaiNPC.NGUOI, 100, 200);
    }
    @Override
    public float getChieuRongMap() {
        return 2544f;
    }
    @Override
    public float getChieuCaoMap() {
        return 1000f;
    }
}
