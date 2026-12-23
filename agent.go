package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	statusPass    = "pass"
	statusFail    = "fail"
	statusTimeout = "timeout"     // counts as a failure
	statusLimit   = "hit_limit"   // hit the budget or turn cap; counts as a failure
	statusInfra   = "infra_error" // sign-in, rate limit, crash; excluded from pass rates
)

type agentConfig struct {
	Bin     string
	Model   string
	Budget  float64
	Timeout time.Duration
	Version string
}

type result struct {
	Task         string `json:"task"`
	Variant      string `json:"variant"`
	Rep          int    `json:"rep"`
	Model        string `json:"model"`
	AgentVersion string `json:"agent_version"`
	Commit       string `json:"commit"`
	Started      string `json:"finished_agent_at"`
	Status       string `json:"status"`
	Note         string `json:"note,omitempty"`

	InputTokens      int64   `json:"input_tokens"`
	CacheWriteTokens int64   `json:"cache_write_tokens"`
	CacheReadTokens  int64   `json:"cache_read_tokens"`
	OutputTokens     int64   `json:"output_tokens"`
	CostUSD          float64 `json:"cost_usd"`
	Turns            int     `json:"turns"`
	Seconds          float64 `json:"seconds"`

	FilesChanged  int             `json:"files_changed"`
	LinesChanged  int             `json:"lines_changed"`
	Checks        map[string]bool `json:"checks,omitempty"`
	MutantsKilled int             `json:"mutants_killed,omitempty"`
	MutantsTotal  int             `json:"mutants_total,omitempty"`
}

func (r *result) TotalTokens() int64 {
	return r.InputTokens + r.CacheWriteTokens + r.CacheReadTokens + r.OutputTokens
}

func (r *result) Failed() string {
	if r.Status == statusInfra {
		return r.Note
	}
	g := grading{Checks: r.Checks, Killed: r.MutantsKilled, Mutants: r.MutantsTotal}
	return g.summary()
}

func (a agentConfig) version() string {
	out, err := sh("", time.Minute, a.Bin, "--version")
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(out)
}

// run starts one non-interactive session. Your personal settings, plugins and
// MCP servers are left out, so the variant folder is the only thing that differs.
func (a agentConfig) run(dir, prompt, variant, outDir string) *result {
	r := &result{}
	ctx, cancel := context.WithTimeout(context.Background(), a.Timeout)
	defer cancel()

	hooked := false
	args := []string{
		"-p",
		"--output-format", "json",
		"--model", a.Model,
		"--permission-mode", "acceptEdits",
		"--permission-prompts", "none",
		"--allowedTools", "Bash(go *),Bash(gofmt *)",
		"--setting-sources", "project",
		"--strict-mcp-config",
		"--no-session-persistence",
		"--max-budget-usd", fmt.Sprintf("%.2f", a.Budget),
	}
	// Claude Code ignores hooks from a project folder it does not trust, and the
	// temp workspace is never trusted, so hooks are passed on the command line.
	if p, err := filepath.Abs(filepath.Join("variants", variant+".settings.json")); err == nil {
		if _, err := os.Stat(p); err == nil {
			args = append(args, "--settings", p)
			hooked = true
		}
	}
	cmd := exec.CommandContext(ctx, a.Bin, args...)
	if p, err := filepath.Abs(filepath.Join(outDir, "gate.log")); err == nil {
		cmd.Env = append(os.Environ(), "AGENT_EVAL_GATE_LOG="+p)
	}
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(prompt)
	cmd.WaitDelay = 10 * time.Second
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr

	start := time.Now()
	runErr := cmd.Run()
	r.Seconds = time.Since(start).Seconds()

	os.WriteFile(filepath.Join(outDir, "claude.json"), stdout.Bytes(), 0o644)
	if stderr.Len() > 0 {
		os.WriteFile(filepath.Join(outDir, "claude.stderr.txt"), stderr.Bytes(), 0o644)
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		r.Status, r.Note = statusTimeout, "token counts are missing for timed-out runs"
		return r
	}
	parseAgentOutput(stdout.Bytes(), r)
	if r.Status == statusInfra && r.Note == "" {
		r.Note = strings.TrimSpace(fmt.Sprint(runErr, " ", firstLine(stderr.String())))
	}
	if hooked && r.Status == "" {
		if _, err := os.Stat(filepath.Join(outDir, "gate.log")); err != nil {
			r.Status, r.Note = statusInfra, "the gate hook did not run, so this is not a gated result"
		}
	}
	return r
}

func parseAgentOutput(raw []byte, r *result) {
	var o struct {
		Subtype string  `json:"subtype"`
		IsError bool    `json:"is_error"`
		Result  string  `json:"result"`
		Cost    float64 `json:"total_cost_usd"`
		Turns   int     `json:"num_turns"`
		Usage   struct {
			In         int64 `json:"input_tokens"`
			CacheWrite int64 `json:"cache_creation_input_tokens"`
			CacheRead  int64 `json:"cache_read_input_tokens"`
			Out        int64 `json:"output_tokens"`
		} `json:"usage"`
		ModelUsage map[string]struct {
			In         int64 `json:"inputTokens"`
			CacheWrite int64 `json:"cacheCreationInputTokens"`
			CacheRead  int64 `json:"cacheReadInputTokens"`
			Out        int64 `json:"outputTokens"`
		} `json:"modelUsage"`
	}
	if err := json.Unmarshal(raw, &o); err != nil {
		r.Status, r.Note = statusInfra, "agent did not return JSON: "+firstLine(string(raw))
		return
	}
	r.CostUSD, r.Turns = o.Cost, o.Turns
	if len(o.ModelUsage) > 0 { // per-model totals also include subagents
		for _, m := range o.ModelUsage {
			r.InputTokens += m.In
			r.CacheWriteTokens += m.CacheWrite
			r.CacheReadTokens += m.CacheRead
			r.OutputTokens += m.Out
		}
	} else {
		r.InputTokens, r.CacheWriteTokens = o.Usage.In, o.Usage.CacheWrite
		r.CacheReadTokens, r.OutputTokens = o.Usage.CacheRead, o.Usage.Out
	}
	switch {
	case strings.HasPrefix(o.Subtype, "error_max"):
		r.Status, r.Note = statusLimit, o.Subtype
	case o.IsError || strings.HasPrefix(o.Subtype, "error"):
		r.Status, r.Note = statusInfra, firstLine(o.Result)
	}
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 200 {
		s = s[:200]
	}
	return s
}
