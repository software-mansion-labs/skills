# Worklets 0.10–0.14 with file-based modules

Use the setup guide for Worklets [0.10–0.12](https://docs.swmansion.com/react-native-worklets/docs/0.10-0.12/bundleMode/setup/), [0.13](https://docs.swmansion.com/react-native-worklets/docs/0.13/bundleMode/setup/) or [0.14](https://github.com/software-mansion/react-native-reanimated/blob/main/docs/docs-worklets/versioned_docs/version-0.14/bundleMode/setup.mdx).
Worklets writes modules under `react-native-worklets/.worklets`. The docs recommend two patches to avoid repeated reloads.
Apply both for seamless bundling and Fast Refresh. Worklets 0.15 uses a different setup.

## Check the app

Start in the workspace that builds the native bundle. Identify Expo or Community CLI from the start script and Metro
defaults. Look upward for `yarn.lock`, `package-lock.json`, `pnpm-lock.yaml`, `bun.lock` or `bun.lockb`. Use the project's
package manager and check `packageManager` or `.yarnrc.yml` for the Yarn major.

```sh
node -p "require('react-native-worklets/package.json').version"
node -p "require('react-native/package.json').version"
```

Keep the installed Worklets, React Native and Reanimated versions. Inspect the effective Babel and Metro configs before
editing. Preserve unrelated options, resolvers and serializers. If the checks below already pass, skip edits. For a
reported error, reproduce it and change only the settings involved.

## Configure one Worklet Syntax plugin

Inspect the effective `babel.config.js`, including presets. Keep the existing function or object shape and unrelated options.
Use the Babel plugin by default. Update an existing entry in place, keeping it last in `plugins`. `react-native-reanimated/plugin`
re-exports the Worklets plugin in Reanimated 4, so consolidate the two into a single Worklets entry.

Set `bundleMode: true`. The examples also set `strictGlobal: true`, which is recommended but optional. Preserve
deliberate overrides.

### Expo

Generate missing configs with `npx expo customize babel.config.js` and `npx expo customize metro.config.js`.
If `babel-preset-expo` can't be resolved, use `npx expo install babel-preset-expo` (or `pnpm add -D babel-preset-expo`
if Expo's pnpm command fails). Merge **both** opt-outs into the preset. With only `worklets: false`, Expo can still
load the plugin via Reanimated.

```js
/** @type {import('react-native-worklets/plugin').PluginOptions} */
const workletsPluginOptions = {
  bundleMode: true,
  strictGlobal: true,
};

module.exports = function (api) {
  api.cache(true);
  return {
    presets: [['babel-preset-expo', { worklets: false, reanimated: false }]],
    plugins: [['react-native-worklets/plugin', workletsPluginOptions]],
  };
};
```

### React Native Community CLI

Keep the existing presets. Put the plugin name and its typed options together in one two-element array.

```js
/** @type {import('react-native-worklets/plugin').PluginOptions} */
const workletsPluginOptions = {
  bundleMode: true,
  strictGlobal: true,
};

module.exports = {
  presets: ['module:@react-native/babel-preset'],
  plugins: [['react-native-worklets/plugin', workletsPluginOptions]],
};
```

### Oxc (Worklets 0.13–0.14 only)

If the project already uses Oxc or the user requests it, replace the Babel entry in either example with
`plugins: ['react-native-worklets/plugin-oxc/babel']`. Preserve unrelated plugins and both Expo preset opt-outs.
Oxc always enables Bundle Mode and `strictGlobal`.
It needs no options for setup. Preserve existing Oxc options, using `import('react-native-worklets/plugin-oxc').PluginOptions`
when supplying them.

### If the user wants a library inside a worklet

Merge the exact package specifiers into the chosen plugin's options, for example
`importForwarding: { moduleNames: ['my-library', 'my-library/math'] }`. Use named or default imports. Namespace imports
stay in the closure. Each runtime has its own module state. Keep libraries that load React Native on the RN Runtime and
call them with `scheduleOnRN`. For relative imports, scope `importForwarding.relativePaths` to the importing package or a
unique subdirectory. A broad entry like `src` can match dependencies too.

## Configure Metro

In `metro.config.js`, export the result of `getBundleModeMetroConfig`. Importing the helper alone has no effect.

### Expo

```js
const { getDefaultConfig } = require('expo/metro-config');
const { getBundleModeMetroConfig } = require('react-native-worklets/bundleMode');

const config = getDefaultConfig(__dirname);
module.exports = getBundleModeMetroConfig(config);
```

### React Native Community CLI

Keep the app's existing settings in `config`.

```js
const { getDefaultConfig, mergeConfig } = require('@react-native/metro-config');
const { getBundleModeMetroConfig } = require('react-native-worklets/bundleMode');

const config = {};
module.exports = getBundleModeMetroConfig(mergeConfig(getDefaultConfig(__dirname), config));
```

An existing `mergeConfig(getDefaultConfig(__dirname), bundleModeMetroConfig, config)` can stay if the project doesn't
override the Worklets settings. Prefer the function above when composing resolvers or `serializer.polyfillModuleNames`.
A later merge can replace the resolver or the entire polyfill array.

In older releases check whether `bundleMode/shims/reactNativeShim.js` requires the bare `react-native` specifier.
If another resolver like Uniwind remaps it, read `uniwind-remap-workaround.md` in this directory to avoid a startup cycle
(`Maximum call stack size exceeded` followed by `"main" has not been registered`). Skip the guard when the shim is absent.

## Select patches by installed package

Find the `metro` copy the CLI actually runs and the `metro-runtime` copy React Native loads. Check for nested dependencies.
Run `npm ls metro metro-runtime` or the project's `why` command for each. Check the real files before patching.

- `metro` patches `src/node-haste/DependencyGraph.js` to avoid `Failed to get the SHA-1` for new worklet files.
- `metro-runtime` patches `src/modules/HMRClient.js` to call `__workletsModuleProxy.propagateModuleUpdate`.
  These Worklets releases need the patch even on Metro versions with `addModuleUpdateListener`.

Use the [stable patch table](https://github.com/software-mansion/react-native-reanimated/tree/worklets-0.14-stable/packages/react-native-worklets/bundleMode/patches#patching-instructions)
for each package independently. The following entries are **patch file versions**.

| Installed version | `metro` patch | `metro-runtime` patch |
| --- | --- | --- |
| 0.87.0 | 0.87.0 | 0.87.0 |
| 0.87.1–0.87.3 | 0.87.1 | 0.87.1 |
| 0.87.4 | 0.87.1 | 0.87.4 |
| 0.88.0–0.88.1 | 0.87.1 | 0.87.1 |
| 0.88.2 | 0.87.1 | 0.88.2 |

Fetch patches from `worklets-0.14-stable`. The npm package omits them. List files for the required format and package
with the GitHub contents API, for example
[the Yarn Metro patches](https://api.github.com/repos/software-mansion/react-native-reanimated/contents/packages/react-native-worklets/bundleMode/patches/yarn/metro?ref=worklets-0.14-stable).
Use the returned filename, including any hash. For unlisted versions prefer an exact patch, otherwise test the closest
compatible patch against the actual installed files. Stop if it doesn't apply cleanly.

In this directory, read only the instructions for the project's package manager.

| Package manager | Instructions |
| --- | --- |
| Yarn 2+ | `patching-yarn-berry.md` |
| npm or Yarn 1 | `patching-patch-package.md` |
| Bun | `patching-bun.md` |
| pnpm | `patching-pnpm.md` |

Adapt the 0.84.4 example in that file. Use the selected **source** patch for downloads and the **installed** version
for package targets, locators and local patch-package filenames.
For example, with both packages at 0.88.2 download `metro+0.87.1.patch` as `patches/metro+0.88.2.patch` and
`metro-runtime+0.88.2.patch` as `patches/metro-runtime+0.88.2.patch`. Never downgrade Metro to match a patch filename.
Register patches at the workspace root. Use a fresh project-approved scratch directory for `$SCRATCH`.

## Verify the installed copies

Check that the install command succeeded before inspecting `node_modules`. From the workspace root, locate the changes
across hoisted, nested and pnpm layouts.

```sh
find node_modules -path '*/metro/src/node-haste/DependencyGraph.js' -exec grep -l react-native-worklets {} +
find node_modules -path '*/metro-runtime/src/modules/HMRClient.js' -exec grep -l propagateModuleUpdate {} +
```

Both must match the copies used by this app. If React Native resolves a nested `metro-runtime`, a root-only match
is insufficient. Recheck patch selection after Metro upgrades.

For an offline check, build a native development bundle using the project's runner and entry file. The following example uses Yarn.

```sh
yarn react-native bundle --platform android --dev true --entry-file index.js \
  --bundle-output "$SCRATCH/bundle-mode-test.js" --reset-cache
grep -c 'react-native-worklets/\.worklets' "$SCRATCH/bundle-mode-test.js"
```

On Expo use `npx expo export --platform android --dev --output-dir "$SCRATCH/export"` and examine the JavaScript output.
Expect a match for an app containing worklets. A worklet-free bundle is inconclusive.

## Verify on native

1. Confirm installation succeeded and the Metro checks above pass. Clear the transform cache after config changes.
   Use `npx expo start --clear` or `npx react-native start --reset-cache` with the project's package runner.
2. Run the app on iOS or Android. Check [`isBundleModeEnabled()`](https://docs.swmansion.com/react-native-worklets/docs/utility/isBundleModeEnabled/)
   from `react-native-worklets` on the RN Runtime. Expect `true`. Web returns `false`. Verify the native result even if
   Expo prints a Bundle Mode banner.
3. Exercise an actual worklet, including the requested import if applicable. Edit its result and check that Fast Refresh
   propagates the change. Remove any temporary probes.
4. If native execution is unavailable, report the static results and what remains unverified. Distinguish a
   successful transform from runtime and Fast Refresh verification.
