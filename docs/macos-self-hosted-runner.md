# macOS self-hosted runner

This setup registers a GitHub Actions runner on macOS for one private repository.

## Prerequisites

- Use a dedicated macOS user account for the runner when possible.
- Authenticate GitHub CLI with an account that administers the private target
  repository: `gh auth login`.

## Register the GitHub Actions runner

Run the setup against the private repository. The optional second and third
arguments set the runner name and custom labels. The shell entry point launches
the Go CLI, which verifies the selected release asset's SHA-256 digest before
extracting it. Tests mock the GitHub API and runner commands; they do not
register a runner or install a service.

```sh
./scripts/setup-github-actions-runner.sh OWNER/PRIVATE_REPOSITORY
./scripts/setup-github-actions-runner.sh OWNER/PRIVATE_REPOSITORY mac-builder macos,ai-development
```

The script:

1. Refuses public repositories and root execution.
2. Downloads the latest runner for the Mac architecture.
3. Verifies the release asset SHA-256 digest from the GitHub API.
4. Requests a short-lived registration token without saving it.
5. Installs and starts the official launchd service.

Copy `examples/self-hosted-runner-smoke.yml` into the private repository as
`.github/workflows/self-hosted-runner-smoke.yml`. It only runs through manual
dispatch.

## Operations

Check the runner service from its installation directory:

```sh
cd "$HOME/actions-runner"
./svc.sh status
```

Stop or remove the runner service before deleting its directory:

```sh
cd "$HOME/actions-runner"
./svc.sh stop
./svc.sh uninstall
./config.sh remove
```

Do not run workflows from untrusted forks on this runner. Keep repository
Actions permissions and secrets at the minimum required level.

<details>
<summary>日本語</summary>

# macOS セルフホストランナー

macOS で、1つのプライベートリポジトリ用に GitHub Actions ランナーを登録します。

## 前提条件

- 可能であれば、ランナー専用の macOS ユーザーアカウントを使います。
- 対象のプライベートリポジトリを管理できるアカウントで `gh auth login` を実行します。

## GitHub Actions ランナーを登録する

対象リポジトリを指定してセットアップを実行します。第2、第3引数でランナー名と
カスタムラベルを指定できます。シェルのスクリプトが Go CLI を起動し、取得した
リリースファイルの SHA-256 ダイジェストを確認してから展開します。
テストでは GitHub API とランナーコマンドを模擬します。

```sh
./scripts/setup-github-actions-runner.sh OWNER/PRIVATE_REPOSITORY
./scripts/setup-github-actions-runner.sh OWNER/PRIVATE_REPOSITORY mac-builder macos,ai-development
```

1. 公開リポジトリと root での実行を拒否します。
2. Mac のアーキテクチャに対応する最新版のランナーを取得します。
3. GitHub API の情報を使い、取得したファイルの SHA-256 ダイジェストを検証します。
4. 短期間だけ有効な登録トークンを取得し、保存せずに使います。
5. 公式の launchd サービスをインストールして起動します。

`examples/self-hosted-runner-smoke.yml` をプライベートリポジトリの
`.github/workflows/self-hosted-runner-smoke.yml` にコピーします。
このワークフローは手動で実行します。

## 運用

インストールディレクトリでランナーのサービスを確認します。

```sh
cd "$HOME/actions-runner"
./svc.sh status
```

ディレクトリを削除する前に、サービスを停止または削除します。

```sh
cd "$HOME/actions-runner"
./svc.sh stop
./svc.sh uninstall
./config.sh remove
```

信頼できないフォークからのワークフローをこのランナーで実行しないでください。
Actions の権限とシークレットは、リポジトリに必要な最小限に絞ります。

</details>
