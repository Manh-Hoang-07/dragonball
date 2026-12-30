import { useEffect, useRef, useState } from 'react';
import { ScrollView, StyleSheet, View } from 'react-native';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { ActivityIndicator, Button, Chip, Divider, HelperText, Text, TextInput } from 'react-native-paper';

import * as editorApi from '@/api/editor';
import { useAuth } from '@/context/AuthContext';
import { getErrorMessage } from '@/utils/getErrorMessage';

export default function PostEditorScreen() {
  const { id: idParam } = useLocalSearchParams<{ id?: string }>();
  const isEditMode = !!idParam;
  const postId = Number(idParam);
  const router = useRouter();
  const { session } = useAuth();
  const token = session?.accessToken ?? '';
  const isAdmin = session?.role === 'ADMIN';

  const [loading, setLoading] = useState(isEditMode);
  const [loadError, setLoadError] = useState('');
  const [status, setStatus] = useState('');

  const [title, setTitle] = useState('');
  const [content, setContent] = useState('');
  const [urlAnh, setUrlAnh] = useState('');
  const [editorRealname, setEditorRealname] = useState('');

  const [saving, setSaving] = useState(false);
  const [saveError, setSaveError] = useState('');

  const [deleteArmed, setDeleteArmed] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const disarmTimer = useRef<ReturnType<typeof setTimeout> | null>(null);

  const [lockLoading, setLockLoading] = useState<'lock' | 'unlock' | null>(null);
  const [lockError, setLockError] = useState('');

  useEffect(() => {
    if (!isEditMode || !token) return;
    (async () => {
      setLoading(true);
      setLoadError('');
      try {
        const { data } = await editorApi.getPostById(postId, token);
        setTitle(data.post.title);
        setContent(data.post.content);
        setUrlAnh(data.post.url_anh);
        setEditorRealname(data.post.editor_realname);
        setStatus(data.post.status);
      } catch (err) {
        setLoadError(getErrorMessage(err, 'Không tải được bài viết'));
      } finally {
        setLoading(false);
      }
    })();
  }, [isEditMode, postId, token]);

  const isValid = title.trim() && content.trim() && (isEditMode || editorRealname.trim());

  const handleSave = async () => {
    setSaveError('');
    setSaving(true);
    try {
      if (isEditMode) {
        await editorApi.updatePost(
          { id: postId, title: title.trim(), content: content.trim(), url_anh: urlAnh.trim() },
          token
        );
      } else {
        await editorApi.createPost(
          {
            title: title.trim(),
            content: content.trim(),
            url_anh: urlAnh.trim(),
            editor_realname: editorRealname.trim(),
          },
          token
        );
      }
      router.back();
    } catch (err) {
      setSaveError(getErrorMessage(err, 'Lưu bài viết thất bại'));
    } finally {
      setSaving(false);
    }
  };

  const handleDeletePress = () => {
    if (!deleteArmed) {
      setDeleteArmed(true);
      disarmTimer.current = setTimeout(() => setDeleteArmed(false), 3000);
      return;
    }
    if (disarmTimer.current) clearTimeout(disarmTimer.current);
    (async () => {
      setDeleting(true);
      try {
        await editorApi.deletePost(postId, token);
        router.back();
      } catch (err) {
        setSaveError(getErrorMessage(err, 'Xóa bài viết thất bại'));
        setDeleting(false);
        setDeleteArmed(false);
      }
    })();
  };

  const handleLockToggle = async (action: 'lock' | 'unlock') => {
    setLockError('');
    setLockLoading(action);
    try {
      const { data } =
        action === 'lock' ? await editorApi.lockPost(postId, token) : await editorApi.unlockPost(postId, token);
      setStatus(data.post.status);
    } catch (err) {
      setLockError(getErrorMessage(err, 'Thao tác thất bại'));
    } finally {
      setLockLoading(null);
    }
  };

  if (loading) {
    return (
      <View style={styles.centerContainer}>
        <ActivityIndicator size="large" />
      </View>
    );
  }

  return (
    <ScrollView contentContainerStyle={styles.container}>
      {isEditMode && (
        <View style={styles.statusRow}>
          <Text variant="bodyMedium">Trạng thái:</Text>
          <Chip compact>{status}</Chip>
        </View>
      )}
      <HelperText type="error" visible={!!loadError}>
        {loadError}
      </HelperText>

      <TextInput label="Tiêu đề" value={title} onChangeText={setTitle} mode="outlined" style={styles.input} />
      {!isEditMode && (
        <TextInput
          label="Tên editor hiển thị"
          value={editorRealname}
          onChangeText={setEditorRealname}
          mode="outlined"
          style={styles.input}
        />
      )}
      <TextInput label="URL ảnh" value={urlAnh} onChangeText={setUrlAnh} mode="outlined" style={styles.input} />
      <TextInput
        label="Nội dung"
        value={content}
        onChangeText={setContent}
        mode="outlined"
        multiline
        numberOfLines={8}
        style={styles.input}
      />

      <HelperText type="error" visible={!!saveError}>
        {saveError}
      </HelperText>

      <Button mode="contained" onPress={handleSave} loading={saving} disabled={!isValid || saving}>
        {isEditMode ? 'Cập nhật bài viết' : 'Tạo bài viết'}
      </Button>

      {isEditMode && (
        <>
          <Divider style={styles.divider} />

          <Button
            mode="outlined"
            onPress={handleDeletePress}
            loading={deleting}
            textColor={deleteArmed ? '#ef4444' : undefined}
          >
            {deleteArmed ? 'Nhấn lần nữa để xác nhận xóa' : 'Xóa bài viết'}
          </Button>

          {isAdmin && (
            <>
              <HelperText type="error" visible={!!lockError}>
                {lockError}
              </HelperText>
              <View style={styles.buttonRow}>
                <Button
                  mode="outlined"
                  onPress={() => handleLockToggle('lock')}
                  loading={lockLoading === 'lock'}
                  disabled={!!lockLoading}
                  style={styles.buttonFlex}
                >
                  Khóa bài
                </Button>
                <Button
                  mode="outlined"
                  onPress={() => handleLockToggle('unlock')}
                  loading={lockLoading === 'unlock'}
                  disabled={!!lockLoading}
                  style={styles.buttonFlex}
                >
                  Mở khóa
                </Button>
              </View>
            </>
          )}
        </>
      )}
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  container: { padding: 16, gap: 8 },
  centerContainer: { flex: 1, alignItems: 'center', justifyContent: 'center' },
  statusRow: { flexDirection: 'row', alignItems: 'center', gap: 8, marginBottom: 8 },
  input: { marginTop: 4 },
  divider: { marginVertical: 16 },
  buttonRow: { flexDirection: 'row', gap: 8, marginTop: 8 },
  buttonFlex: { flexGrow: 1 },
});
