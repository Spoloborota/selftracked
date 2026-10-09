package verb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/Spoloborota/selftracked/internal/approval"
	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/schema"
)

// The per-machine approval of runnable criteria (§6.2, amendment
// `runnable-criteria-run-only-when-approved-here`). A `$ ` criterion is
// repository state carried by the dump; it runs on this machine only once
// this machine approved its exact text. `criteria add` and `criteria edit`
// approve what they store, `criteria approve` approves a stored text typed
// again in full, and `criteria check` and close condition (3) consult the
// record before the first `sh -c`.

// subApprove and doorApprove are the approving subverb's name and the
// invocation its refusals quote.
const (
	subApprove  = "approve"
	doorApprove = "criteria approve"
)

// The tokens this amendment adds to §6.1's vocabulary, each at exit 1.
const (
	// codeUnapproved: `criteria check` met a runnable criterion this
	// machine has not approved and ran nothing.
	codeUnapproved = "unapproved"
	// codeNotRunnable: `criteria approve` was given an owner-attested
	// criterion — the converse of `criteria met`'s `runnable`.
	codeNotRunnable = "not-runnable"
	// codeMismatch: the text given to `criteria approve` is not, byte for
	// byte, the stored one.
	codeMismatch = "mismatch"
	// codeRecord: the approval record cannot be used as the verb needs it.
	codeRecord = "record"
)

// approvalRecordPath resolves the record for the repository the working
// directory is in (every verb runs from the repository root, where the
// instance directory is). Git that never ran is §6.1's external-tool
// failure at exit 2; git that ran and refused is the `git` refusal — the
// classes gitFailure already draws for `stale`.
func approvalRecordPath(ctx context.Context) (string, error) {
	path, err := approval.Locate(ctx, ".")
	if gerr, ok := errors.AsType[*approval.GitError](err); ok {
		return "", gitFailure(gerr.Args, gerr.Err)
	}
	if err != nil {
		return "", fmt.Errorf("approval record: %w", err)
	}
	return path, nil
}

// recordRefusal maps the package's *RecordError to the `record` refusal and
// leaves every other error as it is.
func recordRefusal(err error) error {
	if rerr, ok := errors.AsType[*approval.RecordError](err); ok {
		return refuse(codeRecord, "%s", rerr.Cause)
	}
	return err
}

// approvalCheck answers, for one runnable text, whether this machine
// approved it. The engine asks for it lazily — once, and only when the epic
// holds a runnable criterion — so an epic of owner-attested criteria never
// touches git or the record (§6.2).
type approvalCheck func(ctx context.Context) (func(text string) bool, error)

// recordApprovals is the production approvalCheck: the record read as a
// digest set. A *RecordError rides back unmapped, because `criteria check`
// and `epic close` answer it differently (a refusal, a blocker line).
func recordApprovals(ctx context.Context) (func(text string) bool, error) {
	path, err := approvalRecordPath(ctx)
	if err != nil {
		return nil, err
	}
	set, err := approval.Read(path)
	if err != nil {
		return nil, err //nolint:wrapcheck // *RecordError is matched by type downstream
	}
	return func(text string) bool { return set[approval.Digest(text)] }, nil
}

// openApprovalAppend opens the record for the one line a write door adds
// after its row commits. It is called INSIDE the door's transaction, after
// every tracker-side refusal (terminal, not-found, no-change), so a record
// that cannot be used refuses before any write and a tracker refusal never
// creates the record.
func openApprovalAppend(ctx context.Context) (*approval.Appender, error) {
	path, err := approvalRecordPath(ctx)
	if err != nil {
		return nil, err
	}
	app, err := approval.OpenAppend(path)
	if err != nil {
		return nil, recordRefusal(err)
	}
	return app, nil
}

// approveStored writes the door's line once its row has committed. The
// write fails only to stderr at exit 0: the row is stored, and `criteria
// approve` is the repair the message names (§6.2).
func approveStored(e *cli.Env, app *approval.Appender, slug string, seq int64, text string) {
	if app == nil {
		return
	}
	defer func() { _ = app.Close() }()
	if err := app.Append(approval.Digest(text)); err != nil {
		_, _ = fmt.Fprintf(e.Stderr,
			"strk: criterion %d on epic:%s is stored but not approved on this machine (%v); "+
				"approve it with `strk criteria approve %s %d --text T`\n",
			seq, slug, err, slug, seq)
	}
}

// approveDoor names the door once, in the shape §6.2 fixes — T being the
// text as `epic show` prints it. No refusal of this amendment echoes a
// stored criterion text.
func approveDoor(slug string, seq int64) string {
	return fmt.Sprintf("strk criteria approve %s %d --text T", slug, seq)
}

