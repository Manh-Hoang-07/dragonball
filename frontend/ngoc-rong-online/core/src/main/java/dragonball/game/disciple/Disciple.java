package dragonball.game.disciple;
import dragonball.game.disciple.Disciple;
import dragonball.game.disciple.DiscipleState;
import dragonball.ui.gameplay.hud.GameplayHUD;
import dragonball.game.player.PlayerCharacter;
import dragonball.game.player.flying.VanBayCauHinh;
import dragonball.session.SessionManager;
import dragonball.game.disciple.DiscipleController;
import dragonball.game.disciple.DiscipleConfig;
import dragonball.game.player.DoLechModular;
import dragonball.session.PlayerData;

import com.badlogic.gdx.Gdx;
import com.badlogic.gdx.graphics.Color;
import com.badlogic.gdx.graphics.g2d.BitmapFont;
import com.badlogic.gdx.graphics.g2d.GlyphLayout;
import com.badlogic.gdx.graphics.g2d.SpriteBatch;
import com.badlogic.gdx.graphics.g2d.freetype.FreeTypeFontGenerator;
import com.badlogic.gdx.graphics.glutils.ShapeRenderer;
import com.badlogic.gdx.utils.Align;
import dragonball.game.item.Item;
import com.badlogic.gdx.graphics.Texture;
import dragonball.game.skill.SkillCatalog;
import dragonball.game.skill.SkillDef;
import java.util.*;

import com.badlogic.gdx.math.MathUtils;
import dragonball.game.player.*;
import dragonball.app.PlayerStateSnapshot;

import java.util.LinkedList;

import java.util.List;
import java.util.ArrayList;

import dragonball.game.map.HitboxDat;

public class Disciple {
    private PlayerData duLieuNguoiChoi;
    private PlayerCharacter nhanVat;
    private Texture texAvtDisciple;
    private final float delayRoi = 15f;
    private final float trongLuc = -0.5f;
    private float tocDoDiChuyen = 6f;
    private float gioiHanXMax;
    private float gioiHanYMax;
    private List<HitboxDat> danhSachDat = new ArrayList<>();
    float vx, vy;
    boolean dangDungDat, dangBayNgang, daNhay;
    int demThoiGianBay;
    private GlyphLayout layout;
    private ShapeRenderer shapeRenderer;
    public float x, y;
    public float rong_de_tu, cao_de_tu;
    private final float tiLe = 0.5f;
    private Map<DiscipleState, List<DoLechModular>> lechTheoPlayerCharacterState = new HashMap<>();
    public Map<String,Texture> iconSkill = new HashMap<>();
    private DiscipleState trangThai = DiscipleState.DUNG_YEN;
    private String ten;
    private String[] danhSachHanhTinh = {"traidat","xayda","namek"};
    private String hanhtinh;
    private long sucManh;
    private int theLuc;
    private float HpDisciple,KiDisciple,SucDanhDisciple;
    private int GiapDisciple,ChiMangDisciple;
    private int HpGoc;
    private int KiGoc;
    private float HpHienTai;
    private float KiHienTai;
    private int SucDanhGoc;
    private int GiapGoc;
    private int ChiMangGoc;
    private int SatThuongChiMang;
    private long TiemNangDisciple;
    private int GiamSatThuongDisciple;
    private Texture avtDisciple;
    private String capBac;

    private String idCaiTrang = "mac_dinh";
    private String tenCaiTrang = "mac_dinh";
    private String moTaCaiTrang = "mac_dinh";
    private int[] chisoCaiTrang ;
    private float hanSuDungCaiTrang;
    private String hanhTinhCaiTrang;
    private long sucManhYeuCauCaiTrang;
    private String idAo = "mac_dinh";
    private String tenAo = "mac_dinh";
    private String moTaAo = "mac_dinh";
    private int[] chisoAo ;
    private int soSaoAo;
    private int soCapAo;
    private int soSaoCuongHoaAo;
    private String hanhTinhAo;
    private long sucManhYeuCauAo;
    private String idQuan = "mac_dinh";
    private String tenQuan = "mac_dinh";
    private String moTaQuan = "mac_dinh";
    private int[] chisoQuan ;
    private int soSaoQuan;
    private int soCapQuan;
    private int soSaoCuongHoaQuan;
    private String hanhTinhQuan;
    private long sucManhYeuCauQuan;
    private String idGang = "mac_dinh";
    private String tenGang = "mac_dinh";
    private String moTaGang = "mac_dinh";
    private int[] chisoGang ;
    private int soSaoGang;
    private int soCapGang;
    private int soSaoCuongHoaGang;
    private String hanhTinhGang;
    private long sucManhYeuCauGang;
    private String idGiay = "mac_dinh";
    private String tenGiay = "mac_dinh";
    private String moTaGiay = "mac_dinh";
    private int[] chisoGiay ;
    private int soSaoGiay;
    private int soCapGiay;
    private int soSaoCuongHoaGiay;
    private String hanhTinhGiay;
    private long sucManhYeuCauGiay;
    private String idRada = "mac_dinh";
    private String tenRada = "mac_dinh";
    private String moTaRada = "mac_dinh";
    private int[] chisoRada ;
    private int soSaoRada;
    private int soCapRada;
    private int soSaoCuongHoaRada;
    private String hanhTinhRada;
    private long sucManhYeuCauRada;

    private String trangthai = "Đi theo";

    private int[] capSkill = new int[4];  // Mặc định toàn 0
    // Mã skill theo SkillCatalog (td-1, xd-4...), tên hiển thị lấy từ catalog.
    private String[] maSkill = new String[4];
    private String[] danhSachSkill1 = {"xd-1", "td-1", "nk-1"};
    private String[] danhSachSkill2 = {"td-2", "xd-2", "nk-2"};
    private String[] danhSachSkill3 = {"td-3", "xd-3", "td-4"};
    private String[] danhSachSkill4 = {"xd-4", "xd-9", "nk-5"};

    private boolean flipX;
    private int frame;
    private float lechThanX = 0f, lechThanY = 0f;
    private float lechDauX = 0f, lechDauY = 0f;
    private float lechChanX = 0f, lechChanY = 0f;
    private float timeChay = 0f;

    private BitmapFont fontTenDisciple;
    private int frameVanBay = 0;
    private float timeVanBay = 0f;
    private Texture[] vanBayCauHinh;

    private ArrayList<Item> hanhTrangDangMac = new ArrayList<>(6);
    {
        for (int i = 0; i < 6; i++) {
            hanhTrangDangMac.add(null);
        }
    }
    private boolean dangmacao = false;
    private boolean dangmacquan = false;
    private boolean dangmacgang = false;
    private boolean dangmacgiay = false;
    private boolean dangmacrada = false;
    private boolean setKichHoatNappa = false;

    private String avtdangmac;

    public Texture dau_dung, dau_chay;
    public Texture than_dung, than_nhay, than_roi;
    public Texture[] than_chay;
    public Texture than_bay;
    public Texture chan_dung, chan_nhay, chan_roi;
    public Texture[] chan_chay;
    public Texture chan_bay;
    public Texture chan_gong, than_thu;
    private boolean chuaFixAvtAoQuan = true;

    private GameplayHUD veHUD;

    private String tinNhanDiscipleChat = "";
    private float timeHienChat = 0f;

    private float timeChoHienBay;
    // Dùng cho hành vi di chuyển quanh sư phụ
    private boolean diChuyenXungQuanh = false;
    private float timeDungYen = 0f;
    private float timeChuyenHuong = 0f;
    private boolean diQuaPhai = true; // ban đầu chạy qua phải (theo flip ban đầu)
    boolean dangDoiFlip = false;
    boolean vuaspawn = true;
    float timeCooldownDash = 0f;
    final float DASH_COOLDOWN = 2.0f; // 2 giây cooldown sau mỗi lần dash
    float x_truoc_dash;
    float y_truoc_dash;
    boolean flip_truoc_dash = false;

    float timeBayKoTienLaiGan = 0;
    float khoangCachCu = -1;
    private int soLanBiKet = 0;
    private boolean camDiChuyenXungQuanh = false;

    public boolean chuaSetTenDisciple = true;
    private float timeDoiDauThan = 0f;
    private float timeQuanTamSuPhu = 0f;

    public float timeChoBienKhi = 0;
    public boolean dangBienKhi = false;
    public float timeBienKhi = 0f;
    public final float timeBienKhiMAX = 200f;
    public float timeCoolDownBienKhi = 0f;
    public float sucDanhTangBienKhi = 0f;
    public float hpTangBienKhi = 0f;
    public float timeSauBienKhi = 0;
    public boolean vuaBienKhi = false;
    private float timeDoiFramesTtnl,timeDoiFramesQckk;
    private int frameTtnl = 0, frameBom = 0;
    private float HpHopThe,KiHopThe,SdHopThe,ChiMangSuDung,SatThuongChiMangSuDung,GiamSatThuongSuDung;

    public boolean deTuVeNha = false;

