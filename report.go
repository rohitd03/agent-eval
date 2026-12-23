package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func appendResult(path string, r *result) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	return json.NewEncoder(f).Encode(r)
}

func writeReport(dir string) error {
	f, err := os.Open(filepath.Join(dir, "results.jsonl"))
	if err != nil {
		return err
	}
	defer f.Close()
	var rs []*result
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		r := &result{}
		if err := json.Unmarshal(sc.Bytes(), r); err != nil {
			return err
		}
		rs = append(rs, r)
	}
	if err := sc.Err(); err != nil {
		return err
	}
	out := filepath.Join(dir, "REPORT.md")
	if err := os.WriteFile(out, []byte(render(rs)), 0o644); err != nil {
		return err
	}
	fmt.Println("\nwrote", out)
	return nil
}

func render(rs []*result) string {
	var b strings.Builder
	variants, tasks := keys(rs, func(r *result) string { return r.Variant }), keys(rs, func(r *result) string { return r.Task })
	models := keys(rs, func(r *result) string { return r.Model + " via " + r.AgentVersion })
	commits := keys(rs, func(r *result) string { return r.Commit })

	fmt.Fprintf(&b, "# Results\n\nModel: %s. Repo commit: %s. Graded runs exclude infrastructure errors.\n\n",
		strings.Join(models, "; "), strings.Join(commits, ", "))
	b.WriteString("| Variant | Passed | 95% interval | Median tokens | Median cost | Cost per passed task | Median turns | Median time |\n|---|---|---|---|---|---|---|---|\n")
	for _, v := range variants {
		g := filter(rs, func(r *result) bool { return r.Variant == v && r.Status != statusInfra })
		m := filter(g, func(r *result) bool { return r.TotalTokens() > 0 }) // timeouts report no tokens
		pass := count(g, func(r *result) bool { return r.Status == statusPass })
		lo, hi := wilson(pass, len(g))
		total := 0.0
		for _, r := range g {
			total += r.CostUSD
		}
		perPass := "n/a"
		if pass > 0 {
			perPass = fmt.Sprintf("$%.3f", total/float64(pass))
		}
		fmt.Fprintf(&b, "| %s | %d/%d | %.0f%% to %.0f%% | %.0f | $%.3f | %s | %.0f | %.0fs |\n", v, pass, len(g), lo*100, hi*100,
			median(m, func(r *result) float64 { return float64(r.TotalTokens()) }),
			median(m, func(r *result) float64 { return r.CostUSD }), perPass,
			median(m, func(r *result) float64 { return float64(r.Turns) }),
			median(g, func(r *result) float64 { return r.Seconds }))
	}

	b.WriteString("\n## By task (passed / graded, median tokens)\n\n| Task |")
	for _, v := range variants {
		b.WriteString(" " + v + " |")
	}
	b.WriteString("\n|---|" + strings.Repeat("---|", len(variants)) + "\n")
	for _, t := range tasks {
		fmt.Fprintf(&b, "| %s |", t)
		for _, v := range variants {
			g := filter(rs, func(r *result) bool { return r.Variant == v && r.Task == t && r.Status != statusInfra })
			m := filter(g, func(r *result) bool { return r.TotalTokens() > 0 })
			fmt.Fprintf(&b, " %d/%d, %.0f |", count(g, func(r *result) bool { return r.Status == statusPass }), len(g),
				median(m, func(r *result) float64 { return float64(r.TotalTokens()) }))
		}
		b.WriteString("\n")
	}

	b.WriteString("\n## Runs that did not pass\n\n")
	n := 0
	for _, r := range rs {
		if r.Status == statusPass {
			continue
		}
		n++
		detail := strings.TrimSpace(r.Failed())
		if r.Note != "" && !strings.Contains(detail, r.Note) {
			detail = strings.TrimSpace(detail + " (" + r.Note + ")")
		}
		fmt.Fprintf(&b, "- `%s_%s_%d`: %s. %s\n", r.Task, r.Variant, r.Rep, r.Status, detail)
	}
	if n == 0 {
		b.WriteString("None.\n")
	}
	b.WriteString("\nTokens are input + cache write + cache read + output. Cost is Claude Code's own estimate at list price, not a bill.\n")
	return b.String()
}

// wilson is a 95% interval for a pass rate. It stays honest at small n: 3/3 is
// roughly 44% to 100%, not "100%".
func wilson(pass, n int) (float64, float64) {
	if n == 0 {
		return 0, 1
	}
	const z = 1.96
	p, nn := float64(pass)/float64(n), float64(n)
	d := 1 + z*z/nn
	mid := (p + z*z/(2*nn)) / d
	half := z * math.Sqrt(p*(1-p)/nn+z*z/(4*nn*nn)) / d
	return math.Max(0, mid-half), math.Min(1, mid+half)
}

func median(rs []*result, f func(*result) float64) float64 {
	if len(rs) == 0 {
		return 0
	}
	xs := make([]float64, len(rs))
	for i, r := range rs {
		xs[i] = f(r)
	}
	sort.Float64s(xs)
	if m := len(xs) / 2; len(xs)%2 == 0 {
		return (xs[m-1] + xs[m]) / 2
	}
	return xs[len(xs)/2]
}

func filter(rs []*result, f func(*result) bool) []*result {
	var out []*result
	for _, r := range rs {
		if f(r) {
			out = append(out, r)
		}
	}
	return out
}

func count(rs []*result, f func(*result) bool) int { return len(filter(rs, f)) }

func keys(rs []*result, f func(*result) string) []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range rs {
		if k := f(r); !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
