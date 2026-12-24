// Command lab runs the predict-measure-fix labs.
//
//	go run ./tools/lab predict allocation    write predictions.json, to fill in
//	go run ./tools/lab measure allocation    compare your predictions with reality
//	go run ./tools/lab check allocation      grade your version of the lab's fix part
//	go run ./tools/lab verify [allocation]   compare the answer keys with reality (CI)
//
// A lab is a directory named lab with a questions.json (see Lab). Its answers
// come from the program lab/measure, which prints a JSON object, or from the key
// in grading/, for questions that no program can answer.
//
// The exit status is 0 on success, 1 when a gate is missed or a key is out of
// date, and 2 when something could not be run.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang-interview/tools/internal/repo"
)

const usage = "usage: lab predict|measure|check <name>, or lab verify [name]"

// errGate reports that everything ran and the result is not good enough.
var errGate = errors.New("not there yet")

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	root, err := repo.Root()
	if err == nil {
		err = run(ctx, os.Stdout, root, os.Args[1:])
	}
	stop()
	switch {
	case errors.Is(err, errGate):
		os.Exit(1)
	case err != nil:
		fmt.Fprintln(os.Stderr, "lab:", err)
		os.Exit(2)
	}
}

// Lab is the content of a questions.json.
type Lab struct {
	// Pass is how many predictions must be right. With 0, a wrong prediction
	// costs nothing: being surprised is what the lab is for.
	Pass      int        `json:"pass"`
	Questions []Question `json:"questions"`

	name string // such as "3-runtime/allocation/lab"
	dir  string
	key  string // path of the answer key
}

// Question asks for a number or, with Choices, for one of several words.
type Question struct {
	ID      string   `json:"id"`
	Ask     string   `json:"ask"`
	Unit    string   `json:"unit,omitempty"`
	Choices []string `json:"choices,omitempty"`
	// A number is right within Abs of the truth, or within a factor of Factor.
	// Without either it must be equal.
	Abs    float64 `json:"abs,omitempty"`
	Factor float64 `json:"factor,omitempty"`
}

// right reports whether got is close enough to want.
func (q Question) right(got, want any) bool {
	g, ok1 := got.(float64)
	w, ok2 := want.(float64)
	if !ok1 || !ok2 {
		return got == want
	}
	if math.Abs(g-w) <= q.Abs+1e-9 {
		return true
	}
	return q.Factor > 1 && g > 0 && w > 0 && g/w <= q.Factor && w/g <= q.Factor
}

func (q Question) tolerance() string {
	switch {
	case len(q.Choices) > 0:
		return "one of: " + strings.Join(q.Choices, ", ")
	case q.Factor > 1:
		return fmt.Sprintf("within a factor of %g", q.Factor)
	case q.Abs > 0:
		return fmt.Sprintf("within %g", q.Abs)
	}
	return "exact"
}

func run(ctx context.Context, w io.Writer, root string, args []string) error {
	if len(args) == 0 || len(args) > 2 || len(args) == 1 && args[0] != "verify" {
		return errors.New(usage)
	}
	labs, err := discover(root)
	if err != nil {
		return err
	}
	if len(args) == 2 {
		labs = slices.DeleteFunc(labs, func(l *Lab) bool { return !repo.Match(l.name, args[1]) })
		if len(labs) == 0 {
			return fmt.Errorf("no lab named %q", args[1])
		}
	}
	if args[0] == "verify" {
		var errs []error
		for _, l := range labs {
			errs = append(errs, l.verify(ctx, w, root))
		}
		return errors.Join(errs...)
	}
	if len(labs) > 1 {
		return fmt.Errorf("%q names %d labs", args[1], len(labs))
	}
	switch l := labs[0]; args[0] {
	case "predict":
		return l.predict(w)
	case "measure":
		return l.measure(ctx, w, root)
	case "check":
		return l.check(ctx, w, root)
	}
	return errors.New(usage)
}

// discover returns every lab below root, in path order.
func discover(root string) ([]*Lab, error) {
	var labs []*Lab
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && path != root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "testdata") {
			return filepath.SkipDir
		}
		if d.IsDir() || d.Name() != "questions.json" {
			return nil
		}
		dir := filepath.Dir(path)
		rel, err := filepath.Rel(root, dir)
		if err != nil {
			return err
		}
		l := &Lab{
			name: filepath.ToSlash(rel),
			dir:  dir,
			key:  filepath.Join(root, "grading", rel+".key.json"),
		}
		if err := readJSON(path, l); err != nil {
			return err
		}
		labs = append(labs, l)
		return nil
	})
	if err == nil && len(labs) == 0 {
		err = errors.New("no questions.json found")
	}
	return labs, err
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// prediction is one entry of predictions.json. The question is repeated there so
// that the file can be filled in without looking anything up.
type prediction struct {
	ID     string `json:"id"`
	Ask    string `json:"ask"`
	Accept string `json:"accept"`
	Answer any    `json:"answer"`
}

func (l *Lab) predictions() string { return filepath.Join(l.dir, "predictions.json") }

