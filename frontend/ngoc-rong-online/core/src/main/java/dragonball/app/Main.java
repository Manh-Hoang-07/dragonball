package dragonball.app;
import dragonball.app.Main;
import dragonball.game.disciple.Disciple;
import dragonball.session.LocalStorage;
import dragonball.game.npc.Npc;
import dragonball.ui.gameplay.map.NhaGohanScreen;
import dragonball.game.item.Item;
import dragonball.session.PlayerData;
import dragonball.realtime.client.RealtimeClient;
import dragonball.api.user.UserApi;
import dragonball.api.item.ItemApi;
import dragonball.api.auth.AuthApi;
import dragonball.session.SessionManager;

import com.badlogic.gdx.Game;
import com.badlogic.gdx.assets.AssetManager;
import com.badlogic.gdx.graphics.Texture;

import dragonball.ui.login.StartupScreen;

import dragonball.session.*;
import java.util.*;
import dragonball.game.item.*;
import dragonball.api.disciple.DiscipleTheoUser;
import dragonball.api.item.ItemCanLuu;
import dragonball.api.user.ProfileResult;
import dragonball.api.user.UserResponse;
import dragonball.game.player.AssetsDemo;
import dragonball.realtime.client.LegacyRealtimeTransport;

public class Main extends Game {

    public static AssetManager assetManager;  // AssetManager dùng chung toàn game

    @Override
    public void create() {
        savePid();
        AssetsDemo.loadOnce();

        assetManager = new AssetManager();

        // load trước các texture nặng (NPC Hải Đăng : gacha, vé quay…)
        for (int i = 0; i < 16; i++) {
            assetManager.load("hieuung/hieuunggame/gacha/1 ("+(i+2)+").png", Texture.class);
        }
        assetManager.load("hieuung/hieuunggame/gacha/1 (1).png", Texture.class);
        assetManager.load("hieuung/hieuunggame/gacha/gacha1.png", Texture.class);
        assetManager.load("vatpham/vatphamgame/ve_quay_npc_haidang/vequay.png", Texture.class);
        assetManager.load("vatpham/vatphamgame/ve_quay_npc_haidang/vequaykhoa.png", Texture.class);
        assetManager.load("hieuung/hieuunggame/gacha/shopthuong.png", Texture.class);
        assetManager.load("hieuung/hieuunggame/gacha/shopvip.png", Texture.class);

        // có thể load thêm các texture khác ở đây...

        // chờ load xong hết
        assetManager.finishLoading();

        // sau đó mới chuyển màn hình
//        this.setScreen(new NhaGohanScreen(this,"admin","traidat","Goku",null));
        // hoặc dùng màn hình khởi động rồi mới vào game
         this.setScreen(new StartupScreen(this));

        Map<String, String> savedUser = LocalStorage.loadLastUser();
        if (savedUser != null) {
            String token = savedUser.get("access_token");
            String username = savedUser.get("lastUsername");

            // ✅ Gọi API /profile để kiểm tra token còn hạn không
            ProfileResult profile = AuthApi.getProfile(token);

            if (profile != null) {
                SessionManager.setUserResponse(profile.user);
                SessionManager.setToken(token);
            } else if (AuthApi.loiMangGanNhat) {
                // Không có mạng lúc mở app thì không tự đăng nhập lại được — KHÔNG phải token hết
                // hạn, chỉ là chưa kiểm tra được. Token vẫn còn nguyên trong LocalStorage, lần mở
                // app kế tiếp có mạng sẽ tự đăng nhập lại bình thường.
                System.out.println("Không có mạng lúc mở app → chưa kiểm tra được token, yêu cầu đăng nhập lại tạm thời");
            } else {
                System.out.println("Token hết hạn hoặc không hợp lệ → yêu cầu đăng nhập lại");
            }
        } else {
            System.out.println("Chưa có người dùng nào, yêu cầu đăng nhập");
        }
        SessionManager.game = this;
    }

    @Override
    public void render() {
        super.render();
    }

