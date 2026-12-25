#!/usr/bin/env bash
set -euo pipefail

# Galdra deterministic POSIX installer, upgrader, child-hook distributor, and uninstaller.
# Zero Python dependencies; atomic temp-file + mv replacement; 2x idempotent.

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"

PREFIX="${HOME}/.local"
FROM_BINARY=""
FROM_DIR=""
HOOKS_TARGET=""
HARNESS_TARGET=""
DO_UPGRADE=0
DO_UNINSTALL=0
DO_INSTALL=0

TMP_BIN=""
TMP_SKILLS=""
TMP_MANIFEST=""
TMP_BUILD_BIN=""
TMP_HOOK=""
TMP_HARNESS=""

cleanup() {
  local rc=$?
  [[ -n "${TMP_BIN}" && -e "${TMP_BIN}" ]] && rm -f "${TMP_BIN}" || true
  [[ -n "${TMP_SKILLS}" && -e "${TMP_SKILLS}" ]] && rm -rf "${TMP_SKILLS}" || true
  [[ -n "${TMP_MANIFEST}" && -e "${TMP_MANIFEST}" ]] && rm -f "${TMP_MANIFEST}" || true
  [[ -n "${TMP_BUILD_BIN}" && -e "${TMP_BUILD_BIN}" ]] && rm -f "${TMP_BUILD_BIN}" || true
  [[ -n "${TMP_HOOK}" && -e "${TMP_HOOK}" ]] && rm -f "${TMP_HOOK}" || true
  [[ -n "${TMP_HARNESS}" && -e "${TMP_HARNESS}" ]] && rm -f "${TMP_HARNESS}" || true
  exit "${rc}"
}
trap cleanup EXIT

usage() {
  cat <<'USAGE'
Usage: scripts/install.sh [OPTIONS]

Options:
  --prefix <dir>            Installation prefix (default: $HOME/.local)
  --from-binary <path>      Install using an existing prebuilt galdra binary
  --from-dir <dir>          Install using a directory containing galdra or bin/galdra
  --upgrade                 Atomically upgrade binary, skills/, and manifest.sha256
  --install-hooks <repo>    Install .githooks/commit-msg, tree-no-abbrev.sh, post-commit in <repo>
  --install-harness <dir>   Write atomic Antigravity hooks.json into <dir> and verify via galdra hook doctor
  --uninstall               Remove binary, skills/, and manifest under <prefix>
  -h, --help                Show this help message
USAGE
}

die() {
  printf 'install.sh: error: %s\n' "$*" >&2
  exit 2
}

require_arg() {
  local flag="$1"
  local val="${2:-}"
  if [[ -z "${val}" || "${val}" == -* ]]; then
    die "flag ${flag} requires a value"
  fi
}

compute_sha256_rel() {
  local root="$1"
  local rel="$2"
  if command -v sha256sum >/dev/null 2>&1; then
    (cd "${root}" && sha256sum "${rel}")
  elif command -v shasum >/dev/null 2>&1; then
    (cd "${root}" && shasum -a 256 "${rel}")
  else
    die "neither sha256sum nor shasum is available"
  fi
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --prefix)
      require_arg "$1" "${2:-}"
      PREFIX="$2"
      shift 2
      ;;
    --prefix=*)
      PREFIX="${1#--prefix=}"
      [[ -n "${PREFIX}" ]] || die "flag --prefix requires a non-empty value"
      shift
      ;;
    --from-binary)
      require_arg "$1" "${2:-}"
      FROM_BINARY="$2"
      DO_INSTALL=1
      shift 2
      ;;
    --from-binary=*)
      FROM_BINARY="${1#--from-binary=}"
      [[ -n "${FROM_BINARY}" ]] || die "flag --from-binary requires a non-empty value"
      DO_INSTALL=1
      shift
      ;;
    --from-dir)
      require_arg "$1" "${2:-}"
      FROM_DIR="$2"
      DO_INSTALL=1
      shift 2
      ;;
    --from-dir=*)
      FROM_DIR="${1#--from-dir=}"
      [[ -n "${FROM_DIR}" ]] || die "flag --from-dir requires a non-empty value"
      DO_INSTALL=1
      shift
      ;;
    --upgrade)
      DO_UPGRADE=1
      DO_INSTALL=1
      shift
      ;;
    --install-hooks)
      require_arg "$1" "${2:-}"
      HOOKS_TARGET="$2"
      shift 2
      ;;
    --install-hooks=*)
      HOOKS_TARGET="${1#--install-hooks=}"
      [[ -n "${HOOKS_TARGET}" ]] || die "flag --install-hooks requires a non-empty value"
      shift
      ;;
    --install-harness|--install-harness-config)
      require_arg "$1" "${2:-}"
      HARNESS_TARGET="$2"
      shift 2
      ;;
    --install-harness=*|--install-harness-config=*)
      HARNESS_TARGET="${1#*=}"
      [[ -n "${HARNESS_TARGET}" ]] || die "flag --install-harness requires a non-empty value"
      shift
      ;;
    --uninstall)
      DO_UNINSTALL=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      die "unknown option: $1"
      ;;
  esac
