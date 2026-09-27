package verb

import (
	"encoding/json"
	"io"
	"maps"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/telemetry"
)

// hookStdin is `telemetry hook`'s own input: a package variable, exactly
// like internal/telemetry's own `now`, so a test can feed a fixture payload
// without cli.Env growing a Stdin field no other verb needs (§11.4: the
// harness feeds this subverb on stdin, never an argument a shell history
// would keep).
var hookStdin io.Reader = os.Stdin

// hookStdinCap bounds what telemetryHook reads from hookStdin, as
// readCorpusBytes bounds the corpus door's own read. A payload longer
// than this cannot decode — the limited reader ends inside the JSON value —
// so it takes §11.4's fault route, like malformed JSON, and prints nothing,
// and the memory one call spends stays bounded whatever the harness sends.
// The bound leaves room for any realistic Bash tool_input.
const hookStdinCap = 4 << 20 // 4194304 bytes

// The two hook events one settings command answers (§11.4); the tool name
// the settings template's matcher already restricts to, checked again here
// because this function is also driven directly by a test, without that
// matcher in front of it.
const (
	hookEventPreToolUse        = "PreToolUse"
	hookEventPermissionRequest = "PermissionRequest"
	hookToolBash               = "Bash"
)

// hookCharset and hookValueCap are §11.4's own check on every raw harness
// value BEFORE it is digested: ASCII letters, digits, `_`, `-` and `:`, at
// most 128 bytes. An id failing this drops its key; a role failing it is
// recorded `invalid`.
var hookCharset = regexp.MustCompile(`^[A-Za-z0-9_:-]+$`)

const hookValueCap = 128

// hookMeta is §11.4's "simple `strk` command" boundary: no separator,
// pipeline, substitution or redirection. A command holding any of these is
// left alone rather than rewritten.
var hookMeta = regexp.MustCompile("[;&|`$<>\n]")

// hookUnsafeChar is the charset half of hookSimpleTokens: a quote or a
// backslash means a token may hold a space, a metacharacter or escaped
// content a naive split cannot see, and a tab or carriage return is
// whitespace strings.Fields would collapse into the single space a rejoin
// then writes back — either way a split-and-rejoin can change more than the
// inserted flag.
var hookUnsafeChar = regexp.MustCompile(`["'\\\t\r]`)

// hookSimpleTokens splits raw on exactly one ASCII space between tokens,
// reporting false when that split could change the command: a quote, a
// backslash, a tab or carriage return anywhere, or a leading, trailing or
// doubled space. Unlike strings.Fields — which collapses any run of
// whitespace — this never changes byte for byte what re-joining with " "
// produces, so the tokens either side of the inserted flag are exactly the
// bytes the caller wrote.
func hookSimpleTokens(raw string) ([]string, bool) {
	if hookUnsafeChar.MatchString(raw) {
		return nil, false
	}
	if raw != strings.TrimSpace(raw) || strings.Contains(raw, "  ") {
		return nil, false
	}

	return strings.Split(raw, " "), true
}

// hookPayload is the sliver of a Claude Code hook JSON payload §11.4 reads.
// ToolInput is kept as raw JSON per key so telemetryHook can replace
// `command` alone and echo every other field unchanged, per the criterion.
type hookPayload struct {
	HookEventName string                     `json:"hook_event_name"`
	ToolName      string                     `json:"tool_name"`
	ToolUseID     string                     `json:"tool_use_id"`
	PromptID      string                     `json:"prompt_id"`
	AgentID       string                     `json:"agent_id"`
	AgentType     string                     `json:"agent_type"`
	ToolInput     map[string]json.RawMessage `json:"tool_input"`
}

