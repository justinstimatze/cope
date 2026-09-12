package main

// The PostToolUse entry: cope's third blind spot, closed the way pretool.go
// closed the second one.
//
// pretool.go scores prose leaving the conversation through a tool call.
// Everything that lands as a file on disk instead — a README, a CHANGELOG, any
// .md a session writes with Write or Edit — was still invisible: it never
// reaches a transcript, and it is not a ticket an MCP server hands off either.
//
// It reuses every decision pretool.go already made, for the same reasons.
// Warn-only: additionalContext, never a permissionDecision — a file already on
// disk is even less gateable than a call about to fire. No session state: a
// doc write should not decide what gets restated to somebody writing a chat
// reply next. The external lane: a README has no reader who can answer
// "continue", the same absence a ticket has.
//
// What is new here is card selection, because this hook is wired once,
// globally, in ~/.claude/settings.json (see --docs-hook in setup.go) and then
// runs inside whatever project a session happens to be in. "The card this
// install chose" is the right default — a docs check that ships silent until
// somebody opts a project in defeats the point of building it — but a project
// with its own register gets one line to say so: .cope-docs-card at its root
// names a card, exactly as --card would resolve it, or the literal value off
// to skip the check for that project outright. One file, no merging, matching
// how --card and --rules already work: a card is swapped whole, never layered.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/justinstimatze/cope/internal/scan"
)

// docsHookTools are the tools this entry reads a resulting file from.
// postToolMatcher in setup.go builds the settings matcher from the same map,
// so a tool added to one and forgotten in the other cannot happen.
var docsHookTools = map[string]bool{
	"Write": true,
	"Edit":  true,
}

type postToolInput struct {
	SessionID string         `json:"session_id"`
	Cwd       string         `json:"cwd"`
	ToolName  string         `json:"tool_name"`
	ToolInput map[string]any `json:"tool_input"`
}

type postToolOutput struct {
	HookSpecificOutput struct {
		HookEventName     string `json:"hookEventName"`
		AdditionalContext string `json:"additionalContext"`
	} `json:"hookSpecificOutput"`
}

// runPostTool is the PostToolUse hook entry.
//
// It fails open in every direction, the same posture runPreTool holds and for
// the same reason: an unreadable payload, a tool outside the covered set, a
// path that is not markdown, a project that opted out, an unreadable file, a
// clean score — every one of them ends in nothing on stdout and exit 0. A
// style scorer must never be the reason a write looks like it failed.
func runPostTool(c *scan.Card, minCV float64, logPath string) {
	var in postToolInput
	if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil {
		return
	}
	if !docsHookTools[in.ToolName] {
		return
	}
	path, _ := in.ToolInput["file_path"].(string)
	if path == "" || !strings.EqualFold(filepath.Ext(path), ".md") {
		return
	}
	if !filepath.IsAbs(path) && in.Cwd != "" {
		path = filepath.Join(in.Cwd, path)
	}

	use := resolveDocsCard(in.Cwd, c)
	if use == nil {
		return // .cope-docs-card said off
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	text := string(raw)
	if strings.TrimSpace(text) == "" {
		return
	}

	v := use.CheckLane(text, minCV, scan.LaneExternal)
	if len(v) == 0 {
		return
	}
	logViolations(v, in.ToolName+":"+path, logPath)

	shown := displayPath(path, in.Cwd)
	var b strings.Builder
	writePreToolReport(&b, shown, text, v)

	var out postToolOutput
	out.HookSpecificOutput.HookEventName = "PostToolUse"
	out.HookSpecificOutput.AdditionalContext = postToolPreamble(shown) + b.String()
	_ = json.NewEncoder(os.Stdout).Encode(out)
}

// postToolPreamble says what got scored and what to do about it. The write is
// already on disk by the time this runs, so — like pretool.go's own preamble —
// the actionable move is named rather than implied.
func postToolPreamble(path string) string {
	return fmt.Sprintf("cope scored %s after it was written, in the external lane "+
		"— the four ending rules that assume a reader who can answer are off, and so is "+
		"short_close. This is a warning, not a block: the file is already on disk. If a "+
		"hit is right, edit it.\n\n", path)
}

// displayPath shortens an absolute path to project-relative when it falls
// under cwd, so a report names the file the way a person reading the diff
// would rather than by its full filesystem path.
func displayPath(path, cwd string) string {
	if cwd == "" {
		return path
	}
	if rel, err := filepath.Rel(cwd, path); err == nil && !strings.HasPrefix(rel, "..") {
		return rel
	}
	return path
}

// resolveDocsCard reads .cope-docs-card from the project root and returns the
// card to score with.
//
// No file, an empty one, or no cwd at all: the fallback the caller already
// loaded, which is the card this install writes replies in. The literal value
// "off" returns nil, which the caller reads as skip. A name that fails to
// resolve is reported to stderr and falls back to that same default rather
// than silencing every markdown write in the project over one typo — the
// wrong failure mode here is the same one runSetup's own settings write
// avoids: partial and silent is worse than loud and unchanged.
//
// The lookup is exactly one file at exactly one path — cwd, not a walk up to
// the nearest .git — so a project whose markdown is deliberately mixed
// register (this repo's own demo/ is the example: six files scored against
// six different cards on purpose) is not a good fit for a single project-wide
// override. Such a project's honest answer is usually "off".
func resolveDocsCard(cwd string, fallback *scan.Card) *scan.Card {
	if cwd == "" {
		return fallback
	}
	raw, err := os.ReadFile(filepath.Join(cwd, ".cope-docs-card"))
	if err != nil {
		return fallback
	}
	name := strings.TrimSpace(string(raw))
	if name == "" {
		return fallback
	}
	if strings.EqualFold(name, "off") {
		return nil
	}
	c, _, err := loadCard("", name)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cope-gate: .cope-docs-card names %q: %v (using the default card)\n", name, err)
		return fallback
	}
	return c
}
