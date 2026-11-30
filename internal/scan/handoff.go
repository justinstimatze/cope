package scan

import (
	"regexp"
	"strings"
)

// buried_handoff flags a command the reader has to run themselves — a
// `~/run-x.sh`, a `sudo …`, a `! cmd` — that sits in an early block while the
// reply carries on past it. It is ask_not_last for an instruction rather than
// a question, and it exists because ask_not_last cannot see one: "Please rerun
// `~/run-repo-move.sh` in your terminal." has no question mark and no ask
// phrase, and redaction blanks the inline code before any prose rule reads it.
// So this rule reads the raw text, where the command is. It rejects: under
// --block the Stop hook exits 2 and the writer moves the command before the
// reader sees the reply.
//
// The last two blocks are allowed, so a fenced command followed by one line
// ("paste the output here") passes. A command the writer ran is not a handoff:
// only a fenced line that starts with a command, or an imperative sentence
// addressed to the reader around inline code, counts.

var (
	handoffCmd  = regexp.MustCompile(`^\s*(?:sudo\s+\S|~/\S|\./\S|!\s?[a-z~./])`)
	handoffVerb = regexp.MustCompile(`(?i)^(?:please\s+|now\s+|then\s+|just\s+)?(?:re-?run|run|paste|type|execute|launch)\b|\byou(?:'ll)?\s+(?:need to\s+|can\s+|should\s+|have to\s+)?(?:re-?run|run|type)\b`)
	inlineCmd   = regexp.MustCompile("`([^`\n]+)`")
)

// rawBlocks splits text on blank lines, keeping a fenced block whole.
func rawBlocks(text string) []string {
	var out []string
	var cur []string
	fenced := false
	flush := func() {
		b := strings.TrimSpace(strings.Join(cur, "\n"))
		if b != "" && !strings.HasPrefix(b, "#") {
			out = append(out, b)
		}
		cur = nil
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenced = !fenced
		}
		if !fenced && strings.TrimSpace(line) == "" {
			flush()
			continue
		}
		cur = append(cur, line)
	}
	flush()
	return out
}

// handoffIn returns the command a block hands to the reader, or "".
func handoffIn(block string) string {
	fenced := false
	for _, line := range strings.Split(block, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "```") {
			fenced = !fenced
			continue
		}
		if fenced && handoffCmd.MatchString(t) {
			return t
		}
	}
	for _, sent := range splitSentences(strings.ReplaceAll(block, "\n", " ")) {
		s := strings.TrimLeft(strings.TrimSpace(sent), "-*0123456789. ")
		if !handoffVerb.MatchString(s) {
			continue
		}
		for _, m := range inlineCmd.FindAllStringSubmatch(s, -1) {
			if handoffCmd.MatchString(m[1]) {
				return m[1]
			}
		}
	}
	return ""
}

// BuriedHandoff is the exported form, over raw text.
func BuriedHandoff(text string) []Violation { return buriedHandoff(text) }

func buriedHandoff(text string) []Violation {
	bs := rawBlocks(text)
	var out []Violation
	for i := 0; i < len(bs)-2; i++ {
		if cmd := handoffIn(bs[i]); cmd != "" {
			out = append(out, Violation{
				RuleID:  "buried_handoff",
				Action:  "reject",
				Why:     "a command the reader has to run sits mid-reply; a reader skimming the tail misses it. Fix: move it, alone, to the last block",
				Matched: cmd,
				Context: strings.TrimSpace(strings.ReplaceAll(bs[i], "\n", " ")),
			})
		}
	}
	return out
}
