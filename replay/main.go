// cope-replay builds blind tests of a card out of real prompts from past
// transcripts: -pairs asks a reader which of two replies reads better, and
// -discriminate asks which carries a named voice. See README.md.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
)

const model = "claude-opus-5"

// framing tells the model what setting it is writing in. Without it the
// replayed context reads as a transcript to comment on rather than a
// conversation to continue, and the prose comes out in the wrong register.
const framing = `You are Claude Code, Anthropic's official CLI for Claude, in an interactive session with a software engineer. What follows is the conversation so far. Reply to the final message as you normally would.`

func main() {
	var (
		historyN = flag.Int("history", 6, "messages of prior conversation to carry")
		gate     = flag.String("gate", "cope-gate", "path to the cope-gate binary")
		maxTok   = flag.Int64("max-tokens", 8000, "output ceiling; thinking counts against it")
		dryRun   = flag.Bool("dry-run", false, "assemble every request and report size, without calling")
		conc     = flag.Int("concurrency", 3, "requests in flight")

		pairsMode   = flag.Bool("pairs", false, "generate a blind pairwise preference test instead of scoring")
		transcripts = flag.String("transcripts", "", "glob of transcripts to draw cases from (-pairs)")
		nTest       = flag.Int("test-pairs", 20, "pairs of card vs CLAUDE.md (-pairs)")
		nControl    = flag.Int("control-pairs", 10, "pairs of card vs bare framing, the positive control (-pairs)")
		seed        = flag.Int("seed", 1, "shuffle seed, so a run is reproducible (-pairs)")
		maxFiles    = flag.Int("max-files", 40, "transcripts to read cases from, after shuffling (-pairs)")
		outDir      = flag.String("outdir", "pairs", "where to write pairs.html and pairs.json (-pairs)")
		repageFrom  = flag.String("repage", "", "rebuild pairs.html from an existing pairs.json, without calling the API")
		appendTo    = flag.Bool("append", false, "merge this run into the pairs.json already in -outdir (-pairs)")
		exclude     = flag.String("exclude", "", "comma-separated pairs.json paths whose prompts this run must not re-sample (-pairs)")
		rules       = flag.String("rules", "", "card JSON to test instead of the one built into the gate (-pairs)")
		baseline    = flag.String("baseline", "", "file of prose guidance the card is tested on top of, e.g. the Response style section of a CLAUDE.md (-pairs)")
		rival       = flag.String("rival", "", "second card JSON to test the card head to head against, instead of stacking it on -baseline (-pairs)")

		discriminate = flag.Bool("discriminate", false, "ask which reply carries a named voice instead of which reads better (-pairs)")
		judge        = flag.Bool("judge", false, "answer every pair with the model too, on the same materials, so its agreement with you can be read (-discriminate)")
	)
	flag.Parse()

	if *repageFrom != "" {
		if err := repage(*repageFrom, *seed); err != nil {
			fmt.Fprintf(os.Stderr, "cope-replay: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *pairsMode {
		if *transcripts == "" {
			fmt.Fprintln(os.Stderr, "cope-replay: -pairs needs -transcripts")
			os.Exit(2)
		}
		if *judge && !*discriminate {
			fmt.Fprintln(os.Stderr, "cope-replay: -judge needs -discriminate; there is no key to score a preference against")
			os.Exit(2)
		}
		if err := runPairs(*gate, *transcripts, *outDir, *exclude, *rules, *baseline, *rival, *nTest, *nControl, *historyN, *seed, *maxFiles, *maxTok, *conc, *dryRun, *appendTo, *discriminate, *judge); err != nil {
			fmt.Fprintf(os.Stderr, "cope-replay: %v\n", err)
			os.Exit(1)
		}
		return
	}

	fmt.Fprintln(os.Stderr, "cope-replay: pass -pairs (with -discriminate for the voice test) or -repage")
	os.Exit(2)
}

func run(bin string, args ...string) (string, error) {
	out, err := exec.Command(bin, args...).Output()
	if err != nil {
		return "", fmt.Errorf("%s %s: %w", bin, strings.Join(args, " "), err)
	}
	return string(out), nil
}

type totals struct {
	in, out, cacheWrite, cacheRead int64
}

func (t *totals) add(u anthropic.Usage) {
	t.in += u.InputTokens
	t.out += u.OutputTokens
	t.cacheWrite += u.CacheCreationInputTokens
	t.cacheRead += u.CacheReadInputTokens
}

// report prices the run at Opus 5's published rates: $5 per million input,
// $25 per million output, cache reads at a tenth of input and 5-minute cache
// writes at 1.25x.
func (t *totals) report() {
	const inRate, outRate = 5.0 / 1e6, 25.0 / 1e6
	cost := float64(t.in)*inRate +
		float64(t.cacheWrite)*inRate*1.25 +
		float64(t.cacheRead)*inRate*0.1 +
		float64(t.out)*outRate
	fmt.Printf("tokens: %d in, %d cache-write, %d cache-read, %d out\n",
		t.in, t.cacheWrite, t.cacheRead, t.out)
	if t.cacheRead+t.cacheWrite > 0 {
		fmt.Printf("cache hit rate: %.0f%% of cacheable input\n",
			100*float64(t.cacheRead)/float64(t.cacheRead+t.cacheWrite))
	}
	fmt.Printf("cost: $%.2f at $5/$25 per Mtok\n", cost)
}
