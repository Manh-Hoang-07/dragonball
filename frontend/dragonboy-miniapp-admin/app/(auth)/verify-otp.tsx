import { useState } from 'react';
import { StyleSheet, View } from 'react-native';
import { useLocalSearchParams } from 'expo-router';
import { Button, HelperText, Text, TextInput } from 'react-native-paper';

import * as authApi from '@/api/auth';
import { useAuth } from '@/context/AuthContext';
import { getErrorMessage } from '@/utils/getErrorMessage';

export default function VerifyOtpScreen() {
  const { sessionId, username } = useLocalSearchParams<{ sessionId: string; username?: string }>();
  const { signIn } = useAuth();

  const [otp, setOtp] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const handleVerify = async () => {
    setError('');
    setLoading(true);
    try {
      const { data } = await authApi.verifyOtp({ sessionId, otp });
      await signIn(data);
    } catch (err) {
      setError(getErrorMessage(err, 'Mã OTP không hợp lệ'));
    } finally {
      setLoading(false);
    }
  };

  return (
    <View style={styles.container}>
      <Text variant="headlineSmall" style={styles.title}>
        Xác thực OTP
      </Text>
      <Text variant="bodyMedium" style={styles.subtitle}>
        Mã OTP đã được gửi đến email của tài khoản {username}
      </Text>

      <TextInput
        label="Mã OTP"
        value={otp}
        onChangeText={setOtp}
        keyboardType="number-pad"
        maxLength={6}
        mode="outlined"
        style={styles.input}
      />

      <HelperText type="error" visible={!!error}>
        {error}
      </HelperText>

      <Button mode="contained" onPress={handleVerify} loading={loading} disabled={loading || otp.length !== 6}>
        Xác nhận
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
