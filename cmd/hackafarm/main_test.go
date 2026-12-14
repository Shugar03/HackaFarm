package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestEndToEndLifecycle(t *testing.T) {
	tmp := t.TempDir()
	exe := filepath.Join(tmp, "hackafarm-test")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	build := exec.Command("go", "build", "-o", exe, ".")
	build.Dir = "."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}
	project := filepath.Join(tmp, "project")
	if err := os.Mkdir(project, 0o755); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command(exe, args...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("command %v failed: %v\n%s", args, err, out)
		}
		return string(out)
	}
	allowExit2 := func(args ...string) string {
		t.Helper()
		cmd := exec.Command(exe, args...)
		out, err := cmd.CombinedOutput()
		if exit, ok := err.(*exec.ExitError); err != nil && (!ok || exit.ExitCode() != 2) {
			t.Fatalf("command %v failed unexpectedly: %v\n%s", args, err, out)
		}
		return string(out)
	}

	run("--dir", project, "init", "--name", "Lifecycle", "--hackathon", "TestHack", "--mode", "solo", "--preset", "mixed", "--hours", "24", "--json")
	run("--dir", project, "agents", "sync", "--targets", "devin,agents")
	run("--dir", project, "idea", "add", "--id", "i1", "--title", "Judge copilot", "--one-liner", "Wins with evidence", "--magic-moment", "Live score projection", "--feasibility", "8", "--demo-impact", "9", "--risk", "2", "--json")
	run("--dir", project, "idea", "select", "i1")
	run("--dir", project, "blueprint", "freeze")
	run("--dir", project, "task", "add", "--id", "t1", "--title", "Build vertical slice", "--priority", "1")
	run("--dir", project, "task", "done", "t1")
	allowExit2("--dir", project, "preflight", "--json")
	exportOut := run("--dir", project, "export", "--format", "all", "--json")
	if !strings.Contains(exportOut, "hyperframes-brief.json") {
		t.Fatalf("export output missing hyperframes: %s", exportOut)
	}
	for _, name := range []string{"README.generated.md", "DEVPOST.md", "DORAHACKS.md", "hyperframes-storyboard.md", "hyperframes-brief.json"} {
		if _, err := os.Stat(filepath.Join(project, ".hackafarm", "exports", name)); err != nil {
			t.Fatalf("missing export %s: %v", name, err)
		}
	}
	run("--dir", project, "learn", "--placement", "finalist", "--score", "8.5", "--worked", "timeboxing", "--rule", "freeze earlier", "--no-global", "--json")
	if _, err := os.Stat(filepath.Join(project, ".hackafarm", "postmortem.json")); err != nil {
		t.Fatalf("missing postmortem: %v", err)
	}
	status := run("--dir", project, "status", "--json")
	if !strings.Contains(status, "remaining_human") || !strings.Contains(status, "next_action") {
		t.Fatalf("bad status output %s", status)
	}
}
