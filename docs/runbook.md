# 運用手順（Runbook）

このRunbookは、現在のPipe Pulseを安全に起動・確認・停止する手順です。v1.0.0完成前の `personal`はプレビューであり、同期収集とプロセス内キャッシュだけを使います。SQLite永続化とバックグラウンド更新を実装したら、バックアップ、復元、readiness、last-known-goodの手順をこの文書へ追加します。

## 1. `demo`を起動する

`demo`は、認証情報が不要でオフライン動作する既定プロファイルです。公開実演や、この開発PCでの確認には `demo` を使います。

Goとmakeを使う場合は、次を実行します。

```bash
make run-demo
```

Dockerだけを使う場合は、次を実行します。ローカルのGoとmakeは不要です。

```bash
docker compose up --build
```

起動ログに `profile=demo`、`source=fixture` が表示されることを確認します。次にブラウザーで <http://localhost:8080> を開きます。

別のターミナルでサービスを確認します。

```bash
curl --fail --show-error http://localhost:8080/healthz
curl --fail --show-error 'http://localhost:8080/api/v1/dashboard?window_days=7'
curl --fail --show-error 'http://localhost:8080/api/v1/dashboard?window_days=30'
curl --fail --show-error 'http://localhost:8080/api/v1/dashboard?window_days=90'
```

期待する状態:

- `/healthz` がHTTP 200と `{"status":"ok"}` を返す
- ダッシュボードAPIの `source` が `fixture`
- `collection.observation_window_days` が、指定した7、30、90のいずれかと一致する
- `window_days` を省略した場合は90日になる
- fixture runの `url` が空で、画面に外部GitHub runリンクがない
- GitHubトークンもGitHubへのネットワーク接続も不要

各観測期間は別々のキャッシュを持ちます。ある期間のスナップショットを別の期間の結果として使い回しません。未知のクエリや空、重複、不正、未対応の `window_days` は、収集を始める前にHTTP 400で拒否します。

`make run-demo` は、子プロセスから `personal`専用の環境変数を取り除きます。シェルにトークン設定が残っている場合でも、それを `demo` へ渡しません。

## 2. `demo`を停止する

起動したターミナルで `Ctrl-C` を送ります。現在のサーバーは5秒のタイムアウトを設定してHTTPサーバーの停止を試みますが、停止処理そのものの完了を待つ保証はありません。進行中のリクエストが完了したと仮定せず、必要なら終了ログとプロセス停止を確認してください。`demo`のプロセス内の状態は破棄して構いません。

Composeを使った場合は次で停止します。

```bash
docker compose down
```

現在のComposeは `demo` 専用で、永続ボリュームもトークンのマウントもありません。

## 3. `personal`プロファイル（プレビュー）を起動する

`personal`は、信頼できる自分のPCで通常のプロセスとしてだけ使用します。現在はコンテナモードをサポートしません。

### 事前確認

1. 対象リポジトリを `owner/repository` 形式で列挙します。
2. 対象リポジトリだけに制限したfine-grained PATを作り、`Metadata: Read` と `Actions: Read` だけを付与します。
3. トークンをリポジトリ外の通常ファイルへ保存し、アクセス権を `0600` またはそれより厳しくします。
4. 待受けアドレスがループバックであることを確認します。

トークン自体をコマンドライン、Issue、PR、スクリーンショット、シェル履歴へ貼らないでください。

### 起動

```bash
export PIPE_PULSE_PROFILE="personal"
export GITHUB_TOKEN_FILE="/absolute/path/to/pipe-pulse-token"
export PIPE_PULSE_REPOSITORIES="owner/repository,owner/another-repository"
export PIPE_PULSE_ADDR="127.0.0.1:8080"
mkdir -p "$PWD/data"
export PIPE_PULSE_DB_PATH="$PWD/data/pipe-pulse.db"
make run
```

起動ログに `profile=personal`、`source=github`、想定したリポジトリ件数が表示されることを確認します。ログにトークンや `Authorization` HTTPヘッダーが出ないことも確認してください。

最初のダッシュボードリクエストは、リポジトリごとにGitHub APIを同期取得するため時間がかかる場合があります。サーバーの初回リクエスト用書込みタイムアウトは2分です。短時間は、観測期間ごとのスナップショットキャッシュを再利用します。

### 確認

