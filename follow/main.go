// cope-follow watches Wikipedia's "Signs of AI writing" for changes to the
// sections that describe how prose is built, and turns a change into a
// measured draft rule.
//
// cope took three rules from that page in v0.7.0 and cut a fourth on its
// measured rate (MEASUREMENTS.md, "Three rules from somebody else's list").
// This repeats that procedure whenever the page changes, so the page stays a
// candidate pool rather than a specification:
//
//  1. Fetch the page weekly and fingerprint each watched section's
//     description, ignoring its examples.
//  2. A section whose new text has held for a week goes to a model, which
//     says whether it describes a clause-level shape no rule covers and, if
//     so, drafts one RE2 pattern.
//  3. The pattern is counted over the user's own replies. Only one that lands
//     in the band cope's shipped rules occupy becomes a draft pull request;
//     everything else is recorded in the local report.
//
// Headings that move under "Historical indicators" are listed in the report,
// as a cue to re-measure any rule that targets them.
//
// The first run records the page as it stands and drafts nothing: the
// existing sections were already read for v0.7.0.
//
//	cope-follow                 # weekly, from the systemd timer in contrib/
//	cope-follow -dry-run        # draft and measure, open nothing, save nothing
//
// Needs ANTHROPIC_API_KEY only in a week where a section changed.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
)

type pending struct {
	Print string    `json:"print"`
	Since time.Time `json:"since"`
}

type state struct {
	Revision   int64              `json:"revision"`
	Accepted   map[string]string  `json:"accepted"` // section -> fingerprint already read
	Pending    map[string]pending `json:"pending"`  // section -> new fingerprint, waiting out its week
	Historical []string           `json:"historical"`
}

func loadState(path string) (*state, error) {
	st := &state{}
	b, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	if err == nil {
		if err := json.Unmarshal(b, st); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	}
	if st.Accepted == nil {
		st.Accepted = map[string]string{}
	}
	if st.Pending == nil {
		st.Pending = map[string]pending{}
	}
	return st, nil
}

func (s *state) save(path string) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".tmp", append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

// due updates the waiting list and returns the sections whose new text has
// held for minAge. A section that changes again restarts its week.
func (s *state) due(secs []section, now time.Time, minAge time.Duration) []section {
	var out []section
	for _, sec := range secs {
		if s.Accepted[sec.Key] == sec.Print {
			delete(s.Pending, sec.Key)
			continue
		}
		p, ok := s.Pending[sec.Key]
		switch {
		case !ok || p.Print != sec.Print:
			s.Pending[sec.Key] = pending{Print: sec.Print, Since: now}
		case now.Sub(p.Since) >= minAge:
			out = append(out, sec)
		}
	}
	return out
}

func newHeadings(old, cur []string) []string {
	seen := map[string]bool{}
	for _, h := range old {
		seen[h] = true
	}
	var out []string
	for _, h := range cur {
		if !seen[h] {
			out = append(out, h)
		}
	}
	return out
}

func stateDir() (string, error) {
	base := os.Getenv("XDG_STATE_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".local", "state")
	}
	dir := filepath.Join(base, "cope", "follow")
	return dir, os.MkdirAll(dir, 0o755)
}

func main() {
	home, _ := os.UserHomeDir()
	var (
		repo   = flag.String("repo", os.Getenv("COPE_REPO"), "a clone of cope with push access (default $COPE_REPO); only a temporary worktree of origin/main is changed")
		root   = flag.String("transcripts", filepath.Join(home, ".claude", "projects"), "transcript root to measure against")
		days   = flag.Int("days", 30, "how far back to measure")
		minAge = flag.Duration("min-age", 7*24*time.Hour, "how long a section's new text must hold before it is read")
		api    = flag.String("api", defaultAPI, "MediaWiki action API")
		dryRun = flag.Bool("dry-run", false, "draft and measure; open no PR and save no state (the report is still written)")
	)
	flag.Parse()
	if *repo == "" && !*dryRun {
		fmt.Fprintln(os.Stderr, "cope-follow: set -repo or COPE_REPO to a clone of cope you can push to")
		os.Exit(2)
	}
	if err := follow(*repo, *root, *api, *days, *minAge, *dryRun); err != nil {
		fmt.Fprintln(os.Stderr, "cope-follow:", err)
		os.Exit(1)
	}
}

