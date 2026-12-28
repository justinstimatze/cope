package main

import (
	"encoding/json"
	"github.com/justinstimatze/cope/internal/scan"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readSettings(t *testing.T, path string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("result does not parse: %v", err)
	}
	return m
}

func TestSetupKeepsEverythingItDidNotComeFor(t *testing.T) {
	// The file carries API keys, permission rules and other tools' hooks. The
	// whole design is that cope adds two keys and leaves the rest alone.
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, ".claude", "settings.json")
	orig := `{"env":{"SECRET":"keep-me"},"permissions":{"allow":["Bash(ls:*)"]},` +
		`"hooks":{"Stop":[{"matcher":"","hooks":[{"type":"command","command":"/usr/bin/other"}]}]}}`
	if err := os.WriteFile(path, []byte(orig), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", dir)

	if rc := runSetup(&testCard, false, false, ""); rc != 0 {
		t.Fatalf("rc = %d", rc)
	}
	got := readSettings(t, path)

	if env, _ := got["env"].(map[string]any); env["SECRET"] != "keep-me" {
		t.Error("the secret did not survive")
	}
	if got["permissions"] == nil {
		t.Error("permissions did not survive")
	}
	b, _ := json.Marshal(got["hooks"])
	if !strings.Contains(string(b), "/usr/bin/other") {
		t.Error("another tool's Stop hook was dropped")
	}
	if !strings.Contains(string(b), "cope-gate") {
		t.Error("cope's hook was not added")
	}
}

func TestSetupIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	if rc := runSetup(&testCard, false, false, ""); rc != 0 {
		t.Fatalf("first run rc = %d", rc)
	}
	path := filepath.Join(dir, ".claude", "settings.json")
	first := readSettings(t, path)
	if rc := runSetup(&testCard, false, false, ""); rc != 0 {
		t.Fatalf("second run rc = %d", rc)
	}
	second := readSettings(t, path)

	a, _ := json.Marshal(first)
	b, _ := json.Marshal(second)
	if string(a) != string(b) {
		t.Error("a second --setup changed the file; hooks would be doubled")
	}
}

func TestSetupUpgradesOnlyItsOwnOldMatcher(t *testing.T) {
	const cope = `{"type":"command","command":"/x/cope-gate --pretool"}`
	const other = `{"type":"command","command":"/usr/bin/other"}`
	for name, c := range map[string]struct{ matcher, hooks, want string }{
		"written by an earlier setup": {oldPreToolMatcher, cope, preToolMatcher()},
		"edited by hand":              {"mcp__linear__save_issue", cope, "mcp__linear__save_issue"},
		"shared with another tool":    {oldPreToolMatcher, cope + "," + other, oldPreToolMatcher},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("HOME", dir)
			path := filepath.Join(dir, ".claude", "settings.json")
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			orig := `{"hooks":{"PreToolUse":[{"matcher":"` + c.matcher + `","hooks":[` + c.hooks + `]}]}}`
			if err := os.WriteFile(path, []byte(orig), 0o600); err != nil {
				t.Fatal(err)
			}
			if rc := runSetup(&testCard, true, false, ""); rc != 0 {
				t.Fatalf("dry run rc = %d", rc)
			}
			if b, _ := os.ReadFile(path); string(b) != orig {
				t.Fatal("a dry run changed the file")
			}
			if rc := runSetup(&testCard, false, false, ""); rc != 0 {
				t.Fatalf("rc = %d", rc)
			}
			entries := readSettings(t, path)["hooks"].(map[string]any)["PreToolUse"].([]any)
			if len(entries) != 1 {
				t.Fatalf("PreToolUse has %d entries, want 1", len(entries))
			}
			if got := entries[0].(map[string]any)["matcher"]; got != c.want {
				t.Errorf("matcher = %v, want %v", got, c.want)
			}
		})
	}
}

