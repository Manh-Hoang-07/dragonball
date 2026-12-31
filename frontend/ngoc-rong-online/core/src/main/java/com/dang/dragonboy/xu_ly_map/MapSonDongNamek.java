package com.dang.dragonboy.xu_ly_map;

import com.dang.dragonboy.xu_ly_map.npc.LoaiNPC;

public class MapSonDongNamek extends MapCoBan {
    public MapSonDongNamek() {
        this.mapId = 1006;
    }

    @Override
    public void taiDuLieuMap() {
        // Hitbox theo duong nang cua anh dat (draw tai 0,-38, w/2).
        danhSachDat.add(new HitboxDat(0, -38, 700, 213)); // yTop=175
        danhSachDat.add(new HitboxDat(700, -38, 325, 309)); // yTop=271
        danhSachDat.add(new HitboxDat(1025, -38, 247, 213)); // yTop=175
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