func follow(repo, root, api string, days int, minAge time.Duration, dryRun bool) error {
	dir, err := stateDir()
	if err != nil {
		return err
	}
	statePath := filepath.Join(dir, "state.json")
	st, err := loadState(statePath)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	rev, err := fetch(ctx, &http.Client{Timeout: time.Minute}, api)
	if err != nil {
		return err
	}
	secs, hist := parse(rev.Wikitext)
	if len(secs) == 0 {
		return fmt.Errorf("revision %d: no watched sections found; the page layout may have changed", rev.ID)
	}
	now := time.Now().UTC()
	rep := &report{path: filepath.Join(dir, "report.md"), rev: rev.ID, now: now}

	if len(st.Accepted) == 0 {
		for _, s := range secs {
			st.Accepted[s.Key] = s.Print
		}
		st.Revision, st.Historical = rev.ID, hist
		fmt.Printf("first run: recorded %d sections and %d historical headings at revision %d; nothing drafted\n", len(secs), len(hist), rev.ID)
		if dryRun {
			return nil
		}
		return st.save(statePath)
	}

	for _, h := range newHeadings(st.Historical, hist) {
		rep.add(fmt.Sprintf("Moved to historical: %q. Re-measure any rule that targets it.", h))
	}
	st.Historical = hist
	due := st.due(secs, now, minAge)
	fmt.Printf("revision %d: %d watched sections, %d changed and waiting, %d due\n", rev.ID, len(secs), len(st.Pending)-len(due), len(due))

	if len(due) > 0 {
		if os.Getenv("ANTHROPIC_API_KEY") == "" {
			rep.add(fmt.Sprintf("%d section(s) due but ANTHROPIC_API_KEY is unset; they stay due for next run.", len(due)))
		} else if err := readDue(ctx, repo, root, dir, days, due, st, rep, rev.ID, now, dryRun); err != nil {
			rep.add("Run failed: " + err.Error())
			fmt.Fprintln(os.Stderr, "cope-follow:", err)
		}
	}
	st.Revision = rev.ID
	if err := rep.flush(); err != nil {
		return err
	}
	if dryRun {
		return nil
	}
	return st.save(statePath)
}

func readDue(ctx context.Context, repo, root, dir string, days int, due []section, st *state, rep *report, rev int64, now time.Time, dryRun bool) error {
	ws, err := openWorkspace(repo, dir)
	if err != nil {
		return err
	}
	defer ws.close()
	rulesJSON, err := os.ReadFile(filepath.Join(ws.dir, "card", "rules.json"))
	if err != nil {
		return err
	}
	ids, err := ws.shapeIDs()
	if err != nil {
		return err
	}
	catalogue, err := existingRules(rulesJSON, ids)
	if err != nil {
		return err
	}
	b := band{Floor: 1.0, Ceiling: 333, Projects: 3}
	client := anthropic.NewClient()
	var replies []reply
	for _, s := range due {
		p, usage, err := draft(ctx, client, catalogue, s)
		if err != nil {
			rep.add(fmt.Sprintf("Section %q: draft failed, stays due: %v", s.Key, err))
			continue
		}
		st.Accepted[s.Key] = s.Print
		delete(st.Pending, s.Key)
		head := fmt.Sprintf("Section %q (%d input, %d cached, %d output tokens):", s.Key,
			usage.InputTokens, usage.CacheReadInputTokens, usage.OutputTokens)
		if !p.Applies {
			rep.add(fmt.Sprintf("%s no rule. %s", head, p.Reason))
			continue
		}
		re, err := regexp.Compile(p.Pattern)
		if err != nil {
			rep.add(fmt.Sprintf("%s drafted `%s` but the pattern does not compile: %v", head, p.ID, err))
			continue
		}
		if replies == nil {
			if replies, err = readReplies(root, now.AddDate(0, 0, -days)); err != nil {
				return err
			}
		}
		m := measure(re, replies, 8)
		verdict := "outside the band, not proposed"
		if b.admits(m) {
			verdict = "in the band"
			if !dryRun {
				url, err := ws.propose(p, s, m, b, rev, effigyCheckout(ws, dir))
				if err != nil {
					verdict += "; PR failed: " + err.Error()
				} else {
					verdict += "; draft PR " + url
				}
			}
		}
		var samples strings.Builder
		for _, x := range m.Samples {
			samples.WriteString("\n    > " + x)
		}
		rep.add(fmt.Sprintf("%s `%s` = `%s`\n  %d of %d replies (%.1f per 1k), %d projects: %s\n  why: %s\n  reason: %s%s",
			head, p.ID, p.Pattern, m.Hit, m.Replies, m.Per1k, m.Projects, verdict, p.Why, p.Reason, samples.String()))
	}
	return nil
}

var effigyRefRE = regexp.MustCompile(`repository: justinstimatze/effigy[\s\S]*?ref: (v[0-9.]+)`)

// effigyCheckout returns a clone of the effigy release CI pins, so the
// regenerated rules.json matches what CI regenerates.
func effigyCheckout(ws *workspace, dir string) string {
	ref := "v0.7.1"
	if b, err := os.ReadFile(filepath.Join(ws.dir, ".github", "workflows", "ci.yml")); err == nil {
		if m := effigyRefRE.FindSubmatch(b); m != nil {
			ref = string(m[1])
		}
	}
	path := filepath.Join(dir, "effigy-"+ref)
	if _, err := os.Stat(path); err != nil {
		run(dir, nil, "git", "clone", "-q", "--depth", "1", "--branch", ref, "https://github.com/justinstimatze/effigy", path)
	}
	return path
}

// report appends one dated block per run to a local markdown file. It holds
// matched text from the user's own transcripts, so it never leaves the
// machine.
type report struct {
	path  string
	rev   int64
	now   time.Time
	lines []string
}

func (r *report) add(s string) {
	fmt.Println(s)
	r.lines = append(r.lines, "- "+s)
}

func (r *report) flush() error {
	if len(r.lines) == 0 {
		return nil
	}
	f, err := os.OpenFile(r.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	fmt.Fprintf(f, "\n## %s, revision %d\n\n%s\n", r.now.Format("2006-01-02"), r.rev, strings.Join(r.lines, "\n"))
	return f.Close()
}
