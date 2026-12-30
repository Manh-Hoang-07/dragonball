import { useState } from 'react';
import { Image, KeyboardAvoidingView, Platform, ScrollView, StyleSheet, View } from 'react-native';
import { Link, useRouter } from 'expo-router';
import { Button, Divider, HelperText, Text, TextInput } from 'react-native-paper';

import * as authApi from '@/api/auth';
import { useGoogleAuth } from '@/hooks/use-google-auth';
import { useAuth } from '@/context/AuthContext';
import { getErrorMessage } from '@/utils/getErrorMessage';

export default function LoginScreen() {
  const router = useRouter();
  const { signIn } = useAuth();
  const { isConfigured: isGoogleConfigured, request, promptAsync } = useGoogleAuth();

  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [secure, setSecure] = useState(true);
  const [loading, setLoading] = useState(false);
  const [googleLoading, setGoogleLoading] = useState(false);
  const [error, setError] = useState('');

  const handleLogin = async () => {
    setError('');
    setLoading(true);
    try {
      const { data } = await authApi.login({ username: username.trim(), password });
      router.push({
        pathname: '/(auth)/verify-otp',
        params: { sessionId: data.sessionId, username: username.trim() },
      });
    } catch (err) {
      setError(getErrorMessage(err, 'Đăng nhập thất bại, kiểm tra lại tài khoản/mật khẩu'));
    } finally {
      setLoading(false);
    }
  };

  const handleGoogleLogin = async () => {
    setError('');
    setGoogleLoading(true);
    try {
      const result = await promptAsync();
      if (result.type !== 'success') return;
      const idToken = result.params.id_token;
      const { data } = await authApi.loginWithGoogle(idToken);
      await signIn(data);
    } catch (err) {
      setError(getErrorMessage(err, 'Đăng nhập Google thất bại'));
    } finally {
      setGoogleLoading(false);
    }
  };

  return (
    <KeyboardAvoidingView
      style={styles.flex}
      behavior={Platform.OS === 'ios' ? 'padding' : undefined}
    >
      <ScrollView contentContainerStyle={styles.container} keyboardShouldPersistTaps="handled">
        <Image source={require('@/assets/images/icon.png')} style={styles.logo} />
        <Text variant="headlineMedium" style={styles.title}>
          Dragonboy Admin
        </Text>

        <TextInput
          label="Tên đăng nhập"
          value={username}
          onChangeText={setUsername}
          autoCapitalize="none"
          mode="outlined"
          style={styles.input}
        />
        <TextInput
          label="Mật khẩu"
          value={password}
          onChangeText={setPassword}
          secureTextEntry={secure}
          mode="outlined"
          style={styles.input}
          right={<TextInput.Icon icon={secure ? 'eye' : 'eye-off'} onPress={() => setSecure(!secure)} />}
        />

        <HelperText type="error" visible={!!error}>
          {error}
        </HelperText>

        <Button mode="contained" onPress={handleLogin} loading={loading} disabled={loading || !username || !password}>
          Đăng nhập
        </Button>

        <View style={styles.linksRow}>
          <Link href="/(auth)/forgot-password">
            <Text variant="bodyMedium">Quên mật khẩu?</Text>
          </Link>
          <Link href="/(auth)/register">
            <Text variant="bodyMedium">Tạo tài khoản</Text>
          </Link>
        </View>

        <Divider style={styles.divider} />

        <Button
          mode="outlined"
          icon="google"
          onPress={handleGoogleLogin}
          loading={googleLoading}
          disabled={!isGoogleConfigured || !request || googleLoading}
        >
          Đăng nhập bằng Google
        </Button>
        {!isGoogleConfigured && (
          <HelperText type="info" visible>
            Google Client ID chưa được cấu hình trong .env
          </HelperText>
        )}
      </ScrollView>
    </KeyboardAvoidingView>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  container: {
    flexGrow: 1,
    justifyContent: 'center',
    padding: 24,
    gap: 8,
  },
  logo: {
    width: 72,
    height: 72,
    alignSelf: 'center',
    marginBottom: 8,
  },
  title: {
    textAlign: 'center',
    marginBottom: 24,
  },
  input: {
    marginTop: 4,
  },
  linksRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    marginTop: 12,
  },
  divider: {
    marginVertical: 20,
  },
});
