// Command cope-gate checks a drafted Claude Code reply against a voice card.
//
// Installed as a Stop hook, it reads the hook payload on stdin, pulls the last
// assistant turn out of the transcript, and reports violations. Warn-only by
// default: it prints and logs, and exits 0 so nothing is blocked. The point of
// starting warn-only is to learn the false-positive rate before a violation
// starts costing a regeneration.
//
// The card is compiled in, so there is nothing to install beside the binary:
//
//	SessionStart      cope-gate --inject       puts the card into context
//	Stop              cope-gate                checks what came out
//	UserPromptSubmit  cope-gate --catchup      scores the close of the last reply
//	PreToolUse        cope-gate --pretool      checks prose leaving the conversation
//
// Backfill mode scores a whole session at once, which is how the rules were
// calibrated in the first place:
//
//	cope-gate --backfill ~/.claude/projects/<proj>/<session>.jsonl
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"sort"
	"strings"
	"time"

	"github.com/justinstimatze/cope/card"
	"github.com/justinstimatze/cope/internal/effigy"
	"github.com/justinstimatze/cope/internal/scan"
	"github.com/justinstimatze/cope/internal/state"
	"github.com/justinstimatze/cope/internal/transcript"
)

// Overridden at release via -ldflags "-X main.version=$(git describe ...)".
var version = "dev"

func buildVersion() string {
	if version != "dev" {
		return version
	}
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return version
	}
	if bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	var rev string
	var dirty bool
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}
	if rev == "" {
		return version
	}
	if len(rev) > 12 {
		rev = rev[:12]
	}
	if dirty {
		return rev + "-dirty"
	}
	return rev
}

// hookInput is the Stop hook payload.
//
// LastAssistantMessage is the reply's final message, which Claude Code sends
// in the payload but has usually not yet written to the transcript when Stop
// fires: cope's own turns.jsonl shows the Stop pass saw the whole reply in
// 16,313 of 37,655 turns. withFinalMessage puts it back for the rules that
// block, since the closing message is where a handed-over command sits.
type hookInput struct {
	SessionID            string `json:"session_id"`
	TranscriptPath       string `json:"transcript_path"`
	StopHookActive       bool   `json:"stop_hook_active"`
	LastAssistantMessage string `json:"last_assistant_message"`
}

// withFinalMessage returns the turn's text with the payload's final message
// appended, when the transcript does not already end with it.
func withFinalMessage(text, final string) string {
	final = strings.TrimSpace(final)
	if final == "" || strings.HasSuffix(strings.TrimSpace(text), final) {
		return text
	}
	return strings.TrimRight(text, "\n") + "\n\n" + final
}

// finalMessageViolations runs the blocking rules over the turn completed with
// its final message, returning only hits the transcript-only pass missed.
//
// A loop turn has no reader to hand a command to, so its lane drops the rule
// here as CheckLane drops it everywhere else.
func finalMessageViolations(c *scan.Card, text, final, lane string, have []scan.Violation) []scan.Violation {
	if lane == scan.LaneLoop {
		return nil
	}
	full := withFinalMessage(text, final)
	if full == text {
		return nil
	}
	seen := map[string]bool{}
	for _, x := range have {
		seen[x.RuleID+"\x00"+x.Matched] = true
	}
	var out []scan.Violation
	for _, x := range c.Allow(scan.BuriedHandoff(full)) {
		if !seen[x.RuleID+"\x00"+x.Matched] {
			out = append(out, x)
		}
	}
	return out
}

// options is the parsed command line.
//
// Registration lives apart from main because --author-docs describes the flag
// set by walking it, and a flag registered inside main only exists once main
// runs. A test that asked what the binary accepts got the testing package's
// flags instead, which is the sort of quiet wrong answer this whole repo is
// about. Both callers now register through here.
type options struct {
	rulesPath   *string
	cardName    *string
	listCards   *bool
	logPath     *string
	backfill    *string
	check       *string
	authorDoc   *bool
	inject      *bool
	render      *bool
	outputStyle *bool
	setup       *bool
	dryRun      *bool
	styleDir    *string
	describe    *bool
	minCV       *float64
	block       *bool
	catchup     *bool
	cardJSON    *bool
	refresher   *bool
	showVer     *bool
	pretool     *bool
	postTool    *bool
	docsHook    *bool
	checkLane   *string
	checkJSON   *bool
	cardSample  *string
}

