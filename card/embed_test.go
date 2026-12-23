package card

import (
	"encoding/json"
	"testing"
)

func TestShippedCardTranslates(t *testing.T) {
	var c struct {
		CardID string            `json:"card_id"`
		Rules  []json.RawMessage `json:"rules"`
	}
	if err := json.Unmarshal(RulesJSON, &c); err != nil {
		t.Fatal(err)
	}
	if c.CardID != "claude_compact" || len(c.Rules) == 0 {
		t.Fatalf("card_id %q with %d rules", c.CardID, len(c.Rules))
	}
}
