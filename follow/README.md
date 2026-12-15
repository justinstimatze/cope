# cope-follow: keeping up with Wikipedia's "Signs of AI writing"

[Wikipedia:Signs of AI writing](https://en.wikipedia.org/wiki/Wikipedia:Signs_of_AI_writing)
is the field guide WikiProject AI Cleanup keeps for spotting chatbot text on
Wikipedia, and it changes most weeks. cope took three rules from it in v0.7.0
and cut a fourth on its measured rate (`MEASUREMENTS.md`, "Three rules from
somebody else's list"). `cope-follow` repeats that procedure whenever the page
changes, so the page stays a pool of candidates and never becomes the spec.

## What a run does

1. Fetches the page through the MediaWiki API and fingerprints the
   description of each subsection under "Language and grammar", "Style" and
   "Communication intended for the user". Examples are left out of the
   fingerprint, because new ones arrive most weeks and say nothing new about
   the shape. Citations, markup and edit-summary sections are not watched; a
   terminal reply has none of them.
2. A section whose new description has held for a week (`-min-age`) goes to
   Opus 5.5 with the rules cope already has. The model says whether the
   section describes a clause-level shape no rule covers that one RE2 pattern
   can find, and drafts the pattern if so. Word lists are basanite's axis and
   formatting was declined on measurement, so the prompt rules both out.
3. The pattern is counted over your replies from the last 30 days, with code
   blanked. A pattern matching between 1 and 333 replies per 1,000, in 3 or
   more projects, becomes a **draft** pull request that adds it to the card as
   a `warn` rule. It is built in a temporary worktree of `origin/main`, so
   your own checkout is never touched. Anything outside that band is only
   written to the report.

Every run appends to `~/.local/state/cope/follow/report.md`, which keeps
matched excerpts on your machine; the pull request carries counts only.

The report holds what each changed section yielded, its counts and up to eight
excerpts. It also lists headings that move under "Historical indicators", as a
cue to re-measure any rule that targets them.

The first run records the page as it stands and drafts nothing, since the
existing sections were already read for v0.7.0.

## Running it

```sh
cd follow && go install .
mkdir -p ~/.config/systemd/user
cp ../contrib/systemd/cope-follow.* ~/.config/systemd/user/
systemctl --user daemon-reload
systemctl --user enable --now cope-follow.timer
```

The service reads `~/.config/cope/.env`, which sets `COPE_REPO` (a clone of
cope you can push to; `-repo` on the command line) and `ANTHROPIC_API_KEY`.
A week with no changed section makes no model call, and a section that comes
due while the key is missing stays due until a run has it. `gh` must be
logged in for the pull request. `-dry-run` drafts and measures, then opens nothing and saves
no state; the report is still written.

## What it cannot tell you

The rate says a shape is common in your replies. It does not say a reader
minds it: that is what the blind pairs in `replay/` measure, and a drafted
rule should go through them before it leaves draft. A one-line RE2 pattern
also misses anything that needs more than one sentence of context, which is
where cope's structural rules in `internal/scan/` come in, and those are still
written by hand.
