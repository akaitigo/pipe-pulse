# ダッシュボードAPI仕様

## `GET /healthz`

`200 OK` と次のJSONを返します。

```json
{"status":"ok"}
```

## `GET /api/v1/dashboard?window_days=7|30|90`

現在の信頼性スナップショットを返します。`window_days` は任意で、省略時は `90` です。

```json
{
  "generated_at": "2026-08-24T10:00:12Z",
  "source": "github",
  "run_url_origin": "https://github.com",
  "collection": {
    "started_at": "2026-08-24T10:00:00Z",
    "completed_at": "2026-08-24T10:00:12Z",
    "observation_from": "2026-05-26T10:00:00Z",
    "observation_to": "2026-08-24T10:00:00Z",
    "observation_window_days": 90,
    "configured_repositories": 1,
    "complete_repositories": 1,
    "partial_repositories": 0,
    "failed_repositories": 0,
    "max_runs_per_repository": 300,
    "cache_expires_at": "2026-08-24T10:01:12Z"
  },
  "repository_collection": [
    {
      "full_name": "akaitigo/open-pos",
      "status": "complete",
      "listed_runs": 2,
      "eligible_runs": 1,
      "truncated": false,
      "latest_completed_at": "2026-08-24T09:55:00Z",
      "warning": null
    }
  ],
  "overall": {
    "score": 30,
    "total_runs": 1,
    "success_rate": 0,
    "flaky_recoveries": 0,
    "score_breakdown": {
      "success_points": 0,
      "flaky_points": 20,
      "queue_points": 9.833333333333334,
      "negative_runs": 1,
      "eligible_runs": 1
    }
  },
  "repositories": [
    {
      "full_name": "akaitigo/open-pos",
      "score": 30,
      "score_breakdown": {
        "success_points": 0,
        "flaky_points": 20,
        "queue_points": 9.833333333333334,
        "negative_runs": 1,
        "eligible_runs": 1
      },
      "total_runs": 1,
      "successful_runs": 0,
      "failed_runs": 1,
      "success_rate": 0,
      "p50_duration_seconds": 190,
      "p95_duration_seconds": 190,
      "p50_queue_seconds": 10,
      "p95_queue_seconds": 10,
      "flaky_recoveries": 0,
      "mttr_seconds": null,
      "latest_eligible_conclusion": "failure",
      "latest_completed_at": "2026-08-24T09:53:10Z",
      "open_failure_episodes": 1,
      "runs": [
        {
          "run_id": "123456789012345678",
          "workflow_id": "98765432101234567",
          "attempt": 2,
          "workflow_name": "CI",
          "conclusion": "failure",
          "status": "failure",
          "event": "push",
          "head_branch": "main",
          "head_sha": "abc1234",
          "created_at": "2026-08-24T09:49:50Z",
          "started_at": "2026-08-24T09:50:00Z",
          "completed_at": "2026-08-24T09:53:10Z",
          "queue_seconds": 10,
          "duration_seconds": 190,
          "is_flaky_recovery": false,
          "url": "https://github.com/akaitigo/open-pos/actions/runs/123456789012345678/attempts/2"
        }
      ]
    }
  ],
  "warnings": []
}
```

### 意味

