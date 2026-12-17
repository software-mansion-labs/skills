import type { NativeStackScreenProps } from '@react-navigation/native-stack';
import { Image, Pressable, ScrollView, Share, StyleSheet, Text } from 'react-native';
import type { RootStackParamList } from '../../App';
import { findPhoto } from '../data/photos';

type Props = NativeStackScreenProps<RootStackParamList, 'Detail'>;

export function DetailScreen({ route }: Props) {
  const photo = findPhoto(route.params.photoId);

  if (!photo) {
    return <Text style={styles.missing}>Photo not found.</Text>;
  }

  return (
    <ScrollView contentContainerStyle={styles.content}>
      <Image source={{ uri: photo.uri }} style={styles.photo} />
      <Text style={styles.title}>{photo.title}</Text>
      <Text style={styles.description}>{photo.description}</Text>
      <Pressable
        style={styles.shareButton}
        onPress={() => Share.share({ message: `${photo.title}: ${photo.uri}` })}>
        <Text style={styles.shareLabel}>Share</Text>
      </Pressable>
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  content: { paddingBottom: 24 },
  photo: { width: '100%', aspectRatio: 1 },
  title: { marginTop: 16, marginHorizontal: 16, fontSize: 24, fontWeight: '700' },
  description: { marginTop: 8, marginHorizontal: 16, fontSize: 16, lineHeight: 22 },
  shareButton: {
    alignSelf: 'flex-start',
    marginTop: 16,
    marginHorizontal: 16,
    paddingVertical: 10,
    paddingHorizontal: 20,
    borderRadius: 8,
    backgroundColor: '#1f6feb',
  },
  shareLabel: { color: '#ffffff', fontSize: 16, fontWeight: '600' },
  missing: { margin: 16, fontSize: 16 },
});
