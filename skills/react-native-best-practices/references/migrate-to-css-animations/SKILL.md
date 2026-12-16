---
name: migrate-to-css-animations
description: "Migrates React Native Reanimated shared value animations (useAnimatedStyle, useSharedValue, withTiming, withRepeat, withSequence, withDelay) to CSS transitions and animations, applying only conversions that keep behavior identical and explaining why the rest stay on shared values. Use when asked to migrate, convert, port or audit Reanimated animation code for CSS, or to simplify, modernize or drop worklets from animations. Requires Reanimated 4.x; reads the installed version and emits only what that version supports."
---

# Migrate shared value animations to CSS

Convert only where behavior stays identical; coverage is not the goal. A conversion that typechecks and runs without errors can still animate differently, so neither proves it is correct: the walk below and the checks after converting do.

For the CSS API itself read `../animations/animations.md` (step 0 lists the sections the walk uses) and, from 4.5.0, `../animations/css-pseudo-selectors.md`. Each question of the walk names the reference file that holds its rule, mapping and example; load only the files the site needs.

## 0. Version and scope

- Installed Reanimated: `node_modules/react-native-reanimated/package.json` or the lockfile, never the `package.json` range. 3.x has no CSS API: stop and say so, do not upgrade. On 4.x note the exact version; the feature table in `../animations/animations.md` decides what may be emitted, and a site that needs a feature the installed version lacks stays on shared values.
- CSS rules: read these sections of `../animations/animations.md` before the walk: CSS feature availability; Shared rules (with Callbacks and Reduced motion); CSS Transitions (Simple gesture feedback, Discrete properties, Rules); CSS Animations (Mount animations, Defining keyframes, Rules); Threading.
- Scope: the files or directories the user named. With none named, the project's own source (not `node_modules`); say so when reporting the inventory.

The shape of the request decides how much of this skill runs:

- One site named by the user ("migrate the fade in `Header.tsx`"): check the version, walk that site, convert it or explain in one paragraph why it stays. Ask the step 1 questions only when that site raises them.
- A question or an audit ("can this be CSS?", "what could move?"): inventory, walk every site, report; change nothing.
- A migration of a directory or the whole project ("migrate `src/screens` to CSS"): every step below, inventory through report.

## 1. Inventory, then ask once

Record every animation site in scope: `useAnimatedStyle`, `useAnimatedProps`, `useDerivedValue`, a shared value passed directly in `style` or as a prop (`style={{ opacity: sv }}`, `<AnimatedCircle r={r} />`), and every `with*` call. For each: file, component, animated properties, where the values come from. Report the counts. Nothing animated in scope: say so and stop.

Then ask once, in one message, only the questions the inventory raised:

- Scope: confirm the files you will touch.
- Partial components: when a component has both sites that can move and sites that must stay, migrate the ones that can (that component then mixes CSS and shared values) or leave the whole component on shared values? Judged per component, not per file; a file with several independent components can end up with some migrated and some not either way.
- Reduced motion: every `with*` animation follows the system Reduce Motion setting by default (`ReduceMotion.System`); CSS transitions and animations ignore the setting. Ask: keep that behavior (every migrated site gets a `useReducedMotion()` guard, `references/reduced-motion.md`) or drop it (users with Reduce Motion enabled will see the migrated animations play)? Do not ask when the source already settles it for every site with `ReduceMotion.Never`, `ReduceMotion.Always` or a `<ReducedMotionConfig>`: `references/reduced-motion.md` gives the form for each; a `mode` that changes at runtime keeps every site on shared values.
- Easing: only when a timing curve has no exact CSS form. Show both forms for the first such site and ask which to use (`references/easing.md`, Every other curve).
- Colors: only when a color animates. CSS interpolates colors straight in sRGB, `withTiming` and `interpolateColor` gamma-corrected, so the middle of the run differs while both ends match (`references/colors.md`). Show the color site with the largest gap as `references/colors.md` describes. A yes covers every color site, a no keeps every color site on shared values.

The answers hold for the whole run. Everything else that needs a decision becomes a Needs approval row in the report.

## 2. Decide per site

| Verdict | Meaning |
|---|---|
| Migrate | behavior identical; apply |
| Needs approval | behavior changes in a way the user may accept, or the walk does not cover the site; show the proposed code, apply only after a yes. A declined row stays on shared values |
| Keep on shared values | CSS cannot express it; leave it, give the reason in one sentence |

