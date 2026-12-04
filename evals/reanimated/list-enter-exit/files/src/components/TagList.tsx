import { useState } from 'react';
import { Pressable, StyleSheet, Text, View } from 'react-native';

const SUGGESTED_TAGS = ['Nature', 'Travel', 'Morning', 'Water', 'City', 'Quiet'];

export function TagList() {
  const [tags, setTags] = useState<string[]>(['Nature']);
  const nextTag = SUGGESTED_TAGS.find((tag) => !tags.includes(tag));

  return (
    <View style={styles.list}>
      {tags.map((tag) => (
        <Pressable
          key={tag}
          style={styles.tag}
          onPress={() => setTags(tags.filter((other) => other !== tag))}>
          <Text style={styles.label}>{tag} ×</Text>
        </Pressable>
      ))}
      {nextTag && (
        <Pressable style={styles.addButton} onPress={() => setTags([...tags, nextTag])}>
          <Text style={styles.label}>+ Add tag</Text>
        </Pressable>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  list: { flexDirection: 'row', flexWrap: 'wrap', gap: 8, margin: 16 },
  tag: { paddingVertical: 6, paddingHorizontal: 12, borderRadius: 16, backgroundColor: '#e4e4e7' },
  addButton: { paddingVertical: 6, paddingHorizontal: 12, borderRadius: 16, borderWidth: 1, borderColor: '#a1a1aa' },
  label: { fontSize: 14 },
});