- 割合は `0..1` の範囲の数値です。
- スコアは `0..100` の範囲の整数です。
- 所要時間は0以上の整数秒です。
- 観測したfailureの後にsuccess runがない場合、`mttr_seconds` は `null` です。
- `source` は `github`、`fixture`、`mixed` のいずれかです。
- `collection.started_at` と `collection.completed_at` は、収集作業の開始と完了を表します。根拠の鮮度や最終成功の別名ではありません。
- 論理的な観測区間は、UTCの半開区間 `[observation_from, observation_to)` です。`observation_to` は収集開始時に記録するため、収集に時間がかかっても観測区間は暗黙に延びません。
- `observation_window_days` は選択した期間幅（`7`、`30`、`90`）です。`window_days` を省略すると `90` を選びます。期間幅ごとに独立したキャッシュがあり、キャッシュしたレスポンスは元の収集日時と観測日時を保持します。
- 未知のquery parameter、空、重複、不正な形式、整数でない値、未対応の `window_days` は、収集開始前に `400 Bad Request` を返します。レスポンスは入力値を反映しない、`{"error":"window_days は 7、30、90 のいずれかを指定してください"}` のようなJSON objectです。
- リポジトリ収集の `status` は `complete`、`partial`、`failed` のいずれかです。eligible runが0件でもエラーのないレスポンスは `complete`、正確な根拠を含むエラーは `partial`、根拠を取得できなかったエラーは `failed` です。
- 設定されたすべてのリポジトリは、失敗したものや正常に0件だったものを含め、`repositories` と `repository_collection` の両方へ1回ずつ現れます。失敗したリポジトリの指標はゼロ値ですが、`overall` へ架空のrunを加えません。
- `listed_runs` はattempt展開前に一覧endpointから得たレコード数、`eligible_runs` は正規化後に指標の対象となった完了済みattempt数です。
- `truncated` が `true` になるのは、上流レスポンスが次ページの存在を示している状態で、設定した一覧上限へ到達した場合だけです。attemptを一部しか展開できなかった状態とは別であり、後者は `status` と `warning` で示します。
- `repository_collection[].latest_completed_at` は、収集範囲の根拠に使った、正規化済みの最新完了attemptです。したがって `neutral` や `skipped` のattemptを指す場合があります。完了attemptを観測しなかった場合は `null` です。収集が完全なら `warning` は `null`、それ以外は秘密情報を除いたメッセージです。
- `cache_expires_at` は収集完了時刻を基準にします。キャッシュしたスナップショットを返しても、収集日時を進めてはいけません。
- `run_url_origin` は、ブラウザーが外向きのworkflow runリンクを検証するときに使うHTTPSオリジンです。他のオリジンへのリンクは表示しません。
- GitHubスナップショットでは、上流の値がURL検証方針を満たす場合だけrun URLを返します。fixtureスナップショットのrun IDは合成値なので、`url` は空文字列です。
- 1つのリポジトリの失敗によって、レスポンス全体を失敗させません。`warnings` で報告し、取得に成功した他のリポジトリは利用できます。
- 上限付きのattempt展開で正確な部分的根拠を得られた場合、そのリポジトリを残し、省略した根拠を `warnings` で知らせます。不正確な一覧だけのrerun日時で代用することはありません。

### スコアとリポジトリ診断

- `score_breakdown` は `overall` と各リポジトリの両方にあります。`success_points`、`flaky_points`、`queue_points` は丸め前の配点、`negative_runs` と `eligible_runs` は計算に使った件数です。`score` は3つの配点を合計した後に丸め、`0..100` に収めた値です。eligible runがなければ、5つのfieldとスコアはすべて0です。
- `repositories[].latest_eligible_conclusion` と `repositories[].latest_completed_at` は、常に同じ最新eligible attemptを表します。eligible attemptがなければconclusionは `null` です。そのattemptに正規化済み完了日時がない場合、日時も `null` です。収集objectにある同じ短い名前のfieldとは異なり、この診断値は `neutral`、`skipped`、待機中、実行中のrunを除外します。
- `open_failure_episodes` は、観測履歴が後続eligible successなしで終わったfailure episode keyの数です。そのepisodeに架空のMTTR値を付けません。
- ダッシュボードは、結合したスナップショットに対して1回、リポジトリごとに1回ずつ `metrics.Analyze` を実行します。同じ範囲内のfieldを、別々に再計算した部分集合から組み立てません。正確な計算とグループ化規則は[指標の定義](metrics.md)を参照してください。

### 根拠となるrun

`repositories[].runs` には、完了したeligible attemptを最大20件含めます。`completed_at` の降順（日時欠損は最後）、数値としての `run_id` の降順、`attempt` の降順で、新しいものを先に並べます。残りの根拠fieldも安定した最終比較条件となるため、入力順によってレスポンスは変わりません。

