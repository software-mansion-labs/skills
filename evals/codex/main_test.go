package main

import (
	"math"
	"path/filepath"
	"reflect"
	"testing"
)

func TestChangedHunks(t *testing.T) {
	before := "a\nb\nc\nd\n"
	after := "a\nB\nc\nd\ne\n"
	want := [][2]string{{"b\n", "B\n"}, {"", "e\n"}}
	if got := changedHunks(before, after); !reflect.DeepEqual(got, want) {
		t.Errorf("changedHunks() = %q, want %q", got, want)
	}
}

func TestChangedHunksSkipsDeletions(t *testing.T) {
	if got := changedHunks("a\nb\nc\n", "a\nc\n"); len(got) != 0 {
		t.Errorf("changedHunks() = %q, want no hunk", got)
	}
}

func TestSkillsNamed(t *testing.T) {
	app := "/work/app"
	commands := []string{
		"sed -n 1,80p .agents/skills/{react-native-best-practices,expo}/SKILL.md",
		"cat /work/app/.agents/skills/react-native-best-practices/references/animations/animations.md",
		"cat ~/.agents/skills/other/SKILL.md",
	}
	want := []string{"react-native-best-practices", "expo"}
	if got := skillsNamed(commands, app); !reflect.DeepEqual(got, want) {
		t.Errorf("skillsNamed() = %q, want %q", got, want)
	}
}

func TestTraceLineKeepsFieldOrderAndHTML(t *testing.T) {
	call := toolCall{"Write", writeInput{"/app/a.tsx", "<View />"}}
	want := `{"type":"tool_use","name":"Write","input":{"file_path":"/app/a.tsx","content":"<View />"}}`
	if got := traceLine(call); got != want {
		t.Errorf("traceLine() = %s, want %s", got, want)
	}
}

func TestReanimatedCasesLoad(t *testing.T) {
	cases, err := loadCases(filepath.Join("..", "reanimated"), "*")
	if err != nil {
		t.Fatal(err)
	}
	for _, evalCase := range cases {
		for _, g := range evalCase.Graders {
			if g.Type != "regex" && g.Type != "tool_used" {
				t.Errorf("%s: grader %s has type %s, which the runner does not evaluate", evalCase.Name, g.Name, g.Type)
			}
		}
	}
}

func TestToolUseCountInRange(t *testing.T) {
	zero, one := 0, 1
	calls := []toolCall{
		{"Read", commandInput{"cat .agents/skills/react-native-best-practices/SKILL.md"}},
		{"Read", commandInput{"cat .agents/skills/react-native-best-practices/references/animations/animations.md"}},
	}
	tests := []struct {
		name     string
		min, max *int
		want     bool
	}{
		{"default minimum of 1", nil, nil, true},
		{"maximum of 0", &zero, &zero, false},
		{"maximum of 1", &zero, &one, true},
	}
	for _, test := range tests {
		g := grader{Name: test.name, Type: "tool_used", Tool: "Read", InputMatch: "references/animations/", Min: test.min, Max: test.max}
		if err := g.compile(); err != nil {
			t.Fatal(err)
		}
		if got := toolUseCountInRange(g, calls); got != test.want {
			t.Errorf("%s: toolUseCountInRange() = %t, want %t", test.name, got, test.want)
		}
	}
}

func TestGradeScoresArmBothInTheNoSkillArm(t *testing.T) {
	g := grader{Name: "skill", Type: "tool_used", Tool: "Skill", Arm: "both"}
	if err := g.compile(); err != nil {
		t.Fatal(err)
	}
	check := grade(g, noSkill, nil, "", "")
	if !check.Scored || check.Status != "failed" {
		t.Errorf("grade() = %+v, want a scored check that failed", check)
	}
}

func TestWilsonInterval(t *testing.T) {
	tests := []struct {
		k, n      int
		low, high float64
	}{
		{6, 6, 0.61, 1.00},
		{3, 6, 0.19, 0.81},
		{0, 6, 0.00, 0.39},
	}
	for _, test := range tests {
		low, high := wilsonInterval(test.k, test.n)
		if math.Abs(low-test.low) > 0.005 || math.Abs(high-test.high) > 0.005 {
			t.Errorf("wilsonInterval(%d, %d) = %.3f–%.3f, want %.2f–%.2f", test.k, test.n, low, high, test.low, test.high)
		}
	}
}
