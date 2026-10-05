# cope

Cope ships one card — cope names upper half of foundry mould, half carrying shape cast into — card runs from install, scores two jobs, how reply sounds and how reply sits on page, and card stays one file you edit or swap.

Read [demo/README.md](demo/README.md) first: every file there holds this page written again from another card, same prompt and same facts, card alone changed. Two of them side by side teach what card does faster than rest of this page explains. [demo/README.claude-maximal.md](demo/README.claude-maximal.md) comes from card instructing every tic this model measures in itself, and makes point in one glance, though that page reads hard on purpose.

## Voicing and structure

Voicing covers sound of sentences — register, rhythm, diction, place where flair lands. Card carries all of it, so swapping card swaps every word. Structure covers shape of reply as thing reader uses: where decision sits, how reply ends, whether claim of finished work carries anything showing it. Binary holds structure, in `internal/scan`, same rules under every card. Sentence reaching for balanced two-beat fails on sound; reply naming open problem in last paragraph and then stopping leaves "continue" nothing to point at, which fails on shape while sound stays clean. Blind discrimination test measures voicing half, and `MEASUREMENTS.md` carries run.

Card reaches into structure two ways.

`@gate <rule_id> off — <why>` declines built-in rule. `card/demo/lecturer.effigy` declines `clause_symmetry` and `dangling_end`, since its `VOICE` block asks for balanced landing and arriving close those two rules catch — card obeying itself got marked down, so card now refuses rule out loud.

`@shape <id>: <selector> <predicate> — <why>` states card's own structural rule, and gate checks it. `card/demo/handoff.effigy` asserts `readable_cold` — `last paragraph words <= 60` — because its peak asks reader to re-enter cold and read last block alone, and card's own commitment about endings had nowhere else to live.

`@shape` vocabulary counts words and sentences, asks whether block poses question, stops there. `clause_symmetry` sits outside it by design. Card wanting check beyond that vocabulary and beyond `POSTPROC` regex still finds nowhere to put it.

## Where instruction lands

Reader edits global `CLAUDE.md`, watches nothing stick, blames model. File sits wrong place. `CLAUDE.md` arrives as one message attached to first turn, and conversation buries it under everything written after. Output style sits inside system prompt itself, and harness re-reminds model of it while conversation runs. Move one card between those two places, change no word, and most of cope's effect comes from that move. `MEASUREMENTS.md` holds measurement.

Instruction alone still misses phrasing. Global `CLAUDE.md` banning `flip` — negation, then correction — gets read every turn, and `flip` appeared twice in session building this repo, with ban sitting on screen as topic. Naming surface form pushes move into variant.

Third failure sits outside phrasing entirely. Reply ending with nothing for reader to answer costs whole round trip. No instruction bans that, since no habit of wording makes it.

`flip` stands as anecdote about one rule. Claim rests on blind discrimination test: reader sees voice's own description of itself, picks which of two replies came from that voice. Rate and caveats sit in `MEASUREMENTS.md`.

## Install

```
go install github.com/justinstimatze/cope/cmd/cope-gate@latest
cope-gate --setup
# then: /config -> Output style -> claude_voice
```

`go install` builds binary. `cope-gate --setup` emits output style, wires hooks into `~/.claude/settings.json` with absolute paths, prints one step left. Setup copies settings file to backup first, adds only missing pieces so second run changes nothing, leaves every other key alone including other tools' hooks on same events, and refuses to touch settings file failing to parse; `cope-gate --setup --dry-run` prints what changes and writes nothing.

Last step sits in menu. Pick style under `/config` -> `Output style`. Entry reads `claude_voice`, card's id, not word cope — scan that menu for cope and find nothing. Claude Code v2.1.91 removed standalone `/output-style` command, so `/config` carries it; `"outputStyle": "claude_voice"` in `.claude/settings.local.json` sets same thing.

Anyone keeping settings file untouched runs `cope-gate --output-style`, which writes loaded card to `~/.claude/output-styles/<card>.md`. `COPE_CARD=<name>` in front emits different card.

