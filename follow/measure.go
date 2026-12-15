package main

// Counting a candidate pattern over the user's own replies, the way every
// rule in this repo was counted before it shipped.

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type reply struct {
	Project string
	Text    string
}

var (
	fenceRE  = regexp.MustCompile("(?s)```.*?```")
	inlineRE = regexp.MustCompile("`[^`\n]*`")
)

// readReplies loads assistant prose written since `since` from every
// transcript under root, code blanked as the gate blanks it.
func readReplies(root string, since time.Time) ([]reply, error) {
	files, err := filepath.Glob(filepath.Join(root, "*", "*.jsonl"))
	if err != nil {
		return nil, err
	}
	var out []reply
	for _, f := range files {
		if st, err := os.Stat(f); err != nil || st.ModTime().Before(since) {
			continue
		}
		proj := filepath.Base(filepath.Dir(f))
		fh, err := os.Open(f)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(fh)
		sc.Buffer(make([]byte, 1<<20), 64<<20)
		for sc.Scan() {
			line := sc.Bytes()
			if !strings.Contains(string(line[:min(len(line), 200)]), `"assistant"`) {
				continue
			}
			var rec struct {
				Type      string    `json:"type"`
				Timestamp time.Time `json:"timestamp"`
				Message   struct {
					Content []struct {
						Type string `json:"type"`
						Text string `json:"text"`
					} `json:"content"`
				} `json:"message"`
			}
			if json.Unmarshal(line, &rec) != nil || rec.Type != "assistant" || rec.Timestamp.Before(since) {
				continue
			}
			var b strings.Builder
			for _, c := range rec.Message.Content {
				if c.Type == "text" {
					b.WriteString(c.Text + "\n")
				}
			}
			if t := strings.TrimSpace(b.String()); t != "" {
				t = inlineRE.ReplaceAllString(fenceRE.ReplaceAllString(t, " "), " ")
				out = append(out, reply{Project: proj, Text: t})
			}
		}
		fh.Close()
	}
	return out, nil
}

type measurement struct {
	Replies  int
	Hit      int     // replies with at least one match
	Per1k    float64 // matching replies per 1,000
	Projects int
	Samples  []string // matched text with a little context; local only
}

func measure(re *regexp.Regexp, replies []reply, nSamples int) measurement {
	m := measurement{Replies: len(replies)}
	projects := map[string]bool{}
	for _, r := range replies {
		loc := re.FindStringIndex(r.Text)
		if loc == nil {
			continue
		}
		m.Hit++
		projects[r.Project] = true
		if len(m.Samples) < nSamples {
			a, b := max(0, loc[0]-80), min(len(r.Text), loc[1]+80)
			m.Samples = append(m.Samples, strings.Join(strings.Fields(r.Text[a:b]), " "))
		}
	}
	m.Projects = len(projects)
	if m.Replies > 0 {
		m.Per1k = float64(m.Hit) / float64(m.Replies) * 1000
	}
	return m
}

// band is the range a candidate must land in. The floor is ten times the
// rate at which unanchored_close was cut (0.1 per 1k replies) and sits just
// above apology, the rarest rule still shipped (0.8). The ceiling is the
// point past which a rule fires on every third reply and nobody leaves it on.
type band struct {
	Floor, Ceiling float64
	Projects       int
}

func (b band) admits(m measurement) bool {
	return m.Per1k >= b.Floor && m.Per1k <= b.Ceiling && m.Projects >= b.Projects
}
