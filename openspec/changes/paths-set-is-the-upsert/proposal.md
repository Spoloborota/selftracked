# Change: `paths set` on an existing (class, scope) is the upsert, and its event says so

Status: **accepted** · accepted by delegated ruling under the PO #139
autonomous regime 2026-08-10, overridable until push · raised 2026-07-27 by
the phase-2 second-pass divergence audit as the open question `SS-16` and
filed as task #118 (epic `hardening`) · applied the same day (spec rev 3.72 →
3.73; code and tests ride the same landing) · review tier FULL (plan §5,
D-EP7)

## Proposal

Target: `docs/v0-spec.md` §6.2's `paths` row. `SS-16` asks two questions the
specification never answered — whether `paths set` on a (class, scope) that
already exists re-roots it, and whether `ephemeral`/`note` stay mutable — and
the shipped door answers both by writing
`INSERT … ON CONFLICT (class, scope) DO UPDATE SET root, ephemeral, note`,
so the row is rewritten wholesale from the invocation and an omitted flag
clears the value the row held.

Delta, in two parts:

1. **The shipped semantics are ratified, not changed.** A re-set of an
   existing (class, scope) re-roots the row and rewrites `ephemeral` and
   `note` from the flags **as given**; omitted flags clear them. The
   invocation states the whole row. This is chosen over the alternatives —
   refusing a re-set, or merging only the flags present — because the
   dictionary offers no delete (`path_dictionary` carries a no-delete
   trigger and no verb removes a row), so re-setting is the ONLY repair
   route for a row created with a wrong `--note` or a wrong `--ephemeral`,
   and a merging upsert would make the wrong `--ephemeral` permanent. The
   flags default to their zero values in the flag package, so "as given" is
   also the only reading the door can implement without a second sentinel
   per flag.

2. **The event must record the re-root.** The re-set moves the root that R2
   checks for existence and that R3's ephemeral exemption reads, on a plain
   exit-0 call, and the `paths` event named only the new value — so the
   superseded root was recoverable from nowhere: the dump holds the current
   row, the events trail is append-only and held one side of the change, and
   no other verb writes that column. The event now logs the re-root as
   `old→new` with both operands bounded, which is §5.9's `detail` contract
   and the spelling `edit` already uses for every other old→new (task #102).

The ratification is the whole point of routing this through the amendment
flow rather than closing it as a code question: the behaviour does not
change, but until the sentence exists the door is undocumented, and the next
reader of §6.2 has to re-derive it from the SQL — which is how `SS-16` came
to be filed.

Out of scope, and stated so the next reader does not read silence as a
verdict: the class vocabulary stays open (§9, D14) and the overlap warning
still names one scope, not all of them (#98's item 9).

## Evidence anchor

Reproduced against the pre-fix binary in a scratch instance, 2026-08-10:

    $ selftracked paths set src internal --note 'the code root'
    $ grep path_dictionary .selftracked/dump.sql
    ... VALUES ('src', '', 'internal', 0, 'the code root');
    $ selftracked paths set src cmd            # no --note
    $ grep path_dictionary .selftracked/dump.sql
    ... VALUES ('src', '', 'cmd', 0, '');      # note cleared, root moved
    $ grep events .selftracked/dump.sql | tail -2
    ... 'src', 'paths', 'set src -> internal');
    ... 'src', 'paths', 'set src -> cmd');     # the replaced root is nowhere

Code, read this pass: `internal/verb/dict.go`'s `pathsSet` — the
`ON CONFLICT (class, scope) DO UPDATE SET root = excluded.root, ephemeral =
excluded.ephemeral, note = excluded.note` statement is the upsert this
proposal states; `internal/verify/rules_fs.go`'s R2 walk is the population it
moves; `internal/schema/ddl.sql`'s `path_dictionary` trigger is why no delete
exists to repair a row any other way.
