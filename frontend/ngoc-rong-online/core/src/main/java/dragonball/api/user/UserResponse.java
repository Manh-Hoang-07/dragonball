package dragonball.api.user;
import dragonball.game.disciple.Disciple;
import dragonball.api.shared.ProtoJson;
import dragonball.api.user.UserResponse;
import dragonball.api.disciple.DiscipleTheoUser;

import java.util.*;

public class UserResponse {
    public Long id;
    public String username;
    public String gameName;

    // dữ liệu luu từ server
    public long vang;
    public long ngoc;
    public long sucManh;
    public long vangNapTuWeb;
    public long ngocNapTuWeb;

    public float x;
    public float y;
    public String mapHienTai;

    public boolean daVaoTaiKhoanLanDau;

    public String hanhTinh = "traidat";
    public String nhanVat = "Goku";

    public boolean coDisciple;

    public DiscipleTheoUser deTu;

    public boolean biBan;
    public String role;

    // Server có thể bỏ hẳn key này khi mảng rỗng (protojson
    // EmitUnpopulated=false) -> field này phải có mặc định rỗng, nếu
    // không saveGame() sẽ ném NPE khi duyệt danh sách.
    public List<Integer> danhSachVatPhamWeb = new ArrayList<>();
}
