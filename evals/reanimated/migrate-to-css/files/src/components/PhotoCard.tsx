import { useEffect } from 'react';
import { Image, StyleSheet } from 'react-native';
import { GestureDetector, usePanGesture } from 'react-native-gesture-handler';
import Animated, {
  Easing,
  ReduceMotion,
  useAnimatedStyle,
  useSharedValue,
  withSpring,
  withTiming,
} from 'react-native-reanimated';
import type { Photo } from '../data/photos';

type Props = {
  photo: Photo;
};

export function PhotoCard({ photo }: Props) {
  const offsetX = useSharedValue(0);
  const offsetY = useSharedValue(0);

  const pan = usePanGesture({
    onUpdate: (event) => {
      offsetX.value += event.changeX;
      offsetY.value += event.changeY;
    },
    onDeactivate: () => {
      offsetX.value = withSpring(0, { reduceMotion: ReduceMotion.Never });
      offsetY.value = withSpring(0, { reduceMotion: ReduceMotion.Never });
    },
  });

  const cardStyle = useAnimatedStyle(() => ({
    transform: [{ translateX: offsetX.value }, { translateY: offsetY.value }],
  }));

  return (
    <GestureDetector gesture={pan}>
      <Animated.View style={[styles.card, cardStyle]}>
        <Image source={{ uri: photo.uri }} style={styles.photo} />
        <Caption title={photo.title} />
      </Animated.View>
    </GestureDetector>
  );
}

function Caption({ title }: { title: string }) {
  const opacity = useSharedValue(0);

  useEffect(() => {
    opacity.value = withTiming(1, {
      duration: 250,
      easing: Easing.linear,
      reduceMotion: ReduceMotion.Never,
    });
  }, [opacity]);

  const captionStyle = useAnimatedStyle(() => ({ opacity: opacity.value }));

  return <Animated.Text style={[styles.caption, captionStyle]}>{title}</Animated.Text>;
}

const styles = StyleSheet.create({
  card: { margin: 16, borderRadius: 16, overflow: 'hidden', backgroundColor: '#fff' },
  photo: { width: '100%', aspectRatio: 1 },
  caption: { padding: 12, fontSize: 17, fontWeight: '600' },
});
