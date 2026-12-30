#!/bin/sh
set -eu

# Install shared agent skills and elemental governance tooling without
# requiring mise, Go, Homebrew, or an authenticated gh CLI.
#
# Usage:
#   sh scripts/install-skills.sh [--starter|--all] [--no-agents-md]
#                                [--ref <ref>] [--repo <owner/repo>]
#   curl -fsSL https://raw.githubusercontent.com/9renpoto/dotfiles/main/scripts/install-skills.sh | sh

MODE="starter"
INSTALL_AGENTS_MD=1
DOTFILES_REPO="9renpoto/dotfiles"
DOTFILES_REF="main"
GIT_BASE_URL="${DOTFILES_GIT_BASE_URL:-https://github.com}"
GIT_BASE_URL="${GIT_BASE_URL%/}"
SKIP_GH_SKILL="${DOTFILES_SKIP_GH_SKILL:-0}"
ELEMENTAL_REPO="frankchu91/elemental-agent-skills"
TMP_DIR=""

usage() {
  cat <<'EOF'
Usage: install-skills.sh [options]

Options:
  --starter          Install elemental skills, sync-agents-md, elemental.py,
                     and user AGENTS.md (default).
  --all              Install every entry declared in Skillsfile plus local
                     shared assets.
  --no-agents-md     Do not overwrite ~/.codex/AGENTS.md.
  --ref <ref>        Git ref to fetch when run outside a checkout (default: main).
  --repo <owner/repo>
                     Source dotfiles repository (default: 9renpoto/dotfiles).
  -h, --help         Show this help message.

Environment overrides:
  DOTFILES_SOURCE_DIR    Local checkout containing Skillsfile and home/.agents/.
  DOTFILES_GIT_BASE_URL  Git base URL (default: https://github.com).
  DOTFILES_SKIP_GH_SKILL Set to 1 to skip gh skill and use sparse Git fallback.
EOF
}

cleanup() {
  if [ -n "$TMP_DIR" ] && [ -d "$TMP_DIR" ]; then
    rm -rf "$TMP_DIR"
  fi
}

trap cleanup EXIT
trap 'cleanup; exit 129' HUP
trap 'cleanup; exit 130' INT
trap 'cleanup; exit 143' TERM

ensure_tmp_dir() {
  if [ -z "$TMP_DIR" ]; then
    TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/dotfiles-skills.XXXXXX")"
  fi
}

is_safe_rel_path() {
  value="$1"
  [ -n "$value" ] || return 1
  case "$value" in
    /*|*/../*|../*|*/..|..|.) return 1 ;;
  esac
  return 0
}

