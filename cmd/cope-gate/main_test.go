package main

import (
	"encoding/json"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/justinstimatze/cope/internal/scan"
	"github.com/justinstimatze/cope/internal/transcript"
)

// The gate must work from a clone at any path and from `go install` with no
// clone at all. The old default read card/rules.json from a directory guessed
// under $HOME, so anywhere but the author's machine it printed "no check run"
// every turn and checked nothing.
func TestLoadCardFallsBackToTheEmbeddedCard(t *testing.T) {
	c, warnings, err := loadCard("", "")
	if err != nil {
		t.Fatalf("the built-in card must always load: %v", err)
	}
	for _, w := range warnings {
		t.Errorf("the shipped card warns on load: %v", w)
	}
	if len(c.Rules) == 0 || len(c.Never) == 0 || len(c.Tests) == 0 {
		t.Errorf("built-in card is missing content: %d rules, %d never, %d tests",
			len(c.Rules), len(c.Never), len(c.Tests))
	}
	if c.Render() == "" {
		t.Error("built-in card renders nothing to inject")
	}

	if _, _, err := loadCard(filepath.Join(t.TempDir(), "absent.json"), ""); err == nil {
		t.Error("an explicitly named card that does not exist must be an error, not a silent fallback")
	}
}

// The violations log quotes the reply verbatim, so it belongs in per-machine
// state rather than in the repo checkout the old default wrote to.
func TestDefaultLogPathFollowsXDGState(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", dir)
	if got, want := defaultLogPath(), filepath.Join(dir, "cope", "violations.jsonl"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	t.Setenv("XDG_STATE_HOME", "")
	home := t.TempDir()
	t.Setenv("HOME", home)
	if got, want := defaultLogPath(), filepath.Join(home, ".local", "state", "cope", "violations.jsonl"); got != want {
		t.Errorf("with XDG_STATE_HOME unset: got %q, want %q", got, want)
	}
}

// report creates the state directory on demand and must not leave the log
// world-readable.
func TestReportWritesTheLogPrivately(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "nested", "violations.jsonl")
	report("cope:", "not x, it's y", []scan.Violation{{RuleID: "flip", Action: "warn", Matched: "not x, it's y"}}, "session-1", logPath)

	fi, err := os.Stat(logPath)
	if err != nil {
		t.Fatalf("log was not created: %v", err)
	}
	if perm := fi.Mode().Perm(); perm != 0o600 {
		t.Errorf("log mode is %04o, want 0600 — it holds verbatim excerpts of the reply", perm)
	}
}

// The catch-up rescores a whole turn and must report only what the Stop hook
// could not have seen, counting repeats rather than collapsing them.
func TestUnreportedReturnsOnlyWhatIsNew(t *testing.T) {
	bold := func(m string) scan.Violation {
		return scan.Violation{RuleID: "bold_label", Action: "warn", Matched: m}
	}
	prev := []scan.Violation{bold("**One.**"), bold("**One.**")}
	full := []scan.Violation{
		bold("**One.**"),
		bold("**One.**"),
		bold("**One.**"),
		{RuleID: "dangling_end", Action: "warn", Matched: "still unverified"},
	}

	got := unreported(prev, full)
	if len(got) != 2 {
		t.Fatalf("got %d new violations, want 2: %+v", len(got), got)
	}
	if got[0] != bold("**One.**") {
		t.Errorf("the third repeat should survive as new: %+v", got[0])
	}
	if got[1].RuleID != "dangling_end" {
		t.Errorf("the ending violation should survive: %+v", got[1])
	}
	if n := len(unreported(full, full)); n != 0 {
		t.Errorf("an unchanged turn reported %d violations again", n)
	}
	if n := len(unreported(nil, full)); n != len(full) {
		t.Errorf("with nothing reported before, all %d should be new, got %d", len(full), n)
	}
}

func TestSessionIDReRejectsPathAndShellShapes(t *testing.T) {
	for _, bad := range []string{"", "short", "../../../etc/passwd", "a b c d e f g h", "x;rm -rf ~"} {
		if sessionIDRe.MatchString(bad) {
			t.Errorf("accepted %q as a session id", bad)
		}
	}
	if !sessionIDRe.MatchString("c078bae6-05af-4b87-9544-52c78ce1271f") {
		t.Error("rejected a real session id shape")
	}
}

