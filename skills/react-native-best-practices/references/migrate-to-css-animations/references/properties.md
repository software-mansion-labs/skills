# Properties

Question 3 of the walk.

CSS animates a property only when Reanimated has an interpolator for it. Check the [supported properties](https://docs.swmansion.com/react-native-reanimated/docs/guides/supported-properties) table, never memory. A cell with a version label is supported from that version (`filter` from 4.2 on iOS and Android, `backgroundImage` from 4.8); a cell without a label is supported from 4.0.0. For features, also check the floors in `../animations/animations.md` (filter 4.2.0, SVG 4.4.0, pseudo-selectors 4.5.0, callbacks 4.6.0).

- If React Native never renders the property on a platform (`shadowOffset`, `shadowOpacity` and `shadowRadius` on Android, `elevation` on iOS), CSS not animating it there changes nothing.
- If React Native renders it and CSS cannot animate it: Keep on shared values.
- SVG attributes have their own floors and exceptions: `references/svg.md`.
- Discrete (keyword) properties jump to the target at once in a transition; only with `transitionBehavior: 'allow-discrete'` do they flip at the midpoint (`../animations/animations.md`, Discrete properties). `display` to or from `none` is the exception: it flips at the start when showing and at the end when hiding, so the element is visible for the whole transition either way. Route by where the shared value version flipped the keyword:

| The keyword flipped | Verdict |
|---|---|
| at a state change (a boolean driver, a ternary on state) | it never animated, it switched: render the keyword conditionally and leave it out of `transitionProperty`; Migrate |
| `display`, at a threshold of a numeric driver | propose `transitionBehavior: 'allow-discrete'`: `display` leaves `none` at the start when showing and enters it at the end when hiding, not at the source threshold; Needs approval |
| another keyword, at the threshold halfway between the driver's endpoints (`> 0.5` of a 0..1 driver) | `transitionBehavior: 'allow-discrete'`, which flips at the midpoint, when the driver crossed the threshold; continue |
| another keyword, at any other threshold | propose `transitionBehavior: 'allow-discrete'`, which flips at half the eased progress, not at the source threshold; Needs approval |

The first row ends the walk for that property; the others continue it, the Needs approval rows noted.

## Example

```tsx
// Before
const style = useAnimatedStyle(() => ({ display: progress.value > 0.5 ? 'flex' : 'none', opacity: progress.value }));
```

```tsx
// After (Needs approval: display leaves none at the start of the show transition and
// returns to none at the end of the hide transition, where the shared value flipped it at the midpoint)
{ display: open ? 'flex' : 'none', opacity: open ? 1 : 0, transitionProperty: ['display', 'opacity'], transitionBehavior: 'allow-discrete', transitionDuration: reduced ? 1 : 300, transitionTimingFunction: 'ease-in-out' }
```
