# The canonical command catalog. Agents and humans run `make <target>`
# instead of reconstructing toolchain invocations from memory; anything worth
# running twice belongs here.
#
# The toolchain is pinned: GOTOOLCHAIN names the exact version, because the
# go.mod `toolchain` directive only ever upgrades a newer local install, it
# never downgrades one.

export GOTOOLCHAIN := go1.27.2
export CGO_ENABLED := 0

GO      := go
PKGS    := ./...
BIN     := bin/strk
# Per TARGET, not per run: `fuzz` walks the targets one at a time, so the whole
# target's runtime is this budget times the number of targets discovered.
FUZZTIME := 10s

.DEFAULT_GOAL := help

.PHONY: help
help: ## List the targets
	@awk 'BEGIN {FS = ":.*## "} /^[a-z][a-z0-9-]*:.*## / {printf "  \033[1m%-13s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# build and test both refresh bin/strk first (owner ruling 2026-10-02): the
# generated hooks, the SessionStart hook and the session's own calls all run
# the strk on PATH, and where that strk is the one built here, a compile or
# a test run that left it stale let the old behaviour be observed as the new.
# The refresh is a Makefile dependency, never a step an agent remembers.
.PHONY: build
build: binaries ## Compile every package (and refresh bin/strk)
	$(GO) build -trimpath $(PKGS)

.PHONY: binaries
binaries: ## Build bin/strk, the one binary, from the one main
	$(GO) build -trimpath -o bin/strk ./cmd/strk

.PHONY: test
test: binaries ## Run the tests (race detector needs cgo; repo is otherwise cgo-free)
	CGO_ENABLED=1 $(GO) test -race -timeout=20m $(PKGS)

.PHONY: test-e2e
test-e2e: ## Run the testscript e2e suite (the built binary, fresh work dirs)
	$(GO) test -count=1 ./test/e2e

# One number for the whole system, not two half-numbers. The unit leg writes
# raw coverage pods instead of a text profile so both legs speak the same
# format, and `covdata` — not a concatenation — does the merging. No floor is
# set: the specification asks for the honest number first, and a threshold is
# the owner's call once the number exists.
.PHONY: coverage
coverage: ## Unit + e2e coverage, merged, as a single total
	@set -eu; \
	dir=$$(mktemp -d); \
	trap 'rm -rf "$$dir"' EXIT INT TERM; \
	mkdir -p "$$dir/unit" "$$dir/e2e"; \
	$(GO) test -cover -coverpkg=$(PKGS) $(PKGS) -args -test.gocoverdir="$$dir/unit" \
		>"$$dir/unit.log" 2>&1 || { cat "$$dir/unit.log" >&2; exit 1; }; \
	GOCOVERDIR="$$dir/e2e" $(GO) test -count=1 ./test/e2e \
		>"$$dir/e2e.log" 2>&1 || { cat "$$dir/e2e.log" >&2; exit 1; }; \
	$(GO) tool covdata textfmt -i="$$dir/unit,$$dir/e2e" -o "$$dir/merged.txt"; \
	$(GO) tool cover -func="$$dir/merged.txt" | tail -1

.PHONY: vet
vet: ## Run go vet
	$(GO) vet $(PKGS)

.PHONY: lint
lint: ## Run golangci-lint
	$(GO) tool golangci-lint run $(PKGS)

.PHONY: fix-check
fix-check: ## Fail if the modern-idiom fixer has anything to say
	@out="$$($(GO) fix -diff $(PKGS) 2>&1)"; status=$$?; \
	if [ -n "$$out" ] || [ $$status -ne 0 ]; then \
		printf '%s\n' "$$out" >&2; \
		echo "fix-check: pending modernisations (exit $$status) — run 'go fix ./...'" >&2; \
		exit 1; \
	fi; \
	echo "fix-check: clean"

.PHONY: vuln
vuln: ## Scan dependencies for known vulnerabilities
	$(GO) tool govulncheck $(PKGS)

