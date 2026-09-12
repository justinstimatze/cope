package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/justinstimatze/cope/internal/scan"
)

// writeTemp is a one-line fixture writer, since every test below needs a
// real path on disk: --check reads files, not strings.
func writeTemp(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// A comma-separated --check is the whole feature: one command over several
// files instead of a shell loop re-parsing prose output. Both the report
// header and the per-file exit-worthy content have to show up for each one.
func TestRunCheckSweepsACommaSeparatedList(t *testing.T) {
	c := embeddedCard(t)
	dir := t.TempDir()
	labelled := "The audit half. Everything past the label is the paragraph unpacking " +
		"what the label just named, which is the shape the rule was written to catch."
	clean := "This paragraph never opens with a short unpacked label at all. It simply " +
		"states its point in a full sentence and moves on to the next one."
	a := writeTemp(t, dir, "a.md", labelled)
	b := writeTemp(t, dir, "b.md", clean)

	out := capture(t, func() { runCheck(c, []string{a, b}, 0.35, "", "", false) })
	if !strings.Contains(out, a+":") || !strings.Contains(out, "labelled_opening") {
		t.Errorf("sweep missed the violation in the first file: %q", out)
	}
	if !strings.Contains(out, b+": clean") {
		t.Errorf("sweep should report the second file clean, got %q", out)
	}
}

// --json's whole point is a shape a program can branch on without parsing
// English, one object per file, in the order given.
func TestRunCheckJSONEmitsOneObjectPerFile(t *testing.T) {
	c := embeddedCard(t)
	dir := t.TempDir()
	labelled := "The audit half. Everything past the label is the paragraph unpacking " +
		"what the label just named, which is the shape the rule was written to catch."
	clean := "This paragraph never opens with a short unpacked label at all. It simply " +
		"states its point in a full sentence and moves on to the next one."
	a := writeTemp(t, dir, "a.md", labelled)
	b := writeTemp(t, dir, "b.md", clean)

	out := capture(t, func() { runCheck(c, []string{a, b}, 0.35, "", "", true) })
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 {
		t.Fatalf("want one JSON line per file, got %d: %q", len(lines), out)
	}
	var first checkResult
	if err := json.Unmarshal([]byte(lines[0]), &first); err != nil {
		t.Fatalf("line 1 did not parse as JSON: %v (%q)", err, lines[0])
	}
	if first.Path != a || first.Clean {
		t.Errorf("first line should be %s, dirty: %+v", a, first)
	}
	if len(first.Violations) == 0 || first.Violations[0].RuleID != "labelled_opening" {
		t.Errorf("first line missing the labelled_opening violation: %+v", first)
	}
	var second checkResult
	if err := json.Unmarshal([]byte(lines[1]), &second); err != nil {
		t.Fatalf("line 2 did not parse as JSON: %v (%q)", err, lines[1])
	}
	if second.Path != b || !second.Clean || len(second.Violations) != 0 {
		t.Errorf("second line should be %s, clean: %+v", b, second)
	}
}

// The genre gap this closes: a reference document's own closing section is
// real content, not a reply's recap, and short_close's word ceiling should
// not survive into the lane built for prose that leaves the conversation.
func TestRunCheckExternalLaneDropsShortCloseThroughTheCLI(t *testing.T) {
	c := embeddedCard(t)
	dir := t.TempDir()
	longClose := "Reading the config on startup was the open question from the last review.\n\n" +
		"This closing section states real, standalone content well past the chat-reply " +
		"ceiling on purpose, the way a document's last section works rather than a " +
		"bloated recap of a turn nobody had. A reference document's ending names what " +
		"is still open, points at the file that would settle it, and stops there, which " +
		"is ordinary practice for a spec or a changelog and would read as padding only " +
		"if it were recapping a reply instead of closing a section."
	p := writeTemp(t, dir, "doc.md", longClose)

	interactive := capture(t, func() { runCheck(c, []string{p}, 0.35, "", "", true) })
	var withDefault checkResult
	if err := json.Unmarshal([]byte(strings.TrimSpace(interactive)), &withDefault); err != nil {
		t.Fatalf("interactive line did not parse: %v", err)
	}
	if !hasRule(withDefault.Violations, "short_close") {
		t.Fatalf("fixture no longer trips short_close in the interactive lane: %+v", withDefault)
	}

	external := capture(t, func() { runCheck(c, []string{p}, 0.35, "", "external", true) })
	var withExternal checkResult
	if err := json.Unmarshal([]byte(strings.TrimSpace(external)), &withExternal); err != nil {
		t.Fatalf("external line did not parse: %v", err)
	}
	if hasRule(withExternal.Violations, "short_close") {
		t.Errorf("--check-lane external kept short_close: %+v", withExternal)
	}
}

func hasRule(vs []scan.Violation, id string) bool {
	for _, v := range vs {
		if v.RuleID == id {
			return true
		}
	}
	return false
}
