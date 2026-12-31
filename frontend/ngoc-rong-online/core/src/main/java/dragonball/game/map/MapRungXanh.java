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
        // Toa do moc trong anh GenMapGoc duoc thu nho 1/2 khi ve.
        danhSachDat.add(new HitboxDat(0, -38, 336, 165)); // yTop=127
        danhSachDat.add(new HitboxDat(336, -38, 480, 213)); // yTop=175
        danhSachDat.add(new HitboxDat(816, -38, 240, 261)); // yTop=223
        danhSachDat.add(new HitboxDat(1056, -38, 216, 213)); // yTop=175
        //npc
        //themNpc("admin", LoaiNPC.NGUOI, 100, 200);
    }
    @Override
    public float getChieuRongMap() {
        return 1272f;
    }
    @Override
    public float getChieuCaoMap() {
        return 1008f;
    }
}
