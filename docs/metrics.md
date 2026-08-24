# 指標の定義

Pipe Pulseの指標は、スナップショットに含まれるworkflow runを決定的に変換したものです。ダッシュボードは失敗原因を推測せず、重みも隠しません。この文書をv1の計算仕様の正本とします。

用語に不慣れな場合は、先に[日本語表記と日時](japanese-writing-guide.md#技術用語)の短い定義を確認してください。

## 範囲ごとに1回だけ分析する

ダッシュボードは、スナップショット全体に対して1回、各リポジトリに対して1回ずつ `metrics.Analyze` を呼びます。1回の呼び出しが、変更しないrun集合を絞り込み・並べ替えし、集計、スコア内訳、最新eligible attempt、順序付きの根拠run、flaky recoveryの印、MTTR、open failure episode数をまとめて返します。

したがって、同じ範囲のAPI fieldが、別々に再計算された指標subsetから作られることはありません。

`metrics.Calculate` は `Analyze` を呼ぶ互換wrapperであり、別の計算経路を定義しません。

## 対象run（eligibility）

完了し、次のいずれかのconclusionを持つrunだけがeligibleです。

- 成功: `success`
- 失敗側: `failure`、`timed_out`、`cancelled`、`startup_failure`、`stale`、`action_required`

`neutral` または `skipped` で完了したrunと、待機中または実行中のrunは対象外です。対象外runは、分母、percentile sample、flaky recovery検出、MTTR episodeのいずれにも入りません。

GitHubモードは、選択された観測期間に作られたrunを要求します。選べる期間は直前7日、30日、90日で、省略時は90日です。リポジトリごとの一覧は300件を上限にし、その後で上限付きのrerun attemptメタデータを展開します。すべての指標は、取得済みスナップショットに実際に含まれるeligible runだけで計算します。そのため、観測期間、収集上限、生成日時も値を解釈するための根拠です。

## 成功率

```text
success_rate = successful_runs / eligible_runs
```

値は `0..1` の範囲です。eligible runが0件なら、成功率とヘルススコアはどちらも0です。

## Durationとqueueのpercentile

正規化された各eligible runに対して、次を計算します。

```text
duration_seconds = updated_at - run_started_at
queue_seconds    = run_started_at - created_at
```

`run_started_at` または `updated_at` が欠けている場合は、直前のtimestampへfallbackします。その後、0または時系列が逆転したtimestamp pairは、負のdurationにせず0へclampします。上流のtimestamp文字列をparseできない場合は、リポジトリ収集の失敗を `warnings` で明示し、そのデータはスナップショットへ入れません。値は0以上の整数秒です。

Pipe Pulseはnearest-rank percentileを使います。`N` 個のsampleを昇順に並べたとき、percentile `p` の1始まりのrankは次のとおりです。

```text
rank = ceil(p * N)
```

rankは `1..N` にclampし、補間しません。そのためp50とp95は、実際に観測した値のいずれかです。有効なsampleがなければ指標は0です。

## flaky recovery

attemptをリポジトリとGitHub workflow run IDでgroup化し、attempt番号と完了時刻でsortします。同じrun IDで、失敗側のeligible attemptが1件以上あり、その後に成功したeligible attemptがあれば、そのrunはflaky recoveryを1件だけ加算します。

同じcommitで別々にtriggerされたrunはretryとみなしません。GitHubの **Re-run jobs** はrun IDを保ち、`run_attempt` を増やします。Pipe Pulseは、workflow名やcommit SHAの一致から推測せず、このidentityを使います。

group内で、先行する失敗側attemptを初めて回復した成功だけに `is_flaky_recovery: true` を付けます。それ以降のrerunは件数を増やさず、markerも付きません。たとえばfailure → success → failure → successという列は、最初のrecoveryだけを1件として数えます。successの後にnegative attemptがあっても、すでに数えたgroupには影響しません。

スコアで使うリポジトリのflakiness ratioは次のとおりです。

```text
min(flaky_recoveries / negative_runs, 1)
```

`negative_runs` が0ならratioは0です。

## 平均復旧時間（MTTR）

runを、次のfailure episode keyでgroup化します。

```text
repository
  + (workflow_id != 0 ? workflow_id : workflow_name)
  + event
  + head_branch
```

各groupを、完了時刻、run ID、attemptの順で時系列に並べます。failure episodeは、successの後に現れた最初のnegative eligible run、または観測上最初のnegative eligible runから始まり、連続するnegative eligible runを含みます。同じkeyの次のsuccessがepisodeを閉じます。

```text
episode_recovery_seconds = successful_run_time - first_negative_run_time
```

MTTR（Mean Time To Recovery、平均復旧時間）は、スナップショット内で閉じたすべてのepisodeについて、この回復秒数を算術平均したものです。開いたままのfailure episodeに架空の回復時間は割り当てません。`open_failure_episodes` は、open episodeで終わるkey groupの数です。観測したepisodeに後続successが1つもなければ `mttr_seconds` は `null` です。

実装は、episodeのsortと回復時間の両方でrunの完了timestampを使います。同時刻の場合は安定したrun identifierで順序を決め、結果を決定的にします。別のpull request branchやtrigger typeのsuccessが、他groupのfailure episodeを閉じることはありません。

## 最新のeligible状態

`latest_eligible_conclusion` とリポジトリobject直下の `latest_completed_at` は、同じ最新eligible attemptを表します。対象がなければconclusionはnullです。そのattemptに正規化済みの完了時刻がなければtimestampもnullです。

これは指標上の診断情報であり、収集のfreshnessを示すtimestampではありません。`repository_collection` にある同名に近いfieldは、[API仕様](api-contract.md)で定義する、より広い意味を持ちます。

## ヘルススコア

各リポジトリへ、`0..100` の整数スコアを付けます。

```text
success_component = 70 * success_rate
flaky_component   = 20 * (1 - min(flaky_recoveries / negative_runs, 1))
queue_component   = 10 * (1 - min(p95_queue_seconds / 600, 1))

score = round(success_component + flaky_component + queue_component)
```

APIは入力と配点内訳を `score_breakdown` で公開します。

```text
success_points = success_component
flaky_points   = flaky_component
queue_points   = queue_component
negative_runs = count(negative eligible runs)
eligible_runs = count(all eligible runs)
```

3つの配点fieldはJSON numberです。個別には丸めず、合計を計算した後でスコアを丸め、`0..100` にclampします。eligible runが0件なら、`score` と `score_breakdown` 内のすべての数値fieldは0です。

weightの意味は明示的です。

- 成功率: 70%
- rerunの不安定さを示すflaky recovery: 20%
- 最大10分までのp95 queue delay: 10%

p95 queueが10分以上なら、queueの配点は0です。

スナップショット全体のスコアにも、結合したeligible runへ同じ式を適用します。リポジトリスコアの単純平均ではありません。runがほとんどないリポジトリと、run数が多いリポジトリへ同じ重みを与えないためです。

## 指標を変更するとき

計算式、eligible conclusion、grouping key、ordering ruleを変えるPRでは、次を同時に更新します。

1. 計算テストと決定的なfixture
2. この文書
3. fieldまたはnullabilityが変わる場合は `docs/api-contract.md`
4. 影響を受けるダッシュボードlabelと説明

永続化を導入した後、別の計算式で作った過去の値を、比較可能であるかのように黙って表示してはいけません。