// A card is only switchable if a name resolves to a file, and only trustworthy
// if a name that resolves to nothing says so. Silently writing in the shipped
// voice while the config names another one is the failure that reads as the
// card not working.
func TestCardNameResolvesAndAMissTellsYou(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	dir := filepath.Join(cfg, "cope", "cards")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join("..", "..", "card", "demo", "lecturer.effigy"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lecturer.effigy"), src, 0o644); err != nil {
		t.Fatal(err)
	}

	c, _, err := loadCard("", "lecturer")
	if err != nil {
		t.Fatalf("installed card did not load: %v", err)
	}
	if c.CardID != "lecturer" {
		t.Errorf("loaded %q, want the lecturer card", c.CardID)
	}

	if _, _, err := loadCard("", "nosuchvoice"); err == nil {
		t.Error("a named card that is not installed must be an error, not the built-in card")
	}
}

// The env var is how a session picks a voice without editing a hook, and the
// flag has to beat it or a shell export would pin every run on the machine.
func TestCopeCardEnvIsReadAndTheFlagWins(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	dir := filepath.Join(cfg, "cope", "cards")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"lecturer", "caveman"} {
		src, err := os.ReadFile(filepath.Join("..", "..", "card", "demo", name+".effigy"))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name+".effigy"), src, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	t.Setenv("COPE_CARD", "caveman")
	c, _, err := loadCard("", "")
	if err != nil {
		t.Fatalf("$COPE_CARD did not load: %v", err)
	}
	if c.CardID != "caveman" {
		t.Errorf("$COPE_CARD gave %q, want caveman", c.CardID)
	}

	c, _, err = loadCard("", "lecturer")
	if err != nil {
		t.Fatal(err)
	}
	if c.CardID != "lecturer" {
		t.Errorf("--card lost to $COPE_CARD: got %q", c.CardID)
	}
}

// Reading .effigy directly is the whole point of the native parser: a card is
// usable as written. It has to arrive at the same card the build-time path
// produces, or the two would drift apart in a way only a run would show.
func TestEffigyLoadsDirectlyAndMatchesTheGeneratedJSON(t *testing.T) {
	fromEffigy, _, err := loadCard(filepath.Join("..", "..", "card", "claude_compact.effigy"), "")
	if err != nil {
		t.Fatalf("the shipped card did not load from notation: %v", err)
	}
	fromJSON, _, err := loadCard("", "")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := fromEffigy.Render(), fromJSON.Render(); got != want {
		t.Error("the card parsed from .effigy injects different text than the embedded JSON")
	}
	if len(fromEffigy.Rules) != len(fromJSON.Rules) {
		t.Errorf("%d rules from notation, %d from JSON", len(fromEffigy.Rules), len(fromJSON.Rules))
	}
}

func TestFinalMessageViolations(t *testing.T) {
	c, _, err := loadCard("", "")
	if err != nil {
		t.Fatal(err)
	}
	seenAtStop := "Checking the gate."
	final := "The fix is deployed. Please rerun `~/run-repo-move.sh` in your terminal.\n\nThe gate changed.\n\nA gap remains.\n\nNothing is committed."
	v := finalMessageViolations(c, seenAtStop, final, scan.LaneInteractive, nil)
	if len(v) != 1 || v[0].RuleID != "buried_handoff" || v[0].Action != "reject" {
		t.Fatalf("final message's buried command missed: %+v", v)
	}
	if v := finalMessageViolations(c, seenAtStop+"\n\n"+final, final, scan.LaneInteractive, nil); v != nil {
		t.Errorf("transcript already complete, still rescored: %+v", v)
	}
}

func TestFinalMessageRuleIsOffInALoop(t *testing.T) {
	final := "Run `~/run-x.sh` now.\n\nThe gate changed.\n\nNothing is committed."
	c := &scan.Card{}
	if v := finalMessageViolations(c, "Checking.", final, scan.LaneInteractive, nil); len(v) != 1 {
		t.Fatalf("fixture no longer fires: %+v", v)
	}
	if v := finalMessageViolations(c, "Checking.", final, scan.LaneLoop, nil); len(v) != 0 {
		t.Errorf("buried_handoff fired in the loop lane: %+v", v)
	}
}

