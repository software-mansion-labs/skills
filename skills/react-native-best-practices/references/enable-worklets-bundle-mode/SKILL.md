---
name: enable-worklets-bundle-mode
description: >-
  Enables and troubleshoots react-native-worklets Bundle Mode in Expo, React Native Community CLI and brownfield apps.
  Use when enabling Bundle Mode, migrating from Worklets 0.14 to 0.15, using third-party imports inside worklets,
  or fixing virtual module errors, "Failed to get the SHA-1" or missing Fast Refresh on Worklet Runtimes.
  Selects the setup by installed Worklets version. Only file-based releases need Metro patches.
compatibility: Fetching patches for Worklets 0.10–0.14 requires access to raw.githubusercontent.com and api.github.com.
metadata:
  author: Tomasz Żelawski
  version: 1.1.0
---

# Enable Worklets Bundle Mode

Bundle Mode gives worklet functions access to the app's JavaScript bundle. This skill enables it in an app that already uses
Worklets. Keep the project's React Native and Reanimated versions. Do not install Worklets from scratch or disable Bundle Mode.

## 1. Choose one setup by installed Worklets version

Start in the app workspace. Identify Expo or Community CLI from the app's start script and Metro defaults. In a brownfield
app, find the workspace that builds the native bundle. Look upward for `yarn.lock`, `package-lock.json`, `pnpm-lock.yaml`,
`bun.lock` or `bun.lockb`. Use the project's package manager and check `packageManager` or `.yarnrc.yml` for the Yarn major.

```sh
node -p "require('react-native-worklets/package.json').version"
node -p "require('react-native/package.json').version"
```

Use the package manager's `why` or `npm ls` if resolution fails. Check the actual dependency of this app, including
prerelease suffixes. A range in the manifest or another workspace's hoisted copy can select the wrong guide.

- **Missing dependency** — stop and point to [Worklets installation](https://docs.swmansion.com/react-native-worklets/docs/getting-started/installation/).
- **Below 0.10** — upgrade to a version with stable Bundle Mode. Pick the highest stable Worklets minor supported by the installed
  [React Native](https://docs.swmansion.com/react-native-worklets/docs/guides/compatibility/) and, if present,
  [Reanimated](https://docs.swmansion.com/react-native-reanimated/docs/guides/compatibility/) versions. Check the packages'
  `compatibility.json` for exact patches. If no compatible version supports Bundle Mode, explain the constraint and stop.
  Otherwise use `npx expo install react-native-worklets@<version>` on Expo or the app's package manager elsewhere.
  Recheck the resolved version and rebuild native dependencies after a Worklets upgrade.
- **Already compatible** — keep the installed version. A missing patch or Fast Refresh problem alone doesn't justify
  changing Worklets.

Read only the matching guide before editing. Check its prerequisites and inspect the effective Babel and Metro
configs first. If the plugin, Metro config and version-specific checks already pass, report that and skip edits. For a
reported error, continue with the guide's troubleshooting. Otherwise complete only the missing or conflicting steps.

| Resolved Worklets | Guide | Metro behavior |
| --- | --- | --- |
| 0.15.x, including 0.15 nightlies with virtual modules | [Worklets 0.15](references/worklets-0.15.md) | Remove old Bundle Mode patches. Use Metro virtual modules. |
| 0.10.x through 0.14.x | [Worklets before 0.15](references/pre-0.15.md) | File-based modules. Select patches for bundling and Fast Refresh. |

For a different release line, including the [1.0 beta](https://docs.swmansion.com/react-native-worklets/docs/1.0/bundleMode/setup/),
consult its own setup before making changes. Never select a guide by Metro version alone.

## 2. Configure one Worklet Syntax plugin

Inspect the effective `babel.config.js`, including presets. Keep the existing function or object shape and unrelated options.
Use the Babel plugin by default. Update an existing entry in place, keeping it last in `plugins`. `react-native-reanimated/plugin`
re-exports the Worklets plugin in Reanimated 4, so consolidate the two into a single Worklets entry.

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

### Oxc (Worklets 0.13 and later)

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

## 3. Apply the selected Metro guide

Follow the selected guide to configure Metro and check the exported config. Importing the helper alone has no effect.
Keep any unrelated settings, including project-specific resolvers and serializers.

**Worklets 0.10–0.14 only** — use the matching patch reference and, if needed, the resolver workaround.

| Project | Reference |
| --- | --- |
| Yarn 2+ | [Yarn patch protocol](references/patching-yarn-berry.md) |
| npm or Yarn 1 | [patch-package](references/patching-patch-package.md) |
| Bun | [Bun patch](references/patching-bun.md) |
| pnpm | [pnpm patch](references/patching-pnpm.md) |
| Older Worklets shim in a resolver cycle | [Uniwind workaround](references/uniwind-remap-workaround.md) |

## 4. Verify on native

1. Check install exit codes and the selected guide's Metro checks. Clear the transform cache after configuration changes.
   Use `npx expo start --clear` or `npx react-native start --reset-cache` with the project's package runner.
2. Run the app on iOS or Android. Check [`isBundleModeEnabled()`](https://docs.swmansion.com/react-native-worklets/docs/utility/isBundleModeEnabled/)
   from `react-native-worklets` on the RN Runtime. Expect `true`. Web returns `false`. Expo's terminal banner alone can
   appear even with a missing plugin.
3. Exercise an actual worklet, including the requested import if applicable. Edit its result and check that Fast Refresh
   propagates the change. Remove any temporary probes.
4. If native execution is unavailable, run the guide's static checks and report what remains unverified. Distinguish a
   successful transform from runtime and Fast Refresh verification.