// telemetryHook is §11.4's handler for both hooks the settings template and
// the plugin wire to one command. It never returns an error and never
// touches e.Stderr: every fault below — malformed JSON, an unresolved
// command, an off switch — prints nothing and leaves the exit at 0, which is
// §11.4's own fail-open rule ("On any fault it prints nothing"). This call's
// own invocation is excluded from the journal by the "hook" sub's
// NoJournal marker (internal/cli's dispatcher skips write(r) for it, §6.1's
// amendment, §11.4) — the exclusion lives at the dispatcher, not here — so
// only, on PermissionRequest, the separate observer counter file is written.
func telemetryHook(e *cli.Env) error {
	if !telemetry.CorrelationEnabled() {
		return nil
	}
	var p hookPayload
	if json.NewDecoder(io.LimitReader(hookStdin, hookStdinCap)).Decode(&p) != nil {
		return nil //nolint:nilerr // §11.4: on any fault the hook prints nothing and exits 0
	}
	switch p.HookEventName {
	case hookEventPreToolUse:
		hookRewrite(e, &p)
	case hookEventPermissionRequest:
		hookObserve(e, &p)
	}

	return nil
}

// hookCommand reads the received `tool_input.command`, or reports it cannot:
// not a Bash call, no command field, or a command field that is not a JSON
// string.
func hookCommand(p *hookPayload) (string, bool) {
	if p.ToolName != hookToolBash {
		return "", false
	}
	raw, ok := p.ToolInput["command"]
	if !ok {
		return "", false
	}
	var cmd string
	if err := json.Unmarshal(raw, &cmd); err != nil || strings.TrimSpace(cmd) == "" {
		return "", false
	}

	return cmd, true
}

// hookStrkArgs is §11.4's "simple `strk` command", shared by both halves so
// the one that counts a rewritten command and the one that rewrites it agree
// on what such a command is: a received Bash command with no hookMeta
// character, split by hookSimpleTokens, whose first token is `strk`. It
// returns the tokens past `strk`.
func hookStrkArgs(p *hookPayload) ([]string, bool) {
	raw, ok := hookCommand(p)
	if !ok || hookMeta.MatchString(raw) {
		return nil, false
	}
	fields, ok := hookSimpleTokens(raw)
	if !ok || len(fields) == 0 || fields[0] != "strk" {
		return nil, false
	}

	return fields[1:], true
}

// hookRewrite is the PreToolUse half. It rewrites `updatedInput.command` and
// prints the envelope only when every one of §11.4's conditions holds; any
// other outcome prints nothing.
func hookRewrite(e *cli.Env, p *hookPayload) {
	if !hookStrkIsThisBuild() {
		return
	}
	strkArgs, ok := hookStrkArgs(p)
	if !ok {
		return
	}
	args := e.StripXCorr(strkArgs)
	insertAt, ok := e.PositionalsEnd(args)
	if !ok {
		return
	}
	flagTok, ok := hookXCorrFlag(p)
	if !ok {
		return
	}
	newArgs := make([]string, 0, len(args)+1)
	newArgs = append(newArgs, args[:insertAt]...)
	newArgs = append(newArgs, flagTok)
	newArgs = append(newArgs, args[insertAt:]...)
	writeHookOutput(e, p.HookEventName, p.ToolInput, "strk "+strings.Join(newArgs, " "))
}

// hookStrkIsThisBuild is §11.4's "It rewrites only when `strk` on its `PATH`
// is the binary running it": the bare name resolves, on this process's own
// PATH, to the very file this process was started from. Any failure to
// resolve or stat either side answers false — the fault-tolerant default —
// never true.
func hookStrkIsThisBuild() bool {
	resolved, err := exec.LookPath("strk")
	if err != nil {
		return false
	}
	self, err := os.Executable()
	if err != nil {
		return false
	}
	a, err := os.Stat(resolved)
	if err != nil {
		return false
	}
	b, err := os.Stat(self)
	if err != nil {
		return false
	}

	return os.SameFile(a, b)
}

// hookCheckedValue is §11.4's raw-value check, shared by every id and the
// role: the charset, the cap, and never empty.
func hookCheckedValue(raw string) (string, bool) {
	if raw == "" || len(raw) > hookValueCap || !hookCharset.MatchString(raw) {
		return "", false
	}

	return raw, true
}

