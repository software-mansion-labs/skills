# Shared Element Transitions

A shared element transition moves a view from its place on one screen to the place of the matching view on another screen. Reanimated 4.8 or newer, iOS and Android.

**A `sharedTransitionTag` alone does nothing.** A transition runs only between two `SharedTransitionBoundary` components. You need the two parts: the same tag on the two views, and a boundary around each screen. Code with the tags and without the boundaries compiles, shows no error, and no view moves.

## Contents

- When to use
- Version check
- The two necessary parts
- Navigation setups
- Changing the motion
- Children of shared views
- The view does not move
- Common errors

For the full API lists, first find the identifier in `node_modules/react-native-reanimated/lib/typescript`, which matches the installed version. The documentation page linked in each section heading describes the newest version only; webfetch it second.

---

## When to use

Use it when the same item shows on two screens and must move between them when the user navigates: a photo from a grid to its details screen, an avatar from a list row to a profile, a card that opens to a full screen.

Do not use it when:

- The view changes its place or its size on one screen. Use a layout transition (`layout-animations.md`) or a CSS transition (`animations.md`).
- A view comes in or goes out and has no matching view on the other screen. Use entering and exiting animations (`layout-animations.md`).
- The app runs only on web. On web the views show in their places without a transition.

---

## [Version check](https://docs.swmansion.com/react-native-reanimated/docs/shared-element-transitions/overview#setup)

Read the installed version in `node_modules/react-native-reanimated/package.json` before you write code.

| Installed Reanimated | What to do |
|---|---|
| 4.8.0 or newer | The feature is on by default. Write the code from this file. Do not set a feature flag. |
| 4.2.0 to 4.7.x | **Stop. Do not write code and do not set the flag.** Do not build a replacement by hand either (measured positions, shared values, CSS or layout animations). Tell the person that Reanimated 4.8 has the feature by default, and that the installed version has only an experimental form of it behind the `ENABLE_SHARED_ELEMENT_TRANSITIONS` feature flag. Recommend the upgrade to 4.8. End your turn with the question to the person. Set the flag only if the person agrees. |
| 4.0.x, 4.1.x | The feature does not exist. Say so, and say that 4.8 has it. Do not write `sharedTransitionTag`. |
| 3.x | An experimental version works only on the old architecture. This skill does not apply. Say that 4.8 on the New Architecture has the feature. |

Reanimated 4.8 also has these conditions:

- **React Native and Worklets**: 4.8 needs the matching `react-native-worklets` version and a React Native version that it supports. Read `node_modules/react-native-reanimated/compatibility.json`.
- **Expo**: `npx expo install` installs the Reanimated version that the Expo SDK selects, and that version can be older than 4.8. Check the installed version after the install. Expo Go has only the native code of the versions that its SDK selects, so use a development build and build it again after the upgrade.
- **Android**: use `react-native-screens` 4.28 or newer. With an older version the app can crash at startup.
- **React Navigation**: use `@react-navigation/native` 7.1.32 or newer. With an older version the transition back to the previous screen sometimes does not run on Android.

If the person agrees to the flag on 4.2 to 4.7: set `"ENABLE_SHARED_ELEMENT_TRANSITIONS": true` in `reanimated.staticFeatureFlags` in the `package.json` of the app, run `pod install` for iOS, and build the native app again. Expo Go cannot change the flag. The experimental form supports only the native stack and has no `custom()`, `fadeContent()` or `progressAnimation()`. On 4.5 to 4.7 the code in "The two necessary parts" works with the flag on, and it needs the boundaries too (tested on 4.7.1, Android). `SharedTransitionBoundary` does not exist before 4.5. The documentation pages linked in this file describe 4.8 only, so find each identifier in `node_modules/react-native-reanimated/lib/typescript` before you use it.

---

## [The two necessary parts](https://docs.swmansion.com/react-native-reanimated/docs/shared-element-transitions/overview#your-first-shared-element-transition)

1. Give the same `sharedTransitionTag` to an `Animated` component on each screen.
2. Put each screen in a `SharedTransitionBoundary`. The boundary does not find out by itself if its screen is visible: you must pass `isActive`, and it must be `true` only on the screen that the user sees. With React Navigation, pass the value of `useIsFocused()`, and use the `screenLayout` prop of the navigator to wrap all its screens.

When the active boundary changes, Reanimated finds the views with the same tag in the old and the new boundary, and moves the old view to the place of the new view.

