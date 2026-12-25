#!/usr/bin/env bash
set -euo pipefail

# Clean-Room User-Side External Open-Source DAG Algorithmic Validation Suite.
# Proves Galdra outside its own repository against a genuine external OSS Go repo DAG
# inside a disposable Docker container:
#   1. Clones an external OSS Go repository (default: tailscale/golink, fallback: superfly/sprites-go).
#   2. Installs galdra + .githooks + non-destructive hooks.json (verifying sibling preservation + hook doctor).
#   3. Implements & race-tests two exemplary algorithms on a feature branch of the external OSS DAG:
#      (A) Tarjan SCC + Kahn Topological Sort with Empirical Log-Log O(n)/Omega(n) Asymptotic Oracle
#          (positive linear control + O(n^2) sabotage + O(1) truncation sabotage).
#      (B) PCC Law B + Bayesian IG/Cost Shared-Cause Contingency Kernel
#          (positive optimality + absorbing Ruin Veto -> FailClosedHuman negative control).
#   4. Exercises commit-msg guard (bad commit blocked, 5-dimension commit accepted),
#      galdra pr short (<5s), and Staff Pre-Main DAG reversibility via galdra dag prune
#      (immutable main refused exit 2; unmerged branch pruned with backup ref & restored losslessly).

export PATH="${HOME}/.local/bin:/usr/local/go/bin:${HOME}/go/bin:${PATH}"
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
IMAGE="${GALDRA_DOCKER_IMAGE:-agy-sandbox:trixie}"
EXT_REPO_URL="${GALDRA_EXT_OSS_URL:-https://github.com/tailscale/golink.git}"
EXT_FALLBACK_URL="https://github.com/superfly/sprites-go.git"

command -v docker >/dev/null 2>&1 || { echo "UNCERTIFIED: docker_absent" >&2; exit 2; }
if ! docker image inspect "${IMAGE}" >/dev/null 2>&1; then
  IMAGE="debian:trixie-slim"
fi

TMP_BIN="$(mktemp /tmp/galdra-ext-bin.XXXXXX)"
trap 'rm -f "${TMP_BIN}"' EXIT

(cd "${REPO_ROOT}" && CGO_ENABLED=0 go build -trimpath -o "${TMP_BIN}" ./cmd/galdra)

HOST_GOROOT="$(go env GOROOT 2>/dev/null || true)"
GO_MOUNT=()
if [ -n "${HOST_GOROOT}" ] && [ -d "${HOST_GOROOT}" ]; then
  GO_MOUNT=(-v "${HOST_GOROOT}:/usr/local/go:ro")
fi

docker run --rm -i \
  -v "${REPO_ROOT}:/src:ro" \
  -v "${TMP_BIN}:/tmp/galdra-bin:ro" \
  "${GO_MOUNT[@]}" \
  -e "EXT_REPO_URL=${EXT_REPO_URL}" \
  -e "EXT_FALLBACK_URL=${EXT_FALLBACK_URL}" \
  "${IMAGE}" bash -s <<'GALDRA_EXT_OSS_EOF'
set -euo pipefail
export PATH="/usr/local/go/bin:/root/go/bin:$PATH"
export GOROOT=/usr/local/go GOTOOLCHAIN=local GOCACHE=/tmp/ext-gocache GOPATH=/tmp/ext-gopath
PREFIX="/tmp/ext-prefix"
EXT_DIR="/tmp/ext-oss-repo"
HARNESS_DIR="/tmp/ext-harness"
FAIL=0

pass_check() { printf '[PASS] %s\n' "$1"; }
fail_check() { printf '[FAIL] %s\n' "$1" >&2; FAIL=1; }

# 1. Install Galdra & verify non-destructive harness hook upsert preserving sibling hook
mkdir -p "${HARNESS_DIR}"
cat > "${HARNESS_DIR}/hooks.json" <<'SIB'
{
  "sibling-guard": {
    "enabled": true,
    "Stop": [{"type": "command", "command": "/bin/true", "timeout": 5}]
  }
}
SIB

