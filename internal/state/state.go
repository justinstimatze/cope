// Package state keeps what cope has observed about a session between hook
// invocations.
//
// Hooks are separate processes with no shared memory, so anything cope wants to
// know across a turn boundary has to be written down. The Stop hook records
// what the reply scored; the next UserPromptSubmit reads it back and decides
// which parts of the card to re-state. That loop is the difference between a
// card and a file you pasted — the file says the same thing every time, and
// this can say what you have actually been doing.
package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// LaneLoop mirrors transcript.LaneLoop, which this package cannot name without
// depending on the JSONL reader to describe a fact about a session.
const LaneLoop = "loop"

// recentTurns bounds the window the injection reasons over. A tic from turn 3
// of an eighty-turn session is not what the writer needs reminding of, and an
// unbounded tally would let it outvote what is happening now.
const recentTurns = 20

// Turn is one scored reply.
//
// Key is the transcript id of the prompt that opened the turn. It exists
// because a turn is scored twice: once at Stop, against a transcript missing
// the reply's closing block, and again at the next prompt once the file is
// complete. Without it the second pass would count as a second turn and the
// rule tally would double.
// Phrases is the turn's scaffolding shingles as 32-bit sums — see
// scan.Phrases. Fingerprints rather than text, so the window can notice that a
// construction recurred without this file becoming a copy of the conversation.
type Turn struct {
	At      time.Time `json:"at"`
	Key     string    `json:"key,omitempty"`
	Rules   []string  `json:"rules"`
	Chars   int       `json:"chars"`
	Phrases []uint32  `json:"phrases,omitempty"`

	// Final is the hits the Stop pass reported from the reply's final message,
	// which it reads from the hook payload before the transcript has it. The
	// catch-up finds the same hits in the finished transcript and has to know
	// they were already reported. Fingerprints, for the reason Phrases is.
	Final []uint32 `json:"final,omitempty"`
}

// Session is the rolling record for one Claude Code session.
type Session struct {
	ID     string `json:"id"`
	Turns  int    `json:"turns"`
	Chars  int    `json:"chars"`
	Recent []Turn `json:"recent"`

	// Lane is how the most recent turn was asked for — see transcript.LaneLoop.
	// It is on the session rather than the turn because the reader it decides
	// things for is the one arriving at the next prompt, and a session that has
	// entered a loop stays in one until a person types something.
	Lane string `json:"lane,omitempty"`
}

func path(dir, id string) string { return filepath.Join(dir, "session-"+id+".json") }

// Load returns the stored session, or a fresh one. A corrupt or unreadable file
// yields a fresh session rather than an error: this is advisory state, and
// losing it costs one turn of personalisation, never the hook.
func Load(dir, id string) *Session {
	s := &Session{ID: id}
	raw, err := os.ReadFile(path(dir, id))
	if err != nil {
		return s
	}
	if err := json.Unmarshal(raw, s); err != nil || s.ID != id {
		return &Session{ID: id}
	}
	return s
}

// Record files one scored reply, replacing the newest entry when key says this
// is the same turn scored again, and appending otherwise.
//
// An empty key always appends. That is the honest reading: without an id there
// is no way to tell a rescore from a new turn, and counting one turn twice is
// the cheaper mistake than silently overwriting a real one.
//
// phrases is variadic because most callers have none: only the two hook paths
// that hold the reply's text can fingerprint it, and everything else — the
// tests, any caller tallying rules alone — would otherwise pass a nil to say
// so on every line.
func (s *Session) Record(key string, ruleIDs []string, chars int, now time.Time, phrases ...uint32) {
	if last, ok := s.newest(key); ok {
		s.Chars += chars - last.Chars
		last.At, last.Rules, last.Chars, last.Phrases = now, ruleIDs, chars, phrases
		return
	}
	s.Turns++
	s.Chars += chars
	s.Recent = append(s.Recent, Turn{At: now, Key: key, Rules: ruleIDs, Chars: chars, Phrases: phrases})
	if len(s.Recent) > recentTurns {
		s.Recent = s.Recent[len(s.Recent)-recentTurns:]
	}
}

// SetFinal stores the final-message hits already reported for the turn under
// key. It does nothing when that turn is not the newest.
func (s *Session) SetFinal(key string, sums []uint32) {
	if last, ok := s.newest(key); ok {
		last.Final = sums
	}
}

// Final returns what SetFinal stored for the turn under key.
func (s *Session) Final(key string) []uint32 {
	if last, ok := s.newest(key); ok {
		return last.Final
	}
	return nil
}

// newest returns the most recent turn when it carries this key. Only the newest
// is eligible: a rescore always targets the turn that just happened, and
// rewriting an older entry would mean the window no longer reads in the order
// the replies were written.
func (s *Session) newest(key string) (*Turn, bool) {
	if key == "" || len(s.Recent) == 0 {
		return nil, false
	}
	last := &s.Recent[len(s.Recent)-1]
	if last.Key != key {
		return nil, false
	}
	return last, true
}

// Scored reports how many characters of this turn have already been scored, so
// the caller can tell whether the transcript has grown since. Absent means the
// turn has not been recorded — the Stop hook may not be installed, or this is
// the first prompt after a resume.
func (s *Session) Scored(key string) (int, bool) {
	if last, ok := s.newest(key); ok {
		return last.Chars, true
	}
	return 0, false
}

// Save writes the session. 0600 because Chars and the rule tally describe the
// contents of a private conversation, even though no prose is stored.
func (s *Session) Save(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return os.WriteFile(path(dir, s.ID), raw, 0o600)
}

// PriorPhrases tallies how many turns in the window used each phrase, skipping
// the turn under key.
//
// The skip is what makes a rescore safe. A turn is scored twice — once at Stop
// against an unfinished transcript, once on the next prompt against the
// complete one — and without this the second pass would find every phrase from
// the first pass sitting in the window and report the reply for repeating
// itself.
func (s *Session) PriorPhrases(key string) map[uint32]int {
	tally := map[uint32]int{}
	for _, t := range s.Recent {
		if key != "" && t.Key == key {
			continue
		}
		for _, p := range t.Phrases {
			tally[p]++
		}
	}
	return tally
}

// Count is one rule and how often it fired inside the window.
type Count struct {
	Rule string
	N    int
}

// Top returns the rules firing most in the window, busiest first. Ties break on
// the rule name so the injection is stable between turns rather than shuffling
// under the reader.
func (s *Session) Top(n int) []Count {
	tally := map[string]int{}
	for _, t := range s.Recent {
		for _, r := range t.Rules {
			tally[r]++
		}
	}
	out := make([]Count, 0, len(tally))
	for r, c := range tally {
		out = append(out, Count{r, c})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].N != out[j].N {
			return out[i].N > out[j].N
		}
		return out[i].Rule < out[j].Rule
	})
	if n > 0 && len(out) > n {
		out = out[:n]
	}
	return out
}

// Prune drops session files untouched for a week. Sessions end without a
// goodbye, so nothing else would ever remove these.
func Prune(dir string, olderThan time.Duration, now time.Time) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if len(e.Name()) < 8 || e.Name()[:8] != "session-" {
			continue
		}
		if fi, err := e.Info(); err == nil && now.Sub(fi.ModTime()) > olderThan {
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}
