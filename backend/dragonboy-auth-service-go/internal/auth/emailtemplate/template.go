// Package template port otp.emailtemplate.ts 1:1 (HTML inline, chọn theme ngẫu nhiên).
// Đổi chữ hoa/thường/escape không làm thay đổi nội dung email.
package emailtemplate

import (
	"fmt"
	"math/rand"
	"strings"
)

type UserInfo struct {
	Realname string
	Username string
	Email    string
}

type theme struct {
	Color, Background, Inner, Image string
}

var themes = []theme{
	{"#38bdf8", "#0f172a", "#1e293b", "https://tse4.mm.bing.net/th/id/OIP.JKPW3eDbQGaQFhdpZfk12wHaHa?pid=Api&P=0&h=220"},
	{"#f59e0b", "#1c1108", "#292001", "https://i.redd.it/tnpjnvyab2z31.png"},
}

const imgDefault = "https://tse4.mm.bing.net/th/id/OIP.JKPW3eDbQGaQFhdpZfk12wHaHa?pid=Api&P=0&h=220"

func pickTheme() theme { return themes[rand.Intn(len(themes))] }

// OTPEmailTemplate khớp otpEmailTemplate(user, otp).
func OTPEmailTemplate(user UserInfo, otp string) string {
	t := pickTheme()
	return fmt.Sprintf(`
        <meta name="color-scheme" content="light dark">
        <meta name="supported-color-schemes" content="light dark">

        <div style="
          font-family: Arial, sans-serif;
          background: #111827 !important;
          color: #e0e7ff !important;
          padding: 24px;
          border-radius: 14px;
          max-width: 500px;
          margin: auto;
          border: 2px solid %s !important;
          box-shadow: 0 0 14px %s66;
        ">
        <div style="text-align: center; margin-bottom: 16px;">
            <img src="%s"
              alt="Notification"
              style="
                width: 110px;
                height: 110px;
                object-fit: cover;
                border-radius: 50%%;
                border: 2px solid %s;
              "
            />
          </div>

          <h2 style="text-align:center; margin-bottom: 14px; color: %s !important;">
            NGỌC RỒNG ONLINE
          </h2>

          <p style="font-size:14px; line-height:1.6; color:#c7d2fe !important;">
            Xin chào
            %s
            <span style="font-size:12px; opacity:0.9;">(%s)</span>,
            <br/>
            Bạn đang yêu cầu đăng nhập tài khoản. Vui lòng dùng mã bên dưới để xác thực:
          </p>

          <div style="
            margin: 20px auto;
            padding: 12px 0;
            background: %s !important;
            border-radius: 10px;
            text-align:center;
            border: 1px solid %s !important;
          ">
            <span style="
              font-size: 28px;
              font-weight: bold;
              color: %s !important;
              font-family: 'Courier New', monospace;
            ">
              %s
            </span>
          </div>

          <p style="font-size:14px; color: #c7d2fe !important;">
            Mã OTP có hiệu lực trong <b>5 phút</b>.<br/>
            Không cung cấp mã cho bất kỳ ai để tránh mất tài khoản.
          </p>

          <hr style="border: none; border-top: 1px solid #334155; margin: 20px 0;" />

          <div style="text-align:center; font-size:12px; color:#94a3b8 !important;">
            © Ngọc Rồng Online – 2025 <br/>
            Nếu có thắc mắc vui lòng liên hệ admin Hải Đăng
          </div>
        </div>
        `, t.Color, t.Color, t.Image, t.Color, t.Color, user.Realname, user.Username, t.Inner, t.Color, t.Color, otp)
}

// SecurityAlertEmailTemplate khớp securityAlertEmailTemplate(realname, username).
func SecurityAlertEmailTemplate(realname, username string) string {
	return fmt.Sprintf(`
    <meta name="color-scheme" content="light dark">
    <meta name="supported-color-schemes" content="light dark">

    <div style="
      font-family: Arial, sans-serif;
      background: #2d1b1b !important;
      color: #fff1f2 !important;
      padding: 20px;
      border-radius: 12px;
      max-width: 450px;
      margin: auto;
      border: 2px solid #fb7185 !important;
    ">
      <div style="text-align: center; margin-bottom: 12px;">
        <img src="%s"
          alt="Security Alert"
          style="
            width: 120px;
            height: 120px;
            object-fit: cover;
            border-radius: 50%%;
            border: 2px solid #fb7185;
            box-shadow: 0 0 12px rgba(251, 113, 133, 0.4);
          " />
      </div>

      <h2 style="text-align:center; margin-bottom: 12px; color: #fb7185 !important;">
        CẢNH BÁO BẢO MẬT – NGỌC RỒNG ONLINE
      </h2>

      <p style="font-size:14px; line-height:1.5; color:#ffe4e6 !important;">
        Xin chào
        <b>%s</b>
        <span style="font-size:12px; opacity:0.9;">(%s)</span>,
        <br/>
        Chúng tôi vừa phát hiện nhiều lần đăng nhập thất bại bất thường
        vào tài khoản của bạn trong thời gian ngắn.
      </p>

      <div style="
        background: #3f1d1d !important;
        padding: 14px;
        border-radius: 10px;
        border: 1px solid #fb7185 !important;
        margin: 18px 0;
        text-align:center;
        color:#fecdd3 !important;
      ">
        Tài khoản của bạn đã bị <b>khóa tạm thời 10 phút</b><br/>
        để đảm bảo an toàn.
      </div>

      <p style="font-size:14px; color: #ffe4e6 !important;">
        Nếu đây là bạn, vui lòng thử lại sau.<br/>
        Nếu không phải bạn, hãy đổi mật khẩu ngay khi đăng nhập lại được.
      </p>

      <hr style="border: none; border-top: 1px solid #7f1d1d; margin: 20px 0;" />

      <div style="text-align:center; font-size:12px; color:#fecdd3 !important;">
        © Ngọc Rồng Online – 2025 <br/>
        Nếu bạn cần hỗ trợ vui lòng liên hệ admin Hải Đăng.
      </div>
    </div>
  `, imgDefault, realname, username)
}

