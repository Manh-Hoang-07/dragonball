package dragonball.app;
import dragonball.app.MapTransitionInfo;
import dragonball.game.map.MapNhaGohan;
import dragonball.ui.gameplay.map.CameraManager;
import dragonball.ui.gameplay.hud.GameplayHUD;
import dragonball.game.map.MapLangAru;
import dragonball.game.map.MapDoiHoaCuc;

import dragonball.session.PlayerData;
import dragonball.game.player.PlayerCharacter;
import dragonball.game.map.MapCoBan;

public class MapTransitionInfo {
    public final PlayerCharacter nhanVat;
    public final String mapTruoc; // ID của map vừa thoát
    public final GameplayHUD hud;
    private final PlayerData duLieuNguoiChoi;
    public final CameraManager camManager;
    public final MapCoBan mapTr, mapSau;
//    public final MapCoBan mapNhaGohan;
//    public final MapCoBan mapLangAru;
//    public final MapCoBan mapDoiHoaCuc;

    public MapTransitionInfo(PlayerData duLieuNguoiChoi, PlayerCharacter nhanVat, String mapTruoc , GameplayHUD hud,CameraManager camManager, MapCoBan mapTr, MapCoBan mapSau) {
        this.nhanVat = nhanVat;
        this.duLieuNguoiChoi = duLieuNguoiChoi;
        this.mapTruoc = mapTruoc;
        this.hud = hud;
        this.camManager = camManager;
        this.mapTr = mapTr;
        this.mapSau = mapSau;
    }
}
