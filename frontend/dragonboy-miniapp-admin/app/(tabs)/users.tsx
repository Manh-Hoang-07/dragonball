import { useCallback, useMemo, useState } from 'react';
import { FlatList, StyleSheet, View } from 'react-native';
import { useFocusEffect, useRouter } from 'expo-router';
import {
  Avatar,
  Button,
  Card,
  Divider,
  HelperText,
  List,
  Searchbar,
  Snackbar,
  Text,
  TextInput,
} from 'react-native-paper';

import * as adminApi from '@/api/admin';
import * as authApi from '@/api/auth';
import { useAuth } from '@/context/AuthContext';
import { getErrorMessage } from '@/utils/getErrorMessage';

export default function UsersScreen() {
  const router = useRouter();
  const { session } = useAuth();
  const token = session?.accessToken ?? '';

  const [username, setUsername] = useState('');
  const [newRole, setNewRole] = useState('');
  const [accountLoading, setAccountLoading] = useState<'role' | 'ban' | 'unban' | null>(null);
  const [accountError, setAccountError] = useState('');
  const [snackbar, setSnackbar] = useState('');

  const [users, setUsers] = useState<authApi.UserSummary[]>([]);
  const [query, setQuery] = useState('');
  const [listLoading, setListLoading] = useState(false);
  const [listError, setListError] = useState('');

  const loadUsers = useCallback(async () => {
    if (!token) return;
    setListLoading(true);
    setListError('');
    try {
      const { data } = await authApi.getAllUser(token);
      setUsers(data.userTraVe ?? []);
    } catch (err) {
      setListError(getErrorMessage(err, 'Không tải được danh sách user'));
    } finally {
      setListLoading(false);
    }
  }, [token]);

  useFocusEffect(
    useCallback(() => {
      loadUsers();
    }, [loadUsers])
  );

  const filteredUsers = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return users;
    return users.filter(
      (u) => u.realname?.toLowerCase().includes(q) || String(u.userId).includes(q)
    );
  }, [users, query]);

  const runAccountAction = async (action: 'role' | 'ban' | 'unban') => {
    setAccountError('');
    if (!username.trim()) {
      setAccountError('Nhập tên đăng nhập (username) của user cần thao tác');
      return;
    }
    if (action === 'role' && !newRole.trim()) {
      setAccountError('Nhập role mới');
      return;
    }
    setAccountLoading(action);
    try {
      if (action === 'role') {
        await adminApi.changeRole(username.trim(), newRole.trim(), token);
        setSnackbar(`Đã đổi role của ${username.trim()} thành ${newRole.trim()}`);
      } else if (action === 'ban') {
        await adminApi.banUser(username.trim(), token);
        setSnackbar(`Đã ban ${username.trim()}`);
      } else {
        await adminApi.unbanUser(username.trim(), token);
        setSnackbar(`Đã unban ${username.trim()}`);
      }
    } catch (err) {
      setAccountError(getErrorMessage(err, 'Thao tác thất bại'));
    } finally {
      setAccountLoading(null);
    }
  };

  return (
    <View style={styles.container}>
      <FlatList
        data={filteredUsers}
        keyExtractor={(item) => String(item.userId)}
        contentContainerStyle={styles.listContent}
        ListHeaderComponent={
          <>
            <Card style={styles.card}>
              <Card.Title title="Thao tác theo username" subtitle="Đổi role / Ban / Unban" />
              <Card.Content style={styles.cardContent}>
                <TextInput
                  label="Username"
                  value={username}
                  onChangeText={setUsername}
                  autoCapitalize="none"
                  mode="outlined"
                />
                <TextInput
                  label="Role mới (chỉ cần khi đổi role)"
                  value={newRole}
                  onChangeText={setNewRole}
                  autoCapitalize="characters"
                  mode="outlined"
                />
                <HelperText type="error" visible={!!accountError}>
                  {accountError}
                </HelperText>
                <View style={styles.buttonRow}>
                  <Button
                    mode="contained"
                    onPress={() => runAccountAction('role')}
                    loading={accountLoading === 'role'}
                    disabled={!!accountLoading}
                    style={styles.buttonFlex}
                  >
                    Đổi role
                  </Button>
                  <Button
                    mode="outlined"
                    onPress={() => runAccountAction('ban')}
                    loading={accountLoading === 'ban'}
                    disabled={!!accountLoading}
                    style={styles.buttonFlex}
                  >
                    Ban
                  </Button>
                  <Button
                    mode="outlined"
                    onPress={() => runAccountAction('unban')}
                    loading={accountLoading === 'unban'}
                    disabled={!!accountLoading}
                    style={styles.buttonFlex}
                  >
                    Unban
                  </Button>
                </View>
              </Card.Content>
            </Card>

            <Text variant="titleMedium" style={styles.listTitle}>
              Danh sách user
            </Text>
            <Searchbar
              placeholder="Tìm theo tên hoặc userId"
              value={query}
              onChangeText={setQuery}
              style={styles.searchbar}
            />
            <HelperText type="error" visible={!!listError}>
              {listError}
            </HelperText>
          </>
        }
        renderItem={({ item }) => (
          <List.Item
            title={item.realname || `User #${item.userId}`}
            description={`ID: ${item.userId}`}
            left={(props) =>
              item.avatarUrl ? (
                <Avatar.Image {...props} source={{ uri: item.avatarUrl }} size={40} />
              ) : (
                <Avatar.Icon {...props} icon="account" size={40} />
              )
            }
            right={(props) => <List.Icon {...props} icon="chevron-right" />}
            onPress={() =>
              router.push({
                pathname: '/user-actions',
                params: { userId: String(item.userId), realname: item.realname },
              })
            }
          />
        )}
        ItemSeparatorComponent={Divider}
        onRefresh={loadUsers}
        refreshing={listLoading}
      />

      <Snackbar visible={!!snackbar} onDismiss={() => setSnackbar('')} duration={3000}>
        {snackbar}
      </Snackbar>
    </View>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1 },
  listContent: { padding: 16, gap: 4 },
  card: { marginBottom: 16 },
  cardContent: { gap: 8 },
  buttonRow: { flexDirection: 'row', gap: 8, flexWrap: 'wrap' },
  buttonFlex: { flexGrow: 1 },
  listTitle: { marginBottom: 8 },
  searchbar: { marginBottom: 8 },
});