The example leaves out the types, the data and the styles. If `findPhoto` can return `undefined`, handle that before you read `photo.id`.

```tsx
import { FlatList, Pressable } from 'react-native';
import { NavigationContainer, useIsFocused } from '@react-navigation/native';
import { createNativeStackNavigator } from '@react-navigation/native-stack';
import Animated, { SharedTransitionBoundary } from 'react-native-reanimated';

const Stack = createNativeStackNavigator<RootStackParamList>();

function ScreenBoundary({ children }: { children: React.ReactNode }) {
  const isFocused = useIsFocused();

  return <SharedTransitionBoundary isActive={isFocused}>{children}</SharedTransitionBoundary>;
}

export default function App() {
  return (
    <NavigationContainer>
      <Stack.Navigator screenLayout={({ children }) => <ScreenBoundary>{children}</ScreenBoundary>}>
        <Stack.Screen name="List" component={ListScreen} />
        <Stack.Screen name="Details" component={DetailsScreen} />
      </Stack.Navigator>
    </NavigationContainer>
  );
}

function ListScreen({ navigation }: ListScreenProps) {
  return (
    <FlatList
      data={photos}
      renderItem={({ item }) => (
        <Pressable onPress={() => navigation.navigate('Details', { photoId: item.id })}>
          <Animated.Image
            sharedTransitionTag={`photo-${item.id}`}
            source={{ uri: item.uri }}
            style={styles.thumbnail}
          />
        </Pressable>
      )}
    />
  );
}

function DetailsScreen({ route }: DetailsScreenProps) {
  const photo = findPhoto(route.params.photoId);

  return (
    <Animated.Image
      sharedTransitionTag={`photo-${photo.id}`}
      source={{ uri: photo.uri }}
      style={styles.photo}
    />
  );
}
```

### Rules

- **One tag for each list item.** Build the tag from the item key (`` `photo-${item.id}` ``), and build the same tag on the details screen from the route params. A tag shows only once on a screen: if the same item is in two lists on one screen, use a different prefix in each list. In a details pager above a grid, give the tag only to the page that the user sees, or each mounted page moves at the same time.
- **Same native component on both screens**: `Animated.Image` with `Animated.Image`, `Animated.View` with `Animated.View`. Do not pair an `Animated.View` with an `Animated.Image`, or image components from two libraries. The tag works only on `Animated` components.
- **Both views are mounted when the active boundary changes.** A view that mounts later, for example after its data loads, does not move. Mount the tagged view at once with its final size, and set the source when the data loads.
- **Use the same image source on both screens.** The target image shows when the transition ends, also when it is still loading. To show a larger image, put it above the shared image when it loads.
- **Put `screenLayout` on the navigator that directly shows the screens with the shared views.** If a screen of a navigator is another navigator, do not put `screenLayout` on the outer one: its boundary stays active and hides the boundaries inside it. See "Navigation setups".
- **The boundary does not change the layout.** It renders with `display: 'contents'` and takes only `isActive` and `children`.
- **The view is in the content of the screen**, not in `headerTitle`, `headerLeft` or `headerRight`. A native header is outside of the boundary.
- **Press feedback must not change `opacity`.** `TouchableOpacity`, or a `Pressable` whose pressed style changes `opacity`, makes the moving view start dim. Use a pressed style without `opacity`, or `Touchable` with `activeOpacity` from Gesture Handler 3.

---

## [Navigation setups](https://docs.swmansion.com/react-native-reanimated/docs/shared-element-transitions/screens-and-boundaries#usage-with-navigation)

One boundary contains all shared views of its screen: wrap whole screens, not single views. Reanimated looks for the active boundary from the root of the app, and it does not look inside an active boundary. Thus a boundary that is always active, for example around a navigator or around the `NavigationContainer`, hides the boundaries of the screens in it, and no view moves.

