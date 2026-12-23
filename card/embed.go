// Package card carries the shipped voice card, compiled into the binary.
//
// The gate is installed with `go install`, which copies no data files, so a
// card read from disk at a path guessed from $HOME only ever worked on the
// machine that wrote it. Embedding removes the runtime file dependency
// entirely: a clone anywhere, or `go install github.com/justinstimatze/cope/
// cmd/cope-gate@latest` with no clone at all, gets a working gate.
//
// The .effigy source is what is embedded. It is translated at startup by the
// same reader that loads any other card (internal/effigy, over effigy's own
// Go notation package), so there is no generated file to fall out of step
// with it and no build step to forget.
package card

import (
	_ "embed"

	"github.com/justinstimatze/cope/internal/effigy"
)

// Source is the shipped card in effigy notation.
//
//go:embed claude_compact.effigy
var Source []byte

// SourcePath is the card's path in this repo, recorded as its origin.
const SourcePath = "card/claude_compact.effigy"

// RulesJSON is the compiled card. Callers pass it to scan.ParseCard.
var RulesJSON = mustJSON()

func mustJSON() []byte {
	b, err := effigy.ToJSON(Source, SourcePath)
	if err != nil {
		// The card is compiled in and covered by tests, so this is a build
		// that should never have shipped, not a runtime condition.
		panic("card: " + err.Error())
	}
	return b
}
