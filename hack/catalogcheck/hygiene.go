package main

import (
	"bufio"
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type contentRule struct {
	code string
	desc string
	re   *regexp.Regexp
}

// Kept in line with faber internal/catalog forbidden content rules.
var contentRules = []contentRule{
	{"HARDCODED_SECRET", "GitHub token", regexp.MustCompile(`\b(ghp_[A-Za-z0-9]{20,}|gho_[A-Za-z0-9]{20,}|ghu_[A-Za-z0-9]{20,}|ghs_[A-Za-z0-9]{20,}|ghr_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,})\b`)},
	{"HARDCODED_SECRET", "GitLab token", regexp.MustCompile(`\bglpat-[A-Za-z0-9_-]{16,}\b`)},
	{"HARDCODED_SECRET", "AWS access key ID", regexp.MustCompile(`\b(AKIA|ASIA)[0-9A-Z]{16}\b`)},
	{"HARDCODED_SECRET", "API secret key", regexp.MustCompile(`\b(sk-ant-[A-Za-z0-9_-]{12,}|sk-[A-Za-z0-9]{20,}|xox[baprs]-[A-Za-z0-9-]{10,})\b`)},
	{"HARDCODED_SECRET", "PEM private key", regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`)},
	{"HARDCODED_SECRET", "Bearer token", regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._~+/-]{20,}=*`)},
	{"HARDCODED_SECRET", "credentials in URL", regexp.MustCompile(`https?://[^/\s:@"'` + "`" + `]+:[^/\s@"'` + "`" + `]+@`)},
	{"PERSONAL_DOMAIN", "personal email address", regexp.MustCompile(`(?i)\b[A-Za-z0-9._%+-]+@(gmail\.com|icloud\.com|proton\.me|protonmail\.com|outlook\.com|hotmail\.com)\b`)},
}

// githubOwnerRe finds GitHub owners referenced anywhere in authored files.
var githubOwnerRe = regexp.MustCompile(`(?i)github\.com[/:]([A-Za-z0-9-]+)`)

// allowedGitHubOwners are the organisations packs may reference. Anything else is
// treated as a private or personal repository and rejected.
var allowedGitHubOwners = map[string]bool{
	"faberops":         true,
	"example-org":      true,
	"google":           true,
	"fluxcd":           true,
	"argoproj":         true,
	"cilium":           true,
	"aquasecurity":     true,
	"cert-manager":     true,
	"external-secrets": true,
	"kubernetes":       true,
	"kubernetes-sigs":  true,
	"prometheus":       true,
	"grafana":          true,
	"victoriametrics":  true,
	"opentofu":         true,
	"hashicorp":        true,
	"kyverno":          true,
	"sigstore":         true,
	"actions":          true,
}

// forbiddenRunes break the FaberOps prose rules in every authored file.
var forbiddenRunes = map[rune]string{
	'\u2014': "em dash",
	'\u2013': "en dash",
	'\u2026': "ellipsis character",
}

var inlineCodeRe = regexp.MustCompile("`[^`]*`")

// hygieneSkip lists generated or third-party paths that are not authored prose.
func hygieneSkip(rel string) bool {
	switch {
	case rel == ".git" || strings.HasPrefix(rel, ".git/"):
		return true
	case rel == "_faber" || strings.HasPrefix(rel, "_faber/"):
		return true
	case strings.HasPrefix(rel, "schemas/"):
		return true
	case rel == "LICENSE" || rel == "index.json" || strings.HasSuffix(rel, "go.sum"):
		return true
	}
	return false
}

func checkHygiene(root string, rep *Report) {
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if hygieneSkip(rel) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		raw, readErr := os.ReadFile(p) // #nosec G304 -- walking the catalog root
		if readErr != nil || bytes.IndexByte(raw, 0) >= 0 {
			return nil
		}
		checkFileContent(rep, rel, string(raw))
		return nil
	})
}

func checkFileContent(rep *Report, rel, text string) {
	for _, rule := range contentRules {
		if rule.re.MatchString(text) {
			rep.add(rule.code, rel, "content matches %s", rule.desc)
		}
	}
	// Go module paths under hack/ name third-party dependencies, not pack sources.
	for _, m := range githubOwnerRe.FindAllStringSubmatch(text, -1) {
		if strings.HasPrefix(rel, "hack/") {
			break
		}
		if owner := strings.ToLower(m[1]); !allowedGitHubOwners[owner] {
			rep.add("PERSONAL_DOMAIN", rel, "references github.com/%s, only public upstream or faberops repositories are allowed", m[1])
		}
	}
	for r, name := range forbiddenRunes {
		if strings.ContainsRune(text, r) {
			rep.add("PROSE_PUNCTUATION", rel, "contains an %s, use plain punctuation", name)
		}
	}
	if !strings.HasSuffix(rel, ".md") {
		return
	}
	inFence := false
	sc := bufio.NewScanner(strings.NewReader(text))
	line := 0
	for sc.Scan() {
		line++
		l := sc.Text()
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		prose := inlineCodeRe.ReplaceAllString(l, "")
		if strings.Contains(prose, ";") || strings.Contains(prose, "...") {
			rep.add("PROSE_PUNCTUATION", rel, "line %d uses a semicolon or ellipsis outside code", line)
		}
	}
}

// checkProse applies the prose rules to a single human-readable field.
func checkProse(rep *Report, path, field, text string) {
	if strings.Contains(text, ";") || strings.Contains(text, "...") || strings.ContainsAny(text, "\u2014\u2013\u2026") {
		rep.add("PROSE_PUNCTUATION", path, "%s uses a semicolon, ellipsis or dash, keep prose plain", field)
	}
}
