import { useState } from 'react';
import { Pressable, StyleSheet, Text, View } from 'react-native';
import Animated, {
  Easing,
  ReduceMotion,
  useAnimatedStyle,
  useSharedValue,
  withTiming,
} from 'react-native-reanimated';
import type { Photo } from '../data/photos';

type Props = {
  photo: Photo;
};

export function InfoCard({ photo }: Props) {
  const [visible, setVisible] = useState(false);
  const opacity = useSharedValue(0);

  const toggle = () => {
    opacity.value = withTiming(visible ? 0 : 1, {
      duration: 400,
      easing: Easing.linear,
      reduceMotion: ReduceMotion.Never,
    });
    setVisible(!visible);
  };

  const cardStyle = useAnimatedStyle(() => ({ opacity: opacity.value }));

  return (
    <View style={styles.container}>
      <Pressable style={styles.button} onPress={toggle}>
        <Text style={styles.buttonLabel}>{visible ? 'Hide info' : 'Show info'}</Text>
      </Pressable>
      <Animated.View style={[styles.card, cardStyle]}>
        <Text style={styles.title}>{photo.title}</Text>
        <Text style={styles.description}>{photo.description}</Text>
      </Animated.View>
    </View>
  );
}

const styles = StyleSheet.create({
  container: { margin: 16, gap: 12 },
  button: { alignSelf: 'flex-start', paddingVertical: 10, paddingHorizontal: 16, borderRadius: 8, backgroundColor: '#1f2937' },
  buttonLabel: { color: '#fff', fontSize: 15, fontWeight: '600' },
  card: { padding: 16, borderRadius: 16, backgroundColor: '#fff' },
  title: { fontSize: 17, fontWeight: '600' },
  description: { marginTop: 6, fontSize: 15, lineHeight: 21 },
});
