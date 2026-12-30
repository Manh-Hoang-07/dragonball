import { useState } from 'react';
import { StyleSheet, View } from 'react-native';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { Button, HelperText, Text, TextInput } from 'react-native-paper';

import * as authApi from '@/api/auth';
import { getErrorMessage } from '@/utils/getErrorMessage';

export default function ResetPasswordScreen() {
  const { username } = useLocalSearchParams<{ username: string }>();
  const router = useRouter();

  const [otp, setOtp] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const isValid = otp.length === 6 && newPassword.length >= 6 && newPassword === confirmPassword;

  const handleReset = async () => {
    setError('');
    if (newPassword !== confirmPassword) {
      setError('Mật khẩu nhập lại không khớp');
      return;
    }
    setLoading(true);
    try {
      await authApi.resetPassword({ username, otp, newPassword });
      router.replace('/(auth)/login');
    } catch (err) {
      setError(getErrorMessage(err, 'Đặt lại mật khẩu thất bại'));
    } finally {
      setLoading(false);
    }
  };

  return (
    <View style={styles.container}>
      <Text variant="headlineSmall" style={styles.title}>
        Đặt lại mật khẩu
      </Text>

      <TextInput label="Mã OTP" value={otp} onChangeText={setOtp} keyboardType="number-pad" maxLength={6} mode="outlined" style={styles.input} />
      <TextInput label="Mật khẩu mới" value={newPassword} onChangeText={setNewPassword} secureTextEntry mode="outlined" style={styles.input} />
      <TextInput label="Nhập lại mật khẩu mới" value={confirmPassword} onChangeText={setConfirmPassword} secureTextEntry mode="outlined" style={styles.input} />

      <HelperText type="error" visible={!!error}>
        {error}
      </HelperText>

      <Button mode="contained" onPress={handleReset} loading={loading} disabled={loading || !isValid}>
        Đặt lại mật khẩu
      </Button>
    </View>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, padding: 24, gap: 8, justifyContent: 'center' },
  title: { textAlign: 'center', marginBottom: 16 },
  input: { marginTop: 4 },
});
