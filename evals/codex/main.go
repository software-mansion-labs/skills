// Command codex runs the claude plugin eval cases of evals/reanimated with `codex exec` and grades them.
package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	withSkill             = "with-skill"
	noSkill               = "no-skill"
	defaultTimeoutSeconds = 600
)

var (
	skillPath     = regexp.MustCompile(`[\w./{},@*-]*\.agents/skills/[\w./{},@*-]*`)
	braceGroup    = regexp.MustCompile(`\{([^{}]*)\}`)
	rateLimitText = regexp.MustCompile(`(?i)rate.?limit|usage limit|too many requests|429`)

	snapshotIgnoredDirectories = []string{"node_modules", ".agents", ".tmp"}
)

// isolatedConfig turns off the ChatGPT account connectors, the recommended plugins and the Codex system skills.
const isolatedConfig = `[features]
apps = false
plugins = false
remote_plugin = false

[skills.bundled]
enabled = false
`

type options struct {
	model       string
	casesDir    string
	skillsDir   string
	outputDir   string
	arms        []string
	casePattern string
	runs        int
	concurrency int
	isolate     bool
}

type evalCase struct {
	Name      string `yaml:"name"`
	Execution struct {
		Prompt         string `yaml:"prompt"`
		TimeoutSeconds int    `yaml:"timeout_seconds"`
	} `yaml:"execution"`
	Graders   []grader `yaml:"graders"`
	directory string
}

type grader struct {
	Name       string      `yaml:"name"`
	Type       string      `yaml:"type"`
	Target     regexTarget `yaml:"target"`
	Pattern    string      `yaml:"pattern"`
	Flags      string      `yaml:"flags"`
	Match      string      `yaml:"match"`
	Tool       string      `yaml:"tool"`
	InputMatch string      `yaml:"input_match"`
	Min        *int        `yaml:"min"`
	Max        *int        `yaml:"max"`
	Arm        string      `yaml:"arm"`
	expression *regexp.Regexp
}

// regexTarget is `trace`, `last_message`, or `{source: file, path: ...}` in a case file.
type regexTarget struct {
	kind string
	path string
}

type isolatedHome struct {
	root string
}

type job struct {
	evalCase  evalCase
	arm       string
	run       int
	model     string
	skillsDir string
	directory string
	home      *isolatedHome
}

type runResult struct {
	Case         string        `json:"case"`
	Arm          string        `json:"arm"`
	Run          int           `json:"run"`
	Status       string        `json:"status"`
	Seconds      int           `json:"seconds"`
	Score        *float64      `json:"score"`
	OpenedSkill  bool          `json:"opened_skill"`
	Checks       []checkResult `json:"checks"`
	ChangedFiles []string      `json:"changed_files"`
	SkillsNamed  []string      `json:"skills_named"`
	Tokens       tokenUsage    `json:"tokens"`
}

type checkResult struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	WithOnly bool   `json:"with_only"`
	Scored   bool   `json:"scored"`
	Status   string `json:"status"`
	tool     string
}

type tokenUsage struct {
	InputTokens           int `json:"input_tokens"`
	CachedInputTokens     int `json:"cached_input_tokens"`
	OutputTokens          int `json:"output_tokens"`
	ReasoningOutputTokens int `json:"reasoning_output_tokens"`
}

type codexEvent struct {
	Type  string      `json:"type"`
	Item  *codexItem  `json:"item"`
	Usage *tokenUsage `json:"usage"`
	raw   string
}

type codexItem struct {
	Type    string `json:"type"`
	Command string `json:"command"`
	Query   string `json:"query"`
	Action  struct {
		URL   string `json:"url"`
		Query string `json:"query"`
	} `json:"action"`
}

// toolCall names a Codex action with the tool name and input fields of a claude plugin eval trace,
// so that the graders of the case files match it.
type toolCall struct {
	Name  string `json:"name"`
	Input any    `json:"input"`
}

type commandInput struct {
	Command string `json:"command"`
}

type skillInput struct {
	Skill string `json:"skill"`
}

type webInput struct {
	URL   string `json:"url"`
	Query string `json:"query"`
}

type writeInput struct {
	FilePath string `json:"file_path"`
	Content  string `json:"content"`
}