func registerFlags(fs *flag.FlagSet) *options {
	return &options{
		rulesPath:   fs.String("rules", "", "read the card from this .effigy or .json file instead of the one built into the binary"),
		cardName:    fs.String("card", "", "name of an installed card to write in, from the cards directory; also $COPE_CARD"),
		listCards:   fs.Bool("cards", false, "list the installed cards with the aim each one states, and exit"),
		logPath:     fs.String("log", defaultLogPath(), "append violations here; empty disables"),
		backfill:    fs.String("backfill", "", "score every assistant turn in this transcript and exit"),
		check:       fs.String("check", "", "score a prose file against the card and exit; - reads stdin; comma-separated for more than one"),
		authorDoc:   fs.Bool("author-docs", false, "print a prompt for writing this repo's docs: the card, the introspected facts, the sections"),
		inject:      fs.Bool("inject", false, "print the card as prompt text for a SessionStart hook"),
		render:      fs.Bool("render", false, "print the card as prompt text and exit, whatever output style is active"),
		setup:       fs.Bool("setup", false, "emit the output style and wire the hooks, then print the one step left"),
		dryRun:      fs.Bool("dry-run", false, "with --setup, print what would change and write nothing"),
		outputStyle: fs.Bool("output-style", false, "write the card to ~/.claude/output-styles as a Claude Code output style, which puts it in the system prompt rather than in one turn-zero message"),
		styleDir:    fs.String("output-style-dir", "", "directory to write the output style into (default ~/.claude/output-styles)"),
		describe:    fs.Bool("describe", false, "print the card's voice as a target to recognise: the aim and the register, without the machinery"),
		minCV:       fs.Float64("min-cv", 0.35, "flag paragraph-length coefficient of variation below this"),
		block:       fs.Bool("block", false, "exit 2 on a violation whose action is reject (default warn-only)"),
		cardJSON:    fs.Bool("card-json", false, "print the built-in card as the JSON the gate reads, and exit"),
		catchup:     fs.Bool("catchup", false, "UserPromptSubmit entry: score the close of the last reply, which the Stop hook saw only part of"),
		refresher:   fs.Bool("refresher", false, "old name for -catchup; the reminder it used to print is gone"),
		showVer:     fs.Bool("version", false, "print version and exit"),
		pretool:     fs.Bool("pretool", false, "PreToolUse entry: score the prose an external write is about to post, warn-only"),
		postTool:    fs.Bool("posttool", false, "PostToolUse entry: score a .md file just written by Write or Edit, warn-only"),
		docsHook:    fs.Bool("docs-hook", false, "with --setup, also wire the PostToolUse entry — off by default because it runs globally, in every project, the moment it is on"),
		checkLane:   fs.String("check-lane", "", "score -check in the given lane: interactive (default), loop, or external"),
		checkJSON:   fs.Bool("json", false, "with -check, print one JSON object per line instead of prose"),
		cardSample:  fs.String("card-from-sample", "", "print a prompt for writing a card from this writing sample; - reads stdin"),
	}
}

// retiredFlags are accepted and ignored. A hook entry written by an older
// --setup still names them, and an unknown flag exits 2, which on
// UserPromptSubmit blocks the prompt.
func retiredFlags(fs *flag.FlagSet) {
	fs.Duration("refresh-every", 0, retiredUsage)
	fs.Bool("ab", false, retiredUsage)
	fs.Bool("display", false, retiredUsage)
	fs.String("ab-arms", "", retiredUsage)
}

const retiredUsage = "retired; ignored"

