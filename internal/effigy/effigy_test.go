package effigy

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/justinstimatze/cope/internal/scan"
)

// Every card in the repo, the shipped one and the demos, must translate into
// a card the gate accepts. The fixture that would have caught a bug is the
// card somebody actually wrote.
func TestEveryCardInTheRepoTranslates(t *testing.T) {
	root := repoRoot(t)
	cards, _ := filepath.Glob(filepath.Join(root, "card", "*.effigy"))
	demo, _ := filepath.Glob(filepath.Join(root, "card", "demo", "*.effigy"))
	cards = append(cards, demo...)
	if len(cards) < 2 {
		t.Fatalf("found %d cards, expected the shipped card and its demos", len(cards))
	}
	for _, p := range cards {
		src, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		js, err := ToJSON(src, p)
		if err != nil {
			t.Errorf("%s: %v", p, err)
			continue
		}
		if _, _, err := scan.ParseCard(js); err != nil {
			t.Errorf("%s: the gate rejects it: %v", p, err)
		}
	}
}

func TestQuotesComeOffTheExamplesAndNotTheReasoning(t *testing.T) {
	c := mustParse(t, `@id q
WRONG[
  WRONG: "the wrong one"
  RIGHT: "the right one"
  WHY: because "quoted" reasoning has to survive
]`)
	if len(c.Wrong) != 1 {
		t.Fatalf("got %d pairs, want 1", len(c.Wrong))
	}
	w := c.Wrong[0]
	if w.Wrong != "the wrong one" || w.Right != "the right one" {
		t.Errorf("examples kept their quotes: %+v", w)
	}
	if w.Why != `because "quoted" reasoning has to survive` {
		t.Errorf("why was altered: %q", w.Why)
	}
}

func TestAlwaysOnGateBecomesTheEmptyCondition(t *testing.T) {
	c := mustParse(t, `@id g
NEVER[
  @when *
  Never one.
  ---
  @when fact:rule_flip
  Never two.
  ---
  Never three.
]`)
	want := []string{"", "fact:rule_flip", ""}
	if len(c.Never) != len(want) {
		t.Fatalf("got %d rules, want %d", len(c.Never), len(want))
	}
	for i, w := range want {
		if c.Never[i].When != w {
			t.Errorf("rule %d gate %q, want %q", i, c.Never[i].When, w)
		}
	}
}

// A pattern is the one place a card carries brackets that are not block
// delimiters, so the depth count is what keeps a character class from ending
// the block early.
func TestACharacterClassDoesNotCloseTheBlock(t *testing.T) {
	c := mustParse(t, `@id p
POSTPROC[
  action: warn
  pattern: \b(not)\s+[^.,;]{2,40},?\s+(it's)\b
  why: the flip
  id: flip
]
TRAITS[
  after-the-pattern
]`)
	if len(c.Rules) != 1 {
		t.Fatalf("got %d rules, want 1", len(c.Rules))
	}
	if got, want := c.Rules[0].Pattern, `\b(not)\s+[^.,;]{2,40},?\s+(it's)\b`; got != want {
		t.Errorf("pattern truncated:\n got %q\nwant %q", got, want)
	}
	if len(c.Traits) != 1 || c.Traits[0] != "after-the-pattern" {
		t.Errorf("the block after POSTPROC was not reached: %v", c.Traits)
	}
}

func TestAnExchangeKeepsItsLineBreakAndABareLineGetsSpeakerMarked(t *testing.T) {
	c := mustParse(t, `@id m
MES[
{{user}}: did it pass
{{char}}: it did
---
speaking with nobody asking
]`)
	want := []string{"{{user}}: did it pass\n{{char}}: it did", "{{char}}: speaking with nobody asking"}
	if !reflect.DeepEqual(c.Mes, want) {
		t.Errorf("got %q\nwant %q", c.Mes, want)
	}
}

func TestABlockCopeIgnoresDoesNotCostTheCard(t *testing.T) {
	c := mustParse(t, `@id u
GOALS{
  survive: keep going
}
SECRETS[
  something
]
@theme still read
TRAITS[
  reached
]`)
	if c.Theme != "still read" {
		t.Errorf("theme after an unknown block: %q", c.Theme)
	}
	if len(c.Traits) != 1 || c.Traits[0] != "reached" {
		t.Errorf("traits after an unknown block: %v", c.Traits)
	}
}

func TestAWrappedKernelJoinsIntoOneLine(t *testing.T) {
	c := mustParse(t, `@id k
VOICE{
  kernel: First part
    and the continuation.
  peak: The top.
}`)
	if got, want := c.Voice.Kernel, "First part and the continuation."; got != want {
		t.Errorf("kernel %q, want %q", got, want)
	}
	if c.Voice.Peak != "The top." {
		t.Errorf("peak %q", c.Voice.Peak)
	}
}

func TestAnUnterminatedBlockIsAnError(t *testing.T) {
	if _, err := ToJSON([]byte("@id x\nTRAITS[\n  never closed\n"), "x.effigy"); err == nil {
		t.Fatal("parsed a card whose block never closes")
	}
}

func mustParse(t *testing.T, src string) *card {
	t.Helper()
	c, err := parse([]byte(src), "test.effigy")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return c
}

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(wd, "..", "..")
	abs, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

// TestGateHeadersAccumulate covers the one header key cope reads that effigy's
// own notation does not define. Repeated keys append rather than overwrite,
// because a card names one exemption per line.
func TestGateHeadersAccumulate(t *testing.T) {
	c := mustParse(t, `@id g
@gate dangling_end off — first
@gate clause_symmetry off — second
@theme still read
`)
	if len(c.Gate) != 2 {
		t.Fatalf("Gate = %v, want two lines", c.Gate)
	}
	if c.Gate[0] != "dangling_end off — first" || c.Gate[1] != "clause_symmetry off — second" {
		t.Errorf("Gate = %#v", c.Gate)
	}
	if c.Theme != "still read" {
		t.Errorf("an unknown header ate a known one: theme = %q", c.Theme)
	}
}

// TestShapeHeadersAccumulate is TestGateHeadersAccumulate's sibling: the other
// header key cope reads that effigy's notation does not define.
func TestShapeHeadersAccumulate(t *testing.T) {
	c := mustParse(t, `@id s
@shape short_landing: last paragraph words <= 12 — lands short
@shape no_walls: every paragraph words <= 90 — no walls of text
`)
	if len(c.Shape) != 2 {
		t.Fatalf("Shape = %v, want two lines", c.Shape)
	}
	if c.Shape[0] != "short_landing: last paragraph words <= 12 — lands short" {
		t.Errorf("Shape[0] = %q", c.Shape[0])
	}
}
