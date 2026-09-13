package scan

import "testing"

// fires reports whether any violation carries the id.
func fires(v []Violation, id string) bool {
	for _, x := range v {
		if x.RuleID == id {
			return true
		}
	}
	return false
}

func TestEchoedHeading(t *testing.T) {
	echo := "## Cache invalidation\n\n" +
		"Cache invalidation is the part nobody measured, and the current path reruns it on every write."
	if !fires(EchoedHeading(echo), "echoed_heading") {
		t.Error("did not fire on a first sentence repeating the whole heading")
	}

	// The heading names the topic and the sentence says something about it.
	fresh := "## Cache invalidation\n\n" +
		"Every write reruns the whole map, which is the cost that never showed up in the profile."
	if fires(EchoedHeading(fresh), "echoed_heading") {
		t.Error("fired on a sentence that adds to its heading")
	}

	// One content word is not an echo: a heading of one topic word and a
	// sentence using it is ordinary prose, and flagging it would flag most
	// documents. The rule needs two.
	thin := "## Caching\n\nCaching is the part nobody measured on this path."
	if fires(EchoedHeading(thin), "echoed_heading") {
		t.Error("fired on a one-word heading")
	}
}

func TestRepeatedOpening(t *testing.T) {
	three := "The gate reads the transcript once per turn. The gate writes nothing when the " +
		"reply comes back clean. The gate never edits what has already been sent."
	if !fires(RepeatedOpening(three), "repeated_opening") {
		t.Error("did not fire on three sentences opening the same way")
	}

	// Two is a rhythm. A rule that fires here would fire on deliberate
	// anaphora, which the source page itself says to leave alone.
	two := "The gate reads the transcript once per turn. The gate writes nothing when the " +
		"reply comes back clean. Nothing else touches the file after that."
	if fires(RepeatedOpening(two), "repeated_opening") {
		t.Error("fired on two")
	}
}

// "a" and "an" are the same determiner by sound alone, so three consecutive
// "Not a/an X" openers must key together even though the literal second word
// differs. cope-gate --check reported this exact paragraph clean before the
// fold: "not an" ×2 and "not a" ×1 never reached the count of three.
func TestRepeatedOpeningFoldsAAndAn(t *testing.T) {
	openers := "Not an org-chart platform for teams that already have one. " +
		"Not an extension of ettle into places it was never meant to reach. " +
		"Not a Linear replacement, a reputation marketplace, or a cross-organization trust protocol."
	if !fires(RepeatedOpening(openers), "repeated_opening") {
		t.Error("did not fold a/an: three genuine repeats of \"Not a/an X\" went unflagged")
	}

	// "the" is a real semantic choice against "a"/"an", not a spelling
	// variant, so it must stay out of the fold: two "not a/an" plus one
	// "not the" is still short of three of a kind.
	mixed := "Not the org-chart platform this team already runs. " +
		"Not a Linear replacement for anything in that stack. " +
		"Not an extension of ettle into adjacent territory."
	if fires(RepeatedOpening(mixed), "repeated_opening") {
		t.Error("folded \"the\" together with a/an: two a/an and one the should not reach three")
	}
}

func TestFragmentRun(t *testing.T) {
	run := "The profile came back this morning and it points somewhere unexpected. " +
		"Lock contention. Not algorithmic cost. The same shape twice."
	if !fires(FragmentRun(run), "fragment_run") {
		t.Error("did not fire on three consecutive fragments")
	}

	// Two fragments and a sentence between them is this repo's own register.
	// A rule firing here would fire on the card that ships with it.
	paced := "The profile came back this morning and it points somewhere unexpected. " +
		"Lock contention. The remedy is a per-shard mutex, roughly a day of work. Not algorithmic cost."
	if fires(FragmentRun(paced), "fragment_run") {
		t.Error("fired on fragments a real sentence separates")
	}
}

