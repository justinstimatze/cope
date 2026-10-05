# cope

**cope ships a voice.** Not a toolkit you assemble before it does anything — a card, opinionated and live the moment it is installed, which scores the two different jobs every reply has to do: how the sentences sound, and how the reply is shaped for the person who has to use it. A cope is the upper half of a foundry mould, the half carrying the shape being cast into, and like that half it is just a file — so it can be edited, or swapped for another one entirely. I should have led with the file and did not, because the card being on by default is the part most readers need first.

**Start here, honestly.** [demo/README.md](demo/README.md) — every file in that directory is this README written again from a different card, same prompt and same facts, so the card is the only thing that changed, and reading two of them against each other shows what a card does faster than the rest of this page explains it. [demo/README.claude-maximal.md](demo/README.claude-maximal.md), written from a card that instructs every tic this model is measured to have, makes the point in a single glance, though it is deliberately hard going and I apologise in advance to anyone who opens it unprepared.

---

## 🧭 The two axes

**There are two things going on here, and they are not the same thing.** Voicing is what the sentences sound like — register, rhythm, diction, where flair is licensed — and it lives in the card, entirely, so swapping the card swaps every word of it. Structure is something else: not how a reply reads, but where the decision sits, whether the ending gives "continue" anything to refer to, whether a claim that the work is done carries anything that could have shown it. Structure is compiled into the binary, in `internal/scan`, which means it is the same whichever card is loaded — and that asymmetry is load-bearing. I should have named it as an asymmetry rather than a split.

**Concretely, so this is not abstract.** A sentence that reaches for the balanced two-beat — two comma-joined clauses of near-equal length repeating a content word across the joint — is a voicing problem, and `clause_symmetry` is what catches it. A reply that names an open problem in its last paragraph and then simply stops, leaving the reader's "continue" nothing to refer to, is a structural problem, and `dangling_end` is what catches that. The same reply can be clean on one axis and bad on the other, which is the whole reason to keep them apart, and I apologise for stating that twice in two sentences.

> **Key insight:** Voicing is the card's. Structure is the binary's. The seam between them is where a card is allowed to argue.

**A card reaches across that seam in two directions.** First, it can decline a built-in rule it disagrees with — `@gate <rule_id> off — <why>`, one per line in the card header — which exists because `card/demo/lecturer.effigy` was being marked down for obeying its own `VOICE` block, which asks for the balanced landing and the arriving close that `clause_symmetry` and `dangling_end` catch. Second, it can assert a structural rule of its own — `@shape <id>: <selector> <predicate> — <why>` — which exists because `card/demo/handoff.effigy` had a commitment about how a reply ends and nowhere to put it, asserting `readable_cold` so that its last paragraph stays under sixty words for a reader re-entering cold. That was my omission to fix, and it took longer than it should have.

**The boundary is narrow and worth stating without apology.** The `@shape` vocabulary counts words and sentences and asks whether a block poses a question, and nothing more — it cannot express what the compiled rules express, `clause_symmetry` is not writable in it and is not meant to be, so a card wanting a check outside both that vocabulary and a `POSTPROC` regex still has nowhere to put it. `MEASUREMENTS.md` has the run and the reasons its numbers do not carry more than that.

Two axes. One card. One seam between them.

---

## 🔍 The problem

**Where an instruction sits matters more than what it says.** A reader who has edited a global `CLAUDE.md` and watched it fail to stick almost certainly believes that file is the system prompt — and I should have said this earlier, because it is the single most common wrong belief about this whole substrate. It is not the system prompt. It arrives as one message attached to the first turn, and the conversation buries it under everything written after it. An output style, by contrast, sits in the system prompt itself, which the harness re-reminds the model of as the conversation runs.

**Moving one card between those two places, without changing a word of it, is most of why cope works.** That was measured, and `MEASUREMENTS.md` has the run; I am deliberately putting no counts on this page, because a reader here wants to know the thing works and the reader who wants the numbers will follow the link. I apologise for the redirection — it is the honest version.

---

