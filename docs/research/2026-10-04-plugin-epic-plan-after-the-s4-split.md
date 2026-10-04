# The plugin epic after the S4 split: order of work

Date (UTC): 2026-10-04. Epic `plugin-implementation`. The owner ruled on
2026-10-04 that story S4 ("adoption hardening") is split in three, taking
option 3 of `docs/research/2026-10-04-s4-story-split-options.md` (section 4)
and its side findings as recorded on tasks #424, #423 and #319. This
document supersedes steps 4 and 5 of
`docs/research/2026-10-03-plugin-epic-plan.md` (section "Order of
work"); its other steps and its reasons stand. Scope, notes and
evidence live in the tracker (`strk show <id>`, `strk epic show
plugin-implementation`) and are not restated here. Counts are as of
dump bd55376a333a.

## The three stories

Each story keeps `make gates` at exit 0 in every commit, sends every
normative text through an independent verifier before its commit, and
closes with its own FULL round (`.claude/critic-lenses.md` section 0,
a story close). Nothing is pushed.

1. **S4 - release blockers and the execution boundary** (8 tasks),
   serves the push and the first tag. Order: #421 (the provenance
   gate is an owner decision taken before any push, so its options
   research opens the story), #446 (hostile PATH: proposal, scripts,
   gate cases, the linear settings scan), #412 (the self-describing
   migration), #420 (disclosure and inert correlation hooks), #425
   (the pre-commit on the unborn branch), #423 (the STATE.md resolver
   the spec already states), #419 (exit, permanence, the uninstall
   verb); the closing round also reads commit 8d164e9 for #438, which
   stays open until a CI run after the push.
2. **S5 - tracker-core amendments** (6 tasks), serves the offer to
   adopters. Order by dependency: #414, #415, #416, #422, #413 (the
   owner ratifies; its code needs #412's header field), #454.
3. **S6 - adoption texts, R18 and wording** (9 tasks), serves the
   offer; may run beside S5 once S4 closes. Order: #424 (confirm the
   landed text, record evidence, close), #418 part 2, #417 (after
   #423), #426, #455 with #458, #457, #459 with #319.

#411 closes with the last story that holds a friction task (S6); #257's
owner-run rows and #443's URL case stay with #226's release sequence.

## Why this split

The one reference round that closed in one run (#445: 32 paths, 77
rows) bounds each story; one story of 22 tasks sat at the scale of
round #386 (108 files, 176 rows), which froze nine forks and needed a
second round. The tag-hard and security work is reviewed first, as the
2026-10-03 plan's step 4 before step 5 already asked. The chains run
forward only: #412 before #413, #423 before #417.

## Not checked

- Round loads are estimates from the task notes; no S4 diff exists yet.
- Whether #426, #455 and #457 fit the light size class is known at
  drafting.
