# dotfiles

mise-managed workstation configuration for macOS, Linux/WSL, and Windows.

[![Coverage](https://9renpoto.github.io/dotfiles/coverage.svg)](https://github.com/9renpoto/dotfiles/actions/workflows/mise-check.yml)

Deploy configuration files, install platform packages and runtime tools, and
integrate workstation services from one checkout. Configuration sources live
under `home/`; machine-specific values stay in untracked local configuration.

## Table of Contents

- [Install](#install)
- [Usage](#usage)
- [Contributing](#contributing)
- [License](#license)

## Install

Requires **mise 2026.11.9 or newer**, Git, and the platform build toolchain
(Rust/Cargo and C/C++ tools for hk). Install Homebrew on macOS/Linux first.
Install mise with the [official installer](https://mise.jdx.dev/installing-mise.html);
`Brewfile` does not manage it. Rust is provided by Homebrew's `rustup`.

Clone this repository, review `mise.toml`, and configure local values and newly
issued secrets as described under [local configuration and secrets](#local-configuration-and-secrets)
before running:

```sh
mise trust
./initialize.sh
```

On Windows, install mise (`winget install --id jdx.mise --exact`) and run
`./initialize.ps1` from PowerShell. The wrapper refreshes PATH after package
installation and installs the PowerShell 5.1/7 shared-profile loaders without
replacing custom profiles. By default, Windows and WSL each use their own
native `~/src` (`mise.toml`'s default `ghq_root = "~/src"`). Passing
`-GhqRoot D:\src` writes `vars.ghq_root` to `mise.local.toml` only when
explicitly specified (for a checkout not shared with Unix/WSL), preserving other
local values. Options: `-SkipPackages`, `-SkipApply`, `-GhqRoot D:\src`.

`mise bootstrap` installs Homebrew packages from `Brewfile` through a pre-packages
hook (or imports `winget-packages.json` on Windows) and natively manages
the Neovim Git checkout,
dotfiles and runtime tools, then runs the integration task. Existing external
repositories are preserved; `mise bootstrap --update` explicitly updates them.
Review the package lists before bootstrap. Homebrew itself is a prerequisite.
`Brewfile` is the single source for Homebrew taps, formulae and casks.
Homebrew determines platform compatibility; this repository adds no OS guards
to package declarations. The Firefox language option is preserved.
`winget-packages.json` is the single source for Windows packages. Both manifests
are invoked by `mise run packages` and the bootstrap pre-packages hook.

<details>
<summary>日本語</summary>

macOS、Linux/WSL、Windows の設定を mise で管理します。mise 2026.11.9 以降、
Git、hk のビルド環境が必要です。macOS/Linux では Homebrew も先に導入します。
mise は公式インストーラーで導入します（`Brewfile` では管理しません）。
Rust は Homebrew の `rustup` で導入します。
設定とパッケージ一覧を確認し、ローカル設定を用意してから `mise trust` と
`./initialize.sh` を実行します。Windows は PowerShell から `./initialize.ps1` を
実行します。既存の PowerShell プロファイルは保持されます。Windows と WSL は
既定でそれぞれネイティブの `~/src`（`mise.toml` の既定値 `ghq_root = "~/src"`）を
使用し、`-GhqRoot D:\src` を明示指定した場合のみ `mise.local.toml` に
`vars.ghq_root` を保存します（Unix/WSL と共有しないチェックアウト向け）。
Homebrew パッケージは `Brewfile`、Windows パッケージは
`winget-packages.json` が管理元です。外部リポジトリの更新は
`mise bootstrap --update` で明示的に行います。

</details>

## Usage

### Local configuration and secrets

Copy `mise.local.toml.example` to `mise.local.toml` and set machine-local
values, including Git email and ghq root, under `[vars]`. Restrict access with
`chmod 600 mise.local.toml` on Unix or with Windows ACLs. Git ignores this file.
Keep it in your private checkout.

Templates use Tera, with `os()` for branching. Target variants select Biome's
standard path on each OS. Use `mise.work.toml` and `mise -E work ...` for
profiles. `mise.local.toml` overrides shared defaults.

### Daily use

Run commands inside the checkout (or use `mise -C /path/to/dotfiles ...`):

```sh
mise dot diff
mise run apply
mise bootstrap --dry-run
mise run packages
brew bundle check --file=Brewfile
# Windows package manifest:
# winget import -i winget-packages.json --ignore-unavailable --ignore-versions
mise bootstrap repos update
mise run check
```

Deployment uses copies, so applications receive ordinary files on Windows too.
Edit sources under `home/`, then apply; direct destination edits can be overwritten.
Conflicts are reported by mise: inspect them and back up files before explicitly
using `mise dot apply --force`. Nothing in the wrappers forces replacement.
Global runtime versions are deployed separately to `~/.config/mise/config.toml`.
The workstation tasks and local values belong to this checkout.

Git's common settings live in `~/.config/git/config`. On Windows the existing
main `.gitconfig` is preserved and includes that file. On Unix the main config
is rendered and `gh auth setup-git` is reapplied afterward; authenticate using
`gh auth login` and run `mise run apply` again.

`Skillsfile` is synchronized by the integration task on Unix and Windows and
includes `frankchu91/elemental-agent-skills` (`design-principles`,
`project-goals`, `empirical-research`). Only entries recorded by this setup
are eligible for removal. `home/.agents/scripts/elemental.py` deploys to
`~/.agents/scripts/elemental.py` and is copied into each matching installed
user-scope skill's `scripts/elemental.py` during `sync-skills`. Personal
shared skills under `home/.agents/skills/` retain `sync-agents-md`. Repository
governance lives in [PRINCIPLES.md](PRINCIPLES.md), [GOALS.md](GOALS.md), and
`docs/research/`, validated by
`python3 home/.agents/scripts/elemental.py check . --strict`.

For cloud development environments (such as Codex Cloud) where `mise`, Go,
Homebrew, or authenticated `gh` may be unavailable, install just the shared
skills, `elemental.py` checker, and `~/.codex/AGENTS.md` with the standalone
POSIX `sh` script:

```sh
curl -fsSL https://raw.githubusercontent.com/9renpoto/dotfiles/main/scripts/install-skills.sh | sh
# Install every entry in Skillsfile:
curl -fsSL https://raw.githubusercontent.com/9renpoto/dotfiles/main/scripts/install-skills.sh | sh -s -- --all
# Keep an existing ~/.codex/AGENTS.md:
sh scripts/install-skills.sh --starter --no-agents-md
```

The default `--starter` mode installs `frankchu91/elemental-agent-skills`
(`design-principles`, `project-goals`, `empirical-research`),
`sync-agents-md`, `elemental.py` (under `~/.agents/scripts/` and each
elemental skill's `scripts/`), and `~/.codex/AGENTS.md`. It uses
`gh skill install` when authenticated and falls back to sparse Git checkout
otherwise, leaving non-owned skills and shell/Git settings untouched.

### Rex

Rex configuration lives in `home/.config/rex/init.lua` and deploys to
`~/.config/rex/init.lua` on Unix or `~/AppData/Roaming/rex/init.lua` on Windows.
Validate and reload edits directly with `rex config check` and
`rex config reload`.

Local server registration is opt-in through `mise run rex-server` (or
`go run ./cmd/dotfiles rex-server --user -- <SERVER-FLAG...>`). It runs
`rex server install` on Linux (with systemd) and Windows when `rex` is
installed, and skips when `rex` is absent, on Linux without systemd, or on
macOS (where `Brewfile` installs `Rex.app` with its bundled server). Run
`rex terminfo setup` and `rex skill setup` directly when configuring terminal
types, SSH guards, or agent hooks.

On macOS, `home/.config/rex/keepawake.sh` deploys to `~/.config/rex/keepawake.sh`,
and `mise run apply` (`mise run integrate`) automatically registers or reloads
the `com.9renpoto.dotfiles.rex-keepawake` LaunchAgent when `rex` is installed.
The agent holds `caffeinate -i` while at least one local Rex session exists
(`rex ls --autostart=false --quiet`), preventing idle system sleep without
blocking display sleep. Running `--uninstall` persists an opt-out marker at
`$XDG_STATE_HOME/mise-dotfiles/rex-keepawake-disabled` (default
`~/.local/state/mise-dotfiles/rex-keepawake-disabled`) so subsequent
`mise run apply` runs keep it disabled; run `mise run rex-keepawake` to clear
the marker and re-enable it:

```sh
mise run rex-keepawake
go run ./cmd/dotfiles rex-keepawake --status
go run ./cmd/dotfiles rex-keepawake --uninstall
```

### Antigravity CLI

`home/.gemini/antigravity-cli/title.sh` deploys to
`~/.gemini/antigravity-cli/title.sh` on macOS and Linux (and
`home/.gemini/antigravity-cli/title.ps1` deploys to
`~/.gemini/antigravity-cli/title.ps1` on Windows) via `mise run apply`,
printing `<project>: <conversation_title>` for terminal window and tab titles
(using `workspace.project_dir`, `workspace.current_dir`, or `cwd` for the
project basename, omitting the suffix until a conversation title exists, and
falling back to `"Antigravity"`).

`mise run apply` also renders
`home/.gemini/antigravity-cli/settings.title.json.tera` and merges the `"title"`
block into `~/.gemini/antigravity-cli/settings.json` with `merge = "missing"`.
This enables terminal titles by default while preserving CLI-managed settings
and any local `/title off` or custom `"title"` configuration. Inside `agy`,
`/title on` and `/title off` toggle `title.enabled`. When using Rex, turn off
**Settings > Terminal > Titles > Prefer Generated Titles** so Rex displays the
title reported by the terminal.

<details>
<summary>日本語</summary>

`mise.local.toml.example` を `mise.local.toml` にコピーし、Git のメールアドレスや
ghq のルートなど端末固有の値を `[vars]` に設定します。Unix では
`chmod 600 mise.local.toml`、Windows では ACL でアクセスを制限します。
このファイルは Git の管理外にあり、自分だけが使うチェックアウトに保管します。

テンプレートは Tera を使い、`os()` で条件分岐します。Biome の配置先は OS の
標準パスに切り替わります。プロファイルには `mise.work.toml` と
`mise -E work ...` を使います。`mise.local.toml` は共通の既定値を上書きします。
設定元の `home/` を編集し、チェックアウト内で `mise run apply` を実行します。
配置先の直接編集は次回の適用で上書きされる可能性があります。
競合は確認してから必要に応じて `mise dot apply --force` で解消します。
`Skillsfile` は Unix と Windows の統合タスクで同期され、
`frankchu91/elemental-agent-skills`（`design-principles`、`project-goals`、
`empirical-research`）を含みます。削除対象になるのは、この仕組みが管理した
スキルだけです。`home/.agents/scripts/elemental.py` は
`~/.agents/scripts/elemental.py` へ配置され、`sync-skills` 実行時に該当する
導入済みユーザースキルの `scripts/elemental.py` へコピーされます。
`home/.agents/skills/` では `sync-agents-md` を維持します。このリポジトリの
原則・目標・調査メモは [PRINCIPLES.md](PRINCIPLES.md)・[GOALS.md](GOALS.md)・
`docs/research/` に置き、
`python3 home/.agents/scripts/elemental.py check . --strict` で検証します。

`mise`・Go・Homebrew・認証済み `gh` が使えないクラウド開発環境（Codex Cloud
など）では、単体の POSIX `sh` スクリプトで共有スキル・`elemental.py`・
`~/.codex/AGENTS.md` のみを展開できます。

```sh
curl -fsSL https://raw.githubusercontent.com/9renpoto/dotfiles/main/scripts/install-skills.sh | sh
# Skillsfile の全エントリを導入する場合:
curl -fsSL https://raw.githubusercontent.com/9renpoto/dotfiles/main/scripts/install-skills.sh | sh -s -- --all
# 既存の ~/.codex/AGENTS.md を維持する場合:
sh scripts/install-skills.sh --starter --no-agents-md
```

既定の `--starter` モードでは、`frankchu91/elemental-agent-skills`
（`design-principles`、`project-goals`、`empirical-research`）・
`sync-agents-md`・`elemental.py`（`~/.agents/scripts/` および各 elemental
スキル配下の `scripts/`）・`~/.codex/AGENTS.md` を展開します。認証済みの
`gh skill` が使える場合は優先し、使えない場合は sparse Git チェックアウトへ
フォールバックします。非管理スキルやシェル・Git 設定には触れません。

### Rex

Rex の設定は `home/.config/rex/init.lua` に置き、Unix では
`~/.config/rex/init.lua`、Windows では `~/AppData/Roaming/rex/init.lua` へ
展開します。変更の検証と反映は `rex config check` と `rex config reload` を
直接実行します。

ローカルサーバーの常駐登録はオプトインの `mise run rex-server`（または
`go run ./cmd/dotfiles rex-server --user -- <SERVER-FLAG...>`）で行います。
`rex` が導入済みの Linux（systemd 環境）と Windows で `rex server install`
を実行し、`rex` 未導入環境、systemd のない Linux、または `Brewfile` の
`Rex.app` がサーバーを同梱する macOS ではスキップします。terminfo・SSH
ガード・エージェントフックの設定は `rex terminfo setup` と `rex skill setup`
を直接実行してください。

macOS では `home/.config/rex/keepawake.sh` を `~/.config/rex/keepawake.sh` へ
展開し、`rex` が導入済みの環境で `mise run apply`（`mise run integrate`）を
実行すると LaunchAgent（`com.9renpoto.dotfiles.rex-keepawake`）を自動で
登録・再読込します。ローカルに Rex セッションが 1 件以上存在する間
（`rex ls --autostart=false --quiet`）`caffeinate -i` を維持し、ディスプレイの
消灯は妨げずにアイドルスリープのみを抑止します。`--uninstall` を実行すると
`$XDG_STATE_HOME/mise-dotfiles/rex-keepawake-disabled`（既定は
`~/.local/state/mise-dotfiles/rex-keepawake-disabled`）にオプトアウト状態を
保存し、以降の `mise run apply` でも無効状態を維持します。再有効化する場合は
`mise run rex-keepawake` を実行してください。

```sh
mise run rex-keepawake
go run ./cmd/dotfiles rex-keepawake --status
go run ./cmd/dotfiles rex-keepawake --uninstall
```

### Antigravity CLI

`mise run apply` によって macOS と Linux には
`home/.gemini/antigravity-cli/title.sh` を
`~/.gemini/antigravity-cli/title.sh` へ、Windows には
`home/.gemini/antigravity-cli/title.ps1` を
`~/.gemini/antigravity-cli/title.ps1` へ展開し、ターミナルのウィンドウ・
タブタイトル向けに `<project>: <conversation_title>` を出力します
（プロジェクト名は `workspace.project_dir`、`workspace.current_dir`、`cwd`
の順でベースネームを取得し、会話タイトル未生成時はプロジェクト名のみ、いずれも
取得できない場合は `"Antigravity"` を返します）。

あわせて `mise run apply` は
`home/.gemini/antigravity-cli/settings.title.json.tera` を展開し、
`merge = "missing"` で `~/.gemini/antigravity-cli/settings.json` の
`"title"` ブロックを未設定時のみマージします。これにより、CLI が管理する
他のローカル設定や `/title off`・カスタム `"title"` 設定を上書きせずに
既定でタイトル出力を有効化できます。`agy` 内では `/title on` と
`/title off` で `title.enabled` を切り替えられます。Rex を併用している
場合は、ターミナルから送られたタイトルを表示するために **Settings >
Terminal > Titles > Prefer Generated Titles** をオフにしてください。

</details>

## Contributing

Edit configuration sources under `home/` and declare destinations in
`mise.toml`. Use Conventional Commits and keep each change independently
reviewable. Run both checks before submitting a pull request:

```sh
mise run check
hk check --all
```

`mise run check` deploys into a temporary home, verifies idempotency and
Git/Biome output without installing packages or executing
integration scripts. CI runs this same check.

The devcontainer provides an Ubuntu base with Homebrew for manually testing
these README instructions. It does not install mise, deploy dotfiles, or run
bootstrap automatically. Inside the container, install mise and Rust/Cargo
as required above, then follow the Install and local configuration sections.
Run `mise run check` to validate deployment in a temporary home.

The shared hk settings live in `home/.config/hk/config.pkl`; install its global
launcher with `mise exec cargo:hk -- hk install --global --mise` (Git 2.54+).
macOS runner setup is documented in
[the runner guide](docs/macos-self-hosted-runner.md).

The decision to migrate workstation automation to Go and publish Octocov
coverage badges on GitHub Pages is recorded in
[ADR 0001](docs/adr/0001-go-automation-and-coverage.md).
`mise run check` runs the Go test suite, including isolated deployment and
Biome configuration checks. CI records `coverage.out` as the `go-coverage`
artifact and reports it in the Octocov Job Summary. Public badge hosting
remains tracked in the coverage migration issue.

<details>
<summary>日本語</summary>

変更は独立してレビューできる単位に分け、Conventional Commits を使います。
提出前に `mise run check` と `hk check --all` を実行してください。
現在のテストは一時ホームへの設定配置、再実行時の冪等性、Git と Biome の出力を
検証します。パッケージ導入や統合処理は実行しません。
macOS ランナーのセットアップは [ランナーガイド](docs/macos-self-hosted-runner.md) を参照してください。
Go への移行と Octocov・GitHub Pages の採用方針は ADR 0001 に記録しています。
Go テストへの移行後、CI はカバレッジを artifact と Octocov の Job Summary に記録します。
badge 公開はカバレッジ移行 Issue で追跡します。

</details>

## License

No license has been specified in this repository.

<details>
<summary>日本語</summary>

このリポジトリにはライセンスが指定されていません。

</details>
