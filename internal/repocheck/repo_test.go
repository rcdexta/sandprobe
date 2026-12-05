package repocheck

import (
	"bytes"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const root = "../.."

// files lists what git tracks or would add (untracked, not ignored), relative to the repository root.
func files(t *testing.T) []string {
	t.Helper()
	out, err := exec.Command("git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output()
	if err != nil {
		t.Skip("not a git checkout:", err)
	}
	return strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
}

// testsSection is SPEC.md's "## Tests" section, up to the next "## " heading.
func testsSection(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, "SPEC.md"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	i := strings.Index(s, "\n## Tests\n")
	if i < 0 {
		t.Fatal(`SPEC.md has no "## Tests" section`)
	}
	s = s[i+1:]
	if j := strings.Index(s[3:], "\n## "); j >= 0 {
		s = s[:j+3]
	}
	return s
}

var (
	citedFile = regexp.MustCompile("`([A-Za-z0-9_./-]+\\.(?:go|py|sh|yml|yaml|json|golden))`")
	citedTest = regexp.MustCompile("\\b((?:Test|Fuzz)[A-Z][A-Za-z0-9_]*|test_[a-z0-9_]+)\\b")
	defined   = regexp.MustCompile(`(?m)^(?:func ((?:Test|Fuzz)[A-Za-z0-9_]+)\(|\s*def (test_[a-z0-9_]+)\()`)
)

// Every file and test function SPEC.md's Tests table names exists, so the table can't silently outlive a test (rule 2).
// A bare file name may sit anywhere in the tree.
func TestSpecTestsTableNamesExist(t *testing.T) {
	section, all := testsSection(t), files(t)
	paths, bases, funcs := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, f := range all {
		paths[f], bases[path.Base(f)] = true, true
		if strings.HasSuffix(f, "_test.go") || strings.HasSuffix(f, ".py") {
			b, err := os.ReadFile(filepath.Join(root, f))
			if err != nil {
				continue // listed but deleted in the working tree
			}
			for _, m := range defined.FindAllSubmatch(b, -1) {
				funcs[string(m[1])+string(m[2])] = true
			}
		}
	}
	for _, m := range citedFile.FindAllStringSubmatch(section, -1) {
		if f := m[1]; !paths[f] && !(path.Base(f) == f && bases[f]) {
			t.Errorf("SPEC.md Tests cites %s, which doesn't exist", f)
		}
	}
	seen := map[string]bool{}
	for _, m := range citedTest.FindAllStringSubmatch(section, -1) {
		if n := m[1]; !funcs[n] && !bases[n+".py"] && !seen[n] { // test_x.py is a module, not a function
			seen[n] = true
			t.Errorf("SPEC.md Tests cites %s, but no test defines it", n)
		}
	}
}

var reportSchema = []byte(`"schema": "sandprobe/`)

// CONTRIBUTING.md's hard rules: no operator state, kubeconfig, credential file, private key or real-account report is committed.
// Saved reports live only in demo/reports, test/reports and testdata, which are runs of local Docker boxes.
func TestNoOperatorDataCommitted(t *testing.T) {
	for _, f := range files(t) {
		base := path.Base(f)
		switch {
		case strings.HasSuffix(f, ".state"), strings.Contains(f, ".config/sandprobe/"):
			t.Errorf("%s: ~/.config/sandprobe state is never committed", f)
		case strings.Contains(strings.ToLower(base), "kubeconfig"), base == ".modal.toml", base == "credentials":
			t.Errorf("%s: credentials and kubeconfigs are never committed", f)
		}
		b, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			continue
		}
		if bytes.Contains(b, []byte("PRIVATE KEY-----")) && bytes.Contains(b, []byte("-----BEGIN ")) && !strings.HasSuffix(f, ".go") {
			t.Errorf("%s: holds a private key", f)
		}
		if strings.HasSuffix(f, ".json") && bytes.Contains(b, reportSchema) && !strings.HasPrefix(f, "demo/reports/") &&
			!strings.HasPrefix(f, "test/reports/") && !strings.Contains(f, "/testdata/") {
			t.Errorf("%s: a report outside demo/reports, test/reports and testdata", f)
		}
	}
}

var (
	agentsRule = regexp.MustCompile(`(?m)^\*\*(\d+)\. `)
	ruleCited  = regexp.MustCompile(`AGENTS(?:\.md)?,? rule (\d+)`)
)

// Code, tests and SPEC.md cite AGENTS.md's hard rules by number (each rule starts "**N. "), so a rule can't be
// renumbered or dropped while anything still cites it.
func TestAgentsRuleCitationsExist(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	rules := map[string]bool{}
	for _, m := range agentsRule.FindAllStringSubmatch(string(b), -1) {
		rules[m[1]] = true
	}
	for _, f := range files(t) {
		if f == "AGENTS.md" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			continue
		}
		for _, m := range ruleCited.FindAllStringSubmatch(string(b), -1) {
			if !rules[m[1]] {
				t.Errorf("%s cites AGENTS rule %s, which AGENTS.md doesn't have", f, m[1])
			}
		}
	}
}
