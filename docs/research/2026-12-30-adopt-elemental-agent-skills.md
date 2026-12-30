# Research: Adopt elemental-agent-skills three-skill governance loop

- **Date:** 2026-12-30
- **Verdict:** adapt
- **Ask from:** Repository owner evaluating the elemental three-skill workflow

## Claim

Installing `frankchu91/elemental-agent-skills` (`design-principles`,
`project-goals`, `empirical-research`) through `Skillsfile` while deploying
its `elemental.py` checker separately gives this repository a self-checking
three-skill decision loop (G4) without breaking safe dotfile deployment (G1),
cross-platform Go tests (G2), or static checks (G3), consistent with P1–P6.

## Principles check

- **P1 (Long-term design over backward compatibility):** Retiring custom
  `github-review-responder` and `review-preflight` skills cleanly avoids
  keeping competing workflow definitions alongside the new loop.
- **P2 (Single source of truth per concern):** Skills come from `Skillsfile`
  rather than vendored copies of upstream `SKILL.md` files, and the single
  vendored `elemental.py` lives at `home/.agents/scripts/elemental.py`.
- **P3 (Preserve user-owned local state):** Existing machines keep their
  previous copies of retired skills until removed manually; `SyncCompanionScripts`
  writes only into owned user-scope skills from `frankchu91/elemental-agent-skills`.
- **P4 (Native tool primitives over custom scripts):** Upstream skills install
  through `gh skill install` via `Skillsfile`; only the missing companion-script
  copy step is implemented in testable Go under `internal/skills`.
- **P5 (Explicit ownership boundaries):** `elemental.py` runs inside `mise run check`
  and unit tests with no mutation of the repository or user home, and changes
  to `PRINCIPLES.md` or project-level `GOALS.md` require human sign-off.
- **P6 (Minimal runtime dependencies):** `elemental.py` is a single
  standard-library-only Python file with no package installation or network use.

## Goals check

- Serves **G4** (self-checking governance loop) directly: enables `elemental.py check . --strict`.
- Guardrails at risk: **G1** (deployment idempotency and preservation), **G2**
  (6/6 Go packages passing under 120s), and **G3** (0 lint/syntax/secret errors).
- Baseline before adoption: `PRINCIPLES.md`, `GOALS.md`, and `docs/research/`
  did not exist; `go test ./...` passed 6/6 packages in 51s (2026-12-30).

## Cheapest falsifying check

1. Inspect upstream `scripts/install.sh` and `tools/elemental.py` at commit
   `0f5c49a581be891b50426ff5b3d81a0001ae62b2` alongside `gh skill install --help`
   to verify whether `gh skill install` copies root `tools/elemental.py` into
   each skill directory.
2. Verify whether bilingual `<details><summary>日本語</summary>` blocks pass
   `elemental.py check . --strict` without modifying `elemental.py`.

Thresholds set in advance:
- **Adopt** as-is if `gh skill install` copies `scripts/elemental.py` and
  bilingual docs pass unmodified.
- **Adapt** if upstream distribution omits `scripts/elemental.py` or requires
  format conventions to satisfy `--strict`.
- **Reject** if `elemental.py` requires external dependencies or breaks G1–G3.

## Evidence

- Observation 1: Upstream `scripts/install.sh` copies `tools/elemental.py` into
  `<dest>/<skill>/scripts/elemental.py` after copying `skills/<skill>`.
  Because `tools/elemental.py` sits outside each skill directory, `gh skill install`
  alone does not include `scripts/elemental.py` inside installed skill paths.
- Observation 2: `tools/elemental.py` uses Python standard library modules only
  and runs `check . --strict` offline in under 1 second.
- Observation 3: `elemental.py` scans all `## ` headings (for `PRINCIPLES.md`),
  `### ` headings outside `## Met goals` (for `GOALS.md`), and `**Verdict:**`
  lines across each entire Markdown file. Keeping Japanese translations inside
  `<details><summary>日本語</summary>` using bold text and Japanese field labels
  (`**規則:**`, `**指標:**`, `**判定:**`) avoids parser collisions without
  modifying `elemental.py`.
- Observation 4: `SyncCompanionScripts` in `internal/skills` passed unit tests
  covering matching user-scope skills, other repositories, outside paths,
  escaping symlinks, missing `gh skill`, failed `gh skill list`, and traversal
  rejection. `TestDeployment` verifies `home/.agents/scripts/elemental.py`
  deployment and absence of retired custom skills.

## Verdict and next step

**Adapt** — adopt `frankchu91/elemental-agent-skills` via `Skillsfile`, but
deploy `home/.agents/scripts/elemental.py` via `mise.toml` and sync it into
installed matching user skills with Go `SyncCompanionScripts`, using
non-colliding formatting inside bilingual `<details>` blocks. Next step: run
`mise run apply` locally, confirm installed skill checkers pass `--strict`, and
let the user remove legacy `~/.agents/skills/github-review-responder` and
`~/.agents/skills/review-preflight` directories when ready.

<details>
<summary>日本語</summary>