done

if [[ "${DO_UNINSTALL}" -eq 1 && ( "${DO_INSTALL}" -eq 1 || -n "${HOOKS_TARGET}" || -n "${HARNESS_TARGET}" ) ]]; then
  die "--uninstall cannot be combined with install, --upgrade, --install-hooks, or --install-harness"
fi

if [[ "${DO_UNINSTALL}" -eq 0 && "${DO_INSTALL}" -eq 0 && -z "${HOOKS_TARGET}" && -z "${HARNESS_TARGET}" ]]; then
  DO_INSTALL=1
fi

BIN_DIR="${PREFIX}/bin"
SHARE_DIR="${PREFIX}/share/galdra"

do_uninstall() {
  rm -f "${BIN_DIR}/galdra"
  rm -rf "${SHARE_DIR}"
  rmdir "${BIN_DIR}" 2>/dev/null || true
  rmdir "${PREFIX}/share" 2>/dev/null || true
  printf 'Uninstalled galdra from %s (0 residual files under %s and %s)\n' \
    "${PREFIX}" "${SHARE_DIR}" "${BIN_DIR}/galdra"
}

resolve_source_binary() {
  if [[ -n "${FROM_BINARY}" ]]; then
    [[ -f "${FROM_BINARY}" ]] || die "binary not found: ${FROM_BINARY}"
    printf '%s\n' "${FROM_BINARY}"
    return 0
  fi

  if [[ -n "${FROM_DIR}" ]]; then
    if [[ -f "${FROM_DIR}/galdra" ]]; then
      printf '%s\n' "${FROM_DIR}/galdra"
      return 0
    elif [[ -f "${FROM_DIR}/bin/galdra" ]]; then
      printf '%s\n' "${FROM_DIR}/bin/galdra"
      return 0
    else
      die "no galdra binary found in ${FROM_DIR}/galdra or ${FROM_DIR}/bin/galdra"
    fi
  fi

  if [[ -f "${REPO_ROOT}/dist/galdra" ]]; then
    printf '%s\n' "${REPO_ROOT}/dist/galdra"
    return 0
  fi

  if command -v go >/dev/null 2>&1 && [[ -f "${REPO_ROOT}/cmd/galdra/main.go" ]]; then
    TMP_BUILD_BIN="$(mktemp /tmp/galdra-build-bin.XXXXXX)"
    (cd "${REPO_ROOT}" && CGO_ENABLED=0 go build -trimpath -o "${TMP_BUILD_BIN}" ./cmd/galdra)
    printf '%s\n' "${TMP_BUILD_BIN}"
    return 0
  fi

  die "no binary source available; specify --from-binary <path> or --from-dir <dir>"
}

