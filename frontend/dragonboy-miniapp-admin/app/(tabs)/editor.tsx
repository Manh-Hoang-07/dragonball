import { useCallback, useState } from 'react';
import { FlatList, StyleSheet, View } from 'react-native';
import { useFocusEffect, useRouter } from 'expo-router';
import { Chip, FAB, HelperText, List, Text } from 'react-native-paper';

import * as editorApi from '@/api/editor';
import { useAuth } from '@/context/AuthContext';
import { getErrorMessage } from '@/utils/getErrorMessage';

function formatDate(value: string) {
  if (!value) return '-';
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : date.toLocaleDateString('vi-VN');
}

export default function EditorScreen() {
  const router = useRouter();
  const { session } = useAuth();
  const token = session?.accessToken ?? '';

  const [posts, setPosts] = useState<editorApi.Post[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const load = useCallback(async () => {
    if (!token) return;
    setLoading(true);
    setError('');
    try {
      const { data } = await editorApi.getAllPosts(token);
      setPosts(data.posts ?? []);
    } catch (err) {
      setError(getErrorMessage(err, 'Không tải được danh sách bài viết'));
    } finally {
      setLoading(false);
    }
  }, [token]);

  useFocusEffect(
    useCallback(() => {
      load();
    }, [load])
  );

  return (
    <View style={styles.container}>
      <HelperText type="error" visible={!!error} style={styles.errorText}>
        {error}
      </HelperText>

      <FlatList
        data={posts}
        keyExtractor={(item) => String(item.id)}
        contentContainerStyle={styles.listContent}
        onRefresh={load}
        refreshing={loading}
        ListEmptyComponent={
          !loading ? (
            <Text style={styles.emptyText} variant="bodyMedium">
              Chưa có bài viết nào
            </Text>
          ) : null
        }
        renderItem={({ item }) => (
          <List.Item
            title={item.title}
            description={`${item.editor_realname} · ${formatDate(item.create_at)}`}
            right={() => (
              <Chip compact>{item.status}</Chip>
            )}
            onPress={() =>
              router.push({ pathname: '/post-editor', params: { id: String(item.id) } })
            }
          />
        )}
      />

      <FAB
        icon="plus"
        style={styles.fab}
        onPress={() => router.push({ pathname: '/post-editor', params: {} })}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1 },
  listContent: { paddingBottom: 96 },
  errorText: { paddingHorizontal: 16 },
  emptyText: { textAlign: 'center', marginTop: 32, opacity: 0.6 },
  fab: { position: 'absolute', right: 16, bottom: 16 },
});
