export type Photo = {
  id: string;
  title: string;
  description: string;
  uri: string;
};

export const photos: Photo[] = [
  { id: '1', title: 'Harbour', description: 'Boats at the pier in the morning.', uri: 'https://picsum.photos/id/1011/800/800' },
  { id: '2', title: 'Forest', description: 'A path between tall trees.', uri: 'https://picsum.photos/id/1015/800/800' },
  { id: '3', title: 'Mountain', description: 'Snow on the north side.', uri: 'https://picsum.photos/id/1018/800/800' },
  { id: '4', title: 'Lake', description: 'Still water before sunrise.', uri: 'https://picsum.photos/id/1019/800/800' },
  { id: '5', title: 'Bridge', description: 'Steel bridge in the fog.', uri: 'https://picsum.photos/id/1031/800/800' },
  { id: '6', title: 'Desert', description: 'Dunes in the afternoon.', uri: 'https://picsum.photos/id/1036/800/800' },
];

export function findPhoto(id: string): Photo | undefined {
  return photos.find((photo) => photo.id === id);
}
