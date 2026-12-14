package preflight

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"hackafarm/internal/domain"
)

type Check struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Status      string   `json:"status"`
	Severity    string   `json:"severity"`
	Message     string   `json:"message"`
	Details     []string `json:"details,omitempty"`
	Remediation string   `json:"remediation,omitempty"`
}

type Report struct {
	Passed   bool    `json:"passed"`
	Blockers int     `json:"blockers"`
	Warnings int     `json:"warnings"`
	Checks   []Check `json:"checks"`
}

type Options struct {
	Member        string
	HTTPClient    *http.Client
	GitFiles      []string
	ModifiedFiles []string
	Env           func(string) string
}

var secretPatterns = []struct {
	name string
	re   *regexp.Regexp
}{
	{"AWS access key", regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`)},
	{"OpenAI/Anthropic key", regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}\b`)},
	{"GitHub token", regexp.MustCompile(`\b(?:ghp_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,})\b`)},
	{"Stripe live key", regexp.MustCompile(`\bsk_live_[A-Za-z0-9]{16,}\b`)},
	{"private key", regexp.MustCompile(`-----BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY-----`)},
	{"generic API key", regexp.MustCompile(`(?i)\b[A-Z0-9_]*(?:API|SECRET|TOKEN)[A-Z0-9_]*\s*=\s*["']?([A-Za-z0-9_./+=-]{16,})`)},
}

var skipDirs = map[string]bool{".git": true, "node_modules": true, "dist": true, "bin": true, ".hackafarm": true}
var placeholders = map[string]bool{"changeme": true, "placeholder": true, "example": true, "dummy": true, "test": true, "yourkey": true}

func Run(root string, st *domain.State, opts Options) Report {
	if opts.HTTPClient == nil {
		opts.HTTPClient = &http.Client{Timeout: 5 * time.Second}
	}
	if opts.Env == nil {
		opts.Env = os.Getenv
	}
	checks := make([]Check, 9)
	var wg sync.WaitGroup
	run := func(i int, fn func() Check) { wg.Add(1); go func() { defer wg.Done(); checks[i] = fn() }() }
	run(0, func() Check { return checkSecrets(root, opts) })
	run(1, func() Check { return checkRules(root, st) })
	run(2, func() Check { return checkHTTP("deploy", st.Config.DeployURL, opts.HTTPClient) })
	run(3, func() Check { return checkDemoMode(st, opts.HTTPClient) })
	run(4, func() Check { return checkVideo(root, st) })
	run(5, func() Check { return checkSponsors(st) })
	run(6, func() Check { return checkRubric(st) })
	run(7, func() Check { return checkOwnership(root, st, opts) })
	run(8, func() Check { return checkGit(root, opts) })
	wg.Wait()
	rep := Report{Passed: true, Checks: checks}
	for _, c := range checks {
		if c.Status == "fail" && c.Severity == "blocker" {
			rep.Blockers++
			rep.Passed = false
		}
		if c.Status == "warn" || (c.Status == "fail" && c.Severity == "warning") {
			rep.Warnings++
		}
	}
	return rep
}

func pass(id, name, msg string) Check {
	return Check{ID: id, Name: name, Status: "pass", Severity: "warning", Message: msg}
}
func warn(id, name, msg, rem string, details ...string) Check {
	return Check{ID: id, Name: name, Status: "warn", Severity: "warning", Message: msg, Details: details, Remediation: rem}
}
func fail(id, name, msg, rem string, details ...string) Check {
	return Check{ID: id, Name: name, Status: "fail", Severity: "blocker", Message: msg, Details: details, Remediation: rem}
}
func skip(id, name, msg string) Check {
	return Check{ID: id, Name: name, Status: "skip", Severity: "warning", Message: msg}
}

func checkSecrets(root string, opts Options) Check {
	var findings []string
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if path != root && skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		info, err := d.Info()
		if err != nil || info.Size() > 2<<20 {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		probe := b
		if len(probe) > 512 {
			probe = probe[:512]
		}
		if bytes.IndexByte(probe, 0) >= 0 {
			return nil
		}
		text := string(b)
		for _, p := range secretPatterns {
			matches := p.re.FindAllStringSubmatch(text, 20)
			for _, m := range matches {
				candidate := m[0]
				if len(m) > 1 {
					candidate = m[1]
				}
				low := strings.ToLower(strings.ReplaceAll(candidate, "-", ""))
				bad := false
				for ph := range placeholders {
					if strings.Contains(low, ph) {
						bad = true
						break
					}
				}
				if !bad {
					rel, _ := filepath.Rel(root, path)
					findings = append(findings, fmt.Sprintf("%s: possible %s", rel, p.name))
					break
				}
			}
		}
		return nil
	})
	if len(opts.GitFiles) == 0 {
		if out, err := exec.Command("git", "-C", root, "ls-files").Output(); err == nil {
			opts.GitFiles = strings.Split(strings.TrimSpace(string(out)), "\n")
		}
	}
	for _, f := range opts.GitFiles {
		f = strings.TrimSpace(strings.ReplaceAll(f, "\\", "/"))
		if f == ".env" || strings.HasSuffix(f, "/.env") {
			findings = append(findings, f+": tracked .env file")
		}
	}
	if len(findings) > 0 {
		return fail("secrets", "Secret scan", "Potential secrets detected", "Remove secrets, rotate exposed credentials, and keep only .env.example placeholders", findings...)
	}
	return pass("secrets", "Secret scan", "No obvious secrets or tracked .env files detected")
}

