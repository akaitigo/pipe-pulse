# 問題の切り分け（Troubleshooting）

この文書は、現在の `demo` と `personal`プレビューで起きやすい問題を、秘密情報を表示せずに切り分ける手順です。

## 起動できない

### `demo profile cannot use ...`

`demo`で `personal`専用の環境変数が設定されています。`demo`は認証情報や外部エンドポイントを黙って無視せず、安全のため起動を拒否します。

```bash
make run-demo
```

このMakeの処理は、子プロセスから `personal`専用変数を取り除きます。親シェルのトークン値を表示する必要はありません。

### `personal profile requires PIPE_PULSE_REPOSITORIES`

`personal`のリポジトリ一覧が空です。カンマ区切りの `owner/repository` を明示してください。`demo`の既定リポジトリは補われません。

```bash
export PIPE_PULSE_REPOSITORIES="owner/repository,owner/another-repository"
```

各項目に空白を含めず、ownerとリポジトリをslash（`/`）で1回だけ区切ります。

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

シンボリックリンク、ディレクトリ、デバイスは使用できません。ファイルは空でなく、トークン内部に空白や改行を含めないでください。末尾改行は読み込み時に取り除きます。

### `personal profile may listen only on localhost or a loopback IP`

`personal`ダッシュボードは認証を持たないため、LAN側のネットワークインターフェースでは待ち受けできません。

```bash
export PIPE_PULSE_ADDR="127.0.0.1:8080"
```

共有やネットワーク公開が必要なら、待受けアドレスを変えるだけでは不十分です。認証済みTLSの受信経路を含む別の脅威モデルが必要です。

### `personal profile requires PIPE_PULSE_DB_PATH`

将来の永続ストレージ仕様として、データベースファイルのパスが必須です。

```bash
mkdir -p "$PWD/data"
export PIPE_PULSE_DB_PATH="$PWD/data/pipe-pulse.db"
```

現在のプレビューはパスを検証しますが、Issue #7がマージされるまではファイルを開きません。ルートディレクトリ、`.`、`:memory:`、既存ディレクトリは指定できません。

### 更新・stale・保持期間の設定を拒否された

次の境界を満たしてください。

- 更新間隔（refresh interval）: `1m` 以上 `24h` 以下
- 時刻分散（jitter）: 0以上、refresh intervalの半分以下
- stale-after: refresh interval + jitterより大きく、`720h` 以下
- 保持日数（retention days）: 1〜3650の整数で、stale-afterより長い

既定値は `5m`、`30s`、`15m`、`180` 日です。現在は将来仕様の検証だけで、バックグラウンド更新や履歴削除はまだ動きません。

### `bind: address already in use`

同じポートを別プロセスが使用しています。既存のPipe Pulseを停止するか、ループバック上の別ポートを明示してください。

```bash
export PIPE_PULSE_ADDR="127.0.0.1:18080"
make run
```

`demo`で `make run-demo` を使う場合、このMakeの処理は `PIPE_PULSE_ADDR` を取り除くため既定の8080を使います。別ポートの `demo` が必要なら、認証情報を設定していない環境で `PIPE_PULSE_PROFILE=demo PIPE_PULSE_ADDR=127.0.0.1:18080 make run` を使います。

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

現在の `personal`プレビューは、最初のダッシュボードリクエストでGitHub収集を同期実行します。複数リポジトリ、ページ送り、rerun attempt取得により時間がかかる場合があります。初回リクエストのサーバー書込みタイムアウトは2分です。

同じプロセスへの短時間の再リクエストは、観測期間ごとのスナップショットキャッシュを使います。ブラウザーを連打しても解決しない場合は、警告、ネットワーク、GitHub APIの稼働状態、トークン権限、API呼出上限（rate limit）を確認します。

## リポジトリが0件またはスコアが0

0が正常を意味するとは限りません。

- eligible runが0件なら、成功率とスコアは定義どおり0です。
- `neutral`、`skipped`、待機中、実行中はeligibleではありません。
- リポジトリ収集が失敗した場合は、`warnings` と収集範囲を確認します。
- 7日、30日、90日のどの観測期間を選んだかと、収集上限も値の解釈に含めます。

スコア内訳、eligible / negative run数、最新eligible conclusion、根拠となるrunを合わせて確認してください。

## MTTRが「未観測」または`null`

failure episodeの後に、同じworkflow・event・branchという識別単位のsuccessが観測されていない状態です。開いたepisodeに架空の復旧時間を付けないため、これは正常な欠損表現です。`open_failure_episodes` と根拠となるrunを確認します。

## `demo`にGitHub runリンクがない

意図したセキュリティ境界です。fixture run IDは合成値なので、APIの `url` は空です。実在しないGitHub Actions runへのリンクを作りません。検証済みrunリンクは `personal`プロファイルだけで表示します。

## 時刻が想定と違う

APIはUTCの時点を返し、日本語UIは `ja-JP` / `Asia/Tokyo` へ変換して `JST`を明示します。JSTはUTCより9時間進んでいます。日付をまたぐ場合もあるため、タイムゾーンなしの時刻と比較しないでください。

欠損timestampはゼロ時刻や現在時刻で埋めません。fieldがnullなら、収集警告と元runのtimestamp有無を確認します。

## 部分的な取得失敗の警告が出る

1つのリポジトリの失敗を、他リポジトリの成功結果で隠さないための表示です。まず失敗リポジトリと警告を確認します。

- リポジトリの許可一覧とアクセス権
- トークンのリポジトリ権限範囲
- GitHub API / ネットワーク状態
- API呼出上限（rate limit）またはページ送り上限
- 不正な上流timestampやattemptレスポンス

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

`make check` が成功するか確認し、再現手順、使用プロファイル、影響するcommit、秘密情報を除いたエラーメッセージをIssueへ記載します。トークン、`Authorization` HTTPヘッダー、非公開のAPIレスポンス、非公開リポジトリ名を公開Issueへ含めないでください。セキュリティ問題の疑いがある場合は[SECURITY.md](../SECURITY.md)の非公開報告を使います。
