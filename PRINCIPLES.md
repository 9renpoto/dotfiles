# Design Principles

The durable decision rules for this repository, in priority order. When two
principles conflict, the earlier one wins. Agents: load this file before
proposing options on any tradeoff. Humans approve changes to this file.

## P1 — Long-term design over backward compatibility

**Rule:** When preserving compatibility with retired tools or legacy configs conflicts with the desired long-term design, we choose the long-term design and remove the legacy path cleanly.
**Because:** Compatibility shims and retired configs multiply cross-platform maintenance cost and obscure the actual workstation setup.
**Example:** Retire Grafana Alloy, tmux, Ghostty, and Alacritty completely rather than maintaining dual configurations behind flags.

## P2 — Single source of truth per concern

**Rule:** When a package list, config file, or instruction could be duplicated across manifests or agent-specific locations, we choose one canonical source and deploy or copy from it.
**Because:** Duplicated declarations across `Brewfile`, `winget-packages.json`, `mise.toml`, or agent directories drift silently across operating systems and tools.
**Example:** Keep Homebrew packages only in `Brewfile`, Windows packages only in `winget-packages.json`, and user-wide instructions only in `home/.agents/AGENTS.md`.

## P3 — Preserve user-owned local state over forced overwrites

**Rule:** When automated deployment conflicts with machine-local secrets, custom user profiles, or non-owned skills, we choose to preserve the user's local state rather than overwriting or deleting it.
**Because:** Forced overwrites destroy credentials, custom PowerShell profiles, local CLI settings, or manually installed skills and make `mise run apply` unsafe to run routinely.
**Example:** Use `merge = "missing"` for Antigravity `settings.json`, keep `mise.local.toml` untracked, and remove only skills recorded as owned by `Skillsfile` synchronization.

## P4 — Native tool primitives over custom scripts

**Rule:** When a setup task can be expressed with `mise`, Homebrew, `winget`, or `gh skill` versus custom shell glue, we choose the native primitive, and use Go only for testable automation that native primitives cannot express.
**Because:** Native primitives and Go unit tests work reliably across macOS, Linux/WSL, and Windows, whereas custom shell glue breaks across platforms and is harder to test.
**Example:** Use `mise` `[dotfiles]` OS variants and `merge = "missing"` instead of copy/jq glue, and keep `sync-skills` and LaunchAgent management in Go under `internal/`.

## P5 — Explicit ownership boundaries over implicit convenience

**Rule:** When an automation or agent action could mutate external or user-home state automatically versus stopping at a clear ownership boundary, we choose the explicit boundary and require human approval.
**Because:** Silent side effects on real home directories, remote branches, or shared governance files are costly to reverse.
**Example:** Run `mise run check` inside an isolated temporary `HOME`, and require explicit human sign-off before changing `PRINCIPLES.md` or project-level `GOALS.md`.

## P6 — Minimal runtime dependencies for long-lived helpers

**Rule:** When a background daemon or frequently invoked hook could depend on heavy runtimes (`go run`, `mise`, Node) versus POSIX `sh`, PowerShell, or standard-library-only scripts, we choose the minimal runtime dependency.
**Because:** Background LaunchAgents and CLI hooks execute outside interactive shells where heavy toolchains add latency or fail on minimal `PATH`.
**Example:** Keep `keepawake.sh` and `title.sh` as minimal POSIX `sh` scripts and keep `elemental.py` as a single standard-library-only Python file.

## Changelog

- 2026-12-30 — Initial set of P1–P6 agreed with the repository owner, distilled from existing repository guidance and ADRs 0001–0004.

<details>
<summary>日本語</summary>

**設計原則**

このリポジトリの恒久的な判断規則を優先度順に示します。2 つの原則が衝突した場合は、先にある原則を優先します。エージェントはトレードオフの選択肢を提案する前にこのファイルを読み込みます。このファイルの変更には人間の承認が必要です。

