package com.dang.dragonboy.ios;

import org.robovm.apple.foundation.NSAutoreleasePool;
import org.robovm.apple.foundation.NSURL;
import org.robovm.apple.uikit.UIApplication;

import com.badlogic.gdx.backends.iosrobovm.IOSApplication;
import com.badlogic.gdx.backends.iosrobovm.IOSApplicationConfiguration;
import com.dang.dragonboy.he_thong.Main;
import com.dang.dragonboy.he_thong.PlatformBridge;

/**
 * Entry point cho bản iOS.
 *
 * <p>Đăng ký các hook đặc thù iOS vào {@link PlatformBridge} trước khi tạo
 * {@link Main}: {@link IOSGoogleOAuth} cho đăng nhập Google và
 * {@code selfUpdateEnabled = false} vì cập nhật đi qua App Store.</p>
 *
 * <p>Chạy trên backend MetalANGLE (dịch OpenGL sang Metal) qua
 * {@code gdx-backend-robovm-metalangle} (xem {@code ios/build.gradle}).</p>
 */
public class IOSLauncher extends IOSApplication.Delegate {

    @Override
    protected IOSApplication createApplication() {
        PlatformBridge.googleOAuth = new IOSGoogleOAuth();
        PlatformBridge.selfUpdateEnabled = false;
        return new IOSApplication(new Main(), layCauHinh());
    }

    /**
     * Nhận redirect khi Google trả về qua URL scheme
     * {@code com.dang.dragonboy.ios:/oauth2redirect}. Delegate của
     * {@code UIApplicationDelegateAdapter} nhận method này từ hệ thống
     * khi app mở lại từ trình duyệt.
     */
    @Override
    public boolean openURL(UIApplication application, NSURL url,
            String sourceApplication, org.robovm.apple.foundation.NSPropertyList annotation) {
        if (IOSGoogleOAuth.nhanRedirect(url.getAbsoluteString())) {
            return true;
        }
        return false;
    }

    private static IOSApplicationConfiguration layCauHinh() {
        IOSApplicationConfiguration cauHinh = new IOSApplicationConfiguration();
        // Game dùng cửa sổ 1020x610: chơi tốt nhất ngang; giữ dọc để iPad không
        // bị ép xoay, game tự scale theo viewport.
        cauHinh.orientationLandscape = true;
        cauHinh.orientationPortrait = true;
        cauHinh.preventScreenDimming = true;
        cauHinh.statusBarVisible = false;
        cauHinh.useAccelerometer = false;
        cauHinh.useCompass = false;
        cauHinh.useHaptics = true;
        // MetalANGLE không bị giới hạn 60 FPS cứng; giữ 0 = tối đa màn hình.
        cauHinh.preferredFramesPerSecond = 0;
        cauHinh.useGL30 = true;
        return cauHinh;
    }

    public static void main(String[] argv) {
        NSAutoreleasePool pool = new NSAutoreleasePool();
        UIApplication.main(argv, null, IOSLauncher.class);
        pool.close();
    }
}