// hookRole classifies a raw `agent_type` per the S8 role-form ruling: a
// built-in by exact name (cli.BuiltinRoles, shared with the dispatcher's own
// `role` validation so the built-in list is named once), `plugin` (a value
// holding `:`) or `custom` otherwise — each keyed by its own digest — or
// `invalid` with no key when the raw value fails hookCheckedValue. given is
// false only when the harness supplied no `agent_type` at all, the one case
// that leaves both keys absent rather than writing `invalid`.
func hookRole(raw string) (string, string, bool) {
	if raw == "" {
		return "", "", false
	}
	checked, ok := hookCheckedValue(raw)
	if !ok {
		return "invalid", "", true
	}
	if slices.Contains(cli.BuiltinRoles, checked) {
		return checked, "", true
	}
	if strings.Contains(checked, ":") {
		return "plugin", telemetry.Digest12(checked), true
	}

	return "custom", telemetry.Digest12(checked), true
}

// hookXCorrFlag builds §11.4's `--x-corr=...` token from the payload's raw
// ids and role, digesting every id so no raw harness value reaches the
// command (§14). ok is false when no key survives the checks — the flag is
// then not inserted at all, and telemetryHook's caller prints nothing.
func hookXCorrFlag(p *hookPayload) (string, bool) {
	var parts []string
	if call, ok := hookCheckedValue(p.ToolUseID); ok {
		parts = append(parts, "call="+telemetry.Digest12(call))
	}
	if turn, ok := hookCheckedValue(p.PromptID); ok {
		parts = append(parts, "turn="+telemetry.Digest12(turn))
	}
	if agent, ok := hookCheckedValue(p.AgentID); ok {
		parts = append(parts, "agent="+telemetry.Digest12(agent))
	}
	if role, key, given := hookRole(p.AgentType); given {
		parts = append(parts, "role="+role)
		if key != "" {
			parts = append(parts, "role_key="+key)
		}
	}
	if len(parts) == 0 {
		return "", false
	}

	return "--x-corr=" + strings.Join(parts, ","), true
}

// writeHookOutput prints §11.4's whole PreToolUse answer: `hookSpecificOutput`
// with `hookEventName` and an `updatedInput` that is the received
// `tool_input` with only `command` replaced — never a `permissionDecision`.
func writeHookOutput(e *cli.Env, eventName string, toolInput map[string]json.RawMessage, newCommand string) {
	cmdJSON, err := json.Marshal(newCommand)
	if err != nil {
		return
	}
	updated := make(map[string]json.RawMessage, len(toolInput))
	maps.Copy(updated, toolInput)
	updated["command"] = cmdJSON
	b, err := json.Marshal(map[string]any{
		"hookSpecificOutput": map[string]any{
			"hookEventName": eventName,
			"updatedInput":  updated,
		},
	})
	if err != nil {
		return
	}
	_, _ = e.Stdout.Write(b)
}

// hookObserve is the PermissionRequest half: it decides nothing, only counts
// a request whose command already carries the flag (§11.4) and names the
// rewrite in a `systemMessage`, which print mode never shows. The command
// carries the flag only as hookRewrite writes it: a simple `strk` command
// (hookStrkArgs) from which the dispatcher's own recognition (StripXCorr)
// removes a token — never the text `--x-corr=` merely appearing inside a
// compound command, inside another token, or as another flag's value.
func hookObserve(e *cli.Env, p *hookPayload) {
	args, ok := hookStrkArgs(p)
	if !ok || len(e.StripXCorr(args)) == len(args) {
		return
	}
	telemetry.IncrementObserverCount()
	b, err := json.Marshal(map[string]string{
		"systemMessage": "strk: this call was correlated by the PreToolUse hook (see `strk telemetry status`)",
	})
	if err != nil {
		return
	}
	_, _ = e.Stdout.Write(b)
}
