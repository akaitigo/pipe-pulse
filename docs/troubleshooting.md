# 問題の切り分け（Troubleshooting）

この文書は、現在の `demo` と `personal`プレビューで起きやすい問題を、秘密情報を表示せずに切り分ける手順です。

## 起動できない

### `demo profile cannot use ...`

`demo`で `personal`専用の環境変数が設定されています。`demo`は認証情報や外部エンドポイントを黙って無視せず、安全のため起動を拒否します。

```bash
make run-demo
```

このtargetは子プロセスから `personal`専用変数を取り除きます。親シェルのトークン値を表示する必要はありません。

### `personal profile requires PIPE_PULSE_REPOSITORIES`

`personal`のリポジトリ一覧が空です。カンマ区切りの `owner/repository` を明示してください。`demo`の既定リポジトリは補われません。

```bash
export PIPE_PULSE_REPOSITORIES="owner/repository,owner/another-repository"
```

各項目に空白を含めず、ownerとリポジトリをslashで1回だけ区切ります。

### `personal profile requires exactly one of GITHUB_TOKEN or GITHUB_TOKEN_FILE`

トークンの指定が0件、または2件です。どちらか1つだけを設定してください。無人運用では `GITHUB_TOKEN_FILE` を推奨します。

設定の有無だけを確認し、値は表示しない例:

```bash
test -n "${GITHUB_TOKEN:-}" && echo "GITHUB_TOKEN is set"
test -n "${GITHUB_TOKEN_FILE:-}" && echo "GITHUB_TOKEN_FILE is set"
```

### `GITHUB_TOKEN_FILE permissions must be 0600 or stricter`

トークンファイルを所有者だけが読めるようにします。

```bash
chmod 600 /absolute/path/to/pipe-pulse-token
```

symbolic link、directory、deviceは使用できません。ファイルは空でなく、トークン内部に空白や改行を含めないでください。末尾改行はtrimされます。

### `personal profile may listen only on localhost or a loopback IP`

`personal`ダッシュボードは認証を持たないため、LAN側のinterfaceへbindできません。

```bash
export PIPE_PULSE_ADDR="127.0.0.1:8080"
```

共有やネットワーク公開が必要なら、待受けアドレスを変えるだけでは不十分です。認証済みTLSの受信経路を含む別の脅威モデルが必要です。

### `personal profile requires PIPE_PULSE_DB_PATH`

将来の永続store仕様として、データベースファイルのpathが必須です。

```bash
mkdir -p "$PWD/data"
export PIPE_PULSE_DB_PATH="$PWD/data/pipe-pulse.db"
```

現在のプレビューはパスを検証しますが、Issue #7がマージされるまではファイルを開きません。root、`.`、`:memory:`、既存directoryは指定できません。

### refresh / stale / retention設定を拒否された

次の境界を満たしてください。

- refresh interval: `1m` 以上 `24h` 以下
- jitter: 0以上、refresh intervalの半分以下
- stale-after: refresh interval + jitterより大きく、`720h` 以下
- retention days: 1〜3650の整数で、stale-afterより長い

既定値は `5m`、`30s`、`15m`、`180` 日です。現在は将来仕様の検証だけで、バックグラウンド更新や履歴削除はまだ動きません。

### `bind: address already in use`

同じポートを別プロセスが使用しています。既存のPipe Pulseを停止するか、loopback上の別ポートを明示してください。

```bash
export PIPE_PULSE_ADDR="127.0.0.1:18080"
make run
```

`demo`で `make run-demo` を使う場合、targetは `PIPE_PULSE_ADDR` を取り除くため既定の8080を使います。別ポートの `demo` が必要なら、認証情報を設定していない環境で `PIPE_PULSE_PROFILE=demo PIPE_PULSE_ADDR=127.0.0.1:18080 make run` を使います。

## ブラウザーで開けない