Walk the questions in order for every site, and where a site animates several properties judge each property on its own. Keep on shared values ends the walk for that property. The state-switched keyword arm of question 3 also ends the walk, with the verdict Migrate. A Needs approval arm adds a note and the walk continues. A property that finishes with no note is Migrate; a property that finishes with a note is Needs approval. The easing and color forms chosen in step 1 are already approved: write them in the site's row, they add no note. A pattern the questions do not cover that still looks convertible: Needs approval, with the proposal and a statement that the walk does not cover it, so the behavior may not be identical.

A hook's verdict follows its properties: Keep on shared values when every property is Keep (reasons grouped); Migrate when every property reached the end with no note; Needs approval otherwise. When some style keys are Keep and others can move, the Needs approval row proposes the split (the movable properties become CSS on the element, the rest stay in the hook) and says that the CSS side and the shared value side then run on separate clocks and may drift by a frame against each other; the same holds for two hooks on one component. Entries of one compound property (the transform array, shadowOffset) are one property with one verdict: when any entry stays on shared values the whole property stays, naming that entry as the reason (`references/drivers.md` says why).

Pick the form before walking, per property: a **transition** when a trigger outside the animation (React state, a prop, a press, a toggle) moves the property between resting values, an **animation** when the timeline runs by itself after a start signal (a loop, a `withSequence`, a one-shot play on mount). `references/transitions-and-animations.md` has the rule and its edge cases. Question 4 overrides the form when the value is not a straight line between its endpoints; questions 6 and 8 depend on it.

The walk calls the driver whatever moves the property: before migration the shared value a `with*` is assigned to (`progress`, `pressed`, `offset`) together with the handler or effect that assigns it, after migration the state or prop that replaces them; the driver's easing is that `with*` call's easing. Its own writes are the plain `with*` target writes; a `cancelAnimation`, pause or restart around them, in the same handler or elsewhere, is code outside the driver (question 6). A two-way driver is one whose writes go back and forth between two targets (a toggle, press and release).

```
1. Where do the target values come from? (references/drivers.md)
(a target is the value a with* animates to; CSS needs it to come from a render)
|-- continuous input: a scroll position, a moving finger, a sensor, the keyboard, a
|   frame callback computing new targets every frame -> Keep on shared values
|-- a gesture callback on the UI thread that fires once per interaction and writes a
|   style key that onUpdate does not also write -> note Needs approval; continue. A
|   press pair on the component that owns the style is question 8, not this arm
|-- a runOnUI/scheduleOnUI body -> not a source: classify the target it writes; Keep
|   on shared values when the body does UI-thread work of its own
`-- the JS thread: state, props, handlers, effects, timers, a JS-thread gesture
    callback, also through useDerivedValue or useAnimatedReaction -> continue

2. Is there a spring, a decay, or a clamp? (references/springs-and-clamp.md)
|-- withSpring or withDecay anywhere in the composition -> Keep on shared values
|-- a clamp (withClamp, clamp(), Extrapolation.CLAMP, Math.min/Math.max around the
|   driver, interpolateColor) that can never trigger -> drop the clamp; continue
|-- a clamp that can trigger -> Keep on shared values (CSS cannot clamp)
`-- neither -> continue

3. Does CSS animate the property on every platform the project targets, at the
installed version? (references/properties.md, SVG: references/svg.md)
|-- YES -> continue
|-- NO, a keyword switched from React state -> set it from state in the static style,
|   out of transitionProperty; Migrate, and the walk ends for that property
|-- NO, display switched at a threshold of an animated numeric driver -> note Needs
|   approval (allow-discrete keeps the element in the tree for the whole run); continue
|-- NO, another keyword switched halfway between the driver's endpoints -> continue
|-- NO, another keyword switched at any other threshold -> note Needs approval
|   (allow-discrete switches at half the eased progress); continue
`-- NO, for any other reason -> Keep on shared values

