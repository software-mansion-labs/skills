let savedScrollPosition = 0;

export function saveScrollPosition(offset: number) {
  savedScrollPosition = offset;
}

export function readScrollPosition() {
  return savedScrollPosition;
}
