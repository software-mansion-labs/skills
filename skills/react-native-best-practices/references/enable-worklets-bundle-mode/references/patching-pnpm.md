# Worklets 0.10–0.14 Metro patches — pnpm

Applies the metro + metro-runtime Bundle Mode patches with pnpm's native patching (https://pnpm.io/cli/patch). Uses the
**patch-package-format** patch files.

Use a fresh scratch directory for `$SCRATCH`. The edit directories below must not exist yet. The patches contain
`a/node_modules/{pkg}/` paths. Strip those three components with `patch -p3` to apply them inside the package.
Verify both resolved copies as described in the pre-0.15 guide.

```bash
BASE=https://raw.githubusercontent.com/software-mansion/react-native-reanimated/worklets-0.14-stable/packages/react-native-worklets/bundleMode/patches
```

Find your installed versions (`pnpm why metro`, `pnpm why metro-runtime`), then use each installed version in `pnpm patch` and the
corresponding patch version from the pre-0.15 guide in the download URL.

```bash
pnpm patch metro@0.84.4 --edit-dir="$SCRATCH/metro-patch"
curl -fsSL "$BASE/patch-package/metro/metro%2B0.84.4.patch" | patch -p3 -d "$SCRATCH/metro-patch"
pnpm patch-commit "$SCRATCH/metro-patch"
```

```bash
pnpm patch metro-runtime@0.84.4 --edit-dir="$SCRATCH/metro-runtime-patch"
curl -fsSL "$BASE/patch-package/metro-runtime/metro-runtime%2B0.84.4.patch" | patch -p3 -d "$SCRATCH/metro-runtime-patch"
pnpm patch-commit "$SCRATCH/metro-runtime-patch"
```

`pnpm patch-commit` writes a package-relative patch under `patches/` and registers it in `patchedDependencies` in
`pnpm-workspace.yaml` or `pnpm.patchedDependencies` in `package.json`, so it re-applies on every install.
Keep the generated patch in the project. The downloaded file still has the wrong path prefixes for pnpm.
Clean up the `--edit-dir` temp directories afterwards.