| Setup | Where the boundary goes |
|---|---|
| All screens of a navigator are normal screens | `screenLayout` on the navigator, as in the example above. It works the same way with tabs. |
| Only some screens have shared views | The `layout` prop of each `Stack.Screen`, or a higher-order component around the screen component. |
| A navigator whose screens are other navigators (tabs with a stack in each tab, a root stack above tabs) | No `screenLayout` on the outer navigator. Put `screenLayout` on each inner navigator, and wrap the normal screens of the outer navigator one by one. |
| Bottom tabs | Set `detachInactiveScreens={false}`, so that a transition can start from the view of an inactive tab. Use tabs without the `fade` animation. |
| Screen that a native stack shows as a modal or a sheet (`presentation: 'modal'`, `'formSheet'`) | A normal screen of the navigator. `screenLayout` wraps it. |
| React Native `Modal` | Not a screen, so `useIsFocused()` does not change. Use `isActive={visible}` in the `Modal` and `isActive={isFocused && !visible}` on the screen. On Android a view does not move between the screen and a `Modal`. |
| `@react-navigation/stack` (JS stack) | The view moves to the wrong place and then jumps. Use `@react-navigation/native-stack`. |
| No navigator | Set `isActive` from your own state. |

A higher-order component for one screen. Create each wrapped screen outside of components: a new component on each render mounts the screen again.

```tsx
function withSharedTransitionBoundary<P extends object>(Screen: React.ComponentType<P>) {
  return function ScreenWithBoundary(props: P) {
    const isFocused = useIsFocused();

    return (
      <SharedTransitionBoundary isActive={isFocused}>
        <Screen {...props} />
      </SharedTransitionBoundary>
    );
  };
}

const Settings = withSharedTransitionBoundary(SettingsScreen);

// HomeStack is a stack navigator with its own screenLayout, so the tab navigator has none.
<Tab.Navigator>
  <Tab.Screen name="HomeStack" component={HomeStack} />
  <Tab.Screen name="Settings" component={Settings} />
</Tab.Navigator>
```

**Expo Router**: import `useIsFocused` from `expo-router`, and put `screenLayout` on the `<Stack>` in the `_layout.tsx` of the stack that shows the screens. Do not use `screenLayout` in a layout whose routes are other navigators: the root `_layout.tsx` that shows a `(tabs)` group, or the layout of the `(tabs)` group. For a route that the root stack shows as a modal, put the boundary in the screen component as its outer element.

```tsx
// app/(tabs)/gallery/_layout.tsx. ScreenBoundary is the component from the first example.
import { Stack, useIsFocused } from 'expo-router';

export default function GalleryLayout() {
  return <Stack screenLayout={({ children }) => <ScreenBoundary>{children}</ScreenBoundary>} />;
}
```

**No navigator**: only one boundary is active at a time.

```tsx
const [selected, setSelected] = useState<string | null>(null);

<SharedTransitionBoundary isActive={selected === null}>
  <Grid onSelect={setSelected} />
</SharedTransitionBoundary>
{selected !== null && (
  <SharedTransitionBoundary isActive>
    <Details id={selected} onClose={() => setSelected(null)} />
  </SharedTransitionBoundary>
)}
```

---

## [Changing the motion](https://docs.swmansion.com/react-native-reanimated/docs/shared-element-transitions/shared-transition)

Without `sharedTransitionStyle`, the view moves with a 500 ms `withTiming` animation of each property that is different on the two views: position, size, `opacity`, `backgroundColor`, the border and shadow properties, `transform`. Pass a `SharedTransition` builder to change it:

```tsx
import Animated, { Easing, SharedTransition } from 'react-native-reanimated';

const transition = SharedTransition.duration(400).easing(Easing.out(Easing.cubic));
const spring = SharedTransition.springify(600).dampingRatio(0.7);

<Animated.Image sharedTransitionTag={`photo-${id}`} sharedTransitionStyle={transition} />
```

- **Give the same builder to both views.** A transition uses the builder of the view that it starts from: the view on the old screen when you navigate forward, the view on the screen that closes when you go back.
- **Create the builder once**, outside of the component. A new builder on each render configures the transition again.
- **`.springify()` sets the duration again.** Write `.springify(600)`, not `.duration(600).springify()`. `.easing()` has no effect with `.springify()`.
- **Reduced motion**: when it applies to one of the two views, the transition does not run and the views show in their own places. `.reduceMotion(ReduceMotion.Never)` on the builder keeps the transition.
- `.withCallback((finished) => { ... })` runs on the UI thread when the transition ends. `finished` is `false` when the view does not land at its target.

### [Custom animations](https://docs.swmansion.com/react-native-reanimated/docs/shared-element-transitions/custom-animations)

Use `SharedTransition.custom()` for a curved path or a different timing for each property. The worklet returns one animation for each property. It does not return `{ initialValues, animations }` as a custom layout animation does.

