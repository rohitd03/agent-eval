// agent-eval measures how well a coding agent does on real tasks in one pinned
// repository. Every verdict comes from the Go toolchain, never from a model.
//
//	go run . validate            prove the tasks are fair (no agent, no cost)
//	go run . run -n 3            run the agent and grade it
//	go run . report              rebuild REPORT.md for the latest run
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fatal(fmt.Errorf("usage: go run . validate | run | report"))
	}
	var err error
	switch os.Args[1] {
	case "validate":
		err = cmdValidate(os.Args[2:])
	case "run":
		err = cmdRun(os.Args[2:])
	case "report":
		err = cmdReport(os.Args[2:])
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

// cmdValidate checks the evaluator itself. For each task the untouched repo
// must FAIL and the reference solution must PASS. Without this, a pass rate
// says nothing.
func cmdValidate(args []string) error {
	fs := flag.NewFlagSet("validate", flag.ExitOnError)
	only := fs.String("tasks", "", "comma-separated task prefixes (default all)")
	fs.Parse(args)

	env, tasks, err := setup(*only)
	if err != nil {
		return err
	}
	bad := 0
	for _, t := range tasks {
		for _, withRef := range []bool{false, true} {
			ws, err := env.newWorkspace("", t.ID)
			if err != nil {
				return err
			}
			label := "untouched repo"
			if withRef {
				label = "reference fix "
				if err := ws.applyPatch(filepath.Join("reference", t.ID+".patch")); err != nil {
					return fmt.Errorf("%s: %w", t.ID, err)
				}
			}
			g, err := ws.grade(t)
			if err != nil {
				return err
			}
			ok := g.Pass == withRef
			// The untouched repo must fail on the task check itself, not
			// because something unrelated is broken.
			if !withRef && !(g.Checks["build"] && g.Checks["vet"] && g.Checks["suite"]) {
				ok = false
			}
			verdict := "as expected"
			if !ok {
				verdict = "UNEXPECTED"
				bad++
				fmt.Println(g.Log)
			}
			fmt.Printf("%-22s %s  pass=%-5v %s  %s\n", t.ID, label, g.Pass, verdict, g.summary())
			ws.remove()
		}
	}
	if bad > 0 {
		return fmt.Errorf("%d validation(s) did not behave as expected", bad)
	}
	fmt.Println("\nAll tasks are fair: they fail before the fix and pass after it.")
	return nil
}

func cmdRun(args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	n := fs.Int("n", 3, "repeats per task and variant")
	only := fs.String("tasks", "", "comma-separated task prefixes (default all)")
	variants := fs.String("variants", "baseline,lean-md", "comma-separated folders in variants/")
	model := fs.String("model", "sonnet", "model passed to claude --model")
	budget := fs.Float64("budget", 1.0, "stop a single agent run at this many USD (list price estimate)")
	timeout := fs.Duration("timeout", 15*time.Minute, "wall-clock limit per agent run")
	bin := fs.String("claude", "claude", "agent executable")
	name := fs.String("name", time.Now().Format("2006-01-02-1504"), "name of the results folder")
	fs.Parse(args)

	env, tasks, err := setup(*only)
	if err != nil {
		return err
	}
	vs := splitList(*variants)
	for _, v := range vs {
		if st, err := os.Stat(filepath.Join("variants", v)); err != nil || !st.IsDir() {
			return fmt.Errorf("variants/%s does not exist", v)
		}
	}
	outDir := filepath.Join("results", *name)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	agent := agentConfig{Bin: *bin, Model: *model, Budget: *budget, Timeout: *timeout}
	agent.Version = agent.version()

	total := *n * len(tasks) * len(vs)
	fmt.Printf("%d agent runs, model=%s, worst case %.2f USD at list price\n\n", total, *model, float64(total)**budget)

	done := 0
	for rep := 1; rep <= *n; rep++ {
		for ti, t := range tasks {
			for i := range vs {
				// Rotate the order so no variant always goes first.
				v := vs[(i+rep+ti)%len(vs)]
				done++
				r, err := runOne(env, agent, t, v, rep, outDir)
				if err != nil {
					return err
				}
				if err := appendResult(filepath.Join(outDir, "results.jsonl"), r); err != nil {
					return err
				}
				fmt.Printf("[%d/%d] %-20s %-9s rep %d  %-11s tokens=%-8d cost=$%.3f  %s\n",
					done, total, t.ID, v, rep, r.Status, r.TotalTokens(), r.CostUSD, r.Failed())
			}
		}
	}
	return writeReport(outDir)
}

func runOne(env *environment, a agentConfig, t *task, variant string, rep int, outDir string) (*result, error) {
	ws, err := env.newWorkspace(filepath.Join("variants", variant), t.ID)
	if err != nil {
		return nil, err
	}
	defer ws.remove()

	dir := filepath.Join(outDir, fmt.Sprintf("%s_%s_%d", t.ID, variant, rep))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	r := a.run(ws.Dir, t.Prompt, variant, dir)
	r.Task, r.Variant, r.Rep, r.Model = t.ID, variant, rep, a.Model
	r.AgentVersion, r.Commit, r.Started = a.Version, env.cfg.Commit, time.Now().UTC().Format(time.RFC3339)

	diff, files, lines, err := ws.diff()
	if err != nil {
		return nil, err
	}
	r.FilesChanged, r.LinesChanged = files, lines
	if err := os.WriteFile(filepath.Join(dir, "diff.patch"), []byte(diff), 0o644); err != nil {
		return nil, err
	}
	if r.Status == statusInfra {
		return r, nil // sign-in, rate limit and so on: not evidence about the agent
	}
	g, err := ws.grade(t)
	if err != nil {
		return nil, err
	}
	r.Checks, r.MutantsKilled, r.MutantsTotal = g.Checks, g.Killed, g.Mutants
	if r.Status == "" {
		r.Status = statusFail
		if g.Pass {
			r.Status = statusPass
		}
	}
	return r, os.WriteFile(filepath.Join(dir, "checks.log"), []byte(g.Log), 0o644)
}

func cmdReport(args []string) error {
	fs := flag.NewFlagSet("report", flag.ExitOnError)
	name := fs.String("name", "", "results folder (default: latest)")
	fs.Parse(args)
	dir := filepath.Join("results", *name)
	if *name == "" {
		all, _ := filepath.Glob(filepath.Join("results", "*", "results.jsonl"))
		if len(all) == 0 {
			return fmt.Errorf("no results yet")
		}
		sort.Strings(all)
		dir = filepath.Dir(all[len(all)-1])
	}
	return writeReport(dir)
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
