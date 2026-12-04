import type { NativeStackScreenProps } from '@react-navigation/native-stack';
import { FlatList, Image, Pressable, StyleSheet, Text } from 'react-native';
import type { RootStackParamList } from '../../App';
import { photos } from '../data/photos';

type Props = NativeStackScreenProps<RootStackParamList, 'List'>;

export function ListScreen({ navigation }: Props) {
  return (
    <FlatList
      data={photos}
      numColumns={2}
      keyExtractor={(photo) => photo.id}
      contentContainerStyle={styles.content}
      columnWrapperStyle={styles.row}
      renderItem={({ item }) => (
        <Pressable
          style={styles.cell}
          onPress={() => navigation.navigate('Detail', { photoId: item.id })}>
          <Image source={{ uri: item.uri }} style={styles.thumbnail} />
          <Text style={styles.title}>{item.title}</Text>
        </Pressable>
      )}
    />
  );
}

const styles = StyleSheet.create({
  content: { padding: 12, gap: 12 },
  row: { gap: 12 },
  cell: { flex: 1 },
  thumbnail: { width: '100%', aspectRatio: 1, borderRadius: 12 },
  title: { marginTop: 6, fontSize: 15, fontWeight: '600' },
});