**調査: elemental-agent-skills の 3 スキルガバナンスループの導入**

- **日付:** 2026-12-30
- **判定:** adapt
- **依頼元:** 3 スキルワークフローの導入を検討するリポジトリオーナー

**仮説**

`Skillsfile` から `frankchu91/elemental-agent-skills`（`design-principles`、`project-goals`、`empirical-research`）を導入し、`elemental.py` チェッカーを別経路で配置することで、P1–P6 に沿ったまま安全な展開（G1）・クロスプラットフォーム Go テスト（G2）・静的チェック（G3）を損なわずに自己検証可能な 3 スキル意思決定ループ（G4）を構築できる。

**原則チェック**

- **P1（後方互換性より長期設計）:** 自作の `github-review-responder` と `review-preflight` を整理して廃止し、新ループと競合する手順定義を残さない。
- **P2（単一の管理元）:** スキル本体は上流 `SKILL.md` を複製せず `Skillsfile` から導入し、同梱する `elemental.py` は `home/.agents/scripts/elemental.py` の 1 箇所のみに置く。
- **P3（ローカル状態の保護）:** 既存端末の旧スキルコピーは手動削除するまで保持し、`SyncCompanionScripts` は `frankchu91/elemental-agent-skills` 由来の所有ユーザースキルにのみ書き込む。
- **P4（ネイティブ機能の優先）:** 上流スキル導入は `Skillsfile`（`gh skill install`）を使い、欠落する補助スクリプト配置だけを `internal/skills` のテスト可能な Go で実装する。
- **P5（明示的な所有境界）:** `elemental.py` はリポジトリやホームを変更せずにテスト・検証を実行でき、`PRINCIPLES.md` とプロジェクトレベル `GOALS.md` の変更には人間の承認を必要とする。
- **P6（最小ランタイム依存）:** `elemental.py` は標準ライブラリのみの単一 Python ファイルで、外部パッケージやネットワークを必要としない。

**目標チェック**

- **G4**（自己検証可能なガバナンスループ）に直接貢献し、`elemental.py check . --strict` を有効化する。
- リスク対象のガードレールは **G1**（展開の冪等性と状態保護）・**G2**（6/6 Go パッケージ合格・120 秒以内）・**G3**（lint / 構文 / シークレット検査エラー 0 件）。
- 導入前ベースライン: `PRINCIPLES.md`・`GOALS.md`・`docs/research/` は未作成、`go test ./...` は 6/6 パッケージ合格・51 秒（2026-12-30）。

**最も安い反証検証**

1. コミット `0f5c49a581be891b50426ff5b3d81a0001ae62b2` の上流 `scripts/install.sh` と `tools/elemental.py`、および `gh skill install --help` を確認し、`gh skill install` 単体でルート直下の `tools/elemental.py` が各スキルへ配置されるかを検証する。
2. 日英併記の `<details><summary>日本語</summary>` ブロックが `elemental.py` 無改造で `check . --strict` を通過するかを検証する。

事前閾値: `gh skill install` が `scripts/elemental.py` を配置し日英併記がそのまま通るなら **adopt**、補助スクリプト欠落や書式調整が必要なら **adapt**、外部依存や G1–G3 破壊が生じるなら **reject**。

**証拠**

- 観測 1: 上流 `scripts/install.sh` は `skills/<skill>` のコピー後に `tools/elemental.py` を `<dest>/<skill>/scripts/elemental.py` へコピーしている。`tools/elemental.py` は各スキルディレクトリ外にあるため、`gh skill install` 単体では配置されない。
- 観測 2: `tools/elemental.py` は Python 標準ライブラリのみを使用し、オフラインで 1 秒未満で `check . --strict` を完了する。
- 観測 3: `elemental.py` はファイル全体から `## ` 見出し（`PRINCIPLES.md`）、`## Met goals` 外の `### ` 見出し（`GOALS.md`）、`**Verdict:**` 行を走査する。日本語訳ブロック内を太字見出しと日本語ラベル（`**規則:**`・`**指標:**`・`**判定:**`）にすることで、スクリプト無改造のままパーサ衝突を回避できる。
- 観測 4: `internal/skills` の `SyncCompanionScripts` は、対象ユーザースキル・他リポジトリ・外部パス・脱出シンボリックリンク・`gh skill` 不在・一覧取得失敗・パストラバーサル拒否をテストで検証済み。`TestDeployment` で `home/.agents/scripts/elemental.py` の配置と廃止スキルの非配置を確認した。

**判定と次のステップ**

**Adapt** — `frankchu91/elemental-agent-skills` は `Skillsfile` で導入しつつ、`home/.agents/scripts/elemental.py` を `mise.toml` で配置して Go の `SyncCompanionScripts` で対象ユーザースキルへ同期する。また日英併記の `<details>` 内では衝突しない見出し・ラベル書式を採用する。次はローカルで `mise run apply` を実行して導入済みチェッカーの `--strict` 通過を確認し、旧 `~/.agents/skills/github-review-responder` と `~/.agents/skills/review-preflight` はユーザー判断で削除する。

</details>
