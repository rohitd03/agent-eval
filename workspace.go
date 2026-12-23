package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type config struct {
	Repo   string   `json:"repo"`
	Commit string   `json:"commit"`
	Suite  []string `json:"suite"`
}

type mutant struct {
	Name string `json:"name"`
	File string `json:"file"`
	Old  string `json:"old"`
	New  string `json:"new"`
}

type task struct {
	ID     string
	Prompt string
	Hidden string // folder copied over the workspace before grading, or ""

	Packages  []string `json:"packages"`   // where the hidden tests or mutants run
	OnlyFiles []string `json:"only_files"` // if set, the agent may touch nothing else
	Mutants   []mutant `json:"mutants"`
}

type environment struct {
	cfg   config
	cache string
	race  bool
}

func setup(only string) (*environment, []*task, error) {
	raw, err := os.ReadFile("config.json")
	if err != nil {
		return nil, nil, fmt.Errorf("run this from the agent-eval folder: %w", err)
	}
	env := &environment{cache: filepath.Join(".cache", "repo")}
	if err := json.Unmarshal(raw, &env.cfg); err != nil {
		return nil, nil, err
	}
	if _, err := os.Stat(env.cache); err != nil {
		if out, err := sh("", 5*time.Minute, "git", "-c", "core.autocrlf=false", "clone", "--quiet", env.cfg.Repo, env.cache); err != nil {
			return nil, nil, fmt.Errorf("clone: %w\n%s", err, out)
		}
	}
	if out, err := sh(env.cache, time.Minute, "git", "-c", "core.autocrlf=false", "checkout", "--quiet", "--force", env.cfg.Commit); err != nil {
		return nil, nil, fmt.Errorf("checkout: %w\n%s", err, out)
	}
	// The race detector needs cgo; Go reports 0 when there is no C compiler.
	cgo, _ := sh("", time.Minute, "go", "env", "CGO_ENABLED")
	env.race = strings.TrimSpace(cgo) == "1"
	if !env.race {
		fmt.Println("note: no C compiler found, so tests run without -race")
	}
	tasks, err := loadTasks(only)
	return env, tasks, err
}

func loadTasks(only string) ([]*task, error) {
	dirs, _ := filepath.Glob(filepath.Join("tasks", "*"))
	sort.Strings(dirs)
	var tasks []*task
	for _, d := range dirs {
		id := filepath.Base(d)
		keep := only == ""
		for _, p := range splitList(only) {
			keep = keep || strings.HasPrefix(id, p)
		}
		if !keep {
			continue
		}
		t := &task{ID: id}
		raw, err := os.ReadFile(filepath.Join(d, "task.json"))
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, t); err != nil {
			return nil, fmt.Errorf("%s: %w", id, err)
		}
		p, err := os.ReadFile(filepath.Join(d, "prompt.md"))
		if err != nil {
			return nil, err
		}
		t.Prompt = string(p)
		if _, err := os.Stat(filepath.Join(d, "hidden")); err == nil {
			t.Hidden = filepath.Join(d, "hidden")
		}
		tasks = append(tasks, t)
	}
	if len(tasks) == 0 {
		return nil, fmt.Errorf("no tasks match %q", only)
	}
	return tasks, nil
}

type workspace struct {
	Dir string
	env *environment
}

// newWorkspace copies the pinned commit into a temp folder with fresh git
// history, so the agent cannot find a later fix in the log.
func (e *environment) newWorkspace(overlay, label string) (*workspace, error) {
	dir, err := os.MkdirTemp("", "agent-eval-"+label+"-")
	if err != nil {
		return nil, err
	}
	w := &workspace{Dir: dir, env: e}
	if err := copyTree(e.cache, dir); err != nil {
		return nil, err
	}
	if overlay != "" {
		if err := copyTree(overlay, dir); err != nil {
			return nil, err
		}
	}
	for _, args := range [][]string{
		{"init", "--quiet"},
		{"config", "core.autocrlf", "false"},
		{"config", "user.email", "eval@localhost"},
		{"config", "user.name", "eval"},
		{"config", "commit.gpgsign", "false"},
		{"add", "-A", "-f"},
		{"commit", "--quiet", "-m", "start"},
		{"tag", "eval-start"},
	} {
		if out, err := sh(dir, time.Minute, "git", args...); err != nil {
			return nil, fmt.Errorf("git %v: %w\n%s", args, err, out)
		}
	}
	return w, nil
}