// unapprovedRefusal is `criteria check`'s answer to an epic holding
// runnable criteria this machine has not approved: nothing ran, nothing
// was recorded, the SEQs are listed and the door is named once.
func unapprovedRefusal(slug string, seqs []int64) error {
	list := make([]string, len(seqs))
	for i, s := range seqs {
		list[i] = strconv.FormatInt(s, 10)
	}
	return refuseHint(codeUnapproved, "strk epic show "+slug,
		"criteria %s on epic:%s are not approved on this machine; nothing ran. "+
			"Approve each with `strk criteria approve %s SEQ --text T`, T being the text as `epic show` prints it",
		strings.Join(list, ", "), slug, slug)
}

// unapprovedBlocker is one line of §6.4's blocker list per unapproved
// criterion; recordBlocker is the one line a record that cannot be read
// contributes. Both keep the list complete beside the other conditions.
func unapprovedBlocker(slug string, seq int64) string {
	return fmt.Sprintf("(3) criterion %d is not approved on this machine: %s", seq, approveDoor(slug, seq))
}

func recordBlocker(err error) string {
	return "(3) the approval record cannot be read: " + err.Error()
}

// criteriaApprove approves ONE stored runnable criterion whose exact text
// is typed again (§6.2): the text in argv is what a permission dialog shows
// the human. It writes no tracker row and no event — the record is machine
// state, so a terminal epic is no refusal — and a repeat succeeds
// idempotently. Every tracker-side refusal precedes the record: `usage`
// (no text, or the shape that names no command), §8.1's text door,
// `not-found`, `mismatch`, `not-runnable`; then `git` or `record`.
func criteriaApprove(e *cli.Env, slug, seqTok, text, flagName string) error {
	seq, err := strconv.ParseInt(seqTok, 10, 64)
	if err != nil {
		return refuse("usage", "%q is not a criterion seq", bounded(seqTok))
	}
	if blankText(text) {
		return refuse("usage",
			"%s requires --%s carrying the stored text (or --%s, the same flag under the corpus's "+
				"historical spelling)", doorApprove, criterionName, criterionAlias)
	}
	if err := validateText(flagName, text); err != nil {
		return err
	}
	var already bool
	err = Read(context.Background(), func(ctx context.Context, db *sql.DB) error {
		if err := matchStoredRunnable(ctx, db, slug, seq, text); err != nil {
			return err
		}
		already, err = recordApproval(ctx, text)
		return err
	})
	if err != nil {
		return err
	}
	if e.JSON {
		return printJSON(e, map[string]any{
			jsonEpicKey: slug, jsonSeqKey: seq, jsonActionKey: subApprove, "already": already,
		})
	}
	if already {
		_, _ = fmt.Fprintf(e.Stdout, "criterion %d already approved\n", seq)
	} else {
		_, _ = fmt.Fprintf(e.Stdout, "criterion %d approved\n", seq)
	}
	return nil
}

// matchStoredRunnable is `approve`'s tracker side: the row exists, the
// typed text byte-equals it, and it is a runnable text that names a
// command. The comparison comes first — nothing is said about a text that
// was not the stored one — and no refusal here echoes the stored text.
func matchStoredRunnable(ctx context.Context, db *sql.DB, slug string, seq int64, text string) error {
	tx, err := schema.BeginRead(ctx, db)
	if err != nil {
		return err //nolint:wrapcheck // the schema package's own sentence
	}
	defer func() { _ = tx.Rollback() }()
	row, err := lookupCriterion(ctx, tx, slug, seq)
	if err != nil {
		return err
	}
	if row.criterion != text {
		return refuse(codeMismatch,
			"criterion %d on epic %q does not read, byte for byte, as --%s was given; "+
				"copy it as `epic show` prints it, trailing whitespace included",
			seq, bounded(slug), criterionName)
	}
	cmd, runnable := runnableCommand(text)
	if !runnable {
		return refuse(codeNotRunnable,
			"criterion %d is owner-attested, not runnable; nothing to approve — `criteria met` is its door", seq)
	}
	if strings.TrimSpace(cmd) == "" {
		return refuse("usage",
			"criterion %d is runnable but names no command; `criteria edit` is its door, not approval", seq)
	}
	return nil
}

// recordApproval opens the record for read and append — both, as §6.2
// says `approve` needs it — and appends the digest unless it is already
// there. The open's and the append's failures are both `record`.
func recordApproval(ctx context.Context, text string) (bool, error) {
	path, err := approvalRecordPath(ctx)
	if err != nil {
		return false, err
	}
	set, err := approval.Read(path)
	if err != nil {
		return false, recordRefusal(err)
	}
	app, err := approval.OpenAppend(path)
	if err != nil {
		return false, recordRefusal(err)
	}
	defer func() { _ = app.Close() }()
	digest := approval.Digest(text)
	if set[digest] {
		return true, nil
	}
	if err := app.Append(digest); err != nil {
		return false, recordRefusal(err)
	}
	return false, nil
}