write_harness_hooks_json() {
  local target_dir="$1"
  mkdir -p "${target_dir}"
  TMP_HARNESS="$(mktemp "${target_dir}/.hooks.json.tmp.XXXXXX")"
  cat > "${TMP_HARNESS}" <<EOF
{
  "galdra-pr-review": {
    "enabled": true,
    "PreInvocation": [
      {
        "type": "command",
        "command": "${BIN_DIR}/galdra hook pre-invocation",
        "timeout": 10
      }
    ],
    "Stop": [
      {
        "type": "command",
        "command": "${BIN_DIR}/galdra hook stop",
        "timeout": 10
      }
    ]
  }
}
EOF
  chmod 0644 "${TMP_HARNESS}"
  mv -f "${TMP_HARNESS}" "${target_dir}/hooks.json"
  TMP_HARNESS=""
}

write_manifest_sha256() {
  TMP_MANIFEST="$(mktemp "${SHARE_DIR}/.manifest.sha256.tmp.XXXXXX")"
  {
    compute_sha256_rel "${PREFIX}" "bin/galdra"
    if [[ -f "${SHARE_DIR}/hooks.json" ]]; then
      compute_sha256_rel "${PREFIX}" "share/galdra/hooks.json"
    fi
    while IFS= read -r rel_file; do
      compute_sha256_rel "${PREFIX}" "${rel_file}"
    done < <(cd "${PREFIX}" && find "share/galdra/skills" -type f | LC_ALL=C sort)
  } > "${TMP_MANIFEST}"
  chmod 0644 "${TMP_MANIFEST}"
  mv -f "${TMP_MANIFEST}" "${SHARE_DIR}/manifest.sha256"
  TMP_MANIFEST=""
}

do_install_harness() {
  local target_dir="$1"
  [[ -x "${BIN_DIR}/galdra" ]] || die "galdra binary not installed at ${BIN_DIR}/galdra; run install first"

  write_harness_hooks_json "${target_dir}"

  local target_real share_real
  target_real="$(cd "${target_dir}" && pwd -P)"
  share_real="$(mkdir -p "${SHARE_DIR}" && cd "${SHARE_DIR}" && pwd -P)"

  if [[ "${target_real}" == "${share_real}" ]]; then
    write_manifest_sha256
    if ! "${BIN_DIR}/galdra" hook doctor --hooks-file "${target_dir}/hooks.json" --manifest "${SHARE_DIR}/manifest.sha256" >/dev/null; then
      die "hook doctor verification failed for ${target_dir}/hooks.json"
    fi
  else
    if ! "${BIN_DIR}/galdra" hook doctor --hooks-file "${target_dir}/hooks.json" >/dev/null; then
      die "hook doctor verification failed for ${target_dir}/hooks.json"
    fi
  fi
  printf 'Installed and verified harness hooks.json -> %s/hooks.json\n' "${target_dir}"
}

do_install_or_upgrade() {
  local src_bin
  src_bin="$(resolve_source_binary)"

  [[ -d "${REPO_ROOT}/skills" ]] || die "skills directory not found at ${REPO_ROOT}/skills"

  mkdir -p "${BIN_DIR}" "${SHARE_DIR}"

  # 1. Atomically stage and replace binary.
  TMP_BIN="$(mktemp "${BIN_DIR}/.galdra.tmp.XXXXXX")"
  cp "${src_bin}" "${TMP_BIN}"
  chmod 0755 "${TMP_BIN}"
  mv -f "${TMP_BIN}" "${BIN_DIR}/galdra"
  TMP_BIN=""

  # 2. Atomically stage and replace decoupled skills/ bundle.
  TMP_SKILLS="$(mktemp -d "${SHARE_DIR}/.skills.tmp.XXXXXX")"
  cp -a "${REPO_ROOT}/skills/." "${TMP_SKILLS}/"
  if [[ -e "${SHARE_DIR}/skills" || -L "${SHARE_DIR}/skills" ]]; then
    local old_skills
    old_skills="$(mktemp -d "${SHARE_DIR}/.skills.old.XXXXXX")"
    mv "${SHARE_DIR}/skills" "${old_skills}/skills"
    mv "${TMP_SKILLS}" "${SHARE_DIR}/skills"
    rm -rf "${old_skills}"
  else
    mv "${TMP_SKILLS}" "${SHARE_DIR}/skills"
  fi
  TMP_SKILLS=""

  # 3. Atomically write canonical Antigravity hooks.json and deterministic manifest.sha256.
  write_harness_hooks_json "${SHARE_DIR}"
  write_manifest_sha256

  # 4. Programmatically verify installed hooks.json + manifest.sha256 (fail closed exit 2).
  if ! "${BIN_DIR}/galdra" hook doctor --hooks-file "${SHARE_DIR}/hooks.json" --manifest "${SHARE_DIR}/manifest.sha256" >/dev/null; then
    die "post-install hook doctor verification failed for ${SHARE_DIR}/hooks.json"
  fi

  local action="Installed"
  if [[ "${DO_UPGRADE}" -eq 1 ]]; then
    action="Upgraded"
  fi
  printf '%s galdra -> %s/bin/galdra (manifest: %s/share/galdra/manifest.sha256)\n' \
    "${action}" "${PREFIX}" "${PREFIX}"
}

