# Pipe Pulse

Pipe Pulseは、複数のリポジトリにあるGitHub Actionsを横断して確認できる、読み取り専用の信頼性ダッシュボードです。失敗しているリポジトリを先に示し、指標の根拠となるrunまでたどれるため、次に調べるべき失敗を迷わず選べます。

次の問いに、workflowのメタデータだけで答えることを目指しています。

- 今日のCIは信頼できる状態か
- 遅い、flaky、または復旧に時間がかかっているリポジトリはどれか
- 再実行の成功が、繰り返す失敗を隠していないか
- 次に確認すべきGitHub Actions runはどれか

AIが推測した原因を表示するのではなく、確認できるworkflowメタデータと公開された計算式から指標を作ります。`personal`プロファイルでは、問題の根拠から対応するGitHub Actions runへ移動できます。

> [!NOTE]
> v1.0.0は開発中です。認証情報が不要な `demo`プロファイルは安全に試せます。`personal`プロファイルは現在プレビューで、永続化とバックグラウンド更新が完成するまでは常時運用向けではありません。

## まず`demo`を試す

`demo`は、合成した固定データだけを使います。GitHubトークンも、GitHubへのネットワーク接続も不要です。次のどちらか一方で起動してください。

### Goとmakeで起動する

[go.mod](go.mod)に記載されたバージョンのGoと、makeが必要です。

```bash
make run-demo
```

### Dockerだけで起動する

Docker EngineまたはDocker Desktopと、Docker Compose v2が必要です。ローカルにGoやmakeを用意する必要はありません。

```bash
docker compose up --build
```

Composeはホストのループバックにだけポートを公開し、コンテナへGitHubの認証情報を渡しません。停止するときは `docker compose down` を実行します。

### 表示を確認する

<http://localhost:8080> を開いてください。別のターミナルからサービスだけを確認する場合は、次を実行します。

```bash
curl --fail http://localhost:8080/healthz
curl --fail 'http://localhost:8080/api/v1/dashboard?window_days=90'
```

`demo`のrunは合成fixtureです。実在しないGitHub runへ誤って誘導しないよう、run URLは空であり、画面にも外部リンクを表示しません。

### 日本語UIを画面で確認する

デスクトップでは、合成データであることを示すバナーと、JSTを明記した収集状態を最初の画面で確認できます。

![日本語のfixtureデモをデスクトップ表示したPipe Pulse。合成データのバナーとJST表記の収集状態が見える](docs/assets/demo/dashboard-desktop.jpg)

主要な確認手順は、観測期間を直近90日から30日へ切り替え、失敗があるリポジトリだけに絞り込み、`memory-palace`の証拠を開く流れです。

![fixtureデモで観測期間を90日から30日に切り替え、失敗ありで絞り込み、memory-palaceの証拠を開く日本語UI](docs/assets/demo/dashboard-journey.gif)

モバイルでも、fixtureバナーと収集状態を日本語のまま確認できます。

![390px幅で表示した日本語のfixtureデモ。合成データのバナーと収集状態が縦に並ぶ](docs/assets/demo/dashboard-mobile.jpg)

## 画面で分かること

| 指標 | 意味 | 判断のしかた |
| --- | --- | --- |
| 成功率 | 対象runのうち成功した割合 | 低下しているリポジトリを失敗優先で確認する |
| 実行時間 p50 / p95 | workflow実行時間の50パーセンタイル / 95パーセンタイル | p95が大きい場合は、一部のrunだけが遅くないか確認する |
| 待機時間 p50 / p95 | 作成から実行開始までの待ち時間の50パーセンタイル / 95パーセンタイル | runner不足や同時実行制約の兆候として確認する |
| flaky recovery | 同じGitHub run IDで、失敗したattemptの後に成功した回復 | 再実行で直ったように見える不安定さを見つける |
| MTTR | 同じworkflow・event・branchで、失敗episodeが次の成功で閉じるまでの平均時間 | 障害からの復旧速度を確認する |
| ヘルススコア | 成功率、flaky recovery、p95待機時間を組み合わせた0〜100の値 | 内訳と根拠となるrunを必ず一緒に確認する |

ここでp50はnearest-rank法による50パーセンタイル（観測値の少なくとも半数がこの値以下）、p95は95パーセンタイル（観測値の少なくとも95%がこの値以下）です。補間せず、実際の観測値から選びます。MTTRはMean Time To Recovery（平均復旧時間）です。詳しい対象run、グループ化、欠損値、丸め規則は[指標の定義](docs/metrics.md)を参照してください。

スコアの計算式は次のとおりです。