4. Is each animated value a straight line between its two endpoints?
(references/value-functions.md, colors: references/colors.md)
(a * driver + b, both endpoints the same kind of value; each withTiming leg of a
withSequence or withRepeat is judged on its own, and the composition itself maps per
references/transitions-and-animations.md)
|-- YES, a number, a percentage string or a color at both ends -> continue
|-- NO, a keyword that question 3 routed to allow-discrete -> continue
|-- NO, entries of one compound property written together with one config -> one
|   state object holds both entries; continue
|-- NO, the same entries written with different durations or easings -> note Needs
|   approval (one shared config); continue
|-- NO, two drivers combined into one value -> Keep on shared values
|-- NO, a number at one end and a keyword at the other -> Keep on shared values
|-- NO, a number at one end and a percentage at the other -> note Needs approval (the
|   site is broken as written, CSS will interpolate it); continue
|-- NO, an interpolate with stops between the endpoints -> a CSS animation
|   (keyframes) with one keyframe per stop; show it; continue (this settles question 5)
|-- NO, a number chosen by a condition on the animated value -> set it from state in
|   the static style: Migrate (walk ends) for a boolean driver or a threshold at the
|   start value, otherwise note Needs approval (timing shift); continue
`-- NO, any other function of the driver -> note Needs approval (sampled keyframes);
    continue
A property that became an animation here while its driver is state (a toggle) no
longer retargets: question 8 notes what a flip mid-flight does.

5. Does the timing curve map to CSS exactly? (references/easing.md)
|-- exact row, or a multi-stop property question 4 already split per interval
|   -> continue
`-- no exact row -> apply the step 1 answer (sampled linear() or the nearest
    approximation), write the substitution and its max error in the row; continue

6. Does code outside the driver cancel, pause, reverse or restart the animation?
(the driver's own return write is question 8; stopping a loop when state changes is
this question; references/imperative-control.md)
|-- pause and resume -> animationPlayState; note Needs approval; continue
|-- reverse -> on an animation a new keyframes rule with animationDirection:
|   'reverse', note Needs approval when the forward run can be interrupted; on a
|   transition the state flipped back, question 8; continue
|-- restart (sv.value = 0, then the same with* again) -> a new keyframes rule created
|   where the restart happened; continue
|-- cancel, then a with* to a different value, on a transition -> set the new state;
|   continue
|-- cancel, then a with* to the same target, on a transition -> note Needs approval;
|   continue
|-- cancel of a running animation, then a with* to a rest value -> note Needs
|   approval (snap to the static style); continue
|-- cancel that holds the current value -> on an animation animationPlayState
|   'paused', continue; on a transition note Needs approval (snap); continue
`-- none, or cancelAnimation only in an unmount cleanup -> continue

7. Does a completion callback do something observable? (references/callbacks.md)
|-- NO, there is none, or it only logs -> continue
|-- YES, below 4.6.0 -> Keep on shared values (no CSS callbacks)
`-- YES, 4.6.0+ -> map it to the onCSS* props; note Needs approval when the moments
    differ or a moment has no CSS event; continue

8. Can the driver flip back before the animation ends? (press and release, open and
close, a toggle or a theme switch flipped back, a loading loop stopped and started
again; references/press-feedback.md)
|-- NO: one-shot, a retarget to a third value, or a loop or sequence nothing stops
|   and restarts while it runs -> continue
|-- YES, a transition flipped back to the value it started from -> note Needs
|   approval (the shortened return leg); for press, hover and focus feedback propose
|   the version-appropriate shape; continue
`-- YES, an animation (a loop stopped and started again, a sequence, or a property
    that became an animation at question 4 or 6) -> note Needs approval (the incoming
    rule starts from its first keyframe); continue

9. Does other code write the same value without a with*? (references/drivers.md)
(sv.value = x in a handler, a mount jump, or a branch on a condition that is not the
 animated driver, opacity: disabled ? 0.5 : sv.value)
|-- YES, only the reset that question 6 folded into a restart -> continue
|-- YES, and nothing writes it with a with* either -> the site never animated: plain
|   state in the static style, no transitionProperty; continue
|-- YES -> note Needs approval (leave the property out of transitionProperty in the
|   render of that write); continue
`-- NO  -> continue

