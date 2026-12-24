package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const questions = `{"pass": 1, "questions": [
	{"id": "n", "ask": "How many?", "abs": 1},
	{"id": "ratio", "ask": "How much more?", "factor": 1.5},
	{"id": "why", "ask": "Why?", "choices": ["mutex", "luck"]}
]}`

// newLab creates a module with one lab, whose measurement prints measured.
func newLab(t *testing.T, measured, key string) string {
	t.Helper()
	root := t.TempDir()
	for path, data := range map[string]string{
		"go.mod":                    "module x\n",
		"unit/lab/questions.json":   questions,
		"grading/unit/lab.key.json": key,
		"unit/lab/measure/main.go":  "package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Print(`" + measured + "`) }\n",
	} {
		file := filepath.Join(root, path)
		if err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o755), os.WriteFile(file, []byte(data), 0o644)); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func lab(t *testing.T, root string, args ...string) (string, error) {
	t.Helper()
	var out strings.Builder
	err := run(t.Context(), &out, root, args)
	return out.String(), err
}

func answer(t *testing.T, root string, answers ...string) {
	t.Helper()
	file := filepath.Join(root, "unit/lab/predictions.json")
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	for _, a := range answers {
		s = strings.Replace(s, `"answer": null`, `"answer": `+a, 1)
	}
	if err := os.WriteFile(file, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

const goodKey = `{"n": 10, "ratio": 2, "why": "mutex"}`

func TestMeasureRefusesUntilEveryAnswerIsGiven(t *testing.T) {
	t.Parallel()
	root := newLab(t, `{"n": 10, "ratio": 2.2}`, goodKey)
	if _, err := lab(t, root, "measure", "unit"); err == nil || !strings.Contains(err.Error(), "run: lab predict") {
		t.Errorf("without predictions: %v", err)
	}
	if _, err := lab(t, root, "predict", "unit"); err != nil {
		t.Fatal(err)
	}
	if _, err := lab(t, root, "predict", "unit"); err == nil {
		t.Error("predict overwrote the predictions")
	}
	answer(t, root, "9")
	if _, err := lab(t, root, "measure", "unit"); err == nil || !strings.Contains(err.Error(), "No answer yet for: ratio, why") {
		t.Errorf("with two open questions: %v", err)
	}
	answer(t, root, "9", `"magic"`)
	if _, err := lab(t, root, "measure", "unit"); err == nil || !strings.Contains(err.Error(), "one of: mutex, luck") {
		t.Errorf("with an answer that is not a choice: %v", err)
	}
}

func TestMeasureComparesWithinTheTolerance(t *testing.T) {
	t.Parallel()
	root := newLab(t, `{"n": 10, "ratio": 2.2}`, goodKey)
	if _, err := lab(t, root, "predict", "unit"); err != nil {
		t.Fatal(err)
	}
	answer(t, root, `"11"`, "4", `"mutex"`)
	out, err := lab(t, root, "measure", "unit")
	if err != nil {
		t.Errorf("two right answers, one needed: %v", err)
	}
	for _, want := range []string{"right     How many?", "surprise  How much more?", "right     Why?", "2 of 3 right; 1 needed"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in:\n%s", want, out)
		}
	}
}

func TestMeasureAppliesTheGate(t *testing.T) {
	t.Parallel()
	root := newLab(t, `{"n": 10, "ratio": 2.2}`, goodKey)
	if _, err := lab(t, root, "predict", "unit"); err != nil {
		t.Fatal(err)
	}
	answer(t, root, "1", "9", `"luck"`)
	if _, err := lab(t, root, "measure", "unit"); !errors.Is(err, errGate) {
		t.Errorf("no right answer: %v; want errGate", err)
	}
}

func TestVerify(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct{ measured, key, want string }{
		"true":       {`{"n": 11, "ratio": 1.5}`, goodKey, ""},
		"stale":      {`{"n": 12, "ratio": 2}`, goodKey, errGate.Error()},
		"no key":     {`{"n": 10}`, `{"n": 10, "ratio": 2}`, "no key for why"},
		"bad choice": {`{"n": 10}`, `{"n": 10, "ratio": 2, "why": "?"}`, "not a choice"},
		"extra":      {`{"n": 10, "x": 1}`, goodKey, "x was measured but has no key"},
		"no JSON":    {`oops`, goodKey, "printed no JSON object"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			out, err := lab(t, newLab(t, tt.measured, tt.key), "verify")
			if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
				t.Errorf("verify: %v; want %q\n%s", err, tt.want, out)
			}
		})
	}
}

func TestUsageAndNames(t *testing.T) {
	t.Parallel()
	root := newLab(t, `{}`, goodKey)
	for _, args := range [][]string{nil, {"predict"}, {"dance", "unit"}, {"measure", "nope"}, {"check", "unit"}, {"verify", "a", "b"}} {
		if _, err := lab(t, root, args...); err == nil {
			t.Errorf("lab %q succeeded", args)
		}
	}
}
