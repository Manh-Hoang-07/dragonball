package dragonball.game.map;
import dragonball.game.map.MapCoBan;
import dragonball.game.map.HitboxDat;
import dragonball.game.map.MapDongCua;
import dragonball.game.npc.Npc;

import dragonball.game.npc.LoaiNPC;

public class MapDongCua extends MapCoBan {
    public MapDongCua() {
        this.mapId = 1003;
    }

    @Override
    public void taiDuLieuMap() {
        // Toa do moc trong anh GenMapGoc duoc thu nho 1/2 khi ve.
        danhSachDat.add(new HitboxDat(0, -38, 216, 165)); // yTop=127
        danhSachDat.add(new HitboxDat(216, -38, 336, 213)); // yTop=175
        danhSachDat.add(new HitboxDat(552, -38, 408, 261)); // yTop=223
        danhSachDat.add(new HitboxDat(960, -38, 312, 213)); // yTop=175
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