10. Does other code read the shared value? (references/drivers.md)
|-- YES, another hook in scope reads it -> walk that hook as its own site; continue
|   to the verdict
|-- YES, a reader that uses the value only at rest -> note Needs approval (a state
|   mirror); continue to the verdict
|-- YES, a reader that uses the value while it animates (a worklet, a child or
|   library component outside the scope, a handler that can run mid-flight) -> Keep
|   on shared values, naming the reader
`-- NO  -> Migrate, or Needs approval if anything was noted
```

Outside the walk, leave these alone: `entering`/`exiting` animations, layout transitions (`layout`), the `Keyframe` class, shared element transitions (a separate subsystem; judge a `useAnimatedStyle` on the same element on its own), a `useAnimatedProps` for a non-style prop on a non-SVG component (`text`, `contentOffset`, `scrollEnabled`) and a shared value passed as a child of `Animated.Text` (4.8.0+), which CSS never covers, and React Native's own `Animated` API (`Animated.Value`, `Animated.timing`, `Animated.event` from `react-native`): count those sites separately in the inventory and name them in the report, so a file that animates only with them is never reported as having nothing to migrate.

## 3. Convert

`references/transitions-and-animations.md` maps `with*` compositions to transitions or animations; `references/easing.md` the timing curve; `references/reduced-motion.md` the guard when the user kept reduced motion. Rules that hold for every site:

- Follow the transition and animation Rules in `../animations/animations.md`; in the code you emit list `transitionProperty` explicitly (never `'all'` or the `transition` shorthand string) and write the timing function (`references/easing.md` says why the default is never left in place).
- Replacing the shared value with React state (`useState`, a prop, a store value) is expected for the value that starts a transition or selects an animation, set once per change; do not count it as a downside in the report. A value that changed every frame stayed on shared values at question 1.
- `Platform.select` arms, and a duration or easing computed when the animation is triggered: `references/transitions-and-animations.md`, Rules for every site.
- A property the hook returns from a value that is never animated (a constant, or a shared value that is never written after its initial value) is static: move it to the static style. Remove the shared values, hooks and imports the conversion killed and nothing else.
- Never put CSS declarations on a plain component.
- If converting uncovers something the inventory missed (a continuous input after all, a property the docs table does not list, a question that cannot be answered), revert that site and classify it again.

After converting a site, confirm each of these against the original:

- first render identical: the static style carries the value the hook painted first (`../animations/animations.md`, Mount animations);
- end state identical, including where the site rests under reduced motion when the user kept it (`references/reduced-motion.md`);
- re-trigger identical: writing the same target mid-flight looks identical unless the original cancelled first; a replay restarts only through a new keyframes rule that is not attached on the first render (`references/imperative-control.md`, restart);
- the callbacks the original fired still fire, at the same moments (`references/callbacks.md`);
- unmount mid-animation throws nothing;
- nothing else changed: same element tree and props, every handler that did more than write the shared value still attached (a `Pressable` swapped for `Animated.View` fails this), and every `Platform.select` arm converted.

Migrate three sites of differing shape first, compare them for consistent treatment, then continue. Keep a status file outside the repo and trust it plus `git diff` after an interruption. For each site, copy this block into the status file and tick each item:

```
- [ ] site: file, component, animated properties
- [ ] walk, per property: Q1 Q2 Q3 Q4 Q5 Q6 Q7 Q8 Q9 Q10 (or the question that ended it)
- [ ] verdict and reason
- [ ] checks: first render, end state, re-trigger, callbacks, unmount, nothing else changed
```

## 4. Verify

Typecheck and lint the changed files; run their tests (replacing a `useAnimatedStyle` result with plain style props changes snapshots and style assertions over that subtree, read the diff to confirm only the intended properties moved). When a simulator, emulator or device is available, run the app and watch the first frame and one re-trigger of each migrated site, where a missing fill mode or a dead driver shows. Say what you verified and what you did not.

## 5. Report

Lead with the numbers and the grouped reasons, nothing else:

```
Migrated 14 sites across 9 files. 6 need approval. 17 stay on shared values:
  9 track continuous input, 5 use withSpring, 3 have other readers.
```

Then ask what to expand. Offer: the applied sites (one row each: file, what it animates, transition or animation, and every behavior delta or `exact`, including a color midpoint that moved), the sites that need approval, or the kept sites. Show the applied rows in pages of ten; walk the Needs approval sites one at a time with the open question and the proposed diff, and apply each on a yes. Leave out recipes, memoization advice and per-site prose.