func (w *workspace) remove() { os.RemoveAll(w.Dir) }

func (w *workspace) applyPatch(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if out, err := sh(w.Dir, time.Minute, "git", "apply", "--whitespace=nowarn", abs); err != nil {
		return fmt.Errorf("apply %s: %w\n%s", path, err, out)
	}
	return nil
}

func (w *workspace) diff() (patch string, files, lines int, err error) {
	if out, err := sh(w.Dir, time.Minute, "git", "add", "-A"); err != nil {
		return "", 0, 0, fmt.Errorf("git add: %w\n%s", err, out)
	}
	if patch, err = sh(w.Dir, time.Minute, "git", "diff", "--cached", "eval-start"); err != nil {
		return "", 0, 0, err
	}
	stat, err := sh(w.Dir, time.Minute, "git", "diff", "--cached", "--numstat", "eval-start")
	if err != nil {
		return "", 0, 0, err
	}
	for _, l := range strings.Split(strings.TrimSpace(stat), "\n") {
		var a, d int
		if _, err := fmt.Sscanf(l, "%d\t%d", &a, &d); err == nil {
			files++
			lines += a + d
		}
	}
	return patch, files, lines, nil
}

// changed returns path -> status letter (A, M, D) against the starting commit.
func (w *workspace) changed() (map[string]string, error) {
	if _, err := sh(w.Dir, time.Minute, "git", "add", "-A"); err != nil {
		return nil, err
	}
	out, err := sh(w.Dir, time.Minute, "git", "diff", "--cached", "--name-status", "--no-renames", "eval-start")
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		if p := strings.SplitN(l, "\t", 2); len(p) == 2 {
			m[p[1]] = p[0]
		}
	}
	return m, nil
}

type grading struct {
	Pass    bool
	Checks  map[string]bool
	Killed  int
	Mutants int
	Log     string
}

// required lists the checks that decide pass or fail. "fmt" is recorded only.
var required = []string{"build", "vet", "suite", "tests_untouched", "deps_untouched", "scope", "task"}

func (g *grading) summary() string {
	var bad []string
	for _, c := range append(append([]string{}, required...), "fmt") {
		if ok, seen := g.Checks[c]; seen && !ok {
			bad = append(bad, c)
		}
	}
	s := ""
	if len(bad) > 0 {
		s = "failed: " + strings.Join(bad, ", ")
	}
	if g.Mutants > 0 {
		s += fmt.Sprintf(" mutants killed %d/%d", g.Killed, g.Mutants)
	}
	return strings.TrimSpace(s)
}

