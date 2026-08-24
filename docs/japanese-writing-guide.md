# 日本語表記と日時

この文書は、Pipe PulseのUI、README、導入・運用文書、`demo` fixture、スクリーンショットで使う日本語の表記規則です。利用者が見る文章は日本語を正本とし、code identifier、API field、GitHub由来の値は互換性と保守性のため原文を保ちます。

## 基本方針

- 初見の日本人利用者が、英語文書へ移動しなくても「何が分かるか」「どう試すか」「どこまで安全か」を理解できる文章にします。
- 日本語の文中へ技術用語を残す場合は、最初の出現箇所、tooltip、または近くのhelpで意味と判断方法を説明します。
- 英語の短いポートフォリオ概要は任意です。日本語の段落やUI labelへ無秩序に混ぜず、独立した節にします。
- 英単語を片仮名へ機械的に置き換えません。一般に原綴りで扱う用語は下表へ揃え、周囲を自然な日本語にします。
- API field、環境変数、code symbol、GitHubが返すrepository / workflow / branch / event / conclusionは翻訳しません。必要なら日本語の説明を添えます。
- 未翻訳のmessage key、placeholder、デバッグ用の文言を画面へ出しません。

## 技術用語

| 表記 | 日本語で伝える意味 |
| --- | --- |
| workflow | GitHub Actionsで定義された一連の自動処理 |
| run | workflowが1回triggerされて実行された単位 |
| attempt | 同じrun IDを保った再実行の1回分 |
| eligible run | 指標の計算対象になる、完了済みのsuccessまたは定義済みnegative conclusionのrun |
| flaky recovery | 同じrun IDで、失敗attemptの後に成功attemptが現れた回復。根本原因が解消した証明ではない |
| p50 | sampleの50%がその値以下になるnearest-rank percentile。中央値を見る目安 |
| p95 | sampleの95%がその値以下になるnearest-rank percentile。遅い側を含む状態を見る目安 |
| MTTR | Mean Time To Recovery。failure episode開始から、同じscopeの次のsuccessまでの平均復旧時間 |
| fixture | ネットワークや認証情報なしで同じ状態を再現するための合成テスト・デモデータ |
| observation window | 指標へ使う根拠の観測期間。内部ではUTCの半開区間 `[from, to)` |
| last-known-good | refreshに失敗しても配信できる、最後に成功条件を満たしたsnapshot |
| profile | データ元、認証情報、受信範囲、データのライフサイクルをまとめて閉じる運用モード |
| snapshot | 1回の収集結果と、その計算済み指標をまとめた変更しない値 |
| collection | GitHubまたはfixtureから、対象リポジトリのrunを取得する1回の収集処理 |
| coverage | 設定リポジトリのうち、収集結果を得られた範囲 |
| readiness | 安全に配信できるsnapshotがあるかを示す準備状態。単なるプロセス生存とは別 |

指標の正確な式とgroupingは[指標の定義](metrics.md)を正本とします。UIの短い説明で式を変形したり、flakyを単に「不安定」とだけ表示したりしないでください。

## UIの文章

ナビゲーション、ボタン、ラベル、フォーム、入力検証、エラー、空・読込み中の状態、通知、ダッシュボード、chart、tooltip、help、Runbook表示は自然な日本語にします。

- 操作文は「更新する」「詳細を開く」のように、結果が分かる動詞で書きます。
- エラーは、起きたこと、影響、利用者が次にできることを簡潔に伝えます。
- 空の状態は「0件」だけで終わらせず、絞込みの解除、収集警告、対象runの条件など、確認先を示します。
- スコアには数値だけでなく、日本語の状態名、内訳、根拠となるrunへの導線を付けます。
- 色だけで成功・失敗を区別せず、文字、icon、accessibility nameを併用します。
- `aria-label`、`title`、canvas代替説明、screen reader向けの状態通知も日本語にします。

利用者向けの文言はmessage catalogへ集約し、将来i18nへ移行できる構造にします。v1で英語UIを完成させる必要はありません。

## 日時とtimezone

内部時刻とAPIのinstantはUTCで保持して構いません。利用者向け表示は次に統一します。

- locale: `ja-JP`
- timezone: `Asia/Tokyo`
- 表示上のtimezone名: `JST`

例:

```text
2026年8月24日 19:30:00 JST
```

`2026/08/24 19:30` のようにtimezoneが分からない日時や、相対時刻だけの表示は避けます。相対表現を使う場合も、完全なJST日時を近くに表示するか、accessible name / tooltipから確認できるようにします。

UTCの `2026-08-24T10:30:00Z` は、画面では `2026年8月24日 19:30:00 JST` と表示します。日付をまたぐ境界、月・年をまたぐ境界、null、parse不能値をテストしてください。欠損時刻をUnix epochや現在時刻として表示してはいけません。

## 数値と期間

- 数値は `Intl.NumberFormat("ja-JP")` 相当で桁区切りします。
- 割合は意味に応じた小数桁を固定し、たとえば `93.2%` と表示します。
- 期間は `45秒`、`3分20秒` のように単位を明示します。単位のない数値を表示しません。
- p50 / p95、MTTR、スコアの原値と丸め方はAPI仕様と指標仕様に従います。
- リポジトリ名、branch名、commit SHA、GitHub由来のcaseや記号は変えません。

## 検索と全角文字

日本語入力環境では、ASCII英数字やslashが全角で入力されることがあります。検索用の比較値は、表示値やGitHub由来の原値を変更せず、NFKCなど定義済みの正規化を使います。

少なくとも次を境界テストに含めます。

- 全角英数字、全角space、全角slash、case差
- 前後space、改行、非常に長い入力
- 長いリポジトリ / workflow名、長い日本語警告
- 検索、並べ替え、絞込みを組み合わせた状態とURL復元

## 文書と画像資材

README、導入手順、運用手順、architecture、API、metrics、securityを日本語の正本にします。command、field、literal valueはcopyして使えるよう原文を保ちます。

スクリーンショット、GIF、release用資材、fixtureによる `demo` も日本語UIで作成します。最終UIがマージされる前の英語画面を一時的な資材としてcommitしません。撮影後はdesktop / mobileの文字切れ、JST、実在する認証情報やprivateメタデータの混入、fixtureで外部リンクが出ていないことを確認します。

## レビューチェックリスト

- 日本企業の採用担当者がREADME冒頭だけで製品価値と安全な `demo` 開始方法を説明できる
- 初見の日本人利用者が失敗リポジトリからrun evidenceまで迷わず移動できる
- mobile / desktop、keyboard、screen readerの名称が日本語で理解できる
- 長い日本語、全角入力、改行、入力検証の境界でlayoutや操作が壊れない
- 画面に未翻訳英語やtranslation keyがない。残した技術用語には日本語説明がある
- 日時が `ja-JP` / `Asia/Tokyo` で、`JST`を明示する
- スクリーンショットとGIFが日本語fixture UIで、secretやprivateメタデータを含まない