    public Disciple(float x, float y,boolean flipX,boolean diQuaPhai,String ten, String hanhtinh, Texture dau_dung, Texture dau_chay,
                Texture than_dung, Texture than_nhay, Texture than_roi, Texture[] than_chay,
                Texture chan_dung, Texture chan_nhay, Texture chan_roi, Texture[] chan_chay,
                Texture than_bay, Texture chan_bay,Texture chan_gong, Texture than_thu, Map<DiscipleState, List<DoLechModular>> lechTheoPlayerCharacterState,
                Texture ao, Texture quan, Texture gang, Texture giay, Texture rada, Texture iconct,PlayerCharacter nhanVat,PlayerData duLieuNguoiChoi, boolean taoDeLanDau) {
        shapeRenderer = new ShapeRenderer();
        layout = new GlyphLayout();
        this.duLieuNguoiChoi = duLieuNguoiChoi;
        this.ten = ten;
        this.nhanVat = nhanVat;
        this.hanhtinh = hanhtinh;
        this.sucManh = SessionManager.getUserResponse().coDisciple ? SessionManager.getUserResponse().deTu.sucManh : 2000;
        this.theLuc = 50;
        this.HpGoc = 550000;
        this.KiGoc = 550000;
        this.HpDisciple = HpGoc;
        this.KiDisciple = KiGoc;
        this.HpHienTai = HpDisciple*0.9f;
        this.KiHienTai = HpDisciple*0.8f;
        this.SucDanhGoc = 25000;
        this.SucDanhDisciple = SucDanhGoc;
        this.GiapGoc = 200;
        this.GiapDisciple = GiapGoc;
        this.ChiMangGoc = 10;
        this.ChiMangDisciple = ChiMangGoc;
        this.SatThuongChiMang = 150;
        this.TiemNangDisciple = 99999999999L;
        iconSkill.put("xd-1",new Texture("kynang/iconkynang/xayda/skill1_xayda.png"));
        iconSkill.put("td-1",new Texture("kynang/iconkynang/xayda/skill1_xayda.png"));
        iconSkill.put("nk-1",new Texture("kynang/iconkynang/xayda/skill1_xayda.png"));
        iconSkill.put("td-2",new Texture("kynang/iconkynang/xayda/skill2_xayda.png"));
        iconSkill.put("xd-2",new Texture("kynang/iconkynang/xayda/skill2_xayda.png"));
        iconSkill.put("nk-2",new Texture("kynang/iconkynang/xayda/skill2_xayda.png"));
        iconSkill.put("td-3",new Texture("kynang/iconkynang/traidat/skill3_traidat.png"));
        iconSkill.put("xd-3",new Texture("kynang/iconkynang/xayda/skill3_xayda.png"));
        iconSkill.put("td-4",new Texture("kynang/iconkynang/traidat/skill4_traidat.png"));
        iconSkill.put("xd-4",new Texture("kynang/iconkynang/xayda/skill4_xayda.png"));
        iconSkill.put("xd-9",new Texture("kynang/iconkynang/xayda/skill9_xayda.png"));
        iconSkill.put("nk-5",new Texture("kynang/iconkynang/namek/skill5_namek.png"));
        for (int i = 0; i < 4; i++) {
            capSkill[i]=1;
        }
        if (sucManh >= 0 && maSkill[0]==null) {
            maSkill[0] = danhSachSkill1[MathUtils.random(danhSachSkill1.length - 1)];
        }
        if (sucManh >= 150_000_000 && maSkill[1]==null) {
            maSkill[1] = danhSachSkill2[MathUtils.random(danhSachSkill2.length - 1)];
        }
        if (sucManh >= 1_500_000_000 && maSkill[2]==null) {
            maSkill[2] = danhSachSkill3[MathUtils.random(danhSachSkill3.length - 1)];
        }
        if (sucManh >= 20_000_000_000L && maSkill[3]==null) {
            maSkill[3] = danhSachSkill4[MathUtils.random(danhSachSkill4.length - 1)];
        }
        this.avtdangmac = this.hanhtinh+"_base";
        this.dau_dung = dau_dung;
        this.dau_chay = dau_chay;
        this.than_dung = than_dung;
        this.than_nhay = than_nhay;
        this.than_roi = than_roi;
        this.than_chay = than_chay;

        this.chan_dung = chan_dung;
        this.chan_nhay = chan_nhay;
        this.chan_roi = chan_roi;
        this.chan_chay = chan_chay;

        this.than_bay = than_bay;
        this.chan_bay = chan_bay;

        this.chan_gong = chan_gong;
        this.than_thu = than_thu;

        this.rong_de_tu = than_dung.getWidth() * tiLe;
        this.cao_de_tu = chan_dung.getHeight() * tiLe + than_dung.getHeight() * tiLe + dau_dung.getHeight() * 0.15f;
        this.x = x;
        this.y = y;

        this.lechTheoPlayerCharacterState = lechTheoPlayerCharacterState;

        FreeTypeFontGenerator generator2 = new FreeTypeFontGenerator(Gdx.files.internal("font/fontchinh.ttf"));
        FreeTypeFontGenerator.FreeTypeFontParameter param2 = new FreeTypeFontGenerator.FreeTypeFontParameter();
        // Bật lọc Linear thay vì Nearest (mặc định) — chữ FreeType generate ở kích thước cố định
        // rồi bị phóng to theo viewport ảo trên điện thoại (tỉ lệ luôn > 1x), Nearest filter làm chữ
        // vỡ nét/răng cưa khi phóng to, Linear cho chữ mượt hơn nhiều.
        param2.minFilter = com.badlogic.gdx.graphics.Texture.TextureFilter.Linear;
        param2.magFilter = com.badlogic.gdx.graphics.Texture.TextureFilter.Linear;
        param2.characters = FreeTypeFontGenerator.DEFAULT_CHARS +
            "ăậâấốỐđêôơưáàảãạéèẻẽẹíìịóòỏõọúùủũụĂÂĐÊÔƠƯÁÀẢÃẠÉÈẺẼẸÍÌỊÓÒỎÕỌÚÙỦŨỤ ớ ồ ầ ể ộ ứ ỹ ệ ợ ặ ề ở ự ỷ ị ổ ế ờ ử ắ ỉ ẩ , ỡ ẫ Đ";
        param2.size = 19;
        fontTenDisciple = generator2.generateFont(param2);
        generator2.dispose();

        vanBayCauHinh = new Texture[] {
            new Texture("hieuung/hieuunggame/aura_bay/" + "1.png"),
            new Texture("hieuung/hieuunggame/aura_bay/" + "2.png"),
            new Texture("hieuung/hieuunggame/aura_bay/" + "3.png"),
            new Texture("hieuung/hieuunggame/aura_bay/" + "4.png")
        };

        if (taoDeLanDau) {
            setTinNhanDiscipleChat("Xin hãy thu nhận con làm đệ tử", 3f);
        }

        this.flipX = flipX;
        this.diQuaPhai = diQuaPhai;

        tangSucManh(0);
    }

    public Texture getAvtDisciple() {
        if (texAvtDisciple == null) {
            String Avt_lon_hay_sosinh = sucManh >= 1500000 ? "lon" : "sosinh";
            texAvtDisciple = new Texture("nhanvat/detu/" + hanhtinh + "/avt" + Avt_lon_hay_sosinh + ".png");
        }
        return texAvtDisciple;
    }

    public String getAvtDangMac() {
        return avtdangmac;
    }

    public void setAvtDangMac(String avtdangmac) {
        this.avtdangmac = avtdangmac ;
    }

    public String getHanhtinh() {
        return hanhtinh;
    }

    public String getCapBac() {
        if (hanhtinh.equals("xayda")) {
            capBac = "Thần Xayda cấp 10+99.99%";
        } else if (hanhtinh.equals("traidat")) {
            capBac = "Thần Trái Đất cấp 10+99.99%";
        } else {
            capBac = "Thần Namếc cấp 10+99.99%";
        }
        return capBac;
    }

    public ArrayList<Item> getHanhTrangDangMac() {
        return hanhTrangDangMac;
    }

    public void setItemVaoHanhTrangDangMac(Item item, int index) {
        hanhTrangDangMac.set(index,item);
    }

    public void setTrangthai(String trangthai) {
        this.trangthai = trangthai;
    }

    public String getTrangthai() {
        return trangthai;
    }

    // Getter
    public String getTen() { return ten; }
    public long getSucManh() { return sucManh; }
    public int getTheLuc() { return theLuc; }
    public void tangTheLuc(int theLuc) { this.theLuc += theLuc; this.theLuc = Math.min(this.theLuc,100); }
    public float getHpHienTai() { return HpHienTai; }
    public float getHpToiDa() { return HpDisciple; }
    public int getHpGoc() { return HpGoc; }
    public float getKiHienTai() { return KiHienTai; }
    public int getKiGoc() { return KiGoc; }
    public float getKiToiDa() { return KiDisciple; }
    public int getSucDanhGoc() { return SucDanhGoc; }
    public float getSucDanhDisciple() { return SucDanhDisciple; }
    public int getGiapGoc() { return GiapGoc; }
    public int getGiapDisciple() { return GiapDisciple; }
    public int getChiMangGoc() { return ChiMangGoc; }
    public int getChiMangDisciple() { return ChiMangDisciple; }
    public int getSatThuongChiMang() { return SatThuongChiMang; }
    public long getTiemNangDisciple() { return TiemNangDisciple; }
    public int getGiamSatThuongDisciple() { return GiamSatThuongDisciple; }
    public int getCapSkill(int index) {
        if (index >= 0 && index < capSkill.length) {
            return capSkill[index];
        }
        return -1;
    }
    public String getMaSkill(int index) {
        if (index >= 0 && index < maSkill.length) {
            return maSkill[index];
        }
        return null;
    }

