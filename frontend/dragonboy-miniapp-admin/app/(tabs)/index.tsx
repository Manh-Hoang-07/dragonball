import { StyleSheet, View } from 'react-native';
import { Avatar, Button, Card, Text } from 'react-native-paper';

import { useAuth } from '@/context/AuthContext';

export default function HomeScreen() {
  const { session, signOut } = useAuth();

  return (
    <View style={styles.container}>
      <Card style={styles.card}>
        <Card.Title
          title="Đã đăng nhập"
          subtitle={`Auth ID: ${session?.authId ?? '-'}`}
          left={(props) => <Avatar.Icon {...props} icon="shield-account" />}
        />
        <Card.Content>
          <Text variant="bodyMedium">
            Các module quản trị (user, cashier, editor, game data...) sẽ được thêm ở các nhánh tiếp
            theo.
          </Text>
        </Card.Content>
        <Card.Actions>
          <Button mode="outlined" onPress={() => signOut()}>
            Đăng xuất
          </Button>
        </Card.Actions>
      </Card>
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    padding: 16,
    justifyContent: 'center',
  },
  card: {
    width: '100%',
  },
});
