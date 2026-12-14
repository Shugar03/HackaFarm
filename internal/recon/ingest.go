package recon

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type SourceSnapshot struct {
	URL           string    `json:"url"`
	FetchedAt     time.Time `json:"fetched_at"`
	StatusCode    int       `json:"status_code"`
	Title         string    `json:"title"`
	DetectedPrizes []string `json:"detected_prizes"`
	VideoHints    []string  `json:"video_hints"`
	Links         []string  `json:"links"`
	Excerpt       string    `json:"excerpt"`
	SavedMarkdown string    `json:"saved_markdown"`
}

var (
	reScript   = regexp.MustCompile(`(?is)<(script|style|noscript|svg)[^>]*>.*?</(script|style|noscript|svg)>`)
	reTitle    = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	reTags     = regexp.MustCompile(`(?s)<[^>]+>`)
	reSpaces   = regexp.MustCompile(`[ \t\r]+`)
	reNewlines = regexp.MustCompile(`\n{3,}`)
	rePrize    = regexp.MustCompile(`\$[0-9][0-9,]*(?:\.[0-9]{2})?(?:\s*[kKmM])?`)
	reVideo    = regexp.MustCompile(`(?i)\b(?:[1-9]\s*(?:min|minute|minutes|minuto|minutos)|(?:60|90|120|150|180|240|300)\s*(?:sec|secs|seconds|segundos))\b`)
	reHref     = regexp.MustCompile(`(?i)href=["'](https?://[^"'#\s]+)["']`)
)

func IngestURL(root, rawURL string, client *http.Client) (SourceSnapshot, error) {
	if strings.TrimSpace(rawURL) == "" {
		return SourceSnapshot{}, fmt.Errorf("url is required")
	}
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "https://" + rawURL
	}
	if client == nil {
		client = &http.Client{Timeout: 12 * time.Second}
	}
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return SourceSnapshot{}, err
	}
	req.Header.Set("User-Agent", "HackaFarm-Recon/0.1 (+local-first hackathon assistant)")
	resp, err := client.Do(req)
	if err != nil {
		return SourceSnapshot{}, fmt.Errorf("fetch %s: %w", rawURL, err)
	}
	defer resp.Body.Close()
	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return SourceSnapshot{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		return SourceSnapshot{}, fmt.Errorf("fetch %s returned HTTP %d", rawURL, resp.StatusCode)
	}

	rawHTML := string(bodyBytes)
	title := ""
	if m := reTitle.FindStringSubmatch(rawHTML); len(m) > 1 {
		title = strings.TrimSpace(html.UnescapeString(reTags.ReplaceAllString(m[1], "")))
	}

	cleaned := reScript.ReplaceAllString(rawHTML, "\n")
	cleaned = strings.NewReplacer("</p>", "\n", "</div>", "\n", "</li>", "\n", "<br>", "\n", "<br/>", "\n", "</h1>", "\n", "</h2>", "\n", "</h3>", "\n").Replace(cleaned)
	cleaned = reTags.ReplaceAllString(cleaned, " ")
	cleaned = html.UnescapeString(cleaned)
	cleaned = reSpaces.ReplaceAllString(cleaned, " ")
	lines := strings.Split(cleaned, "\n")
	var compact []string
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l != "" {
			compact = append(compact, l)
		}
	}
	text := reNewlines.ReplaceAllString(strings.Join(compact, "\n"), "\n\n")

	prizes := uniqueMatches(rePrize.FindAllString(text, 20), 12)
	videoHints := uniqueMatches(reVideo.FindAllString(text, 10), 8)
	links := uniqueSubmatches(reHref.FindAllStringSubmatch(rawHTML, 40), 15)

	excerpt := text
	if len(excerpt) > 12000 {
		excerpt = excerpt[:12000] + "\n...[truncated]"
	}

	mdPath := filepath.Join(root, ".hackafarm", "recon-source.md")
	jsonPath := filepath.Join(root, ".hackafarm", "recon-source.json")
	if err := os.MkdirAll(filepath.Dir(mdPath), 0o755); err != nil {
		return SourceSnapshot{}, err
	}

	snap := SourceSnapshot{
		URL:            rawURL,
		FetchedAt:      time.Now().UTC(),
		StatusCode:     resp.StatusCode,
		Title:          title,
		DetectedPrizes: prizes,
		VideoHints:     videoHints,
		Links:          links,
		Excerpt:        excerpt,
		SavedMarkdown:  mdPath,
	}

	var md strings.Builder
	fmt.Fprintf(&md, "# Recon Source Snapshot\n\n- URL: %s\n- Title: %s\n- Fetched: %s\n", snap.URL, snap.Title, snap.FetchedAt.Format(time.RFC3339))
	if len(prizes) > 0 {
		fmt.Fprintf(&md, "- Detected prizes: %s\n", strings.Join(prizes, ", "))
	}
	if len(videoHints) > 0 {
		fmt.Fprintf(&md, "- Detected video limits: %s\n", strings.Join(videoHints, ", "))
	}
	fmt.Fprintf(&md, "\n## Extracted Content\n\n%s\n", excerpt)

	if err := os.WriteFile(mdPath, []byte(md.String()), 0o644); err != nil {
		return SourceSnapshot{}, err
	}
	if b, err := json.MarshalIndent(snap, "", "  "); err == nil {
		_ = os.WriteFile(jsonPath, append(b, '\n'), 0o644)
	}
	return snap, nil
}

func uniqueMatches(in []string, max int) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, x := range in {
		k := strings.TrimSpace(x)
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, k)
		if len(out) >= max {
			break
		}
	}
	return out
}

func uniqueSubmatches(in [][]string, max int) []string {
	raw := make([]string, 0, len(in))
	for _, m := range in {
		if len(m) > 1 {
			raw = append(raw, m[1])
		}
	}
	return uniqueMatches(raw, max)
}
