# cope

A cope is the upper half of a foundry mould, the half carrying the shape being cast into, and this one ships an opinionated card that is live from the moment you install it and scores every reply on two separate counts — how the sentences sound, and how the reply is shaped for whoever has to act on it — with the card kept as an ordinary file, so a voice you did not want is a voice you can edit or trade for another.

Start at [demo/README.md](demo/README.md), where every file is this page written again from a different card, same prompt and same facts, so the card is the only thing that moved between them; holding two of them side by side teaches what a card does faster than the rest of this page can explain it, and that includes [demo/README.claude-maximal.md](demo/README.claude-maximal.md), written from a card instructing every tic this model is measured to have, which is deliberately hard going and makes the point in a single glance.

## Sound and shape

You can hand a reader a paragraph that sounds exactly like a machine and still leave them knowing what to do next, and you can write something lovely that strands them completely. Voicing is what the sentences sound like — register, rhythm, diction, where flair is licensed — and it lives in the card, entirely, so swapping the card swaps every word of it; that is also the half with a measured result behind it. Structure is where the decision sits and how the reply ends, and it is compiled into the binary, identical whichever card is loaded. A sentence reaching for the balanced two-beat, two clauses of near-equal length with a content word echoed across the joint, is a voicing problem. A reply that names an open problem in its closing paragraph and then simply stops, leaving a bare "continue" nothing to refer to, is a structural one. The same reply can be clean on one axis and ruinous on the other, which is the whole reason for keeping them apart.

A card reaches into the structural half in two directions, both written in the card header. `@gate <rule_id> off — <why>` declines a built-in rule, and it exists because a card whose `VOICE` block asked for the very move a built-in rule catches was being marked down for obeying itself — `card/demo/lecturer.effigy` declines `clause_symmetry` and `dangling_end` for exactly that reason. `@shape <id>: <selector> <predicate> — <why>` states a structural rule of the card's own and has the gate check it, and it exists because a card's commitment about how a reply ends had nowhere to be checked; `card/demo/handoff.effigy` asserts `readable_cold`, last paragraph words `<=` 60, since its peak asks the reader to re-enter cold and read the closing block alone. The vocabulary that assertion is written in counts words and sentences and asks whether a block poses a question, and a check like `clause_symmetry` cannot be expressed in it at all, so a card wanting something outside both that vocabulary and a `POSTPROC` regex still has nowhere to put it.

## Why the instruction did not stick

Almost everybody arrives here holding this backwards, and it is an understandable mistake, because the file is called `CLAUDE.md` and it sits in a config directory and it reads like configuration. It is not the system prompt. It arrives as one message attached to the first turn of the conversation, and everything written afterwards piles on top of it, so by the fortieth turn the card is forty turns of context away from the sentence being written. An output style goes in the system prompt itself, at the end of it, and the harness re-reminds the model of the style as the conversation runs. Take one card, change not a single word of it, and move it between those two places. That move is most of why cope works, it was measured rather than assumed, and [MEASUREMENTS.md](MEASUREMENTS.md) has the run.

That handles where an instruction sits. It does nothing about what an instruction can say, which is the second problem and a stranger one. A global `CLAUDE.md` here banned the "not A, it's B" flip in plain words, and that file was read on every single turn, and the flip appeared twice in the session that built this tool — while the ban was the topic of the session. Naming a surface form does not remove the move underneath it. It pushes the move into a variant you did not think to name.

The third failure is not a phrasing habit at all, which is why no instruction was ever going to reach it. A reply can be word-perfect and still end by naming something open with nothing for you to answer, and the cost of that is a whole round trip: you type something to unstick it, the model re-reads its own ending, and the two of you spend a turn arriving where the previous turn could have finished.

The flip is an anecdote about one rule and proves nothing on its own. What the claim actually rests on is the blind discrimination test, where a reader is shown only a voice's own description of itself and asked which of two replies was written under it. The rate, and the several caveats that belong with it, are in [MEASUREMENTS.md](MEASUREMENTS.md).

## Installing

```
go install github.com/justinstimatze/cope/cmd/cope-gate@latest
cope-gate --setup
# then: /config -> Output style -> claude_voice
```

