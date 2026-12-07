# Bundle Mode metro patches — bun

Applies the metro + metro-runtime Bundle Mode patches with bun's native patching (works with monorepos and
`linker=isolated`). Uses the **patch-package-format** patch files.

Show these commands to the user and run them only after the user says yes (step 3 of the skill).

In non-interactive shells `bun` may not be on PATH (it typically lives at `~/.bun/bin/bun`) — a patch attempt can then
silently no-op. Verify `command -v bun` (or use the full path) before starting.

Find your installed versions with `bun why metro --top` and `bun why metro-runtime --top`. Download both files into a
throwaway directory (substitute the version; `%2B` is the URL-encoded `+` in the file name):

```bash
RAW=https://raw.githubusercontent.com/software-mansion/react-native-reanimated/main/packages/react-native-worklets/bundleMode/patches
mkdir -p .bundle-mode-tmp
curl -fsSL -o .bundle-mode-tmp/metro.patch "$RAW/patch-package/metro/metro%2B0.84.4.patch"
curl -fsSL -o .bundle-mode-tmp/metro-runtime.patch "$RAW/patch-package/metro-runtime/metro-runtime%2B0.84.4.patch"
```

Then apply and commit each patch:

```bash
bun patch metro
git apply .bundle-mode-tmp/metro.patch
bun patch --commit 'node_modules/metro'
```

```bash
bun patch metro-runtime
git apply .bundle-mode-tmp/metro-runtime.patch
bun patch --commit 'node_modules/metro-runtime'
```

`bun patch --commit` records the patch in `patchedDependencies` in `package.json` so it re-applies on installs. Delete
`.bundle-mode-tmp/` when done.
