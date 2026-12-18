# Worklets 0.15 with Metro virtual modules

Follow the [0.15 setup](https://github.com/software-mansion/react-native-reanimated/blob/93ba8fda3a9c0cec29ec79bc845879f0f5a02878/docs/docs-worklets/docs/bundleMode/setup.mdx).
Babel and Oxc emit `metro:inline` dependencies. Metro turns them into virtual modules. **Apply no patches** to enable
Bundle Mode, including for Fast Refresh or development bytecode.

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

If an early 0.15 nightly still generates files under `.worklets`, check its build and matching docs before removing
any patches. This guide applies to builds that use virtual modules.

## Check dependencies and migrate

1. Inspect the installed Worklets peer dependencies and the Metro packages resolved by the app's CLI. Worklets 0.15
   requires `metro >=0.87.4` and a transformer that supports virtual modules. Check all copies with `npm ls metro metro-runtime`
   or the package manager's `why` command for each package. Add `metro` as a direct app dependency at the version the CLI uses.
   If a dependency still loads an older Metro, upgrade that dependency within the app's supported range or remove the
   stale override. Stop and report an incompatible toolchain if this would require changing React Native.
2. On upgrades, remove the old Bundle Mode changes to `metro` (file indexing) and `metro-runtime` (update forwarding).
   Check workspace-root Yarn `patch:` entries in `resolutions`, pnpm or Bun `patchedDependencies`, and `patch-package` files including
   nested copies. Remove only the relevant registrations and patches. Retain unrelated hunks, scripts and patches needed by
   other workspaces. Reinstall with the project's package manager and check the lockfile and installed copies.
3. For **Fast Refresh**, check that the resolved `metro-runtime` provides `HMRClient.addModuleUpdateListener`.
   Metro 0.87.4 and 0.88.2 or newer support it. With 0.88.0 or 0.88.1, update `metro` and `metro-runtime` together to a
   compatible 0.88.2 or later. If blocked, reload after editing worklets. This limitation affects Fast Refresh only.

## Configure one Worklet Syntax plugin

Inspect the effective `babel.config.js`, including presets. Keep the existing function or object shape and unrelated options.
Use the Babel plugin by default. Update an existing entry in place, keeping it last in `plugins`. `react-native-reanimated/plugin`
re-exports the Worklets plugin in Reanimated 4, so consolidate the two into a single Worklets entry.

Babel needs only `bundleMode: true`. In Worklets 0.15, [`strictGlobal` defaults to `true` in Bundle Mode](https://github.com/software-mansion/react-native-reanimated/blob/93ba8fda3a9c0cec29ec79bc845879f0f5a02878/packages/react-native-worklets/plugin/src/utils.ts#L31-L33).
Some nightlies still capture globals unless you set `strictGlobal: true` explicitly. Preserve deliberate overrides.

### Expo

Generate missing configs with `npx expo customize babel.config.js` and `npx expo customize metro.config.js`.
If `babel-preset-expo` can't be resolved, use `npx expo install babel-preset-expo` (or `pnpm add -D babel-preset-expo`
if Expo's pnpm command fails). Merge **both** opt-outs into the preset. With only `worklets: false`, Expo can still
load the plugin via Reanimated.

```js
/** @type {import('react-native-worklets/plugin').PluginOptions} */
const workletsPluginOptions = {
  bundleMode: true,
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
};

module.exports = {
  presets: ['module:@react-native/babel-preset'],
  plugins: [['react-native-worklets/plugin', workletsPluginOptions]],
};
```

### Oxc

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

## Apply the Metro helper last

In `metro.config.js`, replace the deprecated `bundleModeMetroConfig` merge with one call to `getBundleModeMetroConfig` from
`react-native-worklets/bundleMode`. Start from the framework defaults. Apply project settings and wrappers first, including
the final `projectRoot` and `server.unstable_serverRoot`. The helper sets the module ID factory, adds the Worklets polyfill,
enables virtual modules and configures symbolication. Setting `unstable_allowVirtualModules` alone misses those other steps.

### Expo

```js
const { getDefaultConfig } = require('expo/metro-config');
const { getBundleModeMetroConfig } = require('react-native-worklets/bundleMode');

const config = getDefaultConfig(__dirname);
module.exports = getBundleModeMetroConfig(config);
```

Preserve Expo's `server.rewriteRequestUrl`. A custom rewrite must delegate to Expo's function.

### React Native Community CLI

```js
const { getDefaultConfig, mergeConfig } = require('@react-native/metro-config');
const { getBundleModeMetroConfig } = require('react-native-worklets/bundleMode');

const config = {};
module.exports = getBundleModeMetroConfig(mergeConfig(getDefaultConfig(__dirname), config));
```

Keep the existing project settings in `config`. Never overwrite `serializer.createModuleIdFactory` after the helper.
If `serializer.processModuleFilter` filters out virtual modules, preserve them with
`module.path.startsWith('virtual:') || myFilter(module)`.

## Verify the config and transform

Check the effective Metro config for `resolver.unstable_allowVirtualModules === true`, the Worklets polyfill in
`serializer.polyfillModuleNames` and the Worklets module ID factory. For a native Babel transform of a file containing a
`'worklet'` function, look for `metro:inline;base64,` **before Metro resolves dependencies**. Do not expect this string
in the final bundle or look for generated `.worklets` files.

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

## Troubleshoot Bundle Mode

| Symptom | Check |
| --- | --- |
| `Virtual modules are not enabled` | Apply the helper to the final config, after all merges. |
| `Unsupported 'metro:' pathname: inline;base64` | Check the CLI's actual Metro version and overrides, including nested copies. |
| `Duplicate plugin/preset detected` | Check both Expo opt-outs and consolidate Worklets and Reanimated plugin entries. |
| `.bundleMode is not a valid Plugin property` or `Unknown option: .name` | Put the plugin and options in one pair under `plugins`. |
| `Cannot set properties of undefined (setting 'createModuleIdFactory')` | Pass the framework defaults merged with the project config. |
| `Failed to apply patch for package metro` | Remove leftover Bundle Mode patches and reinstall. |
| `Property 'require' doesn't exist` or `Cannot read property 'bytecode' of undefined` | Check the plugin actually transformed the file in Bundle Mode and reset the Metro cache. |
| `Requiring unknown module` | On the UI Runtime check the ID factory. At launch check the module filter for `virtual:` paths. |
| `Unable to resolve module ./.expo/.virtual-metro-entry` | Restore Expo's defaults and URL rewriting. |
| `Unable to resolve worklet with hash` | After edits check Fast Refresh. After a mode change reset the cache. For lazy modules check chunk loading below. |
| `Tried to synchronously call a Remote Function` from a library | Check the exact allow-list entry and import type. |
| `__fbBatchedBridgeConfig` errors | Remove imports that load React Native on a Worklet Runtime. Check broad `relativePaths` entries. |

For a lazy chunk, await `import()` on the RN Runtime before scheduling the worklet. A worker with `queue: null` or
`enableLocking: false` needs the chunk loaded **before** its creation. An import initiated on a Worklet Runtime loads
the chunk only there.

## Optional workaround for high memory use in development

If evaluating the source bundle on every runtime causes memory pressure, use
`getBundleModeMetroConfig(config, { devBytecode: true })` on the final config. Metro serves the initial bundle as
Hermes bytecode and keeps Fast Refresh updates in JavaScript. Leave this off for ordinary setup. It differs from the
Legacy Eval Babel option `hermesBytecode`.

Worklets normally uses the app's `hermes-compiler`. For `spawn hermesc ENOENT`, check that `getHermesCompilerPath(projectRoot)`
returns an absolute path to a matching compiler on the Metro host. Clear the cache after changing compilers. DevTools
requires manually loading the initial source map and can't inspect local variables with this option.