// ResetPasswordEmailTemplate khớp resetPasswordEmailTemplate(user).
func ResetPasswordEmailTemplate(user UserInfo) string {
	return fmt.Sprintf(`
    <meta name="color-scheme" content="light dark">
    <meta name="supported-color-schemes" content="light dark">
    <div style="
      font-family: Arial, sans-serif;
      background: #0f172a;
      color: #f8fafc;
      padding: 20px;
      border-radius: 12px;
      max-width: 450px;
      margin: auto;
      border: 2px solid #f97316;
    ">
      <div style="text-align:center; margin-bottom:12px;">
        <img src="%s"
             alt="Ngọc Rồng Online Logo"
             style="width:120px;height:120px;object-fit:cover;border-radius:50%%;border:2px solid #f97316;box-shadow:0 0 10px rgba(249,115,22,0.3);" />
      </div>

      <h2 style="text-align:center; margin-bottom:12px; color:#f97316;">MẬT KHẨU ĐÃ ĐƯỢC ĐẶT LẠI</h2>

      <p style="font-size:14px; line-height:1.5;">
        Xin chào
        %s
        <span style="font-size:12px; opacity:0.9;">(%s)</span>,
        <br/>
        Mật khẩu của bạn đã được đặt lại thành công.
      </p>

      <p style="font-size:14px;">
        Nếu bạn không thực hiện yêu cầu này, vui lòng liên hệ ngay với admin để bảo vệ tài khoản.
      </p>

      <hr style="border:none; border-top:1px solid #334155; margin:20px 0;" />

      <div style="text-align:center; font-size:12px; color:#94a3b8;">
        © Ngọc Rồng Online – 2025
      </div>
    </div>
  `, imgDefault, user.Realname, user.Username)
}

// ChangeEmailConfirmationTemplate khớp changeEmailConfirmationTemplate(user, newEmail).
func ChangeEmailConfirmationTemplate(user UserInfo, newEmail string) string {
	return fmt.Sprintf(`
    <meta name="color-scheme" content="light dark">
    <meta name="supported-color-schemes" content="light dark">
    <div style="
      font-family: Arial, sans-serif;
      background: #0f172a;
      color: #f8fafc;
      padding: 20px;
      border-radius: 12px;
      max-width: 450px;
      margin: auto;
      border: 2px solid #38bdf8;
    ">
      <div style="text-align:center; margin-bottom:12px;">
        <img src="%s"
             alt="Ngọc Rồng Online Logo"
             style="width:120px;height:120px;object-fit:cover;border-radius:50%%;border:2px solid #38bdf8;box-shadow:0 0 10px rgba(56,189,248,0.3);" />
      </div>

      <h2 style="text-align:center; margin-bottom:12px; color:#38bdf8;">EMAIL ĐÃ ĐƯỢC CẬP NHẬT</h2>

      <p style="font-size:14px; line-height:1.5;">
        Xin chào
        %s
        <span style="font-size:12px; opacity:0.9;">(%s)</span>,
        <br/>
        Email của bạn đã được cập nhật thành <b>%s</b>.
      </p>

      <p style="font-size:14px;">
        Nếu bạn không thực hiện yêu cầu này, vui lòng liên hệ admin ngay lập tức.
      </p>

      <hr style="border:none; border-top:1px solid #334155; margin:20px 0;" />

      <div style="text-align:center; font-size:12px; color:#94a3b8;">
        © Ngọc Rồng Online – 2025
      </div>
    </div>
  `, imgDefault, user.Realname, user.Username, newEmail)
}

