-- selftracked dump schema_version=4 tasks=2 artifacts=0 since=0.1.0 body_sha256=36565e6775819c0be8ba7f656692d14c101612fab6ce6c1d066c24e258c4e393
-- selftracked schema, version 4.
--
-- Verbatim from the specification's §5. This file is the single compiled-in
-- source: the serializer emits it into every dump, and the loader refuses a
-- dump whose DDL block does not match it byte for byte. Editing it is a
-- schema version change, never a patch.
--
-- Do not reformat. Byte equality is the contract.

-- 5.1 meta: instance facts + tool configuration. User-editable keys go ONLY
-- via `config`; system keys (schema_version, events_archived_through,
-- active_verb) are written solely by their owning verbs/machinery.
CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT NOT NULL) STRICT, WITHOUT ROWID;
-- Configuration keys (production_globs 'internal/** cmd/**', idle_days '14',
-- prime_cap '20'; seeded by `init` — §9) are edited only via `config`. A SECOND
-- population arrives with schema v2 (amendment
-- `verify-gains-an-install-partition-and-the-schema-moves-to-2`): the six
-- adoption-record keys adopt.binary_channel, adopt.gitignore,
-- adopt.instruction_host, adopt.sql_denial, adopt.session_delivery and
-- adopt.hooks_mode, each with a closed value vocabulary (§6.2), each seeded
-- by `init` at the EMPTY string, which means "no choice recorded" and is the
-- one value `config set` cannot write — §7's R19 is that value's reader. The
-- prefix is a namespace and not decoration: adoption facts and tuning knobs
-- have different writers, readers and domains, and `config ls` prints them as
-- two populations. Schema v4 adds `tracker_branch` (amendment
-- `schema-version-4`, task #494): the branch every tracker write is made on,
-- seeded by `init` at the EMPTY string, which enforces no branch and, unlike
-- an adoption key, `config set` can write back. 'active_verb' is
-- transaction-internal: written
-- and deleted by `epic close` INSIDE its own transaction (crash ⇒ rollback
-- removes it), and the serializer additionally excludes the key defensively,
-- so it can never reach a dump even if a bug leaks it. The INBOUND
-- direction is guarded too: `load` refuses any meta key outside the
-- closed key set OF THE DUMP'S OWN SCHEMA VERSION, `active_verb` included
-- (§8.5 item 3, amendments `load-validates-meta-against-a-closed-key-set`
-- and `verify-gains-an-install-partition-and-the-schema-moves-to-2`) —
-- outbound exclusion alone left the key plantable through the load door.

-- 5.2 path_dictionary: (class, scope) → repo-relative root
-- [RESOLVED-BY-EVIDENCE: docs/research/2026-07-18-design-forks-evidence.md D1].
CREATE TABLE path_dictionary (
  class TEXT NOT NULL, scope TEXT NOT NULL DEFAULT '',
  root  TEXT NOT NULL,
  ephemeral INTEGER NOT NULL DEFAULT 0 CHECK (ephemeral IN (0,1)),
  note  TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (class, scope)
) STRICT, WITHOUT ROWID;
-- "Repo-relative" is ENFORCED at every door that writes this column
-- (amendment `path-roots-are-bounded-to-the-repository`): `paths set`,
-- `paths move` and `import` all refuse (exit 1) a root that is absolute,
-- escapes the repository after cleaning (a leading `..` segment), or
-- cleans to `.` — the whole-repository root would make the class's R3
-- check a duplicate of R2 and let the root itself be filed as an
-- artifact. The stored form is cleaned, forward-slash, and every
-- consumer resolves it against the repository root; a row violating the
-- bound (raw SQL, a legacy artifact) is an integrity finding for R2, not
-- a resolvable path. A root containing a BACKSLASH anywhere is refused at
-- every door too (amendment `path-roots-refuse-backslash`): `\` is a
-- separator on Windows and a legal name byte on unix, and a byte whose
-- meaning flips with the platform cannot enter a portable dictionary.
-- init seed (default scope; init CREATES every root so a fresh repo verifies
-- green), each under the instance directory `.selftracked/`:
-- research→.selftracked/docs/research · adr→.selftracked/docs/decisions ·
-- workdir→.selftracked/work (ephemeral) · run→.selftracked/work/runs
-- (ephemeral) · report→.selftracked/work/reports. Additional classes/scopes
-- (e.g. src→ a code root, enabling `stale` over source files) are added by the
-- adopter via `paths set` — documented in the agent contract the plugin
-- carries. Scope roots should be
-- disjoint per class: `paths set` warns when two scopes of the SAME class
-- overlap (ownership ambiguity). Different classes nesting (runs under a
-- workdir root) is normal and silent — the seed itself does it.
-- `paths set` does NOT create the root directory (amendment
-- `paths-set-does-not-create-the-root`): it registers the row, warns on
-- STDERR when the root does not exist, and exits 0 with the row written.
-- The creation above is the SEED's alone, and init writes an empty
-- `.gitkeep` into each seeded root, to be tracked — which is what carries
-- those roots through a clone (the class READMEs are not init's: the
-- layout stage offers them, §9). A directory created by a verb and left
-- empty is tracked by
-- nothing, so creating one here would make the instance green on the
-- machine that ran the verb and red on every other. Until the adopter
-- creates the root and puts a tracked file in it, R2 reports the row: that
-- red is the stated contract, not a defect.

-- 5.3 epics
CREATE TABLE epics (
  slug TEXT PRIMARY KEY,
  goal TEXT NOT NULL CHECK (goal <> ''),
  status TEXT NOT NULL DEFAULT 'BACKLOG'
    CHECK (status IN ('BACKLOG','ACTIVE','PAUSED','CLOSED','DISSOLVED')),
  status_note TEXT NOT NULL DEFAULT '',
  close_sweep TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  CHECK ((close_sweep <> '') = (status = 'CLOSED')),
  CHECK (status NOT IN ('PAUSED','DISSOLVED') OR status_note <> '')
) STRICT, WITHOUT ROWID;
-- The pause/dissolve why lives in a CHECK (binds every process), not a trigger.

-- 5.4 epic_criteria: executable acceptance. criterion starting with '$ ' is
-- RUNNABLE (a shell command; `criteria check` executes it and records the
-- result); otherwise it is owner-attested (met flipped by `criteria met` with
-- evidence). The runnable/attested split is explicit — recorded prose is never
-- presented as a machine-verified pass.
-- The prefix is the WHOLE classifier and its boundary is inclusive: a
-- criterion whose entire text is the two characters '$ ' is runnable with an
-- empty command, never an attested one (amendment
-- `runnable-criteria-name-a-command`). Because that names no command,
-- `criteria add` REFUSES the shape — the bare prefix, or the prefix followed
-- by whitespace only — as a `usage` refusal at exit 1, and so does
-- `criteria edit` (amendment `a-criterion-can-be-corrected`), and so does
-- `criteria approve`. Those three doors are the only places it is refusable
-- in its own name, and a stored one is not
-- permanent: `epic_criteria` still has no delete, so the ROW cannot be
-- removed, but since that amendment its TEXT can be rewritten in place, which
-- is the repair for a shape another door seated. Until it is repaired it is
-- a criterion no surface settles honestly (a loaded runnable text §8.1's
-- door refuses is another, §6.2) —
-- `criteria met` refuses it as runnable, `criteria approve` refuses it as
-- `add` does, and `criteria check` and §6.4's close condition (3) refuse or
-- block on it as unapproved (§6.2). Rows reaching the table by another door
-- (`import`, §8.5 `load`, raw SQL) are classified, not attested: they execute
-- once this machine approved their text, and the evidence recorded says so.
CREATE TABLE epic_criteria (
  epic TEXT NOT NULL REFERENCES epics(slug),
  seq INTEGER NOT NULL,
  criterion TEXT NOT NULL CHECK (criterion <> ''),
  met INTEGER NOT NULL DEFAULT 0 CHECK (met IN (0,1)),
  evidence TEXT NOT NULL DEFAULT '',
  commits TEXT NOT NULL DEFAULT '',  -- '<sha>..<sha>' | '<sha>' | 'legacy: <why>' (§5.7's forms)
  CHECK (met = 0 OR evidence <> ''),
  PRIMARY KEY (epic, seq)
) STRICT, WITHOUT ROWID;

-- 5.5 tasks: the backlog.
CREATE TABLE tasks (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  title TEXT NOT NULL CHECK (title <> ''),
  status TEXT NOT NULL DEFAULT 'NEEDS-TRIAGE'
    CHECK (status IN ('OPEN','IN-REVIEW','NEEDS-TRIAGE','DONE','WONT-DO','DUPLICATE','LABEL')),
  status_note TEXT NOT NULL DEFAULT '',
  parked TEXT NOT NULL DEFAULT '',    -- non-empty = deferred with this reason;
                                      -- excluded from ready; set via park/unpark
  dup_of INTEGER REFERENCES tasks(id),
  epic TEXT REFERENCES epics(slug),
  story TEXT,                         -- the story this task belongs to, inside
                                      -- `epic`; NULL = unattributed. Written by
                                      -- create/edit --story, cleared by --detach
  created_at TEXT NOT NULL, updated_at TEXT NOT NULL,
  CHECK ((status = 'DUPLICATE') = (dup_of IS NOT NULL)),
  CHECK (status NOT IN ('DONE','WONT-DO') OR status_note <> ''),
  CHECK (dup_of IS NULL OR dup_of <> id),
  CHECK (parked = '' OR status IN ('OPEN','NEEDS-TRIAGE')),
  -- a story id without its epic names no row (the 33 unresolvable prose
  -- references this column replaces), so the pair travels together:
  CHECK (story IS NULL OR epic IS NOT NULL),
  FOREIGN KEY (epic, story) REFERENCES stories(epic, id)
) STRICT;
-- dup_of must point at a task that is NOT itself DUPLICATE (no chains/cycles):
-- refused by set-status and re-checked by R7. Any status transition clears
-- `parked` automatically (events-logged) — a parked task never trips the
-- parked-CHECK on close-out, and parking never outlives triage/completion.
-- OPEN (workable; parked≠'' = deferred-but-open) · IN-REVIEW (awaiting the PO,
-- incl. tasks that ARE questions) · NEEDS-TRIAGE (unknown is data; prime
-- surfaces a triage queue) · DONE (note = what closed it) · WONT-DO (note =
-- reopen trigger) · DUPLICATE (dup_of = canonical) · LABEL (reserved marker id;
-- no lifecycle; hidden from list/ready). No 'question' kind
-- [RESOLVED-BY-EVIDENCE: forks doc D8].

-- 5.6 task_links (created by `rel`; the 'duplicates' type is written ONLY by
-- set-status --dup-of and removed ONLY by reopen — rel does not offer it).
-- A RE-AFFIRMATION replaces the edge (amendment
-- `duplicate-reaffirm-replaces-the-edge`): `set-status DUPLICATE --dup-of` on
-- a task already DUPLICATE deletes the existing duplicates edge and inserts
-- the new one in the SAME transaction, so exactly one edge per DUPLICATE task
-- ever exists (R7's invariant) and a same-target repeat is a clean self-edge
-- rather than a raw PRIMARY KEY abort. That is set-status maintaining the edge
-- it alone writes, not a widening of the remover set: no other verb gains
-- deletion rights, and reopen stays the only remover of a DUPLICATE task's
-- edge outside re-affirmation.
CREATE TABLE task_links (
  from_task INTEGER NOT NULL REFERENCES tasks(id),
  to_task   INTEGER NOT NULL REFERENCES tasks(id),
  type TEXT NOT NULL CHECK (type IN ('depends','relates','supersedes','duplicates')),
  note TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (from_task, to_task, type),
  CHECK (from_task <> to_task)
) STRICT, WITHOUT ROWID;
-- 'relates' is symmetric: stored once, queried in both directions by every verb.
-- `rel add` refuses: cycles (depends/supersedes) and depends/supersedes targets
-- in status LABEL or DUPLICATE (a LABEL can never become terminal; a DUPLICATE
-- masks its canonical). Acyclicity is computed PER LINK TYPE (amendment
-- `cycle-scope-is-stated`): the depends graph and the supersedes graph are each
-- acyclic on their own, a loop mixing the two types is a LEGAL state, and
-- `rel cycles` reports per-type cycles only. The two types answer different
-- questions — ordering work versus replacing it — so a mixed loop asserts no
-- contradiction the way a same-type loop does; without the scope, "refuses
-- cycles" reads equally as a union claim and an auditor would call the accepted
-- mixed loop a defect.

-- 5.7 stories & worklog
CREATE TABLE stories (
  epic TEXT NOT NULL REFERENCES epics(slug),
  id TEXT NOT NULL CHECK (id GLOB 'S[0-9]*'),
  title TEXT NOT NULL CHECK (title <> ''),
  status TEXT NOT NULL DEFAULT 'PLANNED'
    CHECK (status IN ('PLANNED','READY','BLOCKED','IN-PROGRESS','DONE','DISSOLVED')),
  dod TEXT NOT NULL DEFAULT '',   -- inputs/outputs are story_artifacts rows
                                  -- (amendment stories-link-their-artifacts)
  blocked TEXT NOT NULL DEFAULT '',
  CHECK (NOT (status = 'IN-PROGRESS' AND blocked <> '')),
  PRIMARY KEY (epic, id)
) STRICT, WITHOUT ROWID;
CREATE UNIQUE INDEX wip_one_per_epic ON stories(epic) WHERE status = 'IN-PROGRESS';

CREATE TABLE worklog (
  epic TEXT NOT NULL REFERENCES epics(slug),
  seq INTEGER NOT NULL,
  story TEXT NOT NULL,      -- story id, or 'V-<n>' (post-close rows; verb refuses
                            -- V-rows unless the epic is CLOSED). FK-free by
                            -- design (composite target + V-rows); guarded by R4.
  date TEXT NOT NULL,
  state TEXT NOT NULL CHECK (state IN ('IN-PROGRESS','DONE','BLOCKED-ON-OWNER','DISSOLVED')),
  commits TEXT NOT NULL DEFAULT '',  -- '<sha>..<sha>' | '<sha>' | 'legacy: <why>'
  gate TEXT NOT NULL DEFAULT '', review TEXT NOT NULL DEFAULT '',
  corrects INTEGER,                  -- NULL normally; a correction row names the seq it corrects
  note TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (epic, seq)
) STRICT, WITHOUT ROWID;
-- Episode history, not a status home. Episode rows are written BY THE STORY
-- VERBS: `story start` appends an IN-PROGRESS row, `story block` a
-- BLOCKED-ON-OWNER row (reason in note), `story dissolve` a DISSOLVED row,
-- `story done` the DONE row with commits — the ledger seeds itself and a
-- story's last row is terminal exactly when the story is (close rule 2 is
-- satisfiable by construction). Manual `worklog add` is for two cases only:
-- V-rows (CLOSED epics) and correction rows (`--corrects N`) — a correction
-- may target any story incl. terminal ones, must name the corrected seq —
-- always the seq of an ORIGINAL (non-correction) row: correcting a
-- correction is a second correction of the same original, so chains cannot
-- form and "what a correction means" never recurses. For R5 an original and
-- its corrections are one family, read through its latest non-empty commits
-- cell (§7, amendment `r5-honours-a-correction-row`). Correction volume is
-- unbounded by design; the dump diff is where a correction flood is visible
-- (no rule treats N corrections of one row as anomalous). A correction row
-- is excluded from state-consistency accounting BY NAME: from R6, from R10's
-- idle-clock (an unrelated historical correction must not reset an ACTIVE
-- epic's idle timer), from §6.4 close rule (2) (a correction mirroring a
-- non-terminal row appended after a story's DONE row does not reopen the
-- story — without this exclusion an append-only ledger could never close the
-- epic again), and from §6.4 close rule (5)'s DONE-with-commits witness,
-- which must be an ORIGINAL row: a correction mirrors the state of the row
-- it corrects and testifies to nothing about whether the work landed
-- (amendment `close-conditions-state-their-qualifiers`). That fourth member
-- is LATENT-DEFENSIVE and is listed anyway: every sanctioned door forces the
-- original DONE row's commits non-empty (`story done --commits` is required;
-- neither `import` reader carries a `corrects` cell), so no reachable state
-- turns on it, and what it binds is the raw-SQL and §8.5 `load` producers
-- §1.1 leaves open. Listing it is what makes this a CLOSED list rather than
-- a three-quarters-closed one, which is how the omission survived: a reader
-- reconciling the code against a list of three read the fourth conjunct as
-- an undocumented deviation. Rework of a DONE story = a NEW story; the old
-- story's history stays true.
-- The `commits` three-form domain declared above is GATED AT WRITE TIME
-- (amendment `worklog-commits-shape-is-gated`): every door writing a commits
-- cell — `story done --commits` and `worklog add --commits` — REFUSES a value
-- matching none of the three forms (a sha of 7-40 hex digits, <sha>..<sha>,
-- 'legacy: <why>') as a verb-body `usage` refusal at exit 1 (§6.1). The check
-- is GRAMMAR ONLY: no resolution against the repository at write time, so the
-- write verbs gain no git dependency and R5 keeps the resolution obligation
-- post-hoc. The enforcement landed (amendment
-- `landed-code-clears-its-riders`). Why the gate is worth a
-- sentence: without it a mistyped cell exits 0 and reddens the instance —
-- R5 splits prose into one violation per word, and the worklog being
-- append-only, the repair is one more row, a correction whose own commits
-- cell supersedes the typo (§7). The gate converts that lasting red into an
-- immediate, correctable refusal.

-- 5.8 artifacts & links
CREATE TABLE artifacts (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  class TEXT NOT NULL, scope TEXT NOT NULL DEFAULT '',
  relpath TEXT NOT NULL,
  archived INTEGER NOT NULL DEFAULT 0 CHECK (archived IN (0,1)),
  note TEXT NOT NULL DEFAULT '',
  FOREIGN KEY (class, scope) REFERENCES path_dictionary(class, scope),
  UNIQUE (class, scope, relpath)
) STRICT;

CREATE TABLE task_artifacts (
  task INTEGER NOT NULL REFERENCES tasks(id),
  artifact INTEGER NOT NULL REFERENCES artifacts(id),
  role TEXT NOT NULL CHECK (role IN
    ('home','origin-research','evidence','grounding','decision-package','adr',
     'workdir','output','report','run')),   -- closed vocabulary [DECIDED]
  note TEXT NOT NULL DEFAULT '',            -- free prose describing the link
  PRIMARY KEY (task, artifact)
) STRICT, WITHOUT ROWID;
CREATE TABLE epic_artifacts (
  epic TEXT NOT NULL REFERENCES epics(slug),
  artifact INTEGER NOT NULL REFERENCES artifacts(id),
  role TEXT NOT NULL CHECK (role IN
    ('home','origin-research','evidence','grounding','decision-package','adr',
     'workdir','output','report','run')),
  note TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (epic, artifact)
) STRICT, WITHOUT ROWID;
CREATE TABLE story_artifacts (
  epic TEXT NOT NULL,
  story TEXT NOT NULL,
  artifact INTEGER NOT NULL REFERENCES artifacts(id),
  role TEXT NOT NULL CHECK (role IN
    ('home','origin-research','evidence','grounding','decision-package','adr',
     'workdir','output','report','run')),
  note TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (epic, story, artifact),
  FOREIGN KEY (epic, story) REFERENCES stories(epic, id)
) STRICT, WITHOUT ROWID;
-- role='home': a task's, an epic's or a story's narrative home(s); several
-- legal; a dangling home
-- is unrecordable (the artifact must exist to be linked). R13 warns about OPEN
-- tasks that carry no epic and no home, and reads task homes only; an
-- epic-scoped task's narrative lives in its epic's trail, and `create --home`
-- seats a home at the door. A story's inputs and outputs
-- are its own rows here (amendment stories-link-their-artifacts): inputs are
-- grounding/origin-research/evidence, outputs output/report/adr, from the one
-- closed vocabulary above. Pointers to non-file targets
-- (a worklog row, a prose section) are notes, not links — documented limitation.

-- 5.9 events: append-only audit; entity uses §4 grammar (verb-validated;
-- R8) — except the instance-scoped `paths`, `config` and `gate-skip`
-- events, whose entity carries the affected token verbatim (a dictionary
-- row or a configuration key has no §4 form; a gate skip has no entity at
-- all, so it carries a fixed instance token and records its moment in
-- detail); R8 skips those three by event type.
CREATE TABLE events (
  seq INTEGER PRIMARY KEY AUTOINCREMENT,
  at TEXT NOT NULL, entity TEXT NOT NULL,
  event TEXT NOT NULL CHECK (event IN
    ('create','edit','set-status','reopen','park','unpark','rel','link','unlink',
     'archive','unarchive','story','worklog','criteria','epic','paths','config',
     'import','gate-skip')),
  detail TEXT NOT NULL DEFAULT ''
) STRICT;
CREATE INDEX events_entity ON events(entity);
-- R8/R12 and per-entity `log` filter by entity; without this index R12 goes
-- quadratic with history (measured: seconds at year-5 event volume vs
-- milliseconds indexed — long-horizon research doc). Part of the canonical
-- DDL, so it rides in every dump.
-- `detail` contract: the verb's human-readable payload, VERBATIM — for
-- status transitions the `--note` text, for `story` events the block reason
-- / unblock resolution, and for `create` the title PLUS the `--note` text
-- when one was given (amendment `create-notes-reach-the-trail`), title and
-- note EACH bounded to the same 40-rune prefix `edit` keeps (amendment
-- `exit-has-a-verb-and-the-trail-keeps-a-prefix`, task #419, superseding
-- that amendment's "the note rides unbounded"): the prefix still shows
-- that a note existed and how it began, the full text lives in the row
-- and in every dump committed while the row held it, and an edited note
-- leaves at most a prefix at HEAD rather than its whole text — the same
-- stated limitation `edit` carries, a value overwritten before any commit
-- surviving only as its prefix (§8.3).
-- The create clause is not decoration: `create --note` writes the same
-- single overwritten `status_note` column a transition note does, so a
-- detail carrying the title alone let the first later `set-status` without
-- `--note` erase the value from every surface at once — column, dump and
-- trail — and the guarantee at the end of this comment held for every entry
-- path except that one. The note is written HERE rather than read back at
-- the transition, because a `set-status` row's detail is the `--note` text
-- and a transition logging some earlier verb's note would be a second
-- contract on one field. For `edit`: the changed field names with old→new
-- values, EACH bounded to a short stated prefix ('…' marked) — edit is
-- ungated and its fields are unbounded prose, so verbatim copies would
-- pour essay-sized text into events forever; the full NEW value lives in
-- the entity row itself (and every committed dump), the full OLD value in
-- the prior committed dump — events carry pointers, not archives. Stated
-- limitation: a value overwritten twice within one session never reaches
-- a commit and survives only as its bounded prefix (state trails git by
-- one commit — §8.3). Because events are
-- append-only while `tasks.status_note` is a single overwritten column,
-- the events trail is where superseded verdicts survive (a task cycling
-- IN-REVIEW twice keeps verdict A here when the column moves on to B) —
-- this is what makes the trail, not the column, the ratification record.

-- Append-only + no-delete. worklog & events: no UPDATE, no DELETE. Entity
-- tables (tasks, epics, stories, epic_criteria, artifacts,
-- path_dictionary): no DELETE ("history is moved, never deleted" is
-- schema-enforced; import only INSERTs, so no conflict). The LINK tables
-- (task_links, task_artifacts, epic_artifacts, story_artifacts) carry no
-- delete trigger:
-- link rows are current relations whose audit history is the events trail
-- (rel/link/unlink events), and their sanctioned deleters — `rel rm`,
-- `unlink`, `reopen` for the duplicates link — could not exist otherwise
-- (nor could R7's one-to-one rule survive a reopen).
CREATE TRIGGER worklog_no_update BEFORE UPDATE ON worklog
  BEGIN SELECT RAISE(ABORT,'worklog is append-only'); END;
CREATE TRIGGER worklog_no_delete BEFORE DELETE ON worklog
  BEGIN SELECT RAISE(ABORT,'worklog is append-only'); END;
CREATE TRIGGER events_no_update BEFORE UPDATE ON events
  BEGIN SELECT RAISE(ABORT,'events is append-only'); END;
CREATE TRIGGER events_no_delete BEFORE DELETE ON events
  BEGIN SELECT RAISE(ABORT,'events is append-only'); END;
CREATE TRIGGER tasks_no_delete BEFORE DELETE ON tasks
  BEGIN SELECT RAISE(ABORT,'tasks: history is moved, never deleted'); END;
CREATE TRIGGER epics_no_delete BEFORE DELETE ON epics
  BEGIN SELECT RAISE(ABORT,'epics: history is moved, never deleted'); END;
CREATE TRIGGER stories_no_delete BEFORE DELETE ON stories
  BEGIN SELECT RAISE(ABORT,'stories: history is moved, never deleted'); END;
CREATE TRIGGER epic_criteria_no_delete BEFORE DELETE ON epic_criteria
  BEGIN SELECT RAISE(ABORT,'epic_criteria: history is moved, never deleted'); END;
CREATE TRIGGER artifacts_no_delete BEFORE DELETE ON artifacts
  BEGIN SELECT RAISE(ABORT,'artifacts: history is moved, never deleted'); END;
CREATE TRIGGER path_dictionary_no_delete BEFORE DELETE ON path_dictionary
  BEGIN SELECT RAISE(ABORT,'path_dictionary: history is moved, never deleted'); END;

CREATE TRIGGER worklog_seq_contiguous BEFORE INSERT ON worklog
  WHEN NEW.seq <> (SELECT COALESCE(MAX(seq),0)+1 FROM worklog WHERE epic = NEW.epic)
  BEGIN SELECT RAISE(ABORT,'worklog seq must be contiguous per epic'); END;

-- Transition matrices (UPDATE paths). INSERT paths are deliberately open for
-- import (§1.1); R12 is the compensating detection control.
CREATE TRIGGER tasks_transition BEFORE UPDATE OF status ON tasks
  WHEN NOT (OLD.status = NEW.status
    OR (OLD.status='OPEN'         AND NEW.status IN ('IN-REVIEW','NEEDS-TRIAGE','DONE','WONT-DO','DUPLICATE'))
    OR (OLD.status='IN-REVIEW'    AND NEW.status IN ('OPEN','NEEDS-TRIAGE','DONE','WONT-DO','DUPLICATE'))
    OR (OLD.status='NEEDS-TRIAGE' AND NEW.status IN ('OPEN','IN-REVIEW','DONE','WONT-DO','DUPLICATE'))
    OR (OLD.status IN ('DONE','WONT-DO','DUPLICATE') AND NEW.status='OPEN'))
  BEGIN SELECT RAISE(ABORT,'illegal status transition '||OLD.status||' -> '||NEW.status); END;

-- Leaving IN-REVIEW consumes an owner verdict; the ratification note must be
-- present (§6.2 set-status). Schema tooth for non-emptiness only — verdict
-- freshness/truthfulness stays with the verb and the events trail. The
-- legal-target clause keeps this trigger silent on matrix-ILLEGAL
-- transitions so tasks_transition reports those regardless of firing order
-- (SQLite trigger order is not a documented contract; empirically the
-- last-created same-event trigger fires first, which would otherwise turn
-- "illegal transition" errors into misleading "supply --note" ones).
CREATE TRIGGER tasks_inreview_exit_note BEFORE UPDATE OF status ON tasks
  WHEN OLD.status='IN-REVIEW'
   AND NEW.status IN ('OPEN','NEEDS-TRIAGE','DONE','WONT-DO','DUPLICATE')
   AND TRIM(NEW.status_note) = ''
  BEGIN SELECT RAISE(ABORT,'leaving IN-REVIEW requires the owner verdict in --note'); END;

CREATE TRIGGER stories_transition BEFORE UPDATE OF status ON stories
  WHEN NOT (OLD.status = NEW.status
    OR (OLD.status='PLANNED' AND NEW.status IN ('READY','BLOCKED','DISSOLVED'))
    OR (OLD.status='READY'   AND NEW.status IN ('IN-PROGRESS','BLOCKED','DISSOLVED'))
    OR (OLD.status='BLOCKED' AND NEW.status IN ('READY','DISSOLVED'))
    OR (OLD.status='IN-PROGRESS' AND NEW.status IN ('DONE','BLOCKED','DISSOLVED')))
  BEGIN SELECT RAISE(ABORT,'illegal story transition '||OLD.status||' -> '||NEW.status); END;
-- DONE and DISSOLVED are terminal: no out-edges — story reopening is
-- schema-illegal on the UPDATE path, matching §5.7's rework-is-a-new-story rule.

CREATE TRIGGER epics_transition BEFORE UPDATE OF status ON epics
  WHEN NOT (OLD.status = NEW.status
    OR (OLD.status='BACKLOG' AND NEW.status IN ('ACTIVE','DISSOLVED'))
    OR (OLD.status='ACTIVE'  AND NEW.status IN ('PAUSED','CLOSED','DISSOLVED'))
    OR (OLD.status='PAUSED'  AND NEW.status IN ('ACTIVE','CLOSED','DISSOLVED')))
  BEGIN SELECT RAISE(ABORT,'illegal epic transition '||OLD.status||' -> '||NEW.status); END;
-- CLOSED and DISSOLVED are terminal; there is deliberately no epic reopen —
-- post-close work = V-rows; a revived goal = a new epic (§17).

-- Close stamping is verb-gated (accident guard — see §1.1 for its honest
-- strength: it stops mistakes, not a deliberate raw-SQL writer, whom R12 and
-- the dump review surface detect instead):
CREATE TRIGGER epics_close_gate BEFORE UPDATE OF status, close_sweep ON epics
  WHEN (NEW.status='CLOSED' OR NEW.close_sweep <> OLD.close_sweep)
   AND COALESCE((SELECT value FROM meta WHERE key='active_verb'),'') <> 'epic-close'
  BEGIN SELECT RAISE(ABORT,'CLOSED/close_sweep are written only by epic close'); END;

CREATE VIEW v_ready AS
  SELECT t.* FROM tasks t
  WHERE t.status = 'OPEN' AND t.parked = ''
    AND NOT EXISTS (SELECT 1 FROM task_links l JOIN tasks d ON d.id = l.to_task
                    WHERE l.from_task = t.id AND l.type = 'depends'
                      AND d.status NOT IN ('DONE','WONT-DO','DUPLICATE'))
  ORDER BY t.id;
CREATE VIEW v_backlog AS
  SELECT id, '#'||id AS ref, title, status, status_note, parked, epic
  FROM tasks WHERE status <> 'LABEL' ORDER BY id;
INSERT INTO meta (key, value) VALUES ('adopt.binary_channel', '');
INSERT INTO meta (key, value) VALUES ('adopt.gitignore', '');
INSERT INTO meta (key, value) VALUES ('adopt.hooks_mode', '');
INSERT INTO meta (key, value) VALUES ('adopt.instruction_host', '');
INSERT INTO meta (key, value) VALUES ('adopt.session_delivery', '');
INSERT INTO meta (key, value) VALUES ('adopt.sql_denial', '');
INSERT INTO meta (key, value) VALUES ('events_archived_through', '0');
INSERT INTO meta (key, value) VALUES ('idle_days', '14');
INSERT INTO meta (key, value) VALUES ('prime_cap', '20');
INSERT INTO meta (key, value) VALUES ('production_globs', 'internal/** cmd/**');
INSERT INTO meta (key, value) VALUES ('schema_version', '4');
INSERT INTO meta (key, value) VALUES ('tracker_branch', '');
INSERT INTO path_dictionary (class, scope, root, ephemeral, note) VALUES ('adr', '', 'docs/decisions', 0, '');
INSERT INTO path_dictionary (class, scope, root, ephemeral, note) VALUES ('report', '', 'work/reports', 0, '');
INSERT INTO path_dictionary (class, scope, root, ephemeral, note) VALUES ('research', '', 'docs/research', 0, '');
INSERT INTO path_dictionary (class, scope, root, ephemeral, note) VALUES ('run', '', 'work/runs', 1, '');
INSERT INTO path_dictionary (class, scope, root, ephemeral, note) VALUES ('workdir', '', 'work', 1, '');
INSERT INTO epics (slug, goal, status, status_note, close_sweep, created_at) VALUES ('corpus', 'the golden migration corpus fixture', 'ACTIVE', '', '', '2026-09-04T00:06:37Z');
INSERT INTO epic_criteria (epic, seq, criterion, met, evidence, commits) VALUES ('corpus', 1, 'an owner-attested criterion', 0, '', '');
INSERT INTO stories (epic, id, title, status, dod, blocked) VALUES ('corpus', 'S1', 'the first story', 'READY', 'inputs: docs/research/in.md; outputs: docs/research/out.md', '');
INSERT INTO stories (epic, id, title, status, dod, blocked) VALUES ('corpus', 'S2', 'the second story', 'PLANNED', '$ make gates --- outputs: a report', '');
INSERT INTO stories (epic, id, title, status, dod, blocked) VALUES ('corpus', 'S3', 'the third story', 'PLANNED', 'a plain definition of done', '');
INSERT INTO tasks (id, title, status, status_note, parked, dup_of, epic, story, created_at, updated_at) VALUES (1, 'an open task', 'OPEN', '', '', NULL, NULL, NULL, '2026-09-04T00:06:37Z', '2026-09-04T00:06:37Z');
INSERT INTO tasks (id, title, status, status_note, parked, dup_of, epic, story, created_at, updated_at) VALUES (2, 'a triage task', 'DONE', 'closed by the fixture', '', NULL, NULL, NULL, '2026-09-04T00:06:37Z', '2026-09-04T00:06:37Z');
INSERT INTO task_links (from_task, to_task, type, note) VALUES (1, 2, 'relates', '');
INSERT INTO events (seq, at, entity, event, detail) VALUES (1, '2026-09-04T00:06:37Z', 'epic:corpus', 'epic', 'create: the golden migration corpus fixture');
INSERT INTO events (seq, at, entity, event, detail) VALUES (2, '2026-09-04T00:06:37Z', 'epic:corpus', 'epic', 'active');
INSERT INTO events (seq, at, entity, event, detail) VALUES (3, '2026-09-04T00:06:37Z', 'epic:corpus/S1', 'story', 'add: the first story');
INSERT INTO events (seq, at, entity, event, detail) VALUES (4, '2026-09-04T00:06:37Z', 'epic:corpus/S2', 'story', 'add: the second story');
INSERT INTO events (seq, at, entity, event, detail) VALUES (5, '2026-09-04T00:06:37Z', 'epic:corpus/S1', 'story', 'ready');
INSERT INTO events (seq, at, entity, event, detail) VALUES (6, '2026-09-04T00:06:37Z', 'epic:corpus', 'criteria', 'add: an owner-attested criterion');
INSERT INTO events (seq, at, entity, event, detail) VALUES (7, '2026-09-04T00:06:37Z', '#1', 'create', 'an open task');
INSERT INTO events (seq, at, entity, event, detail) VALUES (8, '2026-09-04T00:06:37Z', '#2', 'create', 'a triage task');
INSERT INTO events (seq, at, entity, event, detail) VALUES (9, '2026-09-04T00:06:37Z', '#1', 'rel', 'add relates #2');
INSERT INTO events (seq, at, entity, event, detail) VALUES (10, '2026-09-04T00:06:37Z', '#2', 'set-status', 'closed by the fixture');
INSERT INTO events (seq, at, entity, event, detail) VALUES (11, '2026-09-04T00:06:37Z', 'epic:corpus/S3', 'story', 'add: the third story');