    public SkillDef getSkillDef(int index) {
        String ma = getMaSkill(index);
        return ma == null ? null : SkillCatalog.byCode(ma);
    }

    public String getTenSkill(int index) {
        SkillDef def = getSkillDef(index);
        return def == null ? null : def.name;
    }

    public void tangSucManh(long SucManhCongThem){
        this.sucManh += SucManhCongThem;
        if (sucManh >= 0 && maSkill[0]==null) {
            maSkill[0] = danhSachSkill1[MathUtils.random(danhSachSkill1.length - 1)];
        }
        if (sucManh >= 150_000_000 && maSkill[1]==null) {
            maSkill[1] = danhSachSkill2[MathUtils.random(danhSachSkill2.length - 1)];
            if (!this.getTrangthai().equals("Về nhà") && SucManhCongThem!=0) {
                setTinNhanDiscipleChat("Sư phụ ơi con lên cấp rồi", 3f);
            }
        }
        if (sucManh >= 1_500_000_000 && maSkill[2]==null) {
            maSkill[2] = danhSachSkill3[MathUtils.random(danhSachSkill3.length - 1)];
            if (!this.getTrangthai().equals("Về nhà") && SucManhCongThem!=0) {
                setTinNhanDiscipleChat("Sư phụ ơi con lên cấp rồi", 3f);
            }
        }
        if (sucManh >= 20_000_000_000L && maSkill[3]==null) {
            maSkill[3] = danhSachSkill4[MathUtils.random(danhSachSkill4.length - 1)];
            if (!this.getTrangthai().equals("Về nhà") && SucManhCongThem!=0) {
                setTinNhanDiscipleChat("Sư phụ ơi con lên cấp rồi", 3f);
            }
        }
        if (sucManh >= 1_500_000 && chuaFixAvtAoQuan) {
            DiscipleConfig c2 = Doi_avt_ao_quan_Disciple(hanhtinh,hanhtinh+"_base","set_base","set_base");
            fixCaiTrang(c2);
            texAvtDisciple = new Texture("nhanvat/detu/" + hanhtinh + "/avt" + "lon" + ".png");
            if (!this.getTrangthai().equals("Về nhà") && SucManhCongThem!=0) {
                setTinNhanDiscipleChat("Sư phụ ơi con lên cấp rồi", 3f);
            }
            chuaFixAvtAoQuan = false;
        }
    }

    public void tangHpGoc(int HpCongThem,boolean choPhepHienThi){
        int[] chisoCaiTrang = getChisoTuSlot(5);
        int[] chisoAo       = getChisoTuSlot(0);
        int[] chisoQuan     = getChisoTuSlot(1);
        int[] chisoGang     = getChisoTuSlot(2);
        int[] chisoGiay     = getChisoTuSlot(3);
        int[] chisoRada     = getChisoTuSlot(4);
        float tilePhanTramHPctrang = 0;
        float tilePhanTramHPao = 0;
        float tilePhanTramHPquan = 0;
        float tilePhanTramHPgang = 0;
        float tilePhanTramHPgiay = 0;
        float tilePhanTramHPrada = 0;
        float tilePhanTramHPsetkh = 0;

        // Hàm phụ cộng %HP nếu mảng hợp lệ và có phần tử thứ 6
        if (DiscipleController.getDangMacCaiTrang() || DiscipleController.getDangMacAvatar()) {
            tilePhanTramHPctrang += (chisoCaiTrang != null && chisoCaiTrang.length >= 7) ? chisoCaiTrang[6] : 0;
        }
        if (dangmacao) {
            tilePhanTramHPao += chisoAo[6];
        }
        if (dangmacquan) {
            tilePhanTramHPquan += chisoQuan[6];
        }
        if (dangmacgang) {
            tilePhanTramHPgang += chisoGang[6];
        }
        if (dangmacgiay) {
            tilePhanTramHPgiay += chisoGiay[6];
        }
        if (dangmacrada) {
            tilePhanTramHPrada += chisoRada[6];
        }
        if (setKichHoatNappa){
            tilePhanTramHPsetkh += 80;
        }
        // Tính HP cộng thêm thực tế
        int HpCongThemThucTeCt = Math.round(HpCongThem * (1 + tilePhanTramHPctrang/ 100f));
        int HpCongThemThucTeAo = Math.round(HpCongThemThucTeCt* (1 + tilePhanTramHPao/ 100f));
        int HpCongThemThucTeQuan = Math.round(HpCongThemThucTeAo* (1 + tilePhanTramHPquan/ 100f));
        int HpCongThemThucTeGang = Math.round(HpCongThemThucTeQuan* (1 + tilePhanTramHPgang/ 100f));
        int HpCongThemThucTeGiay = Math.round(HpCongThemThucTeGang* (1 + tilePhanTramHPgiay/ 100f));
        int HpCongThemThucTeRada = Math.round(HpCongThemThucTeGiay* (1 + tilePhanTramHPrada/ 100f));
        int HpCongThemThucTeNappa = Math.round(HpCongThemThucTeRada * (1 + tilePhanTramHPsetkh/ 100f));
        // Cộng vào HpGoc (tối đa 550000)
        if (choPhepHienThi){
            this.HpGoc += HpCongThem;
            if (this.HpGoc >= 550000){
                this.HpGoc = 550000;
            }
        }
        // Cộng vào HP tổng
        this.HpDisciple += HpCongThemThucTeNappa;
    }
    public void giamHpGoc(int HpCongThem){
        int[] chisoCaiTrang = getChisoTuSlot(5);
        int[] chisoAo       = getChisoTuSlot(0);
        int[] chisoQuan     = getChisoTuSlot(1);
        int[] chisoGang     = getChisoTuSlot(2);
        int[] chisoGiay     = getChisoTuSlot(3);
        int[] chisoRada     = getChisoTuSlot(4);
        float tilePhanTramHPctrang = 0;
        float tilePhanTramHPao = 0;
        float tilePhanTramHPquan = 0;
        float tilePhanTramHPgang = 0;
        float tilePhanTramHPgiay = 0;
        float tilePhanTramHPrada = 0;
        float tilePhanTramHPsetkh = 0;
        float tilePhanTramHPglt = 0;
        // Hàm phụ cộng %HP nếu mảng hợp lệ và có phần tử thứ 6
        if (DiscipleController.getDangMacCaiTrang() || DiscipleController.getDangMacAvatar()) {
            tilePhanTramHPctrang  += (chisoCaiTrang != null && chisoCaiTrang.length >= 7) ? chisoCaiTrang[6] : 0;
        }
        if (dangmacao) {
            tilePhanTramHPao += chisoAo[6];
        }
        if (dangmacquan) {
            tilePhanTramHPquan += chisoQuan[6];
        }
        if (dangmacgang) {
            tilePhanTramHPgang += chisoGang[6];
        }
        if (dangmacgiay) {
            tilePhanTramHPgiay += chisoGiay[6];
        }
        if (dangmacrada) {
            tilePhanTramHPrada += chisoRada[6];
        }
        if (setKichHoatNappa){
            tilePhanTramHPsetkh += 80;
        }
        // Tính HP cộng thêm thực tế
        int HpCongThemThucTeCt = Math.round(HpCongThem * (1 + tilePhanTramHPctrang/ 100f));
        int HpCongThemThucTeAo = Math.round(HpCongThemThucTeCt* (1 + tilePhanTramHPao/ 100f));
        int HpCongThemThucTeQuan = Math.round(HpCongThemThucTeAo* (1 + tilePhanTramHPquan/ 100f));
        int HpCongThemThucTeGang = Math.round(HpCongThemThucTeQuan* (1 + tilePhanTramHPgang/ 100f));
        int HpCongThemThucTeGiay = Math.round(HpCongThemThucTeGang* (1 + tilePhanTramHPgiay/ 100f));
        int HpCongThemThucTeRada = Math.round(HpCongThemThucTeGiay* (1 + tilePhanTramHPrada/ 100f));
        int HpCongThemThucTeNappa = Math.round(HpCongThemThucTeRada * (1 + tilePhanTramHPsetkh/ 100f));
        // Cộng vào HP tổng
        this.HpDisciple -= HpCongThemThucTeNappa;
    }

