package main

// --setup does the install a reader would otherwise do by hand: emit the output
// style, wire the three always-on hooks (a fourth, opt-in with --docs-hook),
// and say the one thing left to click.
//
// It edits ~/.claude/settings.json, which is the most invasive thing this
// binary does. That file holds API keys, other tools' hooks and permission
// rules, so the whole design here is about touching as little of it as
// possible: parse it, add what is missing, leave every other key byte-identical
// in meaning, and back it up before writing. A settings file that fails to
// parse is left alone entirely — a half-repaired one is worse than an untouched
// one, and Claude Code ignores an unparseable settings file wholesale, which is
// how "my hooks stopped working" usually happens.
//
// The hook commands are written as absolute paths. The README has to warn that
// a bare command assumes go install's target is on PATH in whatever environment
// the hook runs in, and that a hook which silently does nothing usually wants
// the absolute path instead. --setup knows where it is running from, so it can
// remove that failure rather than document it.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/justinstimatze/cope/internal/scan"
)

// preToolMatcher is the tool-name pattern the PreToolUse entry registers.
//
// Built from the same map runPreTool checks, so the two cannot drift: a tool
// added to one and forgotten in the other would either be scored without being
// matched, or matched and then silently dropped. Sorted because a map has no
// order and a settings file that changes on every --setup looks like a hook
// rewriting itself.
func preToolMatcher() string {
	names := make([]string, 0, len(preToolTools))
	for name := range preToolTools {
		names = append(names, name)
	}
	sort.Strings(names)
	return "^mcp__.+__(" + strings.Join(names, "|") + ")$"
}

// oldPreToolMatcher is what --setup wrote from v0.6.0 through v0.9.2. It covers
// only a server named "linear".
const oldPreToolMatcher = "mcp__linear__save_comment|mcp__linear__save_document|" +
	"mcp__linear__save_issue|mcp__linear__save_project|mcp__linear__save_status_update"

// upgradeMatcher moves cope's own PreToolUse entries from the old matcher to the
// current one and reports whether it changed anything. Only the exact string an
// earlier --setup wrote is replaced, and only when every hook in the entry is
// cope's: a matcher somebody edited, or shares with another tool, is theirs.
func upgradeMatcher(entries any) bool {
	list, _ := entries.([]any)
	changed := false
	for _, e := range list {
		entry, _ := e.(map[string]any)
		hooks, _ := entry["hooks"].([]any)
		if entry["matcher"] != oldPreToolMatcher || len(hooks) == 0 {
			continue
		}
		ours := true
		for _, h := range hooks {
			ours = ours && isCopeHook(h)
		}
		if ours {
			entry["matcher"] = preToolMatcher()
			changed = true
		}
	}
	return changed
}

// docsHookMatcher is preToolMatcher's counterpart for the opt-in PostToolUse
// entry, built from docsHookTools for the same reason: one list, so the
// matcher and the covered set cannot drift.
func docsHookMatcher() string {
	names := make([]string, 0, len(docsHookTools))
	for name := range docsHookTools {
		names = append(names, name)
	}
	sort.Strings(names)
	return strings.Join(names, "|")
}

// setupHooks are the events worth wiring now that the card arrives as an output
// style. SessionStart is deliberately absent: that was the card's old delivery
// and it is the weakest slot available.
//
// PreToolUse is the one entry that is not about the conversation. It covers the
// prose that leaves it — see cmd/cope-gate/pretool.go — and it is not async,
// because a PreToolUse hook that returns after its tool call has run has
// nothing left to add context to.
//
// PostToolUse is wired only when docsHook is true. Where the first three fire
// inside the project that ran --setup, this one is wired at the same global
// path (~/.claude/settings.json) and then runs inside every project a session
// opens afterward — the one hook here whose blast radius outlives the install
// that turned it on, which is the whole reason it needs asking for rather than
// arriving with the rest. See cmd/cope-gate/docshook.go.
//
// base is the command every entry starts with: this binary, plus the card flag
// when --setup ran with a card, so the gate scores the card the style writes.
func setupHooks(base string, docsHook bool) map[string]any {
	hooks := map[string]any{
		"Stop": []any{map[string]any{
			"matcher": "",
			"hooks": []any{map[string]any{
				"type": "command", "command": base, "timeout": 10, "async": true,
			}},
		}},
		"UserPromptSubmit": []any{map[string]any{
			"hooks": []any{map[string]any{
				"type": "command", "command": base + " --catchup",
			}},
		}},
		"PreToolUse": []any{map[string]any{
			"matcher": preToolMatcher(),
			"hooks": []any{map[string]any{
				"type": "command", "command": base + " --pretool", "timeout": 10,
			}},
		}},
	}
	if docsHook {
		hooks["PostToolUse"] = []any{map[string]any{
			"matcher": docsHookMatcher(),
			"hooks": []any{map[string]any{
				"type": "command", "command": base + " --posttool", "timeout": 10,
			}},
		}}
	}
	return hooks
}