func main() {
	opt := registerFlags(flag.CommandLine)
	retiredFlags(flag.CommandLine)
	flag.Parse()
	rulesPath, logPath, backfill := opt.rulesPath, opt.logPath, opt.backfill
	check, authorDoc, inject := opt.check, opt.authorDoc, opt.inject
	minCV, block := opt.minCV, opt.block
	catchup, showVer := opt.catchup, opt.showVer

	if *showVer {
		fmt.Println(buildVersion())
		return
	}

	if *opt.cardJSON {
		os.Stdout.Write(card.RulesJSON)
		fmt.Println()
		return
	}
	if *opt.listCards {
		runListCards()
		return
	}

	c, warnings, err := loadCard(*rulesPath, *opt.cardName)
	if err != nil {
		// A missing or broken card must never wedge the session.
		fmt.Fprintf(os.Stderr, "cope-gate: %v (no check run)\n", err)
		return
	}
	for _, w := range warnings {
		fmt.Fprintf(os.Stderr, "cope-gate: %v\n", w)
	}

	if *opt.pretool {
		runPreTool(c, *minCV, *logPath)
		return
	}

	if *opt.postTool {
		runPostTool(c, *minCV, *logPath)
		return
	}

	if *opt.render {
		fmt.Print(c.Render())
		return
	}

	if *opt.describe {
		fmt.Print(c.Describe())
		return
	}

	if *opt.setup {
		os.Exit(runSetup(c, *opt.dryRun, *opt.docsHook, cardFlag(*rulesPath, *opt.cardName)))
	}

	if *opt.outputStyle {
		os.Exit(runOutputStyle(c, *opt.styleDir, false))
	}

	if *inject {
		// An output style already puts a card in the system prompt, where it
		// outranks anything printed here. Printing a second one is how a
		// session ends up holding two registers and following whichever was
		// repeated most recently.
		if name, ok := styleSupersedesInject(); ok {
			fmt.Fprintf(os.Stderr, "cope-gate: output style %q is active, so the card is already in the system prompt — not injecting\n", name)
			return
		}
		fmt.Print(c.Render())
		return
	}

	if *catchup || *opt.refresher {
		runCatchup(c, *minCV, *logPath)
		return
	}

	if *opt.cardSample != "" {
		runCardFromSample(*opt.cardSample)
		return
	}

	if *authorDoc {
		fmt.Print(buildDocsPrompt(c, flag.CommandLine))
		return
	}

	if *check != "" {
		// Comma-separated, which also keeps a sweep out of
		// Go's flag package, which stops parsing flags at the first bare word
		// and would silently swallow anything typed after a positional path
		// as more paths.
		paths := splitCommaList(*check)
		runCheck(c, paths, *minCV, *logPath, *opt.checkLane, *opt.checkJSON)
		return
	}

	if *backfill != "" {
		runBackfill(c, *backfill, *minCV)
		return
	}

	var in hookInput
	if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil {
		fmt.Fprintf(os.Stderr, "cope-gate: decode hook input: %v\n", err)
		return
	}
	if in.StopHookActive {
		return // already re-entered once; do not loop
	}
	// The whole turn, not the last record — and still not the whole reply,
	// because its closing block reaches the transcript after this hook has
	// run. catchUp, on the next prompt, scores the rest.
	turn, err := transcript.LastTurn(in.TranscriptPath)
	if err != nil || strings.TrimSpace(turn.Text) == "" {
		return
	}

	v, phrases := checkTurn(c, in.SessionID, turn, *minCV)
	final := finalMessageViolations(c, turn.Text, in.LastAssistantMessage, turn.Lane, v)
	recordTurn(in.SessionID, turn, v, final, len(turn.Text), phrases)
	v = append(v, final...)
	if len(v) == 0 {
		return
	}
	report("cope:", turn.Text, v, in.SessionID, *logPath)

	if *block {
		for _, x := range v {
			if x.Action == "reject" {
				os.Exit(2)
			}
		}
	}
}

// loadCard returns the card to write in. A path given with --rules wins, then
// a name from --card or $COPE_CARD, then the one compiled into the binary.
//
// The built-in card is the default because `go install` copies no data files.
// The old default guessed a checkout path under $HOME and read card/rules.json
// from it, which worked on exactly one machine: anywhere else the hook printed
// "no check run" on every turn and checked nothing.
//
// A named card that cannot be found is an error rather than a fall back to the
// built-in one. Falling back would leave a session writing in the shipped voice
// while its config says otherwise, which is the failure that looks like the
// card not working rather than like a typo.
func loadCard(path, name string) (*scan.Card, []error, error) {
	if path == "" && name == "" {
		name = os.Getenv("COPE_CARD")
	}
	if path == "" && name != "" {
		var err error
		if path, err = resolveCard(name); err != nil {
			return nil, nil, err
		}
	}
	if path == "" {
		return scan.ParseCard(card.RulesJSON)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	if strings.HasSuffix(path, ".effigy") {
		if raw, err = effigy.ToJSON(raw, path); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", path, err)
		}
	}
	c, warnings, err := scan.ParseCard(raw)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", path, err)
	}
	return c, warnings, nil
}