```tsx
const arc = SharedTransition.custom((values) => {
  'worklet';
  const config = { duration: 600 };
  return {
    originX: withTiming(values.targetOriginX, { ...config, easing: Easing.out(Easing.quad) }),
    originY: withTiming(values.targetOriginY, { ...config, easing: Easing.in(Easing.quad) }),
    width: withTiming(values.targetWidth, config),
    height: withTiming(values.targetHeight, config),
    borderRadius: withTiming(values.targetBorderRadius, config),
  };
});
```

A property that you do not return keeps the value of the source view until the transition ends. Animate the transform as one matrix (`transform: [{ matrix: withTiming(values.targetTransform.matrix) }]`): separate operations such as `scale` are not supported.

### [Progress transitions](https://docs.swmansion.com/react-native-reanimated/docs/shared-element-transitions/progress-transitions)

On iOS the view follows the back swipe and the native back button without extra code, and it goes back when the user cancels the swipe. On Android the transition does not follow the back gesture: it runs with the builder after the gesture. To change the look of the move during the swipe, use `SharedTransition.progressAnimation((values, progress) => { ... })`. The worklet returns plain values for the given progress, not animations. Add `.defaultTransitionType(SharedTransitionType.PROGRESS_ANIMATION)` to use the same worklet for each transition.

---

## [Children of shared views](https://docs.swmansion.com/react-native-reanimated/docs/shared-element-transitions/children-of-shared-views)

The shared view moves together with its own children, and the children of the target view show at once when the transition ends. When the two views have different children, for example a card in a list and a header on the details screen, the change is sudden. Two fixes, also together:

- `fadeContent()` on the builder of both views: the children of the moving view fade out during the move, and the children of the target view fade in when it ends.
- A child that is on both screens, for example an icon, gets its own `sharedTransitionTag` and moves to its own match.

```tsx
const transition = SharedTransition.duration(450).fadeContent();

<Animated.View sharedTransitionTag="card" sharedTransitionStyle={transition}>
  <Animated.Text sharedTransitionTag="card-icon">☀</Animated.Text>
  <Text>Sun</Text>
</Animated.View>
```

`fadeContent({ fadeOut: { end: 0.5 }, fadeIn: { duration: 150 } })` sets the point of the move where the children are gone (default `1`, the end) and the length of the fade-in in milliseconds (default half of the transition). A child of the target view with an `entering` animation plays it in place of the fade-in. A shared `Image` has no children, so `fadeContent()` does nothing on it. Give a shared `Text` the same `fontSize` on both screens and scale it with `transform`.

---

## [The view does not move](https://docs.swmansion.com/react-native-reanimated/docs/shared-element-transitions/limitations)

When Reanimated cannot run a transition, the two views show in their own places and the `.withCallback()` callback gets `false`. Check these points in sequence:

1. Each screen is in a `SharedTransitionBoundary`, and `isActive` changes from the old screen to the new screen when you navigate.
2. No boundary that is always active is around the boundaries of the screens, for example around a nested navigator.
3. Both views have the same `sharedTransitionTag`, and each tag shows only once on a screen.
4. Both views are `Animated` components of the same native type. With different types, a debug build stops on an assertion.
5. Both views are mounted when the active boundary changes.
6. The tag is on a component with its own native view. A `Text` inside another `Text` has none.
7. The view is not in a native header.
8. Both views are in the same window. On Android a React Native `Modal` has its own window.
9. The `USE_LEGACY_LAYOUT_ANIMATIONS_PROXY` feature flag is off, and `ENABLE_SHARED_ELEMENT_TRANSITIONS` is not set to `false`.
10. Reduced motion is off on the device, or the builder has `.reduceMotion(ReduceMotion.Never)`.

---

## Common errors

- **Tags without boundaries.** This is the most frequent error. The documentation of the experimental form (4.2 to 4.7) shows only the tag. On 4.8, and on 4.7.1 with the flag, no view moves without a `SharedTransitionBoundary` around each screen.
- **The feature flag on 4.8.** `ENABLE_SHARED_ELEMENT_TRANSITIONS` is on by default from 4.8.0. Do not add it to `package.json`.
- **A boundary that is always active**: `isActive` or `isActive={true}` on each screen, or one boundary around the navigator. `isActive` must be `true` on one screen at a time.
- **A boundary around one view.** The boundary marks a screen. Wrap the whole screen.
- **Old limits that do not apply to 4.8**: "experimental, not for production", "only the native stack", "no tab navigator", "no custom animations". With boundaries, the feature works with stacks, tabs, nested navigators, modals, and without a navigator.
