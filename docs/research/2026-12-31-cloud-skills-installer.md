# Research: Standalone cloud skills installer vs. start skill

- **Date:** 2026-12-31
- **Verdict:** adapt
- **Ask from:** Repository owner evaluating skill installation for cloud development environments (e.g., Codex Cloud) and a potential start skill

## Claim

Adding a standalone POSIX `sh` installer (`scripts/install-skills.sh`) that
reads `Skillsfile` and deploys starter skills, `elemental.py`,
`sync-agents-md`, and `~/.codex/AGENTS.md` enables cloud setup without
requiring `mise`, Go, Homebrew, or authenticated `gh`, while rejecting a
separate start-skill wrapper, consistent with P1–P6 and without regressing
G1–G4.

## Principles check

- **P1 (Long-term design over backward compatibility):** Rejecting a separate
  start-skill wrapper avoids adding an extra skill whose sole purpose is
  bootstrapping skills.
- **P2 (Single source of truth per concern):** `scripts/install-skills.sh`
  parses the existing `Skillsfile` and deploys assets from `home/.agents/`
  rather than maintaining a second skill list.
- **P3 (Preserve user-owned local state):** The script touches only targeted
  entries under `~/.agents/skills/`, `~/.agents/scripts/elemental.py`, and
  `~/.codex/AGENTS.md` (opt-out via `--no-agents-md`), leaving non-owned skills
  and shell/Git configs untouched.
- **P4 (Native tool primitives over custom scripts):** When `gh skill` is
  available and authenticated, the script delegates external installation to
  `gh skill install`; sparse Git checkout runs only when `gh skill` is absent,
  unauthenticated, or fails.
- **P5 (Explicit ownership boundaries):** Remote piped execution stages files
  in a temporary directory removed on exit and replaces only declared skill
  destinations.
- **P6 (Minimal runtime dependencies):** Using POSIX `sh`, `git`, and optional
  `curl` avoids requiring `mise`, Go, Homebrew, or Node in cloud setup
  containers; `elemental.py` remains standard-library-only Python.

## Goals check

- Serves **G2** and **G3** by adding offline Go integration tests
  (`TestInstallSkillsUnix`) and `sh -n` / `shellcheck -s sh` checks.
- Preserves **G1** (workstation deployment unchanged) and **G4** (governance
  loop passes `--strict` with this research note).
- Baseline before change: `go test ./...` passed 6/6 packages on `main`
  (`0a845a3`); `initialize.sh` required `mise` and Go (2026-12-31).

## Cheapest falsifying check

1. Inspect upstream repository sizes and `skills/` directory layouts for all
   four `Skillsfile` repositories via the GitHub API.
2. Verify whether a full shallow clone is too heavy for cloud setup and whether
   all entries live under `skills/<entry>`.
3. Check whether Codex Cloud permits network access after setup (determining
   whether a runtime start skill could install skills).

Thresholds set in advance:
- **Adopt** a start skill + full clone if upstream repos are small and runtime
  skill fetching works in cloud sandboxes.
- **Adapt** to a standalone installer script with `--starter` default and
  sparse Git fallback if upstream repos are large or cloud sandboxes cut off
  network after setup.
- **Reject** if `Skillsfile` entries cannot be resolved deterministically
  without `gh skill`.

## Evidence

- Observation 1: Repository sizes measured on 2026-12-31 via GitHub API:
  - `frankchu91/elemental-agent-skills`: 353 KB (`skills/<name>`)
  - `mattpocock/skills`: 2,767 KB (`skills/<category>/<name>`)
  - `github/gh-stack`: 6,704 KB (`skills/<name>`)
  - `github/awesome-copilot`: 149,870 KB (`skills/<name>`)
- Observation 2: All 9 `Skillsfile` entries live under `skills/<entry>`, so
  `git clone --depth 1 --filter=blob:none --sparse` plus
  `sparse-checkout add "skills/<entry>"` fetches only the requested skill
  directory instead of ~150 MB.
- Observation 3: Codex Cloud runs setup scripts with network access and cuts off
  network during agent execution, making a runtime installer skill unable to
  fetch external skills (chicken-and-egg).
- Observation 4: `TestInstallSkillsUnix` verified `--starter` (default,
  idempotent, preserves non-owned skills), `--all`, `--no-agents-md`, piped
  remote bootstrap via sparse cone-mode checkout, and unknown option rejection
  completely offline. `sh -n` and `shellcheck -s sh` exited 0 with no warnings.

## Verdict and next step

**Adapt** — adopt `scripts/install-skills.sh` with `--starter` default
(elemental 3 skills + `sync-agents-md` + `elemental.py` + `~/.codex/AGENTS.md`)
and `--all` opt-in, using `gh skill install` when authenticated and sparse Git
fallback otherwise. Reject creating a separate start skill. Document the
one-line cloud setup command in `README.md` and keep `sh -n` coverage in CI.

<details>
<summary>日本語</summary>

