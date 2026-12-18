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

Use this skill to enable or troubleshoot Bundle Mode in an app that already uses Worklets. Keep Bundle Mode enabled
while fixing errors. Choose the guide by the Worklets version the app resolves, since the same Metro version can
require different setups. Start in the workspace that builds the native bundle.

```sh
node -p "require('react-native-worklets/package.json').version"
```

Confirm the app depends on this copy. If resolution fails or multiple copies exist, use the package manager's `why`
command or `npm ls react-native-worklets` and check the lockfile. Include prerelease suffixes when selecting the guide.

Read only the matching guide and follow it through native verification.

| Installed Worklets | Setup guide |
| --- | --- |
| 0.15.x, including nightlies with virtual modules | [Worklets 0.15](references/worklets-0.15.md) |
| 0.10.x through 0.14.x | [Worklets before 0.15](references/pre-0.15.md) |

- **Missing dependency** — stop and point to [Worklets installation](https://docs.swmansion.com/react-native-worklets/docs/getting-started/installation/).
- **Below 0.10** — upgrade to a version with stable Bundle Mode. Pick the highest stable Worklets minor supported by the installed
  [React Native](https://docs.swmansion.com/react-native-worklets/docs/guides/compatibility/) and, if present,
  [Reanimated](https://docs.swmansion.com/react-native-reanimated/docs/guides/compatibility/) versions. Check the packages'
  `compatibility.json` for exact patches. If no compatible version supports Bundle Mode, explain the constraint and stop.
  Otherwise use `npx expo install react-native-worklets@<version>` on Expo or the app's package manager elsewhere.
  Rebuild native dependencies, resolve the version again and choose the matching guide.
- **Other versions** — consult the setup for that release, including the
  [1.0 beta](https://docs.swmansion.com/react-native-worklets/docs/1.0/bundleMode/setup/), before making changes.
