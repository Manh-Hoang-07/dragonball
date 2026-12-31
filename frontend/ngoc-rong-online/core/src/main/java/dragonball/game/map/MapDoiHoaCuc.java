package dragonball.game.map;
import dragonball.game.map.MapCoBan;
import dragonball.game.map.HitboxDat;
import dragonball.game.map.MapDoiHoaCuc;
import dragonball.game.npc.dungle.admin_dungle;
import dragonball.game.npc.teacherhieu.thay_hieu;
import dragonball.game.npc.Npc;

import dragonball.game.npc.LoaiNPC;

public class MapDoiHoaCuc extends MapCoBan {
    public MapDoiHoaCuc() {
        this.mapId = 3;
    }

    @Override
    public void taiDuLieuMap() {
        // Thêm nền đất chính
        danhSachDat.add(new HitboxDat(0, -38-96, 864, 175+38+96));
        danhSachDat.add(new HitboxDat(864, -38-96, 864, 175-48+38+96));
        danhSachDat.add(new HitboxDat(864*2, -38-96, 1248, 175+48+38+96));
        //npc
//        themNpc("admin_dungle", LoaiNPC.NGUOI,250,188);
//        themNpc("thay_hieu", LoaiNPC.NGUOI,864*2+300,188+48);
//        themNpc("admin_huykhoi", LoaiNPC.NGUOI,864*2-150,188-48);
    }
    @Override
    public float getChieuRongMap() {
        return 2976f;
    }
    @Override
    public float getChieuCaoMap() {
        return 1000f;
    }
}
