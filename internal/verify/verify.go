// Package verify is the §7 integrity engine behind the `verify` verb. It
// opens the tracker read-only and never heals or writes: verify observes,
// the write pipeline heals. Stage 0 is the container check (integrity /
// foreign keys); Stage 1 is the rule battery. Rules split two ways —
// red (R1–R9, R12, R17, R18, R19: a violation fails the run) and advisory
// (R10, R13, R15, R16, and R11 outside the install partition: reported, exit
// unaffected).
//
// There are three partitions and they are alternatives, never a hierarchy:
// full `verify`; the pre-commit `--fast` partition, which runs the pure-SQL
// rules (R10 among them), R15 and R17, skipping serialization/filesystem/git
// work; and the `--install` partition, which runs Stage 0's quick_check plus
// R11, R18 and R19 and no data rule at all (§7). R14 / R1 check 3 (STATE.md byte-equals its render) lands
// here at S8c with the renderer (amendment r14-rides-its-renderer-at-s8c).
package verify

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/Spoloborota/selftracked/internal/instance"
	"github.com/Spoloborota/selftracked/internal/rules"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/skipmarker"
)

// Instance paths (§9). verify reads them; it writes nothing. STATE.md's
// location — inside the instance by default, at the repo root by the layout
// stage's choice — is the statepath resolver's answer.
const (
	instanceDir = instance.DirName
	dbFile      = "db.sqlite"
	dumpFile    = "dump.sql"
	skipMarker  = skipmarker.Name
)

// Partition is the §7 rule subset a run selects. The three are alternatives,
// never a hierarchy: `--install` is symmetric with `--fast` and is not a
// superset of anything, so a green run of one says nothing about the other.
type Partition int

const (
	// Full is plain `verify`: Stage 0's integrity_check plus every Stage-1
	// rule except R19, whose subject is the installation alone.
	Full Partition = iota
	// Fast is the pre-commit partition: quick_check plus the pure-SQL rules,
	// R15 and R17. Its membership is FIXED — the pre-commit hook runs it, so
	// a rule joining it is a commit that can newly fail.
	Fast
	// Install is the adoption partition: quick_check plus R11, R18 and R19
	// and no data rule at all, so a green `--install` is a claim about the
	// installation and never about tracker integrity.
	Install
)

// String names the partition the way the report and §7 do.
func (p Partition) String() string {
	switch p {
	case Fast:
		return "--fast"
	case Install:
		return "--install"
	case Full:
		return "full"
	}
	return "full"
}

// advisoryRules maps a rule name to the partitions in which §7 marks it
// advisory — reported, never fatal. A rule absent from a partition's list is
// RED there, and a rule absent from the map is red everywhere.
//
// The shape is partition-keyed rather than a bare bool because exactly one
// rule's severity depends on who asked: R11 is advisory in full `verify`,
// where its own detection is documented best-effort with a stated
// false-negative ceiling and must not fail an ordinary run, and red in
// `--install`, the partition whose entire question it answers. The reason
// does not generalise — R10, R13, R15 and R16 are about tracker content, not
// about the installation — which is why they list all three.
var advisoryRules = map[string][]Partition{
	"R10": {Full, Fast, Install},
	"R11": {Full, Fast},
	"R13": {Full, Fast, Install},
	"R15": {Full, Fast, Install},
	"R16": {Full, Fast, Install},
}

// isAdvisory reports whether §7 marks rule advisory in partition p.
func isAdvisory(rule string, p Partition) bool {
	return slices.Contains(advisoryRules[rule], p)
}

// Report is one verify run's outcome, findings already split by severity.
type Report struct {
	Red      []rules.Violation // R1–R9, R12, R17, R18, R19, Stage 0 — a non-empty Red fails the run
	Advisory []rules.Violation // R10, R13, R15, R16, and R11 outside --install — reported only
	// Install is the --install partition's per-key report: exactly one entry
	// per `adopt.*` key, in §6.2's order, whatever its verdict. It is empty
	// in the other two partitions, which run neither R18 by key nor R19.
	Install   []InstallVerdict
	Partition Partition
}