Session reads style once at start. New selection, or re-emitted card, applies at next session or after `/clear`.

Style goes at end of system prompt, and harness re-reminds model of it mid-conversation. Card lands from there.

Hooks come after. `~/.claude/settings.json`:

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

`Stop` buys score on reply after model writes it. `UserPromptSubmit` buys mid-session restatement of rules actually firing, which file written once cannot do. Voice works with neither hook; hooks make measurement half.

Commands above assume `go install` target directory on PATH inside environment hook runs in. Hook doing nothing silently usually wants absolute path instead. Clone builds with `make install` and needs no effigy checkout, since `card/rules.json` sits committed and compiles into binary.

`--inject` remains as superseded delivery for anyone wanting it, and stands down on its own once cope output style runs.

## Writing in another voice

Gate reads `.effigy` straight, so card runs as written — no Python, no effigy checkout. Drop card in `$XDG_CONFIG_HOME/cope/cards`, reach it with `--card <name>` or `COPE_CARD`. `--rules` takes path from anywhere. `make cards` installs demo set. Name resolving to nothing raises error and injects nothing, rather than session writing shipped voice while config names another one.

Read `card/demo/lecturer.effigy` first: it differs from shipped card on register alone, and discrimination run measured exactly that difference. Card changes sound of sentences, nothing about shape — same split this page opened with.

Shortest route without writing card: [demo/README.md](demo/README.md), where every file holds this page under different card, same prompt and same facts.

`card/demo/handoff.effigy` stands apart in that directory — hypothesis, not voice, keeping shipped card's handoff rules and dropping everything about prose, meant for `make pairs` against full card rather than for reading. `make cards` installs it with rest, so listed cards show it; nobody writes in it.

## What hooks add

`Stop` scores reply just written, appends fired rule ids to session's rolling state, and writes one record per violation to log. `UserPromptSubmit` reads that rolling state — not violations log — and injects card items gated on what fires, counts named. Empty history falls back to standing `CONTINUE TEST`. Injection stays quiet until last one ages past `--refresh-every`.

Mid-session text comes from measured output rather than from fixed list. Pasted `CLAUDE.md` cannot do that. One mechanism, no guarantee: A/B run in repo does not separate refresher from no refresher.

## Why effigy notation

