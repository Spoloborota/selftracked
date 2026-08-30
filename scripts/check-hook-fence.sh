#!/bin/sh
# Spec-fence gate — docs/v0-spec.md section 16, amendment
# openspec/changes/the-hook-copies-are-gated/.
#
# The generated pre-commit hook exists four times in this repository: the
# template under internal/scaffold/templates/hooks/, its golden under
# internal/scaffold/testdata/, this repository's installed copy under
# .selftracked/hooks/, and section 9's verbatim block inside the
# specification. TestInitGolden holds the golden to the template and the
# installed-copy drift step holds the installed copy to it; this gate holds
# the fourth copy — the specification's — to the same template, so a template
# edit that did not propagate can no longer surface first at a user's commit,
# as a specification describing a hook the tool does not install.
#
# The extraction rule is stated in section 16 and implemented here without
# liberties. Per row, in this order:
#   1. the lead-in marker must occur in the document exactly once, matched as
#      a whole line; zero and more-than-one are two distinct named failures;
#   2. the first non-blank line after the marker must open a fenced block — a
#      line beginning with three backticks. A non-blank, non-fence line there
#      is a failure, not a search that continues: the block is identified by
#      adjacency to its lead-in, and a gate that scanned forward for the next
#      fence anywhere would silently compare a different block after a reword;
#   3. the body is every line strictly between that opening fence and the
#      first following line that is a closing fence alone (three backticks,
#      trailing whitespace tolerated on that delimiter line only). Reaching
#      end of file first is a failure;
#   4. the body so extracted — each line verbatim, each terminated by one
#      newline — is compared with cmp against the template, with NO
#      normalization: no trimmed trailing whitespace, no folded indentation,
#      no tolerated missing final newline.
# A carriage return is content, not whitespace: a CRLF line in either file is
# a byte the comparison sees, and this gate goes red. The failure class is a
# template edit that did not propagate, and any tolerance is a hole shaped
# like the next incident — the more so here, section 9's copy being the one
# that lives inside reflowable prose.
#
# The structural check and the comparison are two passes over the document.
# Two passes rather than one because a producer's exit status is lost on the
# left of a pipe; a pipe rather than a variable because $(...) strips trailing
# newlines, which is precisely the byte a no-tolerance comparison must not
# lose. The consequence is worth stating: this gate creates no file at all,
# which is stronger than the copies gate's "touches no tracked file".
#
# init rewrites .selftracked/hooks/ unconditionally — spec §9 (and §16's fence-gate bullet)
#
# Usage:
#   check-hook-fence.sh [ROOT]   compare every guarded fence under ROOT
#   check-hook-fence.sh --list   print the fence table, one row per line
#
# ROOT defaults to the current directory, which is the repository root when
# make runs this: make runs a recipe at the Makefile's directory, so there is
# no root to resolve and the paths below are literal. The argument exists for
# the fixture, which points this gate at a scratch tree it builds itself
# rather than mutating a tracked file to prove the gate can fail.
#
# Exits 0 when every guarded fence is byte-identical to its template, 1 when
# any is not — refusals included, because a failure class belongs in a message
# a reader can act on rather than in a code table a caller must learn.
set -eu

# The guarded fences, as data: the document, the lead-in marker that locates
# the block inside it, then the template the block must equal. Guarding one
# more fence is one more row here — deliberately not a code path, and the
# fixture reads this same table through --list.
#
# Fields are separated by '|', not whitespace, because a lead-in marker
# carries spaces and backticks while no path in this repository and no lead-in
# of this shape carries a pipe. A row whose field count is not three is
# refused below, so a marker that ever did contain one fails loudly rather
# than silently comparing the wrong block.
fences='docs/v0-spec.md|Generated `pre-commit`:|internal/scaffold/templates/hooks/pre-commit'