// predict writes the form for the learner. It never overwrites one.
func (l *Lab) predict(w io.Writer) error {
	form := make([]prediction, len(l.Questions))
	for i, q := range l.Questions {
		ask := q.Ask
		if q.Unit != "" {
			ask += " (" + q.Unit + ")"
		}
		form[i] = prediction{ID: q.ID, Ask: ask, Accept: q.tolerance()}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(form); err != nil {
		return err
	}
	f, err := os.OpenFile(l.predictions(), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%s exists already; delete it to start again", l.predictions())
	}
	if err != nil {
		return err
	}
	if _, err := f.Write(buf.Bytes()); err != nil {
		_ = f.Close()
		return err
	}
	fmt.Fprintf(w, "Replace each null in %s, then run: lab measure\n", l.predictions())
	return f.Close()
}

// answers returns the learner's predictions, or an error that names the
// questions that are still open.
func (l *Lab) answers() (map[string]any, error) {
	var form []prediction
	if err := readJSON(l.predictions(), &form); errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%s has no predictions yet; run: lab predict", l.name)
	} else if err != nil {
		return nil, err
	}
	got := make(map[string]any)
	for _, p := range form {
		got[p.ID] = number(p.Answer)
	}
	var open []string
	for _, q := range l.Questions {
		if a := got[q.ID]; a == nil || a == "" {
			open = append(open, q.ID)
		} else if s, ok := a.(string); ok && len(q.Choices) > 0 && !slices.Contains(q.Choices, s) {
			return nil, fmt.Errorf("the answer to %s is %q; want %s", q.ID, s, q.tolerance())
		}
	}
	if len(open) > 0 {
		return nil, fmt.Errorf("predict first. No answer yet for: %s", strings.Join(open, ", "))
	}
	return got, nil
}

// number turns "12" into 12, because quoting a number is an easy slip.
func number(v any) any {
	if s, ok := v.(string); ok {
		if f, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil {
			return f
		}
	}
	return v
}

// facts runs the lab's measurement and reads its answer key.
func (l *Lab) facts(ctx context.Context, root string) (measured, key map[string]any, err error) {
	if err := readJSON(l.key, &key); err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "run", "./"+l.name+"/measure")
	cmd.Dir = root
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, nil, fmt.Errorf("%s/measure: %w", l.name, err)
	}
	if err := json.Unmarshal(out, &measured); err != nil {
		return nil, nil, fmt.Errorf("%s/measure printed no JSON object: %w", l.name, err)
	}
	return measured, key, nil
}

func (l *Lab) measure(ctx context.Context, w io.Writer, root string) error {
	mine, err := l.answers()
	if err != nil {
		return err
	}
	measured, key, err := l.facts(ctx, root)
	if err != nil {
		return err
	}
	right := 0
	for _, q := range l.Questions {
		truth, ok := measured[q.ID]
		if !ok {
			truth = key[q.ID]
		}
		label := "surprise"
		if q.right(mine[q.ID], truth) {
			label = "right"
			right++
		}
		fmt.Fprintf(w, "%-9s %s\n          you said %v; it is %v %s\n", label, q.Ask, mine[q.ID], round(truth), q.Unit)
	}
	fmt.Fprintf(w, "%d of %d right", right, len(l.Questions))
	if l.Pass > 0 {
		fmt.Fprintf(w, "; %d needed", l.Pass)
	}
	fmt.Fprintln(w, ". The explanations are in the solution/ directory.")
	if right < l.Pass {
		return errGate
	}
	return nil
}

func round(v any) any {
	if f, ok := v.(float64); ok {
		return strconv.FormatFloat(f, 'g', 4, 64)
	}
	return v
}

// verify compares the key with a measurement. It fails when an answer that the
// lab teaches is no longer true, or when a question has no answer at all.
func (l *Lab) verify(ctx context.Context, w io.Writer, root string) error {
	measured, key, err := l.facts(ctx, root)
	if err != nil {
		return err
	}
	questions := make(map[string]Question)
	for _, q := range l.Questions {
		questions[q.ID] = q
		if s, ok := key[q.ID].(string); ok && !slices.Contains(q.Choices, s) {
			return fmt.Errorf("%s: the key for %s is %q, which is not a choice", l.name, q.ID, s)
		}
		if key[q.ID] == nil {
			return fmt.Errorf("%s: no key for %s", l.name, q.ID)
		}
	}
	stale := 0
	for _, id := range slices.Sorted(maps.Keys(key)) {
		got, ok := measured[id]
		if !ok {
			continue // only the key can answer this one
		}
		if !questions[id].right(key[id], got) {
			stale++
			fmt.Fprintf(w, "FAIL %s: %s is %v; the key says %v\n", l.name, id, round(got), key[id])
		}
	}
	for id := range measured {
		if _, ok := key[id]; !ok {
			return fmt.Errorf("%s: %s was measured but has no key", l.name, id)
		}
	}
	fmt.Fprintf(w, "%s: %d answers, %d checked by measurement, %d out of date\n", l.name, len(key), len(measured), stale)
	if stale > 0 {
		return errGate
	}
	return nil
}

// check grades the learner's version of the unit's fix part.
func (l *Lab) check(ctx context.Context, w io.Writer, root string) error {
	unit := strings.TrimSuffix(l.name, "lab") + "fix"
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(unit))); err != nil {
		return fmt.Errorf("%s has nothing to fix", l.name)
	}
	cmd := exec.CommandContext(ctx, "go", "run", "./tools/grade", "-debug", unit)
	cmd.Dir = root
	cmd.Stdout, cmd.Stderr = w, os.Stderr
	if err := cmd.Run(); err != nil {
		return errGate
	}
	return nil
}