Effigy writes character cards for game NPCs. Cope uses it off-label, for three blocks: `POSTPROC` holds regex rules with warn action applied after generation, `WRONG` holds anti-pattern beside its replacement, and `TEST` holds named question with fail example and pass example. That last block lets rule name move instead of one wording of move. [effigy](https://github.com/justinstimatze/effigy) holds grammar.

[basanite](https://github.com/justinstimatze/basanite) answers same problem from other end, and suits reader finding cope too blunt. Cope bans: rule fires or stays quiet, card says never, register locks when you pick it. Basanite measures instead — lemma frequency against baseline over real transcripts — reports what you lean on lately, leaves judgement with you. Its own README calls that awareness rather than prohibition. Fit runs on mood more than on correctness: heavy hand suits habit annoying you today, moving measurement suits watching drift instead of legislating it. They compose — different hooks, no shared state — so running both stays reasonable.

[humanizer](https://github.com/blader/humanizer) rewrites AI-sounding prose against 35 patterns taken from Wikipedia's "Signs of AI writing", page WikiProject AI Cleanup maintains. Humanizer takes text, returns rewrite. Cope fires at hook, scores what already exists, edits nothing. Humanizer carries wider pattern list, so reader after rewrite rather than score goes there. Formatting patterns split them on purpose: cope's `bold_label` rule banned humanizer's bold mini-headings until 52 blind pairs put bold and bullets among three things deciding reply for this repo's reader, and rule got deleted rather than tuned.

[caveman](https://github.com/JuliusBrussee/caveman) compresses agent replies to cut output tokens — fourth axis, separate project, different author. Cope shapes prose, basanite tracks vocabulary, humanizer rewrites, caveman shortens. Reader after fewer tokens rather than different structure goes there instead.

## Rules

### Voicing

Shipped card's `POSTPROC` rules, all warn:

- `flip` — negation-then-correction move in its common surface forms, not-only form and inverted order included. The Economist measured this family across 55,940 sentences on 2026-07-30 and put Claude at top of it among every writer in study, human or machine.
- `load_bearing` — reflexive intensifier standing in for important or central, 25.6 per 1k, heaviest measured lean in this register. Say what thing carries instead.
- `worth_noting` — announces that something deserves attention instead of letting it earn attention, 6.5 per 1k.

Voicing rules compiled into binary:

- `clause_symmetry` — comma- or semicolon-joined clauses of near-equal length repeating content word across joint, balanced two-beat.
- `apology` — reply performs contrition instead of stating correction and moving on.
- `self_postmortem` — reply turns to account for its own errors, story reader never asked for.
- `announced_length` — reply announces its own length rather than cutting it.
- `cross_turn_repeat` — turn of phrase this reply shares with several earlier ones in same session. Only rule reading window rather than reply, so it stays silent until session grows history.
- `repeated_opening` — three or more sentences in one reply opening on same two words. `cross_turn_repeat` reads session window for construction reused across turns; this one reads reply against itself, and two stays alone, since two makes rhythm.
- `fragment_run` — three consecutive sentences of five words or fewer with no finite verb in any. One fragment makes emphasis and this repo's register runs full of them; run of three makes staccato blind judges read as generated. Neither clipped demo card trips it, so neither declines it; card wanting run says so with `@gate`.
- `trailing_hedge` — complete clause with short both/all/each/neither/either tag comma-appended, adding nothing clause already had. Bare count before tag passes, since "two bugs, both instructive:" previews enumeration.

### Structure

- `labelled_opening` — prose paragraph opening on short verbless fragment that rest unpacks; ordinal counts as label. List blocks and paragraphs under twelve words skip, and bolded form skips too — card dropped its `bold_label` rule in July 2026 after blind readers named bold and bullets as things they wanted, so bold opener stays unpoliced on purpose.
- `paragraph_uniformity` — four or more prose paragraphs whose lengths show coefficient of variation below `--min-cv`.
- `ask_not_last` — question or request for reader sitting in earlier block while reply carries on past it.
- `dangling_end` — open problem named in closing blocks with no question, offer, or explicit all-clear anywhere, leaving "continue" nothing to refer to.
- `buried_decision` — open problem landing after last question or offer, burying decision point above it.
- `forked_end` — two or more things to act on in closing blocks with nothing marking which comes first, so answering "continue" means picking one. Sentences opening on "or", questions inside list items and table cells, and bare deference tags like "your call" read as continuing decision above rather than adding another.
- `unverified_done` — says work finished with nothing on page showing it: no command, no count, no file.
- `loop_ask` — unattended run ends by asking, so answer lands in log and next iteration reads question as instruction to itself.
- `echoed_heading` — heading of two or more content words whose first sentence below repeats every one of them, spending line to say what heading said.

Grouping tells you something usable about implementation. `POSTPROC` pattern matches span of text, so pattern describes wording and nothing else; every voicing rule needing more than pattern got written in Go beside structure rules. Shipped card therefore carries three `POSTPROC` rules. Reader expecting long list of banned phrases finds that list in basanite, on purpose.

### Lanes

Structure rules vary by lane — by who reads turn, never by card.

- `interactive` — any turn outside loop. Somebody waits at terminal, and ending carries next decision.
- `loop` — prompt opening turn came from `/loop` or `/goal`, or from sentinel dynamic-pacing loop sends itself. Drops `ask_not_last`, `buried_decision`, `dangling_end`, `forked_end`; adds `unverified_done` and `loop_ask`. Nobody reads yet. Report correctly naming what it left open and then stopping fails three of dropped rules, and question inside it lands in log where next iteration reads it as instruction to itself. Claim check replaces them: report saying work finished states what it ran.
- `external` — `--pretool` scoring prose external write posts, rather than reply. Drops `ask_not_last`, `buried_decision`, `dangling_end`, `forked_end`, `short_close`. Ticket has reader and no ending they answer, read days later by somebody outside session, which describes condition every surviving rule addresses. `short_close` comes from shipped card's own `@shape` block rather than from binary, and its premise repeats same mismatch one step narrower: short recap of body reader just read in same turn. Document's last section carries real content, so this lane drops it too. Nothing swaps in, where loop lane swapped four for two.

### Clusters

`Stop` hook, `--check`, and `--pretool` print clusters under flat list. Three or more distinct rules landing on one paragraph makes breadth. One rule landing on one paragraph three or more times makes density. Both conditions holding prints breadth, since naming three rules tells reader to rewrite block rather than hunt one construction.

Every rule fires alone and knows nothing about others, so report reads as flat list reader works down hit by hit. Three hits across three paragraphs make three small edits; three inside one paragraph make one paragraph to write again. Density half carries measurement: `--check` over 107 tracked documents produced 114 `flip` hits, seven of them worth changing, and every one of seven showed as three in paragraph rather than as anything about form. Three sets floor on both conditions, since two rules on paragraph reads as ordinary and two hits of one reads as coincidence reader sees unaided. Nothing about what fires, or how it scores, changes.

## Flags

| flag | default | does |
| --- | --- | --- |
| `--ab` | `false` | rotate refresher windows through each variant in turn, record which variant wrote each turn |
| `--ab-arms` | (empty) | comma-separated variants to rotate through, implies `-ab` (default `inject,hold`; positive runs third) |
| `--ab-report` | (empty) | read turn log, report how each variant did; `-` reads default path |
| `--author-docs` | `false` | print prompt for writing this repo's docs: card, introspected facts, sections |
| `--backfill` | (empty) | score every assistant turn in this transcript, exit |
| `--block` | `false` | exit 2 on violation whose action reads reject (default warn-only) |
| `--card` | (empty) | name of installed card to write in, from cards directory; also `$COPE_CARD` |
| `--card-from-sample` | (empty) | print prompt for writing card from this writing sample; `-` reads stdin |
| `--cards` | `false` | list installed cards with aim each one states, exit |
| `--check` | (empty) | score prose file against card, exit; `-` reads stdin; comma-separated for more than one |
| `--check-lane` | (empty) | score `-check` in given lane: interactive (default), loop, or external |
| `--describe` | `false` | print card's voice as target to recognise: aim and register, no machinery |
| `--display` | `false` | MessageDisplay entry: rewrite what reader sees, leave transcript alone |
| `--display-preview` | `false` | read prose on stdin, print it as `--display` rewrites it |
| `--dry-run` | `false` | with `--setup`, print what changes, write nothing |
| `--inject` | `false` | print card as prompt text for SessionStart hook |
| `--json` | `false` | with `-check`, print one JSON object per line instead of prose |
| `--log` | `$HOME/.local/state/cope/violations.jsonl` | append violations here; empty disables |
| `--min-cv` | `0.35` | flag paragraph-length coefficient of variation below this |
| `--output-style` | `false` | write card to `~/.claude/output-styles` as Claude Code output style, which puts card in system prompt rather than in one turn-zero message |
| `--output-style-dir` | (empty) | directory to write output style into (default `~/.claude/output-styles`) |
| `--pretool` | `false` | PreToolUse entry: score prose external write posts, warn-only |
| `--refresh-every` | `30m0s` | minimum age of last card or refresher injection before refresher fires |
| `--refresher` | `false` | UserPromptSubmit entry: inject compact reminder once last injection ages |
| `--render-arm` | (empty) | print mid-session reminder one variant injects, exit |
| `--render-for` | (empty) | comma-separated rule ids to render `-render-arm` against |
| `--render-lane` | (empty) | render `-render-arm` as given lane sees it: interactive (default) or loop |
| `--rules` | (empty) | read card from this `.effigy` or `.json` file instead of one built into binary |
| `--setup` | `false` | emit output style, wire hooks, print one step left |
| `--version` | `false` | print version, exit |

## On disk

Three files land, all mode `0600`:

- `$XDG_STATE_HOME/cope/violations.jsonl` — one JSON record per violation, carrying matched text and about 70 characters either side. Log quotes your replies back at you.
- `$XDG_STATE_HOME/cope/refresher-<session-id>` — empty file whose mtime runs refresher clock.
- `$XDG_STATE_HOME/cope/session-<session-id>.json` — rolling record mid-session injection draws from: turn count, characters, rule ids fired over 20-turn window. No prose, rule names and counts only.

## Editing card

Effigy owns `.effigy` grammar. `make rules` regenerates `card/rules.json` from `card/claude_voice.effigy`, and `make check-rules` runs in CI, so enforced rules and injected rules cannot drift.

`NEVER` budget stands at 10. Card going over budget gets reported at load rather than dropped in silence. Budget charges against each injection separately, never against card file: one injection prints always-on rules, refresher prints evidence-gated ones, and no code path renders their union — so card holds more `NEVER` rules in total than budget and stays healthy.

Both card-authored forms take one line each in card header.

`@gate <rule_id> off — <why>` declines rule gate already has. `@shape <id>: <selector> <predicate> — <why>` writes new one. Vocabulary for `@shape`:

- selectors: `first paragraph`, `last paragraph`, `every paragraph`, `some paragraph`, `reply`
- predicates: `words <= N`, `words >= N`, `sentences <= N`, `sentences >= N`, `asks`, `does not ask`

Id for `@gate` names rule gate has; id for `@shape` collides with none. Wrong id gets reported at load rather than ignored. Reason after dash stays required in both forms, since rule card wrote and rule card refused read as unreviewable without one. Declined rule still runs, and only this card's score drops it, so backfill still reports what rule would have caught. `@shape` violation prints in card's own words rather than in any sentence binary supplies.

## Calibrating

`cope-gate --backfill` scores whole session transcript at once, and that command chose these rules. `tools/backfill-sweep.sh` runs it over N largest transcripts found anywhere under `~/.claude/projects`, which differs from one per project.

Watch hits per character rather than share of turns hit. That second number tracks how long turns ran. Rates sit in `MEASUREMENTS.md`.

## Limits

`labelled_opening` does no tagging. `ask_not_last` says nothing about order of several asks.

Hit rate runs roughly four fifths structure, and A/B run found that four fifths tracks what reply served rather than how somebody wrote it — description of output, never judgement of it. Judgement lives in discrimination test, which covers voicing alone.

Largest limit stands where this page opened, under voicing and structure. Card declines built-in rule and writes one of its own, and vocabulary it writes in counts words and sentences and asks whether block poses question. Compiled rules remain only home for check like `clause_symmetry`, and card wanting something outside both that vocabulary and `POSTPROC` regex still finds nowhere to put it.

Both directions leave card marking its own homework. Decline lowers that card's score, assertion raises it, and reason attached makes each one readable — hence syntax demanding one. `MEASUREMENTS.md` carries rest.

## Layout

| path | what |
| --- | --- |
| `card/claude_voice.effigy` | shipped card, in effigy notation |
| `card/rules.json` | generated from it; embedded in binary |
| `card/demo/` | other cards, each written to sound like something else |
| `cmd/cope-gate/` | hook binary |
| `internal/scan/` | structure rules, card's regex rules, card renderer |
| `internal/effigy/` | `.effigy` reader, so card runs as written |
| `internal/transcript/` | Claude Code JSONL reader, and lane each turn ran in |
| `replay/` | blind-pairs and discrimination harnesses, plus their own README |
| `demo/` | this README written again under each demo card |
| `tools/` | card compiler, effigy-backed scorer, cross-project sweep |
| `MEASUREMENTS.md` | what ran, on how much text, and what it said |

`tools/generate_readme.py` wrote this README from prompt `cope-gate --author-docs` emits, and `cope-gate --check` checked it.

MIT. Contact justin@justinstimatze.com.