    public void tangKiGoc(int KiCongThem, boolean choPhepHienThi) {
        int[] chisoCaiTrang = getChisoTuSlot(5);
        int[] chisoAo       = getChisoTuSlot(0);
        int[] chisoQuan     = getChisoTuSlot(1);
        int[] chisoGang     = getChisoTuSlot(2);
        int[] chisoGiay     = getChisoTuSlot(3);
        int[] chisoRada     = getChisoTuSlot(4);

        float tileCT = 0, tileAo = 0, tileQuan = 0, tileGang = 0, tileGiay = 0, tileRada = 0;

        if (DiscipleController.getDangMacCaiTrang() || DiscipleController.getDangMacAvatar()) {
            tileCT += (chisoCaiTrang != null && chisoCaiTrang.length >= 8) ? chisoCaiTrang[7] : 0;
        }
        if (dangmacao) tileAo += chisoAo[7];
        if (dangmacquan) tileQuan += chisoQuan[7];
        if (dangmacgang) tileGang += chisoGang[7];
        if (dangmacgiay) tileGiay += chisoGiay[7];
        if (dangmacrada) tileRada += chisoRada[7];

        int k1 = Math.round(KiCongThem * (1 + tileCT / 100f));
        int k2 = Math.round(k1 * (1 + tileAo / 100f));
        int k3 = Math.round(k2 * (1 + tileQuan / 100f));
        int k4 = Math.round(k3 * (1 + tileGang / 100f));
        int k5 = Math.round(k4 * (1 + tileGiay / 100f));
        int k6 = Math.round(k5 * (1 + tileRada / 100f));

        if (choPhepHienThi) {
            this.KiGoc += KiCongThem;
            if (this.KiGoc >= 550000) this.KiGoc = 550000;
        }
        this.KiDisciple += k6;
    }
    public void giamKiGoc(int KiCongThem) {
        int[] chisoCaiTrang = getChisoTuSlot(5);
        int[] chisoAo       = getChisoTuSlot(0);
        int[] chisoQuan     = getChisoTuSlot(1);
        int[] chisoGang     = getChisoTuSlot(2);
        int[] chisoGiay     = getChisoTuSlot(3);
        int[] chisoRada     = getChisoTuSlot(4);

        float tileCT = 0, tileAo = 0, tileQuan = 0, tileGang = 0, tileGiay = 0, tileRada = 0;

        if (DiscipleController.getDangMacCaiTrang() || DiscipleController.getDangMacAvatar()) {
            tileCT += (chisoCaiTrang != null && chisoCaiTrang.length >= 8) ? chisoCaiTrang[7] : 0;
        }
        if (dangmacao) tileAo += chisoAo[7];
        if (dangmacquan) tileQuan += chisoQuan[7];
        if (dangmacgang) tileGang += chisoGang[7];
        if (dangmacgiay) tileGiay += chisoGiay[7];
        if (dangmacrada) tileRada += chisoRada[7];

        int k1 = Math.round(KiCongThem * (1 + tileCT / 100f));
        int k2 = Math.round(k1 * (1 + tileAo / 100f));
        int k3 = Math.round(k2 * (1 + tileQuan / 100f));
        int k4 = Math.round(k3 * (1 + tileGang / 100f));
        int k5 = Math.round(k4 * (1 + tileGiay / 100f));
        int k6 = Math.round(k5 * (1 + tileRada / 100f));

        this.KiDisciple -= k6;
    }
    public void tangSucDanhGoc(int SucDanhCongThem, boolean choPhepHienThi) {
        int[] chisoCaiTrang = getChisoTuSlot(5);
        int[] chisoAo       = getChisoTuSlot(0);
        int[] chisoQuan     = getChisoTuSlot(1);
        int[] chisoGang     = getChisoTuSlot(2);
        int[] chisoGiay     = getChisoTuSlot(3);
        int[] chisoRada     = getChisoTuSlot(4);

        float tileCT = 0, tileAo = 0, tileQuan = 0, tileGang = 0, tileGiay = 0, tileRada = 0;

        if (DiscipleController.getDangMacCaiTrang() || DiscipleController.getDangMacAvatar()) {
            tileCT += (chisoCaiTrang != null && chisoCaiTrang.length >= 9) ? chisoCaiTrang[8] : 0;
        }
        if (dangmacao) tileAo += chisoAo[8];
        if (dangmacquan) tileQuan += chisoQuan[8];
        if (dangmacgang) tileGang += chisoGang[8];
        if (dangmacgiay) tileGiay += chisoGiay[8];
        if (dangmacrada) tileRada += chisoRada[8];

        int s1 = Math.round(SucDanhCongThem * (1 + tileCT / 100f));
        int s2 = Math.round(s1 * (1 + tileAo / 100f));
        int s3 = Math.round(s2 * (1 + tileQuan / 100f));
        int s4 = Math.round(s3 * (1 + tileGang / 100f));
        int s5 = Math.round(s4 * (1 + tileGiay / 100f));
        int s6 = Math.round(s5 * (1 + tileRada / 100f));

        if (choPhepHienThi) {
            this.SucDanhGoc += SucDanhCongThem;
            if (this.SucDanhGoc >= 25000) this.SucDanhGoc = 25000;
        }
        this.SucDanhDisciple += s6;
    }
    public void giamSucDanhGoc(int SucDanhCongThem) {
        int[] chisoCaiTrang = getChisoTuSlot(5);
        int[] chisoAo       = getChisoTuSlot(0);
        int[] chisoQuan     = getChisoTuSlot(1);
        int[] chisoGang     = getChisoTuSlot(2);
        int[] chisoGiay     = getChisoTuSlot(3);
        int[] chisoRada     = getChisoTuSlot(4);

        float tileCT = 0, tileAo = 0, tileQuan = 0, tileGang = 0, tileGiay = 0, tileRada = 0;

        if (DiscipleController.getDangMacCaiTrang() || DiscipleController.getDangMacAvatar()) {
            tileCT += (chisoCaiTrang != null && chisoCaiTrang.length >= 9) ? chisoCaiTrang[8] : 0;
        }
        if (dangmacao) tileAo += chisoAo[8];
        if (dangmacquan) tileQuan += chisoQuan[8];
        if (dangmacgang) tileGang += chisoGang[8];
        if (dangmacgiay) tileGiay += chisoGiay[8];
        if (dangmacrada) tileRada += chisoRada[8];

        int s1 = Math.round(SucDanhCongThem * (1 + tileCT / 100f));
        int s2 = Math.round(s1 * (1 + tileAo / 100f));
        int s3 = Math.round(s2 * (1 + tileQuan / 100f));
        int s4 = Math.round(s3 * (1 + tileGang / 100f));
        int s5 = Math.round(s4 * (1 + tileGiay / 100f));
        int s6 = Math.round(s5 * (1 + tileRada / 100f));

        this.SucDanhDisciple -= s6;
    }
    public void tangGiapGoc(int GiapCongThem){
        this.GiapGoc += GiapCongThem;
        this.GiapDisciple += GiapCongThem;
    }
    public void tangChiMangGoc(int ChiMangThem){
        this.ChiMangGoc += ChiMangThem;
        this.ChiMangDisciple += ChiMangThem;
    }

    public void tangHp(int HpCongThem){
        this.HpDisciple += HpCongThem;
    }
    public void tangHpPt(int HpCongThem){ this.HpDisciple *= (1f+HpCongThem/100f); }
    public void tangHpHienTai(int HpCongThem){
        this.HpHienTai += HpCongThem;
        this.HpHienTai = Math.min(HpHienTai,HpHopThe);
    }
    public void tangHpPtHienTai(int HpCongThem){
        this.HpHienTai *= (1f+HpCongThem/100f);
        this.HpHienTai = Math.min(HpHienTai,HpHopThe);
    }
    public void tangKi(int KiCongThem){
        this.KiDisciple += KiCongThem;
    }
    public void tangKiPt(int KiCongThem){ this.KiDisciple *= (1f+KiCongThem/100f); }
    public void tangKiHienTai(int KiCongThem){
        this.KiHienTai += KiCongThem;
        this.KiHienTai = Math.min(KiHienTai,KiHopThe);
    }
    public void tangKiPtHienTai(int KiCongThem){
        this.KiHienTai *= (1f+KiCongThem/100f);
        this.KiHienTai = Math.min(KiHienTai,KiHopThe);
    }
    public void tangSucDanh(int SucDanhCongThem){
        this.SucDanhDisciple += SucDanhCongThem;
    }
    public void tangSucDanhPt(int SucDanhCongThem){
        this.SucDanhDisciple *= (1f+SucDanhCongThem/100f);
    }
    public void tangGiap(int GiapCongThem){
        this.GiapDisciple += GiapCongThem;
    }
    public void tangChiMang(int ChiMangThem){
        this.ChiMangDisciple += ChiMangThem;
    }

    public void tangSatThuongChiMang(int SatThuongChiMangThem){this.SatThuongChiMang += SatThuongChiMangThem;}
    public void tangTiemNang(int TiemNangCongThem){
        this.TiemNangDisciple += TiemNangCongThem;
    }
    public void tangGiamSatThuongDisciple(int PtGiamSatThuong) {
        this.GiamSatThuongDisciple += PtGiamSatThuong;
        this.GiamSatThuongDisciple = Math.min(this.GiamSatThuongDisciple,85);
    }

    public void tangCapSkill(int i) {
        if (i >= 0 && i < 4 && (capSkill[i] < 7 || capSkill[i] < 8 && "xd-4".equals(maSkill[i]))) {
            capSkill[i]++;
        }
    }

    public void setCapSkillDisciple(int indexSkill, int cap) {
        if (indexSkill >= 0 && indexSkill < 4 && cap < 7) {
            capSkill[indexSkill] = cap;
        }
    }

    public void giamHp(int Hp){
        this.HpDisciple -= Hp;
    }
    public void giamHpPt(int Hp){
        this.HpDisciple /= (1f+Hp/100f);
    }
    public void giamKi(int Ki){
        this.KiDisciple -= Ki;
    }
    public void giamKiPt(int Ki){
        this.KiDisciple /= (1f+Ki/100f);
    }
    public void giamSucDanh(int SucDanh){
        this.SucDanhDisciple -= SucDanh;
    }
    public void giamSucDanhPt(int SucDanh){
        this.SucDanhDisciple /= (1f+SucDanh/100f);
    }
    public void giamGiap(int Giap){
        this.GiapDisciple -= Giap;
    }
    public void giamChiMang(int ChiMang){
        this.ChiMangDisciple -= ChiMang;
    }
    public void giamSatThuongChiMang(int STChiMang){
        this.SatThuongChiMang -= STChiMang;
    }
    public void giamTiemNang(long TiemNang){
        this.TiemNangDisciple -= TiemNang;
    }
    public void giamGiamSatThuongDisciple(int PtGiamSatThuong) {
        this.GiamSatThuongDisciple -= PtGiamSatThuong;
        this.GiamSatThuongDisciple = Math.min(this.GiamSatThuongDisciple,85);
    }

