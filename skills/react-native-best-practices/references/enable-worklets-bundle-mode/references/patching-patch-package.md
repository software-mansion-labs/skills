# Worklets 0.10–0.14 Metro patches — npm / Yarn 1 classic (patch-package)

Applies the metro + metro-runtime Bundle Mode patches with `patch-package`.
Use the **patch-package-format** patch files (named `metro+{ver}.patch` /
`metro-runtime+{ver}.patch`). With Yarn classic the flow is identical — swap
npm commands for their yarn equivalents (`yarn patch-package` instead of
`npx patch-package`, `yarn install` instead of `npm ci`).

```bash
BASE=https://raw.githubusercontent.com/software-mansion/react-native-reanimated/worklets-0.14-stable/packages/react-native-worklets/bundleMode/patches
```

Install `patch-package` as a dev dependency if missing. Download the files selected in the pre-0.15 guide
from `$BASE/patch-package/{metro,metro-runtime}/` into `./patches`. Name the local files for the installed
versions. After checking package locations below, run `npx patch-package`. Preserve existing scripts when
adding `patch-package` to `prepare` or `postinstall` so it runs on future installs.

**Check where each package physically sits first**
(`find node_modules -name metro -o -name metro-runtime`).
In npm workspace repos `metro-runtime` is often NOT hoisted to root (nested
under `react-native`, `metro`, etc.) and the stock patch fails with "Patch file
found for package metro-runtime which is not present at
node_modules/metro-runtime".

Do NOT reach for `npm dedupe` to force hoisting — a full-tree dedupe
re-resolution can corrupt the lockfile's peer-dep layout (seen: it hoisted
`fdir` away from its `picomatch@^3||^4` peer, making every subsequent `npm ci`
fail validation). Instead patch the nested copy that actually ends up in the app
bundle — react-native's own (`react-native/Libraries/Utilities/HMRClient.js` is
what imports `metro-runtime/src/modules/HMRClient`):

```bash
# apply the stock patch content inside react-native (paths line up with -p1 from there)
cd node_modules/react-native && patch -p1 < ../../patches/metro-runtime+0.84.4.patch && cd ../..
# generate the nested patch (note the dir/package syntax → '++' in the filename)
npx patch-package react-native/metro-runtime
# the root-level metro-runtime patch is replaced by the nested one
rm patches/metro-runtime+0.84.4.patch
npx patch-package   # verify: metro ✔ and react-native/metro-runtime ✔
```

The `metro` package itself is normally hoisted, so `metro+<ver>.patch` applies
at root as-is.
