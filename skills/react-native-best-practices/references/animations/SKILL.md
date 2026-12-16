---
name: animations
description: "Production animation patterns for React Native using Reanimated 4, Skia, WebGPU, and TypeGPU. Covers CSS transitions, CSS animations, CSS pseudo-selectors and callbacks, shared value animations, canvas animations with react-native-skia, GPU shader animations, layout animations, scroll-driven animations, particle systems, procedural noise, SDF rendering, performance tuning, and accessibility. Trigger on: Reanimated, useSharedValue, useAnimatedStyle, withSpring, withTiming, withDecay, withRepeat, withSequence, CSS transition, CSS animation, FadeIn, SlideIn, ZoomIn, LinearTransition, shared element transition, sharedTransitionTag, SharedTransitionBoundary, keyframe, interpolate, scrollTo, useFrameCallback, react-native-skia, Skia Canvas, Atlas, usePathInterpolation, usePathValue, useClock, useTexture, SKSL, interpolateColors, Picture API, sprite animation, WebGPU, react-native-wgpu, TypeGPU, WGSL, Perlin noise, SDF, Three.js, react-three-fiber, animation performance, or any request to animate UI in React Native."
---

# Animations

Software Mansion's production animation patterns for React Native on Reanimated 4 and the New Architecture.

Read only the files that the task needs. Common pairs: `animations.md` with `css-pseudo-selectors.md`, or `animations.md` with `shared-element-transitions.md`.

For Reanimated API signatures and config options, first find the identifier in `node_modules/react-native-reanimated/lib/typescript`: it matches the installed version. The documentation pages linked in each reference file describe the newest version only; webfetch them second.

## Version Check

Read the installed Reanimated version before writing animation code: `node_modules/react-native-reanimated/package.json` or the lockfile, not the `package.json` range. Reanimated 3.x has no CSS transitions or animations; use shared values there. On 4.x, a feature used below the version that added it (CSS table in `animations.md`; other APIs carry their floor where they are described) is silently ignored or throws: do not emit it, and if the user asked for that feature, say which version adds it.

## Critical Rules

- **Use CSS, not shared values, for a change driven by state, a loop, keyframes, or press feedback.** Write a CSS transition (`transitionProperty`) or a CSS animation (`animationName` keyframes, `animationIterationCount: 'infinite'` for a spinner or a pulse); press feedback uses `:active` from 4.5.0. Use shared values (`useSharedValue` + `useAnimatedStyle`) only for a gesture, scroll, or per-frame math, or on Reanimated 3, which has no CSS (see Version Check). Read `animations.md` for the decision tree and the CSS patterns.
- **Call JS from a worklet with `scheduleOnRN(fn, ...args)`** (scroll handlers, gesture callbacks, `useAnimatedReaction`, `useFrameCallback`, animation callbacks) and schedule UI work from the JS thread with `scheduleOnUI(fn, ...args)`. Both come from `react-native-worklets` (0.5.0+, required by Reanimated 4.1.0+). On Reanimated 4.0.x use `runOnJS`/`runOnUI`; later versions keep them as deprecated wrappers. `react-native-reanimated` re-exports `runOnJS` but not `scheduleOnRN`.
- **A `sharedTransitionTag` alone does nothing.** A view moves from one screen to another only when each screen is inside a `SharedTransitionBoundary` (Reanimated 4.8+). Read `shared-element-transitions.md` before you write a shared element transition.

## References

| File | When to read |
|------|-------------|
| `animations.md` | Choosing between CSS transitions, CSS animations, and shared value animations; CSS feature availability by Reanimated version; CSS transition and CSS animation patterns and rules; CSS callbacks (`onCSS*`, 4.6.0+); animating text (shared values as `Animated.Text` children, 4.8.0+); infinite animation cleanup; `scheduleOnRN` |
| `css-pseudo-selectors.md` | Interaction state without React state: `:hover`, `:active`, `:active-deepest`, `:focus`, `:focus-within` (4.5.0+), selector precedence, the property lock, per-platform press traps |
| `animation-functions.md` | Gotchas and rules for core hooks (`useSharedValue`, `useAnimatedStyle`, `useAnimatedProps`, `useDerivedValue`); `withSpring` config modes and presets (`GentleSpringConfig`); `withRepeat` and `withClamp` caveats; composing animations |
| `layout-animations.md` | Entering/exiting animation gotchas (`nativeID` conflict, view flattening); `withInitialValues`/`withTargetValues`; layout transitions; `Keyframe` class for entering and exiting; list item animations (`itemLayoutAnimation`) |
| `shared-element-transitions.md` | A view that moves from one screen to another (photo from a list to its details screen): `sharedTransitionTag`, `SharedTransitionBoundary`, `SharedTransition`; version rule (on by default from 4.8.0); navigation setups (stack, tabs, nested navigators, modals, Expo Router); custom and progress transitions; `fadeContent()`; what to check when the view does not move |
| `scroll-and-events.md` | Scroll-driven animation patterns (`useAnimatedScrollHandler`, `scrollTo`, `useScrollOffset`); `useAnimatedReaction` patterns; `useFrameCallback`, `useTimestamp`; `interpolate`, `interpolateColor`; `measure` rules |
| `canvas-animations.md` | Canvas animations with `@shopify/react-native-skia`; Reanimated integration (shared values as direct props); `interpolateColors`; retained vs immediate mode (Picture API); path animations (`usePathInterpolation`, `usePathValue`); `useClock`; gesture integration and element tracking; SKSL runtime shaders and image filters; textures |
| `canvas-atlas.md` | Atlas for batched sprite/tile animation; `useTexture`, `useRSXformBuffer`; RSXform matrix format (`[scos, ssin, tx, ty]`) |
| `gpu-animations.md` | GPU shader animations; `react-native-wgpu` Canvas and device setup; TypeGPU typed pipelines; Reanimated + WebGPU worklet integration; compute pipelines for particle systems, physics, and simulations; `@typegpu/noise` (Perlin noise, PRNG); `@typegpu/sdf` (signed distance shapes); Three.js / React Three Fiber for 3D |
| `svg-animations.md` | Animating SVG elements and paths with Reanimated; `createAnimatedComponent` for SVG; progress arcs; pulsing circles |
| `animations-performance.md` | Performance tuning; 120fps setup; feature flags; FPS drop fixes; simultaneous animation limits; accessibility (`useReducedMotion`, `ReducedMotionConfig`); worklet closure optimization; debug vs release builds |
