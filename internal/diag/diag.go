package diag

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
)

const (
	// ExitOK indicates successful execution.
	ExitOK = 0
	// ExitRuntime indicates an unexpected runtime or infrastructure failure.
	ExitRuntime = 1
	// ExitContract indicates a deterministic contract or policy violation (fail-closed).
	ExitContract = 2
)

// Kind classifies a diagnostic error into the coarse POSIX exit-code channel.
type Kind int

const (
	// KindRuntime maps to exit 1 (OS/IO/runtime infrastructure faults).
	KindRuntime Kind = ExitRuntime
	// KindContract maps to exit 2 (caller/syntax/policy contract violations).
	KindContract Kind = ExitContract
)

// ExitCode returns the POSIX exit code associated with k.
func (k Kind) ExitCode() int {
	if k == KindContract {
		return ExitContract
	}
	return ExitRuntime
}

const (
	// CLI & Dispatch (KindContract, exit 2)
	ReasonUnknownCommand     = "err_unknown_command"
	ReasonInvalidFlag        = "err_invalid_flag"
	ReasonMissingRequiredArg = "err_missing_required_arg"
	ReasonUnexpectedArg      = "err_unexpected_arg"

	// Infrastructure & Environment (KindRuntime, exit 1)
	ReasonIO               = "err_io"
	ReasonInternal         = "err_internal"
	ReasonSubstrateMissing = "err_substrate_missing"
	ReasonSubstrateFailed  = "err_substrate_failed"

	// DAG, Topology & Document Substrate (KindContract, exit 2)
	ReasonDAGImmutability      = "err_dag_immutability_violation"
	ReasonDAGAncestry          = "err_dag_ancestry_violation"
	ReasonTopologyMismatch     = "err_topology_mismatch"
	ReasonAirgapViolation      = "err_airgap_violation"
	ReasonConstitutionDup      = "err_constitution_duplication"
	ReasonBackmatterInvalid    = "err_backmatter_invalid"
	ReasonBlastRadiusExceeded  = "err_blast_radius_exceeded"
	ReasonOPSECLeak            = "err_opsec_leak"
	ReasonCriticSealInvalid    = "err_critic_seal_invalid"
	ReasonArchCycle            = "err_arch_cycle"
	ReasonAntiDilution         = "err_anti_dilution"
	ReasonFSMTransitionInvalid = "err_fsm_transition_invalid"
	ReasonPathEscape           = "err_path_escape"
	ReasonPhaseAlreadyExists   = "err_phase_already_exists"
	ReasonTreeAbbreviated      = "err_tree_abbreviated"
	ReasonOperationPurity      = "err_operation_purity_violation"
	ReasonZoneViolation        = "err_zone_violation"
	ReasonSemanticDrift        = "err_semantic_drift"
	ReasonOriginUnwitnessed    = "err_origin_unwitnessed"
	ReasonStaleBase            = "err_stale_base"
	ReasonHookInstallInvalid   = "err_hook_install_invalid"
	ReasonSyncDrift            = "err_sync_drift"
	ReasonSovereignKeyRequired = "err_sovereign_key_required"
)

var reasonPattern = regexp.MustCompile(`^err_[a-z][a-z0-9_]*$`)

// Error is the canonical structured error envelope emitted to stderr on non-zero exit.
type Error struct {
	Kind    Kind   `json:"-"`
	OK      bool   `json:"ok"`
	Command string `json:"command"`
	Reason  string `json:"reason"`
	Message string `json:"message"`
	Hint    string `json:"hint,omitempty"`
	File    string `json:"file,omitempty"`
	Line    int    `json:"line,omitempty"`
	Column  int    `json:"column,omitempty"`
}

// New constructs a structured Error with explicit Kind, command, frozen err_* reason, and message.
func New(kind Kind, command, reason, message string) *Error {
	return &Error{
		Kind:    normalizeKind(kind),
		OK:      false,
		Command: command,
		Reason:  reason,
		Message: message,
	}
}

// Contract constructs a KindContract (exit 2) structured Error.
func Contract(command, reason, message string) *Error {
	return New(KindContract, command, reason, message)
}

// Runtime constructs a KindRuntime (exit 1) structured Error.
func Runtime(command, reason, message string) *Error {
	return New(KindRuntime, command, reason, message)
}

// WithSpan returns a copy of e annotated with optional source coordinates.
func (e *Error) WithSpan(file string, line, column int) *Error {
	if e == nil {
		return nil
	}
	cp := *e
	cp.OK = false
	cp.Kind = normalizeKind(cp.Kind)
	cp.File = file
	cp.Line = line
	cp.Column = column
	return &cp
}

// ExitCode returns the POSIX exit code (1 or 2) for e.
func (e *Error) ExitCode() int {
	if e == nil {
		return ExitOK
	}
	return normalizeKind(e.Kind).ExitCode()
}

// WithHint returns a copy of e annotated with an actionable remediation hint.
func (e *Error) WithHint(hint string) *Error {
	if e == nil {
		return nil
	}
	cp := *e
	cp.OK = false
	cp.Kind = normalizeKind(cp.Kind)
	cp.Hint = hint
	return &cp
}

// Error implements the standard error interface.
func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if e.Message == "" {
		return e.Reason
	}
	return fmt.Sprintf("%s: %s", e.Reason, e.Message)
}

// MarshalJSONLine serializes e as a single-line JSON object terminated with a newline.
func (e *Error) MarshalJSONLine() ([]byte, error) {
	if e == nil {
		return nil, errors.New("diag: nil error")
	}
	cp := *e
	cp.OK = false
	raw, err := json.Marshal(&cp)
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}

// ExitCodeOf extracts the canonical exit code (0, 1, or 2) from err.
func ExitCodeOf(err error) int {
	if err == nil {
		return ExitOK
	}
	var de *Error
	if errors.As(err, &de) && de != nil {
		return de.ExitCode()
	}
	return ExitRuntime
}

// FromError normalizes err into a *Error, wrapping non-diag errors as KindRuntime / err_internal.
func FromError(command string, err error) *Error {
	if err == nil {
		return nil
	}
	var de *Error
	if errors.As(err, &de) && de != nil {
		cp := *de
		cp.Kind = normalizeKind(cp.Kind)
		cp.OK = false
		if cp.Command == "" {
			cp.Command = command
		}
		return &cp
	}
	return Runtime(command, ReasonInternal, err.Error())
}

// IsValidReason reports whether reason conforms to the frozen err_* snake_case contract.
func IsValidReason(reason string) bool {
	return reasonPattern.MatchString(reason)
}

func normalizeKind(kind Kind) Kind {
	if kind == KindContract {
		return KindContract
	}
	return KindRuntime
}