is_valid_repo() {
  value="$1"
  case "$value" in
    */*/*|/*|*/|""|*..*) return 1 ;;
    */*) return 0 ;;
    *) return 1 ;;
  esac
}

sanitize_key() {
  printf '%s' "$1" | tr -c 'A-Za-z0-9._-' '_'
}

has_local_source() {
  dir="$1"
  [ -f "$dir/Skillsfile" ] && [ -f "$dir/home/.agents/AGENTS.md" ] && \
    [ -f "$dir/home/.agents/scripts/elemental.py" ] && \
    [ -f "$dir/home/.agents/skills/sync-agents-md/SKILL.md" ]
}

fetch_dotfiles_source() {
  ensure_tmp_dir
  dest="$TMP_DIR/dotfiles"
  url="${GIT_BASE_URL}/${DOTFILES_REPO}.git"

  if git clone --quiet --depth 1 --filter=blob:none --sparse --branch "$DOTFILES_REF" "$url" "$dest" >/dev/null 2>&1; then
    # Cone mode includes root-level files (including Skillsfile) automatically.
    git -C "$dest" sparse-checkout set home/.agents >/dev/null 2>&1 || return 1
  else
    rm -rf "$dest"
    mkdir -p "$dest"
    git -C "$dest" init --quiet
    git -C "$dest" remote add origin "$url"
    if ! git -C "$dest" fetch --quiet --depth 1 origin "$DOTFILES_REF" >/dev/null 2>&1; then
      git -C "$dest" fetch --quiet origin "$DOTFILES_REF" >/dev/null 2>&1 || return 1
    fi
    git -C "$dest" sparse-checkout init --cone >/dev/null 2>&1 || return 1
    git -C "$dest" sparse-checkout set home/.agents >/dev/null 2>&1 || return 1
    git -C "$dest" checkout --quiet FETCH_HEAD >/dev/null 2>&1 || return 1
  fi

  has_local_source "$dest" || return 1
  SRC_ROOT="$dest"
}

resolve_source_root() {
  if [ -n "${DOTFILES_SOURCE_DIR:-}" ]; then
    if ! has_local_source "$DOTFILES_SOURCE_DIR"; then
      echo "DOTFILES_SOURCE_DIR is missing Skillsfile or home/.agents assets: $DOTFILES_SOURCE_DIR" >&2
      exit 1
    fi
    SRC_ROOT="$DOTFILES_SOURCE_DIR"
    return 0
  fi

  if [ -f "$0" ]; then
    script_dir="$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)"
    candidate="$(CDPATH='' cd -- "$script_dir/.." && pwd)"
    if has_local_source "$candidate"; then
      SRC_ROOT="$candidate"
      return 0
    fi
  fi

  if ! command -v git >/dev/null 2>&1; then
    echo "git is required to fetch $DOTFILES_REPO." >&2
    exit 1
  fi
  if ! fetch_dotfiles_source; then
    echo "Failed to fetch Skillsfile and home/.agents from $DOTFILES_REPO ($DOTFILES_REF)." >&2
    exit 1
  fi
}

ensure_sparse_repo() {
  repo="$1"
  ref="$2"
  ensure_tmp_dir
  key="$(sanitize_key "${repo}__${ref}")"
  clone_dir="$TMP_DIR/repos/$key"
  if [ -d "$clone_dir/.git" ]; then
    printf '%s\n' "$clone_dir"
    return 0
  fi

  mkdir -p "$TMP_DIR/repos"
  url="${GIT_BASE_URL}/${repo}.git"
  if [ -n "$ref" ]; then
    if ! git clone --quiet --depth 1 --filter=blob:none --sparse --branch "$ref" "$url" "$clone_dir" >/dev/null 2>&1; then
      rm -rf "$clone_dir"
      mkdir -p "$clone_dir"
      git -C "$clone_dir" init --quiet
      git -C "$clone_dir" remote add origin "$url"
      if ! git -C "$clone_dir" fetch --quiet --depth 1 origin "$ref" >/dev/null 2>&1; then
        git -C "$clone_dir" fetch --quiet origin "$ref" >/dev/null 2>&1 || return 1
      fi
      git -C "$clone_dir" sparse-checkout init --cone >/dev/null 2>&1 || return 1
      git -C "$clone_dir" checkout --quiet FETCH_HEAD >/dev/null 2>&1 || return 1
    fi
  else
    if ! git clone --quiet --depth 1 --filter=blob:none --sparse "$url" "$clone_dir" >/dev/null 2>&1; then
      rm -rf "$clone_dir"
      git clone --quiet --depth 1 --sparse "$url" "$clone_dir" >/dev/null 2>&1 || return 1
    fi
  fi

  git -C "$clone_dir" sparse-checkout init --cone >/dev/null 2>&1 || return 1
  printf '%s\n' "$clone_dir"
}

install_skill_via_git() {
  repo="$1"
  skill_path="$2"
  skill_ref="$3"
  skill_name="$4"

  # Initialize TMP_DIR in the parent shell so subshell cache clones share it
  # and the EXIT trap removes it.
  ensure_tmp_dir
  clone_dir="$(ensure_sparse_repo "$repo" "$skill_ref")" || {
    echo "Failed to clone $repo (ref: ${skill_ref:-HEAD})." >&2
    exit 1
  }
  git -C "$clone_dir" sparse-checkout add "skills/$skill_path" >/dev/null 2>&1 || {
    echo "Failed to sparse-checkout skills/$skill_path from $repo." >&2
    exit 1
  }
  src_dir="$clone_dir/skills/$skill_path"
  if [ ! -f "$src_dir/SKILL.md" ]; then
    echo "Missing SKILL.md at $repo:skills/$skill_path." >&2
    exit 1
  fi
  dest_dir="$SKILLS_DIR/$skill_name"
  rm -rf "$dest_dir"
  cp -R "$src_dir" "$dest_dir"
}

copy_executable() {
  src="$1"
  dest="$2"
  mkdir -p "$(dirname -- "$dest")"
  cp "$src" "$dest"
  chmod 0755 "$dest"
}

while [ $# -gt 0 ]; do
  case "$1" in
    --starter)
      MODE="starter"
      shift
      ;;
    --all)
      MODE="all"
      shift
      ;;
    --no-agents-md)
      INSTALL_AGENTS_MD=0
      shift
      ;;
    --ref)
      [ $# -ge 2 ] || { echo "--ref requires a value" >&2; exit 1; }
      DOTFILES_REF="$2"
      shift 2
      ;;
    --repo)
      [ $# -ge 2 ] || { echo "--repo requires a value" >&2; exit 1; }
      DOTFILES_REPO="$2"
      shift 2
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      usage >&2
      exit 1
      ;;
  esac
done

if ! is_valid_repo "$DOTFILES_REPO"; then
  echo "Invalid repository identifier: $DOTFILES_REPO" >&2
  exit 1
fi

if [ -z "${HOME:-}" ]; then
  echo "HOME must be set." >&2
  exit 1
fi

resolve_source_root

SKILLS_DIR="$HOME/.agents/skills"
mkdir -p "$SKILLS_DIR"

USE_GH_SKILL=0
if [ "$SKIP_GH_SKILL" != "1" ] && command -v gh >/dev/null 2>&1 && \
   gh skill list --help >/dev/null 2>&1 && gh auth status >/dev/null 2>&1; then
  USE_GH_SKILL=1
fi

ELEMENTAL_SKILLS=""
INSTALLED_COUNT=0

while IFS= read -r raw_line || [ -n "$raw_line" ]; do
  # Strip inline CR on CRLF checkouts and leading/trailing whitespace via word splitting.
  line="$(printf '%s' "$raw_line" | tr -d '\r')"
  # shellcheck disable=SC2086
  set -- $line
  [ $# -gt 0 ] || continue
  case "$1" in
    \#*) continue ;;
  esac
  if [ $# -lt 2 ]; then
    echo "Invalid Skillsfile entry: $raw_line" >&2
    exit 1
  fi

  repo="$1"
  skill_spec="$2"

  if ! is_valid_repo "$repo"; then
    echo "Invalid repository in Skillsfile: $repo" >&2
    exit 1
  fi

  if [ "$MODE" = "starter" ] && [ "$repo" != "$ELEMENTAL_REPO" ]; then
    continue
  fi

  skill_path="${skill_spec%%@*}"
  case "$skill_spec" in
    *@*) skill_ref="${skill_spec#*@}" ;;
    *) skill_ref="" ;;
  esac

  if ! is_safe_rel_path "$skill_path"; then
    echo "Invalid skill path in Skillsfile: $skill_spec" >&2
    exit 1
  fi
  skill_name="${skill_path##*/}"
  if ! is_safe_rel_path "$skill_name"; then
    echo "Invalid skill name in Skillsfile: $skill_spec" >&2
    exit 1
  fi

  installed=0
  if [ "$USE_GH_SKILL" = "1" ]; then
    if gh skill install "$repo" "$skill_spec" --agent codex --scope user --force >/dev/null 2>&1; then
      installed=1
    else
      echo "gh skill install failed for $repo $skill_spec; falling back to sparse git clone." >&2
    fi
  fi

  if [ "$installed" = "0" ]; then
    if ! command -v git >/dev/null 2>&1; then
      echo "git is required to install $repo $skill_spec." >&2
      exit 1
    fi
    install_skill_via_git "$repo" "$skill_path" "$skill_ref" "$skill_name"
  fi

  INSTALLED_COUNT=$((INSTALLED_COUNT + 1))
  echo "Installed skill: $skill_name ($repo)"

  if [ "$repo" = "$ELEMENTAL_REPO" ]; then
    ELEMENTAL_SKILLS="${ELEMENTAL_SKILLS}${ELEMENTAL_SKILLS:+ }${skill_name}"
  fi
done < "$SRC_ROOT/Skillsfile"

# Deploy local shared sync skill and elemental checker script.
mkdir -p "$SKILLS_DIR/sync-agents-md"
cp "$SRC_ROOT/home/.agents/skills/sync-agents-md/SKILL.md" "$SKILLS_DIR/sync-agents-md/SKILL.md"
echo "Installed skill: sync-agents-md (local)"

ELEMENTAL_SRC="$SRC_ROOT/home/.agents/scripts/elemental.py"
copy_executable "$ELEMENTAL_SRC" "$HOME/.agents/scripts/elemental.py"
for skill_name in $ELEMENTAL_SKILLS; do
  copy_executable "$ELEMENTAL_SRC" "$SKILLS_DIR/$skill_name/scripts/elemental.py"
done
echo "Installed checker: ~/.agents/scripts/elemental.py"

if [ "$INSTALL_AGENTS_MD" = "1" ]; then
  mkdir -p "$HOME/.codex"
  cp "$SRC_ROOT/home/.agents/AGENTS.md" "$HOME/.codex/AGENTS.md"
  echo "Installed instructions: ~/.codex/AGENTS.md"
fi

echo "Done ($MODE mode, $INSTALLED_COUNT external skills installed)."