// resolveCard turns a --card value into a file. Anything with a separator or a
// known extension is taken as a path so a card can be tried before it is
// installed; a bare word is looked up in the cards directory.
func resolveCard(name string) (string, error) {
	if strings.ContainsRune(name, filepath.Separator) ||
		strings.HasSuffix(name, ".effigy") || strings.HasSuffix(name, ".json") {
		if _, err := os.Stat(name); err != nil {
			return "", fmt.Errorf("card %s: %w", name, err)
		}
		return name, nil
	}
	dir := cardsDir()
	if dir == "" {
		return "", fmt.Errorf("card %q: no cards directory (set $XDG_CONFIG_HOME or $HOME)", name)
	}
	for _, ext := range []string{".effigy", ".json"} {
		p := filepath.Join(dir, name+ext)
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("no card named %q in %s — run --cards to see what is installed", name, dir)
}

// cardsDir resolves $XDG_CONFIG_HOME/cope/cards, falling back to
// ~/.config/cope/cards, and returns "" when neither is available.
//
// Cards are configuration rather than state: a card is written by hand, is
// meant to be edited and kept, and is the one file a reader of this tool will
// want to find again. The violations log and the refresher markers stay in
// stateDir, which is machine-local and disposable.
func cardsDir() string {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "cope", "cards")
}

// runListCards prints what is installed, each with the aim its card states, so
// picking one does not mean opening five files. The built-in card is listed
// first because it is what a session gets with nothing set.
func runListCards() {
	type entry struct{ name, path string }
	found := []entry{{name: "built-in"}}
	dir := cardsDir()
	if dir != "" {
		var paths []string
		for _, ext := range []string{"*.effigy", "*.json"} {
			matches, err := filepath.Glob(filepath.Join(dir, ext))
			if err != nil {
				continue
			}
			paths = append(paths, matches...)
		}
		sort.Strings(paths)
		for _, p := range paths {
			found = append(found, entry{strings.TrimSuffix(filepath.Base(p), filepath.Ext(p)), p})
		}
	}
	width := 0
	for _, e := range found {
		if len(e.name) > width {
			width = len(e.name)
		}
	}
	for _, e := range found {
		fmt.Printf("%-*s  %s\n", width, e.name, themeOf(e.path))
	}
	if len(found) == 1 && dir != "" {
		fmt.Fprintf(os.Stderr, "\nno cards in %s\n", dir)
	}
}

// themeOf reads one card's stated aim for the listing. A card that will not
// parse is reported in the listing rather than skipped, because a card the
// reader wrote and cannot see is worse than one shown with its error.
func themeOf(path string) string {
	c, _, err := loadCard(path, "")
	switch {
	case err != nil:
		return "(" + err.Error() + ")"
	case c.Theme == "":
		return "(no aim stated)"
	default:
		return c.Theme
	}
}

// --- state directory --------------------------------------------------------

// stateDir resolves $XDG_STATE_HOME/cope, falling back to ~/.local/state/cope,
// and returns "" when neither is available. It does not create anything, so
// --version and --inject stay free of filesystem side effects.
//
// The refresher markers and the violations log both live here. The log in
// particular holds verbatim excerpts of the assistant's replies, so it belongs
// in per-machine state rather than in the repo checkout, where the previous
// default put it one `git add -A` away from being published.
func stateDir() string {
	base := os.Getenv("XDG_STATE_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		base = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(base, "cope")
}

func defaultLogPath() string {
	dir := stateDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "violations.jsonl")
}

// --- mid-session refresher --------------------------------------------------
//
// The marker-file clock is basanite's claimInjection pattern (basanite
// cmd/basanite/main.go) with one inversion: basanite injects on first sight
// and re-injects after its interval, while the refresher stays SILENT on
// first sight — SessionStart just delivered the full card — and only fires
// once the last injection has aged past -refresh-every.

var sessionIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{8,128}$`)

// readHookInput decodes the hook payload from stdin, or reports false for
// anything else — including an interactive TTY, so a manual `cope-gate
// --inject` in a terminal doesn't hang waiting for input.
func readHookInput() (hookInput, bool) {
	fi, err := os.Stdin.Stat()
	if err != nil || fi.Mode()&os.ModeCharDevice != 0 {
		return hookInput{}, false
	}
	var in hookInput
	if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil {
		return hookInput{}, false
	}
	if !sessionIDRe.MatchString(in.SessionID) {
		return hookInput{}, false
	}
	return in, true
}

