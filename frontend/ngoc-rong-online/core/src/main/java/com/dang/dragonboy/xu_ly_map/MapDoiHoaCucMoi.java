package com.dang.dragonboy.xu_ly_map;

import com.dang.dragonboy.xu_ly_map.npc.LoaiNPC;

public class MapDoiHoaCucMoi extends MapCoBan {
    public MapDoiHoaCucMoi() {
        this.mapId = 1001;
    }

    @Override
    public void taiDuLieuMap() {
        // Hitbox theo duong nang cua anh dat (draw tai 0,-38, w/2).
        danhSachDat.add(new HitboxDat(0, -38, 600, 213)); // yTop=175
        danhSachDat.add(new HitboxDat(600, -38, 300, 261)); // yTop=223
        danhSachDat.add(new HitboxDat(900, -38, 372, 213)); // yTop=175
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
