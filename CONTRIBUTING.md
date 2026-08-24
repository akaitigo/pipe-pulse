# 開発への参加

Pipe Pulseでは、小さくレビューできる変更と、別PCでも再現できる引き継ぎを重視します。GitHubを作業状態の正本とし、読み取り専用の製品境界と、入力が同じなら結果も同じになる指標計算を守ってください。

## 変更を始める前に

1. 対象が明確なGitHub Issueを作るか、既存Issueを1つ選びます。
2. `git fetch --prune` でremoteの最新状態を取得します。
3. `feat/42-trend-view` や `fix/57-pagination-warning` のように、Issue専用ブランチを作ります。
4. [API仕様](docs/api-contract.md)、[指標の定義](docs/metrics.md)、関連テストを読みます。

`main`へ直接commitしないでください。本番用の依存関係は、正確性、セキュリティ、保守性のいずれかを明確に改善するときだけ追加します。

## 複数PCでの作業

PC間の引き継ぎ地点はGitHubです。別PCにも、未pushブランチ、stash、ローカルデータベース、fixtureキャッシュ、`.env` が存在すると仮定してはいけません。

- 同じブランチを同時に編集するPCは1台だけにします。
- 別PCへ移る前に、WIP commitをpushします。
- Draft PRを早めに作り、進行中の作業を見える状態にします。
- 引き継ぐ前に、PRへ短い `Current` / `Next` noteを残します。
- 受け取るPCでは `git fetch --prune` を実行し、remoteブランチのHEADを確認してから編集します。
- 生成した状態と認証情報はローカルに保ちます。再現に必要なscript、fixture、`.env.example` の項目だけをリポジトリへ置きます。

WIP commitはPRをreadyにする前に整理できます。1台にしかないstashより安全です。別PCに未pushの作業がないと確認するまではforce-pushしないでください。

## ローカルでの確認

レビューを依頼する前に、完全なcheckを実行します。

```bash
make check
```

コンテナ配布へ影響する変更では、次も実行します。

```bash
make docker-build
docker compose up
```

収集処理を変更した場合は、fixtureだけを使う `demo` と、明示的に選ぶ `personal` の両プロファイルを確認します。認証情報の存在だけで `demo` が `personal` にならず、ネットワーク接続も始まらないことをテストで証明してください。必要に応じて、成功、リポジトリ単位の部分失敗、pagination、不正な上流データ、retry / flakyの順序もテストします。

`personal`での作業後に `demo` へ切り替えるときは `make run-demo` を使ってください。子プロセスから `personal`専用の環境変数をすべて取り除くため、現在のshellに設定が残っていないことを前提にしません。

## 指標とAPIの変更

指標を変更するPRには、決定的なtable-driven test（表駆動テスト）と `docs/metrics.md` の更新が必要です。schema、意味、nullabilityを変更する場合は、同じPRで `docs/api-contract.md` も更新してください。UIとbackendは同じ仕様を使います。

根拠を不透明なスコアで置き換えてはいけません。利用者が計算式を理解し、結果から元のworkflow runまでたどれる状態を保ちます。

## 日本語ファースト

README、導入手順、運用手順、`demo`の説明、architecture解説は日本語を正本とします。短い英語概要を併記しても構いませんが、同じ段落やUI内で無秩序に混在させないでください。

利用者向けtextを変更する場合は、次を確認します。

- ナビゲーション、ボタン、ラベル、入力検証、エラー、空・読込み中の状態、通知、chart、tooltip、help、Runbook表示が自然な日本語になっている
- `lang="ja"`、accessibility name、`aria-label`、`title` も日本語で理解できる
- 内部時刻はUTCでも、画面では `ja-JP` / `Asia/Tokyo` で整形し、`JST`を明示している
- workflow、flaky、MTTR、p95などを残す場合は、日本語の定義やtooltipがある
- 利用者向けの文言がmessage catalogへ集約され、未翻訳keyや意図しない英語が露出しない
- mobile / desktop、keyboard、screen reader、長い日本語、全角文字、改行、検索・並べ替え・絞込み・入力検証の境界をテストしている

固定用語、日時、数値、スクリーンショットの方針は[日本語表記と日時](docs/japanese-writing-guide.md)を参照してください。日本語UIが確定する前の英語スクリーンショットやGIFをリリース用資材として追加しないでください。

## セキュリティチェックリスト

- GitHub権限は `Metadata: Read` と `Actions: Read` の最小構成にする
- token、Authorization header、secretを含むURLをログへ出さない
- リポジトリ名とworkflow名を信頼できない入力として扱う
- リポジトリ単位の警告を保持し、失敗を正常な0件として隠さない
- 関係のない変更でworkflow mutation、ログ、artifact、source codeへのaccessを追加しない

脆弱性は[SECURITY.md](SECURITY.md)の手順で非公開に報告してください。
