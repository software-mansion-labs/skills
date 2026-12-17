#!/usr/bin/env bash
set -euo pipefail

FIXTURE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
INSTALLED_PACKAGES=(react-native-reanimated react-native-worklets)

main() {
  local package_variant="$1"
  cp -R "$FIXTURE_DIR/app/." .
  cp "$FIXTURE_DIR/packages/$package_variant.json" package.json
  local name
  for name in "${INSTALLED_PACKAGES[@]}"; do
    install_pinned_package "$name"
  done
}

install_pinned_package() {
  local name="$1"
  local version
  version="$(pinned_version "$name")"
  if [[ -z "$version" ]]; then
    return
  fi
  local tarball
  tarball="$(npm pack --silent --pack-destination "$TMPDIR" "$name@$version")"
  mkdir -p "node_modules/$name"
  tar -xzf "$TMPDIR/$tarball" -C "node_modules/$name" --strip-components=1
}

pinned_version() {
  node -p "require('./package.json').dependencies['$1'] ?? ''"
}

main "$@"
