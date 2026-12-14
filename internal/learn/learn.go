package learn

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"hackafarm/internal/domain"
)

type History struct {
	Entries []domain.PostMortem `json:"entries"`
}

func projectPath(root string) string { return filepath.Join(root, ".hackafarm", "postmortem.json") }
func historyPath(homeDir string) string {
	return filepath.Join(homeDir, ".hackafarm", "history.json")
}

func normalizeHistory(h *History) {
	if h.Entries == nil {
		h.Entries = []domain.PostMortem{}
	}
	for i := range h.Entries {
		h.Entries[i].Normalize()
	}
}

func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func Save(root, homeDir string, pm domain.PostMortem, noGlobal bool) (domain.PostMortem, error) {
	if root == "" {
		return pm, errors.New("project root required")
	}
	if pm.RecordedAt.IsZero() {
		pm.RecordedAt = time.Now().UTC()
	}
	pm.Normalize()
	if err := writeJSON(projectPath(root), pm); err != nil {
		return pm, err
	}
	if noGlobal {
		return pm, nil
	}
	if homeDir == "" {
		var err error
		homeDir, err = os.UserHomeDir()
		if err != nil {
			return pm, err
		}
	}
	h, err := LoadHistory(homeDir)
	if err != nil {
		return pm, err
	}
	replaced := false
	for i := range h.Entries {
		if h.Entries[i].ProjectName == pm.ProjectName && h.Entries[i].HackathonName == pm.HackathonName {
			h.Entries[i] = pm
			replaced = true
			break
		}
	}
	if !replaced {
		h.Entries = append(h.Entries, pm)
	}
	return pm, writeJSON(historyPath(homeDir), h)
}

func LoadProject(root string) (domain.PostMortem, error) {
	var pm domain.PostMortem
	err := readJSON(projectPath(root), &pm)
	if errors.Is(err, os.ErrNotExist) {
		pm.Normalize()
		return pm, nil
	}
	pm.Normalize()
	return pm, err
}

func LoadHistory(homeDir string) (History, error) {
	var h History
	err := readJSON(historyPath(homeDir), &h)
	if errors.Is(err, os.ErrNotExist) {
		normalizeHistory(&h)
		return h, nil
	}
	normalizeHistory(&h)
	return h, err
}
