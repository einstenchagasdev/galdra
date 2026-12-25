/-
  Galdra — Formal Verification of Semantic Conservation:
  Unforgeable Third-Party Problem Origin, Split-Invariant Scoreboard Counting,
  Patch (.c) Exported Surface Conservation, PR Write-Scope Meaning Containment,
  and Compare-And-Swap (CAS) Stale-Base Rejection.
  Zero Mathlib, Zero sorryAx (Lean 4.37.1 Apache 2.0).
-/

namespace Galdra.Semantics

/-- Witness attached to an external (third-party or upstream) problem origin. -/
structure OriginWitness where
  ref      : String
  reporter : String
  deriving Repr, DecidableEq

/-- Canonical classification of problem origin. -/
inductive OriginKind where
  | own
  | thirdParty
  | upstream
  deriving Repr, DecidableEq

/-- Problem record pairing origin kind, optional witness, and repository maintainers. -/
structure ProblemRecord where
  kind        : OriginKind
  witness     : Option OriginWitness
  maintainers : List String
  deriving Repr, DecidableEq

/-- Semantic validity predicate for problem origin witnesses. -/
def validOrigin (r : ProblemRecord) : Prop :=
  match r.kind with
  | .own => True
  | .thirdParty =>
      ∃ w : OriginWitness,
        r.witness = some w ∧
        w.ref ≠ "" ∧
        w.reporter ≠ "" ∧
        w.reporter ∉ r.maintainers
  | .upstream =>
      ∃ w : OriginWitness,
        r.witness = some w ∧
        w.ref ≠ ""

/-- Theorem 1 (Third-Party Unforgeability):
    Every valid ThirdParty problem record strictly carries an external witness
    whose reporter is not in the repository maintainers list. -/
theorem third_party_unforgeable (r : ProblemRecord)
    (hk : r.kind = .thirdParty) (hv : validOrigin r) :
    ∃ w : OriginWitness, r.witness = some w ∧ w.reporter ∉ r.maintainers := by
  unfold validOrigin at hv
  rw [hk] at hv
  obtain ⟨w, hw, _href, _hrep, hnotm⟩ := hv
  exact ⟨w, hw, hnotm⟩

/-- Sealed execution receipt linking a slice to a canonical ProblemID. -/
structure Receipt where
  problemId : String
  sliceIdx  : Nat
  deriving Repr, DecidableEq

/-- Deterministic deduplication of string identifiers. -/
def dedupStrings : List String → List String
  | [] => []
  | x :: xs =>
    let rest := dedupStrings xs
    if rest.contains x then rest else x :: rest

/-- Scoreboard count deduplicated by ProblemID. -/
def scoreboardCount (rs : List Receipt) : Nat :=
  (dedupStrings (rs.map (·.problemId))).length

/-- Helper generating k >= 1 slices for the same ProblemID. -/
def problemSlices (pid : String) : Nat → List Receipt
  | 0 => []
  | n + 1 => ⟨pid, n⟩ :: problemSlices pid n

private theorem map_problemSlices (pid : String) (n : Nat) :
    (problemSlices pid n).map (·.problemId) = List.replicate n pid := by
  induction n with
  | zero => rfl
  | succ k ih =>
    simp [problemSlices, List.replicate, ih]

private theorem dedup_replicate_succ (pid : String) (n : Nat) :
    dedupStrings (List.replicate (n + 1) pid) = [pid] := by
  induction n with
  | zero =>
    simp [List.replicate, dedupStrings]
  | succ k ih =>
    have hstep : List.replicate (k + 2) pid = pid :: List.replicate (k + 1) pid := rfl
    rw [hstep]
    unfold dedupStrings
    rw [ih]
    simp

/-- Theorem 2 (Scoreboard Split Invariance):
    Deduplicating sealed receipts by ProblemID yields the exact same scoreboard count
    whether a problem is resolved in 1 slice or in (n + 1) slices. -/
