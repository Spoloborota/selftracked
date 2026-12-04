package verb

import (
	"errors"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/configdomain"
)

// TC-META-56: every adoption key admits exactly its §6.2 closed vocabulary,
// and the value is stored verbatim — `config set` is the only writer of a
// recorded choice, so a value it accepts is one §7's R18 will read back.
func TestConfigSetAdmitsEveryAdoptValue(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	env := &cli.Env{Stdout: &nopWriter{}, Stderr: &nopWriter{}}

	for _, key := range configdomain.AdoptKeys {
		values, ok := configdomain.AdoptVocabulary(key)
		if !ok || len(values) == 0 {
			t.Fatalf("%s carries no vocabulary", key)
		}
		for _, value := range values {
			if err := configSet(env, []string{key, value}); err != nil {
				t.Fatalf("config set %s %s: %v", key, value, err)
			}
			got, present := storedMeta(t, key)
			if !present {
				t.Fatalf("config set %s left no %s row at all", key, key)
			}
			if got != value {
				t.Fatalf("config set %s stored %q, want %q", key, got, value)
			}
		}
	}
}

// TC-META-57: a value outside a key's vocabulary is the verb-body refusal
// §6.1 fixes for that class — exit 1, and the row is left untouched.
//
// The refusal is driven from a RECORDED choice rather than from the empty
// seed: "the row is left untouched" is a claim with content only when the row
// holds something a refusal could destroy. From the seed, `before` and
// `after` are both "" and the comparison passes for a verb that wrote the
// empty string back, or deleted the row outright.
func TestConfigSetRefusesAnOutOfDomainAdoptValue(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	env := &cli.Env{Stdout: &nopWriter{}, Stderr: &nopWriter{}}

	for _, key := range configdomain.AdoptKeys {
		recorded := recordFirstValue(t, env, key)
		before, beforePresent := storedMeta(t, key)
		if !beforePresent || before != recorded {
			t.Fatalf("the fixture did not record %s = %q (present=%v, value=%q)", key, recorded, beforePresent, before)
		}
		err := configSet(env, []string{key, "sideloaded"})
		if err == nil {
			t.Fatalf("config set %s accepted a value outside its vocabulary", key)
		}
		var coded *cli.CodedError
		if !errors.As(err, &coded) || coded.Status != 1 {
			t.Fatalf("config set %s refused with %v; want a coded refusal at exit 1", key, err)
		}
		if !strings.Contains(coded.Message, configdomain.AdoptDomain(key)) {
			t.Fatalf("the refusal must name the domain %q; got %q", configdomain.AdoptDomain(key), coded.Message)
		}
		got, present := storedMeta(t, key)
		if !present {
			t.Fatalf("a refused config set DELETED the %s row; the recorded choice %q is gone", key, before)
		}
		if got != before {
			t.Fatalf("a refused config set moved %s from %q to %q", key, before, got)
		}
	}
}

// recordFirstValue records a lawful choice for a key through the verb — the
// only writer of a recorded choice — and returns the value it wrote.
func recordFirstValue(t *testing.T, env *cli.Env, key string) string {
	t.Helper()

	values, ok := configdomain.AdoptVocabulary(key)
	if !ok || len(values) == 0 {
		t.Fatalf("%s carries no vocabulary", key)
	}
	if err := configSet(env, []string{key, values[0]}); err != nil {
		t.Fatalf("config set %s %s: %v", key, values[0], err)
	}

	return values[0]
}