```bash
curl --fail --show-error http://127.0.0.1:8080/healthz
curl --fail --show-error 'http://127.0.0.1:8080/api/v1/dashboard?window_days=90'
```

必要に応じて `window_days` を7または30へ変更します。省略時は90です。APIレスポンスには非公開の開発メタデータが含まれ得るため、出力をIssue、チャット、公開ログへ貼らないでください。

次を確認します。

- `source` が `github`
- `repositories` が設定したリポジトリ一覧だけ
- `collection.observation_window_days` と観測区間が選択どおり
- `collection` と `repository_collection` の警告、収集範囲、日時が想定どおり
- 外部runリンクのオリジンが、設定済みのGitHub Webオリジンと一致
- 部分的な取得失敗が0件のように隠れず、警告として残る

## 4. `personal`を停止・再起動する

起動したターミナルで `Ctrl-C` を送ります。現在は永続ストレージがないため、プロセス内スナップショットキャッシュは失われます。HTTPサーバーの停止処理には5秒のタイムアウトがありますが、処理中の収集完了や停止処理そのものの完了は保証しません。再起動後の最初のダッシュボードリクエストはGitHubから再取得します。

次の設定は現在も起動時に検証しますが、対応する実装が完成するまではデータベースやバックグラウンド処理を動かしません。

| 設定 | 現在の扱い |
| --- | --- |
| `PIPE_PULSE_DB_PATH` | 必須値として検証するだけで、ファイルを開かない |
| `PIPE_PULSE_REFRESH_INTERVAL` | 範囲を検証するだけで、定期更新を開始しない |
| `PIPE_PULSE_REFRESH_JITTER` | 範囲を検証するだけで、更新時刻へ適用しない |
| `PIPE_PULSE_STALE_AFTER` | 他の設定との関係を検証するだけで、readinessへ使わない |
| `PIPE_PULSE_RETENTION_DAYS` | 範囲を検証するだけで、履歴を保存・削除しない |

## 5. 日常確認

現在のプレビューでは、定期運用を自動化したと説明しません。手動で確認する場合は次の順序にします。

1. プロセスの起動プロファイル、データ元、リポジトリ件数を確認する
2. `/healthz` のHTTP 200を確認する
3. 選択した7日、30日、90日の観測期間を確認する
4. ダッシュボードの収集範囲と警告を確認する
5. 失敗優先のリポジトリ一覧から、開いたfailure episode、スコア内訳、根拠となるrunを確認する
6. `personal`だけ、検証済みリンクからGitHub Actions runを開く

`/healthz` は現時点ではプロセスのlivenessだけを示します。スナップショットの鮮度やGitHub収集の成功を示すreadiness endpointではありません。

## 6. 公開`demo`のチェックリスト

- `make run-demo` または `demo`専用Composeで起動した
- APIの `source` が `fixture`
- トークン、privateリポジトリ名、個人のcommit情報が画面・ログ・スクリーンショットにない
- fixture runに外部リンクがない
- 日本語UIで、日時がJSTを明示している
- ブラウザーの別タブやターミナルに非公開の `personal`レスポンスを残していない

## 7. インシデント対応

### トークン露出が疑われる

1. `personal`プロセスを停止します。
2. GitHubで該当トークンを直ちに失効し、新しいトークンを発行します。
3. シェル履歴、ログ、スクリーンショット、Issue、PR、バックアップ、クラッシュレポートの露出範囲を確認します。
4. 公開済みの秘密情報は、履歴から消しただけで安全になったと判断しません。
5. 必要なら[SECURITY.md](../SECURITY.md)の非公開報告を使います。

### 想定外のプロファイルまたはリポジトリを表示した

プロセスを停止し、`PIPE_PULSE_PROFILE` と `PIPE_PULSE_REPOSITORIES` を確認します。認証情報の値そのものは表示・共有しません。`demo`では `personal`専用変数が設定されていると起動を拒否するため、公開実演は必ず `make run-demo` または `demo`専用Composeから開始します。

### 収集が失敗または部分成功になった

正常な0件として扱わず、ダッシュボードの警告とリポジトリの収集範囲を記録します。認証情報、リポジトリ一覧、GitHub APIの稼働状態、API呼出上限（rate limit）、ネットワークを確認してください。現在のプレビューには永続的なlast-known-goodがないため、プロセス再起動後に復旧用データを保持できません。

一般的な起動エラーと確認方法は[問題の切り分け](troubleshooting.md)を参照してください。