1. 起動ターミナルに致命的なエラーがないか確認します。
2. `curl --fail --show-error http://127.0.0.1:8080/healthz` を試します。
3. 起動時に別ポートを指定した場合は、ブラウザーURLも合わせます。
4. Composeでは `PIPE_PULSE_PORT` がホストポートです。コンテナ内は常に8080です。

`/healthz` が成功しダッシュボードだけ失敗する場合は、ダッシュボードAPIを確認します。

```bash
curl --fail --show-error http://127.0.0.1:8080/api/v1/dashboard
```

`personal`のレスポンスには非公開メタデータが含まれるため、内容を公開Issueへ貼らないでください。

## ダッシュボードの最初の表示が遅い

現在の `personal`プレビューは、最初のダッシュボードリクエストでGitHub収集を同期実行します。複数リポジトリ、pagination、rerun attempt取得により時間がかかる場合があります。初回リクエストのサーバーwrite timeoutは2分です。

同じプロセスへの短時間の再リクエストは、観測期間ごとのスナップショットキャッシュを使います。ブラウザーを連打しても解決しない場合は、警告、ネットワーク、GitHub API status、トークン権限、rate limitを確認します。

## リポジトリが0件またはスコアが0

0がhealthyを意味するとは限りません。

- eligible runが0件なら、成功率とスコアは定義どおり0です。
- `neutral`、`skipped`、待機中、実行中はeligibleではありません。
- リポジトリ収集が失敗した場合は、`warnings` と収集範囲を確認します。
- 7日、30日、90日のどの観測期間を選んだかと、収集上限も値の解釈に含めます。

スコア内訳、eligible / negative run数、最新eligible conclusion、根拠となるrunを合わせて確認してください。

## MTTRが「未観測」または`null`

failure episodeの後に、同じworkflow identity・event・branchのsuccessが観測されていない状態です。open episodeに架空の復旧時間を付けないため、これは正常な欠損表現です。`open_failure_episodes` とrun evidenceを確認します。

## `demo`にGitHub runリンクがない

意図したセキュリティ境界です。fixture run IDは合成値なので、APIの `url` は空です。実在しないGitHub Actions runへのリンクを作りません。検証済みrunリンクは `personal`プロファイルだけで表示します。

## 時刻が想定と違う

APIはUTC instantを返し、日本語UIは `ja-JP` / `Asia/Tokyo` へ変換して `JST`を明示します。JSTはUTCより9時間進んでいます。日付をまたぐ場合もあるため、timezoneなしの時刻と比較しないでください。

欠損timestampはzero timeや現在時刻で埋めません。fieldがnullなら、収集警告と元runのtimestamp有無を確認します。

## 部分的な取得失敗の警告が出る

1つのリポジトリの失敗を、他リポジトリの成功結果で隠さないための表示です。まず失敗リポジトリと警告を確認します。

- リポジトリallowlistとaccess権限
- tokenのリポジトリscope
- GitHub API / ネットワーク状態
- rate limitまたはpagination上限
- malformed upstream timestampやattemptレスポンス

警告があるスナップショットを「全リポジトリが正常」と扱わないでください。

## Composeが起動しない

現在のComposeは `demo` 専用です。`personal`用のトークン、リポジトリ、データベース用ボリュームは渡しません。

```bash
docker compose config
docker compose up --build
```

ホストポートが競合する場合だけ、認証情報を含まない状態で `PIPE_PULSE_PORT` を変更します。

```bash
PIPE_PULSE_PORT=18080 docker compose up --build
```

<http://127.0.0.1:18080> を開いてください。

## 解決しない場合

`make check` が成功するか確認し、再現手順、使用プロファイル、影響するcommit、秘密情報を除いたエラーメッセージをIssueへ記載します。トークン、`Authorization` header、非公開のAPIレスポンス、非公開リポジトリ名を公開Issueへ含めないでください。セキュリティ問題の疑いがある場合は[SECURITY.md](../SECURITY.md)の非公開報告を使います。