    @Override
    public void dispose() {
        UserResponse currentUser = SessionManager.getUserResponse();
        // Check xem vào màn hình menu chưa, hoặc có currenUser chưa
        if (currentUser != null) {
            // Check xem đã vào game chưa, hoặc có duLieu chưa, tránh việc sync rỗng làm mất item user
            if (SessionManager.getPlayerData() != null) {
                // Gom danh sách tất cả item
                List<ItemCanLuu> allItems = new ArrayList<>();

                PlayerData duLieu = SessionManager.getPlayerData();

                List<Item> itemsToReturn = new ArrayList<>(duLieu.hanhTrangGiaoDich);
                duLieu.hanhTrangGiaoDich.clear(); // xóa sạch trước
                for (Item item : itemsToReturn) {
                    duLieu.themItemVaoHanhTrangNoSave(item); // rồi trả về hành trang
                }

                List<Item> itemsToReturnNPCThayHieu = new ArrayList<>(duLieu.danhSachItemCuongHoa);
                duLieu.danhSachItemCuongHoa.clear(); // xóa sạch trước
                for (Item item : itemsToReturnNPCThayHieu) {
                    duLieu.themItemVaoHanhTrangNoSave(item); // rồi trả về hành trang
                }

                if (duLieu.veHUD.dangGiaoDich) {
                    try {
                        RealtimeClient.tradeCancel(duLieu.veHUD.playerGiaoDich.userId);
                    } catch (Exception e) {

                    }
                }

                // Hành trang
                if (duLieu.getHanhTrang() != null) {
                    for (Item item : duLieu.getHanhTrang()) {
                        ItemCanLuu converted = SessionManager.getPlayerData().convertItem(item, "hanhtrang");
                        if (converted != null) allItems.add(converted);
                    }
                }

                // Hành trang đang mặc
                if (duLieu.getHanhTrangDangMac() != null) {
                    for (Item item : duLieu.getHanhTrangDangMac()) {
                        ItemCanLuu converted = SessionManager.getPlayerData().convertItem(item, "hanhtrangdangmac");
                        if (converted != null) allItems.add(converted);
                    }
                }

                // Rương đồ
                if (duLieu.getHanhTrangRuongDo() != null) {
                    for (Item item : duLieu.getHanhTrangRuongDo()) {
                        ItemCanLuu converted = SessionManager.getPlayerData().convertItem(item, "ruongdo");
                        if (converted != null) allItems.add(converted);
                    }
                }

                // Hành trang đệ tử
                if (duLieu.coDisciple() && duLieu.deTu != null && duLieu.deTu.getHanhTrangDangMac() != null) {
                    for (Item item : duLieu.deTu.getHanhTrangDangMac()) {
                        ItemCanLuu converted = SessionManager.getPlayerData().convertItem(item, "hanhtrangdetu");
                        if (converted != null) allItems.add(converted);
                    }
                }

                // Gửi lên backend
                final List<ItemCanLuu> allItemsFinal = allItems;
                new Thread(new Runnable() {
                    @Override
                    public void run() {
                        List<ItemCanLuu> listItem =
                            ItemApi.saveItems(allItemsFinal);

                        if (listItem != null) {
                            System.out.println("Save OK");
                        } else {
                            System.err.println("Save fail");
                        }
                    }
                }).start();
            }

            // Lưu dữ liệu user cuối
            if (SessionManager.getPlayerData() != null) {
                currentUser.vang = SessionManager.getPlayerData().getVang();
                currentUser.ngoc = SessionManager.getPlayerData().getNgoc();
                currentUser.sucManh = SessionManager.getPlayerData().getSucManh();
                currentUser.mapHienTai = SessionManager.getPlayerData().veHUD.layTenMap();
                currentUser.x = SessionManager.getPlayerData().nhanVat.getX();
                currentUser.y = SessionManager.getPlayerData().nhanVat.getY();
                if (SessionManager.getPlayerData().coDisciple()) {
                    currentUser.coDisciple = true;

                    DiscipleTheoUser deTuTheoUser = new DiscipleTheoUser();

                    deTuTheoUser.sucManh = SessionManager.getPlayerData().deTu.getSucManh();
                    currentUser.deTu = deTuTheoUser;
                }
                UserApi.saveGameAsync(currentUser);
            }
        }

        if (assetManager != null) {
            assetManager.dispose();
        }

        if (RealtimeClient.isConnected()) {
            System.out.println("🔌 Disconnect socket before exit");
            RealtimeClient.disconnect();
        }
    }

    /**
     * Lưu PID để script cập nhật tự động trên desktop biết tiến trình nào cần tắt.
     * Chỉ chạy trên desktop: iOS/Android không có "app/" và không có ProcessHandle.
     */
    private static void savePid() {
        try {
            java.io.File appDir = new java.io.File("app");
            if (!appDir.exists()) {
                System.out.println("Chạy ở môi trường dev, bỏ qua lưu PID");
                return;
            }
            long pid = layPidHienTai();
            java.io.FileOutputStream out = new java.io.FileOutputStream(
                new java.io.File(appDir, "app.pid"));
            try {
                out.write(String.valueOf(pid).getBytes("UTF-8"));
            } finally {
                out.close();
            }
            System.out.println("Saved PID: " + pid);
        } catch (Exception e) {
            System.err.println("Không thể lưu PID: " + e.getMessage());
        }
    }

    /** PID của tiến trình hiện tại. Trả về -1 trên nền tảng không hỗ trợ. */
    private static long layPidHienTai() {
        try {
            // java.lang.Process không expose PID trên Java 7 (MobiVM/iOS); chỉ
            // dùng reflection để desktop vẫn lấy được, iOS/Android trả -1.
            return (Long) Class.forName("java.lang.ProcessHandle")
                .getMethod("current")
                .invoke(null)
                .getClass()
                .getMethod("pid")
                .invoke(Class.forName("java.lang.ProcessHandle")
                    .getMethod("current").invoke(null));
        } catch (Throwable t) {
            return -1L;
        }
    }
}
