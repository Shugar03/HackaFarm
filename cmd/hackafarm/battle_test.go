package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestSimulated24hBattle exercises the entire real-world team hackathon lifecycle
// under realistic failure injection (leaked secret, missing license, URL recon,
// rubric-weighted idea scoring, HyperFrames video scaffold, Demo Kit, clean pass).
func TestSimulated24hBattle(t *testing.T) {
	mockHack := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<html><head><title>BattleHack 2026</title></head><body><h1>BattleHack 2026</h1><p>Prize pool $50,000. Video limit 3 minutes.</p></body></html>`))
	}))
	defer mockHack.Close()

	tmp := t.TempDir()
	exe := filepath.Join(tmp, "hackafarm-battle")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	build := exec.Command("go", "build", "-o", exe, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}

	project := filepath.Join(tmp, "arena")
	if err := os.Mkdir(project, 0o755); err != nil {
		t.Fatal(err)
	}

	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command(exe, args...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("cmd %v failed: %v\n%s", args, err, out)
		}
		return string(out)
	}
	expectExit2 := func(args ...string) string {
		t.Helper()
		cmd := exec.Command(exe, args...)
		out, err := cmd.CombinedOutput()
		exitErr, ok := err.(*exec.ExitError)
		if !ok || exitErr.ExitCode() != 2 {
			t.Fatalf("expected exit 2 for %v, got err=%v\n%s", args, err, out)
		}
		return string(out)
	}

	// H0: Initialize team hackathon & sync all 7 agent skills
	run("--dir", project, "init", "--name", "HackaFarmArena", "--hackathon", "BattleHack 2026", "--mode", "team", "--preset", "ai-agents", "--hours", "24", "--sync-agents", "devin,agents", "--json")

	// H0.5: Ingest hackathon rules URL automatically
	reconOut := run("--dir", project, "recon", "--url", mockHack.URL, "--json")
	if !strings.Contains(reconOut, "BattleHack 2026") || !strings.Contains(reconOut, "$50,000") {
		t.Fatalf("recon ingest failed: %s", reconOut)
	}

	// H2: Add idea with full rubric_scores (60% weight) + select + freeze blueprint
	ideaOut := run("--dir", project, "idea", "add", "--id", "win", "--title", "Agent War Room", "--one-liner", "Zero-chaos execution", "--magic-moment", "15s live deterministic demo", "--feasibility", "9", "--demo-impact", "9", "--risk", "2", "--rubric", "innovation=9,execution=9,impact=8,demo=9,design=8", "--json")
	if !strings.Contains(ideaOut, `"weighted_total": 85.2`) {
		t.Fatalf("expected full rubric-weighted score 85.2, got: %s", ideaOut)
	}
	run("--dir", project, "idea", "select", "win")
	run("--dir", project, "blueprint", "freeze")

	// H4: Drop in deterministic ?demo=1 helper kit
	run("--dir", project, "demo-kit", "--lang", "ts", "--out", "src/lib", "--json")
	if _, err := os.Stat(filepath.Join(project, "src", "lib", "demoMode.ts")); err != nil {
		t.Fatalf("missing demoMode.ts: %v", err)
	}

	// H18: Inject realistic disasters (leaked AWS key + missing LICENSE) -> preflight MUST exit 2
	leakFile := filepath.Join(project, "src", "leak.ts")
	if err := os.WriteFile(leakFile, []byte(`export const k = "AKIA1234567890ABCDEF";`), 0o644); err != nil {
		t.Fatal(err)
	}
	failRep := expectExit2("--dir", project, "preflight", "--json")
	if !strings.Contains(failRep, "AWS access key") || !strings.Contains(failRep, "LICENSE") {
		t.Fatalf("preflight missed injected blockers: %s", failRep)
	}

	// H19: Remediate disasters (remove secret, add LICENSE + README) -> guard check must pass (0 blockers)
	_ = os.Remove(leakFile)
	_ = os.WriteFile(filepath.Join(project, "LICENSE"), []byte("MIT"), 0o644)
	_ = os.WriteFile(filepath.Join(project, "README.md"), []byte("# HackaFarmArena"), 0o644)
	run("--dir", project, "guard", "check", "--json")

	// H21: Export all artifacts + render-ready HyperFrames video scaffold
	expOut := run("--dir", project, "export", "--format", "all", "--scaffold", "--json")
	if !strings.Contains(expOut, "index.html") {
		t.Fatalf("missing hyperframes scaffold in export output: %s", expOut)
	}
	for _, p := range []string{
		filepath.Join(project, ".hackafarm", "exports", "README.generated.md"),
		filepath.Join(project, ".hackafarm", "exports", "DEVPOST.md"),
		filepath.Join(project, ".hackafarm", "exports", "DORAHACKS.md"),
		filepath.Join(project, ".hackafarm", "exports", "hyperframes-brief.json"),
		filepath.Join(project, ".hackafarm", "exports", "hyperframes-video", "index.html"),
		filepath.Join(project, ".hackafarm", "exports", "hyperframes-video", "narration-script.txt"),
		filepath.Join(project, ".hackafarm", "exports", "hyperframes-video", "README-RENDER.md"),
	} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("missing battle export %s: %v", p, err)
		}
	}

	// H24: Record post-mortem learning
	run("--dir", project, "learn", "--placement", "1st place", "--score", "9.4", "--worked", "recon url ingest + demo-kit", "--rule", "always grill before freeze", "--no-global", "--json")
}
