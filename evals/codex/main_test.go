package main

import (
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
