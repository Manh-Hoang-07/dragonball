package dragonball.game.map;
import dragonball.game.map.MapCoBan;
import dragonball.game.map.HitboxDat;
import dragonball.game.map.MapLangAru;
import dragonball.game.npc.Npc;
import dragonball.game.npc.thanhle.admin_thanhle;
import dragonball.game.npc.haidang.admin_haidang;

import dragonball.game.npc.LoaiNPC;

public class MapLangAru extends MapCoBan {
    static final float MAP_WIDTH = 2400f;
    static final float MAP_HEIGHT = 1000f;
    static final float GROUND_LEFT = -70f;
    static final float GROUND_BOTTOM = -38f;
    static final float GROUND_WIDTH = 2540f;
    static final float GROUND_HEIGHT = 213f;
    static final float GROUND_SURFACE_Y = 175f;

    public MapLangAru() {
        this.mapId = 2;
    }

    @Override
    public void taiDuLieuMap() {
        // Thêm nền đất chính
        danhSachDat.add(new HitboxDat(
            GROUND_LEFT, GROUND_BOTTOM, GROUND_WIDTH, GROUND_HEIGHT));
        //npc
//        themNpc("admin_thanhle", LoaiNPC.NGUOI,320,188);
//        themNpc("admin_haidang", LoaiNPC.NGUOI,1400,188);
    }
    @Override
    public float getChieuRongMap() {
        return MAP_WIDTH;
    }
    @Override
    public float getChieuCaoMap() {
        return MAP_HEIGHT;
    }
}