# One target at a time, because that is the only shape `go test -fuzz` takes:
# it refuses a pattern matching more than one package, and within a package it
# fuzzes exactly one target and merely runs the seeds of the rest. The targets
# are DISCOVERED (`go test -list`), never listed here — a list in this file is
# a list that silently stops matching the tree, which is how the previous
# form came to announce that no targets existed while four of them did.
# Nothing is swallowed — no discarded stderr, no fallback message standing in
# for a failure — so a build failure or a fuzz crash is this target's exit
# status. Both discovery steps land in a variable before they are iterated:
# `set -e` aborts on a failed assignment but ignores a failed substitution in
# a loop header, so a broken `go list` or `go test -list` stops the run
# instead of quietly shortening it. The one tolerated failure is the `grep`
# that filters a listing, which is allowed to match nothing. PKGS reaches
# `go list` unquoted, as in every other target here, because it is a pattern
# list the shell must still split into words; every other expansion is quoted.
.PHONY: fuzz
fuzz: ## Fuzz every discovered target briefly, one target at a time
	@set -eu; \
	n=0; \
	pkgs=$$($(GO) list $(PKGS)); \
	for pkg in $$pkgs; do \
		listed=$$($(GO) test -list '^Fuzz' "$$pkg"); \
		targets=$$(printf '%s\n' "$$listed" | grep '^Fuzz' || true); \
		for target in $$targets; do \
			n=$$((n + 1)); \
			echo "fuzz: $$pkg $$target ($(FUZZTIME))"; \
			$(GO) test -run '^$$' -fuzz "^$${target}$$" -fuzztime "$(FUZZTIME)" "$$pkg"; \
		done; \
	done; \
	echo "fuzz: $$n target(s) fuzzed for $(FUZZTIME) each"

.PHONY: check-pins
check-pins: ## Verify the toolchain and dependency pins
	./scripts/check-pins.sh

# The fixture runs first, in the same step: it proves the comparison can fail
# before the comparison reports that it did not. A red fixture kept behind its
# own target is a check nobody is obliged to run, which is the thing this gate
# exists to stop. It builds its own scratch tree — no tracked file is touched.
.PHONY: check-copies
check-copies: ## Fail when an installed generated document drifts from its template
	./scripts/check-installed-copies-fixture.sh
	./scripts/check-installed-copies.sh

# The fixture runs first, in the same step, for the reason above: it proves
# the comparison can fail before the comparison reports that it did not.
# The fixture synthesizes its own scratch document and template under a
# temporary directory — no tracked file is read, written or diffed, and the
# gate itself writes no file at all.
.PHONY: check-hook-fence
check-hook-fence: ## Fail when section 9's verbatim pre-commit block differs from the template it quotes
	./scripts/check-hook-fence-fixture.sh
	./scripts/check-hook-fence.sh

# The fixture first, then the check, for the reason above. This gate is the
# spec-fence step's JSON sibling: the specification quotes a FRAGMENT of the
# plugin's hooks.json with its own indentation, so there is no byte comparison
# to make and the decoded members are what the copies share: section 11.1's
# SessionStart command and section 11.5's hooks.PreToolUse. The fixture
# synthesizes its own scratch tree — no tracked file is read, written or
# diffed, and the gate itself writes no file at all.
.PHONY: check-settings-fence
check-settings-fence: ## Fail when a hook member section 11.1 or 11.5 quotes differs from the plugin's copy
	./scripts/check-settings-fence-fixture.sh
	python3 scripts/check-settings-fence.py

.PHONY: check-plugin
check-plugin: ## Fail when the plugin's manifests, shim, session script or skill descriptions break section 16's plugin gates
	./scripts/check-plugin-fixture.sh
	./scripts/check-plugin.sh

# The binary-name step (section 16, task #320): the mechanical form of section
# 6.1's rename sentence. The fixture first, for the reason above.
.PHONY: check-binary-name
check-binary-name: ## Fail when a tracked file invokes the old binary name as a command
	./scripts/check-binary-name-fixture.sh
	./scripts/check-binary-name.sh