// recordTurn appends this reply's score to the session's rolling state, so the
// next UserPromptSubmit can say what has actually been happening. Every failure
// is swallowed: this is advisory, and losing it costs one turn of
// personalisation rather than the hook.
//
// final is what the reply's last message added, kept apart because the catch-up
// has to know it was already reported.
func recordTurn(sessionID string, t transcript.Turn, v, final []scan.Violation, chars int, phrases []uint32) {
	if !sessionIDRe.MatchString(sessionID) {
		return
	}
	dir := stateDir()
	if dir == "" {
		return
	}
	s := state.Load(dir, sessionID)
	s.Lane = t.Lane
	s.Record(t.Key, append(ruleIDs(v), ruleIDs(final)...), chars, time.Now(), phrases...)
	sums := make([]uint32, 0, len(final))
	for _, x := range final {
		sums = append(sums, violationSum(x))
	}
	s.SetFinal(t.Key, sums)
	_ = s.Save(dir)
	state.Prune(dir, 7*24*time.Hour, time.Now())
}

// checkTurn scores one reply against the card and against what the session has
// already said, returning the violations and the phrases to carry forward.
//
// Every rule but one reads the reply alone, which is what Card.Check does.
// cross_turn_repeat is the exception and the reason cope is not a linter: it
// needs the window, the window is on disk, and so this is the only rule that
// goes quiet when the state directory is missing rather than reporting on a
// session it cannot see.
func checkTurn(c *scan.Card, sessionID string, t transcript.Turn, minCV float64) ([]scan.Violation, []uint32) {
	dir := stateDir()
	if dir == "" || !sessionIDRe.MatchString(sessionID) {
		return c.CheckLane(t.Text, minCV, t.Lane), scan.Sums(scan.Phrases(t.Text))
	}
	return checkAgainst(c, state.Load(dir, sessionID), t, minCV)
}

// checkAgainst is checkTurn for a caller already holding the session.
func checkAgainst(c *scan.Card, s *state.Session, t transcript.Turn, minCV float64) ([]scan.Violation, []uint32) {
	ps := scan.Phrases(t.Text)
	// Allow wraps the whole append: cross_turn_repeat is produced out here
	// rather than inside CheckLane, so a card exempting it would otherwise be
	// the one @gate line that silently did nothing.
	v := c.Allow(append(c.CheckLane(t.Text, minCV, t.Lane), scan.CrossTurnRepeat(ps, s.PriorPhrases(t.Key))...))
	return v, scan.Sums(ps)
}

func ruleIDs(v []scan.Violation) []string {
	out := make([]string, 0, len(v))
	for _, x := range v {
		out = append(out, x.RuleID)
	}
	return out
}

// catchUp rescores the turn the Stop hook could only see part of.
//
// Claude Code appends a reply's closing block to the transcript after the Stop
// hook has already returned, so every Stop scores a turn that is missing its
// ending — which is where dangling_end, buried_decision and the last ask live.
// By the time the next prompt arrives the file is complete.
//
// Only what the Stop pass could not have seen is reported. The text it did see
// is a byte prefix of the finished turn, so rescoring that prefix reproduces
// exactly what was already printed and logged, and the difference is the rest.
//
// Every failure returns silently: this runs on the prompt path, where a style
// tool must never cost the user a turn.
func catchUp(c *scan.Card, in hookInput, minCV float64, logPath string) {
	dir := stateDir()
	if in.TranscriptPath == "" || dir == "" {
		return
	}
	turn, err := transcript.LastTurn(in.TranscriptPath)
	if err != nil || strings.TrimSpace(turn.Text) == "" {
		return
	}
	s := state.Load(dir, in.SessionID)
	seen, scored := s.Scored(turn.Key)
	if scored && seen >= len(turn.Text) {
		return // nothing arrived after the Stop hook read it
	}

	full, phrases := checkAgainst(c, s, turn, minCV)
	fresh := full
	if scored && seen > 0 && seen <= len(turn.Text) {
		head := turn
		head.Text = turn.Text[:seen]
		prefix, _ := checkAgainst(c, s, head, minCV)
		fresh = unreported(prefix, full)
	}
	fresh = dropReported(s.Final(turn.Key), fresh)
	s.Lane = turn.Lane
	s.Record(turn.Key, ruleIDs(full), len(turn.Text), time.Now(), phrases...)
	_ = s.Save(dir)
	if len(fresh) > 0 {
		report("cope — the close of that reply:", turn.Text, fresh, in.SessionID, logPath)
	}
}

