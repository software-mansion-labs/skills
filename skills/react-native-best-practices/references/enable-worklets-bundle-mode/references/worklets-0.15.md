# Worklets 0.15 with Metro virtual modules

Follow the [0.15 setup](https://github.com/software-mansion/react-native-reanimated/blob/878760becec5ae741df323fa35b2a756f10912c2/docs/docs-worklets/docs/bundleMode/setup.mdx).
Babel and Oxc emit `metro:inline` dependencies. Metro turns them into virtual modules. **Apply no patches** to enable
Bundle Mode, including for Fast Refresh or development bytecode.

## Check dependencies and migrate

1. Inspect the installed Worklets peer dependencies and the Metro packages resolved by the app's CLI. Worklets 0.15
   requires `metro >=0.87.4` and a transformer that supports virtual modules. Check all copies with `npm ls metro metro-runtime`
   or the package manager's `why` command for each package. Add `metro` as a direct app dependency at the version the CLI uses.
   If a dependency still loads an older Metro, upgrade that dependency within the app's supported range or remove the
   stale override. Stop and report an incompatible toolchain if this would require changing React Native.
2. On upgrades, remove the old Bundle Mode changes to `metro` (file indexing) and `metro-runtime` (update forwarding).
   Check workspace-root Yarn `patch:` resolutions, pnpm or Bun `patchedDependencies`, and `patch-package` files including
   nested copies. Remove only the relevant registrations and patches. Retain unrelated hunks, scripts and patches needed by
   other workspaces. Reinstall with the project's package manager and check the lockfile and installed copies.
3. For **Fast Refresh**, check that the resolved `metro-runtime` provides `HMRClient.addModuleUpdateListener`.
   Metro 0.87.4 and 0.88.2 or newer support it. With 0.88.0 or 0.88.1, update `metro` and `metro-runtime` together to a
   compatible 0.88.2 or later. If blocked, reload after editing worklets. This limitation affects Fast Refresh only.
4. Use the shared plugin setup. Babel needs only `bundleMode: true`. In Worklets 0.15, [`strictGlobal` defaults to `true` in Bundle Mode](https://github.com/software-mansion/react-native-reanimated/blob/93ba8fda3a9c0cec29ec79bc845879f0f5a02878/packages/react-native-worklets/plugin/src/utils.ts#L31-L33).
   Some nightlies still capture globals unless you set
   `strictGlobal: true` explicitly. Preserve deliberate overrides. If an early nightly still emits files under
   `.worklets`, check its build and matching docs before migrating it.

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

## Verify and diagnose

Check the effective Metro config for `resolver.unstable_allowVirtualModules === true`, the Worklets polyfill in
`serializer.polyfillModuleNames` and the Worklets module ID factory. For a native Babel transform of a file containing a
`'worklet'` function, look for `metro:inline;base64,` **before Metro resolves dependencies**. Do not expect this string
in the final bundle or look for generated `.worklets` files. Return to the skill's native checks.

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