// TC-META-58: the EMPTY seed is not settable through any key. `""` is the
// value `init` writes to mean "no choice recorded" — the one value the
// machinery writes and no verb can — and §7's R19 is its only reader, so a
// verb that could write it back would let an operator un-record a choice and
// call it configuration.
//
// The scenario the rule exists for is constructed rather than approximated:
// a choice is RECORDED first, and the empty string is then offered as the
// un-recording. The refusal must leave the recorded choice standing — a
// refusal that nonetheless emptied or deleted the row would have granted
// exactly the un-recording the rule forbids, and a case starting from the
// seed could not tell the difference.
func TestConfigSetRefusesTheEmptySeed(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	env := &cli.Env{Stdout: &nopWriter{}, Stderr: &nopWriter{}}

	for _, key := range configdomain.AdoptKeys {
		recorded := recordFirstValue(t, env, key)
		if err := configSet(env, []string{key, ""}); err == nil {
			t.Fatalf("config set %s accepted the empty seed", key)
		}
		got, present := storedMeta(t, key)
		if !present {
			t.Fatalf("the refused un-recording DELETED the %s row", key)
		}
		if got != recorded {
			t.Fatalf("the refused un-recording moved %s from %q to %q", key, recorded, got)
		}
	}
}

// TestConfigSetRefusesTheEmptySeedAtTheSeedItself is TC-META-58's other
// half: the same refusal from the state `init` leaves behind. The value is
// unsettable whatever the row currently holds, so an operator cannot "confirm
// the default" through the verb either.
func TestConfigSetRefusesTheEmptySeedAtTheSeedItself(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	env := &cli.Env{Stdout: &nopWriter{}, Stderr: &nopWriter{}}

	for _, key := range configdomain.AdoptKeys {
		before, present := storedMeta(t, key)
		if !present || before != "" {
			t.Fatalf("init must seed %s at the empty string; present=%v value=%q", key, present, before)
		}
		if err := configSet(env, []string{key, ""}); err == nil {
			t.Fatalf("config set %s accepted the empty seed", key)
		}
		got, stillPresent := storedMeta(t, key)
		if !stillPresent || got != "" {
			t.Fatalf("the refusal disturbed the %s seed; present=%v value=%q", key, stillPresent, got)
		}
	}
}

// TC-META-59: the unknown-key refusal names the whole closed list, both
// populations, so an operator who mistyped a key is told what the set is.
func TestConfigSetUnknownKeyNamesBothPopulations(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	env := &cli.Env{Stdout: &nopWriter{}, Stderr: &nopWriter{}}

	err := configSet(env, []string{"adopt.nonesuch", "x"})
	var coded *cli.CodedError
	if !errors.As(err, &coded) || coded.Code != "unknown-key" {
		t.Fatalf("config set of an unknown key: %v", err)
	}
	configuration := []string{keyIdleDays, keyPrimeCap, keyProductionGlobs, configdomain.TrackerBranchKey}
	for _, want := range append(configuration, configdomain.AdoptKeys...) {
		if !strings.Contains(coded.Message, want) {
			t.Fatalf("the closed list must name %s; got %q", want, coded.Message)
		}
	}
}

// TC-META-60: `config ls` prints the two populations — configuration keys
// first, `adopt.*` second — each block sorted by key (§6.2).
func TestConfigLSPrintsTheTwoPopulations(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	var out strings.Builder
	env := &cli.Env{Stdout: &out, Stderr: &nopWriter{}}

	if err := configLS(env); err != nil {
		t.Fatalf("config ls: %v", err)
	}
	var keys []string
	for line := range strings.SplitSeq(strings.TrimSuffix(out.String(), "\n"), "\n") {
		key, _, _ := strings.Cut(line, " = ")
		keys = append(keys, key)
	}
	want := []string{
		keyIdleDays, keyPrimeCap, keyProductionGlobs, configdomain.TrackerBranchKey,
		"adopt.binary_channel", "adopt.gitignore", "adopt.hooks_mode",
		"adopt.instruction_host", "adopt.session_delivery", "adopt.sql_denial",
	}
	if strings.Join(keys, ",") != strings.Join(want, ",") {
		t.Fatalf("config ls printed %v, want %v", keys, want)
	}
	// The adoption block is seeded EMPTY, and `config ls` shows it as such
	// rather than hiding a key with no value.
	for _, key := range configdomain.AdoptKeys {
		if !strings.Contains(out.String(), key+" = \n") {
			t.Fatalf("config ls does not print %s at the empty seed:\n%s", key, out.String())
		}
	}
}
