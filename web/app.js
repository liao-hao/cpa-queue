(() => {
  "use strict";
  const $ = (id) => document.getElementById(id);
  const set = (id, value) => {
    $(id).textContent = value;
  };
  const show = (id, yes) => {
    $(id).hidden = !yes;
  };
  const message = (id, value) => {
    set(id, value);
    show(id, !!value);
  };
  const zh = {
    accounts: "上游账号",
    account: "账号",
    perAccount: "每个账号最多 {0} 路",
    accountLimit: "单账号并发上限",
    off: "单账号不限",
    queueCount: "排队 {0}",
    peakCount: "今日峰值 {0}",
    maskEmail: "脱敏",
    showEmail: "取消脱敏",
    unknownAccount: "待分配",
    unassigned: "{0} 个等待分配",
    moreAccounts: "查看全部 {0} 个账号",
    fewerAccounts: "收起",
    noAccounts: "暂无可用账号",
    panelSession: "已沿用面板登录",
    sessionEnded: "管理面板登录已失效，请重新登录。",
    globalLimit: "全局并发上限",
    subtitle: "并发管理",
    settings: "队列设置",
    signout: "锁定面板",
    pause: "暂停刷新",
    resume: "恢复刷新",
    sync: "实时更新",
    paused: "已暂停",
    stale: "更新失败",
    unlock: "查看实时队列",
    enter: "进入面板",
    privacy: "队列面板仅在内存中使用密钥，锁定或离开时清除。",
    plusHelp: "请输入登录当前 CPAMP 的管理员密钥。",
    cpaHelp: "使用当前 CPA 实例的管理密钥。请求只发往当前站点。",
    plain: "请使用 HTTPS 打开 CPA 管理页面。",
    private: "当前连接使用 HTTP，请只在受信任的私有网络中使用。",
    key: "CPA 管理密钥",
    plusKey: "CPAMP 管理员密钥",
    active: "正在执行",
    queue: "正在排队",
    longest: "当前最长等待",
    rejects: "今日拒绝",
    unit: "次",
    sec: "秒",
    timeoutLimit: "等待上限",
    timeout: "等待上限（秒）",
    reason: "超时 {0} · 队满 {1}",
    disabled: "不排队",
    trend: "并发趋势",
    bucket: "每 5 秒峰值",
    today: "今日统计",
    admitted: "已放行",
    peak: "并发峰值",
    waited: "进入队列",
    avg: "排队后平均等待",
    cancel: "排队中取消",
    since: "从 {0} 起 · {1}",
    recent: "排队记录",
    number: "序号",
    model: "模型",
    caller: "调用方",
    start: "开始时间",
    duration: "已执行",
    wait: "已等待",
    left: "剩余时间",
    position: "顺序",
    finished: "发生时间",
    result: "结果",
    waitLength: "等待时长",
    timeoutEvent: "等待超时",
    full: "直接拒绝",
    unavailable: "无法确认账号",
    unavailableCount: " · 未确认账号 {0}",
    canceled: "已取消",
    emptyActive: "当前没有执行中的请求",
    emptyQueue: "当前没有排队请求",
    emptyRecent: "暂无排队或拒绝记录",
    infoActive: "空闲 WebSocket 连接不计入并发。",
    infoQueue: "有可用名额的请求按先后顺序放行。",
    infoRecent: "保留最近 50 条记录，重启后清除。",
    unknown: "未识别",
    prev: "上一页",
    next: "下一页",
    updated: "更新于",
    interval: "每 2 秒刷新",
    zone: "统计时区",
    useLocalZone: "使用本机时区",
    customZone: "自定义时区…",
    zonePlaceholder: "Asia/Shanghai 或 UTC+8",
    zone0: "UTC+0 · 协调世界时 (UTC)",
    zone1: "UTC+8 · 北京 / 上海 (Asia/Shanghai)",
    zone2: "UTC+8 · 香港 (Asia/Hong_Kong)",
    zone3: "UTC+8 · 台北 (Asia/Taipei)",
    zone4: "UTC+8 · 新加坡 (Asia/Singapore)",
    zone5: "UTC+9 · 东京 (Asia/Tokyo)",
    zone6: "UTC+9 · 首尔 (Asia/Seoul)",
    zone7: "UTC-8/-7 · 洛杉矶 (America/Los_Angeles)",
    zone8: "UTC-5/-4 · 纽约 (America/New_York)",
    zone9: "UTC+0/+1 · 伦敦 (Europe/London)",
    zone10: "UTC+1/+2 · 柏林 (Europe/Berlin)",
    zone11: "UTC+10/+11 · 悉尼 (Australia/Sydney)",
    scope:
      "HTTP 和 WebSocket 共享名额。每份上游凭据单独计数，单账号上限填 0 可关闭。调低上限不打断正在执行的请求。",

    capacity: "排队上限",
    limitsHint:
      "排队上限或等待时间设为 0 时，超额请求立即返回 429。修改时区会重置今日统计。",
    aliases: "调用方备注",
    aliasHint:
      "留空时使用 CPAMP 备注或脱敏密钥。这里的备注只对队列生效，请勿填写密钥。",
    noCallers: "暂无可识别的调用方",
    label: "自定义备注",
    remove: "清除自定义备注",
    close: "关闭",
    save: "保存设置",
    discard: "取消",
    saved: "设置已生效",
    loading: "正在读取…",
    saving: "保存中…",
    badKey: "认证失败，请检查密钥和访问权限。",
    retry: "网络异常，已保留上次数据，稍后自动重试。",
    failure: "连接失败，请检查当前站点和插件状态。",
    limited: "请求过于频繁，请稍后再试。",
    missing: "未找到管理接口，请确认插件已启用。",
    invalid: "设置有误，请检查数值、时区和备注。",
    pending: "配置已提交，暂未确认生效。请重新打开设置核对。",
    conflict: "其他地方已修改配置，请关闭并重新打开设置。",
    warning: "配置无效，正在使用上次有效设置或默认值",
    badAliases: "备注中不能包含密钥或控制字符，最多设置 4096 条。",
    view: "近 {0} 分钟的并发峰值。用左右方向键查看数据。",
    peakHint: "执行峰值",
    queueHint: "排队峰值",
    useCode: "编辑调用方备注",
    scopeShort: "单进程",
    timeZoneWarning: "时区无效",
  };
  const en = {
    accounts: "Upstream accounts",
    account: "Account",
    perAccount: "{0} per account",
    accountLimit: "Per-account limit",
    off: "No per-account limit",
    queueCount: "{0} waiting",
    peakCount: "Peak today {0}",
    maskEmail: "Mask emails",
    showEmail: "Show emails",
    unknownAccount: "Unassigned",
    unassigned: "{0} unassigned",
    moreAccounts: "Show all {0} accounts",
    fewerAccounts: "Show fewer",
    noAccounts: "No accounts available.",
    panelSession: "Using panel sign-in",
    sessionEnded: "Panel session ended. Sign in again.",
    globalLimit: "Global limit",
    subtitle: "Concurrency",
    settings: "Queue settings",
    signout: "Lock dashboard",
    pause: "Pause updates",
    resume: "Resume updates",
    sync: "Live",
    paused: "Paused",
    stale: "Offline",
    unlock: "View the live queue",
    enter: "Open dashboard",
    privacy: "The key stays in page memory until you leave or lock.",
    plusHelp: "Enter the admin key you use to sign in to this CPAMP instance.",
    cpaHelp:
      "Use this CPA instance’s management key. Requests stay on this origin.",
    plain: "Open CPA over HTTPS to continue.",
    private: "HTTP connection. Only use a trusted private network.",
    key: "CPA management key",
    plusKey: "CPAMP admin key",
    active: "Running",
    queue: "Queued",
    longest: "Longest wait",
    rejects: "Rejected today",
    unit: "requests",
    sec: "s",
    timeoutLimit: "Wait limit",
    timeout: "Wait limit (seconds)",
    reason: "{0} timed out · {1} full",
    disabled: "No waiting",
    trend: "Concurrency",
    bucket: "5-second peaks",
    today: "Today",
    admitted: "Admitted",
    peak: "Peak concurrency",
    waited: "Queued",
    avg: "Avg. wait to admission",
    cancel: "Canceled in queue",
    since: "Since {0} · {1}",
    recent: "History",
    number: "Request",
    model: "Model",
    caller: "Caller",
    start: "Started",
    duration: "Running for",
    wait: "Waited",
    left: "Time left",
    position: "Position",
    finished: "Time",
    result: "Outcome",
    waitLength: "Wait",
    timeoutEvent: "Timed out",
    full: "Rejected",
    unavailable: "Account unavailable",
    unavailableCount: " · Unverified {0}",
    canceled: "Canceled",
    emptyActive: "No requests running",
    emptyQueue: "No requests waiting",
    emptyRecent: "No queue events or rejections yet",
    infoActive: "Idle WebSocket connections do not consume slots.",
    infoQueue: "Eligible requests are admitted in arrival order.",
    infoRecent: "Last 50 events. Cleared on restart.",
    unknown: "Unknown",
    prev: "Previous page",
    next: "Next page",
    updated: "Updated",
    interval: "2s refresh",
    zone: "Stats time zone",
    useLocalZone: "Use device time zone",
    customZone: "Custom time zone…",
    zonePlaceholder: "Asia/Shanghai or UTC+8",
    zone0: "UTC+0 · Coordinated Universal Time (UTC)",
    zone1: "UTC+8 · Beijing / Shanghai (Asia/Shanghai)",
    zone2: "UTC+8 · Hong Kong (Asia/Hong_Kong)",
    zone3: "UTC+8 · Taipei (Asia/Taipei)",
    zone4: "UTC+8 · Singapore (Asia/Singapore)",
    zone5: "UTC+9 · Tokyo (Asia/Tokyo)",
    zone6: "UTC+9 · Seoul (Asia/Seoul)",
    zone7: "UTC-8/-7 · Los Angeles (America/Los_Angeles)",
    zone8: "UTC-5/-4 · New York (America/New_York)",
    zone9: "UTC+0/+1 · London (Europe/London)",
    zone10: "UTC+1/+2 · Berlin (Europe/Berlin)",
    zone11: "UTC+10/+11 · Sydney (Australia/Sydney)",
    scope:
      "HTTP and WebSocket share capacity. Each upstream credential counts separately. Use 0 to disable its limit. Lowering a limit leaves running requests alone.",

    capacity: "Queue capacity",
    limitsHint:
      "Set capacity or wait to zero to reject excess requests immediately with 429. Changing the time zone resets today’s counters.",
    aliases: "Caller labels",
    aliasHint:
      "Leave blank to use CPAMP labels or masked keys. Overrides apply only to this queue. Never enter keys.",
    noCallers: "No callers available yet",
    label: "Custom label",
    remove: "Clear custom label",
    close: "Close",
    save: "Save changes",
    discard: "Cancel",
    saved: "Settings applied",
    loading: "Loading…",
    saving: "Saving…",
    badKey: "Authentication failed. Check your key and access.",
    retry: "Connection lost. Showing the last snapshot and retrying.",
    failure: "Check the connection and plugin status.",
    limited: "Too many requests. Try again later.",
    missing: "Management route unavailable. Check that the plugin is enabled.",
    invalid: "Check limits, time zone and labels.",
    pending:
      "Saved, but the new settings are not confirmed. Reopen settings to verify.",
    conflict: "Settings changed elsewhere. Reopen to refresh.",
    warning: "Invalid configuration. Using the last valid settings or defaults",
    badAliases: "Use up to 4096 labels without secrets or control characters.",
    view: "Peak concurrency for {0} minutes. Use arrow keys to inspect.",
    peakHint: "Running peak",
    queueHint: "Queue peak",
    useCode: "Edit caller label",
    scopeShort: "Per process",
    timeZoneWarning: "Unknown time zone",
  };
  let lang = navigator.language.toLowerCase().startsWith("zh") ? "zh" : "en";
  const t = (key, ...args) =>
    (lang === "zh" ? zh : en)[key].replace(/\{(\d+)\}/g, (_, n) => args[n]);
  let key = "",
    panelSession = false,
    accountsExpanded = false,
    plus = false,
    detected = false,
    state = null,
    view = "active",
    span = 30,
    page = 0,
    lastTime = 0,
    paused = false,
    stale = false;
  let timer,
    toastTimer,
    controller,
    session = 0,
    editing = null,
    saving = false;
  let fmt, fmtZone, requestedZone, clockOffset;
  const api = "/v0/management/cpa-queue/status",
    directoryPath = "/v0/management/cpa-queue/accounts",
    keysPath = "/v0/management/api-keys",
    aliasesPath = "/v0/management/api-key-aliases",
    configPath = "/v0/management/plugins/cpa-queue/config";
  const secure = location.protocol === "https:";
  const title = (el, label) => {
    el.title = label;
    el.setAttribute("aria-label", label);
  };
  function offsetMinutes(zone) {
    const match = /^(?:UTC|GMT)?([+-])([0-9]{1,2})(?::([0-9]{2}))?$/i.exec(zone);
    if (!match) return null;
    const minutes = Number(match[3] || 0);
    const sign = match[1] === "-" ? -1 : 1;
    const offset = sign * (Number(match[2]) * 60 + minutes);
    return minutes <= 59 && offset >= -720 && offset <= 840 ? offset : NaN;
  }
  const shortTime = (ms, seconds = true) => {
    const zone = state.timezone.trim();
    if (!fmt || requestedZone !== zone) {
      requestedZone = zone;
      fmtZone = zone;
      const offset = offsetMinutes(zone);
      clockOffset = Number.isFinite(offset) ? offset * 60000 : 0;
      try {
        fmt = new Intl.DateTimeFormat("en-GB", {
          hour: "2-digit",
          minute: "2-digit",
          second: "2-digit",
          hourCycle: "h23",
          timeZone: Number.isFinite(offset) ? "UTC" : zone,
        });
      } catch {
        fmt = new Intl.DateTimeFormat("en-GB", {
          timeStyle: "medium",
          hourCycle: "h23",
          timeZone: "UTC",
        });
        fmtZone = "UTC";
      }
    }
    const result = fmt.format(ms + clockOffset);
    return seconds ? result : result.slice(0, 5);
  };
  const seconds = (ms) => (Math.max(0, ms) / 1000).toFixed(1);
  const human = (ms) =>
    ms < 1000
      ? Math.max(0, Math.round(ms)) + " ms"
      : ms < 60000
        ? seconds(ms) + " s"
        : Math.floor(ms / 60000) + "m " + Math.floor((ms / 1000) % 60) + "s";
  const suffix = () => view[0].toUpperCase() + view.slice(1);
  function labels() {
    document.documentElement.lang = lang === "zh" ? "zh-CN" : "en";
    document
      .querySelectorAll("[data-i]")
      .forEach((e) => (e.textContent = t(e.dataset.i)));
    document
      .querySelectorAll("[data-tip]")
      .forEach((e) => title(e, t(e.dataset.tip)));
    $("cfgCustomZone").placeholder = t("zonePlaceholder");
    $("cfgCustomZone").setAttribute("aria-label", t("customZone"));
    title($("settings"), t("settings"));
    set("locale", lang === "zh" ? "EN" : "中文");
    title($("locale"), lang === "zh" ? "English" : "简体中文");
    set("keyLabel", t(plus ? "plusKey" : "key"));
    set(
      "authHelp",
      !detected
        ? t("loading")
        : plus
          ? t("plusHelp") + (secure ? "" : " " + t("private"))
          : t(secure ? "cpaHelp" : "plain"),
    );
    $("key").disabled = $("enter").disabled = !detected || (!secure && !plus);
    if (state) render();
  }
  $("locale").onclick = () => {
    lang = lang === "zh" ? "en" : "zh";
    labels();
  };
  const panelAuth = "cli-proxy-auth";
  function decodePanelAuth(raw) {
    const prefix = raw.match(/^enc::(v[12])::/);
    if (!prefix) return JSON.parse(raw);

    // CPAMC and CPAMP use different v2 masks over the UTF-8 bytes.
    const host = location.host;
    const suffixes =
      prefix[1] === "v1"
        ? [host + "|" + navigator.userAgent]
        : [host, "v2|" + host];
    const binary = atob(raw.slice(prefix[0].length));
    for (const suffix of suffixes) {
      const mask = new TextEncoder().encode(
        "cli-proxy-api-webui::secure-storage|" + suffix,
      );
      const bytes = Uint8Array.from(
        binary,
        (ch, i) => ch.charCodeAt(0) ^ mask[i % mask.length],
      );
      try {
        return JSON.parse(
          new TextDecoder("utf-8", { fatal: true }).decode(bytes),
        );
      } catch {}
    }
  }
  function readPanelKey() {
    if (!secure && !plus) return "";
    try {
      const raw = localStorage.getItem(panelAuth);
      if (!raw) return "";
      const auth = decodePanelAuth(raw)?.state;
      if (
        typeof auth?.managementKey !== "string" ||
        auth.isAuthenticated === false
      )
        return "";
      // In direct mode the API and panel may belong to different sites.
      for (const base of [auth.apiBase, auth.sessionPanelBase]) {
        if (base === undefined || base === "") continue;
        if (typeof base !== "string") return "";
        const url = base.startsWith("/")
          ? new URL(base, location.origin)
          : new URL(base);
        if (url.origin !== location.origin) return "";
      }
      return auth.managementKey.trim();
    } catch {
      return "";
    }
  }
  async function identify() {
    const generation = session;
    detected = plus = false;
    show("signin", false);
    show("connecting", true);
    let manager = false;
    try {
      const r = await fetch("/health", {
        cache: "no-store",
        credentials: "omit",
        redirect: "error",
        signal: AbortSignal.timeout(4000),
      });
      manager = r.ok && (await r.json()).service === "cpa-manager-plus";
    } catch {}
    if (generation !== session) return;
    plus = manager;
    detected = true;
    labels();
    key = readPanelKey();
    panelSession = Boolean(key);
    if (key) return update();
    show("connecting", false);
    show("signin", true);
  }
  function notify(msg) {
    clearTimeout(toastTimer);
    message("toast", msg);
    toastTimer = setTimeout(() => show("toast", false), 3500);
  }
  async function request(path, options = {}) {
    if (!key) throw new Error("badKey");
    if (
      ![api, configPath, directoryPath, keysPath].includes(path) &&
      !(plus && path === aliasesPath)
    )
      throw new Error("failure");
    const r = await fetch(path, {
      cache: "no-store",
      redirect: "error",
      credentials: "omit",
      mode: "same-origin",
      headers: {
        Authorization: "Bearer " + key,
        ...(options.body ? { "Content-Type": "application/json" } : {}),
      },
      signal: AbortSignal.timeout(10000),
      ...options,
    });
    if (!r.ok)
      throw new Error(
        {
          401: "badKey",
          403: "badKey",
          404: "missing",
          429: "limited",
          400: "invalid",
        }[r.status] || "failure",
      );
    if (options.method === "PATCH") return;
    const obj = await r.json();
    if (
      path === api &&
      (!Array.isArray(obj.series) || !Array.isArray(obj.active) || !obj.daily)
    )
      throw new Error("failure");
    return obj;
  }
  const reason = (e) =>
    [
      "badKey",
      "missing",
      "limited",
      "invalid",
      "badAliases",
      "conflict",
      "pending",
      "timeZoneWarning",
    ].includes(e.message)
      ? t(e.message)
      : t("failure");
  function lock(error = "") {
    session++;
    clearTimeout(timer);
    controller?.abort();
    controller = null;
    key = "";
    panelSession = false;
    accountsExpanded = false;
    state = null;
    show("connecting", false);
    show("accountPanel", false);
    $("accountRows").replaceChildren();
    directory.clear();
    callers.clear();
    nextCallerRefresh = 0;
    duplicates.clear();
    nextDirectoryRefresh = 0;
    show("maskEmail", false);
    set("unassigned", "");
    set("accountPolicy", "");
    set("moreAccounts", "");
    editing = null;
    saving = false;
    set("save", t("save"));
    paused = false;
    stale = false;
    $("editor").close();
    $("aliasRows").replaceChildren();
    $("key").value = "";
    $("items").replaceChildren();
    $("config").reset();
    $("tip").textContent = "";
    $("dashboard")
      .querySelectorAll(
        "strong,dd,#limit,#maxQueue,#since,#date,#deadline,#reason,#nActive,#nQueue,#nRecent,#version,#sync,#tableInfo,#warning",
      )
      .forEach((e) => (e.textContent = ""));
    $("activeBar").replaceChildren();
    $("queueBar").replaceChildren();
    page = 0;
    cancelHoverFrame();
    hover = null;
    chartState = null;
    lastHoverIndex = -1;
    $("chart").replaceChildren();
    show("tip", false);
    show("toast", false);
    for (const id of ["live", "refresh", "signout", "settings", "dashboard"])
      show(id, false);
    show("signin", true);
    message("authError", error);
    labels();
  }
  $("signout").onclick = () => lock();
  window.addEventListener("pagehide", () => lock());
  window.addEventListener("pageshow", (event) => {
    if (event.persisted) identify();
  });
  window.addEventListener("storage", (event) => {
    if (!panelSession || (event.key !== null && event.key !== panelAuth))
      return;
    if (readPanelKey() !== key) lock(t("sessionEnded"));
  });
  function schedule() {
    clearTimeout(timer);
    if (key && state && !paused && !document.hidden)
      timer = setTimeout(update, stale ? 8000 : 2000);
  }
  async function update() {
    if (!key || document.hidden || paused || controller) return;
    const ctrl = new AbortController();
    controller = ctrl;
    try {
      // CPAMP validates its own admin key on built-in routes before forwarding.
      if (!state && plus) {
        await request(configPath, {
          signal: AbortSignal.any([ctrl.signal, AbortSignal.timeout(9500)]),
        });
        if (controller !== ctrl) return;
      }
      const data = await request(api, {
        signal: AbortSignal.any([ctrl.signal, AbortSignal.timeout(9500)]),
      });
      if (controller !== ctrl) return;
      state = data;
      lastTime = performance.now();
      stale = false;
      show("connecting", false);
      show("signin", false);
      for (const id of ["live", "refresh", "signout", "settings", "dashboard"])
        show(id, true);
      render();
      if (performance.now() >= nextDirectoryRefresh) refreshDirectory();
      if (performance.now() >= nextCallerRefresh) refreshCallers();
    } catch (e) {
      if (controller !== ctrl) return;
      if (!state || e.message === "badKey") {
        lock(reason(e));
        return;
      }
      stale = true;
      render();
    } finally {
      if (controller === ctrl) {
        controller = null;
        schedule();
      }
    }
  }
  $("access").onsubmit = async (e) => {
    e.preventDefault();
    if (controller || !detected || (!secure && !plus) || !$("key").value.trim())
      return;
    key = $("key").value.trim();
    $("key").value = "";
    $("enter").disabled = true;
    message("authError", "");
    await update();
    $("enter").disabled = false;
  };
  document.addEventListener("visibilitychange", () => {
    clearTimeout(timer);
    if (!document.hidden && key && !paused) update();
  });
  $("refresh").onclick = () => {
    paused = !paused;
    clearTimeout(timer);
    if (paused) {
      controller?.abort();
      controller = null;
    } else update();
    render();
  };
  function meter(id, count, max) {
    const n = Math.min(20, max || 1),
      nodes = [];
    for (let i = 0; i < n; i++) {
      const b = document.createElement("i");
      if (i < Math.max(count ? 1 : 0, Math.round((count * n) / (max || 1))))
        b.className = "on";
      nodes.push(b);
    }
    $(id).replaceChildren(...nodes);
  }
  function render() {
    if (!state) return;
    const s = state,
      d = s.daily;
    const active = s.active.length,
      q = s.queue.length;
    $("live").classList.toggle("off", paused || stale);
    set("liveText", t(stale ? "stale" : paused ? "paused" : "sync"));
    title($("refresh"), t(paused ? "resume" : "pause"));
    $("refresh")
      .querySelector("use")
      .setAttribute("href", paused ? "#play" : "#pause");
    set("active", active);
    set("limit", "/ " + s.limit);
    set("queued", q);
    set("maxQueue", "/ " + s.queueLimit);
    meter("activeBar", active, s.limit);
    meter("queueBar", q, s.queueLimit);
    set(
      "deadline",
      s.timeoutMs && s.queueLimit
        ? t("timeoutLimit") + " " + s.timeoutMs / 1000 + " s"
        : t("disabled"),
    );
    set("rejected", d.timedOut + d.full + (d.unavailable || 0));
    set("rejectUnit", t("unit"));
    set(
      "reason",
      t("reason", d.timedOut, d.full) +
        (d.unavailable ? t("unavailableCount", d.unavailable) : ""),
    );
    set("date", d.date);
    ["peak", "admitted", "canceled"].forEach((k) =>
      set(k, d[k].toLocaleString()),
    );
    set("waited", d.queued.toLocaleString());
    set("avg", d.waitCount ? human(d.waitTotalMs / d.waitCount) : "—");
    set("since", t("since", shortTime(d.since), fmtZone));
    set(
      "version",
      "CPA Queue v" +
        s.version +
        " · " +
        t("scopeShort") +
        (panelSession ? " · " + t("panelSession") : ""),
    );
    set(
      "sync",
      t("updated") +
        " " +
        shortTime(s.now) +
        " · " +
        t(paused ? "paused" : stale ? "stale" : "interval"),
    );
    message(
      "warning",
      stale
        ? t("retry")
        : s.warning
          ? t("warning") + " (" + s.warning + ")"
          : "",
    );
    set("nActive", active);
    set("nQueue", q);
    set("nRecent", s.recent.length);
    renderAccounts(s);
    table();
    chart();
  }
  function element(tag, content, cls) {
    const el = document.createElement(tag);
    if (content !== undefined) el.textContent = content;
    if (cls) el.className = cls;
    return el;
  }
  // Emails stay in this view and are never included in config or statistics.
  // The tab remembers only the display preference across CPAMP menu changes.
  const directory = new Map(),
    duplicates = new Set();
  const maskKey = "cpa-queue.maskEmail";
  let masked = false,
    nextDirectoryRefresh = 0;
  try {
    masked = sessionStorage.getItem(maskKey) === "1";
  } catch {}
  async function refreshDirectory() {
    const current = session;
    nextDirectoryRefresh = Infinity;
    try {
      const data = await request(directoryPath);
      if (current !== session) return;
      if (!Array.isArray(data.accounts)) throw new Error("failure");
      const seen = new Set();
      directory.clear();
      duplicates.clear();
      for (const item of data.accounts) {
        if (!/^[a-f0-9]{12}$/.test(item?.code)) continue;
        const email = typeof item.email === "string" ? item.email : "";
        if (email && seen.has(email)) duplicates.add(email);
        if (email) seen.add(email);
        directory.set(item.code, {
          email,
          provider: item.provider,
          kind: item.kind,
        });
      }
      nextDirectoryRefresh = performance.now() + 120000;
      renderAccounts(state);
      table();
    } catch (e) {
      if (current !== session) return;
      if (e.message === "badKey") {
        lock(reason(e));
        return;
      }
      // An unavailable list must never interrupt admission or live telemetry.
      nextDirectoryRefresh = performance.now() + 30000;
    }
  }
  const callers = new Map();
  let nextCallerRefresh = 0;
  function maskedKey(value) {
    const chars = Array.from(value);
    if (chars.length < 8) return "••••";
    const [start, end] = chars.length >= 16 ? [5, 4] : [1, 2];
    return chars.slice(0, start).join("") + "••••" + chars.slice(-end).join("");
  }
  function unsafeLabel(label) {
    return (
      /(^|[^a-z0-9])sk-[a-z0-9_-]{6,}|bearer |^eyj|ghp_|github_pat_/i.test(
        label,
      ) || /[\x00-\x1F\x7F]/.test(label)
    );
  }
  // CPAMP indexes trimmed keys directly. CPA namespaces the same key before
  // hashing it. Keep only the short caller ID, safe label and masked hint.
  function callerID(value) {
    return sha256RawTextHex("cli-proxy-api:caller-scope:v1\0" + value).slice(
      0,
      12,
    );
  }
  function callerDirectory(keys, items) {
    const names = new Map(),
      result = new Map();
    const values = [
      ...new Set(
        keys
          .filter((k) => typeof k === "string" && k.trim())
          .map((k) => k.trim()),
      ),
    ];
    for (const item of items) {
      const label = typeof item?.alias === "string" ? item.alias.trim() : "";
      if (!label || unsafeLabel(label) || typeof item.apiKeyHash !== "string")
        continue;
      if (values.some((value) => label.includes(value))) continue;
      names.set(item.apiKeyHash.toLowerCase(), label);
    }
    for (const value of values) {
      const id = callerID(value);
      result.set(
        id,
        result.has(id)
          ? null
          : {
              mask: maskedKey(value),
              name: names.size ? names.get(sha256RawTextHex(value)) : "",
            },
      );
    }
    return result;
  }
  async function refreshCallers() {
    const current = session;
    nextCallerRefresh = Infinity;
    try {
      const [data, aliases] = await Promise.all([
        request(keysPath),
        plus ? request(aliasesPath).catch(() => null) : null,
      ]);
      if (current !== session) return;
      const items = Array.isArray(aliases?.items) ? aliases.items : [];
      const fresh = callerDirectory(data["api-keys"], items);
      callers.clear();
      for (const [id, info] of fresh) if (info) callers.set(id, info);
      nextCallerRefresh =
        performance.now() + (plus && !aliases ? 30000 : 120000);
    } catch {
      if (current !== session) return;
      callers.clear();
      nextCallerRefresh = performance.now() + 30000;
    }
    if ($("editor").open && editing) populateCallers();
    table();
  }
  function accountName(code) {
    const item = directory.get(code);
    if (!item) return code;
    const { email, provider, kind } = item;
    const parts = [];
    if (provider) parts.push(provider);
    if (kind === "api_key") parts.push("API Key");
    if (!email && kind === "oauth") parts.push("OAuth");
    if (!email) parts.push(code);
    else if (masked) parts.push(email.slice(0, 1) + "***@***", code.slice(-4));
    else {
      parts.push(email);
      if (duplicates.has(email)) parts.push(code.slice(-4));
    }
    return parts.join(" · ");
  }
  $("maskEmail").onclick = () => {
    masked = !masked;
    try {
      if (masked) sessionStorage.setItem(maskKey, "1");
      else sessionStorage.removeItem(maskKey);
    } catch {}
    renderAccounts(state);
    table();
  };
  function setText(el, value) {
    const text = String(value);
    if (el.textContent !== text) el.textContent = text;
  }
  function reconcile(container, items, getKey, create, update) {
    const existing = new Map();
    for (const child of Array.from(container.children)) {
      const k = child.dataset.rowKey;
      if (k !== undefined && !existing.has(k)) existing.set(k, child);
    }
    const desired = [];
    const keep = new Set();
    for (let i = 0; i < items.length; i++) {
      const item = items[i];
      const k = String(getKey(item, i));
      let node = existing.get(k);
      if (node) {
        existing.delete(k);
      } else {
        node = create(item, i);
        node.dataset.rowKey = k;
      }
      update(node, item, i);
      desired.push(node);
      keep.add(node);
    }
    for (const child of Array.from(container.children)) {
      if (!keep.has(child)) child.remove();
    }
    const activeEl = document.activeElement;
    const preserveFocus =
      activeEl &&
      container.contains(activeEl) &&
      desired.some((node) => node.contains(activeEl));
    for (let i = 0; i < desired.length; i++) {
      const node = desired[i];
      const current = container.children[i] || null;
      if (node === current) continue;
      if (
        typeof container.moveBefore === "function" &&
        node.parentNode === container
      )
        container.moveBefore(node, current);
      else container.insertBefore(node, current);
    }
    if (
      preserveFocus &&
      activeEl.isConnected &&
      document.activeElement !== activeEl
    )
      activeEl.focus({ preventScroll: true });
  }
  function renderAccounts(s) {
    const known = new Map((s.accounts || []).map((a) => [a.code, a]));
    const accounts = Array.from(known.values());
    accounts.sort(
      (a, b) =>
        Number(!!(b.running || b.waiting)) - Number(!!(a.running || a.waiting)),
    );
    let total = accounts.length,
      withEmail = false;
    for (const [code, { email }] of directory) {
      if (email) withEmail = true;
      if (known.has(code)) continue;
      total++;
      if (accountsExpanded || accounts.length < 6)
        accounts.push({ code, running: 0, waiting: 0, peak: 0 });
    }
    const limit = s.accountLimit || 0;
    show("accountPanel", Boolean(limit || total));
    show("maskEmail", withEmail);
    set("maskEmail", t(masked ? "showEmail" : "maskEmail"));
    $("maskEmail").setAttribute("aria-pressed", String(masked));
    set("accountPolicy", limit ? t("perAccount", limit) : t("off"));
    const unassigned = s.queue.filter((r) => !r.account).length;
    set("unassigned", unassigned ? t("unassigned", unassigned) : "");
    show("moreAccounts", total > 6);
    set(
      "moreAccounts",
      accountsExpanded ? t("fewerAccounts") : t("moreAccounts", total),
    );
    const visible = accountsExpanded ? accounts : accounts.slice(0, 6);
    const rowsEl = $("accountRows");
    if (!visible.length) {
      if (
        rowsEl.children.length === 1 &&
        rowsEl.firstElementChild.tagName === "SMALL" &&
        rowsEl.firstElementChild.dataset.rowKey === undefined
      )
        setText(rowsEl.firstElementChild, t("noAccounts"));
      else rowsEl.replaceChildren(element("small", t("noAccounts")));
      return;
    }
    reconcile(
      rowsEl,
      visible,
      (a) => a.code,
      () => {
        const row = element("div", undefined, "accountRow");
        const name = element("span", "", "accountName");
        const count = element("span", undefined, "accountUsage");
        count.append(element("b", ""), document.createTextNode(""));
        const track = element("div", undefined, "track");
        track.append(element("i"));
        row.append(name, count, track, element("span", ""), element("span", ""));
        return row;
      },
      (row, a) => {
        const [name, count, track, waiting, peak] = row.children;
        const label = accountName(a.code);
        setText(name, label);
        if (name.title !== label) name.title = label;
        name.classList.toggle("mono", !directory.get(a.code)?.email);
        setText(count.firstChild, a.running);
        const limitText = limit ? " / " + limit : "";
        if (count.childNodes[1].nodeValue !== limitText)
          count.childNodes[1].nodeValue = limitText;
        const width =
          Math.min(100, (100 * a.running) / (limit || s.limit)) + "%";
        if (track.firstChild.style.width !== width)
          track.firstChild.style.width = width;
        row.classList.toggle("atCapacity", Boolean(limit && a.running >= limit));
        setText(waiting, t("queueCount", a.waiting));
        const waitClass = a.waiting ? "amber" : "";
        if (waiting.className !== waitClass) waiting.className = waitClass;
        setText(peak, t("peakCount", a.peak));
      },
    );
  }
  $("moreAccounts").onclick = () => {
    accountsExpanded = !accountsExpanded;
    renderAccounts(state);
  };
  function table() {
    const data = state[view],
      size = 10;
    const headings = {
      active: ["number", "caller", "model", "start", "duration"],
      queue: ["position", "caller", "model", "wait", "left"],
      recent: ["finished", "caller", "model", "waitLength", "result"],
    };
    const includeAccounts = Boolean(
      state.accountLimit || state.accounts?.length || directory.size,
    );
    if (includeAccounts) headings[view].splice(3, 0, "account");
    const headsEl = $("heads");
    const headKey = `${lang}:${view}:${Number(includeAccounts)}`;
    if (!headsEl.firstElementChild || headsEl.dataset.headKey !== headKey) {
      const head = element("tr");
      headings[view].forEach((k) => head.append(element("th", t(k))));
      headsEl.replaceChildren(head);
      headsEl.dataset.headKey = headKey;
    }
    page = Math.max(0, Math.min(page, Math.ceil(data.length / size) - 1));
    const start = page * size;
    const slice = data.slice(start, start + size);
    const rowKey = (r) =>
      view === "recent"
        ? `${view}:${r.number}:${r.outcome || ""}:${r.at}`
        : `${view}:${r.number}`;
    const itemsEl = $("items");
    const activeEl = document.activeElement;
    const focusedRow =
      activeEl && itemsEl.contains(activeEl) ? activeEl.closest("tr") : null;
    let departing = false,
      focusedIndex = -1,
      afterKeys = [],
      beforeKeys = [];
    if (focusedRow) {
      const oldRows = Array.from(itemsEl.children);
      focusedIndex = oldRows.indexOf(focusedRow);
      const focusedKey = focusedRow.dataset.rowKey;
      const nextKeys = new Set(slice.map(rowKey));
      if (!nextKeys.has(focusedKey)) {
        departing = true;
        afterKeys = oldRows
          .slice(focusedIndex + 1)
          .map((tr) => tr.dataset.rowKey);
        beforeKeys = oldRows
          .slice(0, focusedIndex)
          .reverse()
          .map((tr) => tr.dataset.rowKey);
      }
    }
    reconcile(
      itemsEl,
      slice,
      rowKey,
      () => {
        const tr = element("tr");
        const count = includeAccounts ? 6 : 5;
        for (let j = 0; j < count; j++) tr.append(element("td"));
        return tr;
      },
      (tr, r, i) => {
        if (includeAccounts && tr.cells.length === 5)
          tr.insertBefore(element("td", undefined, "accountCell"), tr.cells[3]);
        else if (!includeAccounts && tr.cells.length === 6) tr.cells[3].remove();
        setText(
          tr.cells[0],
          view === "recent"
            ? shortTime(r.at)
            : "#" + (view === "queue" ? start + i + 1 : r.number),
        );
        const info = callers.get(r.caller);
        const name = r.label || info?.name;
        const callerText =
          name ||
          info?.mask ||
          (r.caller &&
          !callers.size &&
          (!nextCallerRefresh || nextCallerRefresh === Infinity)
            ? "…"
            : r.caller) ||
          t("unknown");
        const callerCell = tr.cells[1];
        const callerClass = name ? "" : "mono";
        if (callerCell.className !== callerClass)
          callerCell.className = callerClass;
        if (r.caller) {
          let btn = callerCell.firstElementChild;
          if (
            !btn ||
            btn.tagName !== "BUTTON" ||
            !btn.classList.contains("caller")
          ) {
            btn = element("button", callerText, "caller");
            btn.onclick = () => {
              openSettings(btn.dataset.caller);
            };
            callerCell.replaceChildren(btn);
          } else {
            setText(btn, callerText);
          }
          btn.dataset.caller = r.caller;
          const btnTitle = t("useCode") + " · " + (info?.mask || r.caller);
          if (btn.title !== btnTitle) title(btn, btnTitle);
        } else {
          if (callerCell.firstElementChild) callerCell.replaceChildren();
          setText(callerCell, callerText);
        }
        setText(tr.cells[2], r.model);
        if (includeAccounts) {
          const account = tr.cells[3];
          if (account.className !== "accountCell")
            account.className = "accountCell";
          const accountText = r.account
            ? accountName(r.account)
            : t("unknownAccount");
          setText(account, accountText);
          if (r.account) {
            if (account.title !== accountText) account.title = accountText;
          } else if (account.hasAttribute("title")) {
            account.removeAttribute("title");
          }
        }
        const offset = includeAccounts ? 4 : 3;
        const a = tr.cells[offset],
          b = tr.cells[offset + 1];
        if (view === "recent") {
          delete a.dataset.since;
          delete a.dataset.until;
          setText(a, human(r.waitMs));
          delete b.dataset.since;
          delete b.dataset.until;
          if (b.className) b.className = "";
          const pillText = t(
            r.outcome === "timeout" ? "timeoutEvent" : r.outcome,
          );
          const pillClass = "pill " + r.outcome;
          let pill = b.firstElementChild;
          if (!pill || pill.tagName !== "SPAN") {
            pill = element("span", pillText, pillClass);
            b.replaceChildren(pill);
          } else {
            setText(pill, pillText);
            if (pill.className !== pillClass) pill.className = pillClass;
          }
        } else {
          if (view === "active") {
            delete a.dataset.since;
            setText(a, shortTime(r.at));
          } else if (a.dataset.since !== String(r.at)) {
            a.dataset.since = String(r.at);
          }
          if (view === "queue") {
            delete b.dataset.since;
            if (b.dataset.until !== String(r.deadline))
              b.dataset.until = String(r.deadline);
            if (b.className !== "amber") b.className = "amber";
          } else {
            delete b.dataset.until;
            if (b.className) b.className = "";
            if (b.dataset.since !== String(r.at))
              b.dataset.since = String(r.at);
          }
        }
        for (let j = 0; j < tr.cells.length; j++) {
          const colName = t(headings[view][j]);
          if (tr.cells[j].dataset.name !== colName)
            tr.cells[j].dataset.name = colName;
        }
      },
    );
    if (departing) {
      const newRows = Array.from(itemsEl.children);
      const byKey = new Map(newRows.map((tr) => [tr.dataset.rowKey, tr]));
      let target = null;
      for (const k of afterKeys) {
        target = byKey.get(k)?.querySelector("button.caller") || null;
        if (target) break;
      }
      if (!target) {
        for (const k of beforeKeys) {
          target = byKey.get(k)?.querySelector("button.caller") || null;
          if (target) break;
        }
      }
      if (!target) {
        for (let j = focusedIndex; j < newRows.length; j++) {
          target = newRows[j].querySelector("button.caller");
          if (target) break;
        }
      }
      if (!target) {
        for (
          let j = Math.min(focusedIndex, newRows.length) - 1;
          j >= 0;
          j--
        ) {
          target = newRows[j].querySelector("button.caller");
          if (target) break;
        }
      }
      if (!target)
        target = $("tabs").querySelector('[data-view][aria-pressed="true"]');
      target?.focus({ preventScroll: true });
    }
    show("empty", !slice.length);
    set("emptyLabel", t("empty" + suffix()));
    set("tableInfo", t("info" + suffix()));
    show("pager", data.length > size);
    $("prev").disabled = !page;
    $("next").disabled = start + size >= data.length;
    set("page", page + 1 + " / " + Math.ceil(data.length / size));
    clocks();
  }
  function clocks() {
    if (!state || document.hidden) return;
    const now =
      state.now +
      (paused || stale ? 0 : Math.min(performance.now() - lastTime, 3000));
    let longest = 0;
    for (const r of state.queue) longest = Math.max(longest, now - r.at);
    set("longest", seconds(longest));
    document
      .querySelectorAll("[data-since]")
      .forEach((n) => (n.textContent = human(now - Number(n.dataset.since))));
    document
      .querySelectorAll("[data-until]")
      .forEach(
        (n) => (n.textContent = seconds(Number(n.dataset.until) - now) + " s"),
      );
  }
  setInterval(() => {
    if (!paused && !stale) clocks();
  }, 250);
  $("prev").onclick = () => {
    page--;
    table();
  };
  $("next").onclick = () => {
    page++;
    table();
  };
  $("tabs").onclick = (e) => {
    const b = e.target.closest("[data-view]");
    if (!b) return;
    view = b.dataset.view;
    page = 0;
    document
      .querySelectorAll("[data-view]")
      .forEach((x) => x.setAttribute("aria-pressed", String(x === b)));
    table();
  };
  $("range").onclick = (e) => {
    const b = e.target.closest("[data-span]");
    if (!b) return;
    span = Number(b.dataset.span);
    document
      .querySelectorAll("[data-span]")
      .forEach((x) => x.setAttribute("aria-pressed", String(x === b)));
    cancelHoverFrame();
    hover = null;
    chart();
  };
  let hover = null,
    chartState = null,
    lastHoverIndex = -1,
    hoverRaf = 0,
    pendingClientX = 0;
  function cancelHoverFrame() {
    if (hoverRaf) {
      cancelAnimationFrame(hoverRaf);
      hoverRaf = 0;
    }
  }
  const graph = $("chart"),
    box = $("plotArea");
  function renderHover() {
    if (!chartState || hover === null) {
      lastHoverIndex = -1;
      chartState?.overlay.setAttribute("display", "none");
      show("tip", false);
      return;
    }
    const {
      points,
      w,
      left,
      right,
      top,
      bottom,
      start,
      end,
      high,
      overlay,
      line,
      dotActive,
      dotQueue,
    } = chartState;
    const i = Math.max(
      0,
      Math.min(
        points.length - 1,
        Math.floor(((hover - left) / (right - left)) * span * 12) -
          span * 12 +
          points.length,
      ),
    );
    if (i === lastHoverIndex) return;
    lastHoverIndex = i;
    const p = points[i],
      px = left + ((p[0] - start) / (end - start)) * (right - left),
      y = (n) => bottom - (n / high) * (bottom - top);
    line.setAttribute("x1", px);
    line.setAttribute("x2", px);
    dotActive.setAttribute("cx", px);
    dotActive.setAttribute("cy", y(p[1]));
    dotQueue.setAttribute("cx", px);
    dotQueue.setAttribute("cy", y(p[2]));
    overlay.removeAttribute("display");
    show("tip", true);
    const tip = $("tip");
    set(
      "tip",
      shortTime(p[0]) +
        "\n" +
        t("peakHint") +
        "  " +
        p[1] +
        "\n" +
        t("queueHint") +
        "  " +
        p[2],
    );
    const tipWidth = tip.offsetWidth;
    tip.style.left =
      Math.max(
        0,
        Math.min(w - tipWidth, px > w * 0.6 ? px - tipWidth - 10 : px + 10),
      ) + "px";
  }
  function chart() {
    if (!state || !box.clientWidth) return;
    const points = state.series.slice(-span * 12);
    if (!points.length) {
      chartState = null;
      lastHoverIndex = -1;
      show("tip", false);
      return;
    }
    const w = box.clientWidth,
      h = box.clientHeight,
      left = 29,
      right = w - 12,
      bottom = h - 25,
      top = 9;
    const end = points.at(-1)[0] + 5000,
      start = end - span * 60000;
    const peak = Math.max(
      state.limit,
      ...points.map((p) => Math.max(p[1], p[2])),
    );
    const step = Math.max(1, Math.ceil(peak / 5)),
      high = step * Math.ceil(peak / step);
    const x = (ms) => left + ((ms - start) / (end - start)) * (right - left),
      y = (n) => bottom - (n / high) * (bottom - top);
    const svg = (tag, attrs = {}, parent = graph) => {
      const node = document.createElementNS("http://www.w3.org/2000/svg", tag);
      for (const [k, v] of Object.entries(attrs)) node.setAttribute(k, v);
      parent.append(node);
      return node;
    };
    graph.replaceChildren();
    graph.setAttribute("viewBox", `0 0 ${w} ${h}`);
    graph.setAttribute("aria-label", t("view", span));
    const defs = svg("defs");
    for (let n = 0; n <= high; n += step) {
      svg("line", {
        x1: left,
        x2: right,
        y1: y(n),
        y2: y(n),
        stroke: "var(--line)",
        "stroke-dasharray": n ? "3 4" : "none",
      });
      svg("text", {
        x: left - 8,
        y: y(n) + 4,
        "text-anchor": "end",
      }).textContent = n;
    }
    const count = w > 560 ? 6 : w > 360 ? 4 : 3;
    for (let i = 0; i <= count; i++) {
      const tm = start + ((end - start) * i) / count;
      svg("text", {
        x: x(tm),
        y: h - 3,
        "text-anchor": i === 0 ? "start" : i === count ? "end" : "middle",
      }).textContent = shortTime(tm, false);
    }
    for (const [idx, color] of [
      [1, "var(--teal)"],
      [2, "var(--hot)"],
    ]) {
      const gradient = svg(
        "linearGradient",
        { id: "fill" + idx, x1: 0, x2: 0, y1: 0, y2: 1 },
        defs,
      );
      for (const [offset, opacity] of [
        [0, 0.19],
        [1, 0.015],
      ])
        svg(
          "stop",
          { offset, "stop-color": color, "stop-opacity": opacity },
          gradient,
        );
      let path = "M" + x(points[0][0]) + " " + y(points[0][idx]);
      for (let i = 1; i < points.length; i++)
        path += "H" + x(points[i][0]) + "V" + y(points[i][idx]);
      path += "H" + right;
      svg("path", {
        d: path + "V" + bottom + "H" + x(points[0][0]) + "Z",
        fill: "url(#fill" + idx + ")",
      });
      if (idx === 1 || points.some((p) => p[2] > 0))
        svg("path", {
          d: path,
          stroke: color,
          fill: "none",
          "stroke-width": 1.8,
          "stroke-linejoin": "round",
        });
      svg("circle", {
        cx: right,
        cy: y(points.at(-1)[idx]),
        r: 3.3,
        fill: color,
      });
    }
    const overlay = svg("g", { display: "none" });
    const line = svg(
      "line",
      {
        y1: top,
        y2: bottom,
        stroke: "var(--muted)",
        "stroke-dasharray": "3 3",
      },
      overlay,
    );
    const dotActive = svg(
      "circle",
      { r: 3, fill: "var(--teal)" },
      overlay,
    );
    const dotQueue = svg(
      "circle",
      { r: 3, fill: "var(--hot)" },
      overlay,
    );
    chartState = {
      points,
      w,
      h,
      left,
      right,
      top,
      bottom,
      start,
      end,
      high,
      overlay,
      line,
      dotActive,
      dotQueue,
    };
    lastHoverIndex = -1;
    renderHover();
  }
  box.onpointermove = (e) => {
    pendingClientX = e.clientX;
    if (hoverRaf) return;
    hoverRaf = requestAnimationFrame(() => {
      hoverRaf = 0;
      if (!chartState) return;
      hover = pendingClientX - box.getBoundingClientRect().left;
      renderHover();
    });
  };
  box.onpointerleave = box.onblur = () => {
    cancelHoverFrame();
    hover = null;
    renderHover();
  };
  box.onkeydown = (e) => {
    if (!["ArrowLeft", "ArrowRight", "Escape"].includes(e.key)) return;
    e.preventDefault();
    cancelHoverFrame();
    hover =
      e.key === "Escape"
        ? null
        : Math.max(
            29,
            Math.min(
              box.clientWidth - 12,
              (hover ?? box.clientWidth - 12) +
                ((e.key === "ArrowLeft" ? -1 : 1) * (box.clientWidth - 41)) /
                  (span * 12),
            ),
          );
    renderHover();
  };
  new ResizeObserver(() => {
    if (state) chart();
  }).observe(box);
  function populateCallers(focusCode = "") {
    const ids = new Set([...Object.keys(editing.aliases), ...callers.keys()]);
    for (const rows of [state.active, state.queue, state.recent]) {
      for (const { caller } of rows) if (caller) ids.add(caller);
    }
    if (focusCode) ids.add(focusCode);
    for (const id of ids) {
      let row = editing.rows.get(id);
      if (!row) {
        row = element("div", undefined, "alias-row");
        const label = element("input"),
          remove = element("button", "×");
        label.maxLength = 48;
        label.autocomplete = "off";
        label.value = editing.aliases[id] || "";
        title(remove, t("remove"));
        remove.type = "button";
        remove.disabled = !label.value;
        label.oninput = () => (remove.disabled = !label.value);
        remove.onclick = () => {
          label.value = "";
          remove.disabled = true;
          label.focus();
        };
        row.append(element("span"), label, remove);
        editing.rows.set(id, row);
        $("aliasRows").append(row);
      }
      const info = callers.get(id);
      const [hint, label] = row.children;
      hint.textContent = info?.mask || id;
      hint.title = id;
      label.placeholder = info?.name || t("label");
      title(label, t("label") + " · " + (info?.name || hint.textContent));
    }
    show("noCallers", !editing.rows.size);
    return editing.rows.get(focusCode);
  }
  function configStamp(c) {
    return JSON.stringify([
      c.max_concurrency ?? 10,
      c.max_account_concurrency ?? 0,
      c.max_queue,
      c.wait_timeout,
      c.timezone,
      Object.entries(c.caller_aliases || {}).sort(),
    ]);
  }
  let editorSession = 0;
  const localZone = Intl.DateTimeFormat().resolvedOptions().timeZone;
  show("useLocalZone", Boolean(localZone));
  function updateZoneInput() {
    const custom = $("cfgZone").value === "__custom__";
    show("cfgCustomZone", custom);
    $("cfgCustomZone").required = custom;
  }
  function selectZone(value) {
    const zone = value.trim();
    $("cfgZone").value = zone;
    $("cfgCustomZone").value = "";
    if (!$("cfgZone").value) {
      $("cfgZone").value = "__custom__";
      $("cfgCustomZone").value = zone;
    }
    updateZoneInput();
  }
  $("cfgZone").onchange = updateZoneInput;
  $("useLocalZone").onclick = () => selectZone(localZone);
  async function openSettings(focusCode = "") {
    if (!state || $("editor").open) return;
    const current = session;
    editing = null;
    $("save").disabled = true;
    $("aliasRows").replaceChildren();
    $("aliases").open = false;
    $("cfgAccount").value = state.accountLimit || 0;
    $("cfgLimit").value = state.limit;
    $("cfgQueue").value = state.queueLimit;
    $("cfgWait").value = state.timeoutMs / 1000;
    selectZone(state.timezone);
    message("formError", "");
    $("config")
      .querySelectorAll("input, select, #useLocalZone")
      .forEach((n) => (n.disabled = true));
    $("editor").showModal();
    const opening = ++editorSession;
    try {
      const [cfg, live] = await Promise.all([
        request(configPath),
        request(api),
      ]);
      if (current !== session || opening !== editorSession || !$("editor").open)
        return;
      $("cfgAccount").value = live.accountLimit || 0;
      $("cfgLimit").value = live.limit;
      $("cfgQueue").value = live.queueLimit;
      $("cfgWait").value = live.timeoutMs / 1000;
      selectZone(live.timezone);
      editing = {
        stamp: configStamp(cfg),
        aliases: cfg.caller_aliases || {},
        rows: new Map(),
      };
      const focus = populateCallers(focusCode);
      if (focus) $("aliases").open = true;
      $("config")
        .querySelectorAll("input, select, #useLocalZone")
        .forEach((n) => (n.disabled = false));
      $("save").disabled = false;
      focus?.children[1].focus();
    } catch (e) {
      if (current === session && opening === editorSession) {
        if (e.message === "badKey") lock(reason(e));
        else message("formError", reason(e));
      }
    }
  }
  $("settings").onclick = () => openSettings();
  $("discard").onclick = $("closeEditor").onclick = () => {
    if (!saving) $("editor").close();
  };
  $("editor").oncancel = (e) => {
    if (saving) e.preventDefault();
  };
  $("config").onsubmit = async (e) => {
    e.preventDefault();
    if (!editing || saving) return;
    const current = session;
    saving = true;
    $("save").disabled = true;
    set("save", t("saving"));
    message("formError", "");
    try {
      const limit = Number($("cfgLimit").value),
        accountLimit = Number($("cfgAccount").value),
        queue = Number($("cfgQueue").value),
        wait = Math.round(Number($("cfgWait").value) * 1000);
      const timezone = ($("cfgZone").value === "__custom__"
        ? $("cfgCustomZone").value
        : $("cfgZone").value).trim();
      const offset = offsetMinutes(timezone);
      if (
        !timezone ||
        /^local$/i.test(timezone) ||
        Number.isNaN(offset) ||
        (offset === null && /^[+-]/.test(timezone))
      ) throw new Error("timeZoneWarning");
      if (offset === null) {
        try {
          new Intl.DateTimeFormat("en", { timeZone: timezone });
        } catch {
          throw new Error("timeZoneWarning");
        }
      }
      function readLabels() {
        const aliases = {};
        for (const [id, row] of editing.rows) {
          const label = row.children[1].value.trim();
          if (!label) continue;
          if (
            !/^[0-9a-f]{12}$/.test(id) ||
            unsafeLabel(label) ||
            callers.has(callerID(label))
          ) {
            $("aliases").open = true;
            throw new Error("badAliases");
          }
          aliases[id] = label;
        }
        if (Object.keys(aliases).length > 4096) throw new Error("badAliases");
        return aliases;
      }
      const aliases = readLabels();
      const fresh = await request(configPath);
      if (current !== session) return;
      if (configStamp(fresh) !== editing.stamp) throw new Error("conflict");
      const patch = {
        max_concurrency: limit,
        max_account_concurrency: accountLimit,
        max_queue: queue,
        wait_timeout: wait + "ms",
        timezone,
      };
      if (Object.keys(aliases).length || Object.keys(editing.aliases).length)
        patch.caller_aliases = Object.keys(aliases).length ? aliases : null;
      await request(configPath, {
        method: "PATCH",
        body: JSON.stringify(patch),
      });
      for (let i = 0; i < 12; i++) {
        await new Promise((resolve) => setTimeout(resolve, 300));
        if (current !== session) return;
        const s = await request(api);
        if (
          s.limit === limit &&
          s.accountLimit === accountLimit &&
          s.queueLimit === queue &&
          s.timeoutMs === wait &&
          s.timezone === timezone &&
          !s.warning
        ) {
          if (current !== session) return;
          const confirmed = await request(configPath);
          if (current !== session) return;
          if (configStamp(confirmed) !== configStamp(patch))
            throw new Error("conflict");
          state = s;
          lastTime = performance.now();
          stale = false;
          render();
          $("editor").close();
          notify(t("saved"));
          return;
        }
      }
      throw new Error("pending");
    } catch (e) {
      if (current === session) {
        if (e.message === "badKey") lock(reason(e));
        else message("formError", reason(e));
      }
    } finally {
      if (current === session) {
        saving = false;
        $("save").disabled = false;
        set("save", t("save"));
      }
    }
  };
  const scheme = window.matchMedia("(prefers-color-scheme: dark)");
  function matchScheme() {
    if (!document.documentElement.hasAttribute("data-cpamp-plugin-host"))
      document.documentElement.dataset.theme = scheme.matches
        ? "dark"
        : "white";
  }
  matchScheme();
  scheme.addEventListener("change", matchScheme);
  labels();
  identify();
})();
