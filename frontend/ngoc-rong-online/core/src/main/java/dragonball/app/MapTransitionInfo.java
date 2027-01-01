package dragonball.app;
import dragonball.app.MapTransitionInfo;
import dragonball.ui.gameplay.map.CameraManager;
import dragonball.ui.gameplay.hud.GameplayHUD;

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
    /** Toa do spawn trong map sau (waypoint DB). -1 = spawn theo mep. */
    public final int goX, goY;

    public MapTransitionInfo(PlayerData duLieuNguoiChoi, PlayerCharacter nhanVat, String mapTruoc , GameplayHUD hud,CameraManager camManager, MapCoBan mapTr, MapCoBan mapSau) {
        this(duLieuNguoiChoi, nhanVat, mapTruoc, hud, camManager, mapTr, mapSau, -1, -1);
    }

    public MapTransitionInfo(PlayerData duLieuNguoiChoi, PlayerCharacter nhanVat, String mapTruoc , GameplayHUD hud,CameraManager camManager, MapCoBan mapTr, MapCoBan mapSau, int goX, int goY) {
        this.nhanVat = nhanVat;
        this.duLieuNguoiChoi = duLieuNguoiChoi;
        this.mapTruoc = mapTruoc;
        this.hud = hud;
        this.camManager = camManager;
        this.mapTr = mapTr;
        this.mapSau = mapSau;
        this.goX = goX;
        this.goY = goY;
    }
}
