import axios from '@/utils/axios';
import { getAuthHeader } from '@/utils/apiHelper';
import { ipNR } from '@/utils/ip';
import type { LongValue } from '@/utils/longValue';

export interface ChangeRoleResponse {
  success: boolean;
}

export interface BanUserResponse {
  success: boolean;
  userId: number;
}

export interface UnbanUserResponse {
  success: boolean;
}

export type BalanceType = 'vangNapTuWeb' | 'ngocNapTuWeb';

export interface UpdateBalanceResponse {
  vangNapTuWeb: number | LongValue;
  ngocNapTuWeb: number | LongValue;
}

export interface MessageResponse {
  message: string;
}

export interface UseItemResponse {
  successItemIds: number[];
}

export type WalletStatus = 'open' | 'locked';

export interface Pay {
  id: number;
  userId: number;
  tien: string;
  status: WalletStatus;
  updatedAt: string;
}

export interface PayResponse {
  pay?: Pay;
  message: string;
}

export async function changeRole(username: string, newRole: string, token: string) {
  return axios.patch<ChangeRoleResponse>(
    `${ipNR}/admin/change-role`,
    { username, newRole },
    getAuthHeader(token)
  );
}

export async function banUser(username: string, token: string) {
  return axios.patch<BanUserResponse>(
    `${ipNR}/admin/ban-user`,
    { username },
    getAuthHeader(token)
  );
}

export async function unbanUser(username: string, token: string) {
  return axios.patch<UnbanUserResponse>(
    `${ipNR}/admin/unban-user`,
    { username },
    getAuthHeader(token)
  );
}

export async function updateBalance(
  userId: number,
  type: BalanceType,
  amount: number,
  token: string
) {
  return axios.patch<UpdateBalanceResponse>(
    `${ipNR}/admin/update-balance`,
    { id: userId, type, amount },
    getAuthHeader(token)
  );
}

export async function addItemWeb(userId: number, itemId: number, token: string) {
  return axios.post<MessageResponse>(
    `${ipNR}/admin/add-item-web`,
    { id: userId, itemId },
    getAuthHeader(token)
  );
}

export async function useItemWeb(userId: number, itemIds: number[], token: string) {
  return axios.delete<UseItemResponse>(`${ipNR}/admin/use-item-web`, {
    data: { id: userId, itemIds },
    ...getAuthHeader(token),
  });
}

export async function createDeTu(userId: number, sucManh: number, token: string) {
  return axios.post<MessageResponse>(
    `${ipNR}/admin/create-de-tu`,
    { userId, sucManh },
    getAuthHeader(token)
  );
}

export async function updateMoney(userId: number, amount: number, token: string) {
  return axios.patch<PayResponse>(`${ipNR}/admin/money`, { userId, amount }, getAuthHeader(token));
}

export async function updateWalletStatus(userId: number, status: WalletStatus, token: string) {
  return axios.patch<PayResponse>(
    `${ipNR}/admin/status`,
    { userId, status },
    getAuthHeader(token)
  );
}