// Text arriving after Stop changes a hit's Context and not the hit.
func TestUnreportedIgnoresGrownContext(t *testing.T) {
	prev := []scan.Violation{
		{RuleID: "flip", Matched: "not x, it's y", Context: "short"},
		{RuleID: "paragraph_uniformity", Matched: "20/20/20/20 words"},
	}
	full := []scan.Violation{
		{RuleID: "flip", Matched: "not x, it's y", Context: "short, and the close"},
		{RuleID: "paragraph_uniformity", Matched: "20/20/20/20/20 words"},
	}
	if got := unreported(prev, full); len(got) != 0 {
		t.Errorf("reported again: %+v", got)
	}
}

// The Stop pass takes buried_handoff from the payload's final message, before
// the transcript has it. The catch-up must not log the same command again.
func TestCatchUpDoesNotRepeatTheFinalMessage(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	const session = "session-0001"
	c := &scan.Card{}
	final := "Run `~/run-x.sh` now.\n\nThe gate changed.\n\nNothing is committed."
	transcriptPath := filepath.Join(t.TempDir(), "t.jsonl")
	write := func(texts ...string) {
		var b strings.Builder
		b.WriteString(`{"type":"user","uuid":"u1","message":{"role":"user","content":"go"}}` + "\n")
		for _, s := range texts {
			q, _ := json.Marshal(s)
			b.WriteString(`{"type":"assistant","message":{"role":"assistant","content":[{"type":"text","text":` + string(q) + `}]}}` + "\n")
		}
		if err := os.WriteFile(transcriptPath, []byte(b.String()), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("Checking the gate.")
	turn, err := transcript.LastTurn(transcriptPath)
	if err != nil || turn.Key == "" {
		t.Fatalf("turn %+v, err %v", turn, err)
	}
	late := finalMessageViolations(c, turn.Text, final, turn.Lane, nil)
	if len(late) != 1 {
		t.Fatalf("fixture no longer fires: %+v", late)
	}
	recordTurn(session, turn, nil, late, len(turn.Text), nil)

	write("Checking the gate.", final)
	logPath := filepath.Join(t.TempDir(), "violations.jsonl")
	catchUp(c, hookInput{SessionID: session, TranscriptPath: transcriptPath}, 0.35, logPath)
	if b, _ := os.ReadFile(logPath); strings.Contains(string(b), "buried_handoff") {
		t.Errorf("logged a second time:\n%s", b)
	}
}

// A hook entry written by an older --setup must still parse: an unknown flag
// exits 2, and on UserPromptSubmit that blocks the prompt.
func TestRetiredFlagsStillParse(t *testing.T) {
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	opt := registerFlags(fs)
	retiredFlags(fs)
	if err := fs.Parse([]string{"--refresher", "--ab-arms", "positive,hold", "--ab", "--refresh-every", "30m"}); err != nil {
		t.Fatalf("old refresher entry no longer parses: %v", err)
	}
	if !*opt.refresher {
		t.Fatal("--refresher should still route to the catch-up entry")
	}
}

// The full card and the shipped one carry the same POSTPROC and @shape blocks,
// because a card brings its own gate rules and one without them would quietly
// stop checking the flip. Two copies drift, so this is what notices.
func TestFullCardEnforcesTheShippedRules(t *testing.T) {
	full, _, err := loadCard(filepath.Join("..", "..", "card", "demo", "claude_voice.effigy"), "")
	if err != nil {
		t.Fatal(err)
	}
	shipped, _, err := loadCard("", "")
	if err != nil {
		t.Fatal(err)
	}
	for name, pair := range map[string][2]any{
		"POSTPROC": {full.Rules, shipped.Rules},
		"@shape":   {full.Shape, shipped.Shape},
		"@gate":    {full.Gate, shipped.Gate},
	} {
		got, err := json.Marshal(pair[0])
		if err != nil {
			t.Fatal(err)
		}
		want, err := json.Marshal(pair[1])
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(want) {
			t.Errorf("%s differs from the shipped card:\n got %s\nwant %s", name, got, want)
		}
	}
	if n := len(shipped.Render()); n > 3000 {
		t.Errorf("shipped card renders %d bytes and is paid on every call; keep it under 3000", n)
	}
}