**調査: クラウド環境向け単体スキル展開スクリプト vs スタートスキル**

- **日付:** 2026-12-31
- **判定:** adapt
- **依頼元:** クラウド開発環境（Codex Cloud 等）向けスキル導入とスタートスキル要否を検討するリポジトリオーナー

**仮説**

`Skillsfile` を読み込み、初期スキルセット・`elemental.py`・`sync-agents-md`・`~/.codex/AGENTS.md` を展開する POSIX `sh` 単体スクリプト（`scripts/install-skills.sh`）を追加することで、P1–P6 に沿いつつ G1–G4 を損なわずに `mise`・Go・Homebrew・認証済み `gh` なしでクラウドセットアップを実現できる。一方、別途スタートスキルのラッパーを作る案は採用しない。

**原則チェック**

- **P1（後方互換性より長期設計）:** スキル導入だけを目的とする別ラッパースキルを追加しない。
- **P2（単一の管理元）:** `scripts/install-skills.sh` は別リストを持たず、既存の `Skillsfile` と `home/.agents/` を直接参照する。
- **P3（ローカル状態の保護）:** `~/.agents/skills/` の対象エントリ、`~/.agents/scripts/elemental.py`、`~/.codex/AGENTS.md`（`--no-agents-md` で無効化可）のみを対象とし、非管理スキルやシェル・Git 設定には触れない。
- **P4（ネイティブ機能の優先）:** `gh skill` が利用可能かつ認証済みであれば `gh skill install` を優先し、利用不可・未認証・失敗時のみ sparse Git チェックアウトへフォールバックする。
- **P5（明示的な所有境界）:** リモートパイプ実行時は終了時に削除される一時ディレクトリへ取得し、宣言されたスキル配置先のみを置き換える。
- **P6（最小ランタイム依存）:** POSIX `sh`・`git`・任意の `curl` のみで動作し、クラウドコンテナに `mise`・Go・Homebrew・Node を要求しない。`elemental.py` も標準ライブラリのみに留める。

**目標チェック**

- オフライン Go 統合テスト（`TestInstallSkillsUnix`）と `sh -n` / `shellcheck -s sh` 検証を追加し、**G2** と **G3** に貢献する。
- **G1**（ワークステーション展開の不変）および **G4**（本調査メモ込みで `--strict` 合格）を維持する。
- 変更前ベースライン: `main`（`0a845a3`）で `go test ./...` が 6/6 パッケージ合格、`initialize.sh` は `mise` と Go を要求（2026-12-31）。

**最も安い反証検証**

1. `Skillsfile` の 4 リポジトリのサイズと `skills/` 配下の配置構造を GitHub API で確認する。
2. 単純な shallow clone がクラウドセットアップに重すぎないか、全エントリが `skills/<entry>` に揃っているかを検証する。
3. Codex Cloud でセットアップ後にネットワークが遮断される前提で、ランタイムのスタートスキルが成立するかを確認する。

事前閾値: 上流が小さく実行時取得も可能ならスタートスキル含め **adopt**、上流が大規模またはセットアップ後に通信遮断されるなら `--starter` 既定＋sparse Git フォールバックの単体スクリプトへ **adapt**、`gh skill` なしで `Skillsfile` を決定論的に解決できなければ **reject**。

**証拠**

- 観測 1: 2026-12-31 に GitHub API で実測したリポジトリサイズ:
  - `frankchu91/elemental-agent-skills`: 353 KB（`skills/<name>`）
  - `mattpocock/skills`: 2,767 KB（`skills/<category>/<name>`）
  - `github/gh-stack`: 6,704 KB（`skills/<name>`）
  - `github/awesome-copilot`: 149,870 KB（`skills/<name>`）
- 観測 2: `Skillsfile` の全 9 エントリが `skills/<entry>` 配下にあり、`git clone --depth 1 --filter=blob:none --sparse`＋`sparse-checkout add "skills/<entry>"` で約 150 MB を避けて対象ディレクトリのみ取得できる。
- 観測 3: Codex Cloud はセットアップスクリプト実行後にネットワークが遮断されるため、エージェント起動後のスタートスキルから外部スキルを取得することはできない（鶏と卵問題）。
- 観測 4: `TestInstallSkillsUnix` で `--starter`（既定・冪等・非管理スキル保護）・`--all`・`--no-agents-md`・cone モード sparse checkout によるパイプ実行・不正オプション拒否を完全オフラインで検証した。`sh -n` および `shellcheck -s sh` は警告 0 件で終了コード 0。

**判定と次のステップ**

**Adapt** — `--starter` 既定（elemental 3 スキル＋`sync-agents-md`＋`elemental.py`＋`~/.codex/AGENTS.md`）および `--all` 指定可能な `scripts/install-skills.sh` を採用し、認証済みなら `gh skill install`、それ以外は sparse Git フォールバックを使う。独立したスタートスキルの追加は見送る。`README.md` に 1 行セットアップ手順を追記し、CI の `sh -n` チェック対象に加える。

</details>
