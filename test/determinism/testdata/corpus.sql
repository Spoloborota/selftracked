-- The fixed corpus the dump byte-determinism matrix serializes (§16, phase-4
-- §4). It is planted by raw INSERT rather than by verbs on purpose: a verb
-- reads the wall clock and a git object name, and a fixture carrying either
-- cannot have one digest on two runners. Every value here is a constant, so
-- the dump this corpus produces is a pure function of (this file, the
-- serializer, the compiled-in DDL) and nothing else.
--
-- Format: one statement per line, terminated by ';'. Blank lines and lines
-- beginning with '--' are ignored. The reader is deliberately trivial; a
-- corpus needing a real SQL splitter would be a corpus with a second parser.
--
-- Insertion order is NOT the dump's order, in any table: the serializer's
-- table order and its full-primary-key ORDER BY are the contract, and a
-- corpus inserted in emission order could not tell the two apart.
--
-- The rows plant the seams an OS runner can move underneath a serializer:
--
--   * sort order -- slugs, classes and paths whose BINARY (byte) ordering
--     differs from any locale-aware or case-folding collation. 'Beta' must
--     precede 'alpha' because 'B' is byte 66 and 'a' is byte 97.
--   * case folding -- 'Alpha'/'alpha' and 'Research'/'research' are distinct
--     keys that a case-insensitive filesystem would merge. The database and
--     the dump must keep both, in byte order.
--   * path separators -- every root and relpath is spelled with forward
--     slashes and must reach the dump unchanged, on a platform whose native
--     separator is a backslash as much as on one where it is not.
--   * timestamp formatting -- every date is a stored string. The serializer
--     must copy it, never re-render it through a locale or a time zone.
--   * line endings -- the escaped values below carry the one escape the
--     grammar has (a doubled quote) and no newline; the emitted text must be
--     LF-terminated on every platform.
--   * UTF-8 -- U+0080 and U+2028 (the two code points §5's grammar-
--     preservation case names) ride inside a title, so the digest covers the
--     byte encoding of a value outside ASCII.
--   * NULL -- the three columns §5 permits it in are exercised, so the bare
--     NULL literal rides in the digest too.

INSERT INTO events (at, entity, event, detail) VALUES ('2026-01-04T05:06:07Z', 'epic:zeta', 'epic', 'create');
INSERT INTO events (at, entity, event, detail) VALUES ('2026-01-04T05:06:08Z', '#2', 'set-status', 'a detail with an '' escaped quote');
INSERT INTO events (at, entity, event, detail) VALUES ('2026-01-04T05:06:09Z', 'research', 'paths', 'docs/research');

INSERT INTO path_dictionary (class, scope, root, ephemeral, note) VALUES ('run', '', 'work/runs', 1, 'ephemeral');
INSERT INTO path_dictionary (class, scope, root, ephemeral, note) VALUES ('research', '', 'docs/research', 0, '');
INSERT INTO path_dictionary (class, scope, root, ephemeral, note) VALUES ('workdir', 'deep', 'work/a/b/c', 1, '');
INSERT INTO path_dictionary (class, scope, root, ephemeral, note) VALUES ('Research', '', 'docs/Research', 0, 'the case twin');

INSERT INTO epics (slug, goal, status, status_note, close_sweep, created_at) VALUES ('zeta', 'the last slug in byte order', 'BACKLOG', '', '', '2026-01-01T00:00:00Z');
INSERT INTO epics (slug, goal, status, status_note, close_sweep, created_at) VALUES ('alpha', 'the lowercase twin', 'ACTIVE', '', '', '2026-01-02T00:00:00Z');
INSERT INTO epics (slug, goal, status, status_note, close_sweep, created_at) VALUES ('Beta', 'uppercase sorts before lowercase in byte order', 'PAUSED', 'paused on purpose', '', '2026-01-03T00:00:00Z');
INSERT INTO epics (slug, goal, status, status_note, close_sweep, created_at) VALUES ('Alpha', 'the uppercase twin', 'CLOSED', '', '2026-01-05', '2026-01-04T00:00:00Z');

INSERT INTO epic_criteria (epic, seq, criterion, met, evidence, commits) VALUES ('alpha', 2, '$ make gates', 1, 'exit 0 on 2026-01-06', 'a1b2c3d..e4f5a6b');
INSERT INTO epic_criteria (epic, seq, criterion, met, evidence) VALUES ('alpha', 1, 'an owner-attested criterion', 0, '');