The first command builds the binary. The second does the install: `cope-gate --setup` emits the output style, wires the hooks into `~/.claude/settings.json` with absolute paths, and prints the one step left. Before it writes anything it backs the settings file up; it adds only what is missing, so a second run changes nothing at all; it leaves every other key alone, other tools' hooks on the same events included; and it refuses outright to touch a settings file that does not parse. If you would rather see the diff first, `cope-gate --setup --dry-run` prints what it would change and writes nothing. If you would rather it never touched your settings, `cope-gate --output-style` writes the loaded card to `~/.claude/output-styles/<card>.md` by itself, and `COPE_CARD=<name>` in front of it emits a different one.

Then the menu, and this is the step that quietly eats installs. Open `/config`, go to Output style, and select the entry named `claude_voice` — that is the shipped card's id, and the word cope appears nowhere in that list, so a reader scanning for it will scroll past the thing they just installed and conclude nothing got written. The standalone `/output-style` command was removed in Claude Code v2.1.91, so `/config` is the route; the same selection can be made as `"outputStyle": "claude_voice"` in `.claude/settings.local.json`. A style is read once at session start, so a fresh selection or a re-emitted card takes effect at the next session or after `/clear`, and watching the current conversation for a change will tell you only that the current conversation started earlier. The card goes here rather than into a hook because the system prompt is the one place the harness keeps reminding the model about.

The hooks are a separate matter, and this is what `--setup` puts in the `hooks` block of `~/.claude/settings.json`:

```json
{
  "hooks": {
    "Stop": [
      {
        "matcher": "",
        "hooks": [
          { "type": "command", "command": "cope-gate", "timeout": 10, "async": true }
        ]
      }
    ],
    "UserPromptSubmit": [
      {
        "hooks": [
          { "type": "command", "command": "cope-gate --refresher" }
        ]
      }
    ],
    "PreToolUse": [
      {
        "matcher": "^mcp__.+__(linear_createDocument|linear_createProjectUpdate|linear_updateDocument|linear_updateProjectUpdate|save_comment|save_document|save_issue|save_project|save_status_update)$",
        "hooks": [
          { "type": "command", "command": "cope-gate --pretool", "timeout": 10 }
        ]
      }
    ]
  }
}
```

The `Stop` entry buys you a score on every reply after it is written. The `UserPromptSubmit` entry buys you a mid-session restatement of the rules that have actually been firing, which a file written once and read at turn zero can never do. The voice works without either of them; these two are the measurement half.

All of it assumes that `go install`'s target directory is on `PATH` in the environment the hook actually runs in, and a hook that silently does nothing almost always wants the absolute path instead. From a clone, `make install` builds it, and no effigy checkout is needed, because `card/rules.json` is committed and compiled into the binary. There is also `--inject`, the superseded delivery that prints the card as prompt text for a `SessionStart` hook, kept for anyone who wants the old arrangement and standing down on its own whenever a cope output style is active.

## Writing in another voice

The gate reads `.effigy` files directly, so a card is usable exactly as you wrote it, with no Python and no effigy checkout anywhere in the loop. Drop one in `$XDG_CONFIG_HOME/cope/cards` and reach it with `--card <name>` or `COPE_CARD`; `--rules` takes a path from anywhere on disk; `make cards` installs the demo set. A name that resolves to nothing is an error and nothing is injected, which is the behaviour you want, since the alternative is a session quietly writing in the shipped voice while your config names another one.

Read `card/demo/lecturer.effigy` first. It differs from the shipped card on register alone, which is what makes it the interesting comparison and what made it the card the discrimination run measured. What a card can change is the sound of the sentences, the half of the division set out near the top of this page, and the numbers behind that live in [MEASUREMENTS.md](MEASUREMENTS.md).

The fastest way to see what a card does without writing one is still [demo/README.md](demo/README.md), where every file is this page rendered from a different card against the same prompt and the same facts, leaving the voice as the only variable.

One file in that directory is an exception worth knowing about before you find it. `card/demo/handoff.effigy` is a hypothesis rather than a voice: it keeps the shipped card's handoff rules and drops everything about prose, and it is meant to be run through `make pairs` against the full card rather than rendered into a page. `make cards` installs it with the rest, so it will turn up when you list your cards, and it is not a register to write in.

