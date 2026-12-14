---
status: accepted
---

# Prevent macOS idle sleep while local Rex sessions are active

Run a macOS-only LaunchAgent (`com.9renpoto.dotfiles.rex-keepawake`) that keeps
`caffeinate -i` active while at least one local Rex session exists. The watcher
polls local sessions via `rex ls --autostart=false --quiet --timeout 3s` so
idle system sleep is prevented even after `Rex.app` windows close, without
starting a stopped Rex server, and normal sleep resumes once no sessions
remain. Only idle system sleep (`-i`) is inhibited, allowing the display to
sleep.

Deploy the watcher script from `home/.config/rex/keepawake.sh` to
`~/.config/rex/keepawake.sh` via `mise.toml`, and automatically install or
reload the LaunchAgent on macOS during `mise run apply` (`dotfiles integrate`)
when `rex` is installed. Provide `dotfiles rex-keepawake --status` and
`--uninstall` for inspection and opt-out. Running `--uninstall` persists an
opt-out marker at `$XDG_STATE_HOME/mise-dotfiles/rex-keepawake-disabled`
(default `~/.local/state/mise-dotfiles/rex-keepawake-disabled`) so routine
`dotfiles integrate` runs respect the opt-out until `mise run rex-keepawake`
explicitly re-enables it.

In line with [ADR 0001](0001-go-automation-and-coverage.md), LaunchAgent plist
rendering and `launchctl` management live in Go (`internal/rex`) with unit
tests, while the long-lived watcher remains a minimal POSIX `sh` script so
`launchd` has no runtime dependency on Go or `mise`.

<details>
<summary>日本語</summary>

# ローカルの Rex セッションが存在する間 macOS のアイドルスリープを抑止する

macOS 専用の LaunchAgent（`com.9renpoto.dotfiles.rex-keepawake`）を起動し、
ローカルに Rex セッションが 1 件以上存在する間は `caffeinate -i` を維持します。
監視スクリプトは `rex ls --autostart=false --quiet --timeout 3s` でローカルの
セッション有無を確認するため、`Rex.app` のウィンドウを閉じた後でもバック
グラウンドのセッションやエージェント処理を中断せず、停止中の Rex サーバーを
自動起動することもありません。セッションがなくなれば通常どおりスリープします。
抑止対象はアイドル時のシステムスリープ（`-i`）のみとし、ディスプレイの消灯は
妨げません。

監視スクリプトは `home/.config/rex/keepawake.sh` から `mise.toml` 経由で
`~/.config/rex/keepawake.sh` に配置し、`rex` が導入済みの macOS 環境では
`mise run apply`（`dotfiles integrate`）実行時に LaunchAgent の登録と再読込を
自動で行います。状態確認と解除には `dotfiles rex-keepawake --status` および
`--uninstall` を用意します。`--uninstall` を実行すると
`$XDG_STATE_HOME/mise-dotfiles/rex-keepawake-disabled`（既定は
`~/.local/state/mise-dotfiles/rex-keepawake-disabled`）にオプトアウト状態を
保存し、通常の `dotfiles integrate` 実行時は `mise run rex-keepawake` で
明示的に再有効化するまで自動登録をスキップします。

[ADR 0001](0001-go-automation-and-coverage.md) の方針に沿い、LaunchAgent の
plist 生成と `launchctl` 管理はユニットテスト可能な Go（`internal/rex`）に
配置し、常駐する監視処理自体は `launchd` 実行時に Go や `mise` へ依存しない
最小限の POSIX `sh` スクリプトとします。

</details>
