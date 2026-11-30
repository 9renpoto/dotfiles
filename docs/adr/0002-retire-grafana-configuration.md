---
status: accepted
---

# Retire Grafana configuration from dotfiles

Remove the managed Alloy deployment and Grafana Cloud Terraform module. The
macOS collector had empty credentials and failed to start. GitHub Actions
runner registration and operation are independent of monitoring.

On machines with an existing deployment, stop the Alloy service and remove
the generated configuration. Removing the Terraform module from the checkout
does not delete Cloud resources. Retain local state for any later review of
those resources.

<details>
<summary>日本語</summary>

# dotfiles の Grafana 設定を撤去する

管理対象の Alloy の配置と Grafana Cloud の Terraform モジュールを削除します。
macOS の収集器は認証情報が空で、起動に失敗していました。GitHub Actions
ランナーの登録と運用は監視から独立しています。

既存の端末では Alloy サービスを停止し、生成済みの設定を削除します。
チェックアウトから Terraform モジュールを削除しても Cloud リソースは削除されません。
後からリソースを確認できるように、ローカルの state を保管します。

</details>
