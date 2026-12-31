package dragonball.game.map;
import dragonball.game.map.MapCoBan;
import dragonball.game.map.HitboxDat;
import dragonball.game.map.MapRungXanh;
import dragonball.game.npc.Npc;

import dragonball.game.npc.LoaiNPC;

public class MapRungXanh extends MapCoBan {
    public MapRungXanh() {
        this.mapId = 1002;
    }

    @Override
    public void taiDuLieuMap() {
        // Hitbox theo duong nang cua anh dat (draw tai 0,-38, w/2).
        danhSachDat.add(new HitboxDat(0, -38, 800, 213)); // yTop=175
        danhSachDat.add(new HitboxDat(800, -38, 250, 261)); // yTop=223
        danhSachDat.add(new HitboxDat(1050, -38, 222, 213)); // yTop=175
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
