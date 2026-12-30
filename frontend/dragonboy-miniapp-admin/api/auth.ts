import axios from '@/utils/axios';
import { getAuthHeader } from '@/utils/apiHelper';
import { ipNR } from '@/utils/ip';

export interface RegisterRequest {
  username: string;
  realname: string;
  password: string;
  email: string;
  gameName: string;
}

export interface RegisterResponse {
  success: boolean;
  auth_id: number;
}

export interface LoginRequest {
  username: string;
  password: string;
}

export interface LoginResponse {
  sessionId: string;
}

export interface VerifyOtpRequest {
  sessionId: string;
  otp: string;
}

export interface VerifyOtpResponse {
  access_token: string;
  refresh_token: string;
  auth_id: number;
  role: string;
}

export interface LoginWithGoogleResponse {
  access_token: string;
  refresh_token: string;
  auth_id: number;
  role: string;
  register: boolean;
}

export interface RefreshResponse {
  access_token: string;
  refresh_token: string;
}

export interface RequestResetPasswordRequest {
  username: string;
}

export interface ResetPasswordRequest {
  username: string;
  otp: string;
  newPassword: string;
}

export interface ChangePasswordRequest {
  oldPassword: string;
  newPassword: string;
}

export interface ChangeEmailRequest {
  newEmail: string;
}

export interface ChangeAvatarRequest {
  avatarUrl: string;
}

export interface GetBanResponse {
  success: boolean;
}

export async function register(body: RegisterRequest) {
  return axios.post<RegisterResponse>(`${ipNR}/auth/register`, body);
}

export async function login(body: LoginRequest) {
  return axios.post<LoginResponse>(`${ipNR}/auth/login`, body);
}

export async function loginWithGoogle(tokenFromGoogle: string) {
  return axios.post<LoginWithGoogleResponse>(`${ipNR}/auth/login-google`, {
    tokenFromGoogle,
  });
}

export async function verifyOtp(body: VerifyOtpRequest) {
  return axios.post<VerifyOtpResponse>(`${ipNR}/auth/verify-otp`, body);
}

export async function refreshToken(refreshTokenValue: string) {
  return axios.post<RefreshResponse>(`${ipNR}/auth/refresh`, {
    refreshToken: refreshTokenValue,
  });
}

export async function logout(refreshTokenValue: string) {
  return axios.post(`${ipNR}/auth/logout`, { refreshToken: refreshTokenValue });
}

export async function requestResetPassword(body: RequestResetPasswordRequest) {
  return axios.post(`${ipNR}/auth/request-reset-password`, body);
}

export async function resetPassword(body: ResetPasswordRequest) {
  return axios.post(`${ipNR}/auth/reset-password`, body);
}

export async function changePassword(body: ChangePasswordRequest, token: string) {
  return axios.patch(`${ipNR}/auth/change-password`, body, getAuthHeader(token));
}

export async function changeEmail(body: ChangeEmailRequest, token: string) {
  return axios.patch(`${ipNR}/auth/change-email`, body, getAuthHeader(token));
}

export async function changeAvatar(body: ChangeAvatarRequest, token: string) {
  return axios.patch(`${ipNR}/auth/change-avatar`, body, getAuthHeader(token));
}

export async function getBan(token: string) {
  return axios.get<GetBanResponse>(`${ipNR}/auth/ban`, getAuthHeader(token));
}

export async function getProfile(id: number | string, token: string) {
  return axios.get(`${ipNR}/auth/profile/${id}`, getAuthHeader(token));
}

export interface UserSummary {
  userId: number;
  realname: string;
  avatarUrl: string;
}

export interface GetAllUserResponse {
  userTraVe: UserSummary[];
}

// Trả toàn bộ user (chỉ có userId/realname/avatarUrl, không có username) —
// route này vốn để phục vụ tính năng kết bạn mạng xã hội, không phải API
// tìm-user-theo-tên chuyên dụng cho admin, nhưng hiện là cách duy nhất
// backend cung cấp để liệt kê user.
export async function getAllUser(token: string) {
  return axios.get<GetAllUserResponse>(`${ipNR}/auth/all-user`, getAuthHeader(token));
}
