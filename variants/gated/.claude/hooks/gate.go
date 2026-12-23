// gate runs when the agent says it is done. If a check fails, it sends the
// output back and the agent has to keep working.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
)

func main() {
	var in struct {
		Active bool `json:"stop_hook_active"`
	}
	json.NewDecoder(os.Stdin).Decode(&in)
	if in.Active {
		return // already sent back once: do not loop forever
	}
	for _, args := range [][]string{
		{"vet", "./..."},
		{"test", "./internal/...", "./tests/unit/..."},
	} {
		out, err := exec.Command("go", args...).CombinedOutput()
		record(args[0], err == nil)
		if err == nil {
			continue
		}
		if len(out) > 4000 {
			out = out[len(out)-4000:]
		}
		json.NewEncoder(os.Stdout).Encode(map[string]string{
			"decision": "block",
			"reason":   fmt.Sprintf("go %v failed. Fix the cause, do not weaken the tests.\n%s", args, out),
		})
		return
	}
}

// record leaves proof in the results folder that the gate really ran.
func record(check string, ok bool) {
	f, err := os.OpenFile(os.Getenv("AGENT_EVAL_GATE_LOG"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s ok=%v\n", check, ok)
}
