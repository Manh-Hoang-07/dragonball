package auth

import pb "github.com/DANG-PH/auth-service-go/internal/protocol/pb"

// Mapping domain <-> proto (giữ nguyên tên field proto, kể cả typo GetProfileReponse).

func toRegisterInput(r *pb.RegisterRequest) RegisterInput {
	return RegisterInput{
		Username: r.Username, Password: r.Password,
		Email: r.Email, Realname: r.Realname, GameName: r.GameName,
	}
}

func toLoginInput(r *pb.LoginRequest) LoginInput {
	return LoginInput{Username: r.Username, Password: r.Password}
}

func toVerifyOTPInput(r *pb.VerifyOtpRequest) VerifyOTPInput {
	return VerifyOTPInput{SessionID: r.SessionId, OTP: r.Otp}
}

func toChangePasswordInput(r *pb.ChangePasswordRequest) ChangePasswordInput {
	return ChangePasswordInput{
		SessionID: r.SessionId, OldPassword: r.OldPassword, NewPassword: r.NewPassword,
	}
}

func toSystemChangePasswordInput(r *pb.SystemChangePasswordRequest) SystemChangePasswordInput {
	return SystemChangePasswordInput{
		SessionID: r.SessionId, NewPassword: r.NewPassword, IdempotencyKey: r.IdempotencyKey,
	}
}

func toResetPasswordInput(r *pb.ResetPasswordRequest) ResetPasswordInput {
	return ResetPasswordInput{Username: r.Username, OTP: r.Otp, NewPassword: r.NewPassword}
}

func toRequestResetPasswordInput(r *pb.RequestResetPasswordRequest) RequestResetPasswordInput {
	return RequestResetPasswordInput{Username: r.Username}
}

func toChangeEmailInput(r *pb.ChangeEmailRequest) ChangeEmailInput {
	return ChangeEmailInput{
		SessionID: r.SessionId, NewEmail: r.NewEmail, IdempotencyKey: r.IdempotencyKey,
	}
}

func toChangeAvatarInput(r *pb.ChangeAvatarRequest) ChangeAvatarInput {
	return ChangeAvatarInput{UserID: int64(r.UserId), AvatarURL: r.AvatarUrl}
}

func toChangeRoleInput(r *pb.ChangeRoleRequest) ChangeRoleInput {
	return ChangeRoleInput{Username: r.Username, NewRole: r.NewRole}
}

func toBanUserInput(r *pb.BanUserRequest) BanUserInput { return BanUserInput{Username: r.Username} }

func toUnbanUserInput(r *pb.UnbanUserRequest) UnbanUserInput {
	return UnbanUserInput{Username: r.Username}
}

func toChangeRolePartnerInput(r *pb.ChangeRolePartnerRequest) ChangeRolePartnerInput {
	return ChangeRolePartnerInput{Username: r.Username}
}

func toSendEmailToUserInput(r *pb.SendEmailToUserRequest) SendEmailToUserInput {
	return SendEmailToUserInput{Who: r.Who, Title: r.Title, Content: r.Content}
}
