package learn

import (
	"testing"

	"hackafarm/internal/domain"
)

func TestSaveProjectAndGlobalUpsert(t *testing.T) {
	root := t.TempDir()
	home := t.TempDir()
	pm := domain.PostMortem{HackathonName: "Hack", ProjectName: "Proj", Placement: "winner", FinalScore: 9, Worked: []string{"scope"}}
	if _, err := Save(root, home, pm, false); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadProject(root)
	if err != nil || loaded.Placement != "winner" || loaded.Worked == nil || loaded.Broke == nil {
		t.Fatalf("bad project load %+v err=%v", loaded, err)
	}
	pm.Placement = "finalist"
	if _, err := Save(root, home, pm, false); err != nil {
		t.Fatal(err)
	}
	h, err := LoadHistory(home)
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Entries) != 1 || h.Entries[0].Placement != "finalist" {
		t.Fatalf("bad history %+v", h)
	}
}

func TestNoGlobalStillWritesProject(t *testing.T) {
	root := t.TempDir()
	home := t.TempDir()
	if _, err := Save(root, home, domain.PostMortem{ProjectName: "x"}, true); err != nil {
		t.Fatal(err)
	}
	h, err := LoadHistory(home)
	if err != nil || len(h.Entries) != 0 {
		t.Fatalf("unexpected global entries %+v err=%v", h, err)
	}
}