    // setter, getter hop the
    public void setHpHopThe(float Hp) {
        this.HpHopThe = Hp;
    }

    public float getHpHopThe() {
        return HpHopThe;
    }

    public void setKiHopThe(float Ki) {
        this.KiHopThe = Ki;
    }

    public float getKiHopThe() {
        return KiHopThe;
    }

    public void setSdHopThe(float Sd) {
        this.SdHopThe = Sd;
    }

    public float getSdHopThe() {
        return SdHopThe;
    }

    public void setHpHienTai(float Hp) {
        this.HpHienTai = Hp;
    }

    public void setKiHienTai(float Ki) {
        this.KiHienTai = Ki;
    }

    public void setChiMangSuDung(int chimang) {
        this.ChiMangSuDung = chimang;
    }

    public void setSatThuongChiMangSuDung(int satThuongChiMang) {
        this.SatThuongChiMangSuDung = satThuongChiMang;
    }

    public void setGiamSatThuongSuDung(int giamSatThuongSuDung) {
        this.GiamSatThuongSuDung = giamSatThuongSuDung;
    }

    public float getChiMangSuDung() {
        return ChiMangSuDung;
    }

    public float getSatThuongChiMangSuDung() {
        return SatThuongChiMangSuDung;
    }

    public float getGiamSatThuongSuDung() {
        return GiamSatThuongSuDung;
    }

    public void dangMacAo(boolean dangmacAo){
        if (dangmacAo){
            dangmacao = true;
        } else {
            dangmacao = false;
        }
    }
    public void dangMacQuan(boolean dangmacQuan){
        if (dangmacQuan){
            dangmacquan = true;
        } else {
            dangmacquan = false;
        }
    }
    public void dangMacGang(boolean dangmacGang){
        if (dangmacGang){
            dangmacgang = true;
        } else {
            dangmacgang = false;
        }
    }
    public void dangMacGiay(boolean dangmacGiay){
        if (dangmacGiay){
            dangmacgiay = true;
        } else {
            dangmacgiay = false;
        }
    }
    public void dangMacRada(boolean dangmacRada){
        if (dangmacRada){
            dangmacrada = true;
        } else {
            dangmacrada = false;
        }
    }

    public void setNappa(boolean duDieuKien){
        if (duDieuKien){
            setKichHoatNappa = true;
        } else {
            setKichHoatNappa = false;
        }
    }

    private int[] getChisoTuSlot(int slot) {
        Item item = hanhTrangDangMac.get(slot);
        return item != null ? item.getChiso() : null;
    }

    public void fixCaiTrang (DiscipleConfig c){

        this.dau_dung = c.dau_dung_de_tu;
        this.dau_chay = c.dau_chay_de_tu;
        this.than_dung = c.than_dung_de_tu;
        this.than_nhay = c.than_nhay_de_tu;
        this.than_roi = c.than_roi_de_tu;
        this.than_chay = c.than_chay_de_tu;

        this.chan_dung = c.chan_dung_de_tu;
        this.chan_nhay = c.chan_nhay_de_tu;
        this.chan_roi = c.chan_roi_de_tu;
        this.chan_chay = c.chan_chay_de_tu;

        this.than_bay = c.than_bay_de_tu;
        this.chan_bay = c.chan_bay_de_tu;

        this.chan_gong = c.chan_gong_de_tu;
        this.than_thu = c.than_thu_de_tu;

        this.rong_de_tu = than_dung.getWidth() * tiLe;
        this.cao_de_tu = chan_dung.getHeight() * tiLe + than_dung.getHeight() * tiLe + dau_dung.getHeight() * 0.15f;

        this.lechTheoPlayerCharacterState = c.lechMapDisciple;
    }
    private DiscipleConfig Doi_avt_ao_quan_Disciple(String HanhTinh, String TenAvatar , String ao, String quan){
        return DiscipleController.xuly_id("avatar_"+HanhTinh+"+"+TenAvatar+"+"+ao+"+"+quan);
    }

