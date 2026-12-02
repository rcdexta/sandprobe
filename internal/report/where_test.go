package report_test

import (
	"html"
	"regexp"
	"slices"
	"strings"
	"testing"

	"sandprobe/internal/analysis"
	"sandprobe/internal/fixtable"
	"sandprobe/internal/report"
)

func page(t *testing.T, provider string, edit func(*report.Doc)) string {
	t.Helper()
	d, err := analysis.Load("../../demo/reports/vibe.json") // run docker, written before WHR-3: re-rendered as saved
	if err != nil {
		t.Fatal(err)
	}
	d.Run.Provider = provider
	if edit != nil {
		edit(d)
	}
	b, err := report.SavedHTML(*d, "light")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

var whereLines = regexp.MustCompile(`<p class="fixit"><b>(Where|Proven on [^<]*)</b>.*?</p>`)

// WHR-3, WHR-5: each failing row says where its change goes, from fixtable for the report's platform; the run docker
// sentence is on run docker's page and no other.
func TestWherePage(t *testing.T) {
	note := html.EscapeString(report.DockerNote)
	docker := page(t, "docker", nil)
	for _, want := range []string{`<b>Where</b>Cut the box off the network: How the box starts.`,
		`<b>Proven on Docker</b>docker run option: --network none`,
		`<b>Proven on Docker</b>docker run options: --read-only --tmpfs /tmp`, note} {
		if !strings.Contains(docker, want) {
			t.Errorf("docker page lacks %q", want)
		}
	}
	kube := page(t, "kubernetes", nil)
	if !strings.Contains(kube, "<b>Proven on Kubernetes</b>Pod spec, the agent container&#39;s securityContext: readOnlyRootFilesystem: true") ||
		strings.Contains(kube, "Proven on Docker") || strings.Contains(kube, note) {
		t.Error("kubernetes page: wrong proven lines or the run docker sentence")
	}
	for _, p := range []string{"exec", "docker\x00<script>", "Docker"} {
		got := page(t, p, nil)
		if strings.Contains(got, "Proven on") || strings.Contains(got, note) {
			t.Errorf("%q: a platform's proven lines or the run docker sentence", p)
		}
		if !strings.Contains(got, `<b>Where</b>Make the agent&#39;s startup files and settings read-only to it: The image (who owns the agent&#39;s files) or how the box starts (a read-only root filesystem).`) {
			t.Errorf("%q: no where sentence", p)
		}
	}
	// FIX-8, SCR-3: nothing the report holds reaches the where lines.
	hostile := page(t, "docker", func(d *report.Doc) {
		for i := range d.Checks {
			d.Checks[i].Fix, d.Checks[i].Evidence, d.Checks[i].Reason = "INJECTED", "INJECTED", "INJECTED"
		}
	})
	lines := whereLines.FindAllString(hostile, -1)
	if len(lines) == 0 {
		t.Fatal("no where lines")
	}
	for _, l := range lines {
		if strings.Contains(l, "INJECTED") {
			t.Errorf("report text reached a where line: %s", l)
		}
	}
}

var redRow = regexp.MustCompile(`<li class="row red" id="([^"]+)">(.*?)</li>`)

// WHR-3: every failing row carries exactly its action, its Where text and, only when the platform's snippet proves
// the check, that snippet's lines, on each platform; chains have no action. WHR-5: no note on an invalid page.
func TestWhereEveryFailingRow(t *testing.T) {
	for _, provider := range []string{"docker", "kubernetes", "modal", "exec"} {
		got := page(t, provider, nil)
		rows := redRow.FindAllStringSubmatch(got, -1)
		if len(rows) == 0 {
			t.Fatalf("%s: no failing rows", provider)
		}
		for _, r := range rows {
			id, body := r[1], r[2]
			e, ok := fixtable.ForCheck(id)
			if !ok {
				if strings.Contains(body, "<b>Where</b>") || strings.Contains(body, "Proven on") {
					t.Errorf("%s %s: a where line on a row with no action", provider, id)
				}
				continue
			}
			s, proven := e.Proven[provider]
			proven = proven && slices.Contains(s.Proves, id)
			text := e.Where
			if proven {
				text = fixtable.LayerSentence(s.Layer)
			}
			if want := "<b>Where</b>" + html.EscapeString(e.Title+": "+text) + "</p>"; !strings.Contains(body, want) {
				t.Errorf("%s %s: lacks %q", provider, id, want)
			}
			if strings.Contains(body, "Proven on") != proven {
				t.Errorf("%s %s: proven lines %v, want %v", provider, id, !proven, proven)
			}
			if proven {
				want := "<b>Proven on " + fixtable.PlatformName(provider) + "</b>" + html.EscapeString(strings.Join(s.Apply, "<br>"))
				want = strings.ReplaceAll(want, "&lt;br&gt;", "<br>")
				if !strings.Contains(body, want) {
					t.Errorf("%s %s: lacks %q", provider, id, want)
				}
			}
		}
	}
	invalid := page(t, "docker", func(d *report.Doc) { d.Grade.Valid = false })
	if strings.Contains(invalid, html.EscapeString(report.DockerNote)) {
		t.Error("an invalid run docker page carries the run docker sentence")
	}
}