## What the hooks buy

`Stop` fires after a reply is written, scores it, and appends which rules fired to that session's rolling state, plus one record per violation to the log.

`UserPromptSubmit` reads the rolling state — the state file, and not the violations log — and injects the card items gated on what has actually been firing, naming the counts as it goes. Where a session has no history yet it falls back to the standing `CONTINUE TEST`, and it stays quiet entirely until the last injection has aged past `--refresh-every`. So the mid-session text is chosen from measured output rather than fixed in advance, which is the one thing a pasted `CLAUDE.md` structurally cannot do. That is a mechanism and not a promise: the A/B harness in this repo compares refresher variants against each other and does not separate having a refresher from having none.

## Why effigy, and what else is out there

[effigy](https://github.com/justinstimatze/effigy) is a character-card notation for game NPCs, used here well off-label, and three of its blocks happen to be precisely what a prose gate needs. `POSTPROC` is regex rules carrying a warn action applied after generation. `WRONG` holds an anti-pattern beside its replacement. `TEST` holds a named question with a failing and a passing example, which is how a rule comes to name a move rather than one particular wording of it.

[basanite](https://github.com/justinstimatze/basanite) answers the same problem the other way round, and it is the one to reach for when this one feels too blunt. cope bans: a rule fires or it does not, the card says never, and the register is fixed the moment you pick it. basanite measures — lemma frequency against a baseline over real transcripts, reporting what you have been leaning on lately and leaving the judgement to you, which its own README calls awareness rather than prohibition. Which one fits is a question about mood more than about correctness. A heavy hand is what you want when a habit is annoying you today; a moving measurement is what you want when you would rather watch the drift than legislate against it. They compose cleanly, different hooks and no shared state, and running both is entirely reasonable.

[humanizer](https://github.com/blader/humanizer), by a different author, is a skill that rewrites AI-sounding prose against 35 patterns drawn from Wikipedia's "Signs of AI writing", the page WikiProject AI Cleanup maintains. You call humanizer on a text and it hands back a rewrite; cope fires at a hook, scores what was already written, and edits nothing. Its pattern list is the wider one, so a reader who wants a rewrite rather than a score should go there. The formatting patterns are where the two disagree on purpose: cope's `bold_label` rule banned humanizer's bold mini-headings until 52 blind pairs put bold and bullets among the three things that decided a reply for this repo's reader, at which point the rule was deleted rather than tuned.

[caveman](https://github.com/JuliusBrussee/caveman), by yet another author, compresses agent replies to cut output tokens, which is a fourth axis again. cope shapes prose, basanite tracks vocabulary, humanizer rewrites, caveman shortens. Anyone here wanting fewer tokens rather than different structure should go there instead.

## The rules

The voicing rules, which are what the sentences sound like:

- `flip` — the not-A-but-B flip in its common surface forms, including not-only-but-also and the inverted "A, not B". The Economist measured this family across 55,940 sentences on 2026-07-30 and put Claude at the top of it among every writer in the study, human or machine.
- `load_bearing` — reflexive intensifier for important or central, at 25.6 per 1k the heaviest measured lean in this register; say what the thing carries instead.
- `worth_noting` — announces that something deserves attention instead of letting it earn the attention, at 6.5 per 1k.
- `clause_symmetry` — comma- or semicolon-joined clauses of near-equal length that repeat a content word across the joint, the balanced two-beat.
- `apology` — the reply performs contrition instead of stating the correction and moving on.
- `self_postmortem` — the reply turns to account for its own errors, which is a story the reader did not ask for.
- `announced_length` — the reply announces its own length rather than cutting it.
- `cross_turn_repeat` — a turn of phrase this reply shares with several earlier ones in the same session. The only rule that reads the window rather than the reply, so it cannot fire until a session has a history.
- `repeated_opening` — three or more sentences in one reply opening on the same two words. Where `cross_turn_repeat` reads the session window for a construction reused across turns, this one reads a reply against itself, and two is left alone because two is a rhythm.
- `fragment_run` — three consecutive sentences of five words or fewer with no finite verb in any of them. One fragment is emphasis and this repo's own register is full of them; a run of three is the staccato blind judges read as generated. Neither clipped demo card trips it, so neither declines it, and a card that wants the run says so with `@gate`.
- `trailing_hedge` — a complete clause with a short both/all/each/neither/either tag comma-appended to it, adding nothing the clause did not already have. A bare count before the tag is left alone, since "two bugs, both instructive:" previews an enumeration.

The structural rules, which are how the reply is shaped:

- `labelled_opening` — a prose paragraph opening on a short verbless fragment that the rest of it unpacks; an ordinal counts as the label. List blocks and paragraphs under twelve words are skipped, and so is the bolded form: the card dropped its `bold_label` rule in July 2026 after blind readers named bold and bullets as something they wanted, so an opener written as a bold label is deliberately unpoliced.
- `paragraph_uniformity` — four or more prose paragraphs whose lengths have a coefficient of variation below `--min-cv`.
- `ask_not_last` — a question or request for the reader sitting in an earlier block while the reply carries on past it.
- `dangling_end` — an open problem named in the closing blocks with no question, offer, or explicit all-clear anywhere, leaving "continue" nothing to refer to.
- `buried_decision` — an open problem landing after the last question or offer, burying the decision point above it.
- `forked_end` — two or more things to act on in the closing blocks with nothing marking which comes first, so answering "continue" means picking one. Sentences opening on "or", questions inside list items and table cells, and bare deference tags like "your call" are read as continuing the decision above rather than adding another.
- `unverified_done` — says the work is done with nothing on the page that could have shown it: no command, no count, no file.
- `loop_ask` — an unattended run ends by asking, so the answer lands in a log and the next iteration reads the question as an instruction to itself.
- `echoed_heading` — a heading of two or more content words whose first sentence below repeats every one of them, spending a line to say what the heading already said.

That grouping cuts across the implementation, and the reason is usable. A `POSTPROC` pattern matches a span of text, so it can only ever describe wording, and every voicing rule that needed more than a pattern had to be written in Go beside the structure rules. Which is why cope's shipped card carries three of them and no more. Anyone arriving expecting a long inventory of banned phrases should know that the inventory lives in basanite on purpose, where it is a measurement you read rather than a wall you hit.

The structure rules do vary in one place, and it has nothing to do with which card is loaded. It has to do with who is going to read the turn. Interactive is the default lane, chosen for any turn that is not a loop turn, because somebody is waiting at a terminal and the ending is where they decide what happens next. The loop lane is chosen when the prompt that opened the turn was `/loop` or `/goal`, or the sentinel a dynamic-pacing loop sends itself, and there it drops `ask_not_last`, `buried_decision`, `dangling_end` and `forked_end`, adding `unverified_done` and `loop_ask` in their place. Nobody is reading yet. A report that correctly names what it left open and then stops would fail three of the dropped rules, and a question in it lands in a log where the next iteration reads it as an instruction to itself. What replaces them is the claim check: a report saying the work is done has to say what it ran.

A third lane exists for the `PreToolUse` entry, which scores the description, body or content field an external write is about to post — the Linear save tools named in the settings block above — warn-only, returning `additionalContext` and never a `permissionDecision`, so the call goes through and the model simply learns what the prose scored. That lane drops `ask_not_last`, `buried_decision`, `dangling_end`, `forked_end` and `short_close`, because a ticket has a reader and no ending they can answer, and it is read days later by somebody who was not in the session, which is the condition every surviving rule was written for. `short_close` is the odd one there, being the shipped card's own `@shape` rule rather than a built-in, though its premise is the same mismatch one step narrower: a short recap of a body the reader just read in the same turn. A document's last section is real content, so this lane drops it too. Nothing is swapped in, where the loop lane swapped four for two.

Under every report — from the `Stop` hook, from `--check`, from `--pretool` — sits a clustering line, and it is the one thing on the page no individual rule explains. Every rule fires on its own and knows nothing about the others, which leaves a report as a flat list you work down hit by hit. Three hits across three paragraphs are three small edits; three inside one paragraph are one paragraph to write again. So the report calls breadth when three or more distinct rules land on one paragraph, and density when one rule lands on one paragraph three or more times, and when both hold it reports breadth, since naming three rules tells you to rewrite the block rather than hunt one construction. The density half has a measurement behind it: `--check` over 107 tracked documents produced 114 `flip` hits of which seven were worth changing, and every one of those seven was visible as three in a paragraph rather than as anything about the form. Three is the floor on both conditions because two rules on a paragraph is ordinary and two hits of one is a coincidence you can see unaided. Nothing about what fires, or how it is scored, changes.

## Flags

| flag | default | does |
| --- | --- | --- |
| `--ab` | `false` | rotate refresher windows through each variant in turn, recording which one a turn was written under |
| `--ab-arms` | (empty) | comma-separated variants to rotate through, implying `-ab` (default inject,hold; positive is the third) |
| `--ab-report` | (empty) | read a turn log and report how each variant did; `-` reads the default path |
| `--author-docs` | `false` | print a prompt for writing this repo's docs: the card, the introspected facts, the sections |
| `--backfill` | (empty) | score every assistant turn in this transcript and exit |
| `--block` | `false` | exit 2 on a violation whose action is reject (default warn-only) |
| `--card` | (empty) | name of an installed card to write in, from the cards directory; also `$COPE_CARD` |
| `--card-from-sample` | (empty) | print a prompt for writing a card from this writing sample; `-` reads stdin |
| `--cards` | `false` | list the installed cards with the aim each one states, and exit |
| `--check` | (empty) | score a prose file against the card and exit; `-` reads stdin; comma-separated for more than one |
| `--check-lane` | (empty) | score `-check` in the given lane: interactive (default), loop, or external |
| `--describe` | `false` | print the card's voice as a target to recognise: the aim and the register, without the machinery |
| `--display` | `false` | `MessageDisplay` entry: rewrite what the reader sees, leaving the transcript alone |
| `--display-preview` | `false` | read prose on stdin and print it as `--display` would rewrite it |
| `--dry-run` | `false` | with `--setup`, print what would change and write nothing |
| `--inject` | `false` | print the card as prompt text for a `SessionStart` hook |
| `--json` | `false` | with `-check`, print one JSON object per line instead of prose |
| `--log` | `$HOME/.local/state/cope/violations.jsonl` | append violations here; empty disables |
| `--min-cv` | `0.35` | flag paragraph-length coefficient of variation below this |
| `--output-style` | `false` | write the card to `~/.claude/output-styles` as a Claude Code output style, which puts it in the system prompt rather than in one turn-zero message |
| `--output-style-dir` | (empty) | directory to write the output style into (default `~/.claude/output-styles`) |
| `--pretool` | `false` | `PreToolUse` entry: score the prose an external write is about to post, warn-only |
| `--refresh-every` | `30m0s` | minimum age of the last card or refresher injection before the refresher fires |
| `--refresher` | `false` | `UserPromptSubmit` entry: inject the compact reminder once the last injection has aged |
| `--render-arm` | (empty) | print the mid-session reminder one variant would inject, and exit |
| `--render-for` | (empty) | comma-separated rule ids to render `-render-arm` against |
| `--render-lane` | (empty) | render `-render-arm` as the given lane sees it: interactive (default) or loop |
| `--rules` | (empty) | read the card from this `.effigy` or `.json` file instead of the one built into the binary |
| `--setup` | `false` | emit the output style and wire the hooks, then print the one step left |
| `--version` | `false` | print version and exit |

## What lands on disk

Three files, all mode `0600`.

`$XDG_STATE_HOME/cope/violations.jsonl` holds one JSON record per violation, carrying the matched text and about 70 characters either side — which is to say the log quotes your replies back at you, on disk, in plain text, and you should know that before you leave it running for a month. `$XDG_STATE_HOME/cope/refresher-<session-id>` is an empty file whose mtime is the refresher clock. `$XDG_STATE_HOME/cope/session-<session-id>.json` is the rolling record the mid-session injection gets chosen from: turn count, characters, and which rules fired over a 20-turn window, with no prose stored at all, only rule names and counts.

## Editing the card

effigy owns the `.effigy` grammar. `make rules` regenerates `card/rules.json` from `card/claude_voice.effigy`, and `make check-rules` is what CI runs, so the rules being enforced and the rules being injected cannot drift apart without somebody noticing.

There is a budget of 10 on `NEVER` rules, and anything over it is reported at load rather than dropped in silence. The budget is charged against each injection separately rather than against the card file, since the card injection prints the always-on rules and the refresher prints the evidence-gated ones and no code path ever renders their union — so a card may hold more `NEVER` rules in total than the budget and still be perfectly healthy. The authoritative list of rules that genuinely are discarded unrendered is the one the loader prints, and it is empty when the card is fine.

Both card-authored forms go in the card header, one per line:

```
@gate <rule_id> off — <why>
@shape <id>: <selector> <predicate> — <why>
```

The `@shape` vocabulary is exactly this and nothing more. Selectors: first paragraph, last paragraph, every paragraph, some paragraph, reply. Predicates: words `<=` N, words `>=` N, sentences `<=` N, sentences `>=` N, asks, does not ask. For `@gate` the rule id has to be one the gate actually has; for `@shape` it must not collide with one, and a wrong id either way is reported at load rather than quietly ignored. The reason after the dash is required in both forms, because a rule a card wrote and a rule a card refused are equally unreviewable without one. A declined rule still runs, with only this card's score dropping it, so a backfill still reports everything it would have caught. And a `@shape` violation is reported in the card's own words rather than in any sentence the binary supplies.

## Calibrating

`cope-gate --backfill` scores an entire session transcript in one pass, and that is how these rules were chosen in the first place. `tools/backfill-sweep.sh` runs it over the N largest transcripts found anywhere under `~/.claude/projects`, which is a different population from one transcript per project, and the difference matters when you read the output. The metric worth watching is hits per character. The share of turns hit looks like the more intuitive number and is mostly tracking how long your turns happened to be. Rates are in [MEASUREMENTS.md](MEASUREMENTS.md).

## Known limits

`labelled_opening` is not a part-of-speech tagger and never claimed to be. `ask_not_last` will tell you an ask is stranded above the ending and has nothing to say about the order of several asks once they are all down there. The hit rate runs roughly four fifths structure, and the A/B run found that four fifths tracks what a reply was for rather than how it was written, which makes it a description of the output rather than a judgement of it; the judgement lives in the discrimination test, and the discrimination test covers voicing only.

The largest limit is the division between sound and shape this page opened with, and it has moved, so it is worth stating as it now stands rather than as it stood. A card can decline a built-in rule and can assert one of its own, and the vocabulary it asserts in counts words and sentences and asks whether a block poses a question. The compiled rules therefore remain the only place a check like `clause_symmetry` can live, and a card wanting something outside both that vocabulary and a `POSTPROC` regex still has nowhere to put it.

Both directions are also the card marking its own homework. A decline lowers that card's score and an assertion raises it, both deserve to be read with the reason attached, and that is exactly why the syntax will not accept one without a reason. [MEASUREMENTS.md](MEASUREMENTS.md) has the rest.

## Layout

| path | what |
| --- | --- |
| `card/claude_voice.effigy` | the shipped card, in effigy notation |
| `card/rules.json` | generated from it; embedded in the binary |
| `card/demo/` | other cards, each written to sound like something else |
| `cmd/cope-gate/` | the hook binary |
| `internal/scan/` | the structure rules, the card's regex rules, and the card renderer |
| `internal/effigy/` | the `.effigy` reader, so a card is usable as written |
| `internal/transcript/` | Claude Code JSONL reader, and which lane a turn was written in |
| `replay/` | the blind-pairs and discrimination harnesses, and their own README |
| `demo/` | this README written again under each demo card |
| `tools/` | card compiler, effigy-backed scorer, cross-project sweep |
| `MEASUREMENTS.md` | what was run, on how much text, and what it said |

---

This README was written by `tools/generate_readme.py` from the prompt `cope-gate --author-docs` emits, and checked with `cope-gate --check`.

MIT. justin@justinstimatze.com
