import { useCallback, useMemo, useState } from 'react';
import { FlatList, StyleSheet, View } from 'react-native';
import { useFocusEffect } from 'expo-router';
import { Button, Card, Chip, HelperText, SegmentedButtons, Snackbar, Text } from 'react-native-paper';

import * as cashierApi from '@/api/cashier';
import { useAuth } from '@/context/AuthContext';
import { getErrorMessage } from '@/utils/getErrorMessage';

const STATUS_CONFIG: Record<string, { label: string; color: string }> = {
  PENDING: { label: 'Chờ duyệt', color: '#f59e0b' },
  SUCCESS: { label: 'Thành công', color: '#22c55e' },
  ERROR: { label: 'Từ chối', color: '#ef4444' },
};

function formatAmount(amount: number) {
  return amount.toLocaleString('vi-VN') + ' đ';
}

function formatDate(value: string) {
  if (!value) return '-';
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString('vi-VN');
}

export default function CashierScreen() {
  const { session } = useAuth();
  const token = session?.accessToken ?? '';
  const financeId = session?.authId ?? 0;

  const [withdraws, setWithdraws] = useState<cashierApi.Withdraw[]>([]);
  const [filter, setFilter] = useState<'PENDING' | 'ALL'>('PENDING');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [snackbar, setSnackbar] = useState('');
  const [actionLoading, setActionLoading] = useState<{ id: number; type: 'approve' | 'reject' } | null>(
    null
  );

  const load = useCallback(async () => {
    if (!token) return;
    setLoading(true);
    setError('');
    try {
      const { data } = await cashierApi.getAllWithdraw(token);
      setWithdraws(data.withdraws ?? []);
    } catch (err) {
      setError(getErrorMessage(err, 'Không tải được danh sách rút tiền'));
    } finally {
      setLoading(false);
    }
  }, [token]);

  useFocusEffect(
    useCallback(() => {
      load();
    }, [load])
  );

  const filteredWithdraws = useMemo(() => {
    if (filter === 'ALL') return withdraws;
    return withdraws.filter((w) => w.status === 'PENDING');
  }, [withdraws, filter]);

  const handleApprove = async (id: number) => {
    setActionLoading({ id, type: 'approve' });
    try {
      await cashierApi.approveWithdraw(id, financeId, token);
      setSnackbar(`Đã duyệt yêu cầu #${id}`);
      await load();
    } catch (err) {
      setSnackbar(getErrorMessage(err, 'Duyệt thất bại'));
    } finally {
      setActionLoading(null);
    }
  };

  const handleReject = async (id: number) => {
    setActionLoading({ id, type: 'reject' });
    try {
      await cashierApi.rejectWithdraw(id, financeId, token);
      setSnackbar(`Đã từ chối yêu cầu #${id}`);
      await load();
    } catch (err) {
      setSnackbar(getErrorMessage(err, 'Từ chối thất bại'));
    } finally {
      setActionLoading(null);
    }
  };

  return (
    <View style={styles.container}>
      <View style={styles.filterRow}>
        <SegmentedButtons
          value={filter}
          onValueChange={(v) => setFilter(v as 'PENDING' | 'ALL')}
          buttons={[
            { value: 'PENDING', label: 'Chờ duyệt' },
            { value: 'ALL', label: 'Tất cả' },
          ]}
        />
      </View>
      <HelperText type="error" visible={!!error}>
        {error}
      </HelperText>

      <FlatList
        data={filteredWithdraws}
        keyExtractor={(item) => String(item.id)}
        contentContainerStyle={styles.listContent}
        onRefresh={load}
        refreshing={loading}
        ListEmptyComponent={
          !loading ? (
            <Text style={styles.emptyText} variant="bodyMedium">
              Không có yêu cầu rút tiền nào
            </Text>
          ) : null
        }
        renderItem={({ item }) => {
          const status = STATUS_CONFIG[item.status];
          const isPending = item.status === 'PENDING';
          const isActing = actionLoading?.id === item.id;

          return (
            <Card style={styles.card}>
              <Card.Content style={styles.cardContent}>
                <View style={styles.cardHeader}>
                  <Text variant="titleMedium">{formatAmount(item.amount)}</Text>
                  <Chip
                    style={{ backgroundColor: (status?.color ?? '#6b7280') + '33' }}
                    textStyle={{ color: status?.color ?? '#6b7280' }}
                  >
                    {status?.label ?? item.status}
                  </Chip>
                </View>
                <Text variant="bodyMedium">userId: {item.userId}</Text>
                <Text variant="bodySmall">
                  {item.bank_name} · {item.bank_number} · {item.bank_owner}
                </Text>
                <Text variant="bodySmall" style={styles.date}>
                  Yêu cầu lúc: {formatDate(item.request_at)}
                </Text>
                {item.success_at ? (
                  <Text variant="bodySmall" style={styles.date}>
                    Xử lý lúc: {formatDate(item.success_at)}
                  </Text>
                ) : null}

                {isPending && (
                  <View style={styles.buttonRow}>
                    <Button
                      mode="contained"
                      onPress={() => handleApprove(item.id)}
                      loading={isActing && actionLoading?.type === 'approve'}
                      disabled={!!actionLoading}
                      style={styles.buttonFlex}
                    >
                      Duyệt
                    </Button>
                    <Button
                      mode="outlined"
                      onPress={() => handleReject(item.id)}
                      loading={isActing && actionLoading?.type === 'reject'}
                      disabled={!!actionLoading}
                      style={styles.buttonFlex}
                    >
                      Từ chối
                    </Button>
                  </View>
                )}
              </Card.Content>
            </Card>
          );
        }}
      />

      <Snackbar visible={!!snackbar} onDismiss={() => setSnackbar('')} duration={3000}>
        {snackbar}
      </Snackbar>
    </View>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1 },
  filterRow: { padding: 16, paddingBottom: 0 },
  listContent: { padding: 16, gap: 12 },
  card: {},
  cardContent: { gap: 4 },
  cardHeader: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' },
  date: { opacity: 0.7 },
  buttonRow: { flexDirection: 'row', gap: 8, marginTop: 8 },
  buttonFlex: { flexGrow: 1 },
  emptyText: { textAlign: 'center', marginTop: 32, opacity: 0.6 },
});