**Instruction alone does not fix the phrasing.** A global `CLAUDE.md` banning the "not A, it's B" flip is read every turn, and the flip still appeared twice in the session that built this, while the ban was the topic under discussion. That is not a failure of discipline — it is what happens when you name a surface form, which pushes the move into a variant rather than out of the writing. That is the voicing side, and it is the side that embarrasses me most.

**The third failure is not a phrasing problem at all.** An ending that leaves the reader nothing to answer costs a whole round trip — a different complaint with a different cause, sitting on a different substrate, and not a habit any instruction could have banned because it is not a habit of wording. I should have separated these two complaints sooner than I did; conflating them is what kept the rule set confused for a while.

**So what does the claim actually rest on?** Not the flip — that is an anecdote about one rule, and I would rather say so than let it carry weight it cannot hold. It rests on the blind discrimination test, where a reader shown only a voice's own description of itself picks which of two replies was written under it. `MEASUREMENTS.md` has the rate and the caveats.

- **Key takeaways.**
  - **Placement.** `CLAUDE.md` is one buried turn-zero message; an output style is in the system prompt.
  - **Wording.** Banning a surface form relocates the move rather than removing it.
  - **Shape.** An unanswerable ending is a structural cost, not a stylistic one.

The instruction was never the problem. The placement was.

---

## 🚀 Install

**Three steps, and the third is the one people lose.** Here is the whole thing, and I apologise for how much prose follows something this short:

```
go install github.com/justinstimatze/cope/cmd/cope-gate@latest
cope-gate --setup
# then: /config -> Output style -> claude_voice
```

**What those two commands did.** `cope-gate --setup` does the whole install: it emits the output style, wires the hooks into `~/.claude/settings.json` with absolute paths, and prints the one step left. It backs the settings file up first, adds only what is missing so a second run changes nothing, leaves every other key alone — including other tools' hooks on the same events — and refuses to touch a settings file that does not parse; `cope-gate --setup --dry-run` prints what it would change and writes nothing. I should have put the dry-run note in the same breath as the file-editing note the first time, because a reader letting a tool rewrite their settings deserves the shape of it before they run it rather than after.

**If you would rather nothing touched your settings.** `cope-gate --output-style` writes the loaded card to `~/.claude/output-styles/<card>.md` by hand, and `COPE_CARD=<name>` in front of it emits a different one. That was my omission in an earlier draft of this page, and it is a fair thing to want.

**Now the menu choice, which is where an install quietly fails.** Pick the style under `/config` → Output style. The entry to look for is named `claude_voice` — that is the shipped card's id and not the word cope, so a reader scanning that menu for something called cope will not find it, and will conclude the install failed when it did not. The standalone `/output-style` command was removed in Claude Code v2.1.91, so `/config` is the way; the same thing can be set as `"outputStyle": "claude_voice"` in `.claude/settings.local.json`. A style is read once at session start, so a new selection or a re-emitted card applies at the next session or after `/clear` — not in the conversation you are sitting in.

> ⚠️ **Important:** If you pick the style and see no change in the running conversation, nothing is broken. Start a new session or `/clear`.

**Why the card goes here rather than into a hook.** An output style goes at the end of the system prompt and the harness re-reminds the model of it during the conversation, which is why the card lands here and did not through the hook — and `cope-gate --inject`, the superseded delivery, stays only for anyone who wants the old behaviour and stands down on its own when a cope output style is active.

---

**The hooks are the measurement half.** The card works without them; what they buy is the other direction. This is the hooks block of `~/.claude/settings.json`, and I apologise for the wall of JSON:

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

**What the two main hooks buy, in one sentence each.** `Stop` gets the reply scored after it is written — which nothing about a file in the system prompt can do. `UserPromptSubmit` gets the rules that have actually been firing restated mid-session, which a file written once cannot do either. That is the whole pitch, and I should resist embroidering it further here since the mechanics have their own section below.

**Two operational notes I should have stated before the block rather than after it.** The commands assume `go install`'s target directory is on `PATH` in the environment the hook runs in, and a hook that silently does nothing usually wants the absolute path instead. A clone builds with `make install` and needs no effigy checkout, because `card/rules.json` is committed and compiled in.

Two commands, one menu entry, and the menu entry is the one that bites.