# The table is validated once, before anything reads it — --list included,
# because the fixture builds its scratch tree from --list and a row with a
# '..' component would put files outside the temporary directory it cleans
# up. A bad row is a defect in the table itself, not drift in a fence, so it
# refuses the whole run rather than one comparison.
table_rows=0
while IFS= read -r row; do
  [ -n "$row" ] || continue
  table_rows=$((table_rows + 1))
  doc=${row%%|*}
  rest=${row#*|}
  marker=${rest%%|*}
  template=${rest#*|}
  # "no pipe at all" leaves rest equal to the row; "exactly one pipe" leaves
  # template equal to rest; "three or more" leaves a pipe inside template.
  case "$template" in
  *'|'*)
    echo "check-hook-fence: malformed fence row (expected 'document|marker|template'): $row" >&2
    exit 1
    ;;
  esac
  if [ "$rest" = "$row" ] || [ "$template" = "$rest" ] ||
    [ -z "$doc" ] || [ -z "$marker" ] || [ -z "$template" ]; then
    echo "check-hook-fence: malformed fence row (expected 'document|marker|template'): $row" >&2
    exit 1
  fi
  for path in "$doc" "$template"; do
    case "$path" in
    .. | ../* | */.. | */../*)
      echo "check-hook-fence: fence row contains a '..' path component: $row" >&2
      exit 1
      ;;
    esac
  done
done <<FENCES
$fences
FENCES

if [ "${1:-}" = "--list" ]; then
  printf '%s\n' "$fences"
  exit 0
fi

# "$1 unset" and "$1 passed as an empty string" are different mistakes:
# the first is the documented default, the second is a caller that computed a
# root and got nothing. ${1:-.} cannot tell them apart, so it is not used.
if [ "$#" -ge 1 ]; then
  root="$1"
  [ -n "$root" ] || {
    echo "check-hook-fence: ROOT was passed as an empty string; pass a directory, or pass no argument for the default '.'" >&2
    exit 1
  }
else
  root=.
fi
[ -d "$root" ] || {
  echo "check-hook-fence: ROOT '$root' is not a directory" >&2
  exit 1
}

# The extraction, as an awk program run twice per row: once for its exit
# status (the structural pass) and once for its output (the comparison pass).
# The marker reaches it through the environment rather than through -v, which
# would process escape sequences in a value this gate must treat as literal
# text. The exit codes are private to this file and are translated into named
# messages below: 3 no marker, 4 no fence after it, 5 a fence never closed.
extract='
BEGIN { marker = ENVIRON["FENCE_MARKER"]; state = 0; rc = 0 }
state == 0 { if ($0 == marker) state = 1; next }
state == 1 {
  if ($0 == "") next
  if (substr($0, 1, 3) == "```") { state = 2; next }
  rc = 4
  exit rc
}
state == 2 {
  line = $0
  sub(/[ \t]+$/, "", line)
  if (line == "```") { state = 3; exit 0 }
  print
  next
}
{ next }
END {
  if (rc != 0) exit rc
  if (state == 0) exit 3
  if (state == 1) exit 4
  if (state == 2) exit 5
  exit 0
}
'

# Printed on every run, green or red, for the reason the installed-copy step
# names .claude/settings.json: "the fence gate is green" must not be read as
# "every generated hook is quoted in full".
not_compared() {
  cat <<NOTE
check-hook-fence: NOT compared — section 9's \`post-commit\`. The
  specification describes that hook in narrative prose and quotes no
  verbatim block, so there is no fence to extract and nothing here to
  compare. Its installed copy is guarded by the installed-copy step's
  pair table and its golden by TestInitGolden; only its specification
  copy is unguarded, because it does not exist. Green here means the
  fences above match, not that every generated hook is quoted in full.
NOTE
}

failed=0
count=0
while IFS= read -r row; do
  [ -n "$row" ] || continue
  count=$((count + 1))
  doc=${row%%|*}
  rest=${row#*|}
  marker=${rest%%|*}
  template=${rest#*|}

  if [ ! -f "$root/$doc" ]; then
    echo "check-hook-fence: the fence table names a document that is not there: $doc" >&2
    echo "  (running from the repository root? ROOT was '$root')" >&2
    failed=1
    continue
  fi
  if [ ! -f "$root/$template" ]; then
    echo "check-hook-fence: the fence table names a template that is not there: $template" >&2
    echo "  (running from the repository root? ROOT was '$root')" >&2
    failed=1
    continue
  fi

  # Multiplicity is counted here rather than inferred at extraction time: an
  # extractor that stopped at the first occurrence would go green on a
  # document carrying the marker twice, which is exactly the state a reword
  # produces.
  occurrences=$(grep -cxF "$marker" "$root/$doc" || true)
  if [ "$occurrences" -eq 0 ]; then
    echo "check-hook-fence: the lead-in marker is not in $doc: $marker" >&2
    failed=1
    continue
  fi
  if [ "$occurrences" -ne 1 ]; then
    echo "check-hook-fence: the lead-in marker appears $occurrences times in $doc, expected exactly once: $marker" >&2
    failed=1
    continue
  fi

  structural=0
  FENCE_MARKER="$marker" awk "$extract" "$root/$doc" >/dev/null || structural=$?
  case "$structural" in
  0) ;;
  4)
    echo "check-hook-fence: the lead-in marker in $doc is not followed by a fenced block" >&2
    failed=1
    continue
    ;;
  5)
    echo "check-hook-fence: the fenced block after the lead-in marker in $doc is never closed" >&2
    failed=1
    continue
    ;;
  *)
    echo "check-hook-fence: the extraction from $doc did not complete (awk exit $structural)" >&2
    failed=1
    continue
    ;;
  esac

  if FENCE_MARKER="$marker" awk "$extract" "$root/$doc" | cmp -s - "$root/$template"; then
    echo "  ok  $doc (the block after '$marker') == $template"
    continue
  fi

  failed=1
  echo "check-hook-fence: DRIFT the fence body in $doc differs from $template" >&2
  echo "  read the difference first, then reconcile deliberately: either side" >&2
  echo "  can be the right one, which is why nothing here copies anything for" >&2
  echo "  you. An installed hook is repaired by re-running init, which rewrites" >&2
  echo "  .selftracked/hooks/ unconditionally; the specification's block and the" >&2
  echo "  template never are." >&2
done <<FENCES
$fences
FENCES

# A gate that compared nothing is not green. An emptied fence table would
# otherwise report "0 guarded fences identical to their templates" and exit 0,
# which is the failure mode this whole step exists to make impossible.
if [ "$count" -eq 0 ]; then
  echo "check-hook-fence: the fence table is empty — nothing was compared" >&2
  exit 1
fi

if [ "$failed" -eq 0 ]; then
  echo "check-hook-fence: $count guarded fences identical to their templates"
else
  echo "check-hook-fence: guarded fences drifted from their templates" >&2
fi
not_compared
exit "$failed"