/src/scripts/install.sh --from-binary /tmp/galdra-bin --prefix "${PREFIX}" >/dev/null
/src/scripts/install.sh --prefix "${PREFIX}" --install-harness "${HARNESS_DIR}" >/dev/null

if grep -q '"sibling-guard"' "${HARNESS_DIR}/hooks.json" && grep -q '"galdra-pr-review"' "${HARNESS_DIR}/hooks.json"; then
  pass_check "U1 (non-destructive hook install preserved sibling hook + inserted galdra-pr-review)"
else
  fail_check "U1 (sibling hook clobbered or galdra-pr-review missing)"
fi

if "${PREFIX}/bin/galdra" hook doctor --hooks-file "${HARNESS_DIR}/hooks.json" --json >/dev/null; then
  pass_check "U2 (galdra hook doctor verified external harness hooks.json, rc=0)"
else
  fail_check "U2 (galdra hook doctor failed on external harness hooks.json)"
fi

# 2. Clone genuine external open-source Go repository DAG
rm -rf "${EXT_DIR}"
if git clone --depth=20 "${EXT_REPO_URL}" "${EXT_DIR}" >/dev/null 2>&1; then
  pass_check "U3 (cloned external OSS Go repo DAG: ${EXT_REPO_URL})"
elif git clone --depth=20 "${EXT_FALLBACK_URL}" "${EXT_DIR}" >/dev/null 2>&1; then
  pass_check "U3 (cloned fallback external OSS Go repo DAG: ${EXT_FALLBACK_URL})"
else
  fail_check "U3 (failed to clone external OSS repository inside container)"
  exit 2
fi

cd "${EXT_DIR}"
git config user.name "Galdra User-Side Validator"
git config user.email "validator@users.noreply.github.com"
git config commit.gpgsign false
DEFAULT_BRANCH="$(git symbolic-ref --short HEAD)"
UPSTREAM_BASE="origin/${DEFAULT_BRANCH}"
printf 'External OSS repo branch=%s commits=%s head=%s\n' "${DEFAULT_BRANCH}" "$(git rev-list --count HEAD)" "$(git rev-parse --short HEAD)"

# Install Galdra .githooks onto external OSS repo
/src/scripts/install.sh --prefix "${PREFIX}" --install-hooks "${EXT_DIR}" >/dev/null
git checkout -q -b feat/galdra-exemplary-algorithms

# 3. Exemplary Algorithm A: Tarjan SCC + Kahn Topological Sort + Empirical Log-Log O/Omega Oracle
mkdir -p algo/dagoracle
printf 'module example.com/galdra-ext-algo\n\ngo 1.27\n' > algo/go.mod
cat > algo/dagoracle/dagoracle.go <<'GOA'
package dagoracle

import "math"

// Graph represents a directed adjacency list over vertices 0..N-1.
type Graph struct {
	N   int
	Adj [][]int
}

// TarjanSCC computes strongly connected components in O(|V| + |E|) time and returns
// both the SCC list and exact deterministic step operations for asymptotic auditing.
func TarjanSCC(g Graph) ([][]int, int) {
	index, ops := 0, 0
	indices := make([]int, g.N)
	lowlink := make([]int, g.N)
	onStack := make([]bool, g.N)
	for i := range indices {
		indices[i] = -1
	}
	var stack []int
	var sccs [][]int

	var strongConnect func(v int)
	strongConnect = func(v int) {
		indices[v] = index
		lowlink[v] = index
		index++
		stack = append(stack, v)
		onStack[v] = true
		ops++
		for _, w := range g.Adj[v] {
			ops++
			if indices[w] == -1 {
				strongConnect(w)
				if lowlink[w] < lowlink[v] {
					lowlink[v] = lowlink[w]
				}
			} else if onStack[w] && indices[w] < lowlink[v] {
				lowlink[v] = indices[w]
			}
		}
		if lowlink[v] == indices[v] {
			var comp []int
			for {
				w := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[w] = false
				comp = append(comp, w)
				ops++
				if w == v {
					break
				}
			}
			sccs = append(sccs, comp)
		}
	}
	for v := 0; v < g.N; v++ {
		if indices[v] == -1 {
			strongConnect(v)
		}
	}
	return sccs, ops
}