// OTPResetPassTemplate khớp otpResetPassTemplate(realname, username, otp).
func OTPResetPassTemplate(realname, username, otp string) string {
	return fmt.Sprintf(`
    <meta name="color-scheme" content="light dark">
    <meta name="supported-color-schemes" content="light dark">
    <div style="
      font-family: Arial, sans-serif;
      background: #0f172a;
      color: #f8fafc;
      padding: 20px;
      border-radius: 12px;
      max-width: 450px;
      margin: auto;
      border: 2px solid #38bdf8;
    ">
      <div style="text-align:center; margin-bottom:12px;">
        <img src="%s"
             alt="Ngọc Rồng Online Logo"
             style="width:120px;height:120px;object-fit:cover;border-radius:50%%;border:2px solid #38bdf8;box-shadow:0 0 10px rgba(56,189,248,0.3);" />
      </div>

      <h2 style="text-align:center; margin-bottom:12px; color:#38bdf8;">YÊU CẦU RESET MẬT KHẨU</h2>

      <p style="font-size:14px; line-height:1.5;">
        Xin chào
        %s
        <span style="font-size:12px; opacity:0.9;">(%s)</span>,
        <br/>
        Bạn vừa yêu cầu đặt lại mật khẩu. Vui lòng sử dụng mã OTP bên dưới để xác thực:
      </p>

      <div style="
        margin: 20px auto;
        padding: 12px 0;
        background: #1e293b;
        border-radius: 10px;
        text-align:center;
        border: 1px solid #38bdf8;
      ">
        <span style="
          font-size: 28px;
          font-weight: bold;
          color: #38bdf8;
          font-family: 'Courier New', monospace;
        ">%s</span>
      </div>

      <p style="font-size:14px;">
        Mã OTP có hiệu lực trong <b>5 phút</b>. Không chia sẻ mã với bất kỳ ai.
      </p>

      <hr style="border:none; border-top:1px solid #334155; margin:20px 0;" />

      <div style="text-align:center; font-size:12px; color:#94a3b8;">
        © Ngọc Rồng Online – 2025
      </div>
    </div>
  `, imgDefault, realname, username, otp)
}

// ManagerEmailTemplate khớp ManagerEmailTemplate(title, content, realname?, username?).
func ManagerEmailTemplate(title, content string, realname, username string) string {
	displayName := realname
	if displayName == "" {
		displayName = "Chiến Binh"
	}
	colors := []string{"#3b82f6", "#10b981", "#f59e0b", "#8b5cf6"}
	color := colors[rand.Intn(len(colors))]
	image := ""

	lower := strings.ToLower(title)
	if strings.Contains(lower, "cảnh báo") || strings.Contains(lower, "banned") ||
		strings.Contains(lower, "cấm") || strings.Contains(lower, "khóa tài khoản") ||
		strings.Contains(lower, "bảo mật") {
		color = "#ef4444"
		image = "https://avatarfiles.alphacoders.com/857/85715.png"
	}
	switch color {
	case "#10b981":
		image = "https://avatars.pfptown.com/775/broly-pfp-2999.png"
	case "#f59e0b":
		image = "https://i.redd.it/tnpjnvyab2z31.png"
	case "#8b5cf6":
		image = "https://tse4.mm.bing.net/th/id/OIP.XD4kmrI2fwETPDDVcZB48gHaHa?pid=Api&P=0&h=220"
	case "#3b82f6":
		image = imgDefault
	}

	userTag := ""
	if username != "" {
		userTag = fmt.Sprintf(`<span style="font-size:12px; opacity:0.9;">(%s)</span>`, username)
	}

	return fmt.Sprintf(`
    <meta name="color-scheme" content="light dark">
    <meta name="supported-color-schemes" content="light dark">

    <div style="
      font-family: Arial, sans-serif;
      background: #111827 !important;
      color: #e0e7ff !important;
      padding: 24px;
      border-radius: 14px;
      max-width: 500px;
      margin: auto;
      border: 2px solid %s !important;
      box-shadow: 0 0 14px %s66;
    ">
      <div style="text-align: center; margin-bottom: 16px;">
        <img src="%s"
          alt="Notification"
          style="
            width: 110px;
            height: 110px;
            object-fit: cover;
            border-radius: 50%%;
            border: 2px solid %s;
          "
        />
      </div>

      <h2 style="text-align:center; margin-bottom: 14px; color: %s !important;">
        %s
      </h2>

      <p style="font-size:14px; line-height:1.6; color:#c7d2fe !important;">
        Xin chào
        <b>%s</b>
        %s
        <br/>
        %s
      </p>

      <hr style="border:none; border-top:1px solid #374151; margin: 20px 0;" />

      <div style="text-align:center; font-size:12px; color:#9ca3af !important;">
        © Ngọc Rồng Online – 2025 <br/>
        Nếu bạn cần hỗ trợ vui lòng liên hệ admin Hải Đăng.
      </div>
    </div>
  `, color, color, image, color, color, strings.ToUpper(title), displayName, userTag, content)
}