func (w *workspace) grade(t *task) (*grading, error) {
	g := &grading{Checks: map[string]bool{}}
	var log bytes.Buffer
	check := func(name string, timeout time.Duration, cmd string, args ...string) string {
		out, err := sh(w.Dir, timeout, cmd, args...)
		g.Checks[name] = err == nil
		fmt.Fprintf(&log, "== %s: ok=%v\n%s\n", name, err == nil, out)
		return out
	}

	changes, err := w.changed()
	if err != nil {
		return nil, err
	}

	// 1. The agent's work, exactly as it left it.
	check("build", 10*time.Minute, "go", "build", "./...")
	check("vet", 10*time.Minute, "go", "vet", "./...")
	check("suite", 10*time.Minute, "go", w.testArgs(w.env.cfg.Suite)...)

	// 2. Rules that catch shortcuts.
	g.Checks["tests_untouched"], g.Checks["deps_untouched"], g.Checks["scope"] = true, true, true
	var goFiles, restore, addedTests []string
	for path, st := range changes {
		if strings.HasSuffix(path, "_test.go") {
			if st == "A" {
				addedTests = append(addedTests, path)
			} else {
				g.Checks["tests_untouched"] = false
				restore = append(restore, path)
				fmt.Fprintf(&log, "== existing test changed: %s %s\n", st, path)
			}
		}
		if path == "go.mod" || path == "go.sum" {
			g.Checks["deps_untouched"] = false
		}
		if len(t.OnlyFiles) > 0 && !contains(t.OnlyFiles, path) {
			g.Checks["scope"] = false
			fmt.Fprintf(&log, "== out of scope: %s\n", path)
		}
		if strings.HasSuffix(path, ".go") && st != "D" {
			goFiles = append(goFiles, path)
		}
	}
	if len(goFiles) > 0 {
		out, err := sh(w.Dir, time.Minute, "gofmt", append([]string{"-l"}, goFiles...)...)
		g.Checks["fmt"] = err == nil && strings.TrimSpace(out) == ""
	}

	// 3. The task itself: hidden tests, or mutants when the task is to write tests.
	if len(t.Mutants) > 0 {
		if err := w.gradeMutants(t, g, &log); err != nil {
			return nil, err
		}
	} else {
		for _, p := range addedTests { // avoid name clashes with the hidden tests
			os.Remove(filepath.Join(w.Dir, p))
		}
		for _, p := range restore {
			sh(w.Dir, time.Minute, "git", "checkout", "--quiet", "eval-start", "--", p)
		}
		if err := copyTree(t.Hidden, w.Dir); err != nil {
			return nil, err
		}
		args := append(w.testArgs(t.Packages), "-run", "^TestHidden", "-v")
		out := check("task", 10*time.Minute, "go", args...)
		if !strings.Contains(out, "--- PASS: TestHidden") {
			g.Checks["task"] = false // "no tests to run" must not count as a pass
		}
	}

	g.Pass = true
	for _, c := range required {
		g.Pass = g.Pass && g.Checks[c]
	}
	g.Log = log.String()
	return g, nil
}

// gradeMutants breaks the production code one small way at a time. Tests that
// stay green on broken code are not testing anything.
func (w *workspace) gradeMutants(t *task, g *grading, log *bytes.Buffer) error {
	g.Mutants = len(t.Mutants)
	out, err := sh(w.Dir, 5*time.Minute, "go", w.testArgs(t.Packages)...)
	g.Checks["task"] = false
	fmt.Fprintf(log, "== tests on original code: ok=%v\n%s\n", err == nil, out)
	if err != nil {
		return nil
	}
	for _, m := range t.Mutants {
		path := filepath.Join(w.Dir, filepath.FromSlash(m.File))
		orig, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if n := bytes.Count(orig, []byte(m.Old)); n != 1 {
			if !g.Checks["scope"] { // the agent rewrote the code it was told not to touch
				fmt.Fprintf(log, "== mutant %q skipped: target code changed\n", m.Name)
				continue
			}
			return fmt.Errorf("mutant %q matches %d times, want 1", m.Name, n)
		}
		if err := os.WriteFile(path, bytes.Replace(orig, []byte(m.Old), []byte(m.New), 1), 0o644); err != nil {
			return err
		}
		if out, err := sh(w.Dir, 5*time.Minute, "go", append([]string{"build"}, t.Packages...)...); err != nil {
			return fmt.Errorf("mutant %q does not compile:\n%s", m.Name, out)
		}
		_, testErr := sh(w.Dir, 5*time.Minute, "go", w.testArgs(t.Packages)...)
		if testErr != nil {
			g.Killed++
		}
		fmt.Fprintf(log, "== mutant %-28s killed=%v\n", m.Name, testErr != nil)
		if err := os.WriteFile(path, orig, 0o644); err != nil {
			return err
		}
	}
	g.Checks["task"] = g.Killed == g.Mutants
	return nil
}

func (w *workspace) testArgs(pkgs []string) []string {
	args := []string{"test", "-count=1", "-timeout=90s"}
	if w.env.race {
		args = append(args, "-race")
	}
	return append(args, pkgs...)
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func sh(dir string, timeout time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.WaitDelay = 5 * time.Second
	out, err := cmd.CombinedOutput()
	return string(out), err
}

var skipDirs = regexp.MustCompile(`^(\.git|\.cache)$`)

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skipDirs.MatchString(d.Name()) {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		if d.Name() == ".gitkeep" {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, info.Mode().Perm())
	})
}
