package dragonball.game.map;
import dragonball.game.map.MapSaMacXayda;
import dragonball.game.map.MapCoBan;
import dragonball.game.map.HitboxDat;
import dragonball.game.npc.Npc;

import dragonball.game.npc.LoaiNPC;

public class MapSaMacXayda extends MapCoBan {
    public MapSaMacXayda() {
        this.mapId = 1009;
    }

    @Override
    public void taiDuLieuMap() {
        // Toa do moc trong anh GenMapGoc duoc thu nho 1/2 khi ve.
        danhSachDat.add(new HitboxDat(0, -38, 312, 165)); // yTop=127
        danhSachDat.add(new HitboxDat(312, -38, 384, 213)); // yTop=175
        danhSachDat.add(new HitboxDat(696, -38, 336, 261)); // yTop=223
        danhSachDat.add(new HitboxDat(1032, -38, 240, 213)); // yTop=175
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