// unreported returns the violations in full that prev does not already account
// for, as a multiset so a repeated tic is not collapsed to one.
//
// Hits are compared by violationKey and not as whole structs: Context is the
// text around a hit, so a hit near the end of the prefix reads differently once
// the close arrives and would be reported a second time.
func unreported(prev, full []scan.Violation) []scan.Violation {
	seen := make(map[string]int, len(prev))
	for _, x := range prev {
		seen[violationKey(x)]++
	}
	var out []scan.Violation
	for _, x := range full {
		if k := violationKey(x); seen[k] > 0 {
			seen[k]--
			continue
		}
		out = append(out, x)
	}
	return out
}

// violationKey identifies a hit across two passes over the same growing reply.
// paragraph_uniformity describes the whole reply, and its Matched lists every
// paragraph's length, so it is one hit however many paragraphs arrive.
func violationKey(x scan.Violation) string {
	if x.RuleID == "paragraph_uniformity" {
		return x.RuleID
	}
	return x.RuleID + "\x00" + x.Matched
}

func violationSum(x scan.Violation) uint32 {
	h := fnv.New32a()
	h.Write([]byte(violationKey(x)))
	return h.Sum32()
}

// dropReported removes the hits the Stop pass already took from the reply's
// final message, one for one.
func dropReported(sums []uint32, v []scan.Violation) []scan.Violation {
	seen := map[uint32]int{}
	for _, s := range sums {
		seen[s]++
	}
	var out []scan.Violation
	for _, x := range v {
		if k := violationSum(x); seen[k] > 0 {
			seen[k]--
			continue
		}
		out = append(out, x)
	}
	return out
}