func TestSetupRefusesAnUnparseableSettingsFile(t *testing.T) {
	// Claude Code ignores an unparseable settings file wholesale, so a
	// half-repaired one is worse than an untouched one.
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, ".claude", "settings.json")
	broken := []byte(`{"hooks": { BROKEN`)
	if err := os.WriteFile(path, broken, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", dir)

	if rc := runSetup(&testCard, false, false, ""); rc == 0 {
		t.Error("a broken settings file was reported as success")
	}
	after, _ := os.ReadFile(path)
	if string(after) != string(broken) {
		t.Error("the broken file was modified")
	}
}

func TestSetupWritesAnAbsoluteHookCommand(t *testing.T) {
	// A bare command assumes go install's target is on PATH in whatever
	// environment the hook runs in. It often is not, and the failure is a hook
	// that silently does nothing.
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	if rc := runSetup(&testCard, false, false, ""); rc != 0 {
		t.Fatalf("rc = %d", rc)
	}
	got := readSettings(t, filepath.Join(dir, ".claude", "settings.json"))
	b, _ := json.Marshal(got["hooks"])
	var cmds []string
	for _, part := range strings.Split(string(b), `"command":"`)[1:] {
		cmds = append(cmds, part[:strings.Index(part, `"`)])
	}
	if len(cmds) == 0 {
		t.Fatal("no commands written")
	}
	for _, c := range cmds {
		if !strings.HasPrefix(c, "/") {
			t.Errorf("command %q is not absolute", c)
		}
	}
}

func TestSetupDryRunWritesNothing(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	if rc := runSetup(&testCard, true, false, ""); rc != 0 {
		t.Fatalf("rc = %d", rc)
	}
	if _, err := os.Stat(filepath.Join(dir, ".claude", "settings.json")); !os.IsNotExist(err) {
		t.Error("--dry-run wrote the settings file")
	}
}

func TestSetupWithoutDocsHookWiresOnlyTheThree(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	if rc := runSetup(&testCard, false, false, ""); rc != 0 {
		t.Fatalf("rc = %d", rc)
	}
	got := readSettings(t, filepath.Join(dir, ".claude", "settings.json"))
	hooks, _ := got["hooks"].(map[string]any)
	if _, ok := hooks["PostToolUse"]; ok {
		t.Error("--setup without --docs-hook wired PostToolUse anyway")
	}
	for _, event := range []string{"Stop", "UserPromptSubmit", "PreToolUse"} {
		if _, ok := hooks[event]; !ok {
			t.Errorf("%s missing from a plain --setup", event)
		}
	}
}

func TestSetupWithDocsHookWiresPostToolUse(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	if rc := runSetup(&testCard, false, true, ""); rc != 0 {
		t.Fatalf("rc = %d", rc)
	}
	got := readSettings(t, filepath.Join(dir, ".claude", "settings.json"))
	b, _ := json.Marshal(got["hooks"])
	if !strings.Contains(string(b), "--posttool") {
		t.Errorf("--docs-hook did not wire --posttool:\n%s", b)
	}
	if !strings.Contains(string(b), "Edit|Write") {
		t.Errorf("PostToolUse matcher missing or wrong:\n%s", b)
	}
}

func TestSetupDocsHookIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	if rc := runSetup(&testCard, false, true, ""); rc != 0 {
		t.Fatalf("first run rc = %d", rc)
	}
	path := filepath.Join(dir, ".claude", "settings.json")
	first := readSettings(t, path)
	if rc := runSetup(&testCard, false, true, ""); rc != 0 {
		t.Fatalf("second run rc = %d", rc)
	}
	second := readSettings(t, path)

	a, _ := json.Marshal(first)
	b, _ := json.Marshal(second)
	if string(a) != string(b) {
		t.Error("a second --setup --docs-hook changed the file; the hook would be doubled")
	}
}

