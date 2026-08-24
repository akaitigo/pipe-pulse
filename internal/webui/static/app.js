(function () {
  "use strict";

  const actionRunPathPattern = /^\/[A-Za-z0-9][A-Za-z0-9-]*\/[A-Za-z0-9._-]+\/actions\/runs\/[1-9][0-9]*(?:\/attempts\/[1-9][0-9]*)?\/?$/;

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
      .filter(function (repository) { return Number(repository.total_runs) > 0; })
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

  function runConclusion(run) {
    const value = run && (run.conclusion || run.status);
    return String(value || "unknown").toLowerCase();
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
      timingMetric: timingMetric
    });
    return;
  }

  const endpoint = "/api/v1/dashboard";
  const requestTimeoutMilliseconds = 105000;
  const state = { snapshot: null, resizeTimer: 0 };

  const elements = {
    loading: document.querySelector("#loading-state"),
    error: document.querySelector("#error-state"),
    errorMessage: document.querySelector("#error-message"),
    dashboard: document.querySelector("#dashboard"),
    retryButton: document.querySelector("#retry-button"),
    emptyRetryButton: document.querySelector("#empty-retry-button"),
    empty: document.querySelector("#empty-state"),
    sourcePill: document.querySelector("#source-pill"),
    generatedAt: document.querySelector("#generated-at"),
    snapshotSource: document.querySelector("#snapshot-source"),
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

  async function fetchSnapshot() {
    showLoading();
    const controller = new AbortController();
    const timeout = window.setTimeout(function () { controller.abort(); }, requestTimeoutMilliseconds);
    try {
      const response = await fetch(endpoint, {
        headers: { Accept: "application/json" },
        cache: "no-store",
        signal: controller.signal
      });
      if (!response.ok) throw new Error("Dashboard API returned HTTP " + response.status + ".");
      const payload = validateSnapshot(await response.json());
      state.snapshot = payload;
      render(payload);
    } catch (error) {
      const message = error && error.name === "AbortError"
        ? "The request timed out. Check that Pipe Pulse is still running."
        : (error && error.message ? error.message : "The API did not return a usable response.");
      showError(message);
    } finally {
      window.clearTimeout(timeout);
    }
  }

  function showLoading() {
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
    setText(elements.errorMessage, message);
    setText(elements.sourcePill, "Unavailable");
    elements.sourcePill.className = "source-pill";
  }

  function render(snapshot) {
    elements.loading.hidden = true;
    elements.loading.setAttribute("aria-busy", "false");
    elements.error.hidden = true;
    elements.dashboard.hidden = false;
    elements.retryButton.disabled = false;
    elements.emptyRetryButton.disabled = false;

    renderSource(snapshot.source, snapshot.generated_at);
    renderOverall(snapshot.overall, snapshot.repositories);
    renderWarnings(snapshot.warnings);
    renderRepositories(snapshot.repositories, snapshot.run_url_origin);
    drawPulse(snapshot.repositories);
  }

  function renderSource(source, generatedAt) {
    const normalizedSource = ["github", "fixture", "mixed"].includes(source) ? source : "unknown";
    const sourceLabels = { github: "GitHub live", fixture: "Demo fixture", mixed: "Mixed source", unknown: "Unknown source" };
    setText(elements.sourcePill, sourceLabels[normalizedSource]);
    elements.sourcePill.className = "source-pill source-pill--" + normalizedSource;
    setText(elements.generatedAt, formatDate(generatedAt));
    elements.generatedAt.dateTime = generatedAt || "";
    setText(elements.snapshotSource, "Source: " + sourceLabels[normalizedSource]);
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

  function renderRepositories(repositories, runURLOrigin) {
    elements.repositoryList.replaceChildren();
    const count = repositories.length;
    setText(elements.repositoryCount, formatInteger(count) + " " + plural(count, "repository", "repositories"));
    elements.repoTable.hidden = count === 0;
    elements.empty.hidden = count !== 0;

    repositories
      .slice()
      .sort(function (a, b) { return asNumber(b.score, 0) - asNumber(a.score, 0); })
      .forEach(function (repository) {
        elements.repositoryList.appendChild(repositoryRow(repository, runURLOrigin));
      });
  }

  function repositoryRow(repository, runURLOrigin) {
    const fullName = String(repository.full_name || "Unknown repository");
    const nameParts = fullName.split("/");
    const repositoryName = nameParts.pop() || fullName;
    const owner = nameParts.join("/") || "Repository";
    const score = clamp(Math.round(asNumber(repository.score, 0)), 0, 100);
    const totalRuns = Math.max(0, Math.round(asNumber(repository.total_runs, 0)));
    const repoHealth = healthState(score, totalRuns);
    const failedRuns = Math.max(0, Math.round(asNumber(repository.failed_runs, 0)));
    const successfulRuns = Math.max(0, Math.round(asNumber(repository.successful_runs, 0)));

    const row = el("article", "repo-row");
    row.setAttribute("role", "rowgroup");
    const main = el("div", "repo-row-main");
    main.setAttribute("role", "row");
    main.setAttribute("aria-label", fullName + (repoHealth.key === "neutral" ? ", no eligible run data" : ", health score " + score));

    const nameCell = el("div", "repo-cell repo-cell--name");
    nameCell.setAttribute("role", "cell");
    nameCell.setAttribute("aria-label", "Repository: " + fullName);
    const name = el("div", "repo-name");
    name.appendChild(el("span", "repo-initials", initials(fullName)));
    const nameCopy = el("span");
    nameCopy.appendChild(el("strong", "", repositoryName));
    nameCopy.appendChild(el("small", "", owner));
    name.appendChild(nameCopy);
    nameCell.appendChild(name);

    const healthCell = el("div", "repo-cell repo-cell--health health-cell");
    healthCell.setAttribute("role", "cell");
    healthCell.setAttribute("aria-label", repoHealth.key === "neutral"
      ? "Health: no eligible run data"
      : "Health: " + score + " out of 100, " + repoHealth.label + ", " + formatPercent(repository.success_rate) + " success rate");
    healthCell.appendChild(el("span", "score-badge score-badge--" + repoHealth.key, repoHealth.key === "neutral" ? "—" : score));
    const healthCopy = el("span", "health-copy");
    healthCopy.appendChild(el("strong", "", repoHealth.label));
    healthCopy.appendChild(el("small", "", repoHealth.key === "neutral" ? "No eligible runs" : formatPercent(repository.success_rate) + " success"));
    healthCell.appendChild(healthCopy);

    const runsCell = el("div", "repo-cell repo-cell--runs run-count");
    runsCell.setAttribute("role", "cell");
    runsCell.setAttribute("aria-label", "Runs: " + totalRuns + " total, " + successfulRuns + " passed, " + failedRuns + " failed");
    runsCell.appendChild(el("strong", "", formatInteger(totalRuns)));
    const runBreakdown = el("small");
    runBreakdown.append(document.createTextNode(formatInteger(successfulRuns) + " passed · "));
    runBreakdown.appendChild(el("span", failedRuns ? "failures" : "", formatInteger(failedRuns) + " failed"));
    runsCell.appendChild(runBreakdown);

    const durationCell = timingCell("duration", repository.p50_duration_seconds, repository.p95_duration_seconds, totalRuns);
    const queueCell = timingCell("queue", repository.p50_queue_seconds, repository.p95_queue_seconds, totalRuns);

    const mttrCell = el("div", "repo-cell repo-cell--mttr timing");
    mttrCell.setAttribute("role", "cell");
    mttrCell.setAttribute("aria-label", "Mean time to recovery: " + formatDuration(repository.mttr_seconds) + ", " + formatInteger(repository.flaky_recoveries) + " flaky recoveries");
    mttrCell.appendChild(el("strong", "", formatDuration(repository.mttr_seconds)));
    mttrCell.appendChild(el("small", "", formatInteger(repository.flaky_recoveries) + " flaky " + plural(asNumber(repository.flaky_recoveries, 0), "recovery", "recoveries")));

    main.append(nameCell, healthCell, runsCell, durationCell, queueCell, mttrCell);
    row.appendChild(main);
    row.appendChild(latestRuns(repository.runs, runURLOrigin));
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

  function latestRuns(runs, runURLOrigin) {
    const row = el("div", "latest-runs");
    row.setAttribute("role", "row");
    const container = el("div", "latest-runs-cell");
    container.setAttribute("role", "cell");
    container.setAttribute("aria-colspan", "6");
    container.appendChild(el("span", "", "Latest"));
    const recent = Array.isArray(runs) ? runs.slice(0, 8) : [];
    if (!recent.length) {
      container.appendChild(el("span", "no-runs", "No completed runs"));
      row.appendChild(container);
      return row;
    }

    recent.forEach(function (run) {
      const failed = runConclusion(run) !== "success";
      const label = String(run.workflow_name || "Workflow") + ": " + (failed ? "failed" : "passed") +
        ", " + formatDate(run.completed_at || run.started_at || run.created_at) + ", duration " + formatDuration(run.duration_seconds);
      const url = safeRunURL(run.url, runURLOrigin);
      const marker = el(url ? "a" : "span", "run-dot" + (failed ? " run-dot--failure" : ""), failed ? "×" : "✓");
      marker.setAttribute("aria-label", label + (url ? ". Open workflow run" : ""));
      marker.title = label;
      if (url) {
        marker.href = url;
        marker.target = "_blank";
        marker.rel = "noopener noreferrer";
      }
      container.appendChild(marker);
    });
    row.appendChild(container);
    return row;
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
      if (state.snapshot && !elements.dashboard.hidden) drawPulse(state.snapshot.repositories);
    }, 120);
  }

  elements.retryButton.addEventListener("click", fetchSnapshot);
  elements.emptyRetryButton.addEventListener("click", fetchSnapshot);
  window.addEventListener("resize", scheduleChartRedraw, { passive: true });
  fetchSnapshot();
}());
