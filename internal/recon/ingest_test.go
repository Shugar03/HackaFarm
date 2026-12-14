package recon

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIngestURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<html><head><title>Global AI Hack 2026</title><style>.x{color:red}</style></head><body><h1>Prizes</h1><p>Grand prize $25,000 and sponsor bounty $5,000. Demo video max 3 minutes.</p><a href="https://example.com/rules">Rules</a><script>alert("ignore")</script></body></html>`))
	}))
	defer srv.Close()

	dir := t.TempDir()
	snap, err := IngestURL(dir, srv.URL, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	if snap.Title != "Global AI Hack 2026" {
		t.Fatalf("unexpected title: %q", snap.Title)
	}
	if len(snap.DetectedPrizes) < 2 || len(snap.VideoHints) < 1 {
		t.Fatalf("expected prizes and video hints, got %+v", snap)
	}
	if strings.Contains(snap.Excerpt, "alert(") {
		t.Fatalf("script content leaked into excerpt: %s", snap.Excerpt)
	}
	b, err := os.ReadFile(filepath.Join(dir, ".hackafarm", "recon-source.md"))
	if err != nil || !strings.Contains(string(b), "Global AI Hack 2026") {
		t.Fatalf("markdown snapshot missing or invalid: %v %s", err, string(b))
	}
}
