---
status: accepted
---

# Format Antigravity CLI terminal window titles from conversation metadata

Deploy terminal title helper scripts across platforms via `mise.toml`:

- `home/.gemini/antigravity-cli/title.sh` (POSIX `sh` + `jq`) to
  `~/.gemini/antigravity-cli/title.sh` on `macos` and `linux` (`[dotfiles.antigravity-title]`).
- `home/.gemini/antigravity-cli/title.ps1` (PowerShell) to
  `~/.gemini/antigravity-cli/title.ps1` on `windows` (`[dotfiles.antigravity-title-windows]`).

When Antigravity CLI triggers the command on agent state changes and pipes the
session JSON payload to `stdin`, each helper emits a single plain-text line
combining the project name and active conversation title:

1. Derive the project basename from `workspace.project_dir`, falling back to
   `workspace.current_dir`, then `cwd`.
2. Normalize `conversation_title` to a single trimmed line (control characters
   and repeated whitespace collapsed to single spaces).
3. Emit `<project>: <conversation_title>` when both are non-empty (or just
   `<project>` when they match), `<conversation_title>` or `<project>` when only
   one is present, and `"Antigravity"` when all inputs are missing, JSON is
   empty or malformed, or `jq` is unavailable on Unix.

Manage only the `"title"` block of `~/.gemini/antigravity-cli/settings.json`
using `mise`'s native `merge = "missing"` edit entry with
`home/.gemini/antigravity-cli/settings.title.json.tera` (`template = "tera"`,
`format = "json"`, requiring `mise` `2026.11.9` or newer). Because
Antigravity CLI mutates `settings.json` at runtime for local preferences,
approvals, and `/title on|off` (`title.enabled`), `merge = "missing"` seeds the
OS-appropriate `"title"` command when absent while preserving all other keys and
any local `/title off` or custom `"title"` overrides.

On Rex, users still turn off **Settings > Terminal > Titles > Prefer Generated
Titles** manually so Rex displays the terminal-reported title. Go tests under
`scripts/tests/` verify both scripts, OS-specific deployment, repeat-apply
idempotency, and non-destructive `settings.json` merging.

<details>
<summary>日本語</summary>

# Antigravity CLI の会話メタデータからターミナルウィンドウタイトルを整形する

クロスプラットフォームでターミナルタイトル補助スクリプトを `mise.toml` 経由で
配置します。

- `macos` / `linux`: `home/.gemini/antigravity-cli/title.sh`（POSIX `sh` + `jq`）を
  `~/.gemini/antigravity-cli/title.sh` へ配置（`[dotfiles.antigravity-title]`）。
- `windows`: `home/.gemini/antigravity-cli/title.ps1`（PowerShell）を
  `~/.gemini/antigravity-cli/title.ps1` へ配置（`[dotfiles.antigravity-title-windows]`）。

エージェント状態の変化時に Antigravity CLI がセッション JSON を `stdin` へ
渡してコマンドを起動すると、各スクリプトはプロジェクト名と会話タイトルを
組み合わせた単一行のプレーンテキストを出力します。

1. `workspace.project_dir` からプロジェクトのベースネームを取得し、未設定時は
   `workspace.current_dir`、さらに未設定時は `cwd` にフォールバックします。
2. `conversation_title` の制御文字と連続する空白を単一スペースに正規化・
   トリムして単一行にします。
3. 両方が空でない場合は `<project>: <conversation_title>`（同名の場合は
   `<project>` のみ）、片方のみ存在する場合は存在する方、いずれも取得
   できない場合・JSON が空または不正な場合・Unix で `jq` が利用できない場合は
   `"Antigravity"` を出力します。

`~/.gemini/antigravity-cli/settings.json` は `"title"` ブロックのみを
`mise` 標準の `merge = "missing"` と
`home/.gemini/antigravity-cli/settings.title.json.tera`（`template = "tera"`、
`format = "json"`、要 `mise` `2026.11.9` 以降）で管理します。
Antigravity CLI は実行時にローカル設定や承認状態、`/title on|off`
（`title.enabled`）を書き換えるため、`merge = "missing"` によって未設定時のみ
OS に応じた `"title"` コマンドを補完し、他のキーやローカルの `/title off`・
カスタム設定は保持します。

Rex 側ではターミナルが送るタイトルを表示するため、引き続き手動で
**Settings > Terminal > Titles > Prefer Generated Titles** をオフにします。
`scripts/tests/` 配下の Go テストで各スクリプトの動作、OS 別の展開結果、
再適用の冪等性、および `settings.json` の非破壊マージを検証します。

</details>
