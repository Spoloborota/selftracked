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
			if got := storedMeta(t, key); got != value {
				t.Fatalf("config set %s stored %q, want %q", key, got, value)
			}
		}
	}
}

// TC-META-57: a value outside a key's vocabulary is the verb-body refusal
// §6.1 fixes for that class — exit 1, and the row is left untouched.
func TestConfigSetRefusesAnOutOfDomainAdoptValue(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	env := &cli.Env{Stdout: &nopWriter{}, Stderr: &nopWriter{}}

	for _, key := range configdomain.AdoptKeys {
		before := storedMeta(t, key)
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
		if got := storedMeta(t, key); got != before {
			t.Fatalf("a refused config set moved %s from %q to %q", key, before, got)
		}
	}
}

// TC-META-58: the EMPTY seed is not settable through any key. `""` is the
// value `init` writes to mean "no choice recorded" — the one value the
// machinery writes and no verb can — and §7's R19 is its only reader, so a
// verb that could write it back would let an operator un-record a choice and
// call it configuration.
func TestConfigSetRefusesTheEmptySeed(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	env := &cli.Env{Stdout: &nopWriter{}, Stderr: &nopWriter{}}

	for _, key := range configdomain.AdoptKeys {
		if err := configSet(env, []string{key, "recorded-first"}); err == nil {
			t.Fatalf("the fixture value should have been refused for %s", key)
		}
		if err := configSet(env, []string{key, ""}); err == nil {
			t.Fatalf("config set %s accepted the empty seed", key)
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
	for _, want := range append([]string{keyIdleDays, keyPrimeCap, keyProductionGlobs}, configdomain.AdoptKeys...) {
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
		keyIdleDays, keyPrimeCap, keyProductionGlobs,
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
