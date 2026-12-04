import type { NativeStackScreenProps } from '@react-navigation/native-stack';
import { Image, Pressable, StyleSheet, Text, View } from 'react-native';
import Animated, {
  Extrapolation,
  interpolate,
  useAnimatedScrollHandler,
  useAnimatedStyle,
  useSharedValue,
} from 'react-native-reanimated';
import type { RootStackParamList } from '../../App';
import { photos } from '../data/photos';

type Props = NativeStackScreenProps<RootStackParamList, 'List'>;

export function ListScreen({ navigation }: Props) {
  const scrollY = useSharedValue(0);

  const scrollHandler = useAnimatedScrollHandler({
    onScroll: (event) => {
      scrollY.value = event.contentOffset.y;
    },
  });

  const dividerStyle = useAnimatedStyle(() => ({
    opacity: interpolate(scrollY.value, [0, 24], [0, 1], Extrapolation.CLAMP),
  }));

  return (
    <View style={styles.screen}>
      <Animated.View style={[styles.divider, dividerStyle]} />
      <Animated.FlatList
        data={photos}
        numColumns={2}
        keyExtractor={(photo) => photo.id}
        contentContainerStyle={styles.content}
        columnWrapperStyle={styles.row}
        onScroll={scrollHandler}
        renderItem={({ item }) => (
          <Pressable
            style={styles.cell}
            onPress={() => navigation.navigate('Detail', { photoId: item.id })}>
            <Image source={{ uri: item.uri }} style={styles.thumbnail} />
            <Text style={styles.title}>{item.title}</Text>
          </Pressable>
        )}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1 },
  divider: { height: StyleSheet.hairlineWidth, backgroundColor: '#888' },
  content: { padding: 12, gap: 12 },
  row: { gap: 12 },
  cell: { flex: 1 },
  thumbnail: { width: '100%', aspectRatio: 1, borderRadius: 12 },
  title: { marginTop: 6, fontSize: 15, fontWeight: '600' },
});
