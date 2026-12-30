# Build iOS (NgocRongOnline)

Module `ios/` đóng gói game cho iPhone/iPad qua **MetalANGLE + RoboVM/MobiVM**
(libGDX 1.14.2, RoboVM 2.3.24). Android và PC (`lwjgl3`) không bị ảnh hưởng.

## Yêu cầu (chỉ trên Mac)

- macOS + Xcode mới nhất (Cần SDK iOS, Simulator và `xcodebuild`).
- Apple Developer account (để ký app + provisioning profile, upload App Store).
- JDK 17 cho Gradle (Gradle chạy trên máy host, nhưng mã nguồn module `ios`
  biên dịch ở **Java 7** vì runtime MobiVM).
- Gradle wrapper có sẵn trong repo: `./gradlew`.

## Cấu trúc

```
ios/
  build.gradle                  # plugin robovm, MetalANGLE, Java 7, Info.plist
  Info.plist                    # URL scheme Google, hướng màn hình, ATS
  src/main/java/com/dang/dragonboy/ios/
    IOSLauncher.java            # Entry point, đăng ký PlatformBridge + config
    IOSGoogleOAuth.java         # Login Google qua PKCE + URL scheme
```

`IOSLauncher.createApplication()` đặt:

- `PlatformBridge.googleOAuth = new IOSGoogleOAuth()`
- `PlatformBridge.selfUpdateEnabled = false` (cập nhật đi qua App Store,
  không dùng cơ chế self-update desktop trong `ManHinhKhoiDong`).

`IOSGoogleOAuth` dùng luồng **Authorization Code + PKCE** (không cần
`client_secret`), mở trình duyệt hệ thống và nhận kết quả qua URL scheme
`com.dang.dragonboy.ios:/oauth2redirect`.

## Setup Google OAuth (1 lần)

1. Google Cloud Console -> Credentials -> Create OAuth Client ID, loại **iOS**.
2. Đặt bundle ID `com.dang.dragonboy.ios` và authorized redirect URI
   `com.dang.dragonboy.ios:/oauth2redirect`.
3. Thêm vào `core/src/main/resources/secrets.properties`:

   ```
   google.client.id.ios=<CLIENT_ID>
   ```

   Key `google.client.id.ios` chỉ dùng trên iOS; các nền tảng khác dùng
   key riêng (`google.client.id`, `google.client.id.web`).

## Build & chạy

```bash
cd frontend/ngoc-rong-online

# Simulator
./gradlew :ios:launchIPhoneSimulator
./gradlew :ios:launchIPadSimulator

# Thiết bị thật (cần cáp + ký app, xem phần Signing)
./gradlew :ios:launchIOSDevice

# IPA nộp App Store
./gradlew :ios:createIPA
```

### Signing

Trước khi chạy trên thiết bị thật, trong `ios/build.gradle` bỏ comment và điền:

```gradle
robovm {
    iosSignIdentity = 'Apple Distribution: <Tên công ty>'
    iosProvisioningProfile = '<Tên profile>'
    iosSkipSigning = false
}
```

Cần cài chứng chỉ + provisioning profile tương ứng vào keychain/Xcode.
Simulator không cần ký.

## Icon

`ios/build.gradle` để trống `iconFile`. Cần bộ icon App Store: 1 PNG
1024x1024 (không bo góc) + các kích cỡ iOS tiêu chuẩn (vẽ từ 1 icon gốc,
đặt vào `ios/icons/AppIcon.png` rồi bỏ comment dòng `iconFile`).

## Ràng buộc quan trọng khi viết code

- `core/` phải biên dịch được ở **Java 7**: cấm `switch`-expression,
  `var`, `java.time`, `java.nio.file`, `java.util.function`/`stream`,
  `record`, `List.of`/`Map.of`/`Set.of`, `ProcessHandle`, `java.awt`,
  `javax.swing`. Desktop-only tự cập nhật đã được gate bằng
  `PlatformBridge.selfUpdateEnabled`.
- `ios/` cũng Java 7: không dùng `java.util.Base64`, `Files`, lambda.
- Assets dùng chung `assets/` được pack thẳng vào bundle, không cần sửa.