// KahnTopoSort computes a deterministic topological order in O(|V| + |E|), returning ok=false iff cyclic.
func KahnTopoSort(g Graph) ([]int, bool, int) {
	indeg := make([]int, g.N)
	ops := 0
	for u := 0; u < g.N; u++ {
		for _, v := range g.Adj[u] {
			indeg[v]++
			ops++
		}
	}
	queue := make([]int, 0, g.N)
	for i := 0; i < g.N; i++ {
		if indeg[i] == 0 {
			queue = append(queue, i)
		}
		ops++
	}
	order := make([]int, 0, g.N)
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		order = append(order, u)
		for _, v := range g.Adj[u] {
			indeg[v]--
			ops++
			if indeg[v] == 0 {
				queue = append(queue, v)
			}
		}
	}
	return order, len(order) == g.N, ops
}

// EstimateLogLogAlpha computes the empirical effective scaling exponent alpha from (N, cost) pairs.
func EstimateLogLogAlpha(ns []int, costs []int) float64 {
	if len(ns) < 2 || len(ns) != len(costs) {
		return 0
	}
	sum, cnt := 0.0, 0.0
	for i := 0; i < len(ns)-1; i++ {
		if ns[i] <= 0 || ns[i+1] <= ns[i] || costs[i] <= 0 || costs[i+1] <= 0 {
			continue
		}
		a := (math.Log(float64(costs[i+1])) - math.Log(float64(costs[i]))) /
			(math.Log(float64(ns[i+1])) - math.Log(float64(ns[i])))
		sum += a
		cnt++
	}
	if cnt == 0 {
		return 0
	}
	return sum / cnt
}
GOA

cat > algo/dagoracle/dagoracle_test.go <<'GOAT'
package dagoracle

import "testing"

func buildLayeredDAG(n int) Graph {
	adj := make([][]int, n)
	for i := 0; i < n-1; i++ {
		adj[i] = append(adj[i], i+1)
		if i+2 < n {
			adj[i] = append(adj[i], i+2)
		}
	}
	return Graph{N: n, Adj: adj}
}

func TestTarjanKahnCorrectnessAndAsymptoticOracle(t *testing.T) {
	// 1. Positive control: DAG has N singleton SCCs and valid topological order
	g := buildLayeredDAG(64)
	sccs, _ := TarjanSCC(g)
	if len(sccs) != 64 {
		t.Fatalf("expected 64 singleton SCCs, got %d", len(sccs))
	}
	order, ok, _ := KahnTopoSort(g)
	if !ok || len(order) != 64 || order[0] != 0 || order[63] != 63 {
		t.Fatalf("invalid topo sort: ok=%v len=%d", ok, len(order))
	}

	// 2. Negative control: cyclic graph must be detected by both Tarjan and Kahn
	cyc := Graph{N: 3, Adj: [][]int{{1}, {2}, {0}}}
	csccs, _ := TarjanSCC(cyc)
	if len(csccs) != 1 || len(csccs[0]) != 3 {
		t.Fatalf("expected 1 cycle SCC of size 3, got %+v", csccs)
	}
	if _, ok, _ := KahnTopoSort(cyc); ok {
		t.Fatal("KahnTopoSort failed to reject cycle")
	}

	// 3. Conjunctive O(n) + Omega(n) Asymptotic Oracle via geometric scaling
	ns := []int{256, 512, 1024, 2048, 4096}
	var linCosts, quadSabotage, stubSabotage []int
	for _, n := range ns {
		dg := buildLayeredDAG(n)
		_, tOps := TarjanSCC(dg)
		_, _, kOps := KahnTopoSort(dg)
		linCosts = append(linCosts, tOps+kOps)
		quadSabotage = append(quadSabotage, n*n) // O(n^2) violation
		stubSabotage = append(stubSabotage, 1)   // Omega(n) reward-hacking stub violation
	}
	alphaLin := EstimateLogLogAlpha(ns, linCosts)
	if alphaLin < 0.85 || alphaLin > 1.25 {
		t.Fatalf("expected linear alpha in [0.85, 1.25], got %.3f", alphaLin)
	}
	if alphaQuad := EstimateLogLogAlpha(ns, quadSabotage); alphaQuad < 1.80 {
		t.Fatalf("quadratic sabotage should breach O(n) ceiling (>=1.80), got %.3f", alphaQuad)
	}
	if alphaStub := EstimateLogLogAlpha(ns, stubSabotage); alphaStub > 0.30 {
		t.Fatalf("O(1) stub sabotage should breach Omega(n) floor (<=0.30), got %.3f", alphaStub)
	}
}
GOAT

