package dragonball.game.map;
import dragonball.game.map.MapDoiHoaCucMoi;
import dragonball.game.map.MapCoBan;
import dragonball.game.map.HitboxDat;
import dragonball.game.npc.Npc;

import dragonball.game.npc.LoaiNPC;

public class MapDoiHoaCucMoi extends MapCoBan {
    public MapDoiHoaCucMoi() {
        this.mapId = 1001;
    }

    @Override
    public void taiDuLieuMap() {
        // Toa do moc trong anh GenMapGoc duoc thu nho 1/2 khi ve.
        danhSachDat.add(new HitboxDat(0, -38, 264, 165)); // yTop=127
        danhSachDat.add(new HitboxDat(264, -38, 336, 213)); // yTop=175
        danhSachDat.add(new HitboxDat(600, -38, 312, 261)); // yTop=223
        danhSachDat.add(new HitboxDat(912, -38, 360, 213)); // yTop=175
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