do_install_hooks() {
  local target_repo="$1"
  local src_hook="${REPO_ROOT}/.githooks/commit-msg"

  [[ -d "${target_repo}" ]] || die "target repository directory does not exist: ${target_repo}"
  [[ -f "${src_hook}" ]] || die "source commit-msg hook not found: ${src_hook}"
  command -v git >/dev/null 2>&1 || die "git is required for --install-hooks"
  git -C "${target_repo}" rev-parse --git-dir >/dev/null 2>&1 || die "not a git repository: ${target_repo}"

  local src_tree_hook="${REPO_ROOT}/.githooks/tree-no-abbrev.sh"
  [[ -f "${src_tree_hook}" ]] || die "source tree-no-abbrev.sh hook not found: ${src_tree_hook}"

  mkdir -p "${target_repo}/.githooks"
  TMP_HOOK="$(mktemp "${target_repo}/.githooks/.commit-msg.tmp.XXXXXX")"
  cp "${src_hook}" "${TMP_HOOK}"
  chmod 0755 "${TMP_HOOK}"
  mv -f "${TMP_HOOK}" "${target_repo}/.githooks/commit-msg"
  TMP_HOOK="$(mktemp "${target_repo}/.githooks/.tree-no-abbrev.tmp.XXXXXX")"
  cp "${src_tree_hook}" "${TMP_HOOK}"
  chmod 0755 "${TMP_HOOK}"
  mv -f "${TMP_HOOK}" "${target_repo}/.githooks/tree-no-abbrev.sh"
  TMP_HOOK="$(mktemp "${target_repo}/.githooks/.post-commit.tmp.XXXXXX")"
  cat > "${TMP_HOOK}" <<'POSTCOMMIT'
#!/usr/bin/env bash
set -euo pipefail
if command -v galdra >/dev/null 2>&1; then
  galdra hook sec-surfaces --update >/dev/null 2>&1 || true
fi
POSTCOMMIT
  chmod 0755 "${TMP_HOOK}"
  mv -f "${TMP_HOOK}" "${target_repo}/.githooks/post-commit"
  TMP_HOOK=""

  git -C "${target_repo}" config --local core.hooksPath .githooks
  printf 'Installed commit-msg + tree-no-abbrev.sh + post-commit hooks into %s/.githooks and set core.hooksPath=.githooks\n' \
    "${target_repo}"
}

if [[ "${DO_UNINSTALL}" -eq 1 ]]; then
  do_uninstall
  exit 0
fi

if [[ "${DO_INSTALL}" -eq 1 ]]; then
  do_install_or_upgrade
fi

if [[ -n "${HOOKS_TARGET}" ]]; then
  do_install_hooks "${HOOKS_TARGET}"
fi

if [[ -n "${HARNESS_TARGET}" ]]; then
  do_install_harness "${HARNESS_TARGET}"
fi
