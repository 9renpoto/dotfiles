# Project Goals

How success is measured, overall and per subsystem. Every goal has a metric,
a baseline, a target, and a guardrail. Ordering = priority when goals conflict.

## Project goals

### G1 — Safe, idempotent dotfile deployment

- **Metric:** Passing isolated deployment and preservation test groups (`TestDeployment`, `TestLocalValuesSurviveApply`, `TestAntigravitySettingsMergePreservesLocalOverrides`, `TestPlatformSources`)
- **Baseline:** 4/4 test groups passing (0 failures), measured 2026-12-30
- **Target:** 4/4 passing (Standard — maintain on every change)
- **Guardrail:** Repeat `mise dot apply` produces 0 unintended diffs and preserves `mise.local.toml` and local Antigravity `settings.json` overrides
- **Method:** `go test -v ./scripts/tests -run '^TestDeployment$|^TestLocalValuesSurviveApply$|^TestAntigravitySettingsMergePreservesLocalOverrides$|^TestPlatformSources$'`

### G2 — Passing cross-platform Go automation suite

- **Metric:** Passing Go test packages across `cmd/dotfiles`, `internal/*`, and `scripts/tests`
- **Baseline:** 6/6 packages passing in 51s (67.6% statement coverage reported as context, no threshold enforced), measured 2026-12-30
- **Target:** 6/6 packages passing (Standard — maintain on every PR)
- **Guardrail:** Full `mise run check` completes in <= 120s locally and no unit test is skipped to mask failures
- **Method:** `mise run check`

### G3 — Zero static lint, shell syntax, or secret-scan errors

- **Metric:** Failing checks from `typos`, `hk` checks (`rex-config`, `zizmor`, `biome`, `gitleaks`), and shell syntax checks (`sh -n` / `bash -n`)
- **Baseline:** 0 errors on tracked files (`typos` passed, `rex-config` / `zizmor` / `biome` / `gitleaks` checked, `sh -n` and `bash -n` exited 0), measured 2026-12-30
- **Target:** 0 errors (Standard — maintain on every commit)
- **Guardrail:** No `hk` or CI check is disabled or narrowed to silence a failure
- **Method:** `mise exec -- typos && mise exec -- hk check --all -S rex-config -S zizmor -S biome -S gitleaks && sh -n initialize.sh scripts/integrate.sh scripts/setup-git-credentials.sh home/.config/rex/keepawake.sh home/.gemini/antigravity-cli/title.sh && bash -n scripts/sync-skills.sh`

### G4 — Self-checking elemental governance loop

- **Metric:** Structural errors and warnings reported by `elemental.py check . --strict`
- **Baseline:** 0 errors and 0 warnings across 6 principles, 6 goals, and 1 research note, measured 2026-12-30
- **Target:** 0 errors and 0 warnings under `--strict` (Standard — maintain on every change)
- **Guardrail:** All baselines stay <= 90 days old and every research note cites valid existing `P<n>` / `G<n>` IDs
- **Method:** `python3 home/.agents/scripts/elemental.py check . --strict`

## Subsystem goals

### Skills synchronization → serves G2

- **Metric:** Passing unit tests for `internal/skills`, including ownership checks and companion script copying into matching user-scope skills
- **Baseline:** 100% of `internal/skills` tests passing (82.7% package statement coverage prior to `SyncCompanionScripts`), measured 2026-12-30
- **Target:** All `internal/skills` tests passing on every change (Standard)
- **Guardrail:** Non-owned skills, other repositories' skills, and paths escaping the skills root are never modified or deleted
- **Method:** `go test -v -cover ./internal/skills`

### Cross-platform deployment → serves G1

- **Metric:** Passing source-existence and OS-variant deployment checks across `linux`, `macos`, and `windows` entries in `mise.toml`
- **Baseline:** 100% of `TestPlatformSources` subtests passing, measured 2026-12-30
- **Target:** All `TestPlatformSources` subtests passing on every change (Standard)
- **Guardrail:** Windows main Git configuration remains preserved and retired paths stay absent from `mise.toml`
- **Method:** `go test -v ./scripts/tests -run '^TestPlatformSources$'`

## Met goals

<!-- Move achieved goals here with the date and final number. Don't delete
     them; they are the evidence the system works. -->

<details>
<summary>日本語</summary>

**プロジェクト目標**

全体およびサブシステムごとに成功の計測方法を定義します。各目標は指標・ベースライン・目標・ガードレール・計測方法を持ち、並び順が衝突時の優先順位です。