func checkRules(root string, st *domain.State) Check {
	var missing []string
	for _, r := range st.Brief.HardRules {
		switch r.CheckType {
		case "license":
			if _, err := os.Stat(filepath.Join(root, "LICENSE")); err != nil {
				if _, err2 := os.Stat(filepath.Join(root, "LICENSE.md")); err2 != nil {
					missing = append(missing, r.ID+": LICENSE or LICENSE.md missing")
				}
			}
		case "video_max_seconds":
			// enforced by the video check once a video is configured
		case "custom":
			if !r.Satisfied {
				missing = append(missing, r.ID+": custom hard rule not satisfied")
			}
		default:
			if !r.Satisfied {
				missing = append(missing, r.ID+": hard rule not marked satisfied")
			}
		}
	}
	if len(missing) > 0 {
		return fail("rules", "Hackathon hard rules", "Hard rules are not satisfied", "Resolve every hard-rule violation before submission", missing...)
	}
	return pass("rules", "Hackathon hard rules", "All enforceable hard rules are satisfied")
}

func checkHTTP(id, url string, client *http.Client) Check {
	if url == "" {
		return skip(id, "Deployment healthcheck", "No deploy_url configured")
	}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return fail(id, "Deployment healthcheck", "Invalid deploy URL", "Fix config.deploy_url", err.Error())
	}
	res, err := client.Do(req)
	if err != nil {
		return fail(id, "Deployment healthcheck", "Deployment is unreachable", "Deploy the app and verify network access", err.Error())
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 1024))
	if res.StatusCode < 200 || res.StatusCode >= 400 {
		return fail(id, "Deployment healthcheck", "Deployment returned bad status", "Fix deploy availability", res.Status)
	}
	if len(strings.TrimSpace(string(b))) == 0 {
		return fail(id, "Deployment healthcheck", "Deployment returned an empty body", "Return a meaningful page or health payload")
	}
	return pass(id, "Deployment healthcheck", "Deployment responds successfully")
}

func checkDemoMode(st *domain.State, client *http.Client) Check {
	if st.Config.DeployURL == "" || st.Config.DemoModePath == "" {
		return skip("demo-mode", "Demo Mode endpoint", "deploy_url or demo_mode_path is not configured")
	}
	c := checkHTTP("demo-mode", strings.TrimRight(st.Config.DeployURL, "/")+"/"+strings.TrimLeft(st.Config.DemoModePath, "/"), client)
	c.Name = "Demo Mode endpoint"
	if c.Status == "pass" && strings.TrimSpace(st.Blueprint.DemoModeSpec) == "" {
		return warn("demo-mode", "Demo Mode endpoint", "Endpoint works but blueprint.demo_mode_spec is empty", "Document deterministic data, reset behavior and demo script in blueprint.demo_mode_spec")
	}
	return c
}

func checkVideo(root string, st *domain.State) Check {
	if st.Config.VideoPath == "" {
		return skip("video", "Demo video", "No video_path configured")
	}
	path := st.Config.VideoPath
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	if _, err := os.Stat(path); err != nil {
		return fail("video", "Demo video", "Configured video file does not exist", "Record the video or fix config.video_path", path)
	}
	max := st.Brief.MaxVideoSeconds
	if max <= 0 {
		max = 180
	}
	ff, err := exec.LookPath("ffprobe")
	if err != nil {
		return warn("video", "Demo video", "Video exists but duration was not verified", "Install ffprobe or verify duration manually", path)
	}
	out, err := exec.Command(ff, "-v", "error", "-show_entries", "format=duration", "-of", "default=noprint_wrappers=1:nokey=1", path).Output()
	if err != nil {
		return warn("video", "Demo video", "ffprobe could not read video duration", "Verify the file is a valid video", err.Error())
	}
	sec, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	if err != nil {
		return warn("video", "Demo video", "Could not parse video duration", "Verify duration manually", string(out))
	}
	if sec > float64(max) {
		return fail("video", "Demo video", "Video exceeds maximum duration", fmt.Sprintf("Trim video to <= %d seconds", max), fmt.Sprintf("duration %.2fs", sec))
	}
	return pass("video", "Demo video", fmt.Sprintf("Video exists and is %.1fs (limit %ds)", sec, max))
}