type editInput struct {
	FilePath  string `json:"file_path"`
	OldString string `json:"old_string"`
	NewString string `json:"new_string"`
}

type notEvaluatedCheck struct {
	Case  string `json:"case"`
	Check string `json:"check"`
	Type  string `json:"type"`
}

type suiteResult struct {
	Model        string              `json:"model"`
	Isolated     bool                `json:"isolated"`
	Runs         []runResult         `json:"runs"`
	NotEvaluated []notEvaluatedCheck `json:"not_evaluated"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	opts, err := parseOptions()
	if err != nil {
		return err
	}
	cases, err := loadCases(opts.casesDir, opts.casePattern)
	if err != nil {
		return err
	}
	if err := checkCodex(); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := os.MkdirAll(opts.outputDir, 0o755); err != nil {
		return err
	}

	var home *isolatedHome
	if opts.isolate {
		home = &isolatedHome{root: filepath.Join(opts.outputDir, "codex-home")}
		if err := home.linkLogin(); err != nil {
			return err
		}
		defer home.unlinkLogin()
	}
	results := runJobs(ctx, makeJobs(opts, cases, home), opts.concurrency)
	if ctx.Err() != nil {
		return errors.New("stopped before all runs ended")
	}
	return writeResult(opts, results)
}

func parseOptions() (options, error) {
	var opts options
	var arms string
	flag.StringVar(&opts.model, "model", "", "Codex model of the agent under test (required)")
	flag.StringVar(&opts.casesDir, "cases-dir", "", "folder with one folder for each case (default: evals/reanimated of this repo)")
	flag.StringVar(&opts.skillsDir, "skills-dir", "", "skills to install in the arm with-skill (default: skills of this repo)")
	flag.StringVar(&opts.outputDir, "output", "", "result folder (default: evals/results/codex/<time>-<model> of this repo)")
	flag.StringVar(&arms, "arms", withSkill+","+noSkill, "comma-separated arms: "+withSkill+", "+noSkill)
	flag.StringVar(&opts.casePattern, "case", "*", "case name filters: globs, comma-separated")
	flag.IntVar(&opts.runs, "runs", 3, "runs of each case in each arm")
	flag.IntVar(&opts.concurrency, "concurrency", 4, "runs at the same time")
	flag.BoolVar(&opts.isolate, "isolate", true, "give codex an empty config folder that links to your login; -isolate=false uses your own Codex config")
	flag.Parse()

	if opts.model == "" {
		return opts, errors.New("-model is required")
	}
	if opts.runs < 1 || opts.concurrency < 1 {
		return opts, errors.New("-runs and -concurrency must be 1 or more")
	}
	opts.arms = strings.Split(arms, ",")
	for _, arm := range opts.arms {
		if arm != withSkill && arm != noSkill {
			return opts, fmt.Errorf("unknown arm %q: use %s or %s", arm, withSkill, noSkill)
		}
	}
	if err := fillDefaultPaths(&opts); err != nil {
		return opts, err
	}
	return opts, nil
}

func fillDefaultPaths(opts *options) error {
	if opts.casesDir == "" || opts.skillsDir == "" || opts.outputDir == "" {
		root, err := repoRoot()
		if err != nil {
			return err
		}
		opts.casesDir = cmp.Or(opts.casesDir, filepath.Join(root, "evals", "reanimated"))
		opts.skillsDir = cmp.Or(opts.skillsDir, filepath.Join(root, "skills"))
		runName := time.Now().Format("20060102-150405") + "-" + opts.model
		opts.outputDir = cmp.Or(opts.outputDir, filepath.Join(root, "evals", "results", "codex", runName))
	}
	for _, dir := range []*string{&opts.casesDir, &opts.skillsDir, &opts.outputDir} {
		absolute, err := filepath.Abs(*dir)
		if err != nil {
			return err
		}
		*dir = absolute
	}
	return nil
}

func repoRoot() (string, error) {
	output, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", errors.New("cannot find the repo root: run this command inside the skills repo, or pass -cases-dir, -skills-dir and -output")
	}
	return strings.TrimSpace(string(output)), nil
}

func loadCases(casesDir, patterns string) ([]evalCase, error) {
	caseFiles, err := filepath.Glob(filepath.Join(casesDir, "*", "case.yaml"))
	if err != nil {
		return nil, err
	}
	var cases []evalCase
	for _, caseFile := range caseFiles {
		evalCase, err := readCase(caseFile)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", caseFile, err)
		}
		matched, err := matchesAny(strings.Split(patterns, ","), evalCase.Name)
		if err != nil {
			return nil, fmt.Errorf("-case: %w", err)
		}
		if matched {
			cases = append(cases, evalCase)
		}
	}
	if len(cases) == 0 {
		return nil, fmt.Errorf("no case in %s matches %q", casesDir, patterns)
	}
	return cases, nil
}

func readCase(caseFile string) (evalCase, error) {
	var evalCase evalCase
	content, err := os.ReadFile(caseFile)
	if err != nil {
		return evalCase, err
	}
	if err := yaml.Unmarshal(content, &evalCase); err != nil {
		return evalCase, err
	}
	evalCase.directory = filepath.Dir(caseFile)
	evalCase.Execution.Prompt = strings.TrimSpace(evalCase.Execution.Prompt)
	if evalCase.Execution.TimeoutSeconds == 0 {
		evalCase.Execution.TimeoutSeconds = defaultTimeoutSeconds
	}
	for i := range evalCase.Graders {
		if err := evalCase.Graders[i].compile(); err != nil {
			return evalCase, fmt.Errorf("grader %s: %w", evalCase.Graders[i].Name, err)
		}
	}
	return evalCase, nil
}

func (target *regexTarget) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		target.kind = node.Value
		return nil
	}
	var file struct {
		Source string `yaml:"source"`
		Path   string `yaml:"path"`
	}
	if err := node.Decode(&file); err != nil {
		return err
	}
	target.kind, target.path = file.Source, file.Path
	return nil
}

func (g *grader) compile() error {
	var pattern string
	switch g.Type {
	case "regex":
		pattern = g.Pattern
		if g.Flags != "" {
			pattern = "(?" + g.Flags + ")" + pattern
		}
	case "tool_used":
		pattern = g.InputMatch
	default:
		return nil
	}
	expression, err := regexp.Compile(pattern)
	g.expression = expression
	return err
}

func matchesAny(patterns []string, name string) (bool, error) {
	for _, pattern := range patterns {
		if matched, err := path.Match(pattern, name); matched || err != nil {
			return matched, err
		}
	}
	return false, nil
}

func checkCodex() error {
	if _, err := exec.LookPath("codex"); err != nil {
		return errors.New("codex is not on PATH: install the Codex CLI (https://developers.openai.com/codex/cli)")
	}
	if err := exec.Command("codex", "login", "status").Run(); err != nil {
		return errors.New("codex is not logged in: run `codex login` and sign in with your ChatGPT account")
	}
	return nil
}

func (home *isolatedHome) linkLogin() error {
	login := filepath.Join(userCodexHome(), "auth.json")
	if _, err := os.Stat(login); err != nil {
		return fmt.Errorf("no Codex login file at %s: run `codex login`, or pass -isolate=false if your login is in the system keyring", login)
	}
	for _, dir := range []string{home.codexHome(), home.userHome()} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(home.codexHome(), "config.toml"), []byte(isolatedConfig), 0o600); err != nil {
		return err
	}
	home.unlinkLogin()
	return os.Symlink(login, home.loginLink())
}

func (home *isolatedHome) unlinkLogin() {
	if err := os.Remove(home.loginLink()); err != nil && !errors.Is(err, fs.ErrNotExist) {
		fmt.Fprintf(os.Stderr, "error: remove the login link %s by hand: %v\n", home.loginLink(), err)
	}
}

func userCodexHome() string {
	if codexHome := os.Getenv("CODEX_HOME"); codexHome != "" {
		return codexHome
	}
	userHome, _ := os.UserHomeDir()
	return filepath.Join(userHome, ".codex")
}

func (home *isolatedHome) codexHome() string { return filepath.Join(home.root, "codex") }
func (home *isolatedHome) userHome() string  { return filepath.Join(home.root, "home") }
func (home *isolatedHome) loginLink() string { return filepath.Join(home.codexHome(), "auth.json") }

func (home *isolatedHome) environment() []string {
	return append(os.Environ(), "CODEX_HOME="+home.codexHome(), "HOME="+home.userHome())
}

func makeJobs(opts options, cases []evalCase, home *isolatedHome) []job {
	var jobs []job
	for _, evalCase := range cases {
		for _, arm := range opts.arms {
			for run := 1; run <= opts.runs; run++ {
				jobs = append(jobs, job{
					evalCase:  evalCase,
					arm:       arm,
					run:       run,
					model:     opts.model,
					skillsDir: opts.skillsDir,
					directory: filepath.Join(opts.outputDir, "runs", evalCase.Name, arm, fmt.Sprint(run)),
					home:      home,
				})
			}
		}
	}
	return jobs
}

func runJobs(ctx context.Context, jobs []job, concurrency int) []runResult {
	results := make([]runResult, len(jobs))
	queue := make(chan int)
	var workers sync.WaitGroup
	for range concurrency {
		workers.Go(func() {
			for index := range queue {
				results[index] = runJob(ctx, jobs[index])
			}
		})
	}
	for index := range jobs {
		if ctx.Err() != nil {
			break
		}
		queue <- index
	}
	close(queue)
	workers.Wait()
	return results
}

func runJob(ctx context.Context, job job) runResult {
	result := runResult{Case: job.evalCase.Name, Arm: job.arm, Run: job.run}
	app, baseline, err := prepareApp(ctx, job)
	if err != nil {
		result.Status = "error: " + err.Error()
		printProgress(job, result)
		return result
	}
	defer os.RemoveAll(filepath.Join(job.directory, "tmp"))
	defer os.RemoveAll(app)

	seconds, exitErr := runCodex(ctx, job, app)
	events := readEvents(filepath.Join(job.directory, "transcript.jsonl"))
	calls := toolCalls(events, baseline, app)
	lastMessage := readText(filepath.Join(job.directory, "last-message.md"))
	result.Status = runStatus(exitErr, events)
	result.Seconds = seconds
	result.Tokens = sumTokens(events)
	for _, g := range job.evalCase.Graders {
		check := grade(g, job.arm, calls, app, lastMessage)
		result.Checks = append(result.Checks, check)
		result.OpenedSkill = result.OpenedSkill || (check.tool == "Skill" && check.Status == "passed")
	}
	if result.Status == "ok" {
		result.Score = score(result.Checks)
	}
	result.ChangedFiles, result.SkillsNamed = summarizeCalls(calls)

	if err := writeTrace(filepath.Join(job.directory, "trace.jsonl"), calls); err != nil {
		result.Status = "error: " + err.Error()
	}
	if err := writeJSON(filepath.Join(job.directory, "graded.json"), result); err != nil {
		result.Status = "error: " + err.Error()
	}
	printProgress(job, result)
	return result
}

func prepareApp(ctx context.Context, job job) (string, map[string]string, error) {
	app := filepath.Join(job.directory, "app")
	scratch := filepath.Join(job.directory, "tmp")
	if err := os.RemoveAll(job.directory); err != nil {
		return "", nil, err
	}
	for _, dir := range []string{app, scratch} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", nil, err
		}
	}
	scaffold := exec.CommandContext(ctx, "bash", filepath.Join(job.evalCase.directory, "scaffold.sh"))
	scaffold.Dir = app
	scaffold.Env = append(os.Environ(), "TMPDIR="+scratch)
	if output, err := scaffold.CombinedOutput(); err != nil {
		return "", nil, fmt.Errorf("scaffold.sh: %v: %s", err, bytes.TrimSpace(output))
	}
	baseline, err := snapshot(app)
	if err != nil {
		return "", nil, err
	}
	if job.arm == withSkill {
		if err := installSkills(job.skillsDir, filepath.Join(app, ".agents", "skills")); err != nil {
			return "", nil, fmt.Errorf("install skills: %w", err)
		}
	}
	return app, baseline, nil
}

func snapshot(app string) (map[string]string, error) {
	files := map[string]string{}
	err := filepath.WalkDir(app, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && slices.Contains(snapshotIgnoredDirectories, entry.Name()) {
			return filepath.SkipDir
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		content, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		relative, _ := filepath.Rel(app, file)
		files[relative] = string(content)
		return nil
	})
	return files, err
}

func installSkills(skillsDir, target string) error {
	entries, err := os.ReadDir(skillsDir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		skill := filepath.Join(skillsDir, entry.Name())
		if _, err := os.Stat(filepath.Join(skill, "SKILL.md")); err != nil {
			continue
		}
		if err := os.CopyFS(filepath.Join(target, entry.Name()), os.DirFS(skill)); err != nil {
			return err
		}
	}
	return nil
}

func runCodex(ctx context.Context, job job, app string) (int, error) {
	transcript, err := os.Create(filepath.Join(job.directory, "transcript.jsonl"))
	if err != nil {
		return 0, err
	}
	defer transcript.Close()
	stderr, err := os.Create(filepath.Join(job.directory, "stderr.log"))
	if err != nil {
		return 0, err
	}
	defer stderr.Close()

	timeout := time.Duration(job.evalCase.Execution.TimeoutSeconds) * time.Second
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	command := exec.CommandContext(runCtx, "codex", codexArguments(job)...)
	command.Dir = app
	command.Stdout = transcript
	command.Stderr = stderr
	if job.home != nil {
		command.Env = job.home.environment()
	}
	started := time.Now()
	err = command.Run()
	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		err = context.DeadlineExceeded
	}
	return int(time.Since(started).Round(time.Second).Seconds()), err
}

func codexArguments(job job) []string {
	arguments := []string{
		"exec",
		"--model", job.model,
		"--json",
		"--output-last-message", filepath.Join(job.directory, "last-message.md"),
		"--sandbox", "workspace-write",
		"--config", `approval_policy="never"`,
		"--config", `project_root_markers=["package.json"]`,
		"--skip-git-repo-check",
	}
	if job.home == nil {
		arguments = append(arguments, "--ephemeral")
	}
	return append(arguments, job.evalCase.Execution.Prompt)
}

func readEvents(transcript string) []codexEvent {
	var events []codexEvent
	for line := range strings.SplitSeq(readText(transcript), "\n") {
		var event codexEvent
		if json.Unmarshal([]byte(line), &event) == nil {
			event.raw = line
			events = append(events, event)
		}
	}
	return events
}

func toolCalls(events []codexEvent, baseline map[string]string, app string) []toolCall {
	var calls []toolCall
	var commands []string
	for _, event := range events {
		if event.Type == "item.completed" && event.Item != nil && event.Item.Type == "command_execution" {
			commands = append(commands, event.Item.Command)
			calls = append(calls, toolCall{"Read", commandInput{event.Item.Command}})
		}
	}
	for _, skill := range skillsNamed(commands, app) {
		calls = append(calls, toolCall{"Skill", skillInput{skill}})
	}
	for _, event := range events {
		if event.Type == "item.completed" && event.Item != nil && event.Item.Type == "web_search" {
			calls = append(calls, toolCall{"WebFetch", webInput{event.Item.Action.URL, cmp.Or(event.Item.Query, event.Item.Action.Query)}})
		}
	}
	after, err := snapshot(app)
	if err != nil {
		return calls
	}
	return append(calls, fileWrites(baseline, after, app)...)
}

func skillsNamed(commands []string, app string) []string {
	var skills []string
	for _, command := range commands {
		for _, match := range skillPath.FindAllString(command, -1) {
			for _, skillFile := range expandBraces(match) {
				outsideApp := strings.HasPrefix(skillFile, "/") || strings.HasPrefix(skillFile, "~")
				if outsideApp && !strings.HasPrefix(skillFile, app) {
					continue
				}
				_, afterSkills, _ := strings.Cut(skillFile, ".agents/skills/")
				name, _, _ := strings.Cut(afterSkills, "/")
				if name != "" && !slices.Contains(skills, name) {
					skills = append(skills, name)
				}
			}
		}
	}
	return skills
}

func expandBraces(text string) []string {
	group := braceGroup.FindStringSubmatchIndex(text)
	if group == nil {
		return []string{text}
	}
	var expanded []string
	for option := range strings.SplitSeq(text[group[2]:group[3]], ",") {
		expanded = append(expanded, expandBraces(text[:group[0]]+option+text[group[1]:])...)
	}
	return expanded
}

func fileWrites(before, after map[string]string, app string) []toolCall {
	var calls []toolCall
	for _, relative := range slices.Sorted(maps.Keys(after)) {
		filePath := filepath.Join(app, relative)
		content := after[relative]
		previous, existed := before[relative]
		switch {
		case !existed:
			calls = append(calls, toolCall{"Write", writeInput{filePath, content}})
		case previous != content:
			for _, hunk := range changedHunks(previous, content) {
				calls = append(calls, toolCall{"Edit", editInput{filePath, hunk[0], hunk[1]}})
			}
		}
	}
	return calls
}

// changedHunks returns the old and new text of each part of a line diff that adds or replaces lines.
func changedHunks(before, after string) [][2]string {
	oldLines, newLines := splitLines(before), splitLines(after)
	lengths := commonSubsequenceLengths(oldLines, newLines)
	var hunks [][2]string
	i, j, hunkStartOld, hunkStartNew := 0, 0, 0, 0
	flush := func() {
		if j > hunkStartNew {
			hunks = append(hunks, [2]string{strings.Join(oldLines[hunkStartOld:i], ""), strings.Join(newLines[hunkStartNew:j], "")})
		}
	}
	for i < len(oldLines) || j < len(newLines) {
		switch {
		case i < len(oldLines) && j < len(newLines) && oldLines[i] == newLines[j]:
			flush()
			i, j = i+1, j+1
			hunkStartOld, hunkStartNew = i, j
		case j < len(newLines) && (i == len(oldLines) || lengths[i][j+1] >= lengths[i+1][j]):
			j++
		default:
			i++
		}
	}
	flush()
	return hunks
}

func splitLines(text string) []string {
	lines := strings.SplitAfter(text, "\n")
	if lines[len(lines)-1] == "" {
		return lines[:len(lines)-1]
	}
	return lines
}

// commonSubsequenceLengths gives at [i][j] the length of the longest common subsequence of a[i:] and b[j:].
func commonSubsequenceLengths(a, b []string) [][]int {
	lengths := make([][]int, len(a)+1)
	for i := range lengths {
		lengths[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lengths[i][j] = lengths[i+1][j+1] + 1
			} else {
				lengths[i][j] = max(lengths[i+1][j], lengths[i][j+1])
			}
		}
	}
	return lengths
}

func readText(file string) string {
	content, _ := os.ReadFile(file)
	return string(content)
}

func runStatus(exitErr error, events []codexEvent) string {
	if errors.Is(exitErr, context.DeadlineExceeded) {
		return "timeout"
	}
	completed := false
	detail := ""
	for _, event := range events {
		switch event.Type {
		case "turn.completed":
			completed = true
		case "turn.failed", "error":
			detail = event.raw
		}
	}
	if detail == "" && exitErr == nil && completed {
		return "ok"
	}
	if detail == "" {
		detail = fmt.Sprintf("exit: %v", exitErr)
	}
	detail = detail[:min(len(detail), 300)]
	if rateLimitText.MatchString(detail) {
		return "rate-limited: " + detail
	}
	return "error: " + detail
}

func sumTokens(events []codexEvent) tokenUsage {
	var total tokenUsage
	for _, event := range events {
		if event.Type == "turn.completed" && event.Usage != nil {
			total.InputTokens += event.Usage.InputTokens
			total.CachedInputTokens += event.Usage.CachedInputTokens
			total.OutputTokens += event.Usage.OutputTokens
			total.ReasoningOutputTokens += event.Usage.ReasoningOutputTokens
		}
	}
	return total
}

// grade follows the two-arm rules of claude plugin eval: a check with `arm: with-only` and a
// `tool_used` check on Skill without `arm: both` do not count in the score, and the arm no-skill skips them.
func grade(g grader, arm string, calls []toolCall, app, lastMessage string) checkResult {
	withOnly := g.Arm == "with-only" || (g.Type == "tool_used" && g.Tool == "Skill" && g.Arm != "both")
	check := checkResult{Name: g.Name, Type: g.Type, WithOnly: withOnly, Scored: !withOnly, tool: g.Tool}
	if withOnly && arm == noSkill {
		check.Status, check.Scored = "skipped", false
		return check
	}
	var passed bool
	switch g.Type {
	case "regex":
		passed = regexPasses(g, calls, app, lastMessage)
	case "tool_used":
		passed = toolUseCountInRange(g, calls)
	default:
		check.Status, check.Scored = "not evaluated", false
		return check
	}
	check.Status = map[bool]string{true: "passed", false: "failed"}[passed]
	return check
}

func regexPasses(g grader, calls []toolCall, app, lastMessage string) bool {
	var text string
	switch g.Target.kind {
	case "trace":
		text = traceText(calls)
	case "last_message":
		text = lastMessage
	case "file":
		text = readText(filepath.Join(app, g.Target.path))
	}
	found := g.expression.MatchString(text)
	if g.Match == "not_contains" {
		return !found
	}
	return found
}

func traceText(calls []toolCall) string {
	lines := make([]string, len(calls))
	for i, call := range calls {
		lines[i] = traceLine(call)
	}
	return strings.Join(lines, "\n")
}

func traceLine(call toolCall) string {
	return compactJSON(struct {
		Type string `json:"type"`
		toolCall
	}{"tool_use", call})
}

// toolUseCountInRange follows claude plugin eval: `min` is 1 by default and `max` has no default.
func toolUseCountInRange(g grader, calls []toolCall) bool {
	count := 0
	for _, call := range calls {
		if call.Name == g.Tool && g.expression.MatchString(compactJSON(call.Input)) {
			count++
		}
	}
	minimum := 1
	if g.Min != nil {
		minimum = *g.Min
	}
	return count >= minimum && (g.Max == nil || count <= *g.Max)
}

// compactJSON keeps `<`, `>` and `&` as they are, the same as the trace of claude plugin eval.
func compactJSON(value any) string {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(value)
	return strings.TrimSuffix(buffer.String(), "\n")
}

func score(checks []checkResult) *float64 {
	scored, passed := 0, 0
	for _, check := range checks {
		if check.Scored {
			scored++
			if check.Status == "passed" {
				passed++
			}
		}
	}
	if scored == 0 {
		return nil
	}
	value := float64(passed) / float64(scored)
	return &value
}

func summarizeCalls(calls []toolCall) (changedFiles, skills []string) {
	for _, call := range calls {
		switch input := call.Input.(type) {
		case writeInput:
			changedFiles = append(changedFiles, input.FilePath)
		case editInput:
			changedFiles = append(changedFiles, input.FilePath)
		case skillInput:
			skills = append(skills, input.Skill)
		}
	}
	return slices.Compact(changedFiles), skills
}

func writeTrace(file string, calls []toolCall) error {
	var lines strings.Builder
	for _, call := range calls {
		lines.WriteString(traceLine(call) + "\n")
	}
	return os.WriteFile(file, []byte(lines.String()), 0o644)
}

func writeJSON(file string, value any) error {
	content, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(file, append(content, '\n'), 0o644)
}

func printProgress(job job, result runResult) {
	scoreText := "—"
	if result.Score != nil {
		scoreText = fmt.Sprintf("%.2f", *result.Score)
	}
	fmt.Printf("%s %s %d: %s score=%s %ds\n", job.evalCase.Name, job.arm, job.run, result.Status, scoreText, result.Seconds)
}

func writeResult(opts options, results []runResult) error {
	suite := suiteResult{Model: opts.model, Isolated: opts.isolate, Runs: results, NotEvaluated: notEvaluatedChecks(results)}
	if err := writeJSON(filepath.Join(opts.outputDir, "result.json"), suite); err != nil {
		return err
	}
	table := renderTable(suite)
	if err := os.WriteFile(filepath.Join(opts.outputDir, "summary.md"), []byte(table), 0o644); err != nil {
		return err
	}
	fmt.Print("\n" + table)
	fmt.Println("\nResult:", opts.outputDir)
	return nil
}

func notEvaluatedChecks(results []runResult) []notEvaluatedCheck {
	var checks []notEvaluatedCheck
	for _, result := range results {
		for _, check := range result.Checks {
			entry := notEvaluatedCheck{result.Case, check.Name, check.Type}
			if check.Status == "not evaluated" && !slices.Contains(checks, entry) {
				checks = append(checks, entry)
			}
		}
	}
	return checks
}

func renderTable(suite suiteResult) string {
	var lines []string
	lines = append(lines,
		"| Case | Score with skill | Score with no skill | Delta | Runs with all checks passed, with skill | 95% interval, with skill | Runs with all checks passed, no skill | 95% interval, no skill | Runs that opened a skill |",
		"|---|---|---|---|---|---|---|---|---|",
	)
	var caseNames []string
	for _, result := range suite.Runs {
		if !slices.Contains(caseNames, result.Case) {
			caseNames = append(caseNames, result.Case)
		}
	}
	for _, name := range caseNames {
		with, without := validRuns(suite.Runs, name, withSkill), validRuns(suite.Runs, name, noSkill)
		withScore, withoutScore := meanScore(with), meanScore(without)
		delta := "—"
		if withScore != nil && withoutScore != nil {
			delta = fmt.Sprintf("%.2f", *withScore-*withoutScore)
		}
		lines = append(lines, fmt.Sprintf("| %s | %s | %s | %s | %s | %s | %s | %s | %s |",
			name, formatScore(withScore), formatScore(withoutScore), delta,
			countOf(with, allPassed), allPassedInterval(with),
			countOf(without, allPassed), allPassedInterval(without),
			countOf(with, openedSkill)))
	}
	lines = append(lines, "", fmt.Sprintf("Model: %s. Isolated Codex config: %t.", suite.Model, suite.Isolated))
	lines = append(lines, "", "Checks not evaluated (left out of the score):", "")
	for _, check := range suite.NotEvaluated {
		lines = append(lines, fmt.Sprintf("- %s: `%s` (%s)", check.Case, check.Check, check.Type))
	}
	if len(suite.NotEvaluated) == 0 {
		lines = append(lines, "- none")
	}
	lines = append(lines, "", "Runs that did not finish:", "")
	unfinished := 0
	for _, result := range suite.Runs {
		if result.Status != "ok" {
			unfinished++
			lines = append(lines, fmt.Sprintf("- %s %s run %d: %s", result.Case, result.Arm, result.Run, result.Status))
		}
	}
	if unfinished == 0 {
		lines = append(lines, "- none")
	}
	return strings.Join(lines, "\n") + "\n"
}

func validRuns(results []runResult, caseName, arm string) []runResult {
	var valid []runResult
	for _, result := range results {
		if result.Case == caseName && result.Arm == arm && result.Status == "ok" {
			valid = append(valid, result)
		}
	}
	return valid
}

func meanScore(results []runResult) *float64 {
	total, count := 0.0, 0
	for _, result := range results {
		if result.Score != nil {
			total += *result.Score
			count++
		}
	}
	if count == 0 {
		return nil
	}
	mean := total / float64(count)
	return &mean
}

func formatScore(value *float64) string {
	if value == nil {
		return "—"
	}
	return fmt.Sprintf("%.2f", *value)
}

func countOf(results []runResult, predicate func(runResult) bool) string {
	if len(results) == 0 {
		return "—"
	}
	return fmt.Sprintf("%d of %d", countMatching(results, predicate), len(results))
}

func allPassedInterval(results []runResult) string {
	if len(results) == 0 {
		return "—"
	}
	low, high := wilsonInterval(countMatching(results, allPassed), len(results))
	return fmt.Sprintf("%.2f–%.2f", low, high)
}

// wilsonInterval gives the 95% Wilson score interval for k successes in n trials.
func wilsonInterval(k, n int) (low, high float64) {
	const z = 1.96
	trials := float64(n)
	rate := float64(k) / trials
	denominator := 1 + z*z/trials
	center := (rate + z*z/(2*trials)) / denominator
	halfWidth := z / denominator * math.Sqrt(rate*(1-rate)/trials+z*z/(4*trials*trials))
	return max(0, center-halfWidth), min(1, center+halfWidth)
}

func countMatching(results []runResult, predicate func(runResult) bool) int {
	count := 0
	for _, result := range results {
		if predicate(result) {
			count++
		}
	}
	return count
}

func allPassed(result runResult) bool { return result.Score != nil && *result.Score == 1 }

func openedSkill(result runResult) bool { return result.OpenedSkill }
