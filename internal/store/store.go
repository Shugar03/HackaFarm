package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"hackafarm/internal/domain"
)

const DirName = ".hackafarm"

type Store struct{ Root string }

func New(root string) *Store             { return &Store{Root: root} }
func (s *Store) Dir() string             { return filepath.Join(s.Root, DirName) }
func (s *Store) Exists() bool            { st, err := os.Stat(s.Dir()); return err == nil && st.IsDir() }
func (s *Store) path(name string) string { return filepath.Join(s.Dir(), name) }

func writeAtomic(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err = tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Rename(name, path); err != nil {
		_ = os.Remove(path)
		if err2 := os.Rename(name, path); err2 != nil {
			return fmt.Errorf("atomic rename: %w", err2)
		}
	}
	return nil
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func (s *Store) Init(cfg domain.Config, brief domain.Brief, ideas domain.IdeasFile, bp domain.Blueprint, tasks domain.TasksFile, sub domain.Submission) error {
	if s.Exists() {
		return errors.New(".hackafarm already exists")
	}
	if err := os.MkdirAll(s.Dir(), 0o755); err != nil {
		return err
	}
	cfg.Normalize()
	brief.Normalize()
	ideas.Normalize()
	bp.Normalize()
	tasks.Normalize()
	sub.Normalize()
	for name, v := range map[string]any{
		"config.json": cfg, "brief.json": brief, "ideas.json": ideas, "blueprint.json": bp, "tasks.json": tasks, "submission.json": sub,
	} {
		if err := writeAtomic(s.path(name), v); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) LoadConfig() (domain.Config, error) {
	var v domain.Config
	err := readJSON(s.path("config.json"), &v)
	v.Normalize()
	return v, err
}
func (s *Store) SaveConfig(v domain.Config) error {
	v.Normalize()
	return writeAtomic(s.path("config.json"), v)
}
func (s *Store) LoadBrief() (domain.Brief, error) {
	var v domain.Brief
	err := readJSON(s.path("brief.json"), &v)
	v.Normalize()
	return v, err
}
func (s *Store) SaveBrief(v domain.Brief) error {
	v.Normalize()
	return writeAtomic(s.path("brief.json"), v)
}
func (s *Store) LoadIdeas() (domain.IdeasFile, error) {
	var v domain.IdeasFile
	err := readJSON(s.path("ideas.json"), &v)
	v.Normalize()
	return v, err
}
func (s *Store) SaveIdeas(v domain.IdeasFile) error {
	v.Normalize()
	return writeAtomic(s.path("ideas.json"), v)
}
func (s *Store) LoadBlueprint() (domain.Blueprint, error) {
	var v domain.Blueprint
	err := readJSON(s.path("blueprint.json"), &v)
	v.Normalize()
	return v, err
}
func (s *Store) SaveBlueprint(v domain.Blueprint) error {
	v.Normalize()
	return writeAtomic(s.path("blueprint.json"), v)
}
func (s *Store) LoadTasks() (domain.TasksFile, error) {
	var v domain.TasksFile
	err := readJSON(s.path("tasks.json"), &v)
	v.Normalize()
	return v, err
}
func (s *Store) SaveTasks(v domain.TasksFile) error {
	v.Normalize()
	return writeAtomic(s.path("tasks.json"), v)
}
func (s *Store) LoadSubmission() (domain.Submission, error) {
	var v domain.Submission
	err := readJSON(s.path("submission.json"), &v)
	v.Normalize()
	return v, err
}
func (s *Store) SaveSubmission(v domain.Submission) error {
	v.Normalize()
	return writeAtomic(s.path("submission.json"), v)
}

func (s *Store) LoadAll() (*domain.State, error) {
	var st domain.State
	var err error
	if st.Config, err = s.LoadConfig(); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	if st.Brief, err = s.LoadBrief(); err != nil {
		return nil, fmt.Errorf("brief: %w", err)
	}
	if st.Ideas, err = s.LoadIdeas(); err != nil {
		return nil, fmt.Errorf("ideas: %w", err)
	}
	if st.Blueprint, err = s.LoadBlueprint(); err != nil {
		return nil, fmt.Errorf("blueprint: %w", err)
	}
	if st.Tasks, err = s.LoadTasks(); err != nil {
		return nil, fmt.Errorf("tasks: %w", err)
	}
	if st.Submission, err = s.LoadSubmission(); err != nil {
		return nil, fmt.Errorf("submission: %w", err)
	}
	st.Normalize()
	return &st, nil
}