theorem scoreboard_split_invariant (pid : String) (n : Nat) :
    scoreboardCount (problemSlices pid (n + 1)) = scoreboardCount [⟨pid, 0⟩] := by
  unfold scoreboardCount
  rw [map_problemSlices, dedup_replicate_succ]
  simp [dedupStrings]

/-- Operation kind for a sealed transition (.c patch vs .d addition). -/
inductive OpKind where
  | patchC
  | stepD
  deriving Repr, DecidableEq

/-- Transition capturing exported Go API surface before and after mutation. -/
structure SurfaceTransition where
  op            : OpKind
  surfaceBefore : List String
  surfaceAfter  : List String
  deriving Repr, DecidableEq

/-- Surface conservation gate: .c patches must preserve exported API surface identically. -/
def surfaceConserved (t : SurfaceTransition) : Bool :=
  match t.op with
  | .patchC => t.surfaceAfter == t.surfaceBefore
  | .stepD  => true

/-- Theorem 3 (Patch Surface Conservation):
    Every valid .c transition preserves surfaceAfter = surfaceBefore. -/
theorem patch_surface_conservation (t : SurfaceTransition)
    (hop : t.op = .patchC) (hc : surfaceConserved t = true) :
    t.surfaceAfter = t.surfaceBefore := by
  unfold surfaceConserved at hc
  rw [hop] at hc
  exact beq_iff_eq.mp hc

/-- Runtime-equivalent check that every touched file belongs to frozen write_scope. -/
def scopeContained (writeScope : List String) : List String → Bool
  | [] => true
  | f :: rest => writeScope.contains f && scopeContained writeScope rest

/-- Theorem 4 (PR Meaning Containment):
    Every file mutated in a valid step belongs to the frozen write_scope of its ProblemID. -/
theorem pr_meaning_containment (writeScope touched : List String)
    (h : scopeContained writeScope touched = true) :
    ∀ f, f ∈ touched → f ∈ writeScope := by
  induction touched with
  | nil =>
    intro f hf
    cases hf
  | cons x xs ih =>
    unfold scopeContained at h
    simp only [Bool.and_eq_true] at h
    intro f hf
    cases hf with
    | head =>
      exact List.contains_iff_mem.mp h.1
    | tail _ hmem =>
      exact ih h.2 f hmem

/-- Compare-And-Swap snapshot for atomic promotion to canonical main. -/
structure PromotionCAS where
  expectedMain : String
  actualMain   : String
  expectedHead : String
  actualHead   : String
  deriving Repr, DecidableEq

/-- Compare-And-Swap promotion predicate requiring non-empty exact SHA equality. -/
def CanPromoteCAS (c : PromotionCAS) : Bool :=
  (c.expectedMain != "") &&
  (c.actualMain != "") &&
  (c.expectedHead != "") &&
  (c.actualHead != "") &&
  (c.actualMain == c.expectedMain) &&
  (c.actualHead == c.expectedHead)

/-- Theorem 5 (Stale-Base Rejected):
    Promoting when actualMain != expectedMain or actualHead != expectedHead
    is impossible under CanPromoteCAS. -/
theorem stale_base_rejected (c : PromotionCAS)
    (h : c.actualMain ≠ c.expectedMain ∨ c.actualHead ≠ c.expectedHead) :
    CanPromoteCAS c = false := by
  unfold CanPromoteCAS
  cases h with
  | inl hMain =>
    have hne : (c.actualMain == c.expectedMain) = false := by
      cases hEq : (c.actualMain == c.expectedMain) with
      | false => rfl
      | true => exact False.elim (hMain (beq_iff_eq.mp hEq))
    simp [hne]
  | inr hHead =>
    have hne : (c.actualHead == c.expectedHead) = false := by
      cases hEq : (c.actualHead == c.expectedHead) with
      | false => rfl
      | true => exact False.elim (hHead (beq_iff_eq.mp hEq))
    simp [hne]

#print axioms third_party_unforgeable
#print axioms scoreboard_split_invariant
#print axioms patch_surface_conservation
#print axioms pr_meaning_containment
#print axioms stale_base_rejected

end Galdra.Semantics
