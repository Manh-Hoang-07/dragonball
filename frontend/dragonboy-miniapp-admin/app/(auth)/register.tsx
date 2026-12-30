import { useState } from 'react';
import { KeyboardAvoidingView, Platform, ScrollView, StyleSheet } from 'react-native';
import { useRouter } from 'expo-router';
import { Button, HelperText, Text, TextInput } from 'react-native-paper';

import * as authApi from '@/api/auth';
import { getErrorMessage } from '@/utils/getErrorMessage';

export default function RegisterScreen() {
  const router = useRouter();

  const [username, setUsername] = useState('');
  const [realname, setRealname] = useState('');
  const [email, setEmail] = useState('');
  const [gameName, setGameName] = useState('');
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const isValid =
    username && realname && email && gameName && password.length >= 6 && password === confirmPassword;

  const handleRegister = async () => {
    setError('');
    if (password !== confirmPassword) {
      setError('Mật khẩu nhập lại không khớp');
      return;
    }
    setLoading(true);
    try {
      await authApi.register({
        username: username.trim(),
        realname: realname.trim(),
        email: email.trim(),
        gameName: gameName.trim(),
        password,
      });
      router.replace({ pathname: '/(auth)/login', params: { registered: '1' } });
    } catch (err) {
      setError(getErrorMessage(err, 'Đăng ký thất bại'));
    } finally {
      setLoading(false);
    }
  };

  return (
    <KeyboardAvoidingView style={styles.flex} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
      <ScrollView contentContainerStyle={styles.container} keyboardShouldPersistTaps="handled">
        <Text variant="headlineSmall" style={styles.title}>
          Tạo tài khoản mới
        </Text>

        <TextInput label="Tên đăng nhập" value={username} onChangeText={setUsername} autoCapitalize="none" mode="outlined" style={styles.input} />
        <TextInput label="Tên hiển thị" value={realname} onChangeText={setRealname} mode="outlined" style={styles.input} />
        <TextInput label="Email" value={email} onChangeText={setEmail} autoCapitalize="none" keyboardType="email-address" mode="outlined" style={styles.input} />
        <TextInput label="Tên nhân vật trong game" value={gameName} onChangeText={setGameName} mode="outlined" style={styles.input} />
        <TextInput label="Mật khẩu" value={password} onChangeText={setPassword} secureTextEntry mode="outlined" style={styles.input} />
        <TextInput label="Nhập lại mật khẩu" value={confirmPassword} onChangeText={setConfirmPassword} secureTextEntry mode="outlined" style={styles.input} />

        <HelperText type="error" visible={!!error}>
          {error}
        </HelperText>

        <Button mode="contained" onPress={handleRegister} loading={loading} disabled={loading || !isValid}>
          Đăng ký
        </Button>
      </ScrollView>
    </KeyboardAvoidingView>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  container: { flexGrow: 1, padding: 24, gap: 8 },
  title: { textAlign: 'center', marginBottom: 16 },
  input: { marginTop: 4 },
});