// route files a batch of findings into Red or Advisory by rule name and the
// partition that asked.
func (r *Report) route(vs []rules.Violation) {
	for _, v := range vs {
		if isAdvisory(v.Rule, r.Partition) {
			r.Advisory = append(r.Advisory, v)
		} else {
			r.Red = append(r.Red, v)
		}
	}
}

// Run executes verify against the tracker rooted at dir under partition p.
// It returns an error only for infrastructure failures (no database, a query
// that could not run); rule VIOLATIONS are data in the Report, not errors —
// the caller decides their exit cost.
func Run(ctx context.Context, dir string, p Partition) (Report, error) {
	rep := Report{Partition: p}
	dbPath := filepath.Join(dir, dbFile)
	if _, err := os.Stat(dbPath); err != nil {
		return rep, &notFoundError{path: dbPath}
	}
	db, err := schema.OpenRead(dbPath)
	if err != nil {
		return rep, fmt.Errorf("verify: open %s: %w", dbPath, err)
	}
	defer func() { _ = db.Close() }()

	// The whole battery — stage 0 and stage 1, both partitions — reads one
	// instant (§3.1): a verdict composed from two committed states is a
	// verdict about no state. A transaction that cannot begin is an
	// infrastructure failure, the category Run's doc comment already draws.
	tx, err := schema.BeginRead(ctx, db)
	if err != nil {
		return rep, fmt.Errorf("verify: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // the error paths; the clean one closes below

	if err := stage0(ctx, tx, &rep, p); err != nil {
		return rep, err
	}
	if err := stage1(ctx, tx, dir, &rep, p); err != nil {
		return rep, err
	}
	// The verdict is fully computed in memory. Rendering it is output, not
	// reading, so the SHARED lock goes back before the caller renders.
	if beforeClose != nil {
		beforeClose()
	}
	_ = tx.Rollback()
	return rep, nil
}

// stage0 is the container check: quick_check (--fast and --install) or
// integrity_check (full) — neither covers foreign keys, so foreign_key_check
// runs in both (§7; INV-010/288/544). A structural failure here is red.
//
// `--install` takes the cheap pragma for the same reason `--fast` does, one
// step removed: a corrupt container makes every `meta` read untrustworthy,
// and the partition's whole subject is six `meta` rows.
func stage0(ctx context.Context, db schema.Queryer, rep *Report, p Partition) error {
	pragma, label := "integrity_check", "integrity_check"
	if p != Full {
		pragma, label = "quick_check", "quick_check"
	}
	var verdict string
	if err := db.QueryRowContext(ctx, "PRAGMA "+pragma).Scan(&verdict); err != nil {
		return fmt.Errorf("verify: %s: %w", label, err)
	}
	if verdict != "ok" {
		rep.Red = append(rep.Red, rules.Violation{Rule: "integrity", Message: label + ": " + verdict})
	}
	fkRows, err := db.QueryContext(ctx, `PRAGMA foreign_key_check`)
	if err != nil {
		return fmt.Errorf("verify: foreign_key_check: %w", err)
	}
	defer func() { _ = fkRows.Close() }()
	for fkRows.Next() {
		var table, rowid, parent, fkid sql.NullString
		if err := fkRows.Scan(&table, &rowid, &parent, &fkid); err != nil {
			return fmt.Errorf("verify: foreign_key_check: %w", err)
		}
		rep.Red = append(rep.Red, rules.Violation{
			Rule:    "fk",
			Message: fmt.Sprintf("foreign key violation in %s -> %s", table.String, parent.String),
		})
	}
	if err := fkRows.Err(); err != nil {
		return fmt.Errorf("verify: foreign_key_check: %w", err)
	}
	return nil
}

// stage1 runs the rule battery. --fast runs the pure-SQL rules (R4 +
// DBOnly's R6–R9/R12, plus the pure-SQL advisory R10), R15 and R17 — which
// fetches by SQL and judges in Go, and joins the fast set on the same
// grounds: cheap, serialization-free, no filesystem/git access; full verify
// adds the serialization (R1), filesystem (R2, R3, R18), git (R5) and the
// remaining advisory (R11, R13, R16) rules. --install leaves this path
// entirely — see stage1Install — because its subset is not a prefix of
// either of the other two.
func stage1(ctx context.Context, db schema.Queryer, dir string, rep *Report, p Partition) error {
	if p == Install {
		return stage1Install(ctx, db, dir, rep)
	}
	fast := p == Fast
	r4, err := rules.R4(ctx, db)
	if err != nil {
		return fmt.Errorf("verify: %w", err)
	}
	rep.route(r4)
	dbOnly, err := rules.DBOnly(ctx, db)
	if err != nil {
		return fmt.Errorf("verify: %w", err)
	}
	rep.route(dbOnly)
	dbOnlyClean := len(dbOnly) == 0 // gates R1 check 2 — see r1's doc

	// R17 takes R4's placement exactly (§7): red, in both partitions, and
	// deliberately outside DBOnly — it fetches by SQL but judges in Go, and
	// §8.5's door stays bounded to grammar and execution posture.
	r17, err := rules.R17(ctx, db)
	if err != nil {
		return fmt.Errorf("verify: %w", err)
	}
	rep.route(r17)

	// The two advisory rules cheap enough for the commit boundary: R15 is a
	// bare file check, and R10 is pure SQL (an idle_days lookup, two epic
	// scans, a clock read) — its former place among the filesystem/git skips
	// never matched what it does (amendment
	// `r10-sees-the-window-it-was-meant-to-watch`).
	rep.route(r15(dir))
	r10v, err := r10(ctx, db)
	if err != nil {
		return err
	}
	rep.route(r10v)
	if fast {
		return nil
	}

	// Full-only rules, each returning its findings or an infra error.
	for _, full := range []struct {
		name string
		run  func() ([]rules.Violation, error)
	}{
		{"R1", func() ([]rules.Violation, error) { return r1(ctx, db, dir, dbOnlyClean) }},
		{"R2", func() ([]rules.Violation, error) { return r2(ctx, db, dir) }},
		{"R3", func() ([]rules.Violation, error) { return r3(ctx, db, dir) }},
		{"R5", func() ([]rules.Violation, error) { return r5(ctx, db, dir) }},
		{"R11", func() ([]rules.Violation, error) { return r11Gated(ctx, db, dir) }},
		{"R18", func() ([]rules.Violation, error) { return r18(ctx, db, dir) }},
		{"R13", func() ([]rules.Violation, error) { return r13(ctx, db) }},
		{"R16", func() ([]rules.Violation, error) { return r16(ctx, db) }},
	} {
		vs, err := full.run()
		if err != nil {
			return err
		}
		rep.route(vs)
		if afterRule != nil {
			afterRule(full.name)
		}
	}
	return nil
}

// afterRule is a test-only seam between two rules of the full battery: nil
// in production, so it costs one nil check per rule. An in-package test
// sets it to drive a concurrent writer right after R1's live serialization
// pass and prove the battery's two halves describe one instant (spec:§3.1).
var afterRule func(rule string)

// beforeClose is a test-only seam at the battery's last instant: nil in
// production, called once every rule has run and before the read
// transaction is rolled back. A test takes the battery's end there; an
// instant taken after Run returns is already past the lock's release.
var beforeClose func()

// notFoundError is verify's one refusal: no tracker here. It carries the
// historical message; §6.1's resolution form (the ancestor walk) is
// composed by the CLI adapter in verb.go, NOT here — Run takes an
// arbitrary dir, while the walk is defined against the process's working
// directory, and a message walked from the wrong base would name a root
// unrelated to the dir under check.
type notFoundError struct{ path string }

func (e *notFoundError) Error() string {
	return "no " + e.path + " here; run strk init first"
}
