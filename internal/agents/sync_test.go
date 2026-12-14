package agents

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSyncTargetsAndManagedBlock(t *testing.T) {
	dir := t.TempDir()
	written, err := Sync(dir, []string{"devin", "codex", "claude"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(written) < 21 {
		t.Fatalf("too few files written: %d", len(written))
	}
	for _, p := range []string{".devin/skills/hackafarm/SKILL.md", ".devin/skills/hackafarm-grill/SKILL.md", ".agents/skills/hackafarm-judge/SKILL.md", ".claude/skills/hackafarm-demo/SKILL.md", "AGENTS.md", "CLAUDE.md"} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(p))); err != nil {
			t.Fatalf("missing %s: %v", p, err)
		}
	}
	b, _ := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if !strings.Contains(string(b), "<!-- hackafarm:start -->") || strings.Count(string(b), "hackafarm:start") != 1 {
		t.Fatal("managed block missing or duplicated")
	}
	written2, err := Sync(dir, []string{"agents"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(written2) != 1 {
		t.Fatalf("without force should only update AGENTS.md, got %v", written2)
	}
	if _, err := Sync(dir, []string{"bogus"}, false); err == nil {
		t.Fatal("bogus target accepted")
	}
}

func TestMCPConfig(t *testing.T) {
	j, err := MCPConfig("claude", "hackafarm.exe")
	if err != nil || !strings.Contains(j, "mcpServers") {
		t.Fatalf("bad json %q err=%v", j, err)
	}
	toml, err := MCPConfig("codex", "hackafarm.exe")
	if err != nil || !strings.Contains(toml, "[mcp_servers.hackafarm]") {
		t.Fatalf("bad toml %q err=%v", toml, err)
	}
}