func checkSponsors(st *domain.State) Check {
	var missing []string
	for _, b := range st.Brief.Bounties {
		if !b.Targeted {
			continue
		}
		var parts []string
		if b.CodeEvidence == "" {
			parts = append(parts, "code_evidence")
		}
		if !b.InReadme {
			parts = append(parts, "in_readme")
		}
		if !b.InVideo {
			parts = append(parts, "in_video")
		}
		if len(parts) > 0 {
			missing = append(missing, b.ID+": missing "+strings.Join(parts, ", "))
		}
	}
	if len(missing) > 0 {
		return warn("sponsors", "Sponsor bounty evidence", "Targeted sponsor bounties lack complete evidence", "Add code evidence, README mentions and video mentions for every targeted bounty", missing...)
	}
	return pass("sponsors", "Sponsor bounty evidence", "All targeted bounties have complete evidence")
}

func checkRubric(st *domain.State) Check {
	var details []string
	weights := 0.0
	for _, r := range st.Brief.Rubric {
		weights += r.Weight
		if r.Evidence == "" {
			details = append(details, r.ID+": no evidence recorded")
		}
	}
	if len(st.Brief.Rubric) > 0 && (weights < 99.5 || weights > 100.5) {
		details = append(details, fmt.Sprintf("rubric weights sum to %.2f, expected ~100", weights))
	}
	if len(details) > 0 {
		return warn("rubric", "Rubric evidence", "Rubric coverage is incomplete", "Record concrete evidence for every criterion and normalize weights to 100", details...)
	}
	return pass("rubric", "Rubric evidence", "Rubric weights and evidence are complete")
}

func checkOwnership(root string, st *domain.State, opts Options) Check {
	memberID := opts.Member
	if memberID == "" {
		memberID = opts.Env("HACKAFARM_MEMBER")
	}
	if st.Config.Mode != "team" || memberID == "" {
		return skip("ownership", "Team ownership guard", "Not in team mode or no member selected")
	}
	var member *domain.Member
	for i := range st.Config.Members {
		if st.Config.Members[i].ID == memberID {
			member = &st.Config.Members[i]
			break
		}
	}
	if member == nil {
		return warn("ownership", "Team ownership guard", "Unknown member id", "Use a member id present in config.members", memberID)
	}
	files := opts.ModifiedFiles
	if len(files) == 0 {
		out, err := exec.Command("git", "-C", root, "status", "--porcelain").Output()
		if err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				if len(line) > 3 {
					files = append(files, strings.TrimSpace(line[3:]))
				}
			}
		}
	}
	var outside []string
	for _, f := range files {
		f = strings.TrimSpace(f)
		if idx := strings.LastIndex(f, " -> "); idx >= 0 {
			f = f[idx+4:]
		}
		f = strings.ReplaceAll(f, "\\", "/")
		if f == "" || strings.HasPrefix(f, ".hackafarm/") {
			continue
		}
		owned := false
		for _, p := range member.OwnedPaths {
			p = strings.ReplaceAll(strings.TrimSuffix(p, "/"), "\\", "/")
			if p == "." || f == p || strings.HasPrefix(f, p+"/") {
				owned = true
				break
			}
		}
		if !owned {
			outside = append(outside, f)
		}
	}
	if len(outside) > 0 {
		return warn("ownership", "Team ownership guard", "Modified files outside member owned_paths", "Coordinate ownership or update config.members[].owned_paths intentionally", outside...)
	}
	return pass("ownership", "Team ownership guard", "Modified files are inside member ownership")
}

func checkGit(root string, opts Options) Check {
	if _, err := os.Stat(filepath.Join(root, ".git")); err != nil {
		if _, err2 := exec.Command("git", "-C", root, "rev-parse", "--is-inside-work-tree").Output(); err2 != nil {
			return warn("git", "Git repository", "Project is not inside a git repository", "Initialize git so hackathon state and evidence are versioned")
		}
	}
	var details []string
	if _, err := os.Stat(filepath.Join(root, "README.md")); err != nil {
		details = append(details, "README.md missing")
	}
	if len(opts.ModifiedFiles) > 0 {
		details = append(details, "uncommitted changes present")
	} else {
		out, err := exec.Command("git", "-C", root, "status", "--porcelain").Output()
		if err == nil && strings.TrimSpace(string(out)) != "" {
			details = append(details, "uncommitted changes present")
		}
	}
	if len(details) > 0 {
		return warn("git", "Git repository", "Git hygiene warnings", "Add README.md and commit checkpoints frequently", details...)
	}
	return pass("git", "Git repository", "Git repository hygiene looks good")
}