// splitCommaList splits a -check value, trimming and dropping empties.
func splitCommaList(spec string) []string {
	var out []string
	for _, s := range strings.Split(spec, ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// pruneMarkers drops markers older than a week: sessions end without a
// goodbye, so the state dir would otherwise grow one file per session forever.
func pruneMarkers(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), "refresher-") {
			continue
		}
		fi, err := e.Info()
		if err == nil && time.Since(fi.ModTime()) > 7*24*time.Hour {
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// runCatchup is the UserPromptSubmit entry: it scores the close of the reply
// the Stop hook saw only part of, and prints nothing into the prompt. It used
// to carry a mid-session reminder as well; two tests could not separate the
// reminder from no reminder (MEASUREMENTS.md), so the reminder is gone and the
// scoring it rode along with stays. Silent on every failure.
func runCatchup(c *scan.Card, minCV float64, logPath string) {
	in, ok := readHookInput()
	if !ok {
		return
	}
	catchUp(c, in, minCV, logPath)
	if dir := stateDir(); dir != "" {
		pruneMarkers(dir)
	}
}

// report prints the violations and appends them to the log. lead names which
// pass found them, because the Stop hook and the catch-up on the next prompt
// both report and the reader should know which reply is being described.
func report(lead, text string, v []scan.Violation, session, logPath string) {
	byRule := map[string]int{}
	for _, x := range v {
		byRule[x.RuleID]++
	}
	ids := make([]string, 0, len(byRule))
	for id := range byRule {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	var b strings.Builder
	fmt.Fprintf(&b, "%s %d violation(s) —", lead, len(v))
	for _, id := range ids {
		fmt.Fprintf(&b, " %s×%d", id, byRule[id])
	}
	b.WriteString("\n")
	for _, x := range v {
		fmt.Fprintf(&b, "  [%s] %s\n      %q\n", x.RuleID, x.Why, x.Matched)
	}
	b.WriteString(scan.ClusterLine(text, v))
	fmt.Fprint(os.Stderr, b.String())
	logViolations(v, session, logPath)
}

// logViolations appends the log records without printing. --check does its own
// printing to stdout, and calling report there put the same violations on both
// streams.
func logViolations(v []scan.Violation, session, logPath string) {
	if logPath == "" {
		return
	}
	if dir := filepath.Dir(logPath); dir != "" {
		_ = os.MkdirAll(dir, 0o700)
	}
	// 0600: every record carries a verbatim excerpt of the reply.
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	stamp := time.Now().UTC().Format(time.RFC3339)
	enc := json.NewEncoder(f)
	for _, x := range v {
		_ = enc.Encode(struct {
			Time    string `json:"time"`
			Session string `json:"session"`
			scan.Violation
		}{stamp, session, x})
	}
}

func runBackfill(c *scan.Card, path string, minCV float64) {
	turns, err := transcript.AllTurns(path)
	if err != nil {
		// A truncated read still leaves a usable sample. Say what was lost and
		// score the rest; only an empty result is worth failing on.
		fmt.Fprintf(os.Stderr, "cope-gate: %v (scoring the %d turn(s) read so far)\n", err, len(turns))
		if len(turns) == 0 {
			os.Exit(1)
		}
	}
	chars, loopTurns := 0, 0
	for _, t := range turns {
		chars += len(t.Text)
		if t.Lane == scan.LaneLoop {
			loopTurns++
		}
	}
	fmt.Printf("%d assistant turns, %d chars (%d in the loop lane)\n\n", len(turns), chars, loopTurns)

	byRule := map[string]int{}
	byLaneRule := map[string]map[string]int{}
	byLane := map[string]int{}
	charsByLane := map[string]int{}
	hitByLane := map[string]int{}
	examples := map[string][]scan.Violation{}
	turnsHit := 0
	// A rolling window, so the cross-turn rule is scored the way it runs: each
	// reply read against the twenty before it, in the order they were written.
	// Without this it is the one rule a backfill cannot report on, which is the
	// one rule that most needs a corpus before it ships.
	var window state.Session
	for _, t := range turns {
		t.Key = "" // every backfilled turn is a distinct entry in the window
		v, phrases := checkAgainst(c, &window, t, minCV)
		window.Record("", nil, len(t.Text), time.Time{}, phrases...)
		byLane[t.Lane]++
		charsByLane[t.Lane] += len(t.Text)
		if len(v) > 0 {
			turnsHit++
			hitByLane[t.Lane]++
		}
		for _, x := range v {
			byRule[x.RuleID]++
			if byLaneRule[t.Lane] == nil {
				byLaneRule[t.Lane] = map[string]int{}
			}
			byLaneRule[t.Lane][x.RuleID]++
			if len(examples[x.RuleID]) < 4 {
				examples[x.RuleID] = append(examples[x.RuleID], x)
			}
		}
	}
	fmt.Printf("turns with at least one hit: %d/%d\n", turnsHit, len(turns))
	for _, lane := range []string{transcript.LaneInteractive, transcript.LaneLoop} {
		if byLane[lane] > 0 {
			// Mean length beside the rate, because reply genre is the standing
			// confound here: most rules need prose to fire at all, so a lane of
			// short replies reads as a lane of clean ones.
			fmt.Printf("  %-12s %d/%d (%.1f%%), mean %d chars\n", lane, hitByLane[lane], byLane[lane],
				100*float64(hitByLane[lane])/float64(byLane[lane]),
				charsByLane[lane]/byLane[lane])
			rules := make([]string, 0, len(byLaneRule[lane]))
			for id := range byLaneRule[lane] {
				rules = append(rules, id)
			}
			sort.Slice(rules, func(i, j int) bool {
				return byLaneRule[lane][rules[i]] > byLaneRule[lane][rules[j]]
			})
			for _, id := range rules {
				fmt.Printf("      %-22s %d\n", id, byLaneRule[lane][id])
			}
		}
	}
	fmt.Println()

	ids := make([]string, 0, len(byRule))
	for id := range byRule {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return byRule[ids[i]] > byRule[ids[j]] })
	for _, id := range ids {
		fmt.Printf("=== %s (%d hits)\n", id, byRule[id])
		for _, x := range examples[id] {
			fmt.Printf("  %q\n", x.Matched)
			fmt.Printf("    ...%s...\n", x.Context)
		}
		fmt.Println()
	}
	for _, r := range c.Rules {
		if byRule[r.ID] == 0 {
			fmt.Printf("(never fired: %s — /%s/)\n", r.ID, r.Pattern)
		}
	}
}
