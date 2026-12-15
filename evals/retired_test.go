package evals_test

import (
	"encoding/json/v2"
	"strings"
	"testing"

	"github.com/WolfieLeader/agentic-kit/evals"
)

// TestLoadChecksRetiredCases retires the dead-weight line of a real run and
// breaks the retirement one way at a time.
func TestLoadChecksRetiredCases(t *testing.T) {
	r, answers := run(t)

	result, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}

	saved, err := json.Marshal(answers)
	if err != nil {
		t.Fatal(err)
	}

	const live = "cases:\n  - id: control\n    file: rules.md\n    line: \"- Name branches ak/<topic>.\"\n" +
		"    control: true\n    prompt: branch\n    max_turns: 1\n    grade: {match: ['^ak/']}\n"

	const retired = "retired:\n  - id: dead-weight\n    file: rules.md\n    line: \"- Say hi.\"\n    result: old.json\n"

	gone := strings.Replace(rules, "- Say hi.\n", "", 1)

	for _, tt := range []struct {
		name, rules, cases, want string
	}{
		{"retired", gone, live + retired, ""},
		{"the line is still there", rules, live + retired, "the line is still in rules.md"},
		{"a result that kept it", gone, live + strings.Replace(retired, "dead-weight", "read-back", 1), "old.json does not retire this line"},
		{"still a case", gone, strings.Replace(live, "id: control", "id: dead-weight", 1) + retired, "the case is still in cases"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := repository(t, map[string]string{
				"rules.md": tt.rules, "cases.yaml": tt.cases,
				"old.json": string(result), "old.answers.json": string(saved),
			})

			_, err := evals.Load(repo, "cases.yaml")

			switch {
			case tt.want == "" && err != nil:
				t.Errorf("the retirement was refused: %v", err)
			case tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)):
				t.Errorf("got %v, want %q", err, tt.want)
			}
		})
	}
}
