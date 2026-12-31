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
        // Toa do moc trong anh GenMapGoc duoc thu nho 1/2 khi ve.
        danhSachDat.add(new HitboxDat(0, -38, 264, 165)); // yTop=127
        danhSachDat.add(new HitboxDat(264, -38, 384, 213)); // yTop=175
        danhSachDat.add(new HitboxDat(648, -38, 360, 309)); // yTop=271
        danhSachDat.add(new HitboxDat(1008, -38, 264, 213)); // yTop=175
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
