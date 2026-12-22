package setup

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// Run this test binary as the host, not a shell script or the user's Codex.
func TestCodexTrustProcess(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"modified", "null-init", "truncated", "oversize", "timeout"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("GOMEMORY_TEST_CODEX_REPLY", mode)
			start := time.Now()
			states := runCodexHooks(4*time.Second, exe, "-test.run=^TestCodexTrustHost$")
			elapsed := time.Since(start)
			if mode == "modified" {
				if states["key"].issue() != "modificado" {
					t.Fatal("no validated hooks/list response")
				}
				return
			}
			if states != nil {
				t.Fatalf("accepted %s response", mode)
			}
			if mode == "timeout" && (elapsed < 4*time.Second || elapsed > 8*time.Second) {
				t.Fatalf("expected termination at the 4s deadline, got %s", elapsed)
			}
		})
	}
}

func TestCodexTrustHost(t *testing.T) {
	mode := os.Getenv("GOMEMORY_TEST_CODEX_REPLY")
	if mode == "" {
		t.Skip("child process only")
	}
	dec := json.NewDecoder(os.Stdin)
	for id, method := range []string{"initialize", "initialized", "hooks/list"} {
		var req struct{ Method string }
		if err := dec.Decode(&req); err != nil || req.Method != method {
			t.Fatalf("step %d: expected %s", id, method)
		}
		if method == "initialize" {
			if mode == "null-init" {
				fmt.Println(`{"id":1,"result":null}`)
			} else {
				fmt.Println(`{"id":1,"result":{}}`)
			}
		}
	}
	switch mode {
	case "truncated":
		fmt.Print(`{"id":2,"result":`)
		return
	case "timeout":
		time.Sleep(12 * time.Second)
	case "oversize":
		fmt.Print(strings.Repeat(" ", 4<<20))
	}
	fmt.Println(`{"id":2,"result":{"data":[{"hooks":[{"key":"key","enabled":true,"trustStatus":"modified"}],"errors":[]}]}}`)
}