```text
round(
  70 * success_rate
  + 20 * (1 - min(flaky_recoveries / negative_runs, 1))
  + 10 * (1 - min(p95_queue_seconds / 600, 1))
)
```

対象runが0件ならスコアは0です。APIは成功率・flaky・待機時間の配点内訳、対象run数、negative run数も返します。各リポジトリには、最新状態、開いたままのfailure episode数、最大20件の新しいeligible attemptも含まれます。スコアだけで判断せず、必ず根拠となるrunまで確認できます。

## 対象となるrun

対象（eligible）になるのは、完了して次の `conclusion` になったrunです。

- 成功: `success`
- 失敗側: `failure`、`timed_out`、`cancelled`、`startup_failure`、`stale`、`action_required`

`neutral`、`skipped`、待機中、実行中のrunは分母にもパーセンタイルにも含めません。GitHubのrun IDとworkflow IDは、JavaScriptで桁を失わないようJSON文字列として返します。

## 観測期間

画面では直前7日、30日、90日の観測期間を選べます。APIでは `GET /api/v1/dashboard?window_days=7|30|90` を使い、省略時は90日です。各期間は別々のキャッシュを持つため、ある期間のスナップショットを別の期間の結果として返しません。

観測区間はUTCの半開区間 `[observation_from, observation_to)` です。利用者向けの画面では `ja-JP` / `Asia/Tokyo` で整形し、`JST`を明記します。

## 構成

```text
GitHub Actions API ─┐
                    ├─> collector -> 正規化したrun -> metrics -> JSON API -> 組み込みUI
組み込みfixture ────┘                                    |
                                                          └─> 検証済みrun link（personalのみ）
```

1つのGoバイナリが、ダッシュボードAPIと組み込みブラウザーUIを既定の `127.0.0.1:8080` で配信します。

- `demo`は既定のプロファイルです。決定的なfixtureだけを使い、オフラインで再現できます。
- `personal`は明示的に選んだリポジトリのGitHub Actionsメタデータだけを読みます。トークンがシェルに存在するだけではプロファイルは変わりません。
- 1つのリポジトリの取得に失敗しても、他の成功結果は残り、失敗は警告として返ります。
- GitHubからの収集件数はリポジトリごとに制限し、短時間のスナップショットキャッシュでブラウザー更新によるAPI呼び出しの増加を抑えます。

詳細は[アーキテクチャ](docs/architecture.md)と[ダッシュボードAPI仕様](docs/api-contract.md)を参照してください。

## `personal`プロファイル（プレビュー）

`personal`は、自分が管理する信頼できるPCで1人が使うためのプロファイルです。共有ホストや複数利用者向けサービスではありません。

GitHubで、確認対象リポジトリだけに絞ったfine-grained personal access tokenを作成してください。必要な権限は `Metadata: Read` と `Actions: Read` です。書込み権限は不要で、Pipe Pulseも使用しません。

```bash
export PIPE_PULSE_PROFILE="personal"
export GITHUB_TOKEN_FILE="/absolute/path/to/pipe-pulse-token"
export PIPE_PULSE_REPOSITORIES="owner/repository,owner/another-repository"
mkdir -p "$PWD/data"
export PIPE_PULSE_DB_PATH="$PWD/data/pipe-pulse.db"
make run
```

トークンファイルはリポジトリ外に置き、所有者だけが読める通常ファイルにしてください。アクセス権は `0600` またはそれより厳しくします。無人運用では `GITHUB_TOKEN` より `GITHUB_TOKEN_FILE` を推奨します。2つを同時に設定すると起動を拒否します。

