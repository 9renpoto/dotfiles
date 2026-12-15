#!/bin/sh
set -eu

# Format the Antigravity CLI terminal window title from JSON session metadata
# piped to stdin as "<project>: <conversation_title>", deriving the project
# basename from workspace.project_dir -> workspace.current_dir -> cwd, and
# falling back cleanly when either value is absent or jq is unavailable.

resolve_jq() {
  if [ -n "${JQ_BIN:-}" ]; then
    if [ -x "$JQ_BIN" ]; then
      printf '%s\n' "$JQ_BIN"
      return 0
    fi
    return 1
  fi
  if command -v jq >/dev/null 2>&1; then
    command -v jq
    return 0
  fi
  for candidate in "/opt/homebrew/bin/jq" "/usr/local/bin/jq"; do
    if [ -x "$candidate" ]; then
      printf '%s\n' "$candidate"
      return 0
    fi
  done
  return 1
}

if ! jq_bin=$(resolve_jq); then
  printf 'Antigravity\n'
  exit 0
fi

if ! title=$("$jq_bin" -er '
  def clean:
    if type == "string" then
      gsub("[[:cntrl:]]+"; " ") | gsub("[[:space:]]+"; " ") | sub("^ +"; "") | sub(" +$"; "")
    else
      ""
    end;
  def dir_name:
    clean
    | if . == "" then ""
      elif test("^[/\\\\]+$") then "/"
      else sub("[/\\\\]+$"; "") | split("/") | last | split("\\") | last
      end;
  {
    project: (
      [
        (if (.workspace | type) == "object" then .workspace.project_dir else null end | dir_name),
        (if (.workspace | type) == "object" then .workspace.current_dir else null end | dir_name),
        ((.cwd // null) | dir_name)
      ]
      | map(select(. != ""))
      | first // ""
    ),
    title: ((.conversation_title // null) | clean)
  }
  | if .project != "" and .title != "" then
      if .project == .title then .project else .project + ": " + .title end
    elif .title != "" then .title
    elif .project != "" then .project
    else "Antigravity"
    end
' 2>/dev/null) || [ -z "$title" ]; then
  title="Antigravity"
fi

printf '%s\n' "$title"
