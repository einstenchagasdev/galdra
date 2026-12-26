package diag

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
)

func TestExitTriadAndKinds(t *testing.T) {
	if ExitOK != 0 || ExitRuntime != 1 || ExitContract != 2 {
		t.Fatalf("unexpected exit triad: OK=%d Runtime=%d Contract=%d", ExitOK, ExitRuntime, ExitContract)
	}
	if KindRuntime.ExitCode() != ExitRuntime {
		t.Fatalf("KindRuntime.ExitCode() = %d, want %d", KindRuntime.ExitCode(), ExitRuntime)
	}
	if KindContract.ExitCode() != ExitContract {
		t.Fatalf("KindContract.ExitCode() = %d, want %d", KindContract.ExitCode(), ExitContract)
	}
	if Kind(99).ExitCode() != ExitRuntime {
		t.Fatalf("unknown Kind should normalize to ExitRuntime (%d)", ExitRuntime)
	}
}

func TestMarshalJSONLineAndSpanOmitEmpty(t *testing.T) {
	base := Contract("help", ReasonUnknownCommand, "unknown command: foo")
	raw, err := base.MarshalJSONLine()
	if err != nil {
		t.Fatalf("MarshalJSONLine failed: %v", err)
	}
	if !bytes.HasSuffix(raw, []byte("\n")) || bytes.Count(raw, []byte("\n")) != 1 {
		t.Fatalf("expected single-line JSON with newline, got %q", string(raw))
	}

	var m map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(raw), &m); err != nil {
		t.Fatalf("unmarshal base JSON: %v", err)
	}
	if m["ok"] != false || m["command"] != "help" || m["reason"] != ReasonUnknownCommand || m["message"] != "unknown command: foo" {
		t.Fatalf("unexpected envelope fields: %+v", m)
	}
	for _, omitted := range []string{"file", "line", "column"} {
		if _, exists := m[omitted]; exists {
			t.Fatalf("expected %q to be omitted when empty, got %+v", omitted, m)
		}
	}

	withSpan := base.WithSpan("plan.galdra", 4, 12)
	rawSpan, err := withSpan.MarshalJSONLine()
	if err != nil {
		t.Fatalf("MarshalJSONLine(withSpan) failed: %v", err)
	}
	var ms map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(rawSpan), &ms); err != nil {
		t.Fatalf("unmarshal span JSON: %v", err)
	}
	if ms["file"] != "plan.galdra" || ms["line"] != float64(4) || ms["column"] != float64(12) {
		t.Fatalf("unexpected span fields: %+v", ms)
	}
}

func TestExitCodeOfAndFromError(t *testing.T) {
	if got := ExitCodeOf(nil); got != ExitOK {
		t.Fatalf("ExitCodeOf(nil) = %d, want %d", got, ExitOK)
	}
	if got := FromError("version", nil); got != nil {
		t.Fatalf("FromError(nil) = %+v, want nil", got)
	}

	plain := errors.New("unexpected fault")
	if got := ExitCodeOf(plain); got != ExitRuntime {
		t.Fatalf("ExitCodeOf(plain) = %d, want %d", got, ExitRuntime)
	}
	wrappedPlain := FromError("version", plain)
	if wrappedPlain.Kind != KindRuntime || wrappedPlain.OK != false || wrappedPlain.Command != "version" || wrappedPlain.Reason != ReasonInternal {
		t.Fatalf("unexpected FromError(plain): %+v", wrappedPlain)
	}

	wrappedContract := fmt.Errorf("dispatch: %w", Contract("", ReasonInvalidFlag, "unknown flag: --bogus"))
	if got := ExitCodeOf(wrappedContract); got != ExitContract {
		t.Fatalf("ExitCodeOf(wrappedContract) = %d, want %d", got, ExitContract)
	}
	extracted := FromError("help", wrappedContract)
	if extracted.Kind != KindContract || extracted.OK != false || extracted.Command != "help" || extracted.Reason != ReasonInvalidFlag {
		t.Fatalf("unexpected FromError(wrappedContract): %+v", extracted)
	}
}

func TestFrozenReasonCatalog(t *testing.T) {
	valid := []string{
		ReasonUnknownCommand,
		ReasonInvalidFlag,
		ReasonMissingRequiredArg,
		ReasonUnexpectedArg,
		ReasonIO,
		ReasonInternal,
		ReasonSubstrateMissing,
		ReasonSubstrateFailed,
		ReasonDAGImmutability,
		ReasonDAGAncestry,
		ReasonTopologyMismatch,
		ReasonAirgapViolation,
		ReasonConstitutionDup,
		ReasonBackmatterInvalid,
		ReasonBlastRadiusExceeded,
		ReasonOPSECLeak,
		ReasonCriticSealInvalid,
		ReasonArchCycle,
		ReasonAntiDilution,
		ReasonFSMTransitionInvalid,
		ReasonPathEscape,
		ReasonPhaseAlreadyExists,
		ReasonTreeAbbreviated,
		ReasonOperationPurity,
		ReasonZoneViolation,
		ReasonSemanticDrift,
		ReasonOriginUnwitnessed,
		ReasonStaleBase,
		ReasonHookInstallInvalid,
		ReasonSyncDrift,
		ReasonSovereignKeyRequired,
	}
	for _, r := range valid {
		if !IsValidReason(r) {
			t.Errorf("IsValidReason(%q) = false, want true", r)
		}
	}
	invalid := []string{"", "unknown_command", "err_", "ERR_IO", "err_bad-dash", "err_1bad"}
	for _, r := range invalid {
		if IsValidReason(r) {
			t.Errorf("IsValidReason(%q) = true, want false", r)
		}
	}
}

func TestWithHintOmitEmptyAndPreservation(t *testing.T) {
	var nilErr *Error
	if nilErr.WithHint("noop") != nil {
		t.Fatal("nil.WithHint must return nil")
	}
	base := Contract("cli", ReasonInvalidFlag, "unknown flag: --x")
	rawBase, err := base.MarshalJSONLine()
	if err != nil {
		t.Fatalf("MarshalJSONLine(base): %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(rawBase), &m); err != nil {
		t.Fatalf("unmarshal base: %v", err)
	}
	if _, exists := m["hint"]; exists {
		t.Fatalf("expected empty hint to be omitted, got %+v", m)
	}
	hinted := base.WithHint("Run 'galdra --help'.")
	if base.Hint != "" || hinted.Hint != "Run 'galdra --help'." {
		t.Fatalf("WithHint mutated base or failed: base=%q hinted=%q", base.Hint, hinted.Hint)
	}
	rawHint, err := hinted.MarshalJSONLine()
	if err != nil {
		t.Fatalf("MarshalJSONLine(hinted): %v", err)
	}
	var mh map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(rawHint), &mh); err != nil {
		t.Fatalf("unmarshal hinted: %v", err)
	}
	if mh["hint"] != "Run 'galdra --help'." {
		t.Fatalf("unexpected hint field: %+v", mh)
	}
	if extracted := FromError("cli", fmt.Errorf("wrap: %w", hinted)); extracted.Hint != hinted.Hint {
		t.Fatalf("FromError lost hint: got %q, want %q", extracted.Hint, hinted.Hint)
	}
}
