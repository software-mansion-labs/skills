# Worklets 0.10–0.14 with file-based modules

Use the setup guide for Worklets [0.10–0.12](https://docs.swmansion.com/react-native-worklets/docs/0.10-0.12/bundleMode/setup/), [0.13](https://docs.swmansion.com/react-native-worklets/docs/0.13/bundleMode/setup/) or [0.14](https://github.com/software-mansion/react-native-reanimated/blob/main/docs/docs-worklets/versioned_docs/version-0.14/bundleMode/setup.mdx).
Worklets writes modules under `react-native-worklets/.worklets`. The docs recommend two patches to avoid repeated reloads.
Apply both for seamless bundling and Fast Refresh. Worklets 0.15 uses a different setup.

## Configure the plugin and Metro

Use the shared Babel setup with `bundleMode: true`. Also set `strictGlobal: true` unless the app deliberately overrides
it. This is recommended and optional in these releases. Oxc is available from Worklets 0.13 and needs neither option.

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
If another resolver like Uniwind remaps it, use the Uniwind reference in the skill to avoid a startup cycle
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

Read only the matching package-manager reference from the skill. Replace its 0.84.4 example with the selected **source**
patch for downloads and the **installed** version for package targets, locators and local patch-package filenames.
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

For an offline check, build a native development bundle using the project's runner and entry file. For example, with Yarn:

```sh
yarn react-native bundle --platform android --dev true --entry-file index.js \
  --bundle-output "$SCRATCH/bundle-mode-test.js" --reset-cache
grep -c 'react-native-worklets/\.worklets' "$SCRATCH/bundle-mode-test.js"
```

On Expo use `npx expo export --platform android --dev --output-dir "$SCRATCH/export"` and examine the JavaScript output.
Expect a match for an app containing worklets. A worklet-free bundle is inconclusive. Return to the skill's native checks.
