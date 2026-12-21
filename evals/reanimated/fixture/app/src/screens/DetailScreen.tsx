import type { NativeStackScreenProps } from '@react-navigation/native-stack';
import { Image, ScrollView, StyleSheet, Text } from 'react-native';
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
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  content: { paddingBottom: 24 },
  photo: { width: '100%', aspectRatio: 1 },
  title: { marginTop: 16, marginHorizontal: 16, fontSize: 24, fontWeight: '700' },
  description: { marginTop: 8, marginHorizontal: 16, fontSize: 16, lineHeight: 22 },
  missing: { margin: 16, fontSize: 16 },
});