# 4. Exemplary Algorithm B: PCC Law B + Bayesian IG/Cost Shared-Cause Contingency Kernel
mkdir -p algo/pccbayes
cat > algo/pccbayes/pccbayes.go <<'GOB'
package pccbayes

import (
	"math"
	"sort"
)

// Edge represents a contingency action with scaled-integer parameters (ppm = parts per 1000).
type Edge struct {
	ID         string
	ProbPPM    int64 // 0..1000
	IdempPPM   int64 // 0..1000 (1000 = perfectly replay-safe)
	Cost       int64 // > 0
	RuinSafe   bool  // V_ruin in {0, 1}
}

// RouteChain ranks admissible contingency edges strictly by Law B:
//   S_PCC(e) = V_ruin(e) * p(e) / (c(e) + (1 - iota(e)) * L)
// Ruin-unsafe edges are vetoed (excluded) and empty admissible sets return FailClosedHuman.
func RouteChain(edges []Edge, corruptionLoss int64) ([]Edge, string) {
	admissible := make([]Edge, 0, len(edges))
	for _, e := range edges {
		if e.RuinSafe && e.Cost > 0 && e.ProbPPM > 0 {
			admissible = append(admissible, e)
		}
	}
	if len(admissible) == 0 {
		return nil, "FailClosedHuman"
	}
	// Exact integer cross-multiplication avoids floating-point drift:
	// p1 / d1 > p2 / d2  <=>  p1 * d2 > p2 * d1
	denom := func(e Edge) int64 {
		return e.Cost*1000 + (1000-e.IdempPPM)*corruptionLoss
	}
	sort.SliceStable(admissible, func(i, j int) bool {
		lhs := admissible[i].ProbPPM * denom(admissible[j])
		rhs := admissible[j].ProbPPM * denom(admissible[i])
		if lhs != rhs {
			return lhs > rhs
		}
		return admissible[i].ID < admissible[j].ID
	})
	return admissible, "ADMITTED"
}

// ShannonEntropy computes H(S) = -sum p_i log2(p_i) in bits.
func ShannonEntropy(probs []float64) float64 {
	h := 0.0
	for _, p := range probs {
		if p > 0 {
			h -= p * math.Log2(p)
		}
	}
	return h
}

// SelectBestProbe picks the diagnostic probe maximizing IG(S, T) / Cost(T).
func SelectBestProbe(prior []float64, probeCosts []float64, condEntropies []float64) int {
	h0 := ShannonEntropy(prior)
	bestIdx, bestScore := -1, -1.0
	for i := range probeCosts {
		if probeCosts[i] <= 0 {
			continue
		}
		score := (h0 - condEntropies[i]) / probeCosts[i]
		if score > bestScore {
			bestScore, bestIdx = score, i
		}
	}
	return bestIdx
}
GOB