// Redact leaves a run of spaces where a code span was, so a sentence opening on
// one has no prose opening. Reading across the hole produced a key whose two
// words are not adjacent in the reply, and a quoted match full of blanks.
func TestRepeatedOpeningIgnoresCodeLedSentences(t *testing.T) {
	code := "`cope-gate --refresher` runs on every prompt and injects nothing most of the time. " +
		"`cope-gate --pretool` runs on a Linear write and scores the body it carries. " +
		"`cope-gate --check` runs on a file and prints what fired."
	if v := RepeatedOpening(code); len(v) != 0 {
		t.Errorf("keyed three sentences across their redacted openings: %+v", v)
	}

	// The same three with the code spans written as prose still fire, so the
	// skip is about the hole and not about the sentences.
	prose := "The refresher runs on every prompt and injects nothing most of the time. " +
		"The refresher runs on a Linear write and scores the body it carries. " +
		"The refresher runs on a file and prints what fired."
	if !fires(RepeatedOpening(prose), "repeated_opening") {
		t.Error("the same three openings written without code spans did not fire")
	}
}

// The three run in every lane. They are about a reader who is reading, not one
// who is about to answer, so the loop and external lanes keep all of them —
// which is the first thing either lane has gained rather than lost.
func TestTellsSurviveEveryLane(t *testing.T) {
	text := "The profile came back this morning and it points somewhere unexpected. " +
		"Lock contention. Not algorithmic cost. The same shape twice."
	for _, lane := range []string{LaneInteractive, LaneLoop, LaneExternal} {
		if !fires((&Card{}).CheckLane(text, 0.35, lane), "fragment_run") {
			t.Errorf("lane %s dropped fragment_run", lane)
		}
	}
}

// The request that started this rule: a complete clause with nothing left to
// add, closed by a quantifier tag that only restates it.
func TestTrailingHedge(t *testing.T) {
	// A shape rule only ever sees a paragraph of twelve words or more —
	// paragraphs() drops anything shorter, the same floor every other rule in
	// this file runs under.
	closed := "Reading the config on startup was the open question from the last review. " +
		"Tier content lives in two places, both optional."
	if !fires(TrailingHedge(closed), "trailing_hedge") {
		t.Error("did not fire on a closed clause with a restating tag")
	}
}

// A bare count before the tag previews an enumeration, which is the
// compression this card asks for, not a hedge. Corpus measurement (see
// MEASUREMENTS.md, 2026-09-12) found this the dominant use of the shape by a
// wide margin, and a rule catching it would flag most technical writing.
func TestTrailingHedgeLeavesListPreviewsAlone(t *testing.T) {
	preview := "Two bugs, both instructive: the lock was never released, and the retry masked it."
	if fires(TrailingHedge(preview), "trailing_hedge") {
		t.Error("fired on a count previewing what follows")
	}
}

// A tag with its own finite verb is a second coordinate clause, not a
// predicate parasitic on the first — a different, unremarkable construction.
func TestTrailingHedgeLeavesCoordinateClausesAlone(t *testing.T) {
	coordinate := "The two items on the review agenda were the replay warning and the skill install. " +
		"Both reports are user-visible, neither is breaking."
	if fires(TrailingHedge(coordinate), "trailing_hedge") {
		t.Error("fired on two independent clauses joined by a comma")
	}
}

// A fragment sitting right before the tag must not borrow a finite verb from
// a clause an em dash away — the earlier probe credited exactly this case
// wrongly before clauseBoundaryBefore also broke on dashes and semicolons.
func TestTrailingHedgeReadsTheNearestClauseBoundary(t *testing.T) {
	fragment := "The two runners were flagged during the memory audit last week. " +
		"So the two runners aren't the memory problem — 280MB combined, both justified."
	if fires(TrailingHedge(fragment), "trailing_hedge") {
		t.Error("fired on a fragment head that borrowed a verb from across an em dash")
	}
}

func TestValidLane(t *testing.T) {
	for _, ok := range []string{"", LaneInteractive, LaneLoop, LaneExternal} {
		if err := ValidLane(ok); err != nil {
			t.Errorf("%q rejected: %v", ok, err)
		}
	}
	if ValidLane("extenal") == nil {
		t.Error("a misspelled lane was accepted, which is how a caller scores a lane it did not ask for")
	}
}
