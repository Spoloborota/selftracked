# The plugin epic after the 2026-10-03 rulings: order of work

Date (UTC): 2026-10-03. Epic `plugin-implementation`, stories S3 ("the
plugin arrives") and S4 ("adoption hardening", opened 2026-10-03). This
document fixes the order in which the remaining work is done and why;
the records themselves — scope, notes, evidence — live in the tracker
(`strk show <id>`), and this document does not restate them. It
supersedes the order section of `docs/research/2026-09-28-s3-application-plan.md`
(section 3) where the two differ.

## What changed on 2026-10-02 and 2026-10-03

- The accepted plugin proposal is corrected in place before it is
  applied: #408 (the correction-and-lifecycle amendment, targeting the
  proposal's After text) lands before #381 (the application), so every
  sentence enters the spec once (`docs/research/2026-10-02-three-plugin-risks-validated.md`,
  Risk 1, "Decision"). #381's Before-text rebase to 3.165 is done
  (commit `16ba68e`).
- The thirteen adoption-friction findings are all real and none was
  downgraded (`docs/research/2026-10-02-adoption-friction-review.md` and
  the group A-D documents it is grounded by through #411). The owner
  ruled on 2026-10-03 that every fix and every fork is taken as those
  documents recommend, and that the plugin is not offered to adopters
  until most are resolved. Story S4 carries one task per fork
  (#412-#424); the no-decision fixes ride the existing S3 tasks by
  appended notes.
- The update order of #409 is reversed: the binary first, then the
  plugin, then a new session; auto-update stays off.

## Order of work

Each step keeps `make gates` at exit 0 in every commit; every normative
text goes through an independent verifier before its commit; the review
tier follows `.claude/critic-lenses.md` §0; nothing is pushed.

1. **S3, the texts.** #408 as one or two full-class proposals against
   `openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md`,
   carrying the lifecycle clauses, the per-project enablement, the stage
   4 and 6 choices (#424), `STATE.md` under the instance (#423) and the
   removal of the user-scope sentences; then #381 applies the corrected
   proposal whole (Edit 8 and the settings-fence part of Edit 11 still
   ride #382's commit). The "research it first" clause leaves the rule
   template, the installed copy and the golden in the same stretch
   (#418, part 1), before the rule text is lifted into the plugin.
2. **S3, the code.** #382 (the plugin directory, with the reminder
   before the state, the past-the-cap pointer and one PreToolUse
   dispatcher), then #406 (the version gate amendment and script), #383
   (init narrowed, the path-scoped R18 predicate, the `STATE.md`
   resolver), #384 and #409 (the riders and the plugin README, now also
   carrying the one-writer statement, the permanence statement, the
   uninstall recipe, the journal paragraph and the "What runs on your
   machine" section).
3. **S3, verification and this repository's cutover.** #257's live rows,
   #385, then #386 (the FULL round over S3) and `story done`. The
   cutover is self-hosting, not an offer to adopters, so it precedes S4.
4. **S4, the release blockers.** #412 (honest, self-describing
   migration: only binaries in the field can print the new lines), the
   `strk uninstall` verb of #419, #420's disclosure section and the
   `create`-event prefix of #419. These gate #226 together with the
   pre-publication audit and sweep already recorded there.
5. **S4, the tracker-core amendments**, in dependency order: #414
   (divergence recipe and the safe auto-load), #415 (R5 and
   `--corrects`), #416 (one tracker branch), #417 (review churn and
   §8.2's counts), #418 part 2 (the narrowed §11.3), #422 (the journal
   digest), #413 (the explicit schema bump, superseding D12), #420's
   §11.4 opt-in (with the cutover's follow-up), #421 (criteria
   provenance, decided before publication); and the two small items
   filed from the risks named with #411 on 2026-10-03 — #425 (the
   pre-commit guards the unborn branch) and #426 (§8.2's diff-line
   counts, a light amendment) — taken whenever a commit touches their
   files. Each is its own proposal;
   each S4 story close takes its own round per §0.
6. **Release.** #226's sequence — audit, push, adoption rehearsal, tag —
   with the runbook's binary-first update order and `stable`
   fast-forwarded after the archives are published.

## Why this order

- Texts before code: non-negotiable 1 (the proposal exists first, the
  code lands after), and #408 before #381 so the spec never holds a
  sentence the rulings already contradict.
- Cutover before S4: the FULL round of #386 reviews the plugin as
  applied, and this repository running on it is the first live
  verification; S4's amendments change the tracker core and are better
  reviewed against a plugin that already exists.
- #412 ahead of every other S4 item: it is the only change whose value
  is lost if it misses the first release.
- #413 late in S4: it supersedes a ratified clause and the owner is its
  ratifier; its code depends on #412's header field.

## Not checked

- Effort figures in the group documents are estimates; none was
  re-measured here.
- Whether #408 fits one full-class proposal is known only at drafting.
