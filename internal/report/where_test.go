package report_test

import (
	"html"
	"regexp"
	"strings"
	"testing"

	"sandprobe/internal/analysis"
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