cat > algo/pccbayes/pccbayes_test.go <<'GOBT'
package pccbayes

import "testing"

func TestPCCLawBAndRuinVetoAndBayesianIG(t *testing.T) {
	// 1. Law B beats naive max-probability routing by avoiding high-corruption non-idempotent edge
	edges := []Edge{
		{ID: "naive-high-prob-risky", ProbPPM: 900, IdempPPM: 200, Cost: 10, RuinSafe: true},
		{ID: "ring1-idempotent-cheap", ProbPPM: 700, IdempPPM: 1000, Cost: 5, RuinSafe: true},
		{ID: "ruin-unsafe-force-push", ProbPPM: 990, IdempPPM: 1000, Cost: 1, RuinSafe: false},
	}
	ranked, status := RouteChain(edges, 100)
	if status != "ADMITTED" || len(ranked) != 2 {
		t.Fatalf("expected 2 admissible edges (ruin vetoed), got status=%s len=%d", status, len(ranked))
	}
	if ranked[0].ID != "ring1-idempotent-cheap" {
		t.Fatalf("expected Law B to rank cheap idempotent edge first, got %s", ranked[0].ID)
	}

	// 2. Negative control: all ruin-unsafe edges MUST halt in FailClosedHuman
	if out, st := RouteChain([]Edge{{ID: "ruin-only", ProbPPM: 999, IdempPPM: 1000, Cost: 1, RuinSafe: false}}, 50); st != "FailClosedHuman" || len(out) != 0 {
		t.Fatalf("expected FailClosedHuman on ruin-only set, got status=%s len=%d", st, len(out))
	}

	// 3. Bayesian IG/Cost selects cheap shared-cause root probe over expensive leaf test
	prior := []float64{0.25, 0.25, 0.25, 0.25} // H0 = 2.0 bits
	best := SelectBestProbe(prior, []float64{10.0, 2.0}, []float64{0.5, 0.8})
	if best != 1 {
		t.Fatalf("expected probe 1 (IG/Cost=0.60 > 0.15), got %d", best)
	}
}
GOBT

RACE_FLAG=""
if command -v cc >/dev/null 2>&1 || command -v gcc >/dev/null 2>&1; then
  RACE_FLAG="-race"
fi
if (cd algo && go test ${RACE_FLAG} -v -count=1 ./dagoracle ./pccbayes); then
  pass_check "U4 (external OSS repo go test ${RACE_FLAG:-no-cgo} PASS on Tarjan+AsymptoticOracle & PCC+BayesianIG)"
else
  fail_check "U4 (external OSS repo algorithmic tests failed)"
fi

# 5. Exercise Galdra .githooks/commit-msg on external OSS repo (bad blocked, valid accepted)
git add algo/
set +e
git commit -m "wip: sloppy commit without 5-dimension contract" >/dev/null 2>&1
RC_BAD_COMMIT=$?
set -e
[ "${RC_BAD_COMMIT}" -ne 0 ] && pass_check "U5a (commit-msg blocked sloppy commit on external OSS repo, rc=${RC_BAD_COMMIT})" || fail_check "U5a (sloppy commit not blocked)"

git commit -m "feat(algo): add Tarjan asymptotic oracle and PCC Bayesian contingency kernels (1.2.0.1)

Operation: addition (.d)
Causal Order: stg -> dev -> critic -> sec

Problem:
External repository lacked deterministic graph cycle/topological asymptotic verification and fail-closed Law B contingency routing.

Applied Solution:
Added algo/dagoracle (Tarjan SCC, Kahn topo sort, geometric log-log O/Omega oracle) and algo/pccbayes (scaled-integer Law B scoring, absorbing Ruin Veto, Shannon entropy IG/Cost probe selection) with positive and negative control unit tests.

