import { useState } from 'react';
import { ScrollView, StyleSheet, View } from 'react-native';
import { useLocalSearchParams } from 'expo-router';
import {
  Button,
  Card,
  Divider,
  HelperText,
  SegmentedButtons,
  Snackbar,
  Text,
  TextInput,
} from 'react-native-paper';

import * as adminApi from '@/api/admin';
import { useAuth } from '@/context/AuthContext';
import { getErrorMessage } from '@/utils/getErrorMessage';
import { longToNumber } from '@/utils/longValue';

export default function UserActionsScreen() {
  const { userId: userIdParam, realname } = useLocalSearchParams<{
    userId: string;
    realname?: string;
  }>();
  const userId = Number(userIdParam);
  const { session } = useAuth();
  const token = session?.accessToken ?? '';

  const [snackbar, setSnackbar] = useState('');

  // --- balance ---
  const [balanceType, setBalanceType] = useState<adminApi.BalanceType>('vangNapTuWeb');
  const [balanceAmount, setBalanceAmount] = useState('');
  const [balanceLoading, setBalanceLoading] = useState(false);
  const [balanceError, setBalanceError] = useState('');
  const [balanceResult, setBalanceResult] = useState('');

  const submitBalance = async () => {
    setBalanceError('');
    const amount = Number(balanceAmount);
    if (!Number.isFinite(amount) || amount === 0) {
      setBalanceError('Nhập số lượng hợp lệ (khác 0)');
      return;
    }
    setBalanceLoading(true);
    try {
      const { data } = await adminApi.updateBalance(userId, balanceType, amount, token);
      setBalanceResult(
        `Vàng nạp web: ${longToNumber(data.vangNapTuWeb)} · Ngọc nạp web: ${longToNumber(data.ngocNapTuWeb)}`
      );
      setSnackbar('Cập nhật số dư thành công');
    } catch (err) {
      setBalanceError(getErrorMessage(err, 'Cập nhật số dư thất bại'));
    } finally {
      setBalanceLoading(false);
    }
  };

  // --- item ---
  const [addItemId, setAddItemId] = useState('');
  const [addItemLoading, setAddItemLoading] = useState(false);
  const [addItemError, setAddItemError] = useState('');

  const submitAddItem = async () => {
    setAddItemError('');
    const itemId = Number(addItemId);
    if (!Number.isInteger(itemId)) {
      setAddItemError('Nhập itemId hợp lệ');
      return;
    }
    setAddItemLoading(true);
    try {
      const { data } = await adminApi.addItemWeb(userId, itemId, token);
      setSnackbar(data.message || 'Đã thêm item');
      setAddItemId('');
    } catch (err) {
      setAddItemError(getErrorMessage(err, 'Thêm item thất bại'));
    } finally {
      setAddItemLoading(false);
    }
  };

  const [useItemIds, setUseItemIds] = useState('');
  const [useItemLoading, setUseItemLoading] = useState(false);
  const [useItemError, setUseItemError] = useState('');

  const submitUseItem = async () => {
    setUseItemError('');
    const itemIds = useItemIds
      .split(',')
      .map((s) => Number(s.trim()))
      .filter((n) => Number.isInteger(n));
    if (itemIds.length === 0) {
      setUseItemError('Nhập ít nhất 1 itemId, cách nhau bằng dấu phẩy');
      return;
    }
    setUseItemLoading(true);
    try {
      const { data } = await adminApi.useItemWeb(userId, itemIds, token);
      setSnackbar(`Đã dùng thành công ${data.successItemIds.length}/${itemIds.length} item`);
      setUseItemIds('');
    } catch (err) {
      setUseItemError(getErrorMessage(err, 'Dùng item thất bại'));
    } finally {
      setUseItemLoading(false);
    }
  };

  // --- de tu ---
  const [sucManh, setSucManh] = useState('');
  const [deTuLoading, setDeTuLoading] = useState(false);
  const [deTuError, setDeTuError] = useState('');

  const submitCreateDeTu = async () => {
    setDeTuError('');
    const value = Number(sucManh);
    if (!Number.isFinite(value) || value <= 0) {
      setDeTuError('Nhập sức mạnh hợp lệ');
      return;
    }
    setDeTuLoading(true);
    try {
      const { data } = await adminApi.createDeTu(userId, value, token);
      setSnackbar(data.message || 'Đã tạo đệ tử');
      setSucManh('');
    } catch (err) {
      setDeTuError(getErrorMessage(err, 'Tạo đệ tử thất bại'));
    } finally {
      setDeTuLoading(false);
    }
  };

  // --- wallet (ví) ---
  const [moneyAmount, setMoneyAmount] = useState('');
  const [moneyLoading, setMoneyLoading] = useState(false);
  const [moneyError, setMoneyError] = useState('');
  const [walletInfo, setWalletInfo] = useState('');

  const submitMoney = async () => {
    setMoneyError('');
    const amount = Number(moneyAmount);
    if (!Number.isFinite(amount) || amount === 0) {
      setMoneyError('Nhập số tiền hợp lệ (khác 0, có thể âm)');
      return;
    }
    setMoneyLoading(true);
    try {
      const { data } = await adminApi.updateMoney(userId, amount, token);
      if (data.pay) setWalletInfo(`Số dư ví: ${data.pay.tien} · Trạng thái: ${data.pay.status}`);
      setSnackbar(data.message || 'Cập nhật ví thành công');
      setMoneyAmount('');
    } catch (err) {
      setMoneyError(getErrorMessage(err, 'Cập nhật ví thất bại'));
    } finally {
      setMoneyLoading(false);
    }
  };

  const [walletStatusLoading, setWalletStatusLoading] = useState<adminApi.WalletStatus | null>(
    null
  );
  const [walletStatusError, setWalletStatusError] = useState('');

  const submitWalletStatus = async (status: adminApi.WalletStatus) => {
    setWalletStatusError('');
    setWalletStatusLoading(status);
    try {
      const { data } = await adminApi.updateWalletStatus(userId, status, token);
      if (data.pay) setWalletInfo(`Số dư ví: ${data.pay.tien} · Trạng thái: ${data.pay.status}`);
      setSnackbar(data.message || 'Cập nhật trạng thái ví thành công');
    } catch (err) {
      setWalletStatusError(getErrorMessage(err, 'Cập nhật trạng thái ví thất bại'));
    } finally {
      setWalletStatusLoading(null);
    }
  };

  return (
    <ScrollView contentContainerStyle={styles.container}>
      <Text variant="headlineSmall">{realname || `User #${userId}`}</Text>
      <Text variant="bodyMedium" style={styles.subtitle}>
        userId: {userId}
      </Text>

      <Card style={styles.card}>
        <Card.Title title="Số dư (nạp từ web)" />
        <Card.Content style={styles.cardContent}>
          <SegmentedButtons
            value={balanceType}
            onValueChange={(v) => setBalanceType(v as adminApi.BalanceType)}
            buttons={[
              { value: 'vangNapTuWeb', label: 'Vàng' },
              { value: 'ngocNapTuWeb', label: 'Ngọc' },
            ]}
          />
          <TextInput
            label="Số lượng (âm để trừ)"
            value={balanceAmount}
            onChangeText={setBalanceAmount}
            keyboardType="numbers-and-punctuation"
            mode="outlined"
          />
          <HelperText type="error" visible={!!balanceError}>
            {balanceError}
          </HelperText>
          {!!balanceResult && <Text variant="bodySmall">{balanceResult}</Text>}
          <Button mode="contained" onPress={submitBalance} loading={balanceLoading}>
            Cập nhật số dư
          </Button>
        </Card.Content>
      </Card>

      <Card style={styles.card}>
        <Card.Title title="Vật phẩm web" />
        <Card.Content style={styles.cardContent}>
          <TextInput
            label="Thêm item - itemId"
            value={addItemId}
            onChangeText={setAddItemId}
            keyboardType="number-pad"
            mode="outlined"
          />
          <HelperText type="error" visible={!!addItemError}>
            {addItemError}
          </HelperText>
          <Button mode="contained" onPress={submitAddItem} loading={addItemLoading}>
            Thêm item
          </Button>

          <Divider style={styles.divider} />

          <TextInput
            label="Dùng item - itemId (cách nhau bằng dấu phẩy)"
            value={useItemIds}
            onChangeText={setUseItemIds}
            mode="outlined"
          />
          <HelperText type="error" visible={!!useItemError}>
            {useItemError}
          </HelperText>
          <Button mode="outlined" onPress={submitUseItem} loading={useItemLoading}>
            Dùng item
          </Button>
        </Card.Content>
      </Card>

      <Card style={styles.card}>
        <Card.Title title="Đệ tử" />
        <Card.Content style={styles.cardContent}>
          <TextInput
            label="Sức mạnh đệ tử"
            value={sucManh}
            onChangeText={setSucManh}
            keyboardType="number-pad"
            mode="outlined"
          />
          <HelperText type="error" visible={!!deTuError}>
            {deTuError}
          </HelperText>
          <Button mode="contained" onPress={submitCreateDeTu} loading={deTuLoading}>
            Tạo đệ tử
          </Button>
        </Card.Content>
      </Card>

      <Card style={styles.card}>
        <Card.Title title="Ví (pay-service)" />
        <Card.Content style={styles.cardContent}>
          {!!walletInfo && <Text variant="bodySmall">{walletInfo}</Text>}
          <TextInput
            label="Số tiền thay đổi (âm/dương)"
            value={moneyAmount}
            onChangeText={setMoneyAmount}
            keyboardType="numbers-and-punctuation"
            mode="outlined"
          />
          <HelperText type="error" visible={!!moneyError}>
            {moneyError}
          </HelperText>
          <Button mode="contained" onPress={submitMoney} loading={moneyLoading}>
            Cập nhật số tiền
          </Button>

          <Divider style={styles.divider} />

          <HelperText type="error" visible={!!walletStatusError}>
            {walletStatusError}
          </HelperText>
          <View style={styles.buttonRow}>
            <Button
              mode="outlined"
              onPress={() => submitWalletStatus('open')}
              loading={walletStatusLoading === 'open'}
              disabled={!!walletStatusLoading}
              style={styles.buttonFlex}
            >
              Mở ví
            </Button>
            <Button
              mode="outlined"
              onPress={() => submitWalletStatus('locked')}
              loading={walletStatusLoading === 'locked'}
              disabled={!!walletStatusLoading}
              style={styles.buttonFlex}
            >
              Khóa ví
            </Button>
          </View>
        </Card.Content>
      </Card>

      <Snackbar visible={!!snackbar} onDismiss={() => setSnackbar('')} duration={3000}>
        {snackbar}
      </Snackbar>
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  container: { padding: 16, gap: 4 },
  subtitle: { opacity: 0.7, marginBottom: 12 },
  card: { marginBottom: 16 },
  cardContent: { gap: 8 },
  divider: { marginVertical: 8 },
  buttonRow: { flexDirection: 'row', gap: 8 },
  buttonFlex: { flexGrow: 1 },
});