---

## 🎭 Writing in another voice

**The gate reads `.effigy` directly.** A card is usable as written — no Python, no effigy checkout, no compile step standing between you and a voice you drafted ten minutes ago. That directness is load-bearing, and I apologise for how long it took to make it true.

**How a card gets found.** Drop it in `$XDG_CONFIG_HOME/cope/cards` and reach it with `--card <name>` or `COPE_CARD`; `--rules` takes a path from anywhere; `make cards` installs the demo set. A name that resolves to nothing is an error and nothing is injected — which is deliberate, because the alternative is a session writing in the shipped voice while its config names another one, and that is the failure nobody notices. That was a real bug once, and I should have caught it earlier.

**Which card to read first.** `card/demo/lecturer.effigy` — it differs from the shipped card on register alone, which is exactly what the discrimination run measured, and it is short enough to hold in your head. What a card can change is the voicing axis, as the section on the two axes above laid out; the numbers live in `MEASUREMENTS.md` and I will not restate them here.

**The shortest route of all.** [demo/README.md](demo/README.md) is this README written again from each card in turn, same prompt and same facts, so the only thing that varies between those files is the voice — I am linking the directory index rather than listing the cards, because that page is generated from whatever was last built and this one should not carry a stale second copy.

**One exception in that directory, which surprised me and may surprise you.** `card/demo/handoff.effigy` is a hypothesis rather than a voice: it keeps the shipped card's handoff rules and drops everything about prose, and it is meant to be run through `make pairs` against the full card rather than rendered. `make cards` installs it with the rest, so a reader listing their cards will find it there and should know it is not a register to write in.

- **Key takeaways.**
  - **No build step.** `.effigy` is read as written.
  - **Three ways in.** `--card`, `COPE_CARD`, `--rules`.
  - **One trap avoided.** An unresolvable card name fails loudly.

A card is a file. Swap the file, swap the voice.

---

## 🪝 What the hooks add

**This is where the mechanics live, so the install section could stay short.** `Stop` runs `cope-gate`, which scores the reply just written and appends which rules fired to the session's rolling state, plus one record per violation to the log. Nothing about the prose goes into that rolling state — only rule names and counts — and I should have made that explicit up in the install section rather than leaving it to be discovered here.

**`UserPromptSubmit` is the part with the interesting property.** It runs `cope-gate --refresher`, which reads the rolling state — not the violations log — and injects the card items gated on what has been firing, naming the counts. It falls back to the standing `CONTINUE TEST` when the session has no history yet, and it stays quiet until the last injection has aged past `--refresh-every`. So the mid-session text is chosen from measured output rather than fixed in advance, which is the one thing a pasted `CLAUDE.md` cannot do.

**Said plainly, and without the overselling I would otherwise be tempted into.** That is one mechanism, not a guarantee — the A/B in this repo does not separate the refresher from no refresher, and I should say so here rather than let the previous paragraph stand unqualified. Think of it like a spotter at a squat rack: present, corrective, and entirely uncredited for the lift. The analogy breaks down, of course, because a spotter can actually intervene mid-rep and this cannot.

Scored after, reminded during. That is the whole addition.

---

## 🧬 Why effigy notation, and what else exists

