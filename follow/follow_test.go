package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

const fixture = `Intro paragraph.
==Language and grammar==
Lead for the section.<ref>a cite</ref>
===Rule of three===
LLMs overuse the rule of three.<!-- hidden -->

'''Examples'''
{{quote frame|tiles, metals, and plastics}}
===Negative parallelisms===
Not X, but Y.
==Citations==
===Broken links===
Not watched.
==Historical indicators==
===Overuse of em dashes (2022–September 2026)===
Text.
`

func TestParse(t *testing.T) {
	secs, hist := parse(fixture)
	var keys []string
	for _, s := range secs {
		keys = append(keys, s.Key)
	}
	want := []string{"Language and grammar", "Language and grammar / Rule of three", "Language and grammar / Negative parallelisms"}
	if !reflect.DeepEqual(keys, want) {
		t.Fatalf("keys %q", keys)
	}
	if secs[1].Text != "LLMs overuse the rule of three." {
		t.Fatalf("description %q: refs, comments or examples leaked in", secs[1].Text)
	}
	if !reflect.DeepEqual(hist, []string{"Overuse of em dashes (2022–September 2026)"}) {
		t.Fatalf("historical %q", hist)
	}

	// A new example changes nothing; a new sentence of description does.
	withExample, _ := parse(strings.Replace(fixture, "{{quote frame|tiles", "{{quote frame|new example}}\n{{quote frame|tiles", 1))
	withProse, _ := parse(strings.Replace(fixture, "rule of three.", "rule of three, in lists too.", 1))
	if withExample[1].Print != secs[1].Print {
		t.Error("an added example changed the fingerprint")
	}
	if withProse[1].Print == secs[1].Print {
		t.Error("changed description kept the fingerprint")
	}
}

func TestDueWaitsAWeek(t *testing.T) {
	day := 24 * time.Hour
	t0 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	st, _ := loadState(filepath.Join(t.TempDir(), "absent.json"))
	st.Accepted["a"] = "old"
	cur := []section{{Key: "a", Print: "new"}}
	if d := st.due(cur, t0, 7*day); len(d) != 0 {
		t.Fatal("due on first sight")
	}
	// It changes again on day 3: the week restarts.
	if d := st.due([]section{{Key: "a", Print: "newer"}}, t0.Add(3*day), 7*day); len(d) != 0 {
		t.Fatal("due after a second change")
	}
	if d := st.due([]section{{Key: "a", Print: "newer"}}, t0.Add(8*day), 7*day); len(d) != 0 {
		t.Fatal("due five days after the second change")
	}
	if d := st.due([]section{{Key: "a", Print: "newer"}}, t0.Add(10*day), 7*day); len(d) != 1 {
		t.Fatal("not due a week after the last change")
	}
	// Reverting to the accepted text clears the wait.
	st.due([]section{{Key: "a", Print: "old"}}, t0.Add(11*day), 7*day)
	if _, ok := st.Pending["a"]; ok {
		t.Fatal("revert left the section pending")
	}
}

func TestInsertRule(t *testing.T) {
	card := "VOICE[\n]\nPOSTPROC[\n  action: warn\n  pattern: a\n  why: b\n  id: first\n]\n\nNEVER[\n]\n"
	got, err := insertRule(card, proposal{ID: "second", Pattern: `\bx\b`, Why: "line one\nline two"})
	if err != nil {
		t.Fatal(err)
	}
	want := "VOICE[\n]\nPOSTPROC[\n  action: warn\n  pattern: a\n  why: b\n  id: first\n  ---\n  action: warn\n  pattern: \\bx\\b\n  why: line one line two\n  id: second\n]\n\nNEVER[\n]\n"
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	if _, err := insertRule("no block here", proposal{}); err == nil {
		t.Fatal("no error for a card without POSTPROC")
	}
}

func TestReadAndMeasure(t *testing.T) {
	root := t.TempDir()
	write := func(proj, body string) {
		os.MkdirAll(filepath.Join(root, proj), 0o755)
		os.WriteFile(filepath.Join(root, proj, "s.jsonl"), []byte(body), 0o644)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	old := time.Now().AddDate(0, -3, 0).UTC().Format(time.RFC3339)
	line := func(ts, text string) string {
		return `{"type":"assistant","timestamp":"` + ts + `","message":{"content":[{"type":"text","text":"` + text + `"}]}}` + "\n"
	}
	write("p1", line(now, "fast, cheap, and easy")+line(now, "plain reply")+line(old, "red, green, and blue"))
	write("p2", line(now, "code `a, b, and c` only")+`{"type":"user","timestamp":"`+now+`","message":{"content":"x, y, and z"}}`+"\n")
	replies, err := readReplies(root, time.Now().AddDate(0, 0, -30))
	if err != nil {
		t.Fatal(err)
	}
	if len(replies) != 3 {
		t.Fatalf("read %d replies, want 3 (old turn and user turn skipped)", len(replies))
	}
	m := measure(regexp.MustCompile(`\w+, \w+, and \w+`), replies, 5)
	if m.Hit != 1 || m.Projects != 1 || len(m.Samples) != 1 {
		t.Fatalf("measure %+v: code spans must be blanked", m)
	}
	b := band{Floor: 1, Ceiling: 333, Projects: 3}
	if b.admits(m) {
		t.Fatal("one project admitted")
	}
	if !b.admits(measurement{Per1k: 5, Projects: 3}) || b.admits(measurement{Per1k: 400, Projects: 9}) || b.admits(measurement{Per1k: 0.5, Projects: 9}) {
		t.Fatal("band edges wrong")
	}
}

func TestFetch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") != page || !strings.Contains(r.UserAgent(), "cope-follow") {
			http.Error(w, "bad", http.StatusBadRequest)
			return
		}
		w.Write([]byte(`{"parse":{"revid":5,"wikitext":"==Style==\nSomething."}}`))
	}))
	defer srv.Close()
	rev, err := fetch(context.Background(), srv.Client(), srv.URL)
	if err != nil || rev.ID != 5 {
		t.Fatalf("fetch %+v %v", rev, err)
	}
}

func TestExistingRulesAndHistoricalDiff(t *testing.T) {
	cat, err := existingRules([]byte(`{"rules":[{"id":"flip","why":"the flip"}]}`), []string{"echoed_heading"})
	if err != nil || !strings.Contains(cat, "- flip: the flip") || !strings.Contains(cat, "- echoed_heading (structural") {
		t.Fatalf("catalogue %q %v", cat, err)
	}
	if got := newHeadings([]string{"a"}, []string{"a", "b"}); !reflect.DeepEqual(got, []string{"b"}) {
		t.Fatalf("newHeadings %q", got)
	}
}