現時点の `personal`は、HTTPリクエストを契機とする同期収集と、プロセス内の短時間キャッシュを使います。`PIPE_PULSE_DB_PATH` など将来の運用設定は起動時に検証されますが、まだデータベースを開かず、バックグラウンド更新も開始しません。SQLite永続化はIssue [#7](https://github.com/akaitigo/pipe-pulse/issues/7)、バックグラウンド更新とlast-known-goodはIssue [#9](https://github.com/akaitigo/pipe-pulse/issues/9)で実装予定です。

運用前に[運用プロファイル](docs/operating-profiles.md)、[運用手順](docs/runbook.md)、[セキュリティとプライバシーの境界](docs/security-and-privacy.md)を確認してください。

## 設定

| 環境変数 | 意味 | 既定値・現在の扱い |
| --- | --- | --- |
| `PIPE_PULSE_PROFILE` | `demo` または `personal` の明示的なプロファイル | `demo` |
| `PIPE_PULSE_ADDR` | プロセスが待ち受けるHTTPアドレス | `127.0.0.1:8080` |
| `PIPE_PULSE_CONTAINER` | Composeが設定するコンテナ内部の待受け指定。通常の実行では設定しない | `false` |
| `PIPE_PULSE_REPOSITORIES` | `personal`専用のカンマ区切り `owner/repository` | `personal`では必須 |
| `GITHUB_TOKEN` | `personal`専用の読み取りトークン | 2つのトークン指定方法から1つだけ必須 |
| `GITHUB_TOKEN_FILE` | `personal`専用の、所有者だけが読めるトークンファイル | 2つのトークン指定方法から1つだけ必須 |
| `PIPE_PULSE_GITHUB_API_URL` | テストまたはGitHub Enterprise向けAPIベースURL | `https://api.github.com` |
| `PIPE_PULSE_GITHUB_API_VERSION` | 対象GitHubが対応するREST APIバージョン | `2026-03-10` |
| `PIPE_PULSE_GITHUB_WEB_URL` | workflow runリンクを許可するHTTPSオリジン | API URLから推定 |
| `PIPE_PULSE_DB_PATH` | `personal`専用のSQLiteファイル予定地 | `personal`では必須。現在は起動時の検証のみで、ファイルを開かない |
| `PIPE_PULSE_REFRESH_INTERVAL` | バックグラウンド更新の予定間隔 | `5m`。現在は起動時の検証のみ |
| `PIPE_PULSE_REFRESH_JITTER` | 更新時刻を分散する予定上限 | `30s`。現在は起動時の検証のみ |
| `PIPE_PULSE_STALE_AFTER` | last-known-goodを古いと判断する予定上限 | `15m`。現在は起動時の検証のみ |
| `PIPE_PULSE_RETENTION_DAYS` | 正規化した履歴を保持する予定日数 | `180`。現在は起動時の検証のみ |
| `PIPE_PULSE_PORT` | Composeがホストへ公開するポート | `8080` |

`demo`で `personal`専用の値が1つでも設定されている場合は起動を拒否します。認証情報の存在だけで外部収集へ切り替わることはありません。

独自のAPI URLとバージョンは、運用者が信頼して設定する値です。トークンを付ける通信は、明示的なループバックのテスト用エンドポイントを除いてHTTPSが必須です。GitHub EnterpriseのAPIとWeb UIが別ホストなら、`PIPE_PULSE_GITHUB_WEB_URL` にWeb UIのHTTPSオリジンを設定してください。

日時は内部とAPIではUTCの時点として保持できますが、日本語UIは `ja-JP` / `Asia/Tokyo` で整形し、`JST`を明示します。タイムゾーンが曖昧な日時やゼロ時刻を表示しません。表記規則は[日本語表記と日時](docs/japanese-writing-guide.md)にまとめています。

## 開発

```bash
make help
make check
make docker-build
```

`make check` はformat確認、`go vet`、テスト、`./cmd/pipe-pulse` のbuildを行います。CIも同じ確認を行い、コンテナイメージもbuildします。複数PCで安全に引き継ぐブランチ・Draft PR手順は[CONTRIBUTING.md](CONTRIBUTING.md)を参照してください。

## セキュリティとプライバシー

Pipe Pulseは読み取り専用です。workflowの再実行、cancel、dispatch、編集は行いません。workflow log、artifact、job output、リポジトリやworkflowのソースコードも取得しません。サーバーはトークンを受け取りますが、組み込みUIへ渡しません。

ただし、リポジトリ名、workflow名、commit情報、日時、run URL、信頼性指標も機密になり得ます。v1には利用者認証がありません。`personal`はループバックで使い、共有する場合は、認証済みTLSリバースプロキシを含む別の脅威モデルが必要です。

非公開リポジトリのデータを扱う前に、[セキュリティとプライバシーの境界](docs/security-and-privacy.md)と[SECURITY.md](SECURITY.md)を確認してください。

## ロードマップ

- **現在利用できる範囲:** 明示的な `demo` / `personal`プロファイル、複数リポジトリの収集、説明可能な指標、部分的な取得失敗の警告、workflow runへのリンク、日本語の失敗優先UI、7 / 30 / 90日の観測期間
- **v1.0.0向け:** スナップショット永続化、rate-awareなバックグラウンド更新、trend / regression表示、運用監視、日本語文書と最終デモ資材
- **その後:** 根拠を保持したfailure clusteringと任意の説明。1人の運用者がpollingする境界が変わる場合だけ、GitHub Appやwebhookを再検討

workflowの自動変更と、根拠を説明できないスコアはロードマップの対象外です。

## ライセンス

[MIT](LICENSE)
