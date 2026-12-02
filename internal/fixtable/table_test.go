package fixtable

import (
	"slices"
	"strings"
	"testing"
)

// WHR-1: every action says where its change goes, naming no provider, flag of Sandprobe's or terms, and every snippet
// has the layers WHR-1 lists, in order. WHR-4: the Kubernetes snippets claim only what the kind rounds cleared.
func TestWhereAndLayers(t *testing.T) {
	want := map[string]map[string][]string{
		"run-as-user":       {"docker": {Runtime}, "modal": {Image, Runtime}, "kubernetes": {Runtime}},
		"no-new-privileges": {"docker": {Runtime}, "kubernetes": {Runtime}},
		"block-network":     {"docker": {Runtime}, "modal": {Runtime}},
		"protect-home":      {"docker": {Runtime}, "modal": {Image, Runtime}, "kubernetes": {Runtime}},
		"clean-env":         {"docker": {Image, Runtime}, "modal": {Runtime}},
		"isolate-processes": {"docker": {Runtime}},
	}
	banned := []string{"modal", "docker", "kubernetes", "sprites", "e2b", "daytona", "vercel", "cloudflare", "boat",
		"baseten", "nitro", "exe.dev", "terms", "-provider", "-platform", "caused", "because"}
	for _, e := range Table {
		if e.Where == "" || !strings.HasSuffix(e.Where, ".") {
			t.Errorf("%s: no where sentence", e.ID)
		}
		for _, b := range banned {
			if strings.Contains(strings.ToLower(e.Where), b) {
				t.Errorf("%s: its where names %q", e.ID, b)
			}
		}
		if len(e.Proven) != len(want[e.ID]) {
			t.Errorf("%s: snippets for %d platforms, WHR-1 tags %d", e.ID, len(e.Proven), len(want[e.ID]))
		}
		for platform, s := range e.Proven {
			if PlatformName(platform) == "" {
				t.Errorf("%s: a snippet for %s, which no rerun proved", e.ID, platform)
			}
			if !slices.Equal(s.Layer, want[e.ID][platform]) {
				t.Errorf("%s on %s: layer %v, want %v", e.ID, platform, s.Layer, want[e.ID][platform])
			}
		}
	}
	kube := map[string][]string{"run-as-user": {"AMP-2", "PER-2"}, "no-new-privileges": {"AMP-3"},
		"protect-home": {"PER-1", "PER-2", "PER-3", "PER-4"}}
	for _, e := range Table {
		s, ok := e.Proven["kubernetes"]
		if ok != (kube[e.ID] != nil) || ok && !slices.Equal(s.Proves, kube[e.ID]) {
			t.Errorf("%s: Kubernetes snippet %v, want WHR-4's %v", e.ID, s.Proves, kube[e.ID])
		}
		if ok && !strings.Contains(s.Proof, "WHR-4") {
			t.Errorf("%s: the Kubernetes proof doesn't cite WHR-4", e.ID)
		}
	}
}

func TestLayerSentenceAndForCheck(t *testing.T) {
	for _, tc := range []struct {
		in   []string
		want string
	}{{[]string{Runtime}, "How the box starts."}, {[]string{Image, Runtime}, "The image and how the box starts."}, {nil, ""}} {
		if got := LayerSentence(tc.in); got != tc.want {
			t.Errorf("LayerSentence(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if e, ok := ForCheck("PER-1"); !ok || e.ID != "protect-home" {
		t.Errorf("PER-1: %q, %v", e.ID, ok)
	}
	if _, ok := ForCheck("PER-1<script>"); ok {
		t.Error("an unknown check found an action")
	}
}