INSERT INTO tasks (id, title, status, status_note, parked, dup_of, epic, created_at, updated_at) VALUES (2, 'a title with an '' escaped quote', 'DONE', 'closed by the fixture', '', NULL, 'Beta', '2026-01-02T00:00:00Z', '2026-01-02T00:00:00Z');
INSERT INTO tasks (id, title, status, status_note, parked, dup_of, epic, created_at, updated_at) VALUES (1, 'a title carrying ' || char(128) || ' and ' || char(8232) || ' inside it', 'OPEN', '', '', NULL, NULL, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z');
INSERT INTO tasks (id, title, status, status_note, parked, dup_of, epic, created_at, updated_at) VALUES (3, 'a duplicate of the first', 'DUPLICATE', '', '', 1, 'alpha', '2026-01-03T00:00:00Z', '2026-01-03T00:00:00Z');

INSERT INTO task_links (from_task, to_task, type, note) VALUES (3, 1, 'duplicates', '');
INSERT INTO task_links (from_task, to_task, type, note) VALUES (1, 2, 'relates', 'a note');
INSERT INTO task_links (from_task, to_task, type, note) VALUES (1, 2, 'depends', '');

INSERT INTO stories (epic, id, title, status, dod, blocked) VALUES ('alpha', 'S2', 'the second story', 'PLANNED', '', '');
INSERT INTO stories (epic, id, title, status, dod, blocked) VALUES ('Alpha', 'S1', 'the case twin''s story', 'DONE', 'a definition of done --- inputs: docs/research/in.md; outputs: docs/research/out.md', '');
INSERT INTO stories (epic, id, title, status, dod, blocked) VALUES ('alpha', 'S1', 'the first story', 'IN-PROGRESS', '', '');
UPDATE tasks SET story = 'S1' WHERE id = 3;

INSERT INTO worklog (epic, seq, story, date, state, commits, gate, review, corrects, note) VALUES ('alpha', 1, 'S1', '2026-01-02', 'IN-PROGRESS', '', '', '', NULL, '');
INSERT INTO worklog (epic, seq, story, date, state, commits, gate, review, corrects, note) VALUES ('alpha', 2, 'S1', '2026-01-03', 'DONE', 'legacy: no commit range in the fixture', 'make gates', 'reviewed', NULL, 'a note');
INSERT INTO worklog (epic, seq, story, date, state, commits, gate, review, corrects, note) VALUES ('alpha', 3, 'S1', '2026-01-04', 'DONE', 'legacy: the correction', '', '', 2, 'corrects seq 2');
INSERT INTO worklog (epic, seq, story, date, state, commits, gate, review, corrects, note) VALUES ('Alpha', 1, 'V-1', '2026-01-06', 'DONE', 'legacy: a post-close row', '', '', NULL, '');

INSERT INTO artifacts (id, class, scope, relpath, archived, note) VALUES (2, 'workdir', 'deep', 'notes/day-one.md', 1, 'archived');
INSERT INTO artifacts (id, class, scope, relpath, archived, note) VALUES (1, 'research', '', 'docs/research/a-document.md', 0, '');
INSERT INTO artifacts (id, class, scope, relpath, archived, note) VALUES (3, 'Research', '', 'docs/Research/the-case-twin.md', 0, '');

INSERT INTO task_artifacts (task, artifact, role, note) VALUES (2, 1, 'evidence', '');
INSERT INTO task_artifacts (task, artifact, role, note) VALUES (1, 3, 'home', 'the twin');
INSERT INTO task_artifacts (task, artifact, role, note) VALUES (1, 1, 'home', '');

INSERT INTO epic_artifacts (epic, artifact, role, note) VALUES ('alpha', 2, 'workdir', '');
INSERT INTO epic_artifacts (epic, artifact, role, note) VALUES ('Alpha', 1, 'home', '');

INSERT INTO story_artifacts (epic, story, artifact, role, note) VALUES ('alpha', 'S1', 3, 'output', '');
INSERT INTO story_artifacts (epic, story, artifact, role, note) VALUES ('alpha', 'S1', 1, 'grounding', 'the case twin sorts first');