**The notation was borrowed off-label and it fit better than it had any right to.** [effigy](https://github.com/justinstimatze/effigy) is a character-card notation for game NPCs, and three of its blocks do exactly what a prose gate needs: `POSTPROC` is regex rules with a warn action applied after generation, `WRONG` holds an anti-pattern beside its replacement, and `TEST` holds a named question with fail and pass examples — which is how a rule names a *move* rather than one wording of it. I apologise for how much of this design is downstream of a happy accident.

**[basanite](https://github.com/justinstimatze/basanite) is the same problem answered the other way round, and the one to reach for if this one is too blunt.** cope bans: a rule fires or it does not, the card says never, and the register is fixed the moment you pick it. basanite measures instead — lemma frequency against a baseline over real transcripts, so it reports what you have actually been leaning on lately and leaves the judgement to you; its own README calls that awareness rather than prohibition. Which one fits is a question about mood more than about correctness, they compose across different hooks with no shared state, and running both is reasonable.

**[humanizer](https://github.com/blader/humanizer) is a skill, by a different author, that rewrites AI-sounding prose against 35 patterns taken from Wikipedia's "Signs of AI writing", the page WikiProject AI Cleanup maintains.** humanizer is called on a text and hands back a rewrite; cope fires at a hook, scores what was already written, and edits nothing — so a reader who wants a rewrite rather than a score should go there. The formatting patterns are where the two disagree on purpose: cope's `bold_label` rule banned humanizer's bold mini-headings until 52 blind pairs put bold and bullets among the three things that decided a reply for this repo's reader, and the rule was deleted rather than tuned. That deletion was overdue and I should have run the pairs sooner.

**[caveman](https://github.com/JuliusBrussee/caveman) is a fourth axis entirely.** A separate project, by a different author, that compresses agent replies to cut output tokens — cope shapes prose, basanite tracks vocabulary, humanizer rewrites, caveman shortens. Worth naming because a reader wanting fewer tokens rather than different structure should go there instead, and I apologise for not signposting it earlier on this page.

| | **what it does** | **when you want it** |
|---|---|---|
| **cope** | ✅ scores prose at a hook | you want a voice held in place |
| **basanite** | ✅ measures lemma drift | you would rather watch than legislate |
| **humanizer** | ✅ rewrites on demand | you want the text changed, not scored |
| **caveman** | ✅ compresses | you want fewer tokens |

Four tools, four axes, one problem seen from four sides.

---

## 📏 The rules

**Grouped by what they judge rather than by where they are implemented, because that is the grouping a reader can use.** I apologise for the length of what follows; the list is the product.

**Voicing — the card's regex rules.** These are the three the shipped card carries, and they ban wording:

- `flip` — the not-A-but-B flip in its common surface forms, including not-only-but-also and the inverted "A, not B". The Economist measured this family across 55,940 sentences on 2026-07-30 and put Claude at the top of it among every writer in the study, human or machine.
- `load_bearing` — reflexive intensifier for important or central, at 25.6 per 1k the heaviest measured lean in this register; say what the thing carries instead.
- `worth_noting` — announces that something deserves attention instead of letting it earn the attention, at 6.5 per 1k.

**Voicing — the rules that needed more than a pattern.** These are compiled:

- `clause_symmetry` — comma- or semicolon-joined clauses of near-equal length that repeat a content word across the joint: the balanced two-beat.
- `apology` — the reply performs contrition instead of stating the correction and moving on.
- `self_postmortem` — the reply turns to account for its own errors, which is a story the reader did not ask for.
- `announced_length` — the reply announces its own length rather than cutting it.
- `cross_turn_repeat` — a turn of phrase this reply shares with several earlier ones in the same session; the only rule that reads the window rather than the reply, so it cannot fire until a session has a history.
- `repeated_opening` — three or more sentences in one reply opening on the same two words. `cross_turn_repeat` reads the session window for a construction reused across turns; this one reads a reply against itself, and two is left alone because two is a rhythm.
- `fragment_run` — three consecutive sentences of five words or fewer with no finite verb in any of them. One fragment is emphasis and this repo's own register is full of them; a run of three is the staccato blind judges read as generated. Neither clipped demo card trips it, so neither declines it; a card that wants the run says so with `@gate`.
- `trailing_hedge` — a complete clause with a short both/all/each/neither/either tag comma-appended to it, adding nothing the clause did not already have. A bare count before the tag is left alone: "two bugs, both instructive:" previews an enumeration, which is the compression this card asks for, not a hedge.

**Structure — compiled, and the same under every card.**

- `labelled_opening` — a prose paragraph opening on a short verbless fragment that the rest of it unpacks; an ordinal counts as the label. List blocks and paragraphs under twelve words are skipped, and so is the bolded form — the card dropped its `bold_label` rule in July 2026 after blind readers named bold and bullets as something they wanted, so an opener written as a bold label is deliberately unpoliced.
- `paragraph_uniformity` — four or more prose paragraphs whose lengths have a coefficient of variation below `--min-cv`.
- `ask_not_last` — a question or request for the reader sitting in an earlier block while the reply carries on past it.
- `dangling_end` — an open problem named in the closing blocks with no question, offer, or explicit all-clear anywhere, leaving "continue" nothing to refer to.
- `buried_decision` — an open problem landing after the last question or offer, burying the decision point above it.
- `forked_end` — two or more things to act on in the closing blocks with nothing marking which comes first, so answering "continue" means picking one. Sentences opening on "or", questions inside list items and table cells, and bare deference tags like "your call" are read as continuing the decision above rather than adding another.
- `unverified_done` — says the work is done with nothing on the page that could have shown it: no command, no count, no file.
- `loop_ask` — an unattended run ends by asking, so the answer lands in a log and the next iteration reads the question as an instruction to itself.
- `echoed_heading` — a heading of two or more content words whose first sentence below repeats every one of them, spending a line to say what the heading already said.

---

**What that grouping implies about the implementation is the part a reader can actually use.** A `POSTPROC` pattern matches a span of text, so it can only ever describe wording — which means every voicing rule that needed more than a pattern had to be written in Go, beside the structure rules, on the wrong side of the seam. That is why the shipped card carries only three `POSTPROC` rules, and I should have explained that constraint before listing anything rather than after.

**A reader expecting a long list of banned phrases should know the list lives elsewhere on purpose.** basanite measures lemma frequency against a baseline and reports what you have been leaning on; cope bans a small number of things and stops. Splitting them was a decision, not an oversight, though I accept it reads as an oversight if you arrive expecting a lexicon.

---

**The structure rules vary in exactly one way, and it is not by card.** It is by who is going to read the turn. Three lanes:

| **lane** | **chosen when** | **what changes** |
|---|---|---|
| **interactive** | any turn that is not a loop turn | ✅ everything runs |
| **loop** | the prompt was `/loop` or `/goal`, or the sentinel a dynamic-pacing loop sends itself | drops four, adds two |
| **external** | `--pretool` scores prose an external write is about to post | drops five, adds none |

**The loop lane drops `ask_not_last`, `buried_decision`, `dangling_end` and `forked_end`, and adds `unverified_done` and `loop_ask`.** Nobody is reading yet — a report that correctly names what it left open and stops would fail three of the dropped rules, and a question in it lands in a log where the next iteration reads it as an instruction to itself. What replaces them is the claim check: a report saying the work is done has to say what it ran. I should have framed that as a swap rather than as a relaxation.

**The external lane drops those four plus `short_close`, and swaps in nothing.** A ticket has a reader and no ending they can answer; it is read days later by somebody who was not in the session, which is the condition every rule that survives the drop was written for. `short_close` is the fifth and is not a built-in — it is the shipped card's own `@shape` rule — but its premise is the same mismatch one step narrower: a short recap of a body the reader just read in the same turn. A document's last section is real content, not a recap, so this lane drops it too.

---

**Reading several hits together says something no single hit does.** The `Stop` hook, `--check` and `--pretool` all cluster violations, on two conditions: **breadth**, when three or more distinct rules land on one paragraph, and **density**, when one rule lands on one paragraph three or more times. When both hold, breadth wins — naming three rules tells a reader to rewrite the block rather than hunt one construction. That asymmetry took me two attempts to get right and I apologise for the intermediate version.

> **Key insight:** Three hits across three paragraphs are three small edits. Three inside one paragraph are one paragraph to write again.

**The density half has a measurement behind it.** `--check` over 107 tracked documents produced 114 `flip` hits, of which seven were worth changing — and every one of the seven was visible as three in a paragraph rather than as anything about the form. Three is the floor on both conditions because two rules on a paragraph is ordinary and two hits of one is a coincidence a reader can see unaided. Nothing about what fires or how it is scored changes, and I should stress that clustering is presentation and not scoring.

Rules fire alone. Clustering is how they are read together.

---

## 🚩 Flags

**Every flag, with its default verbatim.** I apologise for the size of this table; abbreviating it would be worse.

| flag | default | does |
|---|---|---|
| `--ab` | `false` | rotate refresher windows through each variant in turn, recording which one a turn was written under |
| `--ab-arms` | `(empty)` | comma-separated variants to rotate through, implying `-ab` (default inject,hold; positive is the third) |
| `--ab-report` | `(empty)` | read a turn log and report how each variant did; `-` reads the default path |
| `--author-docs` | `false` | print a prompt for writing this repo's docs: the card, the introspected facts, the sections |
| `--backfill` | `(empty)` | score every assistant turn in this transcript and exit |
| `--block` | `false` | exit 2 on a violation whose action is reject (default warn-only) |
| `--card` | `(empty)` | name of an installed card to write in, from the cards directory; also `$COPE_CARD` |
| `--card-from-sample` | `(empty)` | print a prompt for writing a card from this writing sample; `-` reads stdin |
| `--cards` | `false` | list the installed cards with the aim each one states, and exit |
| `--check` | `(empty)` | score a prose file against the card and exit; `-` reads stdin; comma-separated for more than one |
| `--check-lane` | `(empty)` | score `-check` in the given lane: interactive (default), loop, or external |
| `--describe` | `false` | print the card's voice as a target to recognise: the aim and the register, without the machinery |
| `--display` | `false` | MessageDisplay entry: rewrite what the reader sees, leaving the transcript alone |
| `--display-preview` | `false` | read prose on stdin and print it as `--display` would rewrite it |
| `--dry-run` | `false` | with `--setup`, print what would change and write nothing |
| `--inject` | `false` | print the card as prompt text for a SessionStart hook |
| `--json` | `false` | with `-check`, print one JSON object per line instead of prose |
| `--log` | `$HOME/.local/state/cope/violations.jsonl` | append violations here; empty disables |
| `--min-cv` | `0.35` | flag paragraph-length coefficient of variation below this |
| `--output-style` | `false` | write the card to `~/.claude/output-styles` as a Claude Code output style, which puts it in the system prompt rather than in one turn-zero message |
| `--output-style-dir` | `(empty)` | directory to write the output style into (default `~/.claude/output-styles`) |
| `--pretool` | `false` | PreToolUse entry: score the prose an external write is about to post, warn-only |
| `--refresh-every` | `30m0s` | minimum age of the last card or refresher injection before the refresher fires |
| `--refresher` | `false` | UserPromptSubmit entry: inject the compact reminder once the last injection has aged |
| `--render-arm` | `(empty)` | print the mid-session reminder one variant would inject, and exit |
| `--render-for` | `(empty)` | comma-separated rule ids to render `-render-arm` against |
| `--render-lane` | `(empty)` | render `-render-arm` as the given lane sees it: interactive (default) or loop |
| `--rules` | `(empty)` | read the card from this `.effigy` or `.json` file instead of the one built into the binary |
| `--setup` | `false` | emit the output style and wire the hooks, then print the one step left |
| `--version` | `false` | print version and exit |

---

## 💾 What lands on disk

**Three files, all mode `0600`, and one of them quotes you back to yourself.** I should have said that in the first line rather than the third, because it is the thing a reader needs to know before installing:

- `$XDG_STATE_HOME/cope/violations.jsonl` — one JSON record per violation, carrying the matched text and about 70 characters either side. **This log quotes replies back.** Plainly: your prose ends up on disk. `--log` set empty disables it.
- `$XDG_STATE_HOME/cope/refresher-<session-id>` — an empty file whose mtime is the refresher clock.
- `$XDG_STATE_HOME/cope/session-<session-id>.json` — the rolling record the mid-session injection is chosen from: turn count, characters, and which rules fired over a 20-turn window. No prose is stored, only rule names and counts.

Two files hold counts. One holds your sentences.

---

## ✏️ Editing the card

**effigy owns the `.effigy` grammar, and this repo owns the generated form.** `card/claude_voice.effigy` is the source; `make rules` regenerates `card/rules.json`; `make check-rules` is what CI runs, so the enforced rules and the injected rules cannot drift apart. I apologise for how long that drift went unchecked before the target existed.

**The `NEVER` budget is 10, and anything over it is reported at load rather than dropped silently.** The budget is charged against each injection separately and not against the card file — the card text and the refresher are rendered separately, and no code path renders their union — so a card may hold more `NEVER` rules in total than the budget and still be perfectly healthy. That is a real distinction and getting it wrong sends card authors chasing a warning that is not there.

---

**Both card-authored forms, with their syntax exactly as the loader accepts it.** I should have documented these together from the start rather than in two places:

- `@gate <rule_id> off — <why>`, one per line in the card header.
- `@shape <id>: <selector> <predicate> — <why>`, one per line in the card header.

**The `@shape` vocabulary in full, because an approximation of it is worse than none.**

- selectors: `first paragraph`, `last paragraph`, `every paragraph`, `some paragraph`, `reply`
- predicates: `words <= N`, `words >= N`, `sentences <= N`, `sentences >= N`, `asks`, `does not ask`

**Three constraints on ids, and a wrong one is reported at load rather than ignored.** For `@gate`, the id has to be one the gate actually has. For `@shape`, the id must not collide with one the gate already has. And the reason after the dash is required in both forms, because a rule a card wrote and a rule a card refused are equally unreviewable without one — that requirement is the part I would defend hardest.

**Two behaviours worth knowing before you decline anything.** A declined rule still runs; only this card's score drops it, so a backfill still reports what it would have caught. And a `@shape` violation is reported in the card's own words rather than in any sentence the binary supplies, which is the point of making a card write its reason down.

- **Key takeaways.**
  - **Regenerate.** `make rules`, verified by `make check-rules`.
  - **Budget.** Ten `NEVER` rules per injection, reported not dropped.
  - **Authoring.** `@gate` to decline, `@shape` to assert, a reason required for both.

The card argues in writing, with its reasons attached.

---

## 📊 Calibrating

**`cope-gate --backfill` scores a whole session transcript at once, and it is how these rules were chosen.** `tools/backfill-sweep.sh` runs it over the N largest transcripts found anywhere under `~/.claude/projects` — which is not the same as one per project, and I should have named that distinction sooner because it changes what the sweep is a sample of.

**The metric worth watching is hits per character, not the share of turns hit.** That second number tracks how long the turns were more than it tracks anything about the writing — think of it like judging a restaurant by how many plates came back dirty without asking how many were served. The analogy breaks down, of course, since a long turn is not simply more of the same turn. `MEASUREMENTS.md` has the rates and I am deliberately not quoting one here.

Measure the density, not the count.

---

## ⚠️ Known limits

**Organised by axis, because that is what makes them legible.** `labelled_opening` is not a tagger — it matches a shape, not a part of speech, and it will be wrong at the edges. `ask_not_last` says nothing about the order of several asks; it only notices one stranded above the rest. I apologise for both, and neither is on a schedule to be fixed.

**The hit rate is roughly four fifths structure, and that number is a description rather than a judgement.** The A/B run found that the four fifths tracks what a reply was *for* rather than how it was written — so the split describes the output and not its quality. The judgement lives in the blind discrimination test, and that test covers voicing only. Those two facts sit uncomfortably together and I would rather leave them uncomfortable than smooth them.

**The largest limit is the one the section on the two axes named, and it should be stated as it now stands rather than as it once stood.** A card can decline a built-in rule and write one of its own, and the vocabulary it writes in counts words and sentences and asks whether a block poses a question — so the compiled rules remain the only place a check like `clause_symmetry` can live, and a card wanting something outside both that vocabulary and a `POSTPROC` regex still has nowhere to put it. That is narrower than it was, which I should say, and still real.

**Both directions are the card marking its own homework.** A decline lowers that card's score and an assertion raises it — both are worth reading with the reason attached, and that is exactly why the syntax requires one. `MEASUREMENTS.md` has the runs, the caveats, and what the numbers do not support.

- **Key takeaways.**
  - **Precision.** `labelled_opening` and `ask_not_last` are shape matchers, not analysers.
  - **The split.** Four fifths structure describes the corpus, not the quality.
  - **Self-scoring.** `@gate` and `@shape` both move a card's own score, which is why reasons are mandatory.

Narrower than it was. Still a limit.

---

## 🗂 Layout

| path | what |
|---|---|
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
