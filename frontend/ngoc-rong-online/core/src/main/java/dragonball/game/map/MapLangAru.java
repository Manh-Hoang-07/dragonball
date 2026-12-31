package dragonball.game.map;
import dragonball.game.map.MapCoBan;
import dragonball.game.map.HitboxDat;
import dragonball.game.map.MapLangAru;
import dragonball.game.npc.Npc;
import dragonball.game.npc.thanhle.admin_thanhle;
import dragonball.game.npc.haidang.admin_haidang;

import dragonball.game.npc.LoaiNPC;

public class MapLangAru extends MapCoBan {
    public MapLangAru() {
        this.mapId = 2;
    }

    @Override
    public void taiDuLieuMap() {
        // Thêm nền đất chính
        danhSachDat.add(new HitboxDat(-70, -38, 2540, 175+38));
        //npc
//        themNpc("admin_thanhle", LoaiNPC.NGUOI,320,188);
//        themNpc("admin_haidang", LoaiNPC.NGUOI,1400,188);
    }
    @Override
    public float getChieuRongMap() {
        return 2400f;
    }
    @Override
    public float getChieuCaoMap() {
        return 1000f;
    }
}