# The release-version step (section 16, amendment
# release-archives-are-built-at-the-tag): the gate itself runs in
# release.yml against a binary built for the tag; here only its fixture
# runs, since no tag and no stamped binary exist outside a release.
.PHONY: check-release-version
check-release-version: ## Prove the release-version gate refuses a tag, manifest and stamped binary that disagree
	./scripts/check-release-version-fixture.sh

# A local dry run of the release archives: goreleaser builds the four
# archives and checksums.txt into the ignored dist/ and publishes nothing.
# goreleaser is not a module tool; GORELEASER names the binary to use.
GORELEASER ?= goreleaser
.PHONY: release-dryrun
release-dryrun: ## Build the release archives into dist/ without publishing (needs goreleaser)
	$(GORELEASER) check
	$(GORELEASER) release --snapshot --clean

.PHONY: check-cross-build
check-cross-build: ## Fail when strk stops building for Windows (the CI matrix tests its dump there and the README has Windows hooks call it)
	GOOS=windows $(GO) build -o /dev/null ./cmd/strk

# The fixture first, then the check, for the reason above. This gate holds
# the SQL section 5 quotes to internal/schema/ddl.sql, the file that calls
# itself verbatim from it: comments are removed, because the file's are
# frozen with its schema version while the section's take every amendment's
# reasons, and what remains is compared line by line. The fixture
# synthesizes its own scratch tree — no tracked file is read, written or
# diffed, and the gate itself writes no file at all.
.PHONY: check-schema-fence
check-schema-fence: ## Fail when the SQL section 5 quotes differs from internal/schema/ddl.sql
	./scripts/check-schema-fence-fixture.sh
	python3 scripts/check-schema-fence.py

# The fixture first, then the check, for the reason above: a check nobody is
# obliged to run is not a gate, and this one was exactly that until it joined
# the target. The fixture builds its own scratch git work tree — no tracked
# file is read, written or diffed.
.PHONY: check-doc-links
check-doc-links: ## Fail when a relative link in a tracked markdown file does not resolve
	./scripts/check-doc-links-fixture.sh
	./scripts/check-doc-links.sh

.PHONY: check-citations
check-citations: ## Fail when a path:line citation in living prose or a Go comment does not resolve, or an unapplied proposal exceeds its class
	./scripts/check-citations-fixture.sh
	python3 scripts/check-citations.py

# The design gate and the expected-fail manifest are one arithmetic: the same
# parse that recomputes §13's counts is the one that says which case ids a
# manifest entry may name. Running it with --manifest keeps the two files from
# drifting apart — an id with no design row, or one outliving a DONE task,
# fails here rather than at the landing that trips over it.
# The fixture first, then the check, for the reason above: a check nobody is
# obliged to run is not a gate, and this one was exactly that until it joined
# the target. The fixture copies the tracked design document read-only —
# no tracked file is written or diffed.
.PHONY: check-test-design
check-test-design: ## Recompute the test design's counts, compare them with section 13, and assert the expected-fail manifest
	./scripts/check-test-design-fixture.sh
	python3 scripts/check-test-design.py --manifest test/expected-fail.txt

.PHONY: probe-gofix
probe-gofix: ## Re-prove the undocumented `go fix -diff` exit-code behaviour
	./scripts/probe-gofix.sh

# check-inventory retired at S10 with the traceability inventory it checked
# (plan §9); scripts/check-inventory.py stays for the historical file in git.

# binaries rides gates since the S10 self-host: the git gate and the
# SessionStart hook run bin/strk off PATH, and a gates run is the
# natural moment the working binary must match the code it just proved.
.PHONY: gates
gates: build vet test lint fix-check vuln check-pins check-copies check-hook-fence check-settings-fence check-schema-fence check-plugin check-binary-name check-release-version check-cross-build check-doc-links check-citations check-test-design test-e2e binaries ## Everything a stage close needs

.PHONY: clean
clean: ## Remove build output
	rm -rf bin
