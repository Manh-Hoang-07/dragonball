package dragonball.he_thong;

import dragonball.du_lieu.DuLieuNguoiChoi;
import dragonball.nhan_vat.NhanVat;
import dragonball.hien_thi.VeHUD;
import dragonball.hien_thi.QuanLyCamera;
import dragonball.xu_ly_map.MapCoBan;

public class ThongTinChuyenMap {
    public final NhanVat nhanVat;
    public final String mapTruoc; // ID của map vừa thoát
    public final VeHUD hud;
    private final DuLieuNguoiChoi duLieuNguoiChoi;
    public final QuanLyCamera camManager;
    public final MapCoBan mapTr, mapSau;
//    public final MapCoBan mapNhaGohan;
//    public final MapCoBan mapLangAru;
//    public final MapCoBan mapDoiHoaCuc;

    public ThongTinChuyenMap(DuLieuNguoiChoi duLieuNguoiChoi, NhanVat nhanVat, String mapTruoc , VeHUD hud,QuanLyCamera camManager, MapCoBan mapTr, MapCoBan mapSau) {
        this.nhanVat = nhanVat;
        this.duLieuNguoiChoi = duLieuNguoiChoi;
        this.mapTruoc = mapTruoc;
        this.hud = hud;
        this.camManager = camManager;
        this.mapTr = mapTr;
        this.mapSau = mapSau;
    }
}