| Field | 意味 |
| --- | --- |
| `run_id` | JSON文字列としてエンコードしたGitHub workflow run ID。 |
| `workflow_id` | JSON文字列としてエンコードしたGitHub workflow definition ID。 |
| `attempt` | 1から始まるrun attempt番号。 |
| `workflow_name` | 上流のworkflow表示名。 |
| `conclusion` | `success` や `failure` など、正規化したeligible結果。 |
| `status` | 廃止予定の互換用別名。常に `conclusion` と等しい。 |
| `event` | `push` や `pull_request` などのtrigger event。 |
| `head_branch` | 上流のhead branch。 |
| `head_sha` | commit SHAの先頭7文字。元の値が短い場合は全体。 |
| `created_at` | nullになり得るUTC作成日時。 |
| `started_at` | nullになり得るUTC attempt開始日時。 |
| `completed_at` | nullになり得るUTC完了日時。 |
| `queue_seconds` | 作成から開始までの0以上の秒数。 |
| `duration_seconds` | 開始から完了までの0以上の秒数。 |
| `is_flaky_recovery` | 同じリポジトリと `run_id` で、前のnegative attemptから最初に回復したsuccess attemptだけが `true`。 |
| `url` | サーバーで検証済みのGitHub Actions run / attempt URL、または空文字列。 |

GitHub IDはJavaScriptの安全な整数範囲を越える場合があるため、文字列にします。timestamp fieldは、値がある場合はRFC 3339 UTC文字列、正規化済みの値が欠けている場合は `null` です。`status` の廃止予定は根拠runだけに適用します。収集の `status` と `GET /healthz` は引き続き正式なfieldです。

サーバーがGitHub URLを保持するのは、HTTPSオリジン、リポジトリ、run ID、attempt pathが設定済みpolicyと一致し、認証情報、query、fragmentを含まない場合だけです。組み込みブラウザーも、リンクを表示する前に `run_url_origin` とActions run pathを独立して検証します。fixture IDは合成値なので、fixtureの根拠は常に空の `url` を使います。

### 読み取り専用の根拠境界

収集で要求するのは、上限付きのGitHub Actions run一覧と、上記のattemptメタデータだけです。Pipe Pulseはworkflow log、artifact、job output、リポジトリやworkflowのソースコードを取得せず、workflowのrerun、cancel、dispatch、その他の変更も行いません。

## 実行時設定

| 環境変数 | 意味 | 既定値 |
| --- | --- | --- |
| `PIPE_PULSE_PROFILE` | 閉じた実行プロファイル: `demo` または `personal` | `demo` |
| `PIPE_PULSE_ADDR` | HTTP待受けアドレス | `127.0.0.1:8080` |
| `PIPE_PULSE_CONTAINER` | Composeが管理するコンテナ内部の待受けを示す値 | `false` |
| `PIPE_PULSE_REPOSITORIES` | `personal`専用のカンマ区切り `owner/repo` | `personal`では必須 |
| `GITHUB_TOKEN` | `personal`専用の環境変数トークン | 2つのトークン指定方法から1つだけ必須 |
| `GITHUB_TOKEN_FILE` | `personal`専用の、所有者だけが読めるトークンファイル | 2つのトークン指定方法から1つだけ必須 |
| `PIPE_PULSE_GITHUB_API_URL` | テストまたはGHE向けのGitHub APIベースURL | `https://api.github.com` |
| `PIPE_PULSE_GITHUB_API_VERSION` | GitHub / GHESが受け付けるREST APIバージョン | `2026-03-10` |
| `PIPE_PULSE_GITHUB_WEB_URL` | 外向きrunリンクに許可するHTTPSオリジン | API URLから推定 |
| `PIPE_PULSE_DB_PATH` | `personal`専用の永続SQLiteファイル契約 | `personal`では必須 |
| `PIPE_PULSE_REFRESH_INTERVAL` | 予定するバックグラウンド更新間隔 | `5m` |
| `PIPE_PULSE_REFRESH_JITTER` | 予定する更新時刻の分散幅 | `30s` |
| `PIPE_PULSE_STALE_AFTER` | 予定するlast-known-good上限 | `15m` |
| `PIPE_PULSE_RETENTION_DAYS` | 予定する正規化履歴の保持日数 | `180` |

プロファイルの意味と、永続化・バックグラウンド更新が移行中であることは[運用プロファイル](operating-profiles.md)に記載しています。
