package main

// Asking a model whether a changed section describes a shape cope could
// check, and for a pattern if it does.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
)

const model = "claude-opus-5-5"

const draftInstruction = `cope is a prose checker for an AI coding assistant's replies in a terminal. Each of its rules is a Go (RE2) regular expression over one reply, with code spans blanked, and it flags a shape: where a sentence sits, what it repeats, how a clause is built. It does not ban words or phrases (a separate tool measures vocabulary against a baseline), and it does not police formatting such as em dashes, bold, bullets, emoji, title case or quotation marks, which were measured and declined.

You will get one section of Wikipedia's "Signs of AI writing", a field guide to text chatbots write on Wikipedia, plus the rules cope already has. Decide whether the section describes a sentence- or clause-level shape that (a) can appear in a terminal reply about software work, (b) no existing rule already covers, and (c) one RE2 pattern can find with few false matches. If any of the three fails, set applies to false and say which in reason.

If it applies, write the pattern. RE2 has no lookaround and no backreferences. Prefer a narrow pattern that misses some cases to a broad one that matches ordinary prose. The id is snake_case and new. The why says what the shape does to a reader and how to fix it, in one or two plain sentences.`

type proposal struct {
	Applies bool   `json:"applies"`
	Reason  string `json:"reason"`
	ID      string `json:"id"`
	Pattern string `json:"pattern"`
	Why     string `json:"why"`
}

// proposalSchema constrains the reply. Opus 5.5 rejects a forced tool_choice,
// so the shape is enforced through output_config.format instead.
var proposalSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"applies": map[string]any{"type": "boolean"},
		"reason":  map[string]any{"type": "string", "description": "one sentence"},
		"id":      map[string]any{"type": "string", "description": "snake_case; empty when applies is false"},
		"pattern": map[string]any{"type": "string", "description": "RE2 pattern; empty when applies is false"},
		"why":     map[string]any{"type": "string", "description": "empty when applies is false"},
	},
	"required":             []string{"applies", "reason", "id", "pattern", "why"},
	"additionalProperties": false,
}

// existingRules renders the rule catalogue the model must not duplicate.
func existingRules(rulesJSON []byte, shapeIDs []string) (string, error) {
	var card struct {
		Rules []struct{ ID, Why string } `json:"rules"`
	}
	if err := json.Unmarshal(rulesJSON, &card); err != nil {
		return "", err
	}
	var b strings.Builder
	for _, r := range card.Rules {
		fmt.Fprintf(&b, "- %s: %s\n", r.ID, r.Why)
	}
	for _, id := range shapeIDs {
		fmt.Fprintf(&b, "- %s (structural, in Go)\n", id)
	}
	return b.String(), nil
}

func draft(ctx context.Context, client anthropic.Client, catalogue string, s section) (proposal, anthropic.Usage, error) {
	// The instruction and the catalogue are the same for every section in a
	// run, and the catalogue is the long part: the marker on it means a week
	// with several changed sections pays for that prefix once.
	system := []anthropic.TextBlockParam{
		{Text: draftInstruction},
		{Text: "Rules cope already has:\n\n" + catalogue, CacheControl: anthropic.NewCacheControlEphemeralParam()},
	}
	ask := fmt.Sprintf("Section %q of %s:\n\n%s", s.Key, pageURL, s.Text)
	var (
		resp *anthropic.Message
		err  error
	)
	for attempt := 0; ; attempt++ {
		resp, err = client.Messages.New(ctx, anthropic.MessageNewParams{
			Model:     model,
			MaxTokens: 4096,
			System:    system,
			OutputConfig: anthropic.OutputConfigParam{
				Format: anthropic.JSONOutputFormatParam{Schema: proposalSchema},
			},
			Messages: []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(ask))},
		})
		if err == nil {
			break
		}
		var apiErr *anthropic.Error
		if attempt == 4 || !errors.As(err, &apiErr) || (apiErr.StatusCode != 529 && apiErr.StatusCode != 429 && apiErr.StatusCode < 500) {
			return proposal{}, anthropic.Usage{}, err
		}
		time.Sleep(time.Duration(1<<attempt) * 2 * time.Second)
	}
	var out strings.Builder
	for _, b := range resp.Content {
		if t, ok := b.AsAny().(anthropic.TextBlock); ok {
			out.WriteString(t.Text)
		}
	}
	if strings.TrimSpace(out.String()) == "" {
		return proposal{}, resp.Usage, fmt.Errorf("no answer (stop_reason %s)", resp.StopReason)
	}
	var p proposal
	if err := json.Unmarshal([]byte(out.String()), &p); err != nil {
		return proposal{}, resp.Usage, fmt.Errorf("answer is not the schema: %w", err)
	}
	return p, resp.Usage, nil
}
