package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// optIn creates an empty .cope-docs-card at dir, the opt-in a real project
// would leave to take the default card rather than name one of its own.
func optIn(t *testing.T, dir string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, ".cope-docs-card"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
}

// runPostToolOn writes text to a real file (the hook reads the file back off
// disk, not tool_input, since Edit's tool_input carries only the changed
// fragment) and feeds one PostToolUse payload through the entry.
func runPostToolOn(t *testing.T, dir, toolName, relPath, text string, logPath string) string {
	t.Helper()
	full := filepath.Join(dir, relPath)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}

	payload := map[string]any{
		"session_id": "abc",
		"cwd":        dir,
		"tool_name":  toolName,
		"tool_input": map[string]any{"file_path": full},
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}

	in, err := os.CreateTemp(t.TempDir(), "stdin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := in.Write(raw); err != nil {
		t.Fatal(err)
	}
	if _, err := in.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	out, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatal(err)
	}

	oldIn, oldOut := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = in, out
	defer func() { os.Stdin, os.Stdout = oldIn, oldOut }()
	runPostTool(&testCard, 0.35, logPath)

	if _, err := out.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(out.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The labelled opening is the fixture throughout, matching pretool_test.go:
// a noun phrase standing where a sentence belongs, which no lane drops.
const labelledDoc = "Row loss on cursor reset. The sync drops every row written after the " +
	"upstream cursor rewinds, because the batch commits before the cursor " +
	"advances and the next poll starts from the stale position."

func TestPostToolIgnoresAProjectThatNeverOptedIn(t *testing.T) {
	dir := t.TempDir()
	if got := runPostToolOn(t, dir, "Write", "NOTES.md", labelledDoc, ""); got != "" {
		t.Errorf("scored a project with no .cope-docs-card:\n%s", got)
	}
}

func TestPostToolWarnsOnAMarkdownFile(t *testing.T) {
	dir := t.TempDir()
	optIn(t, dir)
	got := runPostToolOn(t, dir, "Write", "NOTES.md", labelledDoc, "")
	if got == "" {
		t.Fatal("scored nothing on prose that fails labelled_opening")
	}

	var out postToolOutput
	if err := json.Unmarshal([]byte(got), &out); err != nil {
		t.Fatalf("output does not parse: %v\n%s", err, got)
	}
	if out.HookSpecificOutput.HookEventName != "PostToolUse" {
		t.Errorf("wrong event name: %q", out.HookSpecificOutput.HookEventName)
	}
	if !strings.Contains(out.HookSpecificOutput.AdditionalContext, "labelled_opening") {
		t.Errorf("context does not name the rule that fired:\n%s", out.HookSpecificOutput.AdditionalContext)
	}
	if !strings.Contains(out.HookSpecificOutput.AdditionalContext, "NOTES.md") {
		t.Errorf("context does not name the file it scored:\n%s", out.HookSpecificOutput.AdditionalContext)
	}
	if strings.Contains(got, "permissionDecision") {
		t.Errorf("PostToolUse emitted a permission decision — this entry warns only:\n%s", got)
	}
}

func TestPostToolIgnoresNonMarkdownFiles(t *testing.T) {
	dir := t.TempDir()
	optIn(t, dir)
	if got := runPostToolOn(t, dir, "Write", "notes.go", labelledDoc, ""); got != "" {
		t.Errorf("scored a file outside .md:\n%s", got)
	}
}

func TestPostToolIgnoresToolsItDoesNotCover(t *testing.T) {
	dir := t.TempDir()
	optIn(t, dir)
	if got := runPostToolOn(t, dir, "Bash", "NOTES.md", labelledDoc, ""); got != "" {
		t.Errorf("scored a tool outside the covered set:\n%s", got)
	}
}

func TestPostToolSaysNothingOnCleanProse(t *testing.T) {
	dir := t.TempDir()
	optIn(t, dir)
	clean := "Reverted the cursor change. The staging replica is back to a clean sync."
	if got := runPostToolOn(t, dir, "Edit", "NOTES.md", clean, ""); got != "" {
		t.Errorf("added context with nothing to say:\n%s", got)
	}
}

// The ending rules are dropped here and nowhere else, same as pretool.go's own
// external-lane test: a document that names an open problem and stops is a
// document doing its job.
func TestPostToolScoresInTheExternalLane(t *testing.T) {
	dir := t.TempDir()
	optIn(t, dir)
	dangling := "Rebased onto main and reran the suite, four packages green.\n\n" +
		"The stale fixture in scan_test.go is still unresolved. I left it alone " +
		"because it passes and nothing in this run touched that path."
	got := runPostToolOn(t, dir, "Write", "NOTES.md", dangling, "")
	if strings.Contains(got, "dangling_end") {
		t.Errorf("flagged an ending in prose with no reader to answer it:\n%s", got)
	}
}

func TestPostToolLogsWhatItFound(t *testing.T) {
	dir := t.TempDir()
	optIn(t, dir)
	logPath := filepath.Join(t.TempDir(), "violations.jsonl")
	runPostToolOn(t, dir, "Write", "NOTES.md", labelledDoc, logPath)

	b, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("nothing logged: %v", err)
	}
	if !strings.Contains(string(b), "NOTES.md") {
		t.Errorf("log record does not name the file:\n%s", b)
	}
}

