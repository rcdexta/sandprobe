package fix

import "sandprobe/internal/fixtable"

// The action table lives in internal/fixtable, so the report's page reads it too (WHR-3).
type (
	Entry   = fixtable.Entry
	Snippet = fixtable.Snippet
)

// Table is FIX-3's one table, in tie-break order (FIX-6).
var Table = fixtable.Table

// entry finds a table row by its ID.
func entry(id string) (Entry, bool) { return fixtable.Get(id) }