// hasCopeHook reports whether an event's existing entries already run this
// binary, so a second --setup adds nothing. Matching on the basename rather
// than the full command means a hook wired by hand with a different path, or
// with extra flags, still counts as present — adding a duplicate would double
// every score.
func hasCopeHook(entries any) bool {
	list, _ := entries.([]any)
	for _, e := range list {
		entry, _ := e.(map[string]any)
		hooks, _ := entry["hooks"].([]any)
		for _, h := range hooks {
			if isCopeHook(h) {
				return true
			}
		}
	}
	return false
}

// isCopeHook reports whether one hook's command runs this binary. It compares
// the basename of each word in the command, so another tool whose path merely
// contains "cope-gate" does not count.
func isCopeHook(h any) bool {
	hook, _ := h.(map[string]any)
	cmd, _ := hook["command"].(string)
	words := strings.FieldsFunc(cmd, func(r rune) bool {
		return strings.ContainsRune(" \t\n'\";&|()", r)
	})
	for _, w := range words {
		switch filepath.Base(w) {
		case "cope-gate", "cope-gate.exe", filepath.Base(os.Args[0]):
			return true
		}
	}
	return false
}

// cardFlag is the flag that makes a hook load the card --setup ran with, or ""
// for the built-in card. It resolves in loadCard's order, $COPE_CARD included,
// because a hook does not reliably inherit the shell's environment. A path is
// made absolute, since a hook runs from whatever directory the session is in.
func cardFlag(rules, name string) string {
	if rules == "" && name == "" {
		name = os.Getenv("COPE_CARD")
	}
	flagName, value := "--card", name
	if rules != "" {
		flagName, value = "--rules", rules
	}
	if value == "" {
		return ""
	}
	if flagName == "--rules" || strings.ContainsRune(value, filepath.Separator) ||
		strings.HasSuffix(value, ".effigy") || strings.HasSuffix(value, ".json") {
		if abs, err := filepath.Abs(value); err == nil {
			value = abs
		}
	}
	return " " + flagName + " " + shellQuote(value)
}

var shellSafe = regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./-]+$`)

func shellQuote(s string) string {
	if shellSafe.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// setupCommand matches a command an earlier --setup could have written: the
// binary, an optional card flag, an optional mode. Anything else was edited by
// hand and is left alone.
var setupCommand = regexp.MustCompile(
	`^('[^']+'|\S+)(?: --(?:card|rules) (?:'(?:[^']|'\\'')*'|\S+))?( --(?:catchup|refresher|pretool|posttool))?$`)

// syncCard points cope's own hooks at the card this --setup ran with and
// reports whether any changed, and how many hand-edited ones it left on
// another card. Without it, a second --setup with another card
// would install that card's style and go on scoring against the first.
func syncCard(entries any, card string) (changed bool, skipped int) {
	list, _ := entries.([]any)
	for _, e := range list {
		entry, _ := e.(map[string]any)
		hooks, _ := entry["hooks"].([]any)
		for _, h := range hooks {
			if !isCopeHook(h) {
				continue
			}
			hook := h.(map[string]any)
			old := hook["command"].(string)
			m := setupCommand.FindStringSubmatch(old)
			if m == nil {
				if card != "" && !strings.Contains(old, strings.TrimSpace(card)) {
					skipped++
				}
				continue
			}
			if want := m[1] + card + m[2]; want != old {
				hook["command"] = want
				changed = true
			}
		}
	}
	return changed, skipped
}

// parseSettings decodes settings.json. Numbers stay as written, because a trip
// through float64 rounds a large integer. A file holding only null is empty.
func parseSettings(raw []byte) (map[string]any, error) {
	var settings map[string]any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&settings); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("extra data after the settings object")
	}
	if settings == nil {
		settings = map[string]any{}
	}
	return settings, nil
}

