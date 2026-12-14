package agents

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	canonical "hackafarm/skills"
)

var Names = []string{"hackafarm", "hackafarm-recon", "hackafarm-ideate", "hackafarm-grill", "hackafarm-blueprint", "hackafarm-demo", "hackafarm-judge"}

const startMarker = "<!-- hackafarm:start -->"
const endMarker = "<!-- hackafarm:end -->"

func Sync(projectDir string, targets []string, force bool) ([]string, error) {
	if len(targets) == 0 {
		targets = []string{"devin", "agents", "claude"}
	}
	var written []string
	seen := map[string]bool{}
	for _, target := range targets {
		target = strings.ToLower(strings.TrimSpace(target))
		if target == "codex" {
			target = "agents"
		}
		if target == "" || seen[target] {
			continue
		}
		seen[target] = true
		var base, instructions string
		switch target {
		case "devin":
			base = filepath.Join(projectDir, ".devin", "skills")
		case "agents":
			base = filepath.Join(projectDir, ".agents", "skills")
			instructions = filepath.Join(projectDir, "AGENTS.md")
		case "claude":
			base = filepath.Join(projectDir, ".claude", "skills")
			instructions = filepath.Join(projectDir, "CLAUDE.md")
		default:
			return written, fmt.Errorf("unknown sync target %q (expected devin, agents, codex or claude)", target)
		}
		for _, name := range Names {
			b, err := fs.ReadFile(canonical.FS, name+"/SKILL.md")
			if err != nil {
				return written, err
			}
			dest := filepath.Join(base, name, "SKILL.md")
			if _, err := os.Stat(dest); err == nil && !force {
				continue
			}
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				return written, err
			}
			if err := os.WriteFile(dest, b, 0o644); err != nil {
				return written, err
			}
			written = append(written, dest)
		}
		if instructions != "" {
			if err := upsertManagedBlock(instructions, managedBlock()); err != nil {
				return written, err
			}
			written = append(written, instructions)
		}
	}
	return written, nil
}

func managedBlock() string {
	return startMarker + "\n\n## HackaFarm\n\nThis project uses HackaFarm for hackathon execution. Read `.hackafarm/` as source of truth and prefer `hackafarm` CLI/MCP tools for mutations. Skills are synchronized into `.agents/skills/` or `.claude/skills/`; edit canonical copies in the HackaFarm installation, not generated copies.\n\n" + endMarker
}

func upsertManagedBlock(path, block string) error {
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	text := string(b)
	si, ei := strings.Index(text, startMarker), strings.Index(text, endMarker)
	if si >= 0 && ei > si {
		ei += len(endMarker)
		text = strings.TrimRight(text[:si], "\n") + "\n\n" + block + text[ei:]
	} else {
		if strings.TrimSpace(text) != "" {
			text = strings.TrimRight(text, "\n") + "\n\n"
		}
		text += block + "\n"
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

func MCPConfig(client, binaryPath string) (string, error) {
	if binaryPath == "" {
		binaryPath = "hackafarm"
	}
	escaped := strings.ReplaceAll(binaryPath, `\`, `\\`)
	json := fmt.Sprintf("{\n  \"mcpServers\": {\n    \"hackafarm\": {\n      \"command\": \"%s\",\n      \"args\": [\"mcp\"]\n    }\n  }\n}\n", escaped)
	toml := fmt.Sprintf("[mcp_servers.hackafarm]\ncommand = \"%s\"\nargs = [\"mcp\"]\n", escaped)
	switch strings.ToLower(client) {
	case "devin", "claude", "cursor":
		return json, nil
	case "codex":
		return toml, nil
	case "all":
		return "# devin / claude / cursor\n" + json + "\n# codex\n" + toml, nil
	default:
		return "", fmt.Errorf("unknown MCP client %q (expected devin, claude, codex, cursor or all)", client)
	}
}