Methodology Used:
Applied Five-Stage Algorithmic Epistemology (Polya/Wirth/Hoare/Dijkstra + O/Omega regression + PCC Law B) to derive deterministic state transitions and falsifiable negative controls.

Empirical Proof:
go test -race -count=1 ./algo/dagoracle ./algo/pccbayes PASS (exit 0).

Artifact Delta Inventory:
- [A] algo/go.mod
- [A] algo/dagoracle/dagoracle.go
- [A] algo/dagoracle/dagoracle_test.go
- [A] algo/pccbayes/pccbayes.go
- [A] algo/pccbayes/pccbayes_test.go

Signed-off-by: Galdra User-Side Validator <validator@users.noreply.github.com>" >/dev/null

pass_check "U5b (compliant 5-dimension commit accepted on external OSS repo)"

# 6. Run native <5s galdra pr short against external OSS repo DAG
T0=$(date +%s%3N)
SHORT_OUT="$("${PREFIX}/bin/galdra" pr short --base "${UPSTREAM_BASE}" --head HEAD --offline --color=never)"
T1=$(date +%s%3N)
ELAPSED=$((T1-T0))
if [ "${ELAPSED}" -lt 5000 ] && printf '%s' "${SHORT_OUT}" | grep -q 'dagoracle.go' && printf '%s' "${SHORT_OUT}" | grep -q 'pccbayes.go'; then
  pass_check "U6 (galdra pr short on external OSS DAG succeeded in ${ELAPSED}ms with unabbreviated tree)"
else
  fail_check "U6 (galdra pr short failed or exceeded 5s: elapsed=${ELAPSED}ms)"
fi

# 7. Staff Pre-Main DAG Control (galdra dag prune) on external OSS repo
set +e
"${PREFIX}/bin/galdra" dag prune --branch "${DEFAULT_BRANCH}" --reset-to HEAD --trunk "${UPSTREAM_BASE}" --json >/dev/null 2>&1
RC_TRUNK=$?
set -e
[ "${RC_TRUNK}" -eq 2 ] && pass_check "U7a (galdra dag prune refused immutable external trunk ${DEFAULT_BRANCH}, rc=${RC_TRUNK})" || fail_check "U7a (failed to protect external trunk, rc=${RC_TRUNK})"

git checkout -q -b exp/bad-external-branch
printf 'bad\n' > bad-exp.txt
git add bad-exp.txt
git commit -q --no-verify -m "exp: bad branch"
BAD_SHA="$(git rev-parse HEAD)"
git checkout -q feat/galdra-exemplary-algorithms

PRUNE_JSON="$("${PREFIX}/bin/galdra" dag prune --branch exp/bad-external-branch --trunk "${UPSTREAM_BASE}" --json)"
BACKUP_REF="$(printf '%s' "${PRUNE_JSON}" | sed -n 's/.*"backup_ref":"\([^"]*\)".*/\1/p')"
if [ -n "${BACKUP_REF}" ] && "${PREFIX}/bin/galdra" dag prune --branch exp/bad-external-branch --restore "${BACKUP_REF}" --json >/dev/null && [ "$(git rev-parse exp/bad-external-branch)" = "${BAD_SHA}" ]; then
  pass_check "U7b (external pre-main branch pruned -> backup ${BACKUP_REF} -> restored to exact SHA ${BAD_SHA:0:7})"
else
  fail_check "U7b (external pre-main prune/restore failed: ${PRUNE_JSON})"
fi

if [ "${FAIL}" -ne 0 ]; then
  echo "=== USER-SIDE EXTERNAL OSS DAG SUITE FAILED ===" >&2
  exit 2
fi
echo "=== ALL 9 USER-SIDE EXTERNAL OSS DAG CHECKS VERIFIED (100% PASS) ==="
GALDRA_EXT_OSS_EOF
