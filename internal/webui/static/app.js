(function () {
  "use strict";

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

  function readViewState(search) {
    const params = new URLSearchParams(String(search || ""));
    const filter = params.get("filter") || "all";
    const windowDays = params.get("window") || "90";
    return {
      filter: validRepositoryFilters.has(filter) ? filter : "all",
      query: String(params.get("q") || "").trim().slice(0, 120),
      windowDays: validWindowDays.has(windowDays) ? windowDays : "90"
    };
  }

  function viewStateSearch(view) {
    const params = new URLSearchParams();
    const filter = validRepositoryFilters.has(view && view.filter) ? view.filter : "all";
    const query = String((view && view.query) || "").trim().slice(0, 120);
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
    const byName = String(left.full_name || "").localeCompare(String(right.full_name || ""));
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
    const needle = String(query || "").trim().toLocaleLowerCase();
    return (Array.isArray(repositories) ? repositories : [])
      .filter(function (repository) {
        return repositoryMatchesFilter(repository, filter) &&
          (!needle || String(repository.full_name || "").toLocaleLowerCase().includes(needle));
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
      if (!repository.latest_completed_at && entry.latest_completed_at) repository.latest_completed_at = entry.latest_completed_at;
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
    if (!value) return "Unknown collection time";
    const timestamp = new Date(value).getTime();
    const now = nowValue === undefined ? Date.now() : new Date(nowValue).getTime();
    if (!Number.isFinite(timestamp) || !Number.isFinite(now)) return "Unknown collection time";
    const seconds = Math.max(0, Math.floor((now - timestamp) / 1000));
    if (seconds < 60) return "Collected just now";
    if (seconds < 3600) return "Collected " + Math.floor(seconds / 60) + "m ago";
    if (seconds < 86400) return "Collected " + Math.floor(seconds / 3600) + "h ago";
    return "Collected " + Math.floor(seconds / 86400) + "d ago";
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
    if (runs === 0) return { key: "neutral", label: "No data" };
    const normalized = Math.min(100, Math.max(0, Math.round(Number(score) || 0)));
    if (normalized >= 85) return { key: "stable", label: "Strong" };
    if (normalized >= 65) return { key: "watch", label: "Watch" };
    return { key: "critical", label: "Needs attention" };
  }

  function overallHeadline(totalRuns) {
    return Math.max(0, Math.round(Number(totalRuns) || 0)) === 0
      ? "Waiting for the first workflow pulse."
      : "Your delivery system has a pulse.";
  }

  function overallSummary(totalRuns, repositoryCount, healthKey) {
    const runs = Math.max(0, Math.round(Number(totalRuns) || 0));
    const repositories = Math.max(0, Math.round(Number(repositoryCount) || 0));
    if (runs === 0) {
      if (repositories === 0) return "No repositories or eligible workflow runs are available in this snapshot.";
      return "No eligible workflow runs are available across " + repositories.toLocaleString() + " configured " +
        (repositories === 1 ? "repository" : "repositories") + " yet.";
    }
    return runs.toLocaleString() + " completed " + (runs === 1 ? "run" : "runs") + " across " +
      repositories.toLocaleString() + " " + (repositories === 1 ? "repository" : "repositories") + ". " +
      (healthKey === "stable" ? "Delivery is moving with a steady rhythm." :
        healthKey === "watch" ? "A few signals deserve a closer look." : "Failures are disrupting the delivery rhythm.");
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
    if (!value) return null;
    const date = new Date(value);
    return Number.isNaN(date.getTime()) ? null : date.getTime();
  }

  // Keep the link policy directly testable without booting a browser or DOM.
  if (typeof module === "object" && module.exports) {
    module.exports = Object.freeze({
      safeRunURL: safeRunURL,
      healthState: healthState,
      overallHeadline: overallHeadline,
      overallSummary: overallSummary,
      runConclusion: runConclusion,
      runTimestampMilliseconds: runTimestampMilliseconds,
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
      groupRunsByRetry: groupRunsByRetry
    });
    return;
  }

  const endpoint = "/api/v1/dashboard";
  const requestTimeoutMilliseconds = 105000;
  const state = {
    snapshot: null,
    repositories: [],
    resizeTimer: 0,
    refreshing: false,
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

  function plural(count, singular, pluralForm) {
    return count === 1 ? singular : (pluralForm || singular + "s");
  }

  function formatPercent(rate) {
    return new Intl.NumberFormat(undefined, { style: "percent", maximumFractionDigits: 1 }).format(clamp(asNumber(rate, 0), 0, 1));
  }

  function formatInteger(value) {
    return new Intl.NumberFormat().format(Math.max(0, Math.round(asNumber(value, 0))));
  }

  function formatDuration(seconds) {
    if (seconds === null || seconds === undefined || !Number.isFinite(Number(seconds))) return "Not observed";
    const total = Math.max(0, Math.round(Number(seconds)));
    if (total < 60) return total + "s";
    if (total < 3600) {
      const minutes = Math.floor(total / 60);
      const remaining = total % 60;
      return remaining ? minutes + "m " + remaining + "s" : minutes + "m";
    }
    const hours = Math.floor(total / 3600);
    const minutes = Math.floor((total % 3600) / 60);
    return minutes ? hours + "h " + minutes + "m" : hours + "h";
  }

  function formatDate(value) {
    if (!value) return "Unknown time";
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return "Unknown time";
    return new Intl.DateTimeFormat(undefined, {
      dateStyle: "medium",
      timeStyle: "short"
    }).format(date);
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
      throw new Error("The snapshot is missing required overall metrics.");
    }
    if (!Array.isArray(payload.repositories) || !Array.isArray(payload.warnings)) {
      throw new Error("The snapshot has an unexpected shape.");
    }
    return payload;
  }

  function dashboardEndpoint() {
    const query = new URLSearchParams({ window_days: state.view.windowDays });
    return endpoint + "?" + query.toString();
  }

  function writeViewURL() {
    const search = viewStateSearch(state.view);
    const next = window.location.pathname + (search ? "?" + search : "") + window.location.hash;
    window.history.replaceState(null, "", next);
  }

  async function fetchSnapshot() {
    if (state.refreshing) return;
    showLoading();
    const controller = new AbortController();
    const timeout = window.setTimeout(function () { controller.abort(); }, requestTimeoutMilliseconds);
    try {
      const response = await fetch(dashboardEndpoint(), {
        headers: { Accept: "application/json" },
        cache: "no-store",
        signal: controller.signal
      });
      if (!response.ok) throw new Error("Dashboard API returned HTTP " + response.status + ".");
      const payload = validateSnapshot(await response.json());
      state.snapshot = payload;
      state.repositories = mergeRepositoryEvidence(payload);
      render(payload);
    } catch (error) {
      const message = error && error.name === "AbortError"
        ? "The request timed out. Check that Pipe Pulse is still running."
        : (error && error.message ? error.message : "The API did not return a usable response.");
      if (state.snapshot) showRefreshError(message);
      else showError(message);
    } finally {
      window.clearTimeout(timeout);
      state.refreshing = false;
      elements.refreshButton.disabled = false;
      elements.refreshErrorButton.disabled = false;
      elements.windowDays.disabled = false;
      elements.dashboard.setAttribute("aria-busy", "false");
    }
  }

  function showLoading() {
    state.refreshing = true;
    elements.refreshButton.disabled = true;
    elements.refreshErrorButton.disabled = true;
    elements.windowDays.disabled = true;
    setText(elements.refreshStatus, state.snapshot ? "Refreshing dashboard snapshot." : "Loading dashboard snapshot.");
    if (state.snapshot) {
      elements.loading.hidden = true;
      elements.error.hidden = true;
      elements.dashboard.hidden = false;
      elements.dashboard.setAttribute("aria-busy", "true");
      setText(elements.sourcePill, "Refreshing");
      elements.sourcePill.className = "source-pill source-pill--loading";
      return;
    }
    elements.loading.hidden = false;
    elements.loading.setAttribute("aria-busy", "true");
    elements.error.hidden = true;
    elements.dashboard.hidden = true;
    elements.retryButton.disabled = true;
    elements.emptyRetryButton.disabled = true;
    setText(elements.sourcePill, "Connecting");
    elements.sourcePill.className = "source-pill source-pill--loading";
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
    setText(elements.sourcePill, "Unavailable");
    elements.sourcePill.className = "source-pill";
    setText(elements.refreshStatus, "Dashboard snapshot unavailable.");
  }

  function showRefreshError(message) {
    elements.loading.hidden = true;
    elements.error.hidden = true;
    elements.dashboard.hidden = false;
    elements.refreshError.hidden = false;
    setText(elements.refreshErrorMessage, message + " The last complete snapshot remains visible.");
    setText(elements.refreshStatus, "Refresh failed. The last complete snapshot remains visible.");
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
    setText(elements.refreshStatus, "Dashboard snapshot updated.");
  }

  function renderSource(source, generatedAt) {
    const normalizedSource = ["github", "fixture", "mixed"].includes(source) ? source : "unknown";
    const sourceLabels = { github: "GitHub live", fixture: "Demo fixture", mixed: "Mixed source", unknown: "Unknown source" };
    setText(elements.sourcePill, sourceLabels[normalizedSource]);
    elements.sourcePill.className = "source-pill source-pill--" + normalizedSource;
    setText(elements.generatedAt, formatDate(generatedAt));
    elements.generatedAt.dateTime = generatedAt || "";
    setText(elements.snapshotSource, "Source: " + sourceLabels[normalizedSource]);
    elements.demoBanner.hidden = normalizedSource !== "fixture";
  }

  function renderCoverage(snapshot, repositories) {
    const collection = normalizeCollection(snapshot, repositories);
    setText(elements.coverageConfigured, formatInteger(collection.configured));
    setText(elements.coverageComplete, formatInteger(collection.complete));
    setText(elements.coveragePartial, formatInteger(collection.partial));
    setText(elements.coverageFailed, formatInteger(collection.failed));
    setText(elements.freshnessLabel, relativeAge(collection.completedAt));

    const notes = [];
    if (collection.observationFrom && collection.observationTo) {
      notes.push("Observed " + formatDate(collection.observationFrom) + " to " + formatDate(collection.observationTo) + ".");
    } else if (collection.observationWindowDays > 0) {
      notes.push("Observation window: last " + formatInteger(collection.observationWindowDays) + " days.");
    } else {
      notes.push("Observation window details are unavailable in this API version.");
    }
    if (collection.maxRuns > 0) notes.push("Collection is capped at " + formatInteger(collection.maxRuns) + " listed runs per repository.");
    if (collection.cacheExpiresAt) notes.push("Cache refreshes after " + formatDate(collection.cacheExpiresAt) + ".");
    if (!collection.structured) notes.push("Repository coverage is inferred from the legacy snapshot.");
    setText(elements.coverageObservation, notes.join(" "));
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
      ? "Overall health score unavailable: no eligible runs"
      : "Overall health score: " + score + " out of 100");

    setText(elements.successRate, repoHealth.key === "neutral" ? "No data" : formatPercent(successRate));
    elements.successProgress.value = successRate * 100;
    setText(elements.successProgressText, Math.round(successRate * 100) + "%");
    elements.successProgress.setAttribute("aria-label", repoHealth.key === "neutral"
      ? "Workflow success rate unavailable: no eligible runs"
      : "Workflow success rate: " + formatPercent(successRate));
    setText(elements.successDetail, formatInteger(totalRuns) + " completed " + plural(totalRuns, "run"));
    setText(elements.p95Duration, p95Median === null ? "No data" : formatDuration(p95Median));
    setText(elements.flakyRecoveries, formatInteger(overall.flaky_recoveries));
    setText(elements.medianMttr, mttrMedian === null ? "Not observed" : formatDuration(mttrMedian));

    const repositoryCount = repositories.length;
    setText(elements.heroTitle, overallHeadline(totalRuns));
    setText(elements.heroSummary, overallSummary(totalRuns, repositoryCount, repoHealth.key));
  }

  function renderWarnings(warnings) {
    elements.warningList.replaceChildren();
    elements.warningPanel.hidden = warnings.length === 0;
    warnings.forEach(function (warning) {
      elements.warningList.appendChild(el("li", "", String(warning)));
    });
  }

  function renderRepositories() {
    elements.repositoryList.replaceChildren();
    const total = state.repositories.length;
    const repositories = filterAndSortRepositories(state.repositories, state.view.filter, state.view.query);
    const shown = repositories.length;
    setText(elements.repositoryCount, shown === total
      ? formatInteger(total) + " " + plural(total, "repository", "repositories")
      : formatInteger(shown) + " of " + formatInteger(total) + " repositories");
    setText(elements.filterResults, shown + " of " + total + " repositories shown, ordered by attention first.");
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
    const fullName = String(repository.full_name || "Unknown repository");
    const nameParts = fullName.split("/");
    const repositoryName = nameParts.pop() || fullName;
    const owner = nameParts.join("/") || "Repository";
    const score = clamp(Math.round(asNumber(repository.score, 0)), 0, 100);
    const totalRuns = Math.max(0, Math.round(asNumber(repository.total_runs, 0)));
    const attention = repositoryAttention(repository);
    const collectionStatus = attention.collectionStatus;
    let repoHealth = healthState(score, totalRuns);
    if (collectionStatus === "failed") repoHealth = { key: "unavailable", label: "Collection failed" };
    else if (repository._evidencePlaceholder) repoHealth = { key: "partial", label: "Partial data" };
    else if (attention.openFailure) repoHealth = { key: "critical", label: "Open failure" };
    const healthUnavailable = ["neutral", "unavailable", "partial"].includes(repoHealth.key);
    const failedRuns = Math.max(0, Math.round(asNumber(repository.failed_runs, 0)));
    const successfulRuns = Math.max(0, Math.round(asNumber(repository.successful_runs, 0)));
    const detailID = "repository-detail-" + String(repository._sourceIndex === undefined ? index : repository._sourceIndex).replace(/[^0-9]/g, "");

    const row = el("article", "repo-row repo-row--" + collectionStatus + (attention.openFailure ? " repo-row--open-failure" : ""));
    row.setAttribute("role", "rowgroup");
    const main = el("div", "repo-row-main");
    main.setAttribute("role", "row");
    main.setAttribute("aria-label", fullName + (healthUnavailable
      ? ", " + repoHealth.label
      : ", " + repoHealth.label + (collectionStatus === "failed" ? "" : ", health score " + score)));

    const nameCell = el("div", "repo-cell repo-cell--name");
    nameCell.setAttribute("role", "cell");
    const toggle = el("button", "repo-toggle");
    toggle.type = "button";
    toggle.setAttribute("aria-expanded", "false");
    toggle.setAttribute("aria-controls", detailID);
    toggle.setAttribute("aria-label", "Show evidence for " + fullName);
    toggle.appendChild(el("span", "repo-initials", initials(fullName)));
    const nameCopy = el("span", "repo-name-copy");
    nameCopy.appendChild(el("strong", "", repositoryName));
    const nameMeta = el("small");
    nameMeta.append(document.createTextNode(owner + " · "));
    nameMeta.appendChild(el("span", "collection-label collection-label--" + collectionStatus, collectionStatus));
    nameCopy.appendChild(nameMeta);
    toggle.appendChild(nameCopy);
    toggle.appendChild(el("span", "repo-toggle-label", "View evidence"));
    toggle.appendChild(el("span", "repo-chevron", "+"));
    nameCell.appendChild(toggle);

    const healthCell = el("div", "repo-cell repo-cell--health health-cell");
    healthCell.setAttribute("role", "cell");
    healthCell.setAttribute("aria-label", healthUnavailable
      ? "Health: " + repoHealth.label
      : "Health: " + score + " out of 100, " + repoHealth.label + ", " + formatPercent(repository.success_rate) + " success rate");
    healthCell.appendChild(el("span", "score-badge score-badge--" + repoHealth.key,
      healthUnavailable ? "—" : score));
    const healthCopy = el("span", "health-copy");
    healthCopy.appendChild(el("strong", "", repoHealth.label));
    const healthDetail = collectionStatus === "failed"
      ? "No collection evidence"
      : repository._evidencePlaceholder
        ? "Metrics unavailable"
      : attention.openFailure
        ? formatInteger(attention.openFailureCount) + " open " + plural(attention.openFailureCount, "episode")
        : repoHealth.key === "neutral" ? "No eligible runs" : formatPercent(repository.success_rate) + " success";
    healthCopy.appendChild(el("small", "", healthDetail));
    healthCell.appendChild(healthCopy);

    const runsCell = el("div", "repo-cell repo-cell--runs run-count");
    runsCell.setAttribute("role", "cell");
    runsCell.setAttribute("aria-label", "Runs: " + totalRuns + " total, " + successfulRuns + " passed, " + failedRuns + " failed");
    runsCell.appendChild(el("strong", "", collectionStatus === "failed" ? "—" : formatInteger(totalRuns)));
    const runBreakdown = el("small");
    if (collectionStatus === "failed") {
      runBreakdown.textContent = "Collection unavailable";
    } else if (repository._evidencePlaceholder) {
      runBreakdown.textContent = formatInteger(totalRuns) + " eligible listed";
    } else {
      runBreakdown.append(document.createTextNode(formatInteger(successfulRuns) + " passed · "));
      runBreakdown.appendChild(el("span", failedRuns ? "failures" : "", formatInteger(failedRuns) + " failed"));
    }
    runsCell.appendChild(runBreakdown);

    const timingRuns = collectionStatus === "failed" || repository._evidencePlaceholder ? 0 : totalRuns;
    const durationCell = timingCell("duration", repository.p50_duration_seconds, repository.p95_duration_seconds, timingRuns);
    const queueCell = timingCell("queue", repository.p50_queue_seconds, repository.p95_queue_seconds, timingRuns);

    const mttrCell = el("div", "repo-cell repo-cell--mttr timing");
    mttrCell.setAttribute("role", "cell");
    mttrCell.setAttribute("aria-label", "Mean time to recovery: " + formatDuration(repository.mttr_seconds) + ", " + formatInteger(repository.flaky_recoveries) + " flaky recoveries");
    mttrCell.appendChild(el("strong", "", collectionStatus === "failed" || repository._evidencePlaceholder ? "No data" : formatDuration(repository.mttr_seconds)));
    mttrCell.appendChild(el("small", "", collectionStatus === "failed" || repository._evidencePlaceholder
      ? "Collection evidence unavailable"
      : formatInteger(repository.flaky_recoveries) + " flaky " + plural(asNumber(repository.flaky_recoveries, 0), "recovery", "recoveries")));

    main.append(nameCell, healthCell, runsCell, durationCell, queueCell, mttrCell);
    const detail = repositoryDetail(repository, detailID, runURLOrigin, source, fullName);
    row.append(main, detail);

    toggle.addEventListener("click", function () {
      const expanded = toggle.getAttribute("aria-expanded") === "true";
      toggle.setAttribute("aria-expanded", String(!expanded));
      toggle.setAttribute("aria-label", (expanded ? "Show" : "Hide") + " evidence for " + fullName);
      detail.hidden = expanded;
      setText(toggle.querySelector(".repo-toggle-label"), expanded ? "View evidence" : "Hide evidence");
      setText(toggle.querySelector(".repo-chevron"), expanded ? "+" : "−");
    });
    detail.addEventListener("keydown", function (event) {
      if (event.key === "Escape" && !detail.hidden) {
        detail.hidden = true;
        toggle.setAttribute("aria-expanded", "false");
        toggle.setAttribute("aria-label", "Show evidence for " + fullName);
        setText(toggle.querySelector(".repo-toggle-label"), "View evidence");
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
    if (!metric.available) {
      cell.setAttribute("aria-label", kind + ": no eligible run data");
      cell.appendChild(el("strong", "", "No data"));
      cell.appendChild(el("small", "", "No eligible runs"));
      return cell;
    }
    cell.setAttribute("aria-label", kind + ": p50 " + formatDuration(metric.p50) + ", p95 " + formatDuration(metric.p95));
    cell.appendChild(el("strong", "", formatDuration(metric.p50) + " / " + formatDuration(metric.p95)));
    cell.appendChild(el("small", "", "p50 · p95"));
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
    detail.setAttribute("aria-label", "Evidence for " + fullName);

    const heading = el("div", "repo-detail-heading");
    const headingCopy = el("div");
    headingCopy.appendChild(el("p", "eyebrow", "Read-only evidence"));
    headingCopy.appendChild(el("h3", "", "Why this repository is ranked here"));
    heading.appendChild(headingCopy);
    const latest = repository.latest_completed_at || (repository._collection && repository._collection.latest_completed_at);
    if (latest) heading.appendChild(el("p", "detail-latest", "Latest eligible run " + formatDate(latest)));
    detail.appendChild(heading);

    const collection = repository._collection || {};
    const collectionFacts = [];
    const listedRuns = firstDefined(collection, ["listed_runs", "listed_run_count"], null);
    const eligibleRuns = firstDefined(collection, ["eligible_runs", "eligible_run_count"], null);
    if (Object.keys(collection).length) collectionFacts.push("Collection " + repositoryCollectionStatus(repository));
    if (listedRuns !== null) collectionFacts.push(formatInteger(listedRuns) + " listed");
    if (eligibleRuns !== null) collectionFacts.push(formatInteger(eligibleRuns) + " eligible");
    if (collection.truncated) collectionFacts.push("run cap reached");
    if (collectionFacts.length) detail.appendChild(el("p", "detail-coverage", collectionFacts.join(" · ")));
    if (collection.warning || collection.truncated) {
      const evidenceWarning = el("div", "evidence-warning");
      evidenceWarning.appendChild(el("strong", "", collection.truncated ? "Bounded evidence" : "Partial collection"));
      evidenceWarning.appendChild(el("p", "", collection.warning || "The repository reached the configured run collection limit."));
      detail.appendChild(evidenceWarning);
    }

    detail.appendChild(scoreBreakdown(repository));
    detail.appendChild(runEvidence(repository.runs, runURLOrigin, source, detailID));
    detailRow.appendChild(detail);
    return detailRow;
  }

  function scoreBreakdown(repository) {
    const section = el("section", "score-breakdown");
    section.appendChild(el("h4", "", "Score breakdown"));
    const breakdown = repository.score_breakdown && typeof repository.score_breakdown === "object"
      ? repository.score_breakdown
      : null;
    if (!breakdown) {
      const unavailable = repository._evidencePlaceholder || repositoryCollectionStatus(repository) === "failed"
        ? "Score evidence is unavailable because this repository was not fully collected."
        : "Detailed score evidence is unavailable in this API version. The score remains 70% success, 20% non-flaky, and 10% queue health.";
      section.appendChild(el("p", "breakdown-unavailable", unavailable));
      return section;
    }
    const grid = el("dl", "breakdown-grid");
    [
      ["Success", firstDefined(breakdown, ["success_points", "success_component", "success_score"], 0), "70 max"],
      ["Non-flaky", firstDefined(breakdown, ["flaky_points", "flaky_component", "flaky_score"], 0), "20 max"],
      ["Queue", firstDefined(breakdown, ["queue_points", "queue_component", "queue_score"], 0), "10 max"],
      ["Negative runs", firstDefined(breakdown, ["negative_runs"], 0), "observed"]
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
    heading.appendChild(el("h4", "", "Recent workflow evidence"));
    const recentRuns = Array.isArray(runs) ? runs.slice(0, 20) : [];
    const control = el("label", "failure-only-control");
    const checkbox = el("input");
    checkbox.type = "checkbox";
    checkbox.id = detailID + "-failures";
    control.htmlFor = checkbox.id;
    control.append(checkbox, document.createTextNode(" Failures only"));
    heading.appendChild(control);
    section.appendChild(heading);

    const status = el("p", "run-filter-status sr-only", recentRuns.length + " runs shown.");
    status.setAttribute("role", "status");
    status.setAttribute("aria-live", "polite");
    section.appendChild(status);
    const list = el("div", "run-groups");
    if (!recentRuns.length) {
      list.appendChild(el("p", "no-runs", "No eligible run evidence is available."));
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
      setText(status, visible + " " + plural(visible, "run") + " shown" + (checkbox.checked ? ", failures only." : "."));
    });
    return section;
  }

  function retryGroup(group, runURLOrigin, source) {
    const container = el("section", "retry-group");
    if (group.runID || group.runs.length > 1) {
      const label = group.runs.length > 1
        ? "Retry group · " + group.runs.length + " attempts"
        : "Run " + group.runID;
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
    header.appendChild(el("strong", "", String(run.workflow_name || run.workflow || "Workflow")));
    if (Number(run.attempt) > 0) header.appendChild(el("span", "attempt-badge", "Attempt " + Number(run.attempt)));
    if (run.is_flaky_recovery) header.appendChild(el("span", "recovery-badge", "Flaky recovery"));
    article.appendChild(header);

    const facts = el("dl", "run-facts");
    if (run.run_id) appendFact(facts, "Run ID", String(run.run_id));
    if (run.workflow_id) appendFact(facts, "Workflow ID", String(run.workflow_id));
    if (run.created_at) appendFact(facts, "Created", formatDate(run.created_at));
    if (run.started_at) appendFact(facts, "Started", formatDate(run.started_at));
    if (run.completed_at) appendFact(facts, "Completed", formatDate(run.completed_at));
    if (!run.created_at && !run.started_at && !run.completed_at) appendFact(facts, "Completed", "Unknown time");
    appendFact(facts, "Duration", formatDuration(run.duration_seconds));
    appendFact(facts, "Queue", run.queue_seconds === undefined ? "Not available" : formatDuration(run.queue_seconds));
    if (run.event) appendFact(facts, "Event", String(run.event));
    if (run.head_branch || run.branch) appendFact(facts, "Branch", String(run.head_branch || run.branch));
    if (run.head_sha || run.short_sha || run.sha) appendFact(facts, "Commit", String(run.head_sha || run.short_sha || run.sha).slice(0, 12));
    article.appendChild(facts);

    const evidenceSource = run.source || source;
    const url = workflowRunLink(run.url || run.html_url, runURLOrigin, evidenceSource);
    if (url) {
      const link = el("a", "run-link", "Open workflow run ↗");
      link.href = url;
      link.target = "_blank";
      link.rel = "noopener noreferrer";
      link.setAttribute("aria-label", "Open " + String(run.workflow_name || run.workflow || "workflow") + " run on GitHub in a new tab");
      article.appendChild(link);
    } else if (String(evidenceSource).toLowerCase() === "fixture") {
      article.appendChild(el("p", "synthetic-link-note", "Synthetic run — no external link"));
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
      success: "Passed",
      failure: "Failed",
      timed_out: "Timed out",
      cancelled: "Cancelled",
      startup_failure: "Startup failure",
      stale: "Stale",
      action_required: "Action required"
    };
    return labels[conclusion] || "Unknown";
  }

  function collectRuns(repositories) {
    const runs = [];
    repositories.forEach(function (repository) {
      (Array.isArray(repository.runs) ? repository.runs : []).forEach(function (run) {
        const timestamp = runTimestampMilliseconds(run);
        if (timestamp === null) return;
        runs.push({
          name: String(run.workflow_name || "Workflow"),
          repository: String(repository.full_name || "Unknown repository"),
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
      setText(elements.pulseDescription, "No completed workflow runs are available.");
      return;
    }

    const passed = runs.filter(function (run) { return run.status === "success"; }).length;
    const failed = runs.length - passed;
    setText(elements.pulseDescription, runs.length + " recent workflow runs: " + passed + " passed and " + failed + " failed.");
    canvas.setAttribute("aria-label", "Workflow heartbeat showing " + runs.length + " recent runs, " + passed + " passed and " + failed + " failed");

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

  function updateRepositoryView() {
    writeViewURL();
    if (state.snapshot) renderRepositories();
  }

  elements.repositorySearch.addEventListener("input", function () {
    state.view.query = elements.repositorySearch.value.trim().slice(0, 120);
    updateRepositoryView();
  });
  elements.repositoryFilter.addEventListener("change", function () {
    state.view.filter = validRepositoryFilters.has(elements.repositoryFilter.value)
      ? elements.repositoryFilter.value
      : "all";
    updateRepositoryView();
  });
  elements.windowDays.addEventListener("change", function () {
    state.view.windowDays = validWindowDays.has(elements.windowDays.value) ? elements.windowDays.value : "90";
    writeViewURL();
    fetchSnapshot();
  });
  elements.clearFiltersButton.addEventListener("click", function () {
    state.view.filter = "all";
    state.view.query = "";
    syncViewControls();
    updateRepositoryView();
    elements.repositorySearch.focus();
  });
  elements.filterEmptyButton.addEventListener("click", function () {
    state.view.filter = "all";
    state.view.query = "";
    syncViewControls();
    updateRepositoryView();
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
  writeViewURL();
  fetchSnapshot();
}());