- **P1 — 後方互換性より長期設計を優先する**
  - **規則:** 廃止ツールや旧設定との互換性維持が望ましい長期設計と衝突する場合は、長期設計を選び、旧経路をきれいに削除します。
  - **理由:** 互換シムや廃止設定を残すとクロスプラットフォームの保守負荷が増え、実際のワークステーション構成が分かりにくくなります。
  - **例:** Grafana Alloy・tmux・Ghostty・Alacritty をフラグで二重管理せず、完全に撤去します。

- **P2 — 関心事ごとに単一の管理元を保つ**
  - **規則:** パッケージ一覧・設定ファイル・指示書が複数のマニフェストやエージェント固有パスへ重複しうる場合は、単一の正規ソースを選び、そこから展開またはコピーします。
  - **理由:** `Brewfile`・`winget-packages.json`・`mise.toml` やエージェント設定間で宣言を重複させると、OS やツール間で静かに乖離します。
  - **例:** Homebrew パッケージは `Brewfile` のみ、Windows パッケージは `winget-packages.json` のみ、ユーザー共通指示は `home/.agents/AGENTS.md` のみに置きます。

- **P3 — 強制上書きよりユーザー所有のローカル状態保護を優先する**
  - **規則:** 自動展開が端末固有のシークレット・カスタムユーザープロファイル・非管理スキルと衝突する場合は、上書きや削除ではなくローカル状態の保護を選びます。
  - **理由:** 強制上書きは認証情報・カスタム PowerShell プロファイル・ローカル CLI 設定・手動導入スキルを破壊し、`mise run apply` を日常的に安全に実行できなくなります。
  - **例:** Antigravity `settings.json` では `merge = "missing"` を使い、`mise.local.toml` を追跡対象外にし、`Skillsfile` 同期で所有記録のあるスキルのみ削除対象とします。

- **P4 — 独自スクリプトよりネイティブツールのプリミティブを優先する**
  - **規則:** セットアップ処理を `mise`・Homebrew・`winget`・`gh skill` で表現できる場合は、独自シェルではなくネイティブ機能を選び、表現できないテスト可能な自動化にのみ Go を使います。
  - **理由:** ネイティブ機能と Go ユニットテストは macOS・Linux/WSL・Windows で安定して動作する一方、独自シェル処理は OS 差で壊れやすくテスト困難です。
  - **例:** コピーや `jq` の接着スクリプトではなく `mise` の `[dotfiles]` OS variant と `merge = "missing"` を使い、`sync-skills` と LaunchAgent 管理は `internal/` 配下の Go に置きます。

- **P5 — 暗黙の利便性より明示的な所有境界を優先する**
  - **規則:** 自動化やエージェント操作が外部環境や実ホームディレクトリを暗黙に変更しうる場合は、明示的な境界で停止し人間の承認を求めます。
  - **理由:** 実ホームディレクトリ・リモートブランチ・共通ガバナンスファイルへの意図しない副作用は取り消すコストが高いからです。
  - **例:** `mise run check` は隔離された一時 `HOME` 内で実行し、`PRINCIPLES.md` やプロジェクトレベルの `GOALS.md` の変更には人間の明示的な承認を必須とします。

- **P6 — 常駐ヘルパーは最小のランタイム依存に留める**
  - **規則:** バックグラウンドデーモンや高頻度フックが重いランタイム（`go run`・`mise`・Node）に依存しうる場合は、POSIX `sh`・PowerShell・標準ライブラリのみのスクリプトを選びます。
  - **理由:** LaunchAgent や CLI フックは対話シェル外で起動され、重いツールチェーンは遅延を招いたり最小限の `PATH` で失敗したりします。
  - **例:** `keepawake.sh` と `title.sh` は最小限の POSIX `sh` とし、`elemental.py` は標準ライブラリのみの単一 Python ファイルに保ちます。

**変更履歴**

- 2026-12-30 — 既存の規約および ADR 0001–0004 をもとに、リポジトリオーナー承認のもと初期原則 P1–P6 を作成。

</details>
