package main

// Turning a measured candidate into a draft pull request against cope.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// workspace is a throwaway worktree of origin/main in the state directory,
// so the user's own checkout, dirty or behind, is never touched.
type workspace struct {
	repo, dir, branch string
}

func run(dir string, env []string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("%s %s: %w\n%s", name, strings.Join(args, " "), err, out)
	}
	return string(out), nil
}

func openWorkspace(repo, stateDir string) (*workspace, error) {
	if _, err := run(repo, nil, "git", "fetch", "-q", "origin", "main"); err != nil {
		return nil, err
	}
	dir := filepath.Join(stateDir, "worktree")
	run(repo, nil, "git", "worktree", "remove", "--force", dir) // a leftover from a failed run
	if _, err := run(repo, nil, "git", "worktree", "add", "-q", "--detach", dir, "origin/main"); err != nil {
		return nil, err
	}
	return &workspace{repo: repo, dir: dir}, nil
}

func (w *workspace) close() {
	run(w.repo, nil, "git", "worktree", "remove", "--force", w.dir)
}

var ruleIDRE = regexp.MustCompile(`"([a-z_]+)":\s+true`)

// shapeIDs reads the structural rules' ids out of the Go source, which this
// module cannot import.
func (w *workspace) shapeIDs() ([]string, error) {
	b, err := os.ReadFile(filepath.Join(w.dir, "internal", "scan", "gate.go"))
	if err != nil {
		return nil, err
	}
	src := string(b)
	start := strings.Index(src, "var RuleIDs")
	if start < 0 {
		return nil, fmt.Errorf("RuleIDs not found in internal/scan/gate.go")
	}
	end := strings.Index(src[start:], "\n}")
	var ids []string
	for _, m := range ruleIDRE.FindAllStringSubmatch(src[start:start+end], -1) {
		ids = append(ids, m[1])
	}
	sort.Strings(ids)
	return ids, nil
}

// insertRule adds a warn rule as the last entry of the card's POSTPROC block.
func insertRule(card string, p proposal) (string, error) {
	open := strings.Index(card, "\nPOSTPROC[")
	if open < 0 {
		return "", fmt.Errorf("no POSTPROC block in the card")
	}
	end := strings.Index(card[open:], "\n]")
	if end < 0 {
		return "", fmt.Errorf("POSTPROC block is not closed")
	}
	end += open
	entry := fmt.Sprintf("\n  ---\n  action: warn\n  pattern: %s\n  why: %s\n  id: %s",
		p.Pattern, strings.ReplaceAll(p.Why, "\n", " "), p.ID)
	return card[:end] + entry + card[end:], nil
}

// propose commits the rule on a new branch and opens a draft PR. effigy is a
// checkout of the effigy release CI pins, which regenerates card/rules.json.
func (w *workspace) propose(p proposal, s section, m measurement, b band, rev int64, effigy string) (string, error) {
	cardPath := filepath.Join(w.dir, "card", "claude_voice.effigy")
	card, err := os.ReadFile(cardPath)
	if err != nil {
		return "", err
	}
	updated, err := insertRule(string(card), p)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(cardPath, []byte(updated), 0o644); err != nil {
		return "", err
	}
	w.branch = "follow/" + p.ID
	steps := [][]string{
		{"git", "switch", "-q", "-c", w.branch},
		{"python3", "tools/card2json.py", "card/claude_voice.effigy", "card/rules.json"},
		{"go", "test", "./..."},
		{"git", "add", "card/claude_voice.effigy", "card/rules.json"},
		{"git", "commit", "-q", "-m", fmt.Sprintf("Add %s from Wikipedia's Signs of AI writing (draft)\n\nSection %q, revision %d. %.1f per 1k replies over %d replies, %d projects.", p.ID, s.Key, rev, m.Per1k, m.Replies, m.Projects)},
		{"git", "push", "-q", "-u", "origin", w.branch},
	}
	for _, st := range steps {
		if _, err := run(w.dir, []string{"EFFIGY_PATH=" + effigy}, st[0], st[1:]...); err != nil {
			return "", err
		}
	}
	body := fmt.Sprintf(`Drafted by `+"`cope-follow`"+` from a change to [%s](%s), section **%s** (revision %d).

| | |
|---|---|
| rule | `+"`%s`"+` (warn) |
| pattern | `+"`%s`"+` |
| replies matched | %d of %d (%.1f per 1k) |
| projects | %d |
| band | %.1f to %.0f per 1k, %d+ projects |

Why, as drafted: %s

The model's reason it applies: %s

Matched examples stay on the machine that ran this, in the follow report; none are in this PR. The count says the shape is common in these replies; it does not say a reader dislikes it. A blind read (`+"`make pairs`"+`) is the test for that.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
`, page, pageURL, s.Key, rev, p.ID, p.Pattern, m.Hit, m.Replies, m.Per1k, m.Projects, b.Floor, b.Ceiling, b.Projects, p.Why, p.Reason)
	out, err := run(w.dir, nil, "gh", "pr", "create", "--draft", "--base", "main", "--head", w.branch,
		"--title", fmt.Sprintf("Draft rule %s from Signs of AI writing", p.ID), "--body", body)
	return strings.TrimSpace(out), err
}
