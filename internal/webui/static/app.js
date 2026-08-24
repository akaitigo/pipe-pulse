(function () {
  "use strict";

  // v1 is Japanese-first. Keeping runtime copy in one catalog prevents new UI
  // strings from becoming scattered and leaves a narrow seam for future i18n.
  const messages = Object.freeze({
    translationMissing: "表示文言を取得できません。",
    collectionTimeUnknown: "収集時刻を確認できません",
    collectedJustNow: "たった今、収集しました",
    collectedMinutesAgo: "{count}分前に収集",
    collectedHoursAgo: "{count}時間前に収集",
    collectedDaysAgo: "{count}日前に収集",
    healthNoData: "データなし",
    healthStrong: "良好",
    healthWatch: "要確認",
    healthNeedsAttention: "対応が必要",
    headlineWaiting: "最初の workflow run を待っています。",
    headlineAvailable: "デリバリーの状態を確認できます。",
    summaryNoRepositories: "このスナップショットには、リポジトリも対象となる workflow run もありません。",
    summaryNoRuns: "設定済みの{repositories}件のリポジトリに、対象となる workflow run はまだありません。",
    summaryRuns: "{repositories}件のリポジトリで、集計対象の完了runを{runs}件確認しました。{assessment}",
    summaryStable: "デリバリーは安定しています。",
    summaryWatch: "詳しく確認したい兆候があります。",
    summaryCritical: "失敗がデリバリーを妨げています。",
    latestEligibleRun: "最新の集計対象run",
    latestCompletedRun: "最新の完了run",
    durationNotObserved: "未観測",
    durationSeconds: "{seconds}秒",
    durationMinutes: "{minutes}分",
    durationMinutesSeconds: "{minutes}分 {seconds}秒",
    durationHours: "{hours}時間",
    durationHoursMinutes: "{hours}時間 {minutes}分",
    timeUnknown: "時刻不明",
    jstSuffix: "（JST・日本標準時）",
    dataNotAvailable: "取得不可",
    validationOverallMissing: "スナップショットに必須の全体指標がありません。",
    validationShapeUnexpected: "スナップショットの形式が想定と異なります。",
    apiHTTPError: "ダッシュボード API が HTTP {status} を返しました。",
    requestTimedOut: "リクエストがタイムアウトしました。Pipe Pulse が起動しているか確認してください。",
    apiUnusable: "API から利用可能な応答を受け取れませんでした。",
    refreshInProgress: "ダッシュボードのスナップショットを更新しています。",
    loadInProgress: "ダッシュボードのスナップショットを読み込んでいます。",
    sourceRefreshing: "更新中",
    sourceConnecting: "接続中",
    sourceUnavailable: "利用不可",
    snapshotUnavailable: "ダッシュボードのスナップショットを利用できません。",
    lastGoodVisible: "最後に正常取得したスナップショットを表示しています。",
    refreshFailedStatus: "更新に失敗しました。最後に正常取得したスナップショットを表示しています。",
    snapshotUpdated: "ダッシュボードのスナップショットを更新しました。",
    sourceGitHub: "GitHub（実データ）",
    sourceFixture: "fixture（デモ）",
    sourceMixed: "混在データ",
    sourceUnknown: "不明なデータソース",
    snapshotSource: "データソース: {source}",
    observationRange: "観測範囲: {from} から {to} の直前まで（終了時刻は含みません）。",
    observationDays: "観測期間: 直近{days}日。",
    observationUnavailable: "このAPIバージョンでは観測期間の詳細を確認できません。",
    collectionCap: "リポジトリごとに、一覧から最大{runs}件のrunを収集します。",
    cacheExpiry: "キャッシュ有効期限: {time}。",
    coverageLegacy: "リポジトリの取得範囲は、旧形式のスナップショットから推定しています。",
    overallScoreUnavailable: "全体の健全性スコアは利用できません。対象runがありません。",
    overallScore: "全体の健全性スコア: 100点中{score}点",
    successRateUnavailable: "workflow成功率は利用できません。対象runがありません。",
    successRate: "workflow成功率: {rate}",
    completedRunCount: "集計対象run {count}件",
    warningRateLimited: "{repository}: GitHub APIのレート制限に達したため、収集を完了できませんでした。",
    warningAttemptLimit: "{repository}: attempt の追加取得上限に達したため、一部の証拠のみ表示しています。",
    warningRunCap: "{repository}: 収集上限の{count}件に達したため、一部の証拠のみ表示しています。",
    warningGeneric: "{repository}: 収集中にエラーが発生しました。詳細はサーバーログを確認してください。",
    warningUnknownRepository: "対象リポジトリ",
    repositoryCount: "{count} リポジトリ",
    repositoryCountFiltered: "{shown} / {total} リポジトリ",
    filterResults: "{total}件中{shown}件を表示しています。対応優先度の高い順に並んでいます。",
    unknownRepository: "不明なリポジトリ",
    repositoryOwnerFallback: "所有者不明",
    collectionComplete: "取得完了",
    collectionPartial: "一部取得",
    collectionFailed: "取得失敗",
    collectionFailedHealth: "収集失敗",
    partialData: "一部データ",
    openFailure: "未解決の失敗",
    rowSummaryUnavailable: "リポジトリ{repository}、健全性は{health}",
    rowSummary: "{repository}、{health}、健全性スコア{score}点",
    showEvidence: "{repository}の証拠を表示",
    hideEvidence: "{repository}の証拠を閉じる",
    viewEvidence: "証拠を表示",
    closeEvidence: "証拠を閉じる",
    healthUnavailable: "健全性: {health}",
    healthSummary: "健全性: 100点中{score}点、{health}、成功率{rate}",
    collectionEvidenceNone: "収集した証拠なし",
    metricsUnavailable: "指標を利用できません",
    openEpisodeCount: "未解決エピソード {count}件",
    noEligibleRuns: "対象runなし",
    successShort: "成功率 {rate}",
    runsAria: "run数: 全{total}件、成功{passed}件、失敗{failed}件",
    passedCount: "成功 {count}件",
    failedCount: "失敗 {count}件",
    collectionUnavailable: "収集結果を利用できません",
    eligibleListed: "一覧中の対象run {count}件",
    mttrAria: "MTTR（平均復旧時間）: {duration}、flaky recovery {flaky}件",
    collectionEvidenceUnavailable: "収集した証拠を利用できません",
    flakyRecoveryCount: "flaky recovery {count}件",
    timingNoDataAria: "{kind}: 対象runのデータなし",
    timingNoData: "データなし",
    timingAria: "{kind}の分布: p50 {p50}、p95 {p95}",
    percentilesShort: "p50・p95",
    durationKind: "実行時間",
    queueKind: "待機時間",
    evidenceAria: "{repository}の証拠",
    evidenceReadonly: "読み取り専用の証拠",
    rankingReason: "この順位になった理由",
    latestEvidence: "{label}の日時: {time}",
    collectionFact: "収集状態: {status}",
    listedFact: "一覧取得 {count}件",
    eligibleFact: "対象 {count}件",
    runCapReached: "run収集上限に到達",
    boundedEvidence: "上限付きの証拠",
    partialCollection: "一部のみ収集",
    runLimitReached: "リポジトリに設定されたrun収集上限に達しました。",
    scoreBreakdown: "スコアの内訳",
    scoreUnavailableCollection: "このリポジトリを完全に収集できなかったため、スコアの根拠を利用できません。",
    scoreUnavailableVersion: "このAPIバージョンでは詳細なスコア根拠を利用できません。配点は成功率70点、非flaky率20点、待機時間の健全性10点です。",
    scoreSuccess: "成功率",
    scoreNonFlaky: "非flaky率",
    scoreQueue: "待機時間",
    scoreNegativeRuns: "失敗run",
    scoreMax70: "最大70点",
    scoreMax20: "最大20点",
    scoreMax10: "最大10点",
    scoreObserved: "観測数",
    recentEvidence: "直近のworkflow証拠",
    failuresOnly: "失敗runのみ",
    runsShown: "{count}件のrunを表示しています。",
    failuresShown: "失敗runのみ{count}件を表示しています。",
    noRunEvidence: "対象となるrunの証拠がありません。",
    retryGroup: "{count}回の attempt",
    runGroup: "run {runID}",
    workflowFallback: "workflow",
    attempt: "attempt {attempt}",
    flakyRecovery: "flaky recovery（再試行で復旧）",
    flakyRecoveryTitle: "Flaky recovery: 同じrunで失敗後の再試行に成功した状態",
    factRunID: "run ID",
    factWorkflowID: "workflow ID",
    factCreated: "作成日時",
    factStarted: "開始日時",
    factCompleted: "完了日時",
    factDuration: "実行時間",
    factQueue: "待機時間",
    factEvent: "イベント",
    factBranch: "ブランチ",
    factCommit: "コミット",
    openWorkflowRun: "GitHub で workflow run を開く ↗",
    openWorkflowRunAria: "{workflow}のrunを GitHub で新しいタブに開く",
    syntheticNoLink: "合成runのため外部リンクはありません",
    conclusionSuccess: "成功",
    conclusionFailure: "失敗",
    conclusionTimedOut: "タイムアウト",
    conclusionCancelled: "キャンセル",
    conclusionStartupFailure: "起動失敗",
    conclusionStale: "期限切れ",
    conclusionActionRequired: "対応が必要",
    conclusionUnknown: "不明",
    noCompletedRuns: "完了したworkflow runがありません。",
    pulseDescription: "直近{total}件のworkflow runのうち、成功{passed}件、失敗{failed}件です。",
    pulseAria: "直近{total}件のworkflow runを示すグラフ。成功{passed}件、失敗{failed}件"
  });

  function t(key, variables) {
    const template = Object.prototype.hasOwnProperty.call(messages, key) ? messages[key] : messages.translationMissing;
    return template.replace(/\{([A-Za-z0-9_]+)\}/g, function (_, name) {
      return variables && Object.prototype.hasOwnProperty.call(variables, name) ? String(variables[name]) : "—";
    });
  }

  const actionRunPathPattern = /^\/[A-Za-z0-9][A-Za-z0-9-]*\/[A-Za-z0-9._-]+\/actions\/runs\/[1-9][0-9]*(?:\/attempts\/[1-9][0-9]*)?\/?$/;
  const slowDurationThresholdSeconds = 600;
  const validRepositoryFilters = new Set(["all", "needs-attention", "failures", "flaky", "slow", "no-data"]);
  const validWindowDays = new Set(["7", "30", "90"]);
  const negativeConclusions = new Set(["failure", "timed_out", "cancelled", "startup_failure", "stale", "action_required"]);

  function safeRunURL(value, allowedOrigin) {
    if (typeof value !== "string" || !value || typeof allowedOrigin !== "string" || !allowedOrigin) return null;
    try {
      const allowed = new URL(allowedOrigin);
      const parsed = new URL(value);
      if (
        allowed.protocol !== "https:" ||
        !allowed.hostname ||
        allowed.username ||
        allowed.password ||
        allowed.pathname !== "/" ||
        allowed.search ||
        allowed.hash ||
        parsed.protocol !== "https:" ||
        !parsed.hostname ||
        parsed.username ||
        parsed.password ||
        parsed.search ||
        parsed.hash ||
        parsed.origin !== allowed.origin ||
        !actionRunPathPattern.test(parsed.pathname)
      ) return null;
      return parsed.href;
    } catch (_) {
      return null;
    }
  }

  function workflowRunLink(value, allowedOrigin, source) {
    if (String(source || "").toLowerCase() === "fixture") return null;
    return safeRunURL(value, allowedOrigin);
  }

  function runConclusion(run) {
    return String((run && (run.conclusion || run.status)) || "unknown").toLowerCase();
  }

  function isFailureConclusion(value) {
    return negativeConclusions.has(String(value || "").toLowerCase());
  }

  function normalizeSearchText(value) {
    return String(value || "").normalize("NFKC").trim().toLocaleLowerCase("ja-JP");
  }

  function normalizeSearchQuery(value) {
    return Array.from(normalizeSearchText(value)).slice(0, 120).join("");
  }

  function readViewState(search) {
    const params = new URLSearchParams(String(search || ""));
    const filter = params.get("filter") || "all";
    const windowDays = params.get("window") || "90";
    return {
      filter: validRepositoryFilters.has(filter) ? filter : "all",
      query: normalizeSearchQuery(params.get("q")),
      windowDays: validWindowDays.has(windowDays) ? windowDays : "90"
    };
  }

  function viewStateSearch(view) {
    const params = new URLSearchParams();
    const filter = validRepositoryFilters.has(view && view.filter) ? view.filter : "all";
    const query = normalizeSearchQuery(view && view.query);
    const windowDays = validWindowDays.has(String(view && view.windowDays)) ? String(view.windowDays) : "90";
    if (filter !== "all") params.set("filter", filter);
    if (query) params.set("q", query);
    params.set("window", windowDays);
    return params.toString();
  }

  function repositoryCollectionStatus(repository) {
    const raw = repository && repository._collection && (repository._collection.status || repository._collection.collection_status)
      ? (repository._collection.status || repository._collection.collection_status)
      : repository && repository.collection_status;
    const normalized = String(raw || "complete").toLowerCase();
    return ["complete", "partial", "failed"].includes(normalized) ? normalized : "complete";
  }

  function collectionStatusLabel(status) {
    if (status === "failed") return t("collectionFailed");
    if (status === "partial") return t("collectionPartial");
    return t("collectionComplete");
  }

  function repositoryAttention(repository) {
    const totalRuns = Math.max(0, Math.round(Number(repository && repository.total_runs) || 0));
    const score = Math.min(100, Math.max(0, Math.round(Number(repository && repository.score) || 0)));
    const collectionStatus = repositoryCollectionStatus(repository);
    const runs = Array.isArray(repository && repository.runs) ? repository.runs : [];
    const latestConclusion = String((repository && repository.latest_eligible_conclusion) || "").toLowerCase();
    const failureObserved = Number(repository && repository.failed_runs) > 0 ||
      isFailureConclusion(latestConclusion) || runs.some(function (run) { return isFailureConclusion(runConclusion(run)); });
    const openEpisodes = repository && repository.open_failure_episodes;
    const openFailureCount = Array.isArray(openEpisodes) ? openEpisodes.length : Math.max(0, Number(openEpisodes) || 0);
    const openFailure = openFailureCount > 0;
    const flaky = Number(repository && repository.flaky_recoveries) > 0 ||
      runs.some(function (run) { return Boolean(run && run.is_flaky_recovery); });
    const slow = totalRuns > 0 && Number(repository && repository.p95_duration_seconds) >= slowDurationThresholdSeconds;
    const noData = totalRuns === 0 && collectionStatus === "complete";
    const unscored = noData || Boolean(repository && repository._evidencePlaceholder);
    const criticalScore = totalRuns > 0 && score < 65;
    return {
      collectionStatus: collectionStatus,
      failedCollection: collectionStatus === "failed",
      partialCollection: collectionStatus === "partial",
      openFailure: openFailure,
      openFailureCount: openFailureCount,
      failureObserved: failureObserved,
      flaky: flaky,
      slow: slow,
      noData: noData,
      needsAttention: collectionStatus !== "complete" || openFailure || failureObserved || flaky || slow || criticalScore,
      score: unscored ? 101 : score
    };
  }

  function compareRepositories(left, right) {
    const leftAttention = repositoryAttention(left);
    const rightAttention = repositoryAttention(right);
    const comparisons = [
      Number(rightAttention.failedCollection) - Number(leftAttention.failedCollection),
      Number(rightAttention.openFailure) - Number(leftAttention.openFailure),
      Number(rightAttention.failureObserved) - Number(leftAttention.failureObserved),
      Number(rightAttention.flaky) - Number(leftAttention.flaky),
      leftAttention.score - rightAttention.score
    ];
    for (const comparison of comparisons) {
      if (comparison !== 0) return comparison;
    }
    const byName = normalizeSearchText(left.full_name).localeCompare(normalizeSearchText(right.full_name), "ja-JP");
    if (byName !== 0) return byName;
    return Number(left._sourceIndex || 0) - Number(right._sourceIndex || 0);
  }

  function repositoryMatchesFilter(repository, filter) {
    const attention = repositoryAttention(repository);
    switch (filter) {
    case "needs-attention": return attention.needsAttention;
    case "failures": return attention.failureObserved || attention.openFailure;
    case "flaky": return attention.flaky;
    case "slow": return attention.slow;
    case "no-data": return attention.noData;
    default: return true;
    }
  }

  function filterAndSortRepositories(repositories, filter, query) {
    const needle = normalizeSearchQuery(query);
    return (Array.isArray(repositories) ? repositories : [])
      .filter(function (repository) {
        return repositoryMatchesFilter(repository, filter) &&
          (!needle || normalizeSearchText(repository.full_name).includes(needle));
      })
      .slice()
      .sort(compareRepositories);
  }

  function collectionEntries(snapshot) {
    const repositoryCollection = snapshot && snapshot.repository_collection;
    if (Array.isArray(repositoryCollection)) return repositoryCollection;
    if (repositoryCollection && Array.isArray(repositoryCollection.repositories)) return repositoryCollection.repositories;
    if (repositoryCollection && typeof repositoryCollection === "object") {
      return Object.keys(repositoryCollection).reduce(function (entries, fullName) {
        const entry = repositoryCollection[fullName];
        if (!entry || typeof entry !== "object" || Array.isArray(entry)) return entries;
        entries.push(Object.assign({ full_name: fullName }, entry));
        return entries;
      }, []);
    }
    if (snapshot && snapshot.collection && Array.isArray(snapshot.collection.repositories)) return snapshot.collection.repositories;
    return [];
  }

  function mergeRepositoryEvidence(snapshot) {
    const repositories = (Array.isArray(snapshot && snapshot.repositories) ? snapshot.repositories : []).map(function (repository, index) {
      return Object.assign({}, repository, {
        runs: Array.isArray(repository.runs) ? repository.runs.slice(0, 20) : [],
        _sourceIndex: index
      });
    });
    const byName = new Map(repositories.map(function (repository) { return [String(repository.full_name || ""), repository]; }));
    collectionEntries(snapshot).forEach(function (entry, index) {
      const fullName = String(entry.full_name || entry.repository || entry.name || "");
      if (!fullName) return;
      let repository = byName.get(fullName);
      if (!repository) {
        const eligibleRuns = Math.max(0, Number(firstDefined(entry, ["eligible_runs", "eligible_run_count"], 0)) || 0);
        repository = {
          full_name: fullName,
          score: 0,
          total_runs: eligibleRuns,
          successful_runs: 0,
          failed_runs: 0,
          success_rate: 0,
          p50_duration_seconds: 0,
          p95_duration_seconds: 0,
          p50_queue_seconds: 0,
          p95_queue_seconds: 0,
          flaky_recoveries: 0,
          mttr_seconds: null,
          runs: [],
          _evidencePlaceholder: true,
          _sourceIndex: repositories.length + index
        };
        repositories.push(repository);
        byName.set(fullName, repository);
      }
      repository._collection = Object.assign({}, entry);
      if (!repository.collection_status && (entry.status || entry.collection_status)) {
        repository.collection_status = entry.status || entry.collection_status;
      }
    });
    return repositories;
  }

  function firstDefined(object, keys, fallback) {
    for (const key of keys) {
      if (object && object[key] !== undefined && object[key] !== null) return object[key];
    }
    return fallback;
  }

  function normalizeCollection(snapshot, repositories) {
    const collection = snapshot && snapshot.collection && typeof snapshot.collection === "object" ? snapshot.collection : {};
    const entries = collectionEntries(snapshot);
    const counts = { complete: 0, partial: 0, failed: 0 };
    entries.forEach(function (entry) {
      const status = String(entry.status || "complete").toLowerCase();
      if (Object.prototype.hasOwnProperty.call(counts, status)) counts[status] += 1;
    });
    const configuredFallback = Math.max(entries.length, Array.isArray(repositories) ? repositories.length : 0);
    return {
      structured: Boolean(snapshot && snapshot.collection) || entries.length > 0,
      startedAt: firstDefined(collection, ["started_at", "collection_started_at"], null),
      completedAt: firstDefined(collection, ["completed_at", "collection_completed_at"], snapshot && snapshot.generated_at),
      observationFrom: firstDefined(collection, ["observation_from", "observation_started_at"], null),
      observationTo: firstDefined(collection, ["observation_to", "observation_ended_at"], null),
      observationWindowDays: Math.max(0, Number(firstDefined(collection, ["observation_window_days", "window_days"], 0)) || 0),
      configured: Math.max(0, Number(firstDefined(collection, ["configured_repositories", "configured_repository_count", "repositories_configured", "configured"], configuredFallback)) || 0),
      complete: Math.max(0, Number(firstDefined(collection, ["complete_repositories", "complete_repository_count", "repositories_complete", "complete"], entries.length ? counts.complete : configuredFallback)) || 0),
      partial: Math.max(0, Number(firstDefined(collection, ["partial_repositories", "partial_repository_count", "repositories_partial", "partial"], counts.partial)) || 0),
      failed: Math.max(0, Number(firstDefined(collection, ["failed_repositories", "failed_repository_count", "repositories_failed", "failed"], counts.failed)) || 0),
      maxRuns: Math.max(0, Number(firstDefined(collection, ["max_runs_per_repository", "run_cap_per_repository", "run_limit", "run_cap"], 0)) || 0),
      cacheExpiresAt: firstDefined(collection, ["cache_expires_at"], null)
    };
  }

  function relativeAge(value, nowValue) {
    if (!value) return t("collectionTimeUnknown");
    const timestamp = parseTimestampMilliseconds(value);
    const now = nowValue === undefined ? Date.now() : parseTimestampMilliseconds(nowValue);
    if (timestamp === null || now === null) return t("collectionTimeUnknown");
    const seconds = Math.max(0, Math.floor((now - timestamp) / 1000));
    if (seconds < 60) return t("collectedJustNow");
    if (seconds < 3600) return t("collectedMinutesAgo", { count: Math.floor(seconds / 60) });
    if (seconds < 86400) return t("collectedHoursAgo", { count: Math.floor(seconds / 3600) });
    return t("collectedDaysAgo", { count: Math.floor(seconds / 86400) });
  }

  function groupRunsByRetry(runs) {
    const groups = [];
    const byID = new Map();
    (Array.isArray(runs) ? runs : []).slice(0, 20).forEach(function (run, index) {
      const runID = String(run.run_id || "");
      const key = runID || "legacy-" + index;
      if (!byID.has(key)) {
        const group = { runID: runID, runs: [] };
        byID.set(key, group);
        groups.push(group);
      }
      byID.get(key).runs.push(run);
    });
    groups.forEach(function (group) {
      group.runs.sort(function (left, right) {
        const attemptOrder = Number(left.attempt || 1) - Number(right.attempt || 1);
        if (attemptOrder !== 0) return attemptOrder;
        return new Date(left.completed_at || left.started_at || 0) - new Date(right.completed_at || right.started_at || 0);
      });
    });
    return groups;
  }

  function healthState(score, totalRuns) {
    const runs = Math.max(0, Math.round(Number(totalRuns) || 0));
    if (runs === 0) return { key: "neutral", label: t("healthNoData") };
    const normalized = Math.min(100, Math.max(0, Math.round(Number(score) || 0)));
    if (normalized >= 85) return { key: "stable", label: t("healthStrong") };
    if (normalized >= 65) return { key: "watch", label: t("healthWatch") };
    return { key: "critical", label: t("healthNeedsAttention") };
  }

  function overallHeadline(totalRuns) {
    return Math.max(0, Math.round(Number(totalRuns) || 0)) === 0
      ? t("headlineWaiting")
      : t("headlineAvailable");
  }

  function overallSummary(totalRuns, repositoryCount, healthKey) {
    const runs = Math.max(0, Math.round(Number(totalRuns) || 0));
    const repositories = Math.max(0, Math.round(Number(repositoryCount) || 0));
    if (runs === 0) {
      if (repositories === 0) return t("summaryNoRepositories");
      return t("summaryNoRuns", { repositories: formatInteger(repositories) });
    }
    return t("summaryRuns", {
      runs: formatInteger(runs),
      repositories: formatInteger(repositories),
      assessment: healthKey === "stable" ? t("summaryStable") :
        healthKey === "watch" ? t("summaryWatch") : t("summaryCritical")
    });
  }

  function eligibleP95Median(repositories) {
    const values = (Array.isArray(repositories) ? repositories : [])
      .filter(function (repository) { return Number(repository.total_runs) > 0 && !repository._evidencePlaceholder; })
      .map(function (repository) { return Number(repository.p95_duration_seconds); })
      .filter(Number.isFinite)
      .sort(function (left, right) { return left - right; });
    if (!values.length) return null;
    const midpoint = Math.floor(values.length / 2);
    return values.length % 2 ? values[midpoint] : (values[midpoint - 1] + values[midpoint]) / 2;
  }

  function timingMetric(p50, p95, totalRuns) {
    if (!(Number(totalRuns) > 0)) return { available: false, p50: null, p95: null };
    const p50Value = Number(p50);
    const p95Value = Number(p95);
    if (!Number.isFinite(p50Value) || !Number.isFinite(p95Value)) {
      return { available: false, p50: null, p95: null };
    }
    return { available: true, p50: Math.max(0, p50Value), p95: Math.max(0, p95Value) };
  }

  function runTimestampMilliseconds(run) {
    const value = run && (run.completed_at || run.started_at || run.created_at);
    return parseTimestampMilliseconds(value);
  }

  function repositoryLatestEvidence(repository) {
    if (repository && repository.latest_completed_at) {
      return { label: t("latestEligibleRun"), value: repository.latest_completed_at };
    }
    if (repository && repository._collection && repository._collection.latest_completed_at) {
      return { label: t("latestCompletedRun"), value: repository._collection.latest_completed_at };
    }
    return null;
  }

  function repositoryScoreBreakdown(repository) {
    if (!repository || repository._evidencePlaceholder || repositoryCollectionStatus(repository) === "failed") return null;
    return repository.score_breakdown && typeof repository.score_breakdown === "object"
      ? repository.score_breakdown
      : null;
  }

  function runTimingSeconds(run, startField, endField, valueField) {
    if (!run || !run[startField] || !run[endField]) return null;
    const value = Number(run[valueField]);
    return Number.isFinite(value) && value >= 0 ? value : null;
  }

  // Keep the link policy directly testable without booting a browser or DOM.
  if (typeof module === "object" && module.exports) {
    module.exports = Object.freeze({
      safeRunURL: safeRunURL,
      messages: messages,
      t: t,
      healthState: healthState,
      overallHeadline: overallHeadline,
      overallSummary: overallSummary,
      runConclusion: runConclusion,
      runTimestampMilliseconds: runTimestampMilliseconds,
      repositoryLatestEvidence: repositoryLatestEvidence,
      repositoryScoreBreakdown: repositoryScoreBreakdown,
      runTimingSeconds: runTimingSeconds,
      eligibleP95Median: eligibleP95Median,
      timingMetric: timingMetric,
      workflowRunLink: workflowRunLink,
      readViewState: readViewState,
      viewStateSearch: viewStateSearch,
      repositoryAttention: repositoryAttention,
      compareRepositories: compareRepositories,
      repositoryMatchesFilter: repositoryMatchesFilter,
      filterAndSortRepositories: filterAndSortRepositories,
      mergeRepositoryEvidence: mergeRepositoryEvidence,
      normalizeCollection: normalizeCollection,
      relativeAge: relativeAge,
      groupRunsByRetry: groupRunsByRetry,
      formatDate: formatDate,
      formatInteger: formatInteger,
      localizeClientError: localizeClientError,
      localizeCollectionWarning: localizeCollectionWarning,
      normalizeSearchQuery: normalizeSearchQuery,
      normalizeSearchText: normalizeSearchText,
      parseTimestampMilliseconds: parseTimestampMilliseconds
    });
    return;
  }

  const endpoint = "/api/v1/dashboard";
  const requestTimeoutMilliseconds = 105000;
  const state = {
    snapshot: null,
    snapshotWindowDays: null,
    lastGoodByWindow: new Map(),
    repositories: [],
    resizeTimer: 0,
    freshnessTimer: 0,
    refreshing: false,
    queuedRefresh: false,
    searchComposing: false,
    view: readViewState(window.location.search)
  };

  const elements = {
    loading: document.querySelector("#loading-state"),
    error: document.querySelector("#error-state"),
    errorMessage: document.querySelector("#error-message"),
    dashboard: document.querySelector("#dashboard"),
    retryButton: document.querySelector("#retry-button"),
    refreshButton: document.querySelector("#refresh-button"),
    refreshStatus: document.querySelector("#refresh-status"),
    refreshError: document.querySelector("#refresh-error"),
    refreshErrorMessage: document.querySelector("#refresh-error-message"),
    refreshErrorButton: document.querySelector("#refresh-error-button"),
    emptyRetryButton: document.querySelector("#empty-retry-button"),
    empty: document.querySelector("#empty-state"),
    filterEmpty: document.querySelector("#filter-empty-state"),
    filterEmptyButton: document.querySelector("#filter-empty-button"),
    sourcePill: document.querySelector("#source-pill"),
    demoBanner: document.querySelector("#demo-banner"),
    generatedAt: document.querySelector("#generated-at"),
    snapshotSource: document.querySelector("#snapshot-source"),
    freshnessLabel: document.querySelector("#freshness-label"),
    coverageConfigured: document.querySelector("#coverage-configured"),
    coverageComplete: document.querySelector("#coverage-complete"),
    coveragePartial: document.querySelector("#coverage-partial"),
    coverageFailed: document.querySelector("#coverage-failed"),
    coverageObservation: document.querySelector("#coverage-observation"),
    heroTitle: document.querySelector("#hero-title"),
    heroSummary: document.querySelector("#hero-summary"),
    scoreCard: document.querySelector("#score-card"),
    overallScore: document.querySelector("#overall-score"),
    scoreLabel: document.querySelector("#score-label"),
    overallProgress: document.querySelector("#overall-progress"),
    overallProgressText: document.querySelector("#overall-progress-text"),
    successRate: document.querySelector("#success-rate"),
    successProgress: document.querySelector("#success-progress"),
    successProgressText: document.querySelector("#success-progress-text"),
    successDetail: document.querySelector("#success-detail"),
    p95Duration: document.querySelector("#p95-duration"),
    flakyRecoveries: document.querySelector("#flaky-recoveries"),
    medianMttr: document.querySelector("#median-mttr"),
    warningPanel: document.querySelector("#warning-panel"),
    warningList: document.querySelector("#warning-list"),
    repositoryList: document.querySelector("#repository-list"),
    repositoryCount: document.querySelector("#repository-count"),
    repositorySearch: document.querySelector("#repository-search"),
    repositoryFilter: document.querySelector("#repository-filter"),
    windowDays: document.querySelector("#window-days"),
    clearFiltersButton: document.querySelector("#clear-filters-button"),
    filterResults: document.querySelector("#filter-results"),
    repoTable: document.querySelector(".repo-table"),
    chart: document.querySelector("#pulse-chart"),
    chartEmpty: document.querySelector("#chart-empty"),
    pulseDescription: document.querySelector("#pulse-description")
  };

  function asNumber(value, fallback) {
    const number = Number(value);
    return Number.isFinite(number) ? number : fallback;
  }

  function clamp(value, minimum, maximum) {
    return Math.min(maximum, Math.max(minimum, value));
  }

  function formatPercent(rate) {
    return new Intl.NumberFormat("ja-JP", { style: "percent", maximumFractionDigits: 1 }).format(clamp(asNumber(rate, 0), 0, 1));
  }

  function formatInteger(value) {
    return new Intl.NumberFormat("ja-JP").format(Math.max(0, Math.round(asNumber(value, 0))));
  }

  function formatDuration(seconds) {
    if (seconds === null || seconds === undefined || !Number.isFinite(Number(seconds))) return t("durationNotObserved");
    const total = Math.max(0, Math.round(Number(seconds)));
    if (total < 60) return t("durationSeconds", { seconds: formatInteger(total) });
    if (total < 3600) {
      const minutes = Math.floor(total / 60);
      const remaining = total % 60;
      return remaining
        ? t("durationMinutesSeconds", { minutes: formatInteger(minutes), seconds: formatInteger(remaining) })
        : t("durationMinutes", { minutes: formatInteger(minutes) });
    }
    const hours = Math.floor(total / 3600);
    const minutes = Math.floor((total % 3600) / 60);
    return minutes
      ? t("durationHoursMinutes", { hours: formatInteger(hours), minutes: formatInteger(minutes) })
      : t("durationHours", { hours: formatInteger(hours) });
  }

  function parseTimestampMilliseconds(value) {
    if (value === null || value === undefined || value === "") return null;
    if (typeof value === "string" && !/(?:Z|[+-][0-9]{2}:[0-9]{2})$/i.test(value)) return null;
    const milliseconds = new Date(value).getTime();
    return Number.isFinite(milliseconds) ? milliseconds : null;
  }

  function formatDate(value) {
    const milliseconds = parseTimestampMilliseconds(value);
    if (milliseconds === null) return t("timeUnknown");
    return new Intl.DateTimeFormat("ja-JP", {
      year: "numeric",
      month: "2-digit",
      day: "2-digit",
      weekday: "short",
      hour: "2-digit",
      minute: "2-digit",
      second: "2-digit",
      hourCycle: "h23",
      timeZone: "Asia/Tokyo"
    }).format(new Date(milliseconds)) + t("jstSuffix");
  }

  function median(values) {
    const sorted = values.filter(Number.isFinite).sort(function (a, b) { return a - b; });
    if (!sorted.length) return null;
    const midpoint = Math.floor(sorted.length / 2);
    return sorted.length % 2 ? sorted[midpoint] : (sorted[midpoint - 1] + sorted[midpoint]) / 2;
  }

  function initials(fullName) {
    const parts = String(fullName || "?").split("/").filter(Boolean);
    const repo = parts[parts.length - 1] || "?";
    return repo.split(/[-_.]/).filter(Boolean).slice(0, 2).map(function (part) { return part.charAt(0); }).join("").slice(0, 2) || "?";
  }

  function setText(element, value) {
    element.textContent = value;
  }

  function el(tag, className, text) {
    const node = document.createElement(tag);
    if (className) node.className = className;
    if (text !== undefined) node.textContent = text;
    return node;
  }

  function validateSnapshot(payload) {
    if (!payload || typeof payload !== "object" || !payload.overall || typeof payload.overall !== "object") {
      throw new Error(t("validationOverallMissing"));
    }
    if (!Array.isArray(payload.repositories) || !Array.isArray(payload.warnings)) {
      throw new Error(t("validationShapeUnexpected"));
    }
    return payload;
  }

  function dashboardEndpoint() {
    const query = new URLSearchParams({ window_days: state.view.windowDays });
    return endpoint + "?" + query.toString();
  }

  function writeViewURL(historyMode) {
    const search = viewStateSearch(state.view);
    const next = window.location.pathname + (search ? "?" + search : "") + window.location.hash;
    const current = window.location.pathname + window.location.search + window.location.hash;
    if (next === current) return;
    if (historyMode === "push") window.history.pushState(null, "", next);
    else window.history.replaceState(null, "", next);
  }

  function activateLastGoodWindow(windowDays) {
    window.clearTimeout(state.freshnessTimer);
    const snapshot = state.lastGoodByWindow.get(windowDays) || null;
    state.snapshot = snapshot;
    state.snapshotWindowDays = snapshot ? windowDays : null;
    state.repositories = snapshot ? mergeRepositoryEvidence(snapshot) : [];
  }

  async function fetchSnapshot() {
    const requestedWindowDays = state.view.windowDays;
    if (state.snapshotWindowDays !== requestedWindowDays) {
      activateLastGoodWindow(requestedWindowDays);
      if (state.snapshot) render(state.snapshot);
    }
    if (state.refreshing) {
      state.queuedRefresh = true;
      showLoading();
      return;
    }
    showLoading();
    const controller = new AbortController();
    const timeout = window.setTimeout(function () { controller.abort(); }, requestTimeoutMilliseconds);
    try {
      const response = await fetch(dashboardEndpoint(), {
        headers: { Accept: "application/json" },
        cache: "no-store",
        signal: controller.signal
      });
      if (!response.ok) throw new Error(t("apiHTTPError", { status: response.status }));
      const payload = validateSnapshot(await response.json());
      state.lastGoodByWindow.set(requestedWindowDays, payload);
      if (state.view.windowDays === requestedWindowDays) {
        state.snapshot = payload;
        state.snapshotWindowDays = requestedWindowDays;
        state.repositories = mergeRepositoryEvidence(payload);
        render(payload);
      }
    } catch (error) {
      const message = error && error.name === "AbortError"
        ? t("requestTimedOut")
        : localizeClientError(error);
      if (state.view.windowDays === requestedWindowDays) {
        if (state.snapshot && state.snapshotWindowDays === requestedWindowDays) showRefreshError(message);
        else showError(message);
      }
    } finally {
      window.clearTimeout(timeout);
      state.refreshing = false;
      elements.refreshButton.disabled = false;
      elements.refreshErrorButton.disabled = false;
      elements.windowDays.disabled = false;
      elements.dashboard.setAttribute("aria-busy", "false");
      if (state.queuedRefresh || state.view.windowDays !== requestedWindowDays) {
        state.queuedRefresh = false;
        window.setTimeout(fetchSnapshot, 0);
      }
    }
  }

  function showLoading() {
    state.refreshing = true;
    elements.refreshButton.disabled = true;
    elements.refreshErrorButton.disabled = true;
    elements.windowDays.disabled = true;
    setText(elements.refreshStatus, state.snapshot ? t("refreshInProgress") : t("loadInProgress"));
    if (state.snapshot) {
      elements.loading.hidden = true;
      elements.error.hidden = true;
      elements.dashboard.hidden = false;
      elements.dashboard.setAttribute("aria-busy", "true");
      setText(elements.sourcePill, t("sourceRefreshing"));
      elements.sourcePill.className = "source-pill source-pill--loading";
      return;
    }
    elements.loading.hidden = false;
    elements.loading.setAttribute("aria-busy", "true");
    elements.error.hidden = true;
    elements.dashboard.hidden = true;
    elements.retryButton.disabled = true;
    elements.emptyRetryButton.disabled = true;
    setText(elements.sourcePill, t("sourceConnecting"));
    elements.sourcePill.className = "source-pill source-pill--loading";
  }

  function localizeClientError(error) {
    const message = error && typeof error.message === "string" ? error.message : "";
    return /[ぁ-んァ-ヶ一-龠]/u.test(message) ? message : t("apiUnusable");
  }

  function showError(message) {
    elements.loading.hidden = true;
    elements.loading.setAttribute("aria-busy", "false");
    elements.dashboard.hidden = true;
    elements.error.hidden = false;
    elements.retryButton.disabled = false;
    elements.emptyRetryButton.disabled = false;
    elements.refreshButton.disabled = false;
    setText(elements.errorMessage, message);
    setText(elements.sourcePill, t("sourceUnavailable"));
    elements.sourcePill.className = "source-pill";
    setText(elements.refreshStatus, t("snapshotUnavailable"));
  }

  function showRefreshError(message) {
    elements.loading.hidden = true;
    elements.error.hidden = true;
    elements.dashboard.hidden = false;
    elements.refreshError.hidden = false;
    setText(elements.refreshErrorMessage, message + " " + t("lastGoodVisible"));
    setText(elements.refreshStatus, t("refreshFailedStatus"));
    renderSource(state.snapshot.source, state.snapshot.generated_at);
  }

  function render(snapshot) {
    elements.loading.hidden = true;
    elements.loading.setAttribute("aria-busy", "false");
    elements.error.hidden = true;
    elements.refreshError.hidden = true;
    elements.dashboard.hidden = false;
    elements.retryButton.disabled = false;
    elements.emptyRetryButton.disabled = false;

    elements.refreshButton.disabled = false;
    elements.dashboard.setAttribute("aria-busy", "false");

    renderSource(snapshot.source, snapshot.generated_at);
    renderCoverage(snapshot, state.repositories);
    renderOverall(snapshot.overall, state.repositories);
    renderWarnings(snapshot.warnings);
    renderRepositories();
    drawPulse(state.repositories);
    setText(elements.refreshStatus, t("snapshotUpdated"));
  }

  function renderSource(source, generatedAt) {
    const normalizedSource = ["github", "fixture", "mixed"].includes(source) ? source : "unknown";
    const sourceLabels = {
      github: t("sourceGitHub"),
      fixture: t("sourceFixture"),
      mixed: t("sourceMixed"),
      unknown: t("sourceUnknown")
    };
    setText(elements.sourcePill, sourceLabels[normalizedSource]);
    elements.sourcePill.className = "source-pill source-pill--" + normalizedSource;
    setText(elements.generatedAt, formatDate(generatedAt));
    elements.generatedAt.dateTime = generatedAt || "";
    setText(elements.snapshotSource, t("snapshotSource", { source: sourceLabels[normalizedSource] }));
    elements.demoBanner.hidden = normalizedSource !== "fixture";
  }

  function renderCoverage(snapshot, repositories) {
    const collection = normalizeCollection(snapshot, repositories);
    setText(elements.coverageConfigured, formatInteger(collection.configured));
    setText(elements.coverageComplete, formatInteger(collection.complete));
    setText(elements.coveragePartial, formatInteger(collection.partial));
    setText(elements.coverageFailed, formatInteger(collection.failed));
    setText(elements.freshnessLabel, relativeAge(collection.completedAt));
    scheduleFreshnessUpdate();

    const notes = [];
    if (collection.observationFrom && collection.observationTo) {
      notes.push(t("observationRange", {
        from: formatDate(collection.observationFrom),
        to: formatDate(collection.observationTo)
      }));
    } else if (collection.observationWindowDays > 0) {
      notes.push(t("observationDays", { days: formatInteger(collection.observationWindowDays) }));
    } else {
      notes.push(t("observationUnavailable"));
    }
    if (collection.maxRuns > 0) notes.push(t("collectionCap", { runs: formatInteger(collection.maxRuns) }));
    if (collection.cacheExpiresAt) notes.push(t("cacheExpiry", { time: formatDate(collection.cacheExpiresAt) }));
    if (!collection.structured) notes.push(t("coverageLegacy"));
    setText(elements.coverageObservation, notes.join(" "));
  }

  function scheduleFreshnessUpdate() {
    window.clearTimeout(state.freshnessTimer);
    state.freshnessTimer = window.setTimeout(function updateFreshness() {
      if (!state.snapshot) return;
      const collection = normalizeCollection(state.snapshot, state.repositories);
      setText(elements.freshnessLabel, relativeAge(collection.completedAt));
      state.freshnessTimer = window.setTimeout(updateFreshness, 60000);
    }, 60000);
  }

  function renderOverall(overall, repositories) {
    const score = clamp(Math.round(asNumber(overall.score, 0)), 0, 100);
    const successRate = clamp(asNumber(overall.success_rate, 0), 0, 1);
    const totalRuns = Math.max(0, Math.round(asNumber(overall.total_runs, 0)));
    const repoHealth = healthState(score, totalRuns);
    const p95Median = eligibleP95Median(repositories);
    const mttrMedian = median(repositories.map(function (repo) { return repo.mttr_seconds === null ? NaN : asNumber(repo.mttr_seconds, NaN); }));

    setText(elements.overallScore, repoHealth.key === "neutral" ? "—" : score);
    setText(elements.scoreLabel, repoHealth.label);
    elements.scoreCard.className = "score-card health--" + repoHealth.key;
    elements.overallProgress.value = score;
    setText(elements.overallProgressText, score + "%");
    elements.overallProgress.setAttribute("aria-label", repoHealth.key === "neutral"
      ? t("overallScoreUnavailable")
      : t("overallScore", { score: formatInteger(score) }));

    setText(elements.successRate, repoHealth.key === "neutral" ? t("healthNoData") : formatPercent(successRate));
    elements.successProgress.value = successRate * 100;
    setText(elements.successProgressText, Math.round(successRate * 100) + "%");
    elements.successProgress.setAttribute("aria-label", repoHealth.key === "neutral"
      ? t("successRateUnavailable")
      : t("successRate", { rate: formatPercent(successRate) }));
    setText(elements.successDetail, t("completedRunCount", { count: formatInteger(totalRuns) }));
    setText(elements.p95Duration, p95Median === null ? t("healthNoData") : formatDuration(p95Median));
    setText(elements.flakyRecoveries, formatInteger(overall.flaky_recoveries));
    setText(elements.medianMttr, mttrMedian === null ? t("durationNotObserved") : formatDuration(mttrMedian));

    const repositoryCount = repositories.length;
    setText(elements.heroTitle, overallHeadline(totalRuns));
    setText(elements.heroSummary, overallSummary(totalRuns, repositoryCount, repoHealth.key));
  }

  function renderWarnings(warnings) {
    elements.warningList.replaceChildren();
    elements.warningPanel.hidden = warnings.length === 0;
    warnings.forEach(function (warning) {
      elements.warningList.appendChild(el("li", "", localizeCollectionWarning(warning)));
    });
  }

  function localizeCollectionWarning(value, fallbackRepository) {
    const raw = String(value || "");
    const separator = raw.indexOf(":");
    const repository = separator > 0 ? raw.slice(0, separator).trim() : String(fallbackRepository || t("warningUnknownRepository"));
    const reason = separator > 0 ? raw.slice(separator + 1).trim() : raw;
    if (/rate limit/i.test(reason)) return t("warningRateLimited", { repository: repository });
    if (/attempt request limit/i.test(reason)) return t("warningAttemptLimit", { repository: repository });
    const capMatch = reason.match(/(?:reached the |limit[^0-9]*)([0-9]+)(?:-run)?/i);
    if (/run repository limit|run collection limit|collection reached/i.test(reason)) {
      return t("warningRunCap", { repository: repository, count: capMatch ? formatInteger(capMatch[1]) : "—" });
    }
    return t("warningGeneric", { repository: repository });
  }

  function renderRepositories() {
    elements.repositoryList.replaceChildren();
    const total = state.repositories.length;
    const repositories = filterAndSortRepositories(state.repositories, state.view.filter, state.view.query);
    const shown = repositories.length;
    setText(elements.repositoryCount, shown === total
      ? t("repositoryCount", { count: formatInteger(total) })
      : t("repositoryCountFiltered", { shown: formatInteger(shown), total: formatInteger(total) }));
    setText(elements.filterResults, t("filterResults", { shown: formatInteger(shown), total: formatInteger(total) }));
    elements.repoTable.hidden = total === 0 || shown === 0;
    elements.empty.hidden = total !== 0;
    elements.filterEmpty.hidden = total === 0 || shown !== 0;

    repositories.forEach(function (repository, index) {
      elements.repositoryList.appendChild(repositoryRow(
        repository,
        state.snapshot.run_url_origin,
        state.snapshot.source,
        index
      ));
    });
  }

  function repositoryRow(repository, runURLOrigin, source, index) {
    const fullName = String(repository.full_name || t("unknownRepository"));
    const nameParts = fullName.split("/");
    const repositoryName = nameParts.pop() || fullName;
    const owner = nameParts.join("/") || t("repositoryOwnerFallback");
    const score = clamp(Math.round(asNumber(repository.score, 0)), 0, 100);
    const totalRuns = Math.max(0, Math.round(asNumber(repository.total_runs, 0)));
    const attention = repositoryAttention(repository);
    const collectionStatus = attention.collectionStatus;
    let repoHealth = healthState(score, totalRuns);
    if (collectionStatus === "failed") repoHealth = { key: "unavailable", label: t("collectionFailedHealth") };
    else if (repository._evidencePlaceholder) repoHealth = { key: "partial", label: t("partialData") };
    else if (attention.openFailure) repoHealth = { key: "critical", label: t("openFailure") };
    const healthUnavailable = ["neutral", "unavailable", "partial"].includes(repoHealth.key);
    const failedRuns = Math.max(0, Math.round(asNumber(repository.failed_runs, 0)));
    const successfulRuns = Math.max(0, Math.round(asNumber(repository.successful_runs, 0)));
    const detailID = "repository-detail-" + String(repository._sourceIndex === undefined ? index : repository._sourceIndex).replace(/[^0-9]/g, "");

    const row = el("article", "repo-row repo-row--" + collectionStatus + (attention.openFailure ? " repo-row--open-failure" : ""));
    row.setAttribute("role", "rowgroup");
    const main = el("div", "repo-row-main");
    main.setAttribute("role", "row");
    main.setAttribute("aria-label", healthUnavailable
      ? t("rowSummaryUnavailable", { repository: fullName, health: repoHealth.label })
      : t("rowSummary", { repository: fullName, health: repoHealth.label, score: formatInteger(score) }));

    const nameCell = el("div", "repo-cell repo-cell--name");
    nameCell.setAttribute("role", "cell");
    const toggle = el("button", "repo-toggle");
    toggle.type = "button";
    toggle.setAttribute("aria-expanded", "false");
    toggle.setAttribute("aria-controls", detailID);
    toggle.setAttribute("aria-label", t("showEvidence", { repository: fullName }));
    toggle.appendChild(el("span", "repo-initials", initials(fullName)));
    const nameCopy = el("span", "repo-name-copy");
    nameCopy.appendChild(el("strong", "", repositoryName));
    const nameMeta = el("small");
    nameMeta.append(document.createTextNode(owner + " · "));
    nameMeta.appendChild(el("span", "collection-label collection-label--" + collectionStatus, collectionStatusLabel(collectionStatus)));
    nameCopy.appendChild(nameMeta);
    toggle.appendChild(nameCopy);
    toggle.appendChild(el("span", "repo-toggle-label", t("viewEvidence")));
    toggle.appendChild(el("span", "repo-chevron", "+"));
    nameCell.appendChild(toggle);

    const healthCell = el("div", "repo-cell repo-cell--health health-cell");
    healthCell.setAttribute("role", "cell");
    healthCell.setAttribute("aria-label", healthUnavailable
      ? t("healthUnavailable", { health: repoHealth.label })
      : t("healthSummary", { score: formatInteger(score), health: repoHealth.label, rate: formatPercent(repository.success_rate) }));
    healthCell.appendChild(el("span", "score-badge score-badge--" + repoHealth.key,
      healthUnavailable ? "—" : score));
    const healthCopy = el("span", "health-copy");
    healthCopy.appendChild(el("strong", "", repoHealth.label));
    const healthDetail = collectionStatus === "failed"
      ? t("collectionEvidenceNone")
      : repository._evidencePlaceholder
        ? t("metricsUnavailable")
      : attention.openFailure
        ? t("openEpisodeCount", { count: formatInteger(attention.openFailureCount) })
        : repoHealth.key === "neutral" ? t("noEligibleRuns") : t("successShort", { rate: formatPercent(repository.success_rate) });
    healthCopy.appendChild(el("small", "", healthDetail));
    healthCell.appendChild(healthCopy);

    const runsCell = el("div", "repo-cell repo-cell--runs run-count");
    runsCell.setAttribute("role", "cell");
    runsCell.setAttribute("aria-label", t("runsAria", {
      total: formatInteger(totalRuns),
      passed: formatInteger(successfulRuns),
      failed: formatInteger(failedRuns)
    }));
    runsCell.appendChild(el("strong", "", collectionStatus === "failed" ? "—" : formatInteger(totalRuns)));
    const runBreakdown = el("small");
    if (collectionStatus === "failed") {
      runBreakdown.textContent = t("collectionUnavailable");
    } else if (repository._evidencePlaceholder) {
      runBreakdown.textContent = t("eligibleListed", { count: formatInteger(totalRuns) });
    } else {
      runBreakdown.append(document.createTextNode(t("passedCount", { count: formatInteger(successfulRuns) }) + "・"));
      runBreakdown.appendChild(el("span", failedRuns ? "failures" : "", t("failedCount", { count: formatInteger(failedRuns) })));
    }
    runsCell.appendChild(runBreakdown);

    const timingRuns = collectionStatus === "failed" || repository._evidencePlaceholder ? 0 : totalRuns;
    const durationCell = timingCell("duration", repository.p50_duration_seconds, repository.p95_duration_seconds, timingRuns);
    const queueCell = timingCell("queue", repository.p50_queue_seconds, repository.p95_queue_seconds, timingRuns);

    const mttrCell = el("div", "repo-cell repo-cell--mttr timing");
    mttrCell.setAttribute("role", "cell");
    mttrCell.setAttribute("aria-label", t("mttrAria", {
      duration: formatDuration(repository.mttr_seconds),
      flaky: formatInteger(repository.flaky_recoveries)
    }));
    mttrCell.appendChild(el("strong", "", collectionStatus === "failed" || repository._evidencePlaceholder ? t("healthNoData") : formatDuration(repository.mttr_seconds)));
    mttrCell.appendChild(el("small", "", collectionStatus === "failed" || repository._evidencePlaceholder
      ? t("collectionEvidenceUnavailable")
      : t("flakyRecoveryCount", { count: formatInteger(repository.flaky_recoveries) })));

    main.append(nameCell, healthCell, runsCell, durationCell, queueCell, mttrCell);
    const detail = repositoryDetail(repository, detailID, runURLOrigin, source, fullName);
    row.append(main, detail);

    toggle.addEventListener("click", function () {
      const expanded = toggle.getAttribute("aria-expanded") === "true";
      toggle.setAttribute("aria-expanded", String(!expanded));
      toggle.setAttribute("aria-label", expanded
        ? t("showEvidence", { repository: fullName })
        : t("hideEvidence", { repository: fullName }));
      detail.hidden = expanded;
      setText(toggle.querySelector(".repo-toggle-label"), expanded ? t("viewEvidence") : t("closeEvidence"));
      setText(toggle.querySelector(".repo-chevron"), expanded ? "+" : "−");
    });
    detail.addEventListener("keydown", function (event) {
      if (event.key === "Escape" && !detail.hidden) {
        detail.hidden = true;
        toggle.setAttribute("aria-expanded", "false");
        toggle.setAttribute("aria-label", t("showEvidence", { repository: fullName }));
        setText(toggle.querySelector(".repo-toggle-label"), t("viewEvidence"));
        setText(toggle.querySelector(".repo-chevron"), "+");
        toggle.focus();
      }
    });
    return row;
  }

  function timingCell(kind, p50, p95, totalRuns) {
    const cell = el("div", "repo-cell repo-cell--" + kind + " timing");
    cell.setAttribute("role", "cell");
    const metric = timingMetric(p50, p95, totalRuns);
    const kindLabel = kind === "queue" ? t("queueKind") : t("durationKind");
    if (!metric.available) {
      cell.setAttribute("aria-label", t("timingNoDataAria", { kind: kindLabel }));
      cell.appendChild(el("strong", "", t("timingNoData")));
      cell.appendChild(el("small", "", t("noEligibleRuns")));
      return cell;
    }
    cell.setAttribute("aria-label", t("timingAria", {
      kind: kindLabel,
      p50: formatDuration(metric.p50),
      p95: formatDuration(metric.p95)
    }));
    cell.appendChild(el("strong", "", formatDuration(metric.p50) + " / " + formatDuration(metric.p95)));
    cell.appendChild(el("small", "", t("percentilesShort")));
    return cell;
  }

  function repositoryDetail(repository, detailID, runURLOrigin, source, fullName) {
    const detailRow = el("div", "repo-detail-row");
    detailRow.setAttribute("role", "row");
    detailRow.hidden = true;
    const detail = el("section", "repo-detail");
    detail.id = detailID;
    detail.setAttribute("role", "cell");
    detail.setAttribute("aria-colspan", "6");
    detail.setAttribute("aria-label", t("evidenceAria", { repository: fullName }));

    const heading = el("div", "repo-detail-heading");
    const headingCopy = el("div");
    headingCopy.appendChild(el("p", "eyebrow", t("evidenceReadonly")));
    headingCopy.appendChild(el("h3", "", t("rankingReason")));
    heading.appendChild(headingCopy);
    const latest = repositoryLatestEvidence(repository);
    if (latest) heading.appendChild(el("p", "detail-latest", t("latestEvidence", {
      label: latest.label,
      time: formatDate(latest.value)
    })));
    detail.appendChild(heading);

    const collection = repository._collection || {};
    const collectionFacts = [];
    const listedRuns = firstDefined(collection, ["listed_runs", "listed_run_count"], null);
    const eligibleRuns = firstDefined(collection, ["eligible_runs", "eligible_run_count"], null);
    if (Object.keys(collection).length) collectionFacts.push(t("collectionFact", { status: collectionStatusLabel(repositoryCollectionStatus(repository)) }));
    if (listedRuns !== null) collectionFacts.push(t("listedFact", { count: formatInteger(listedRuns) }));
    if (eligibleRuns !== null) collectionFacts.push(t("eligibleFact", { count: formatInteger(eligibleRuns) }));
    if (collection.truncated) collectionFacts.push(t("runCapReached"));
    if (collectionFacts.length) detail.appendChild(el("p", "detail-coverage", collectionFacts.join(" · ")));
    if (collection.warning || collection.truncated) {
      const evidenceWarning = el("div", "evidence-warning");
      evidenceWarning.appendChild(el("strong", "", collection.truncated ? t("boundedEvidence") : t("partialCollection")));
      evidenceWarning.appendChild(el("p", "", collection.warning
        ? localizeCollectionWarning(collection.warning, fullName)
        : t("runLimitReached")));
      detail.appendChild(evidenceWarning);
    }

    detail.appendChild(scoreBreakdown(repository));
    detail.appendChild(runEvidence(repository.runs, runURLOrigin, source, detailID));
    detailRow.appendChild(detail);
    return detailRow;
  }

  function scoreBreakdown(repository) {
    const section = el("section", "score-breakdown");
    section.appendChild(el("h4", "", t("scoreBreakdown")));
    const breakdown = repositoryScoreBreakdown(repository);
    if (!breakdown) {
      const unavailable = repository._evidencePlaceholder || repositoryCollectionStatus(repository) === "failed"
        ? t("scoreUnavailableCollection")
        : t("scoreUnavailableVersion");
      section.appendChild(el("p", "breakdown-unavailable", unavailable));
      return section;
    }
    const grid = el("dl", "breakdown-grid");
    [
      [t("scoreSuccess"), firstDefined(breakdown, ["success_points", "success_component", "success_score"], 0), t("scoreMax70")],
      [t("scoreNonFlaky"), firstDefined(breakdown, ["flaky_points", "flaky_component", "flaky_score"], 0), t("scoreMax20")],
      [t("scoreQueue"), firstDefined(breakdown, ["queue_points", "queue_component", "queue_score"], 0), t("scoreMax10")],
      [t("scoreNegativeRuns"), firstDefined(breakdown, ["negative_runs"], 0), t("scoreObserved")]
    ].forEach(function (metric) {
      const item = el("div");
      item.appendChild(el("dt", "", metric[0]));
      item.appendChild(el("dd", "", formatScorePart(metric[1])));
      item.appendChild(el("small", "", metric[2]));
      grid.appendChild(item);
    });
    section.appendChild(grid);
    return section;
  }

  function formatScorePart(value) {
    const number = Number(value);
    if (!Number.isFinite(number)) return "—";
    return Number.isInteger(number) ? String(number) : number.toFixed(1);
  }

  function runEvidence(runs, runURLOrigin, source, detailID) {
    const section = el("section", "run-evidence");
    const heading = el("div", "run-evidence-heading");
    heading.appendChild(el("h4", "", t("recentEvidence")));
    const recentRuns = Array.isArray(runs) ? runs.slice(0, 20) : [];
    const control = el("label", "failure-only-control");
    const checkbox = el("input");
    checkbox.type = "checkbox";
    checkbox.id = detailID + "-failures";
    control.htmlFor = checkbox.id;
    control.append(checkbox, document.createTextNode(" " + t("failuresOnly")));
    heading.appendChild(control);
    section.appendChild(heading);

    const status = el("p", "run-filter-status sr-only", t("runsShown", { count: formatInteger(recentRuns.length) }));
    status.setAttribute("role", "status");
    status.setAttribute("aria-live", "polite");
    section.appendChild(status);
    const list = el("div", "run-groups");
    if (!recentRuns.length) {
      list.appendChild(el("p", "no-runs", t("noRunEvidence")));
      checkbox.disabled = true;
      section.appendChild(list);
      return section;
    }

    groupRunsByRetry(recentRuns).forEach(function (group) {
      list.appendChild(retryGroup(group, runURLOrigin, source));
    });
    section.appendChild(list);
    checkbox.addEventListener("change", function () {
      let visible = 0;
      list.querySelectorAll(".evidence-run").forEach(function (run) {
        const hidden = checkbox.checked && run.dataset.failure !== "true";
        run.hidden = hidden;
        if (!hidden) visible += 1;
      });
      list.querySelectorAll(".retry-group").forEach(function (group) {
        group.hidden = !Array.from(group.querySelectorAll(".evidence-run")).some(function (run) { return !run.hidden; });
      });
      setText(status, checkbox.checked
        ? t("failuresShown", { count: formatInteger(visible) })
        : t("runsShown", { count: formatInteger(visible) }));
    });
    return section;
  }

  function retryGroup(group, runURLOrigin, source) {
    const container = el("section", "retry-group");
    if (group.runID || group.runs.length > 1) {
      const label = group.runs.length > 1
        ? t("retryGroup", { count: formatInteger(group.runs.length) })
        : t("runGroup", { runID: group.runID });
      container.appendChild(el("h5", "", label));
    }
    group.runs.forEach(function (run) {
      container.appendChild(evidenceRun(run, runURLOrigin, source));
    });
    return container;
  }

  function evidenceRun(run, runURLOrigin, source) {
    const conclusion = runConclusion(run);
    const failure = isFailureConclusion(conclusion);
    const type = failure ? "failure" : conclusion === "success" ? "success" : "unknown";
    const article = el("article", "evidence-run evidence-run--" + type);
    article.dataset.failure = String(failure);
    const header = el("div", "evidence-run-header");
    header.appendChild(el("span", "run-status run-status--" + type, conclusionLabel(conclusion)));
    header.appendChild(el("strong", "", String(run.workflow_name || run.workflow || t("workflowFallback"))));
    if (Number(run.attempt) > 0) header.appendChild(el("span", "attempt-badge", t("attempt", { attempt: formatInteger(run.attempt) })));
    if (run.is_flaky_recovery) {
      const recovery = el("span", "recovery-badge", t("flakyRecovery"));
      recovery.title = t("flakyRecoveryTitle");
      header.appendChild(recovery);
    }
    article.appendChild(header);

    const facts = el("dl", "run-facts");
    if (run.run_id) appendFact(facts, t("factRunID"), String(run.run_id));
    if (run.workflow_id) appendFact(facts, t("factWorkflowID"), String(run.workflow_id));
    if (run.created_at) appendFact(facts, t("factCreated"), formatDate(run.created_at));
    if (run.started_at) appendFact(facts, t("factStarted"), formatDate(run.started_at));
    if (run.completed_at) appendFact(facts, t("factCompleted"), formatDate(run.completed_at));
    if (!run.created_at && !run.started_at && !run.completed_at) appendFact(facts, t("factCompleted"), t("timeUnknown"));
    const durationSeconds = runTimingSeconds(run, "started_at", "completed_at", "duration_seconds");
    const queueSeconds = runTimingSeconds(run, "created_at", "started_at", "queue_seconds");
    appendFact(facts, t("factDuration"), durationSeconds === null ? t("dataNotAvailable") : formatDuration(durationSeconds));
    appendFact(facts, t("factQueue"), queueSeconds === null ? t("dataNotAvailable") : formatDuration(queueSeconds));
    if (run.event) appendFact(facts, t("factEvent"), String(run.event));
    if (run.head_branch || run.branch) appendFact(facts, t("factBranch"), String(run.head_branch || run.branch));
    if (run.head_sha || run.short_sha || run.sha) appendFact(facts, t("factCommit"), String(run.head_sha || run.short_sha || run.sha).slice(0, 12));
    article.appendChild(facts);

    const evidenceSource = run.source || source;
    const url = workflowRunLink(run.url || run.html_url, runURLOrigin, evidenceSource);
    if (url) {
      const link = el("a", "run-link", t("openWorkflowRun"));
      link.href = url;
      link.target = "_blank";
      link.rel = "noopener noreferrer";
      link.setAttribute("aria-label", t("openWorkflowRunAria", {
        workflow: String(run.workflow_name || run.workflow || t("workflowFallback"))
      }));
      article.appendChild(link);
    } else if (String(evidenceSource).toLowerCase() === "fixture") {
      article.appendChild(el("p", "synthetic-link-note", t("syntheticNoLink")));
    }
    return article;
  }

  function appendFact(list, label, value) {
    const item = el("div");
    item.appendChild(el("dt", "", label));
    item.appendChild(el("dd", "", value));
    list.appendChild(item);
  }

  function conclusionLabel(conclusion) {
    const labels = {
      success: t("conclusionSuccess"),
      failure: t("conclusionFailure"),
      timed_out: t("conclusionTimedOut"),
      cancelled: t("conclusionCancelled"),
      startup_failure: t("conclusionStartupFailure"),
      stale: t("conclusionStale"),
      action_required: t("conclusionActionRequired")
    };
    return labels[conclusion] || t("conclusionUnknown");
  }

  function collectRuns(repositories) {
    const runs = [];
    repositories.forEach(function (repository) {
      (Array.isArray(repository.runs) ? repository.runs : []).forEach(function (run) {
        const timestamp = runTimestampMilliseconds(run);
        if (timestamp === null) return;
        runs.push({
          name: String(run.workflow_name || t("workflowFallback")),
          repository: String(repository.full_name || t("unknownRepository")),
          status: runConclusion(run),
          duration: Math.max(0, asNumber(run.duration_seconds, 0)),
          time: timestamp
        });
      });
    });
    return runs.sort(function (a, b) { return a.time - b.time; }).slice(-36);
  }

  function drawPulse(repositories) {
    const canvas = elements.chart;
    const context = canvas.getContext("2d");
    if (!context) return;
    const runs = collectRuns(repositories);
    const rect = canvas.getBoundingClientRect();
    const ratio = Math.min(window.devicePixelRatio || 1, 2);
    const width = Math.max(300, Math.round(rect.width || canvas.parentElement.clientWidth));
    const height = 230;
    canvas.width = Math.round(width * ratio);
    canvas.height = Math.round(height * ratio);
    context.scale(ratio, ratio);
    context.clearRect(0, 0, width, height);

    elements.chartEmpty.hidden = runs.length !== 0;
    if (!runs.length) {
      setText(elements.pulseDescription, t("noCompletedRuns"));
      return;
    }

    const passed = runs.filter(function (run) { return run.status === "success"; }).length;
    const failed = runs.length - passed;
    setText(elements.pulseDescription, t("pulseDescription", {
      total: formatInteger(runs.length),
      passed: formatInteger(passed),
      failed: formatInteger(failed)
    }));
    canvas.setAttribute("aria-label", t("pulseAria", {
      total: formatInteger(runs.length),
      passed: formatInteger(passed),
      failed: formatInteger(failed)
    }));

    const padding = 18;
    const baseline = height * 0.55;
    const usableWidth = width - padding * 2;
    const step = runs.length === 1 ? usableWidth : usableWidth / (runs.length - 1);
    const maxDuration = Math.max.apply(null, runs.map(function (run) { return run.duration; }).concat([1]));

    context.lineWidth = 1;
    context.strokeStyle = "rgba(154, 199, 180, 0.10)";
    for (let line = 1; line <= 4; line += 1) {
      const y = (height / 5) * line;
      context.beginPath();
      context.moveTo(0, y + 0.5);
      context.lineTo(width, y + 0.5);
      context.stroke();
    }

    const gradient = context.createLinearGradient(0, 0, width, 0);
    gradient.addColorStop(0, "rgba(81, 230, 165, 0.35)");
    gradient.addColorStop(0.65, "#51e6a5");
    gradient.addColorStop(1, "#91f7c6");
    context.lineWidth = 2;
    context.lineJoin = "round";
    context.lineCap = "round";
    context.strokeStyle = gradient;
    context.shadowColor = "rgba(81, 230, 165, 0.38)";
    context.shadowBlur = 10;
    context.beginPath();
    context.moveTo(padding, baseline);

    runs.forEach(function (run, index) {
      const x = padding + index * step;
      const intensity = 24 + (run.duration / maxDuration) * 55;
      const direction = index % 2 ? 1 : -1;
      context.lineTo(Math.max(padding, x - Math.min(step * 0.35, 8)), baseline);
      context.lineTo(x, baseline + direction * intensity * (run.status === "success" ? 0.62 : 1));
      context.lineTo(Math.min(width - padding, x + Math.min(step * 0.35, 8)), baseline);
    });
    context.lineTo(width - padding, baseline);
    context.stroke();
    context.shadowBlur = 0;

    runs.forEach(function (run, index) {
      if (run.status === "success") return;
      const x = padding + index * step;
      const intensity = 24 + (run.duration / maxDuration) * 55;
      const direction = index % 2 ? 1 : -1;
      const shoulder = Math.min(step * 0.35, 8);
      context.beginPath();
      context.moveTo(Math.max(padding, x - shoulder), baseline);
      context.lineTo(x, baseline + direction * intensity);
      context.lineTo(Math.min(width - padding, x + shoulder), baseline);
      context.strokeStyle = "#ff6f70";
      context.lineWidth = 2.2;
      context.shadowColor = "rgba(255, 111, 112, 0.42)";
      context.shadowBlur = 9;
      context.stroke();
      context.shadowBlur = 0;
    });

    runs.forEach(function (run, index) {
      const x = padding + index * step;
      context.beginPath();
      context.arc(x, baseline, run.status === "success" ? 3 : 4, 0, Math.PI * 2);
      context.fillStyle = run.status === "success" ? "#51e6a5" : "#ff6f70";
      context.fill();
      if (run.status !== "success") {
        context.beginPath();
        context.arc(x, baseline, 8, 0, Math.PI * 2);
        context.strokeStyle = "rgba(255, 111, 112, 0.28)";
        context.lineWidth = 1;
        context.stroke();
      }
    });
  }

  function scheduleChartRedraw() {
    window.clearTimeout(state.resizeTimer);
    state.resizeTimer = window.setTimeout(function () {
      if (state.snapshot && !elements.dashboard.hidden) drawPulse(state.repositories);
    }, 120);
  }

  function syncViewControls() {
    elements.repositorySearch.value = state.view.query;
    elements.repositoryFilter.value = state.view.filter;
    elements.windowDays.value = state.view.windowDays;
  }

  function updateRepositoryView(historyMode) {
    writeViewURL(historyMode);
    if (state.snapshot) renderRepositories();
  }

  function updateRepositorySearch() {
    state.view.query = normalizeSearchQuery(elements.repositorySearch.value);
    if (elements.repositorySearch.value !== state.view.query) elements.repositorySearch.value = state.view.query;
    updateRepositoryView("replace");
  }

  elements.repositorySearch.addEventListener("compositionstart", function () {
    state.searchComposing = true;
  });
  elements.repositorySearch.addEventListener("compositionend", function () {
    state.searchComposing = false;
    updateRepositorySearch();
  });
  elements.repositorySearch.addEventListener("input", function (event) {
    if (state.searchComposing || event.isComposing) return;
    updateRepositorySearch();
  });
  elements.repositoryFilter.addEventListener("change", function () {
    state.view.filter = validRepositoryFilters.has(elements.repositoryFilter.value)
      ? elements.repositoryFilter.value
      : "all";
    updateRepositoryView("push");
  });
  elements.windowDays.addEventListener("change", function () {
    state.view.windowDays = validWindowDays.has(elements.windowDays.value) ? elements.windowDays.value : "90";
    writeViewURL("push");
    fetchSnapshot();
  });
  elements.clearFiltersButton.addEventListener("click", function () {
    state.view.filter = "all";
    state.view.query = "";
    syncViewControls();
    updateRepositoryView("push");
    elements.repositorySearch.focus();
  });
  elements.filterEmptyButton.addEventListener("click", function () {
    state.view.filter = "all";
    state.view.query = "";
    syncViewControls();
    updateRepositoryView("push");
    elements.repositorySearch.focus();
  });
  elements.refreshButton.addEventListener("click", fetchSnapshot);
  elements.refreshErrorButton.addEventListener("click", fetchSnapshot);
  elements.retryButton.addEventListener("click", fetchSnapshot);
  elements.emptyRetryButton.addEventListener("click", fetchSnapshot);
  window.addEventListener("resize", scheduleChartRedraw, { passive: true });
  window.addEventListener("popstate", function () {
    const previousWindow = state.view.windowDays;
    state.view = readViewState(window.location.search);
    syncViewControls();
    if (state.view.windowDays !== previousWindow) fetchSnapshot();
    else if (state.snapshot) renderRepositories();
  });
  syncViewControls();
  writeViewURL("replace");
  fetchSnapshot();
}());
