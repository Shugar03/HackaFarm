package preflight

import (
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"hackafarm/internal/domain"
)

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func okClient() *http.Client {
	return &http.Client{Transport: roundTripper(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Status: "200 OK", Body: io.NopCloser(strings.NewReader("ok")), Header: make(http.Header)}, nil
	})}
}

func baseState() *domain.State {
	return &domain.State{Config: domain.Config{Mode: "solo", DeployURL: "https://example.com", DemoModePath: "/?demo=1"}, Brief: domain.Brief{MaxVideoSeconds: 180, HardRules: []domain.HardRule{{ID: "license", CheckType: "license"}}, Rubric: []domain.RubricItem{{ID: "a", Weight: 100, Evidence: "proof"}}}, Blueprint: domain.Blueprint{DemoModeSpec: "seeded deterministic demo"}}
}

func TestPreflightPassesCleanFixture(t *testing.T) {
	dir := t.TempDir()
	write := func(name string) {
		if err := osWrite(dir + "/" + name); err != nil {
			t.Fatal(err)
		}
	}
	write("LICENSE")
	write("README.md")
	rep := Run(dir, baseState(), Options{HTTPClient: okClient(), GitFiles: []string{"README.md"}, ModifiedFiles: []string{}, Env: func(string) string { return "" }})
	if rep.Blockers != 0 {
		t.Fatalf("unexpected blockers: %+v", rep)
	}
}

func TestSecretsAndOwnership(t *testing.T) {
	dir := t.TempDir()
	if err := osWriteContent(dir+"/leak.go", "package x\nconst k = \"sk_live_1234567890123456\"\n"); err != nil {
		t.Fatal(err)
	}
	st := baseState()
	st.Config.Mode = "team"
	st.Config.Members = []domain.Member{{ID: "m1", OwnedPaths: []string{"web"}}}
	rep := Run(dir, st, Options{HTTPClient: okClient(), GitFiles: []string{".env"}, ModifiedFiles: []string{"api/server.go", ".hackafarm/config.json"}, Env: func(string) string { return "" }, Member: "m1"})
	if rep.Blockers == 0 {
		t.Fatalf("expected blockers %+v", rep)
	}
	var sec, own bool
	for _, c := range rep.Checks {
		if c.ID == "secrets" && c.Status == "fail" {
			sec = true
		}
		if c.ID == "ownership" && c.Status == "warn" {
			own = true
		}
	}
	if !sec || !own {
		t.Fatalf("secrets=%v ownership=%v report=%+v", sec, own, rep)
	}
}

func TestSponsorAndRubricWarnings(t *testing.T) {
	dir := t.TempDir()
	_ = osWrite(dir + "/LICENSE")
	_ = osWrite(dir + "/README.md")
	st := baseState()
	st.Brief.Bounties = []domain.Bounty{{ID: "b", Targeted: true}}
	st.Brief.Rubric = []domain.RubricItem{{ID: "x", Weight: 50}}
	rep := Run(dir, st, Options{HTTPClient: okClient(), GitFiles: []string{}, ModifiedFiles: []string{}, Env: func(string) string { return "" }})
	var sponsor, rubric bool
	for _, c := range rep.Checks {
		if c.ID == "sponsors" && c.Status == "warn" {
			sponsor = true
		}
		if c.ID == "rubric" && c.Status == "warn" {
			rubric = true
		}
	}
	if !sponsor || !rubric {
		t.Fatalf("missing warnings %+v", rep)
	}
}

func osWrite(path string) error                 { return os.WriteFile(path, []byte("x"), 0o644) }
func osWriteContent(path, content string) error { return os.WriteFile(path, []byte(content), 0o644) }

func TestSecretsSkipsBinaryAndOwnershipRenameDestination(t *testing.T) {
	dir := t.TempDir()
	if err := osWrite(dir + "/LICENSE"); err != nil {
		t.Fatal(err)
	}
	if err := osWrite(dir + "/README.md"); err != nil {
		t.Fatal(err)
	}
	if err := osWriteContent(dir+"/binpayload", "x\x00sk_live_1234567890123456"); err != nil {
		t.Fatal(err)
	}
	st := baseState()
	st.Config.Mode = "team"
	st.Config.Members = []domain.Member{{ID: "m1", OwnedPaths: []string{"web"}}}
	rep := Run(dir, st, Options{HTTPClient: okClient(), GitFiles: []string{}, ModifiedFiles: []string{"old.go -> web/new.go"}, Env: func(string) string { return "" }, Member: "m1"})
	var secrets, ownership Check
	for _, c := range rep.Checks {
		if c.ID == "secrets" {
			secrets = c
		}
		if c.ID == "ownership" {
			ownership = c
		}
	}
	if secrets.Status != "pass" {
		t.Fatalf("binary secret scan did not skip: %+v", secrets)
	}
	if ownership.Status != "pass" {
		t.Fatalf("rename destination not honored: %+v", ownership)
	}
}