func setupHome(t *testing.T, settings string) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	path := filepath.Join(dir, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(settings), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func hookCommands(t *testing.T, path string) []string {
	t.Helper()
	var out []string
	hooks, _ := readSettings(t, path)["hooks"].(map[string]any)
	for _, entries := range hooks {
		for _, e := range entries.([]any) {
			for _, h := range e.(map[string]any)["hooks"].([]any) {
				out = append(out, h.(map[string]any)["command"].(string))
			}
		}
	}
	return out
}

func TestSetupTreatsNullSettingsAsEmpty(t *testing.T) {
	path := setupHome(t, "null")
	if rc := runSetup(&testCard, false, false, ""); rc != 0 {
		t.Fatalf("rc = %d", rc)
	}
	if n := len(hookCommands(t, path)); n != 3 {
		t.Errorf("%d hooks wired, want 3", n)
	}
}

func TestSetupKeepsLargeNumbersExact(t *testing.T) {
	path := setupHome(t, `{"id":9007199254740993}`)
	if rc := runSetup(&testCard, false, false, ""); rc != 0 {
		t.Fatalf("rc = %d", rc)
	}
	if b, _ := os.ReadFile(path); !strings.Contains(string(b), "9007199254740993") {
		t.Errorf("the integer was rounded:\n%s", b)
	}
}

// Another tool whose path or arguments contain the name is not this binary.
func TestSetupIsNotFooledByASimilarPath(t *testing.T) {
	path := setupHome(t, `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"/opt/not-cope-gate-notes/run.sh"}]}]}}`)
	if rc := runSetup(&testCard, false, false, ""); rc != 0 {
		t.Fatalf("rc = %d", rc)
	}
	if n := len(hookCommands(t, path)); n != 4 {
		t.Errorf("%d hooks, want the other tool's plus cope's three", n)
	}
}

// The style and the gate have to come from one card, on the first --setup and
// on a later one that names a different card.
func TestSetupWiresTheHooksToItsCard(t *testing.T) {
	const byHand = "cope-gate --min-cv 0.2 --catchup"
	path := setupHome(t, `{"hooks":{"UserPromptSubmit":[{"hooks":[{"type":"command","command":"`+byHand+`"}]}]}}`)
	for _, card := range []string{" --card lecturer", " --rules '/a b/c.effigy'", ""} {
		if rc := runSetup(&testCard, false, false, card); rc != 0 {
			t.Fatalf("rc = %d", rc)
		}
		cmds := hookCommands(t, path)
		if len(cmds) != 3 {
			t.Fatalf("%d hooks, want 3: %q", len(cmds), cmds)
		}
		for _, cmd := range cmds {
			if cmd == byHand {
				continue
			}
			got := strings.TrimSuffix(cmd, " --pretool")
			if card != "" && !strings.HasSuffix(got, card) || card == "" && strings.Contains(got, " --") {
				t.Errorf("card %q: command is %q", card, cmd)
			}
		}
		if !strings.Contains(strings.Join(cmds, "\n"), byHand) {
			t.Errorf("a command edited by hand was changed: %q", cmds)
		}
	}
}

func TestCardFlagFollowsLoadCard(t *testing.T) {
	t.Setenv("COPE_CARD", "")
	if got := cardFlag("", ""); got != "" {
		t.Errorf("built-in card gave %q", got)
	}
	if got := cardFlag("", "lecturer"); got != " --card lecturer" {
		t.Errorf("got %q", got)
	}
	wd, _ := os.Getwd()
	if got := cardFlag("x.effigy", "lecturer"); got != " --rules "+shellQuote(filepath.Join(wd, "x.effigy")) {
		t.Errorf("--rules should win and be absolute, got %q", got)
	}
	t.Setenv("COPE_CARD", "laconic")
	if got := cardFlag("", ""); got != " --card laconic" {
		t.Errorf("$COPE_CARD ignored: %q", got)
	}
}

// testCard is the minimum a setup run needs: an id for the style filename.
var testCard = scan.Card{CardID: "testcard", Theme: "a test theme"}
