package report

import (
	"slices"

	"sandprobe/internal/fixtable"
)

// DockerNote is WHR-5's one fixed sentence on every rendering of a valid run docker report: what run docker grades. The
// report doesn't keep the person's docker options (FIX-7), so it never says which ones a run had.
const DockerNote = "run docker grades the image as this run started it: with the docker run options given, or " +
	"Docker's defaults where none were given (the image's own user, often root; default capabilities; a writable root " +
	"filesystem; an open network). Where you deploy it with other settings, some of these findings may not apply " +
	"there: each fix says whether it belongs in the image or in how the box starts."

// whereFor is WHR-3 for one failing check: the action that addresses it, where its change goes, and the platform's
// proven lines when the report's run provider is a snippet key and its snippet proved this check. It reads only the
// check's catalog ID, the provider's match against fixtable's keys and fixtable's fixed text, never a report string
// (SCR-3, FIX-8). It says where a change can be made, never why the check was red (WHR-2).
func whereFor(id, provider string) (action, where string, apply []string, on string) {
	e, ok := fixtable.ForCheck(id)
	if !ok {
		return "", "", nil, ""
	}
	if s, ok := e.Proven[provider]; ok && fixtable.PlatformName(provider) != "" && slices.Contains(s.Proves, id) {
		return e.Title, fixtable.LayerSentence(s.Layer), s.Apply, fixtable.PlatformName(provider)
	}
	return e.Title, e.Where, nil, ""
}
