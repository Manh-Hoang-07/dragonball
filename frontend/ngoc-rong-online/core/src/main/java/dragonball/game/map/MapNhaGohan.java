package dragonball.game.map;
import dragonball.game.map.MapCoBan;
import dragonball.game.map.HitboxDat;
import dragonball.game.map.MapNhaGohan;
import dragonball.game.npc.dungle.admin_dungle;

import dragonball.game.npc.DuLieuOffsetNpc;
import dragonball.game.npc.LoaiNPC;
import dragonball.game.npc.Npc;
import dragonball.game.npc.NpcTaiAnh;

public class MapNhaGohan extends MapCoBan {
    public MapNhaGohan() {
        this.mapId = 1;
    }

    @Override
    public void taiDuLieuMap() {
        // them dat chinh
        danhSachDat.add(new HitboxDat(0, 0, 1420, 175));
        // them npc
//        themNpc("ong_gohan", LoaiNPC.NGUOI,400,188);
//        themNpc("dau_traidat_1", LoaiNPC.CAYDAU, 600, 192);
//        themNpc("ruong_do", LoaiNPC.RUONGDO, 120, 190);
//        themNpc("dui_ga", LoaiNPC.DUIGA, 1178, 205);
//        themNpc("admin_dungle", LoaiNPC.NGUOI,250,188);
    }

    @Override
    public float getChieuRongMap() {
        return 1420f;
    }
    @Override
    public float getChieuCaoMap() {
        return 760f;
    }
}