- **G1 — 安全で冪等な dotfiles 展開**
  - **指標:** 隔離環境での展開・保護テスト群（`TestDeployment`、`TestLocalValuesSurviveApply`、`TestAntigravitySettingsMergePreservesLocalOverrides`、`TestPlatformSources`）の合格数
  - **ベースライン:** 4/4 テスト群合格（失敗 0 件）、2026-12-30 実測
  - **目標:** 4/4 合格（標準 — すべての変更で維持）
  - **ガードレール:** 再度の `mise dot apply` が意図しない差分を発生させず、`mise.local.toml` とローカルの Antigravity `settings.json` 上書きを保持すること
  - **計測方法:** `go test -v ./scripts/tests -run '^TestDeployment$|^TestLocalValuesSurviveApply$|^TestAntigravitySettingsMergePreservesLocalOverrides$|^TestPlatformSources$'`

- **G2 — クロスプラットフォーム Go 自動化テストの合格**
  - **指標:** `cmd/dotfiles`、`internal/*`、`scripts/tests` の Go テストパッケージ合格数
  - **ベースライン:** 6/6 パッケージ合格・所要 51 秒（参考値として文カバレッジ 67.6%、閾値は設定しない）、2026-12-30 実測
  - **目標:** 6/6 パッケージ合格（標準 — すべての PR で維持）
  - **ガードレール:** ローカルの `mise run check` 全体が 120 秒以内に完了し、失敗隠しのためユニットテストをスキップしないこと
  - **計測方法:** `mise run check`

- **G3 — 静的 lint・シェル構文・シークレット検査のエラー 0 件**
  - **指標:** `typos`、`hk` チェック（`rex-config`、`zizmor`、`biome`、`gitleaks`）、シェル構文検査（`sh -n` / `bash -n`）の失敗数
  - **ベースライン:** 追跡対象ファイルでエラー 0 件（`typos` 通過、`rex-config` / `zizmor` / `biome` / `gitleaks` 確認済み、`sh -n` と `bash -n` 終了コード 0）、2026-12-30 実測
  - **目標:** エラー 0 件（標準 — すべてのコミットで維持）
  - **ガードレール:** 失敗を黙殺するために `hk` や CI チェックを無効化・縮小しないこと
  - **計測方法:** `mise exec -- typos && mise exec -- hk check --all -S rex-config -S zizmor -S biome -S gitleaks && sh -n initialize.sh scripts/integrate.sh scripts/setup-git-credentials.sh home/.config/rex/keepawake.sh home/.gemini/antigravity-cli/title.sh && bash -n scripts/sync-skills.sh`

- **G4 — 自己検証可能な elemental ガバナンスループ**
  - **指標:** `elemental.py check . --strict` が報告する構造エラーおよび警告数
  - **ベースライン:** 6 原則・6 目標・1 調査メモでエラー 0 件・警告 0 件、2026-12-30 実測
  - **目標:** `--strict` 下でエラー 0 件・警告 0 件（標準 — すべての変更で維持）
  - **ガードレール:** すべてのベースラインを 90 日以内に保ち、全調査メモが有効な既存 `P<n>` / `G<n>` ID のみを参照すること
  - **計測方法:** `python3 home/.agents/scripts/elemental.py check . --strict`

**サブシステム目標**

- **スキル同期 → G2 に貢献**
  - **指標:** 所有権検証と対象ユーザースキルへの補助スクリプト配置を含む `internal/skills` ユニットテストの合格率
  - **ベースライン:** `internal/skills` の全テスト合格（`SyncCompanionScripts` 追加前の文カバレッジ 82.7%）、2026-12-30 実測
  - **目標:** すべての変更で `internal/skills` テスト全件合格（標準）
  - **ガードレール:** 非管理スキル・他リポジトリのスキル・スキルルート外へ脱出するパスを変更・削除しないこと
  - **計測方法:** `go test -v -cover ./internal/skills`

- **クロスプラットフォーム展開 → G1 に貢献**
  - **指標:** `mise.toml` 内の `linux`・`macos`・`windows` エントリのソース実在および OS variant 展開チェックの合格率
  - **ベースライン:** `TestPlatformSources` サブテスト全件合格、2026-12-30 実測
  - **目標:** すべての変更で `TestPlatformSources` サブテスト全件合格（標準）
  - **ガードレール:** Windows のメイン Git 設定を保持し、廃止済みパスが `mise.toml` に残らないこと
  - **計測方法:** `go test -v ./scripts/tests -run '^TestPlatformSources$'`

**達成済み目標**

達成した目標は削除せず、日付と最終数値とともにここへ移します。

</details>