    public void capNhatAI(float delta, LinkedList<PlayerStateSnapshot> lichSu, float delayGiay) {
        if (timeChoBienKhi > 0) {
            timeChoBienKhi -= delta;
            if (timeChoBienKhi <= 0) {
                timeChoBienKhi = 0;
                setTinNhanDiscipleChat("Biến Hình!",2f);
                dangBienKhi = true;
                vuaBienKhi = true;
                timeBienKhi = timeBienKhiMAX;
                timeCoolDownBienKhi = (500-20*this.getCapSkill(3));
                sucDanhTangBienKhi = 30+10*this.getCapSkill(3);
                hpTangBienKhi = 30+10*this.getCapSkill(3);
                DiscipleConfig c2 = veHUD.DoicaitrangDisciple("khi_"+this.getCapSkill(3));
                this.fixCaiTrang(c2);
            }
        }
        if (timeBienKhi > 0) {
            timeBienKhi -= delta;
            if (timeBienKhi <= 0) {
                huyBienKhi();
            }
        }

        if (timeCoolDownBienKhi>0) {
            timeCoolDownBienKhi -= delta;
            if (timeCoolDownBienKhi <= 0) {
                timeCoolDownBienKhi = 0;
            }
        }

        if (timeSauBienKhi>0) {
            timeSauBienKhi -= delta;
            if (timeSauBienKhi <= 0) {
                timeSauBienKhi = 0;
            }
        }

        timeCooldownDash -= delta;
        if (timeChoBienKhi > 0) {
            if (timeChoBienKhi > 0.3f) {
                trangThai = DiscipleState.THU;
            } else {
                trangThai = DiscipleState.GONG;
            }
            return;
        }
        if (timeBienKhi > timeBienKhiMAX - 0.3f) {
            trangThai = DiscipleState.GONG;
            return;
        }
        if (timeBienKhi < 0.15f && timeBienKhi > 0) {
            trangThai = DiscipleState.THU;
            return;
        }
        if (dangBienKhi) {
            tocDoDiChuyen = 6.5f;
        } else {
            tocDoDiChuyen = 6f;
        }
        if (timeSauBienKhi < 0.6f && timeSauBienKhi > 0) {
            if (timeSauBienKhi > 0.35f) {
                trangThai = DiscipleState.THU;
            } else {
                trangThai = DiscipleState.GONG;
            }
            return;
        }

        // Tính frame delay tương ứng
        int frameDelay = (int)(delayGiay / Gdx.graphics.getDeltaTime());

        if (lichSu.size() <= frameDelay) return; // Chưa đủ dữ liệu, skip
        // Lấy trạng thái sư phụ ở thời điểm "delay" trước
        PlayerStateSnapshot trangThaiDelay = lichSu.get(frameDelay);

        float xSuPhu = trangThaiDelay.x;
        float ySuPhu = trangThaiDelay.y;
        float dx = xSuPhu+nhanVat.getRong()/2f - (this.x + rong_de_tu/2f);
        float dy = ySuPhu - this.y;
        float khoangCach = (float) Math.sqrt(dx*dx+dy*dy);
        boolean phimTraiDangGiu = dx < -60-rong_de_tu/2f || (khoangCach > 100+rong_de_tu/2f && dx < -5);
        boolean phimPhaiDangGiu = dx > 60+rong_de_tu/2f || (khoangCach > 100+rong_de_tu/2f && dx > 5);
        if (vuaspawn) {
            if (!phimPhaiDangGiu && !phimTraiDangGiu) {
                if (dx<0) {
                    phimTraiDangGiu = true;
                    phimPhaiDangGiu = false;
                } else {
                    phimPhaiDangGiu = true;
                    phimTraiDangGiu = false;
                }
                vuaspawn = false;
            }
        }
        boolean phimNhayDangGiu = dy > 10f && khoangCach > 30f;

        // Xử lý bay ngang nếu cần
        boolean giuPhimNgang = phimTraiDangGiu || phimPhaiDangGiu;
        // Tắt chạy vòng nếu đang làm hành vi chủ động khác
        if (giuPhimNgang || phimNhayDangGiu || Math.abs(dx) > 80+rong_de_tu/2f) {
            diChuyenXungQuanh = false;
            timeDungYen = 0;
            timeChuyenHuong = 0;
        }
        if (dangDungDat && giuPhimNgang && phimNhayDangGiu) {
            vy = 5f;
            dangDungDat = false;
            daNhay = true;
            dangBayNgang = true;
            demThoiGianBay = 0;
        }

        if (dangDungDat && !giuPhimNgang && phimNhayDangGiu && !daNhay  && Math.abs(dy) > 92f) {
            vy = 10f;
            dangDungDat = false;
            daNhay = true;
        }

        if (!dangDungDat) {
            if (!dangBayNgang && giuPhimNgang && phimNhayDangGiu && Math.abs(dy) > 20f) {
                // Cho phép bay lại giữa không trung nếu sư phụ đang bay
                dangBayNgang = true;
                vy = Math.signum(dy) * 4f; // đẩy nhẹ lên hoặc xuống
                demThoiGianBay = 0;
            }
            if (dangBayNgang) {
                if (Math.abs(x - khoangCachCu) < 5f) {
                    timeBayKoTienLaiGan += delta;
                } else {
                    timeBayKoTienLaiGan = 0;
                }
                trangThai = DiscipleState.BAY_NGANG;
                timeChoHienBay += delta;
                // Di chuyển ngang
                if (phimTraiDangGiu) vx = -tocDoDiChuyen;
                else if (phimPhaiDangGiu) vx = tocDoDiChuyen;
                else if (!diChuyenXungQuanh) vx = 0;

                // Bay lên hoặc xuống để tiệm cận sư phụ
                if (Math.abs(dy) > 10) {
                    vy = Math.signum(dy) * 6f;  // 3.5f là tốc độ bay lên/xuống
                    demThoiGianBay = 0;
                } else {
                    vy = 0;
                    if (!giuPhimNgang && !nhanVat.phimTraiDangGiu && !nhanVat.phimPhaiDangGiu && !nhanVat.phimNhayDangGiu) {
                        demThoiGianBay++;
                    } else {
                        demThoiGianBay = 0; // reset nếu tiếp tục bay
                    }

                    if (demThoiGianBay > delayRoi) {
                        dangBayNgang = false;
                    }
                }
            } else {
                // Chưa bay ngang → bị rơi tự do
                vy += trongLuc;
                timeBayKoTienLaiGan = 0;
                if (!diChuyenXungQuanh) {
                    if (phimTraiDangGiu) vx = -tocDoDiChuyen;
                    else if (phimPhaiDangGiu) vx = tocDoDiChuyen;
                    else vx = 0;
                }
            }
        } else {
            daNhay = false;
            dangBayNgang = false;
            demThoiGianBay = 0;
            timeBayKoTienLaiGan = 0;
            if (!diChuyenXungQuanh) {
                if (phimTraiDangGiu) vx = -tocDoDiChuyen;
                else if (phimPhaiDangGiu) vx = tocDoDiChuyen;
                else vx = 0;
            }
        }
        khoangCachCu = x;
        // Xử lý va chạm từng bước nhỏ
        int steps = 10;
        float dxStep = vx / steps;
        float dyStep = vy / steps;
        dangDungDat = false;
        for (int i = 0; i < steps; i++) {
            x += dxStep;
            for (HitboxDat dat : danhSachDat) {
                if (dat.vaChamBenTrai(x, y, rong_de_tu, cao_de_tu)) {
                    x = dat.x - rong_de_tu;
                    break;
                } else if (dat.vaChamBenPhai(x, y, rong_de_tu, cao_de_tu)) {
                    x = dat.x + dat.width;
                    break;
                }
            }

            y += dyStep;

            for (HitboxDat dat : danhSachDat) {
                if (dat.vaChamTuTren(x, y, rong_de_tu, cao_de_tu, vy)) {
                    y = dat.y + dat.height;
                    vy = 0;
                    dangDungDat = true;
                    daNhay = false;
                    break;
                } else if (dat.vaChamTuDuoi(x, y, rong_de_tu, cao_de_tu, vy)) {
                    y = dat.y - cao_de_tu;
                    vy = 0;
                    break;
                }
            }
        }

        // Cập nhật trạng thái
        if (dangBayNgang) {
            trangThai = DiscipleState.BAY_NGANG;
        } else if (!dangDungDat) {
            if (vy > 0) trangThai = DiscipleState.NHAY;
            else {
                trangThai = DiscipleState.ROI;
            }
            timeChoHienBay = 0;
        }  else {
            if (vx != 0 || diChuyenXungQuanh) {
                trangThai = DiscipleState.DI_CHUYEN;
            } else {
                trangThai = DiscipleState.DUNG_YEN;
            }
            timeChoHienBay = 0;
        }
        if (!diChuyenXungQuanh) {
            if (vx > 0) {
                flipX = false;
            } else if (vx < 0) {
                flipX = true;
            }
        }
        if (trangThai == DiscipleState.BAY_NGANG) {
//            float tocDoHienTai = (float)Math.sqrt(vx * vx + vy * vy); // tốc độ tổng
//            float tocDoVay = Math.max(0.06f, 0.2f - tocDoHienTai * 0.02f);

            timeVanBay += delta;
            if (timeVanBay > 0.04f) {
                frameVanBay = (frameVanBay + 1) % vanBayCauHinh.length;
                timeVanBay = 0;
            }
        }
        // Giới hạn map
        x = Math.max(0, Math.min(x, gioiHanXMax-rong_de_tu));
        y = Math.max(0, Math.min(y, gioiHanYMax-cao_de_tu));

        if (timeHienChat > 0) {
            timeHienChat -= delta;
            if (timeHienChat <= 0) {
                tinNhanDiscipleChat = "";
                if (deTuVeNha) {
                    deTuVeNha = false;
                    // hết chat thì mới bắt đầu hiệu ứng biến mất
                    this.veHUD.listHieuUngBienMat.them(this.x, this.y, this.rong_de_tu, this.cao_de_tu, 0);
                }
            }
        }

        // === 3.1 Theo dõi thời gian đứng yên ===
        if (!diChuyenXungQuanh && dangDungDat && vx == 0 && vy == 0 && !dangBayNgang) {
            timeDungYen += delta;
        } else if (!diChuyenXungQuanh) {
            timeDungYen = 0f;
            timeChuyenHuong = 0f;
        }
        // === 3.2 Kích hoạt AI chạy quanh sư phụ nếu đứng yên quá lâu ===
        if (camDiChuyenXungQuanh) {
            if (nhanVat.phimTraiDangGiu || nhanVat.phimPhaiDangGiu || nhanVat.phimNhayDangGiu) {
                camDiChuyenXungQuanh = false;
            }
        }
        if (timeDungYen > 3f && !diChuyenXungQuanh && !camDiChuyenXungQuanh) {
            diChuyenXungQuanh = true;
            if (!this.getTrangthai().equals("Về nhà")) {
                String[] text = {
                    "Sư phụ con sẽ bảo vệ người",
                    "Con sẽ không để ai làm hại sư phụ",
                    "Đi tuần quanh đây một chút...",
                    "Hình như có nguy hiểm gần đây..."
                };
                setTinNhanDiscipleChat(text[MathUtils.random(text.length-1)], 2f);
            }
            diQuaPhai = (this.x+rong_de_tu/2f < xSuPhu+nhanVat.getRong()/2f); // đúng hướng vị trí hiện tại
            timeChuyenHuong = 0f;
        }

        if (diChuyenXungQuanh) {

            // 1. Tính target và hướng
            float targetX = xSuPhu + nhanVat.getRong() / 2f
                + (diQuaPhai
                ? 55f + rong_de_tu / 2f
                : -55f - rong_de_tu / 2f);

            float currentX = this.x + rong_de_tu / 2f;
            float huongDi = Math.signum(targetX - currentX);

            // 2. Nếu đang đợi đổi hướng (flip)
            if (dangDoiFlip) {
                vx = 0;
                timeChuyenHuong += delta;
                this.trangThai = DiscipleState.DUNG_YEN;

                if (timeChuyenHuong > 2f) {
                    diQuaPhai = currentX < xSuPhu + nhanVat.getRong() / 2f;
                    dangDoiFlip = false;
                    timeChuyenHuong = 0;
                    this.trangThai = DiscipleState.DI_CHUYEN;
                }
                return;
            }

            // 3. Nếu đã tới điểm tuần tra
            if (Math.abs(targetX - currentX) <= 8f) {
                dangDoiFlip = true;
                vx = 0;
                timeChuyenHuong = 0;
                return;
            }

            // 4. Check vật cản phía trước
            float xKiemTra = x + (huongDi > 0 ? rong_de_tu + 4 : -4);
            float yKiemTra = y - 1;

            boolean coDatPhiaTruoc = false;
            boolean biChanPhiaTruoc = false;

            for (HitboxDat dat : danhSachDat) {
                if (dat.vaChamTuTren(xKiemTra, yKiemTra, 1, 1, 0)) {
                    coDatPhiaTruoc = true;
                }
                if (huongDi > 0 && dat.vaChamBenPhai(x, y, rong_de_tu, cao_de_tu)) {
                    biChanPhiaTruoc = true;
                } else if (huongDi < 0 && dat.vaChamBenTrai(x, y, rong_de_tu, cao_de_tu)) {
                    biChanPhiaTruoc = true;
                }
            }

            // 5. Xử lý kẹt / đi tiếp
            boolean biKet = biChanPhiaTruoc || !coDatPhiaTruoc;

            if (biKet) {
                soLanBiKet++;

                if (soLanBiKet >= 2) {
                    diChuyenXungQuanh = false;
                    soLanBiKet = 0;
                    camDiChuyenXungQuanh = true;

                    String[] text = {
                        "Con không qua được!",
                        "Chỗ này bị chắn mất rồi...",
                        "Hình như không đi tiếp được...",
                        "Sư phụ, chỗ này bí lắm!"
                    };
                    setTinNhanDiscipleChat(text[MathUtils.random(text.length - 1)], 1.5f);
                } else {
                    dangDoiFlip = true;
                    vx = 0;
                    timeChuyenHuong = 0;
                }
                return;
            }

            // 6. Đi bình thường
            soLanBiKet = 0;
            vx = huongDi * tocDoDiChuyen * 0.65f;

            // 7. Quay mặt theo hướng di chuyển
            if (huongDi != 0) {
                flipX = (huongDi < 0);
            }
        }
        // Dash tức thời nếu cách quá xa và cooldown đã hồi
        if ((khoangCach > 150f || (timeBayKoTienLaiGan > 0.2f && nhanVat.getPlayerCharacterState() == PlayerCharacterState.DUNG_YEN)) && timeCooldownDash <= 0) {
            if (trangThai == DiscipleState.BAY_NGANG) {
                trangThai = DiscipleState.ROI;
                dangBayNgang = false;
            }
            timeBayKoTienLaiGan = 0;
            float huong = Math.signum(dx); // hướng về phía sư phụ
            x_truoc_dash = x;
            y_truoc_dash = y;
            flip_truoc_dash = flipX;
            x += huong * 120f; // dịch chuyển 1 phát
            y = ySuPhu+10;
            flipX = huong <= 0;
            if (!this.getTrangthai().equals("Về nhà")) {
                String[] text = {"Con tới liền","Đợi con với"};
                setTinNhanDiscipleChat(text[MathUtils.random(text.length-1)], 1f);
            }

            // Kích hoạt lại cooldown
            timeCooldownDash = DASH_COOLDOWN;
        }
        if (timeDoiDauThan > 0) {
            timeDoiDauThan -= delta;
            if (timeDoiDauThan <= 0) {
                timeDoiDauThan = 0;
            }
        }
        if (timeQuanTamSuPhu > 0) {
            timeQuanTamSuPhu -= delta;
            if (timeQuanTamSuPhu <= 0) {
                timeQuanTamSuPhu = 0;
            }
        }
        if (getTheLuc()<20 && timeDoiDauThan == 0 && !getTrangthai().equals("Về nhà")) {
            setTinNhanDiscipleChat("Sư phụ ơi con cần đậu thần",2f);
            timeDoiDauThan = 12f;
        }
        if (duLieuNguoiChoi.getKiHienTai()==0 && timeQuanTamSuPhu == 0 && !getTrangthai().equals("Về nhà")) {
            setTinNhanDiscipleChat("Sư phụ ơi người hết KI rồi",4f);
            timeQuanTamSuPhu = 30f;
        }
    }