func TestPostToolFailsOpen(t *testing.T) {
	dir := t.TempDir()
	optIn(t, dir) // so "file does not exist" fails for its own reason, not for lack of opt-in
	for name, payload := range map[string]map[string]any{
		"no tool_input":         {"tool_name": "Write", "cwd": dir},
		"file_path is not text": {"tool_name": "Write", "cwd": dir, "tool_input": map[string]any{"file_path": 42}},
		"no tool name":          {"cwd": dir, "tool_input": map[string]any{"file_path": filepath.Join(dir, "x.md")}},
		"file does not exist":   {"tool_name": "Write", "cwd": dir, "tool_input": map[string]any{"file_path": filepath.Join(dir, "gone.md")}},
	} {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		in, err := os.CreateTemp(t.TempDir(), "stdin")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := in.Write(raw); err != nil {
			t.Fatal(err)
		}
		if _, err := in.Seek(0, 0); err != nil {
			t.Fatal(err)
		}
		out, err := os.CreateTemp(t.TempDir(), "stdout")
		if err != nil {
			t.Fatal(err)
		}
		oldIn, oldOut := os.Stdin, os.Stdout
		os.Stdin, os.Stdout = in, out
		runPostTool(&testCard, 0.35, "")
		os.Stdin, os.Stdout = oldIn, oldOut

		if _, err := out.Seek(0, 0); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(out.Name())
		if err != nil {
			t.Fatal(err)
		}
		if len(b) != 0 {
			t.Errorf("%s: expected silence, got:\n%s", name, b)
		}
	}
}

func TestPostToolMatcherCoversExactlyWhatItScores(t *testing.T) {
	got := strings.Split(docsHookMatcher(), "|")
	if len(got) != len(docsHookTools) {
		t.Fatalf("matcher names %d tools, the entry scores %d", len(got), len(docsHookTools))
	}
	for _, name := range got {
		if !docsHookTools[name] {
			t.Errorf("matcher names %q, which runPostTool would ignore", name)
		}
	}
}

func TestResolveDocsCardSkipsAProjectWithNoOverrideFile(t *testing.T) {
	dir := t.TempDir()
	if got := resolveDocsCard(dir, &testCard); got != nil {
		t.Errorf("no .cope-docs-card should skip the project, got %v", got)
	}
}

func TestResolveDocsCardSkipsWithNoCwd(t *testing.T) {
	if got := resolveDocsCard("", &testCard); got != nil {
		t.Errorf("no cwd at all should skip, got %v", got)
	}
}

func TestResolveDocsCardEmptyFileOptsInWithTheDefault(t *testing.T) {
	dir := t.TempDir()
	optIn(t, dir)
	if got := resolveDocsCard(dir, &testCard); got != &testCard {
		t.Error("an empty .cope-docs-card should opt in with the caller's default card")
	}
}

func TestResolveDocsCardOffSkipsTheProject(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".cope-docs-card"), []byte("off\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := resolveDocsCard(dir, &testCard); got != nil {
		t.Errorf("\"off\" should skip the project, got %v", got)
	}
}

func TestResolveDocsCardOffEndToEnd(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".cope-docs-card"), []byte("off"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := runPostToolOn(t, dir, "Write", "NOTES.md", labelledDoc, ""); got != "" {
		t.Errorf("project paused with .cope-docs-card=off but was still scored:\n%s", got)
	}
}

func TestResolveDocsCardFallsBackOnAnUnresolvableName(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".cope-docs-card"), []byte("no-such-card\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := resolveDocsCard(dir, &testCard); got != &testCard {
		t.Error("an unresolvable name should fall back to the caller's default, not fail closed")
	}
}

func TestDisplayPathShortensToProjectRelative(t *testing.T) {
	dir := t.TempDir()
	full := filepath.Join(dir, "docs", "NOTES.md")
	if got, want := displayPath(full, dir), filepath.Join("docs", "NOTES.md"); got != want {
		t.Errorf("displayPath = %q, want %q", got, want)
	}
	if got := displayPath("/elsewhere/NOTES.md", dir); got != "/elsewhere/NOTES.md" {
		t.Errorf("a path outside cwd should print in full, got %q", got)
	}
	if got := displayPath("/elsewhere/NOTES.md", ""); got != "/elsewhere/NOTES.md" {
		t.Errorf("no cwd should print the path unchanged, got %q", got)
	}
}
