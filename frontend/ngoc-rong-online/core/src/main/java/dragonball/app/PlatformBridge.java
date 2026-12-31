package dragonball.app;
import dragonball.app.Main;
import dragonball.app.PlatformBridge;

import dragonball.api.auth.GoogleOAuthProvider;

// Nơi mỗi launcher (Lwjgl3Launcher, AndroidLauncher, IOSLauncher) đăng ký các
// hook đặc thù nền tảng trước khi tạo Main, để code trong core gọi được các
// chức năng chỉ nền tảng đó mới làm được (vd đăng nhập Google, tự cập nhật
// jar) mà không cần core phụ thuộc trực tiếp vào API của từng nền tảng.
//
// Quy ước đặt tên: biến giữ nguyên tên "googleOAuth" cho tương thích ngược;
// cờ dùng hậu tố "Enabled" (vd "selfUpdateEnabled"). Mặc định selfUpdateEnabled
// là true, launcher iOS đặt false vì App Store quản lý cập nhật.
public class PlatformBridge {

    /** Đăng nhập Google theo luồng của từng nền tảng. Null nếu chưa đăng ký. */
    public static GoogleOAuthProvider googleOAuth;

    /**
     * Cho phép tự kiểm tra và thay thế jar (desktop). iOS đặt false vì cập nhật
     * đi qua App Store; Android để true nhưng chỉ kích hoạt khi đường dẫn
     * "app/version.txt" tồn tại (giữ nguyên hành vi cũ).
     */
    public static boolean selfUpdateEnabled = true;
}
