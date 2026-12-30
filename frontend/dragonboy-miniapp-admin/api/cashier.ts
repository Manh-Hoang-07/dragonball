import axios from '@/utils/axios';
import { getAuthHeader } from '@/utils/apiHelper';
import { ipNR } from '@/utils/ip';

// Trạng thái theo comment trong cashier.proto: PENDING, SUCCESS, ERROR.
export type WithdrawStatus = 'PENDING' | 'SUCCESS' | 'ERROR' | (string & {});

export interface Withdraw {
  id: number;
  userId: number;
  amount: number;
  bank_name: string;
  bank_number: string;
  bank_owner: string;
  status: WithdrawStatus;
  finance_id: number;
  request_at: string;
  success_at: string;
}

export interface ListWithdrawResponse {
  withdraws: Withdraw[];
}

export interface WithdrawResponse {
  withdraw: Withdraw;
}

export async function getAllWithdraw(token: string) {
  return axios.get<ListWithdrawResponse>(`${ipNR}/cashier/all-withdraw`, getAuthHeader(token));
}

export async function approveWithdraw(id: number, financeId: number, token: string) {
  return axios.patch<WithdrawResponse>(
    `${ipNR}/cashier/approve-withdraw`,
    { id, finance_id: financeId },
    getAuthHeader(token)
  );
}

export async function rejectWithdraw(id: number, financeId: number, token: string) {
  return axios.patch<WithdrawResponse>(
    `${ipNR}/cashier/reject-withdraw`,
    { id, finance_id: financeId },
    getAuthHeader(token)
  );
}