    public void ve(SpriteBatch batch, float thoiGian) {
        if (timeCooldownDash > 1.8f && timeCooldownDash <= 2.0f) {
            float alpha;
            if (timeCooldownDash > 1.9f) {
                // Fade in: 2.0 → 1.9
                alpha = (2.0f - timeCooldownDash) / 0.1f;  // 0 → 1
            } else {
                // Fade out: 1.9 → 1.8
                alpha = (timeCooldownDash - 1.8f) / 0.1f;  // 1 → 0
            }
            // Áp dụng alpha
            batch.setColor(1f, 1f, 1f, alpha);

            float chanW = veHUD.chan_tele.getWidth() * tiLe;
            float chanH = veHUD.chan_tele.getHeight() * tiLe;
            float thanW = veHUD.than_tele.getWidth() * tiLe;
            float thanH = veHUD.than_tele.getHeight() * tiLe;
            float dauW = veHUD.dau_tele.getWidth() * tiLe;
            float dauH = veHUD.dau_tele.getHeight() * tiLe;

            float flipScale = flip_truoc_dash ? -1f : 1f;
            float anchorX = flip_truoc_dash ? x_truoc_dash + chanW : x_truoc_dash;

            batch.draw(veHUD.chan_tele, anchorX, y_truoc_dash + 5, chanW * flipScale, chanH);

            float thanX = anchorX + (chanW / 2f - thanW / 2f - 7f) * flipScale;
            float thanY = y_truoc_dash + chanH - 3f;
            batch.draw(veHUD.than_tele, thanX, thanY, thanW * flipScale, thanH);

            float dauX = anchorX + (chanW / 2f - dauW / 2f - 1f) * flipScale;
            float dauY = thanY + thanH - 20;
            batch.draw(veHUD.dau_tele, dauX, dauY, dauW * flipScale, dauH);

            // Reset lại màu
            batch.setColor(1f, 1f, 1f, 1f);
        }
        boolean duDieuKien = true;
        if (veHUD.dangHopTheThuong) {
            if (veHUD.timeHopTheTHuong < 1.5f) {
                duDieuKien = false;
            } else {
                duDieuKien = true;
            }
        }
        if (veHUD.timeChoHopThe == 0 && duDieuKien) {
            float daoDong = (trangThai == DiscipleState.DUNG_YEN) ? (float) Math.sin(thoiGian) * 1.08f
                : (trangThai == DiscipleState.BAY_NGANG) ? (float) Math.sin(thoiGian) * 5f
                : 0f;

            Texture chanVe = chan_dung;
            Texture thanVe = than_dung;
            Texture dauVe = dau_dung;

            switch (trangThai) {
                case BAY_NGANG:
                    chanVe = chan_bay;
                    thanVe = than_bay;
                    dauVe = dau_dung;
                    break;
                case DI_CHUYEN:
                    timeChay += Gdx.graphics.getDeltaTime(); // tăng thời gian theo deltaTime
                    if (timeChay >= 0.08f) {
                        frame = (frame + 1) % chan_chay.length;
                        timeChay = 0;
                    }
                    chanVe = chan_chay[frame];
                    thanVe = than_chay[frame];
                    dauVe = dau_chay;
                    break;
                case NHAY:
                    chanVe = chan_nhay;
                    thanVe = than_nhay;
                    break;
                case ROI:
                    chanVe = chan_roi;
                    thanVe = than_roi;
                    break;
                case THU:
                    chanVe = chan_gong;
                    thanVe = than_thu;
                    break;
                case GONG:
                    chanVe = chan_gong;
                    thanVe = than_nhay;
                    break;
                case DUNG_YEN:
                default:
                    // giữ ảnh mặc định đã gán ban đầu
                    break;
            }
            // đúng kiểu dữ liệu 2 vế và gán class LechModular để có thể truy cập thuộc tính
            DoLechModular lech = layLech(lechTheoPlayerCharacterState, trangThai, frame);
            lechThanX = lech.lechThanX;
            lechThanY = lech.lechThanY;
            lechDauX = lech.lechDauX;
            lechDauY = lech.lechDauY;
            lechChanX = lech.lechChanX;
            lechChanY = lech.lechChanY;
            // Tính tọa độ theo hướng flip
            float chanW = chanVe.getWidth() * tiLe;
            float chanH = chanVe.getHeight() * tiLe;
            float thanW = thanVe.getWidth() * tiLe;
            float thanH = thanVe.getHeight() * tiLe;
            float dauW = dauVe.getWidth() * tiLe;
            float dauH = dauVe.getHeight() * tiLe;

            // Flip bằng scale âm nếu cần
            float flipScale = flipX ? -1f : 1f;
            float anchorX = flipX ? x + rong_de_tu : x;
            float offsetChanX = flipX ? -lechChanX :  lechChanX;
            if (trangThai != DiscipleState.BAY_NGANG) {
                batch.draw(chanVe, anchorX + offsetChanX, y + lechChanY, chanW * flipScale, chanH);

                float thanX = anchorX + (chanW / 2f - thanW / 2f) * flipScale;
                float thanY = y + chanH + daoDong;
                float dauX = anchorX + (chanW / 2f - dauW / 2f) * flipScale;
                float dauY = thanY + thanH;
                batch.draw(dauVe, dauX + lechDauX * flipScale, dauY + lechDauY, dauW * flipScale, dauH);
                batch.draw(thanVe, thanX + lechThanX * flipScale, thanY - 10.2f + lechThanY, thanW * flipScale, thanH);
            } else {
                batch.draw(chanVe, anchorX - (thanW-30)*flipScale, y + chanH + daoDong - 10, chanW * flipScale, chanH);

                float thanX = anchorX + (chanW / 2f - thanW / 2f) * flipScale;
                float thanY = y + chanH + daoDong;
                float dauX = anchorX + (chanW / 2f - dauW / 2f) * flipScale;
                float dauY = thanY + thanH;
                batch.draw(dauVe, dauX + lechDauX * flipScale, dauY + lechDauY, dauW * flipScale, dauH);
                batch.draw(thanVe, thanX + lechThanX * flipScale, thanY - 10.2f + lechThanY, thanW * flipScale, thanH);
                if (timeChoHienBay>=0.5f) {
                    Texture cloud = vanBayCauHinh[frameVanBay];
                    float tiLe = 0.5f;
                    if (this.getSucManh()<1_500_000) {
                        tiLe = 0.45f;
                    }
                    float cloudW = cloud.getWidth() * tiLe;
                    float cloudH = cloud.getHeight() * tiLe;
                    float flipCloud = !flipX ? 1f : -1f;

                    batch.draw(
                        cloud,
                        anchorX - (thanW - 30 + cloudW - 20) * flipScale,
                        y + daoDong * 2f + chanH-(cloudH)/2f+(chanH)/2f-3f,
                        cloudW * flipCloud,
                        cloudH
                    );
                }
            }
            fontTenDisciple.setColor(16f / 255f, 237f / 255f, 227f / 255f, 1f);
            layout.setText(fontTenDisciple,getTen());
            fontTenDisciple.draw(batch,layout,x+(rong_de_tu- layout.width)/2f,y+cao_de_tu+30);

            if (timeChoBienKhi > 0) {
                if (timeChoBienKhi> 0.35f) {
                    veTaiTaoNangLuong(batch,x + rong_de_tu/2f+5f*flipScale,y);
                }
            }
            if (timeSauBienKhi < 0.6f && timeSauBienKhi > 0) {
                if (timeSauBienKhi > 0.35f) {
                    veTaiTaoNangLuong(batch,x + rong_de_tu/2f+5f*flipScale,y);
                }
            }
        }
        if (!tinNhanDiscipleChat.isEmpty() && veHUD.timeChoHopThe == 0) {
            float flipScale = flipX ? -1f : 1f;
            layout.setText(
                veHUD.fontchat,
                tinNhanDiscipleChat,
                new Color(0, 0, 0, 1),
                180,
                Align.center,
                true
            );
            batch.end();
            shapeRenderer.setProjectionMatrix(batch.getProjectionMatrix());
            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);
            shapeRenderer.setColor(1, 1, 1, 1);
            shapeRenderer.rect(x + (rong_de_tu - 200) / 2f, y +cao_de_tu + 30, 200, 36 + layout.height);
            shapeRenderer.end();
            shapeRenderer.begin(ShapeRenderer.ShapeType.Line);
            shapeRenderer.setColor(Color.BLACK);
            for (int i = 0; i < 2; i++) {
                shapeRenderer.rect(x + (rong_de_tu - 200) / 2f - i, y +cao_de_tu + 30 - i, 200 + i * 2, 36 + layout.height + i * 2);
            }
            shapeRenderer.end();
            batch.begin();
            float duoiX = flipX ? x + rong_de_tu + 20 : x - 20;
            batch.draw(veHUD.duoichat, duoiX, y + cao_de_tu + 15, 16 * flipScale, 16);
            veHUD.fontchat.draw(batch, layout, x + (rong_de_tu - 200) / 2f + 10f, y + cao_de_tu + 30 + 18f + layout.height);
        }
    }
    public static DoLechModular layLech(Map<DiscipleState, List<DoLechModular>> map, DiscipleState trangThai, int frameIndex) {
        List<DoLechModular> ds = map.get(trangThai);
        if (ds == null || ds.isEmpty()) {
            return new DoLechModular(0, 0, 0, 0,0,0); // fallback nếu thiếu dữ liệu
        }

        if (trangThai == DiscipleState.DI_CHUYEN) {
            return ds.get(frameIndex % ds.size()); // vòng lặp theo frame
        } else {
            return ds.get(0); // chỉ có 1 frame cho trạng thái khác
        }
    }
    public void setGameplayHUD(GameplayHUD veHUD) {
        this.veHUD = veHUD;
    }
    public void setTinNhanDiscipleChat(String tinnhan, float timeHienChat) {
        this.tinNhanDiscipleChat = tinnhan;
        this.timeHienChat = timeHienChat;
    }
    public float getTimeHienChat() {
        return timeHienChat;
    }
    public void setDanhSachDat(List<HitboxDat> ds) {
        this.danhSachDat = ds;
    }
    public void setGioiHanToaDo(float ghX, float ghy) {
        this.gioiHanXMax = ghX;
        this.gioiHanYMax = ghy;
    }
    public void setTenDisciple(String ten) {
        this.ten = ten;
    }
    public void doiSkillDisciple(int Skill) {
        if (maSkill[Skill-1] != null) {
            String[] danhSachSKill = new String[0];
            switch (Skill) {
                case 1:
                    danhSachSKill = danhSachSkill1;
                    break;
                case 2:
                    danhSachSKill = danhSachSkill2;
                    break;
                case 3:
                    danhSachSKill = danhSachSkill3;
                    break;
                case 4:
                    danhSachSKill = danhSachSkill4;
                    break;
                default:
                    danhSachSKill = new String[0];
            }
            maSkill[Skill - 1] = danhSachSKill[MathUtils.random(danhSachSKill.length - 1)];
            veHUD.setTinNhanPet("Kỹ năng đệ tử đã được thay đổi thành công",2f);
        } else {
            veHUD.setTinNhanPet("Sức mạnh đệ tử không đủ",2f);
        }
    }
    public void setSkillDisciple(int Skill,String maSkillCanSet) {
        if (maSkill[Skill-1] != null) {
            maSkill[Skill - 1] = maSkillCanSet;
            veHUD.setTinNhanPet("Kỹ năng đệ tử đã được thay đổi thành công",2f);
        } else {
            veHUD.setTinNhanPet("Sức mạnh đệ tử không đủ",2f);
        }
    }
    public void capNhatDiscipleState() {
        if (veHUD.trangthaide.equals("Đi theo")) {
            setTinNhanDiscipleChat("Ok con theo sư phụ",3f);
        } else if (veHUD.trangthaide.equals("Bảo vệ")) {
            setTinNhanDiscipleChat("Ok con sẽ bảo vệ sư phụ",3f);
        } else if (veHUD.trangthaide.equals("Tấn công")) {
            setTinNhanDiscipleChat("Ok sư phụ để con lo cho",3f);
        } else if (veHUD.trangthaide.equals("Về nhà")) {
            if (!getTrangthai().equals(veHUD.trangthaide) && !veHUD.dangHopThe) {
                setTinNhanDiscipleChat("Ok con về, bibi sư phụ", 1.5f);
                this.deTuVeNha = true;
            }
        }
        setTrangthai(veHUD.trangthaide);
    }
    public void datToaDo(float x, float y) {
        this.x = x;
        this.y = y;
    }
    public void veTaiTaoNangLuong(SpriteBatch batch,float x, float y) {
        timeDoiFramesTtnl += Gdx.graphics.getDeltaTime();
        if (timeDoiFramesTtnl > 0.06f) {
            frameTtnl = (frameTtnl+1)%nhanVat.ttnl.length;
            timeDoiFramesTtnl = 0;
        }
        float tl = 0.5f;
        if (dangBienKhi) tl = 0.55f;
        batch.draw(nhanVat.ttnl[frameTtnl],x-nhanVat.ttnl[frameTtnl].getWidth()*tl/2f,y,nhanVat.ttnl[frameTtnl].getWidth()*tl,nhanVat.ttnl[frameTtnl].getHeight()*tl);
    }
    public void veQckk(SpriteBatch batch,float x, float y) {
        timeDoiFramesQckk += Gdx.graphics.getDeltaTime();
        if (timeDoiFramesQckk > 0.1f) {
            frameBom = (frameBom+1)%nhanVat.bom.length;
            timeDoiFramesQckk = 0;
        }
        batch.setColor(1,1,1,0.9f);
        batch.draw(nhanVat.bom[frameBom],x-nhanVat.bom[frameBom].getWidth()*0.5f/2f,y-nhanVat.bom[frameBom].getHeight()*0.5f/2f,nhanVat.bom[frameBom].getWidth()*0.5f,nhanVat.bom[frameBom].getHeight()*0.5f);
        batch.setColor(1,1,1,1f);
    }
    public void dispose() {
        // Giải phóng texture modular
        if (dau_dung != null) dau_dung.dispose();
        if (dau_chay != null) dau_chay.dispose();
        if (than_dung != null) than_dung.dispose();
        if (than_nhay != null) than_nhay.dispose();
        if (than_roi != null) than_roi.dispose();
        if (than_chay != null) {
            for (Texture tex : than_chay) {
                if (tex != null) tex.dispose();
            }
        }

        if (chan_dung != null) chan_dung.dispose();
        if (chan_nhay != null) chan_nhay.dispose();
        if (chan_roi != null) chan_roi.dispose();
        if (chan_chay != null) {
            for (Texture tex : chan_chay) {
                if (tex != null) tex.dispose();
            }
        }

        if (than_bay != null) than_bay.dispose();
        if (chan_bay != null) chan_bay.dispose();

        // Giải phóng texture teleport
        if (veHUD.dau_tele != null) veHUD.dau_tele.dispose();
        if (veHUD.than_tele != null) veHUD.than_tele.dispose();
        if (veHUD.chan_tele != null) veHUD.chan_tele.dispose();

        // Biến mất
        for (Texture tex : veHUD.bien_mat) {
            if (tex != null) tex.dispose();
        }

        // Van bay
        if (vanBayCauHinh != null) {
            for (Texture tex : vanBayCauHinh) {
                if (tex != null) tex.dispose();
            }
        }

        // Giải phóng icon kỹ năng
        for (Texture tex : iconSkill.values()) {
            if (tex != null) tex.dispose();
        }
        iconSkill.clear();

        // ShapeRenderer và font
        if (shapeRenderer != null) shapeRenderer.dispose();
        if (fontTenDisciple != null) fontTenDisciple.dispose();
        if (texAvtDisciple != null) texAvtDisciple.dispose();
    }
    public void huyBienKhi() {
        dangBienKhi = false;
        timeSauBienKhi = 0.6f;
        ArrayList<Item> danhSach = this.getHanhTrangDangMac();
        if (DiscipleController.getDangMacCaiTrang() && !DiscipleController.getDangMacAvatar() && danhSach.get(5) != null) {
            DiscipleConfig c2 = veHUD.DoicaitrangDisciple(danhSach.get(5).getId());
            this.fixCaiTrang(c2);
        } else {
            DiscipleConfig c2 = veHUD.Doi_avt_ao_quan_Disciple(this.getHanhtinh(), avtdangmac,veHUD.aodetudangmac , veHUD.quandetudangmac);
            this.fixCaiTrang(c2);
        }
    }
}
