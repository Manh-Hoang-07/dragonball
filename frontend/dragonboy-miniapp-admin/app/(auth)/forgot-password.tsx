import { useState } from 'react';
import { StyleSheet, View } from 'react-native';
import { useRouter } from 'expo-router';
import { Button, HelperText, Text, TextInput } from 'react-native-paper';

import * as authApi from '@/api/auth';
import { getErrorMessage } from '@/utils/getErrorMessage';

export default function ForgotPasswordScreen() {
  const router = useRouter();

  const [username, setUsername] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const handleRequestOtp = async () => {
    setError('');
    setLoading(true);
    try {
      await authApi.requestResetPassword({ username: username.trim() });
      router.push({ pathname: '/(auth)/reset-password', params: { username: username.trim() } });
    } catch (err) {
      setError(getErrorMessage(err, 'Không thể gửi OTP, kiểm tra lại tên đăng nhập'));
    } finally {
      setLoading(false);
    }
  };

  return (
    <View style={styles.container}>
      <Text variant="headlineSmall" style={styles.title}>
        Quên mật khẩu
      </Text>
      <Text variant="bodyMedium" style={styles.subtitle}>
        Nhập tên đăng nhập để nhận mã OTP đặt lại mật khẩu qua email
      </Text>

      <TextInput
        label="Tên đăng nhập"
        value={username}
        onChangeText={setUsername}
        autoCapitalize="none"
        mode="outlined"
        style={styles.input}
      />

      <HelperText type="error" visible={!!error}>
        {error}
      </HelperText>

      <Button mode="contained" onPress={handleRequestOtp} loading={loading} disabled={loading || !username}>
        Gửi mã OTP
      </Button>
    </View>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, padding: 24, gap: 8, justifyContent: 'center' },
  title: { textAlign: 'center' },
  subtitle: { textAlign: 'center', marginBottom: 16, opacity: 0.7 },
  input: { marginTop: 4 },
});