// runSetup does the install. card is what cardFlag returned.
func runSetup(c *scan.Card, dryRun, docsHook bool, card string) int {
	self, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "cope-gate: cannot resolve my own path: %v\n", err)
		return 1
	}
	if resolved, err := filepath.EvalSymlinks(self); err == nil {
		self = resolved
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "cope-gate: cannot resolve a home directory: %v\n", err)
		return 1
	}
	settingsPath := filepath.Join(home, ".claude", "settings.json")

	// 1. the style, which is how the card actually arrives
	if !dryRun {
		if rc := runOutputStyle(c, "", true); rc != 0 {
			return rc
		}
	} else {
		fmt.Printf("would write %s\n", filepath.Join(stylesDir(), styleName(c)+".md"))
	}

	// 2. the hooks
	settings := map[string]any{}
	raw, readErr := os.ReadFile(settingsPath)
	switch {
	case readErr == nil:
		if settings, err = parseSettings(raw); err != nil {
			fmt.Fprintf(os.Stderr,
				"cope-gate: %s does not parse (%v)\n"+
					"  leaving it alone — Claude Code ignores an unparseable settings file entirely,\n"+
					"  so repairing it halfway would be worse than not touching it\n", settingsPath, err)
			return 1
		}
	case !os.IsNotExist(readErr):
		fmt.Fprintf(os.Stderr, "cope-gate: %v\n", readErr)
		return 1
	}

	hooks, _ := settings["hooks"].(map[string]any)
	if hooks == nil {
		hooks = map[string]any{}
	}
	var added []string
	for event, block := range setupHooks(shellQuote(self)+card, docsHook) {
		if hasCopeHook(hooks[event]) {
			continue
		}
		// Append rather than replace: another tool's hook on the same event is
		// somebody else's and must survive.
		if cur, ok := hooks[event].([]any); ok {
			hooks[event] = append(cur, block.([]any)...)
		} else {
			hooks[event] = block
		}
		added = append(added, event)
	}
	// Sorted because setupHooks returns a map, and an unsorted line would name
	// the same three events in a different order on every run.
	sort.Strings(added)
	upgraded := upgradeMatcher(hooks["PreToolUse"])
	recarded, skipped := false, 0
	for _, event := range []string{"Stop", "UserPromptSubmit", "PreToolUse", "PostToolUse"} {
		changed, n := syncCard(hooks[event], card)
		recarded = recarded || changed
		skipped += n
	}
	settings["hooks"] = hooks

	if len(added) == 0 && !upgraded && !recarded {
		fmt.Println("hooks already wired, nothing to add")
	} else if dryRun {
		if len(added) > 0 {
			fmt.Printf("would add hooks to %s: %s\n", settingsPath, strings.Join(added, ", "))
		}
		if upgraded {
			fmt.Printf("would update the PreToolUse matcher in %s to cover every Linear server\n", settingsPath)
		}
		if recarded {
			fmt.Printf("would point the hooks in %s at %s\n", settingsPath, cardLabel(card))
		}
	} else {
		if err := writeSettings(settingsPath, settings, raw); err != nil {
			fmt.Fprintf(os.Stderr, "cope-gate: %v\n", err)
			return 1
		}
		if len(added) > 0 {
			fmt.Printf("wired %s in %s\n", strings.Join(added, " and "), settingsPath)
		}
		if upgraded {
			fmt.Printf("updated the PreToolUse matcher in %s to cover every Linear server\n", settingsPath)
		}
		if recarded {
			fmt.Printf("pointed the hooks in %s at %s\n", settingsPath, cardLabel(card))
		}
	}

	if skipped > 0 {
		fmt.Printf("left %d hand-edited cope hook(s) alone; they score another card until you add%s to them\n", skipped, card)
	}

	fmt.Println()
	fmt.Println("The hooks are live now — Claude Code re-reads them per prompt, so sessions")
	fmt.Println("already open pick them up without restarting (measured against 2.1.220).")
	fmt.Printf("One step left: /config -> Output style -> %s\n", styleName(c))
	fmt.Println("The style is the part read once at session start, so it applies at the")
	fmt.Println("next session or after /clear.")
	return 0
}

func cardLabel(card string) string {
	if card == "" {
		return "the built-in card"
	}
	return "the card from" + card
}

// writeSettings backs the file up, then replaces it atomically.
//
// The backup is the point. Everything else here is careful, and careful is not
// the same as reversible: this is somebody's live configuration and the only
// acceptable failure mode is one they can undo without knowing what cope did.
func writeSettings(path string, settings map[string]any, original []byte) error {
	if len(original) > 0 {
		backup := fmt.Sprintf("%s.before-cope-%s", path, time.Now().Format("20060102-150405"))
		if err := os.WriteFile(backup, original, 0o600); err != nil {
			return fmt.Errorf("backing up %s: %w", path, err)
		}
		fmt.Printf("backed up to %s\n", backup)
	}
	out, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	out = append(out, '\n')

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".settings-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(out); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	// 0600: this file carries API keys.
	if err := os.Chmod(tmp.Name(), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
