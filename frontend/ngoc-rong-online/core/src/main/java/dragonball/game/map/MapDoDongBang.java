package dragonball.game.map;
import dragonball.game.map.MapCoBan;
import dragonball.game.map.HitboxDat;
import dragonball.game.map.MapDoDongBang;
import dragonball.game.npc.Npc;

import dragonball.game.npc.LoaiNPC;

public class MapDoDongBang extends MapCoBan {
    public MapDoDongBang() {
        this.mapId = 1010;
    }

    @Override
    public void taiDuLieuMap() {
        // Hitbox theo duong nang cua anh dat (draw tai 0,-38, w/2).
        danhSachDat.add(new HitboxDat(0, -38, 625, 213)); // yTop=175
        danhSachDat.add(new HitboxDat(625, -38, 375, 309)); // yTop=271
        danhSachDat.add(new HitboxDat(1000, -38, 272, 213)); // yTop=175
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
