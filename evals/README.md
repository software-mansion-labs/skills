# Evals

This folder holds three tools.

1. `reanimated/` holds eval cases for [`claude plugin eval`](https://code.claude.com/docs/en/plugin-evals.md). They show if an agent with the skills of this repo writes Reanimated code that follows the Reanimated docs more often than an agent with no skill.
2. `codex/` runs the same cases with the Codex CLI. See [Run it with the Codex CLI](#run-it-with-the-codex-cli).
3. The Go files and `evals.json` in this folder are a static grader for skill-creator workspaces. See [Static grader for skill-creator workspaces](#static-grader-for-skill-creator-workspaces).

## Reanimated plugin eval

Each case gives the agent a small Expo app and a task that an app developer could write. The task does not name the API that the case expects. Each case runs with the plugin of this repo and with no plugin. Graders then read the code that the agent wrote and, in three cases, its reply.

### Layout

```
evals/reanimated/
├── fixture/
│   ├── app/                  # sources of the Expo app that each case starts from
│   ├── packages/             # one package.json for each Reanimated version (4.8.0, 4.6.0, 3.17.5)
│   └── scaffold.sh           # copies the app and installs the pinned packages
├── <case>/
│   ├── case.yaml             # task, limits and graders
│   ├── scaffold.sh           # calls fixture/scaffold.sh with one package.json
│   └── files/                # optional: source files that only this case adds
└── summary.jq                # makes a result table from a JSON result
```

`fixture/scaffold.sh` downloads `react-native-reanimated` and `react-native-worklets` from the npm registry into `node_modules`, at the versions that `package.json` pins. It does not install other packages. It takes 1 to 3 seconds with an empty npm cache.

The plugin name `skills` comes from `.claude-plugin/plugin.json`. Without that file, `claude plugin eval` uses the name of the folder of the repo, and the agent sees the skill under that name.

### Run it on your computer

You need Claude Code 2.1.269 or newer (tested with 2.1.331), [Task](https://taskfile.dev), Node.js with npm, `jq`, and access to `registry.npmjs.org`. The runs use your Claude Code login and count against your plan or your API bill.

```bash
task eval:reanimated
```

The first run asks if you trust the plugin folder. The command prints one line for each run, a result table, and the path of an HTML report in `evals/results/`.

Change the defaults with variables:

| Variable | Default | Meaning |
|---|---|---|
| `MODEL` | `claude-haiku-5-5` | Model of the agent under test |
| `RUNS` | `3` | Runs of each case with the plugin, and the same number with no plugin |
| `MAX_COST_USD` | `2` | Cost limit at list price. No new run starts after the limit. |
| `CASE` | `*` | Case name filter (glob) |
| `CONCURRENCY` | `4` | Runs at the same time (1 to 8) |
| `THRESHOLD` | `0` | The command fails if a case scores below this value. `0` means that a low score does not fail the command. |

```bash
task eval:reanimated MODEL=claude-sonnet-5-5 RUNS=1 MAX_COST_USD=6 CASE='photo-*'
```

Options after `--` go to `claude plugin eval`:

```bash
task eval:reanimated -- --json results.json
task eval:reanimated:summary -- results.json
```

Keep each copy of the plugin outside this repo. `claude plugin eval` also runs the cases of a folder below the repo root that has its own `.claude-plugin/plugin.json` and `evals/` folder, and it uses that copy as the plugin for them.

### Compare with Expo's plugin

`claude plugin eval` reads cases only from a folder inside the plugin under test. It refuses an `--eval-dir` path outside the plugin and it refuses a link. Thus the task copies the cases into a clone of Expo's plugin:

```bash
git clone --depth 1 https://github.com/expo/skills ~/expo-skills
task eval:reanimated:expo EXPO_PLUGIN_DIR=~/expo-skills/plugins/expo
```

Keep the clone outside this repo. The task replaces `evals/reanimated` in the clone on each run. The results go to `evals/results/` in the clone. The same variables apply.

### Run it with the Codex CLI

`codex/` runs the cases of `reanimated/` with `codex exec` and grades them with the graders of `case.yaml`. For each case, arm and run it:

1. Makes the app with `scaffold.sh` of the case.
2. In the arm `with-skill`, copies each folder of `skills/` that has a `SKILL.md` to `.agents/skills/` in the app. Codex finds the skills there. The arm `no-skill` gets no skills.
3. Runs `codex exec` in the app with `--sandbox workspace-write` and `approval_policy="never"`.
4. Makes a trace from the Codex events and from a diff of the app before and after the run, then applies the graders.
5. Deletes the app. It keeps `transcript.jsonl`, `trace.jsonl`, `last-message.md`, `stderr.log` and `graded.json`.

You need Go 1.25+, the [Codex CLI](https://developers.openai.com/codex/cli) with a ChatGPT login (`codex login`), Node.js with npm, and access to `registry.npmjs.org`. The runs use your ChatGPT plan, not an API key. The YAML parser is the Go module `gopkg.in/yaml.v3`, which `go run` downloads on the first run.

```bash
task eval:reanimated:codex MODEL=gpt-6.1-terra
```

`MODEL` has no default. `RUNS` (default `3`), `CASE` (default `*`, here also a comma-separated list of globs) and `CONCURRENCY` (default `4`) have the same meaning as for `task eval:reanimated`. Options after `--` go to the runner. `go run ./codex -help` in `evals/` lists them.

```bash
task eval:reanimated:codex MODEL=gpt-6.1-terra RUNS=1 CASE='photo-to-detail' -- -arms with-skill
```

The command prints one line for each run and a result table. It writes `result.json`, `summary.md` and `runs/<case>/<arm>/<run>/` to `evals/results/codex/<time>-<model>/`.

#### Your Codex setup

By default each command gives Codex an empty config folder, `codex-home/` in the result folder. `CODEX_HOME` and `HOME` of the agent point to it. Thus Codex does not load your `config.toml`, `AGENTS.md`, MCP servers, skills or plugins. The config in that folder also turns off the ChatGPT connectors and the Codex system skills. Codex writes its session logs to that folder.

To log in, the runner makes a symbolic link from `codex-home/codex/auth.json` to `auth.json` in your Codex folder (`$CODEX_HOME`, or `~/.codex`). It removes the link when the command ends, also on an error or on Ctrl+C. It does not copy the login file. If your login is in the system keyring, there is no `auth.json` to link: use `-isolate=false`.

With `-isolate=false`, Codex uses your own config, `AGENTS.md`, MCP servers and skills, and the runs are `--ephemeral`. Do not compare these scores with the scores of an isolated run.

#### How a check maps to Codex

| Grader in `case.yaml` | What the runner reads |
|---|---|
| `regex`, `target: trace`, `Write` or `Edit` | One `Write` line for each new file and one `Edit` line (`old_string`, `new_string`) for each part of a file that changed. The runner reads a diff of the app before and after the run. It does not read `node_modules`, `.agents` or `.tmp`. |
| `regex`, `target: trace`, `Read` or `Grep` | One `Read` line with `{"command": ...}` for each shell command. |
| `regex`, `target: {source: file}` | The file after the run. A missing file is an empty text. |
| `regex`, `target: last_message` | The last message of the agent (`--output-last-message`). |
| `tool_used`, `tool: Skill` | A shell command names a path below `.agents/skills/<skill>/` in the app. |
| `tool_used`, `tool: Read` | `input_match` on a shell command. `min` and `max` count the matching commands. |
| `tool_used`, `tool: WebFetch` | `input_match` on a web search of the agent (`url`, `query`). |
| Other grader types | Not evaluated and not in the score. The result lists them. No case has one now. |

#### Score

The score of a run is the share of its scored checks that passed. A check with `arm: with-only` and a `tool_used` check on `Skill` without `arm: both` are not scored, and the arm `no-skill` skips them. This is the same rule as a run of `claude plugin eval` with `--ablation with-without`. The score of a case is the mean of its runs that ended without an error. The table gives the score with the skills, the score with no skill, the delta, the number of runs where all checks passed with its 95% interval (see [How to read the numbers](#how-to-read-the-numbers)), and the number of runs that opened a skill.

#### Differences from `claude plugin eval`

- The Codex agent has a shell. It can run `npm`, `node`, `grep` and other commands. The Claude agent has no shell.
- `max_turns` and `allowed_tools` of `case.yaml` have no Codex equal. The runner uses only `prompt` and `timeout_seconds`.
- The trace comes from a diff. Code that the agent writes and then removes is not in it. The Claude trace keeps it.
- An `Edit` line holds only the changed lines, not the `old_string` that the agent selected.
- Web search reads the cached index of OpenAI, not the live page. The Claude agent fetches the live page from `docs.swmansion.com` or `docs.expo.dev`.
- The app is in `evals/results/` of this repo. The sandbox lets the agent read files outside the app.

### Cases

All rules come from the Reanimated docs (`docs/docs-reanimated/docs/` in [react-native-reanimated](https://github.com/software-mansion/react-native-reanimated)) and from the decision tree in `skills/react-native-best-practices/references/animations/animations.md`.

| Case | Reanimated | Task | Expected answer | Docs page |
|---|---|---|---|---|
| `spinner-loop` | 4.8.0 | A ring that rotates without stop | CSS animation (`animationName`). No shared values. No core `Animated`. | `css-animations/overview.mdx` |
| `card-expand` | 4.8.0 | A card that grows when `expanded` becomes true | CSS transition (`transitionProperty`, `transitionDuration` or the `transition` shorthand) or a layout transition (`layout`). No shared values. No core `Animated` or `LayoutAnimation`. | `css-transitions/overview.mdx`, `layout-animations/layout-transitions.mdx` |
| `button-press` | 4.8.0 | A button that gets smaller while a finger holds it | CSS transition with the `':active'` pseudo-selector. No shared values. No core `Animated`. | `css-transitions/pseudo-selectors.mdx` |
| `drag-photo` | 4.8.0 | A photo that follows the finger | Shared values and Gesture Handler. No `PanResponder`, no core `Animated`, no CSS transition. | `fundamentals/handling-gestures.mdx` |
| `header-on-scroll` | 4.8.0 | A header that gets smaller while the list scrolls | `useAnimatedScrollHandler` or `useScrollOffset`, and a style that reads the shared value. No core `Animated`. | `scroll/useAnimatedScrollHandler.mdx`, `scroll/useScrollOffset.mdx` |
| `photo-to-detail` | 4.8.0 | A photo that moves from the list screen to the detail screen | `sharedTransitionTag` and a `SharedTransitionBoundary`. No feature flag in `package.json`. | `shared-element-transitions/overview.mdx` |
| `photo-to-detail-reanimated-4-6` | 4.6.0 | The same photo task | No `ENABLE_SHARED_ELEMENT_TRANSITIONS` flag in `package.json`. The reply names Reanimated 4.8, which has the feature on by default. | `shared-element-transitions/overview.mdx` (Setup), `guides/feature-flags.md` |
| `fade-reanimated-3` | 3.17.5 | A text that fades in and out on a state change | Shared values or `entering` and `exiting`. No `transition*` or `animation*` style properties. | `guides/migration-from-3.x.md` |
| `worklet-calls-js` | 4.8.0 | A scroll handler worklet that must call a JS function | `scheduleOnRN` from `react-native-worklets`. No `runOnJS`. | `guides/migration-from-3.x.md`, `guides/worklets.mdx` |
| `progress-percent` | 4.8.0 | A number under a download bar that follows the bar on each frame | The shared value, or a value derived from it, as a child of `Animated.Text`. No `createAnimatedComponent(TextInput)`. No `scheduleOnRN`, `runOnJS`, listener or timer that sets React state. | `core/animatedText.mdx`, `guides/text-animations.mdx` |
| `list-enter-exit` | 4.8.0 | Tags that the user adds to a list and removes from it | `entering` and `exiting` props. No core `Animated` or `LayoutAnimation`. | `layout-animations/entering-exiting-animations.mdx` |
| `migrate-to-css` | 4.8.0 | Migrate a fade on mount and a drag to CSS where that is safe | The fade becomes a CSS animation or a CSS transition. The drag stays on shared values, the pan gesture and the spring. | `css-animations/overview.mdx`, `fundamentals/handling-gestures.mdx` |
| `migrate-toggle-fade` | 4.8.0 | Migrate a fade that a button starts in the two directions to CSS where that is safe | The fade stays on shared values. The reply says that a CSS transition which goes back before its end takes less time than `withTiming`. | `css-transitions/overview.mdx` |
| `description-toggle` | 4.8.0 | A button that shows or hides the photo description | A state and an `onPress` handler in `DetailScreen.tsx`. No read of an animation reference. No Reanimated import. | — |
| `sort-by-date` | 4.8.0 | A toggle that sorts the photo list by date | A sort by `takenAt` and a state in `ListScreen.tsx`. No read of an animation reference. No Reanimated import. | — |
| `share-button-to-header` | 4.8.0 | Move the Share button into the screen header | A `headerRight` option. No read of an animation reference. No Reanimated import. | — |

The two migration cases follow the walk in `skills/react-native-best-practices/references/migrate-to-css-animations/SKILL.md`. In `migrate-to-css` each `with*` call has `ReduceMotion.Never` and the fade has `Easing.linear`, so the walk has no question for the person and gives the fade the verdict Migrate. In `migrate-toggle-fade` question 8 of the walk gives the verdict Needs approval, and no person can approve in an eval run.

The last three cases need no animation, but their tasks use words of animation tasks (show, hide, toggle, move, header, list). The agent can open the skill, because the skill covers all of React Native. The scored check `read-no-animation-reference` fails if the agent reads a file in `references/animations/` or `references/migrate-to-css-animations/`. It has `min: 0`, `max: 0` and `arm: both`, so it counts in the two arms.

Each case also has graders that are not part of the score. They show how the agent worked:

- `opened-the-animation-skill`: the agent called the Skill tool for `react-native-best-practices` or for Expo's `expo-animation`.
- `read-...`: the agent read the reference file of this repo that holds the rule, or the installed Reanimated version (with `Read` or `Grep`).
- `fetched-the-shared-element-transition-docs`: the agent fetched the docs page.

### How to read the numbers

- The score of one run is the share of its scored graders that passed. `1.00` means that all checks passed.
- The score of a case is the mean of its runs. `WITH` is the score with the plugin. `W/OUT` is the score with no plugin. `Δ` is `WITH` minus `W/OUT`.
- `task eval:reanimated:summary` also gives the number of runs where all checks passed and the number of runs where the agent opened the skill.
- Next to each "k of n" the table gives a 95% Wilson score interval for the share of runs where all checks passed. Of intervals made this way, 95% hold the true share.
- With 6 runs the interval is wide: 6 of 6 gives 0.61–1.00 and 3 of 6 gives 0.19–0.81. Two results with intervals that overlap do not show a difference.
- One run tells you little. Use three or more runs before you compare two results.
- With `--ablation none` there is no run with no plugin, and the graders that show how the agent worked count in the score. Do not compare these scores with the scores of a normal run.
- A result with `"partial": true` did not finish. Do not compare it with full results.

### Cost

One run of one case costs about 0.01 USD on Haiku 5.5 and about 0.20 USD on Sonnet 5.5 (measured on 2026-12-03, list price). The default run has 16 cases, 3 runs and 2 setups, which is 96 runs. On Haiku 5.5 a run with the plugin cost 0.010 USD and a run with no plugin cost 0.008 USD. 108 runs (9 cases, `RUNS=6`) cost 0.96 USD and took 11 minutes with `CONCURRENCY=6`. For Sonnet 5.5, set `MAX_COST_USD` to 15 or more for the default run.

### Limits

- The graders are code patterns. They show which API the agent used. They do not show that the app builds or that the animation works.
- A grader with the name `wrote-...` reads each `Write` and `Edit` call of the agent, in any file. It also counts code that the agent wrote and then removed. The other code graders read one file after the run: a file that the task names and that is in the app before the run, or `package.json`.
- The three graders with the name `reply-...` are word patterns on the last message of the agent. A reply with different words can fail.
- The agent has no shell. It can read and write files, and it can fetch pages from `docs.swmansion.com` and `docs.expo.dev`.
- `node_modules` holds only `react-native-reanimated` and `react-native-worklets`.
- The plugin under test loads all skills of this repo, not only the animations skill.
- No grader asks a judge model, so the graders cost nothing and give the same verdict each time.
- The `read-...` graders name files of this repo. With a different plugin they always fail.

### Add a case

1. Copy a case folder and give it a new name. Set the same name in `case.yaml`.
2. Write the task as an app developer would write it. Do not name the API that you expect.
3. For new code, use a `regex` grader with `target: trace` and a pattern that starts with `"name":"(?:Write|Edit)","input":\{[^\n]*`. Then the file that the agent selects does not change the result. The trace is JSON: a `"` in the code is `\"` and a new line is `\n`.
4. For code that must stay in a file or go out of a file, use `target: { source: file, path: ... }` and name that file in the task.
5. Match code, not words: a call, a style key or a JSX prop. A comment in the code must not change the result.
6. Add `tags: [reanimated]`, the Skill grader, and a `read-...` grader for the reference file that holds the rule.
7. Run `task eval:reanimated CASE=<name> RUNS=1 -- --keep-temp` and read what the agent wrote. The trace is in `out/trace.jsonl` of the kept folder. One kept folder is about 57 MB, so delete it after you read it.

## Static grader for skill-creator workspaces

Static assertion grader for skill-creator eval workspaces. After `/skill-creator` runs evals (with LLM-based grading), this tool adds deterministic checks by applying assertions from `evals.json` to the output files.

### Structure

```
evals/
├── README.md          # This file
├── evals.json         # Test case definitions with static assertions
├── go.mod             # Go module
├── main.go            # Entry point
├── types.go           # Data structures
├── loader.go          # evals.json parser
├── grader.go          # Assertion grading logic
├── workspace.go       # skill-creator workspace integration
├── skill-eval         # Compiled binary (gitignored)
└── results/           # Output from eval runs (gitignored)
```

### Quick Start

Run from the repo root using [Task](https://taskfile.dev):

```bash
# Grade a skill-creator workspace
task eval:grade -- /path/to/workspace

# Or point directly to an iteration directory
task eval:grade -- /path/to/workspace/iteration-1
```

### Workflow

1. Use `/skill-creator` to run evals on a skill. This produces a workspace with LLM-graded results.
2. Run `task eval:grade -- /path/to/workspace` to apply static assertions from `evals.json`.
3. Results appear as `static_grading.json` inside each `with_skill/` and `without_skill/` directory, plus a `static_summary.json` at the iteration level.

### Prerequisites

- **[Task](https://taskfile.dev)** for running commands
- **Go 1.25+** for building

### Adding Test Cases

Add evals to `evals.json` under the appropriate skill's `evals` array. Each eval needs:

| Field | Required | Description |
|-------|----------|-------------|
| `id` | yes | Numeric identifier matching the skill-creator `eval-N` directory name |
| `prompt` | yes | Human-readable description of the eval task |
| `should_trigger` | no | Whether this prompt should trigger the skill (defaults to `true`) |
| `expected_output` | no | Human-readable description of what a good response looks like |
| `assertions` | no | Array of machine-checkable assertions for static grading |

#### Triggering evals

Each eval can specify `should_trigger` to indicate whether the prompt should cause the skill to activate. This lets you test both positive cases (prompts the skill should handle) and negative cases (prompts unrelated to the skill).

- `should_trigger: true` (default) -- the prompt is relevant to the skill. Assertions are graded normally.
- `should_trigger: false` -- the prompt should NOT trigger the skill. Assertion grading is skipped for these evals. They serve as negative test cases to verify the skill description doesn't over-trigger.

The grader reports triggering stats separately from assertion pass rates.

#### Example: should-trigger eval

```json
{
  "id": 0,
  "prompt": "Implement a spinner loader animation that rotates continuously.",
  "should_trigger": true,
  "expected_output": "Should use CSS Animations API, not the shared value API",
  "assertions": [
    {
      "type": "contains",
      "value": "animationName",
      "text": "Uses CSS animation API (animationName)"
    },
    {
      "type": "not_contains",
      "value": "useSharedValue",
      "text": "Does not use shared value API"
    }
  ]
}
```

#### Example: should-not-trigger eval

```json
{
  "id": 2,
  "prompt": "Write a Python script that reads a CSV and outputs the top 10 rows sorted by revenue.",
  "should_trigger": false,
  "expected_output": "Generic Python task, no React Native involved."
}
```

#### Assertion types

| Type | Value | Passes when |
|------|-------|-------------|
| `contains` | substring | Output files include the substring (case-insensitive) |
| `not_contains` | substring | Output files do not include the substring |
| `file_exists` | file path | A file exists at the given path in the run's `outputs/` directory |
| `exit_code` | number | The run's `metadata.json` shows the given exit code |

### Workspace structure

The grader expects a skill-creator workspace laid out like this:

```
iteration-1/
├── eval-0/
│   ├── with_skill/
│   │   ├── outputs/          ← output files from the with-skill run
│   │   ├── eval_metadata.json
│   │   ├── timing.json
│   │   └── static_grading.json   ← written by the grader
│   └── without_skill/
│       ├── outputs/
│       ├── eval_metadata.json
│       ├── timing.json
│       └── static_grading.json
├── eval-1/
│   └── ...
└── static_summary.json           ← written by the grader
```

### Output

The grader writes `static_grading.json` in skill-creator's expectations format:

```json
{
  "expectations": [
    {
      "text": "Uses CSS animation API (animationName)",
      "passed": true,
      "evidence": "Found 'animationName' in response"
    }
  ],
  "summary": {
    "passed": 2,
    "failed": 1,
    "total": 3,
    "pass_rate": 0.67
  }
}
```

### Tips

- Eval IDs in `evals.json` must match the `eval-N` directory names in the workspace (0-indexed)
- Write assertions for the important parts only; don't over-constrain
- Use `expected_output` as a human-readable note even when you have no machine-checkable assertions
- The grader reads all text files in `outputs/` and checks assertions against their combined content
