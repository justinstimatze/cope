package main

// Reading Wikipedia's "Signs of AI writing" and noticing when a section that
// could carry a shape rule has changed.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

const (
	page       = "Wikipedia:Signs_of_AI_writing"
	pageURL    = "https://en.wikipedia.org/wiki/Wikipedia:Signs_of_AI_writing"
	defaultAPI = "https://en.wikipedia.org/w/api.php"
	userAgent  = "cope-follow (+https://github.com/justinstimatze/cope)"
)

// watched are the top-level sections whose subsections describe how prose is
// built. The rest of the page is about citations, markup, edit summaries and
// talk pages, which a reply in a terminal never has, and formatting signs
// were declined on measurement (MEASUREMENTS.md, "Three rules from somebody
// else's list").
var watched = map[string]bool{
	"Language and grammar":                true,
	"Style":                               true,
	"Communication intended for the user": true,
}

const historical = "Historical indicators"

type revision struct {
	ID       int64
	Wikitext string
}

func fetch(ctx context.Context, client *http.Client, api string) (revision, error) {
	q := url.Values{
		"action": {"parse"}, "page": {page}, "prop": {"wikitext|revid"},
		"format": {"json"}, "formatversion": {"2"}, "redirects": {"1"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, api+"?"+q.Encode(), nil)
	if err != nil {
		return revision{}, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return revision{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return revision{}, fmt.Errorf("fetch %s: HTTP %d", page, resp.StatusCode)
	}
	var body struct {
		Error *struct{ Code, Info string } `json:"error"`
		Parse struct {
			RevID    int64  `json:"revid"`
			Wikitext string `json:"wikitext"`
		} `json:"parse"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&body); err != nil {
		return revision{}, fmt.Errorf("fetch %s: %w", page, err)
	}
	if body.Error != nil {
		return revision{}, fmt.Errorf("fetch %s: %s: %s", page, body.Error.Code, body.Error.Info)
	}
	if body.Parse.RevID == 0 || body.Parse.Wikitext == "" {
		return revision{}, fmt.Errorf("fetch %s: empty response", page)
	}
	return revision{ID: body.Parse.RevID, Wikitext: body.Parse.Wikitext}, nil
}

// A section is one watched heading's description: the prose above its
// examples. Examples are added most weeks and say nothing new about the
// shape, so they are left out of the fingerprint.
type section struct {
	Key   string // "Language and grammar / Rule of three"
	Text  string // description, refs and comments stripped
	Print string // sha256 of Text
}

var (
	headingRE = regexp.MustCompile(`^(={2,6})\s*(.*?)\s*={2,6}\s*$`)
	refRE     = regexp.MustCompile(`(?s)<ref[^>]*/>|<ref[^>]*>.*?</ref>|<!--.*?-->`)
)

// parse splits the page into watched sections and lists the headings under
// "Historical indicators".
func parse(wikitext string) (secs []section, hist []string) {
	var top, sub string
	var buf strings.Builder
	inExamples := false
	flush := func() {
		if watched[top] {
			t := strings.Join(strings.Fields(refRE.ReplaceAllString(buf.String(), "")), " ")
			if t != "" {
				key := top
				if sub != "" {
					key += " / " + sub
				}
				sum := sha256.Sum256([]byte(t))
				secs = append(secs, section{Key: key, Text: t, Print: hex.EncodeToString(sum[:8])})
			}
		}
		buf.Reset()
		inExamples = false
	}
	for _, line := range strings.Split(wikitext, "\n") {
		if m := headingRE.FindStringSubmatch(line); m != nil {
			flush()
			if len(m[1]) == 2 {
				top, sub = m[2], ""
			} else {
				sub = m[2]
				if top == historical {
					hist = append(hist, m[2])
				}
			}
			continue
		}
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "'''Example") || strings.HasPrefix(t, "{{quote frame") {
			inExamples = true
		}
		if !inExamples {
			buf.WriteString(line + "\n")
		}
	}
	flush()
	return secs, hist
}
