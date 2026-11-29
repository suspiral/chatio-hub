import { renderMarkdown, renderStreamingBlocks } from "./markdown.js";

(function () {
  if (window.__CHATIO_HUB_WIDGET_LOADED__) return;
  window.__CHATIO_HUB_WIDGET_LOADED__ = true;

  var initialConfig = window.ChatioHub || {};

  var t = {
    launcherLabel: "开始对话",
    launcherFallback: "CHATIOHUB",
    sendButton: "发送",
    sending: "...",
    welcomeMessage: "你好，有什么可以帮助你？",
    placeholder: "输入你的问题...",
    ariaLabel: "打开对话",
    ariaClose: "关闭对话",
    statusConnecting: "连接中...",
    statusOffline: "离线",
    statusOnline: "在线",
    errorConnect: "无法连接到 ChatioHub 服务",
    errorResponse: "服务响应格式错误",
    errorRequest: "请求失败：",
    errorLoad: "加载失败",
    senderVisitor: "访客",
    senderAdmin: "客服",
    senderAssistant: "AI",
    senderSystem: "系统"
  };

  function detectApiBase() {
    var pageIsLocal = window.location.hostname === "localhost" || window.location.hostname === "127.0.0.1";
    if (pageIsLocal) return "http://localhost:8080";

    var script = document.currentScript;
    if (script && script.src) {
      try {
        return new URL(script.src, document.baseURI).origin;
      } catch (error) {
        console.warn("[ChatioHub] Unable to infer API origin from widget script", error);
      }
    }
    return window.location.origin;
  }

  var config = {
    siteKey: initialConfig.siteKey || "site_demo",
    apiBase: trimTrailingSlash(initialConfig.apiBase || detectApiBase()),
    title: initialConfig.title || "ChatioHub",
    launcherLabel: initialConfig.launcherLabel || t.launcherLabel,
    launcherStyle: initialConfig.launcherStyle || "pill",
    rotatingText: initialConfig.rotatingText || "",
    launcherMark: initialConfig.launcherMark || "AI",
    primaryColor: initialConfig.primaryColor || "#2563eb",
    pollIntervalMs: initialConfig.pollIntervalMs || 2000,
    position: initialConfig.position || "bottom-right",
    theme: initialConfig.theme || "light",
    mockScenario: initialConfig.mockScenario || "live",
  };

  var RING_INTRO_DEGREES = -1080;

  var state = {
    open: false,
    booted: false,
    loading: false,
    sending: false,
    error: "",
    settings: null,
    messages: [],
    visitorId: readOrCreateVisitorId(),
    conversationId: initialConfig.mockScenario && initialConfig.mockScenario !== "live"
      ? "mock_conversation"
      : getStored(storageKey("conversation_id")),
    pollTimer: null,
    configPollTimer: null,
    sse: null,
    sseReconnectTimer: null,
    sseReconnectAttempts: 0,
    sseReconnectBackoff: 1000,
    sseLastEventId: null,
    lastFailedSend: null,
    launcherScrollBound: false,
    launcherScrollFrame: 0,
    launcherIntro: false,
    launcherIntroTimer: null,
    ringIntro: false,
    ringIntroTimer: null,
    ringIntroFrame: 0,
    ringIntroStartedAt: 0,
    streamRenderFrame: 0,
    pendingStreamIds: {},
    rotationSpeed: 0.5,
    launcherRotationBase: 0,
    launcherScrollOriginY: null,
    destroyed: false,
  };

  var host = document.createElement("div");
  host.id = "chatio-hub-widget";
  var shadow = host.attachShadow({ mode: "open" });
  shadow.innerHTML = [
    "<style>",
    ":host{--chatio-color:" + escapeCss(config.primaryColor) + ";font-family:'Microsoft YaHei UI','PingFang SC','Noto Sans CJK SC',ui-sans-serif,system-ui,sans-serif;color:#111827}",
    ".wrap{position:fixed;z-index:2147483000;right:20px;bottom:20px}",
    ".wrap[data-side='left']{left:20px;right:auto}",
    ".wrap[data-open='true'] .launcher{display:none}",
    ".launcher{height:48px;min-width:92px;border:0;border-radius:999px;background:var(--chatio-color);color:#fff;font-size:15px;font-weight:700;box-shadow:0 16px 40px rgba(15,23,42,.22);cursor:pointer;padding:0 18px;display:flex;align-items:center;justify-content:center;opacity:0;transition:opacity .3s}",
    ".launcher[data-ready='true']{opacity:1;transition:opacity .3s}",
    ".launcher:not(.circle-with-text){transition:transform .2s,box-shadow .2s}",
    ".wrap[data-intro='true'] .launcher{animation:chatioLauncherScale 2s cubic-bezier(.16,1,.3,1) both}",
    "@keyframes chatioLauncherScale{0%{transform:scale(1.5)}100%{transform:scale(1)}}",
    ".launcher:hover{transform:scale(1.05)}",
    ".launcher.bubble-launcher{position:relative}",
    ".launcher.bubble-launcher::after{content:'';position:absolute;right:14px;bottom:-5px;width:14px;height:14px;background:inherit;border-radius:50%;clip-path:polygon(0 0,100% 100%,0 100%)}",
    ".launcher.circle-with-text{width:118px;height:118px;min-width:0;padding:0;border-radius:50%;display:flex;align-items:center;justify-content:center;position:relative;background:transparent;border:0;box-shadow:none;color:var(--chatio-color);overflow:visible}",
    ".launcher.circle-with-text:hover{transform:scale(1.04)}",
    ".launcher.circle-with-text .icon{z-index:2;position:absolute;top:50%;left:50%;transform:translate(-50%,-50%);width:42px;height:42px;border-radius:50%;display:flex;align-items:center;justify-content:center;background:rgba(255,255,255,.82);border:1px solid color-mix(in srgb,var(--chatio-color) 24%,transparent);color:var(--chatio-color);font-size:12px;font-weight:900;line-height:1;box-shadow:0 10px 30px rgba(15,23,42,.12);transition:background .2s,box-shadow .2s}",
    ".launcher.circle-with-text .icon[data-clear='true']{background:transparent!important;border:0!important;box-shadow:none!important}",
    ".launcher.circle-with-text:hover .icon{background:#fff;box-shadow:0 14px 34px rgba(15,23,42,.16)}",
    ".launcher.circle-with-text:hover .icon[data-clear='true']{background:transparent!important;box-shadow:none!important}",
    ".launcher.circle-with-text>svg{position:absolute;top:0;left:0;width:100%;height:100%;overflow:visible;will-change:transform;transition:opacity .3s}",
    ".launcher.circle-with-text text{font-family:'Microsoft YaHei UI','PingFang SC','Noto Sans CJK SC',ui-sans-serif,system-ui,sans-serif;text-transform:uppercase}",
    ".chatio-icon{display:block;position:static;width:1.25em;height:1.25em;stroke:currentColor;fill:none;stroke-width:2.2;stroke-linecap:round;stroke-linejoin:round}",
    ".launcher.circle-with-text .icon .chatio-icon{width:58%;height:58%}",
    ".panel{display:none;width:380px;max-width:calc(100vw - 32px);height:560px;max-height:calc(100vh - 96px);background:#fff;border:1px solid #e5e7eb;border-radius:16px;box-shadow:0 24px 70px rgba(15,23,42,.24);overflow:hidden}",
    ".panel[data-open='true']{display:flex;flex-direction:column}",
    ".panel[data-layout='sidebar']{height:calc(100vh - 40px);max-height:calc(100vh - 40px);border-radius:16px}",
    ".panel[data-layout='fullscreen']{width:100vw!important;max-width:none!important;height:100vh!important;max-height:none!important;border-radius:0;border:0;position:fixed;top:0;left:0;right:0;bottom:0}",
    ".header{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:14px 16px;background:var(--chatio-color);color:#fff}",
    ".title{margin:0;font-size:15px;font-weight:800;line-height:1.2}",
    ".status{margin:4px 0 0;font-size:12px;opacity:.85}",
    ".close{width:32px;height:32px;border:0;border-radius:8px;background:rgba(255,255,255,.16);color:#fff;font-size:20px;line-height:1;cursor:pointer}",
    ".messages{flex:1;overflow:auto;padding:16px;background:#f8fafc}",
    ".empty{padding:12px;border:1px dashed #cbd5e1;border-radius:10px;color:#64748b;font-size:13px;line-height:1.5;background:#fff}",
    ".bubble{max-width:82%;margin:0 0 10px;padding:10px 12px;border-radius:14px;font-size:14px;line-height:1.45;word-wrap:break-word;white-space:pre-wrap}",
    ".bubble.visitor{margin-left:auto;background:var(--chatio-color);color:#fff;border-bottom-right-radius:4px}",
    ".bubble.assistant,.bubble.system,.bubble.admin{margin-right:auto;background:#fff;color:#111827;border:1px solid #e5e7eb;border-bottom-left-radius:4px}",
    ".meta{display:block;margin-bottom:4px;font-size:11px;font-weight:700;opacity:.64;text-transform:uppercase;letter-spacing:.04em}",
    ".message-content{min-width:0}",
    ".markdown-content{white-space:normal;overflow-wrap:anywhere}",
    ".markdown-content .md-block>:first-child{margin-top:0}",
    ".markdown-content .md-block>:last-child{margin-bottom:0}",
    ".markdown-content .md-block+.md-block{margin-top:8px}",
    ".markdown-content>:first-child{margin-top:0}",
    ".markdown-content>:last-child{margin-bottom:0}",
    ".markdown-content p{margin:0 0 8px}",
    ".markdown-content h1,.markdown-content h2,.markdown-content h3,.markdown-content h4{margin:12px 0 6px;font-weight:800;line-height:1.3}",
    ".markdown-content h1{font-size:18px}.markdown-content h2{font-size:16px}.markdown-content h3{font-size:15px}.markdown-content h4{font-size:14px}",
    ".markdown-content ul,.markdown-content ol{margin:6px 0 8px;padding-left:20px}.markdown-content li{margin:3px 0}",
    ".markdown-content blockquote{margin:8px 0;padding:6px 10px;border-left:3px solid #cbd5e1;background:#f8fafc;color:#475569}",
    ".markdown-content code{padding:1px 4px;border-radius:4px;background:#f1f5f9;color:#b91c1c;font:12px/1.5 ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace}",
    ".markdown-content pre{max-width:100%;margin:8px 0;padding:10px;overflow-x:auto;border-radius:7px;background:#0f172a;color:#e2e8f0;white-space:pre}",
    ".markdown-content pre code{padding:0;background:transparent;color:inherit;font-size:12px}",
    ".markdown-content a{color:#1d4ed8;text-decoration:underline;text-underline-offset:2px}",
    ".markdown-content hr{margin:10px 0;border:0;border-top:1px solid #e2e8f0}",
    ".markdown-table-wrap{max-width:100%;margin:8px 0;overflow-x:auto}.markdown-content table{width:100%;border-collapse:collapse;font-size:12px}.markdown-content th,.markdown-content td{padding:5px 7px;border:1px solid #e2e8f0;text-align:left}.markdown-content th{background:#f8fafc;font-weight:700}",
    ".processing-trace{margin-top:9px;padding:9px;background:#f8fafc;border:1px solid #e2e8f0;border-radius:8px;font-size:12px;white-space:normal}",
    ".processing-header{font-weight:700;color:#475569;margin-bottom:7px}",
    ".processing-steps{display:flex;flex-direction:column;gap:5px}",
    ".processing-step{padding:7px 8px;background:#fff;border:1px solid #e2e8f0;border-radius:6px;color:#64748b}",
    ".processing-step[data-type='tool']{border-color:#bfdbfe;background:#eff6ff}",
    ".processing-step-head{display:flex;align-items:flex-start;justify-content:space-between;gap:8px}",
    ".processing-step-title{min-width:0;font-weight:700;color:#334155}",
    ".processing-duration{flex:none;color:#94a3b8;font-size:10px;line-height:1.5}",
    ".processing-summary{margin-top:2px;font-size:11px;color:#64748b;line-height:1.45}",
    ".processing-tool{display:flex;align-items:center;gap:5px;margin-bottom:5px;min-width:0}",
    ".processing-tool-label{flex:none;padding:1px 5px;border-radius:4px;background:#dbeafe;color:#1d4ed8;font-size:10px;font-weight:700}",
    ".processing-tool-name{min-width:0;overflow:hidden;text-overflow:ellipsis;color:#1e40af;font:600 10px/1.5 ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace;white-space:nowrap}",
    ".processing-status{display:inline-flex;margin-top:5px;padding:1px 5px;border-radius:4px;font-size:10px;font-weight:700}",
    ".processing-status[data-status='running']{background:#dbeafe;color:#1d4ed8}",
    ".processing-status[data-status='success']{background:#dcfce7;color:#166534}",
    ".processing-status[data-status='failed']{background:#fee2e2;color:#991b1b}",
    ".processing-status[data-status='skipped']{background:#f1f5f9;color:#475569}",
    ".live-steps{margin:0 0 8px}",
    ".live-step-dot{display:inline-block;width:6px;height:6px;margin-right:5px;border-radius:50%;background:#2563eb;animation:chatioStepPulse 1.2s ease-in-out infinite}",
    "@keyframes chatioStepPulse{0%,100%{opacity:1}50%{opacity:.35}}",
    ".error{display:none;margin:0;padding:8px 12px;background:#fef2f2;color:#991b1b;font-size:12px;border-top:1px solid #fecaca}",
    ".error[data-show='true']{display:block}",
    ".composer{display:flex;gap:8px;padding:12px;border-top:1px solid #e5e7eb;background:#fff}",
    ".input{flex:1;min-width:0;height:40px;border:1px solid #d1d5db;border-radius:10px;padding:0 12px;font-size:14px;outline:none}",
    ".input:focus{border-color:var(--chatio-color);box-shadow:0 0 0 3px color-mix(in srgb,var(--chatio-color) 20%,transparent)}",
    ".send{width:72px;height:40px;border:0;border-radius:10px;background:var(--chatio-color);color:#fff;font-weight:700;cursor:pointer}",
    ".send:disabled{opacity:.6;cursor:not-allowed}",
    ":host([data-theme='dark']){color:#e5e7eb}",
    ":host([data-theme='dark']) .panel{background:#111827;border-color:#334155}",
    ":host([data-theme='dark']) .messages{background:#0f172a}",
    ":host([data-theme='dark']) .empty,:host([data-theme='dark']) .bubble.assistant,:host([data-theme='dark']) .bubble.system,:host([data-theme='dark']) .bubble.admin{background:#1e293b;border-color:#334155;color:#e5e7eb}",
    ":host([data-theme='dark']) .processing-trace{background:#0f172a;border-color:#334155}",
    ":host([data-theme='dark']) .processing-header{color:#cbd5e1}",
    ":host([data-theme='dark']) .processing-step{background:#1e293b;border-color:#334155}",
    ":host([data-theme='dark']) .processing-step[data-type='tool']{background:#172554;border-color:#1e40af}",
    ":host([data-theme='dark']) .processing-step-title{color:#e2e8f0}",
    ":host([data-theme='dark']) .processing-summary{color:#94a3b8}",
    ":host([data-theme='dark']) .processing-tool-label{background:#1e3a8a;color:#bfdbfe}",
    ":host([data-theme='dark']) .processing-tool-name{color:#bfdbfe}",
    ":host([data-theme='dark']) .markdown-content blockquote,:host([data-theme='dark']) .markdown-content th{background:#0f172a;color:#cbd5e1;border-color:#334155}",
    ":host([data-theme='dark']) .markdown-content code{background:#334155;color:#fca5a5}",
    ":host([data-theme='dark']) .markdown-content pre{background:#020617;color:#e2e8f0}",
    ":host([data-theme='dark']) .markdown-content a{color:#93c5fd}",
    ":host([data-theme='dark']) .markdown-content th,:host([data-theme='dark']) .markdown-content td,:host([data-theme='dark']) .markdown-content hr{border-color:#334155}",
    ":host([data-theme='dark']) .composer{background:#111827;border-color:#334155}",
    ":host([data-theme='dark']) .input{background:#0f172a;border-color:#475569;color:#f8fafc}",
    "@media (prefers-reduced-motion:reduce){.launcher,.launcher.circle-with-text .icon{transition:none;animation:none!important}.launcher.circle-with-text>svg{animation:none!important;transform:none!important}}",
    "@media (max-width:480px){.wrap{right:16px;bottom:16px}.wrap[data-side='left']{left:16px}.launcher.circle-with-text{width:92px;height:92px}.launcher.circle-with-text .icon{width:34px;height:34px;font-size:10px}.panel{width:calc(100vw - 32px);height:calc(100vh - 88px)}}",
    "</style>",
    "<div class='wrap' data-side='right'>",
    "<button class='launcher' type='button' ></button>",
    "<section class='panel' data-open='false' role='dialog' aria-label='客服对话' aria-hidden='true'>",
    "<header class='header'><div><p class='title'></p><p class='status'></p></div><button class='close' type='button' >x</button></header>",
    "<div class='messages' role='log' aria-live='polite'></div>",
    "<p class='error'></p>",
    "<form class='composer'><input class='input' autocomplete='off' maxlength='4000' /><button class='send' type='submit'>发送</button></form>",
    "</section>",
    "</div>",
  ].join("");

  var elements = {
    wrap: shadow.querySelector(".wrap"),
    launcher: shadow.querySelector(".launcher"),
    panel: shadow.querySelector(".panel"),
    title: shadow.querySelector(".title"),
    status: shadow.querySelector(".status"),
    close: shadow.querySelector(".close"),
    messages: shadow.querySelector(".messages"),
    error: shadow.querySelector(".error"),
    form: shadow.querySelector(".composer"),
    input: shadow.querySelector(".input"),
    send: shadow.querySelector(".send"),
  };

  elements.launcher.setAttribute("aria-label", t.ariaLabel);
  elements.close.setAttribute("aria-label", t.ariaClose);
  elements.launcher.addEventListener("click", toggle);
  elements.close.addEventListener("click", close);
  elements.form.addEventListener("submit", function (event) {
    event.preventDefault();
    // Enter is handled by the input keydown listener (with IME guard); this
    // handler now only fires for the Send button click.
    sendMessage();
  });
  // Enter-to-send with IME guard: when a Chinese IME is composing (selecting
  // candidates), Enter confirms the candidate and must NOT send the message.
  elements.input.addEventListener("keydown", function (event) {
    if (event.key === "Enter" && !event.shiftKey && !event.isComposing) {
      event.preventDefault();
      sendMessage();
    }
  });

  elements.input.placeholder = t.placeholder;

  document.addEventListener("DOMContentLoaded", mount);
  if (document.readyState !== "loading") mount();

  window.ChatioHub = Object.assign({}, initialConfig, {
    open: open,
    close: close,
    toggle: toggle,
    refresh: refreshMessages,
    destroy: destroy,
  });

  function mount() {
    if (state.destroyed || !document.body || document.getElementById("chatio-hub-widget")) return;
    document.body.appendChild(host);
    fetchInitialSettings().then(function () {
      if (state.destroyed) return;
      elements.launcher.dataset.ready = "true";
      startLauncherIntro();
      emitState("mounted");
    });
  }

  function destroy() {
    if (state.destroyed) return;
    state.destroyed = true;
    state.open = false;

    document.removeEventListener("DOMContentLoaded", mount);
    stopPolling();
    stopConfigPolling();
    disconnectSSE();
    cleanupScrollRotation();

    if (state.launcherIntroTimer) {
      window.clearTimeout(state.launcherIntroTimer);
      state.launcherIntroTimer = null;
    }
    if (state.ringIntroTimer) {
      window.clearTimeout(state.ringIntroTimer);
      state.ringIntroTimer = null;
    }
    if (state.ringIntroFrame) {
      window.cancelAnimationFrame(state.ringIntroFrame);
      state.ringIntroFrame = 0;
    }
    if (state.streamRenderFrame) {
      window.cancelAnimationFrame(state.streamRenderFrame);
      state.streamRenderFrame = 0;
    }
    state.pendingStreamIds = {};

    if (host.parentNode) host.parentNode.removeChild(host);
    emitState("destroyed");
    window.ChatioHub = initialConfig;
    window.__CHATIO_HUB_WIDGET_LOADED__ = false;
  }

  function emitState(status, detail) {
    var payload = Object.assign({ status: status }, detail || {});
    try {
      window.dispatchEvent(new CustomEvent("chatio:widget-state", { detail: payload }));
    } catch (error) {
      // CustomEvent may be unavailable in very old embed hosts.
    }
  }

  function startLauncherIntro() {
    state.launcherIntro = true;
    state.ringIntro = true;
    state.ringIntroStartedAt = 0;
    state.launcherRotationBase = 0;
    state.launcherScrollOriginY = null;
    if (state.launcherIntroTimer) window.clearTimeout(state.launcherIntroTimer);
    if (state.ringIntroTimer) window.clearTimeout(state.ringIntroTimer);
    if (state.ringIntroFrame) window.cancelAnimationFrame(state.ringIntroFrame);
    renderShell();

    state.launcherIntroTimer = window.setTimeout(function () {
      state.launcherIntro = false;
      state.launcherIntroTimer = null;
      elements.wrap.dataset.intro = "false";
    }, 2000);

    if (shadow.getElementById("chatio-launcher-svg")) {
      startRingIntroAnimation();
    } else {
      state.ringIntro = false;
      elements.wrap.dataset.ringIntro = "false";
    }
  }

  async function fetchInitialSettings() {
    try {
      var settings = await fetchJson("/api/widget/config?site_key=" + encodeURIComponent(config.siteKey));
      if (!state.destroyed) state.settings = settings;
    } catch (error) {
      console.error("Failed to load initial settings:", error);
    }
  }

  function renderShell() {
    if (state.destroyed) return;
    var settings = state.settings || {};
    var app = settings.appearance || {};
    var title = initialConfig.title || settings.site_name || config.title;
    var color = appearanceValue(initialConfig.primaryColor, app.primary_color, settings.primary_color, config.primaryColor);
    var side = getSide(appearanceValue(initialConfig.position, app.position, settings.position, config.position));
    var launcherStyle = appearanceValue(initialConfig.launcherStyle, app.launcher_type, settings.launcher_style, config.launcherStyle);
    var hasWordmarkRing = launcherStyle === "wordmark-ring" || launcherStyle === "circle-with-text" || launcherStyle === "rotating";
    var hasRingText = appearanceValue(initialConfig.rotatingText, app.rotation_text, settings.rotating_text, config.launcherLabel);
    var shouldRingIntro = state.ringIntro && hasWordmarkRing && app.enable_rotation !== false && Boolean(app.enable_rotation || hasRingText);

    host.style.setProperty("--chatio-color", color);
    host.dataset.theme = config.theme === "dark" ? "dark" : "light";
    elements.wrap.dataset.side = side;
    elements.wrap.dataset.open = String(state.open);
    elements.wrap.dataset.intro = String(state.launcherIntro);
    elements.wrap.dataset.ringIntro = String(shouldRingIntro);
    renderLauncher();
    elements.title.textContent = title;
    elements.status.textContent = state.loading ? t.statusConnecting : state.error ? t.statusOffline : t.statusOnline;
    elements.panel.dataset.open = String(state.open);
    elements.panel.dataset.layout = app.panel_layout || "popup";
    elements.panel.setAttribute("aria-hidden", String(!state.open));
    renderMessages();
    renderError();
    renderComposer();
  }

  function renderLauncher() {
    var settings = state.settings || {};
    var app = settings.appearance || {};
    var style = appearanceValue(initialConfig.launcherStyle, app.launcher_type, settings.launcher_style, config.launcherStyle);
    var rotatingText = appearanceValue(initialConfig.rotatingText, app.rotation_text, settings.rotating_text, config.launcherLabel);
    var size = appearanceValue(initialConfig.launcherSize, app.size, settings.launcher_size, 60);
    var bgStyle = appearanceValue(initialConfig.backgroundStyle, app.background_style, settings.background_style, "solid");
    var primaryColor = appearanceValue(initialConfig.primaryColor, app.primary_color, settings.primary_color, config.primaryColor);

    elements.launcher.removeAttribute("style");

    if (style === "wordmark-ring" || style === "circle-with-text" || style === "rotating") {
      elements.launcher.className = "launcher circle-with-text";
      elements.launcher.textContent = "";
      elements.launcher.style.width = size + "px";
      elements.launcher.style.height = size + "px";

      var displayText = normalizeLauncherText(rotatingText || config.launcherLabel || config.title);
      var repeatedText = buildRingText(displayText);
      elements.launcher.setAttribute("aria-label", t.ariaLabel);

      var svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
      svg.setAttribute("viewBox", "0 0 " + size + " " + size);
      svg.id = "chatio-launcher-svg";
      svg.setAttribute("aria-hidden", "true");
      svg.style.color = primaryColor;

      // 收紧外圈文字，中央图标仍沿用原来的尺寸。
      var radius = size * 0.3;
      var center = size / 2;
      var path = document.createElementNS("http://www.w3.org/2000/svg", "path");
      path.setAttribute("id", "circlePath");
      path.setAttribute("d", "M " + center + "," + center + " m -" + radius + ",0 a " + radius + "," + radius + " 0 1,1 " + (radius * 2) + ",0 a " + radius + "," + radius + " 0 1,1 -" + (radius * 2) + ",0");
      path.setAttribute("fill", "none");

      var text = document.createElementNS("http://www.w3.org/2000/svg", "text");
      text.setAttribute("font-size", (size * 0.08).toFixed(1));
      text.setAttribute("font-weight", "900");
      text.setAttribute("fill", "currentColor");
      text.setAttribute("letter-spacing", "0");

      var textPath = document.createElementNS("http://www.w3.org/2000/svg", "textPath");
      textPath.setAttribute("href", "#circlePath");
      textPath.setAttributeNS("http://www.w3.org/1999/xlink", "href", "#circlePath");
      textPath.setAttribute("startOffset", "0%");
      textPath.textContent = repeatedText;

      text.appendChild(textPath);
      svg.appendChild(path);
      svg.appendChild(text);

      var iconSpan = document.createElement("span");
      iconSpan.className = "icon";
      iconSpan.style.width = (size * 0.6) + "px";
      iconSpan.style.height = (size * 0.6) + "px";
      iconSpan.style.fontSize = (size * 0.2) + "px";
      if (bgStyle === "transparent") {
        iconSpan.dataset.clear = "true";
        iconSpan.style.background = "transparent";
        iconSpan.style.color = primaryColor;
        iconSpan.style.border = "0";
        iconSpan.style.boxShadow = "none";
      } else if (bgStyle === "translucent") {
        iconSpan.style.background = primaryColor + "cc";
        iconSpan.style.color = "#fff";
      } else {
        iconSpan.style.background = primaryColor;
        iconSpan.style.color = "#fff";
      }
      iconSpan.appendChild(renderIconElement(app.icon_type, app.icon_content));

      elements.launcher.appendChild(svg);
      elements.launcher.appendChild(iconSpan);

      if (app.enable_rotation !== false && (app.enable_rotation || rotatingText)) {
        state.rotationSpeed = app.rotation_speed || 0.5;
        if (state.ringIntro) {
          cleanupScrollRotation(true);
          return;
        }
        initScrollRotation(app.rotation_speed || 0.5);
      } else {
        cleanupScrollRotation();
      }
    } else if (style === "circle") {
      elements.launcher.className = "launcher";
      elements.launcher.textContent = "";
      elements.launcher.style.width = size + "px";
      elements.launcher.style.height = size + "px";
      elements.launcher.style.minWidth = "0";
      elements.launcher.style.padding = "0";
      elements.launcher.style.borderRadius = "50%";
      if (bgStyle === "transparent") {
        elements.launcher.style.background = "transparent";
        elements.launcher.style.color = primaryColor;
        elements.launcher.style.boxShadow = "none";
      } else if (bgStyle === "translucent") {
        elements.launcher.style.background = primaryColor + "cc";
        elements.launcher.style.color = "#fff";
      } else {
        elements.launcher.style.background = primaryColor;
        elements.launcher.style.color = "#fff";
      }
      elements.launcher.appendChild(renderIconElement(app.icon_type, app.icon_content));
      elements.launcher.setAttribute("aria-label", t.ariaLabel);
    } else if (style === "bubble") {
      // Chat-bubble launcher: a rounded pill with a small tail, distinct from
      // the plain pill so it reads as "chat" without a label.
      elements.launcher.className = "launcher bubble-launcher";
      elements.launcher.textContent = "";
      elements.launcher.style.width = "";
      elements.launcher.style.height = (size && size !== 48) ? size + "px" : "";
      elements.launcher.style.minWidth = "";
      elements.launcher.style.padding = "";
      elements.launcher.style.borderRadius = "999px";
      if (bgStyle === "transparent") {
        elements.launcher.style.background = "transparent";
        elements.launcher.style.color = primaryColor;
        elements.launcher.style.boxShadow = "none";
      } else if (bgStyle === "translucent") {
        elements.launcher.style.background = primaryColor + "cc";
        elements.launcher.style.color = "#fff";
      } else {
        elements.launcher.style.background = primaryColor;
        elements.launcher.style.color = "#fff";
      }
      if (app.icon_content) {
        elements.launcher.appendChild(renderIconElement(app.icon_type, app.icon_content));
      } else {
        elements.launcher.textContent = config.launcherLabel;
      }
      elements.launcher.setAttribute("aria-label", t.ariaLabel);
      cleanupScrollRotation();
    } else {
      elements.launcher.className = "launcher";
      elements.launcher.textContent = "";
      elements.launcher.style.width = "";
      elements.launcher.style.height = (size && size !== 48) ? size + "px" : "";
      elements.launcher.style.borderRadius = "";
      if (bgStyle === "transparent") {
        elements.launcher.style.background = "transparent";
        elements.launcher.style.color = primaryColor;
        elements.launcher.style.boxShadow = "none";
      } else if (bgStyle === "translucent") {
        elements.launcher.style.background = primaryColor + "cc";
        elements.launcher.style.color = "#fff";
      } else {
        elements.launcher.style.background = primaryColor;
        elements.launcher.style.color = "#fff";
      }
      // Pill 支持图标 + 文字标签
      if (app.icon_content) {
        elements.launcher.appendChild(renderIconElement(app.icon_type, app.icon_content));
        var labelSpan = document.createElement("span");
        labelSpan.textContent = config.launcherLabel || t.launcherLabel;
        labelSpan.style.marginLeft = "0.5em";
        elements.launcher.appendChild(labelSpan);
      } else {
        elements.launcher.textContent = config.launcherLabel;
      }
      elements.launcher.setAttribute("aria-label", t.ariaLabel);
      cleanupScrollRotation();
    }
  }

  function cleanupScrollRotation(preserveTransform) {
    if (state.launcherScrollFrame) {
      window.cancelAnimationFrame(state.launcherScrollFrame);
      state.launcherScrollFrame = 0;
    }
    if (state.launcherScrollBound) {
      window.removeEventListener("scroll", handleLauncherScroll);
      state.launcherScrollBound = false;
    }
    if (!preserveTransform && state.ringIntroFrame) {
      window.cancelAnimationFrame(state.ringIntroFrame);
      state.ringIntroFrame = 0;
      state.ringIntroStartedAt = 0;
    }
    if (!preserveTransform) {
      state.ringIntro = false;
      elements.wrap.dataset.ringIntro = "false";
      state.launcherRotationBase = 0;
      state.launcherScrollOriginY = null;
    }
    var svg = shadow.getElementById("chatio-launcher-svg");
    if (svg && !preserveTransform) svg.style.transform = "";
  }

  function renderIconElement(iconType, iconContent) {
    if (iconType === "preset") {
      return renderPresetIcon(iconContent);
    }
    var span = document.createElement("span");
    span.textContent = iconContent || "AI";
    return span;
  }

  function renderPresetIcon(iconContent) {
    var icon = iconContent || "chat";
    var svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("viewBox", "0 0 24 24");
    svg.setAttribute("aria-hidden", "true");
    svg.classList.add("chatio-icon");

    if (icon === "bot") {
      appendSvgChild(svg, "path", { d: "M12 8V4" });
      appendSvgChild(svg, "rect", { x: "5", y: "8", width: "14", height: "12", rx: "4" });
      appendSvgChild(svg, "circle", { cx: "9", cy: "14", r: "1" });
      appendSvgChild(svg, "circle", { cx: "15", cy: "14", r: "1" });
      appendSvgChild(svg, "path", { d: "M9 18h6" });
    } else if (icon === "headset") {
      appendSvgChild(svg, "path", { d: "M4 13a8 8 0 0 1 16 0" });
      appendSvgChild(svg, "path", { d: "M4 13v3a2 2 0 0 0 2 2h1v-5H6a2 2 0 0 0-2 2" });
      appendSvgChild(svg, "path", { d: "M20 13v3a2 2 0 0 1-2 2h-1v-5h1a2 2 0 0 1 2 2" });
      appendSvgChild(svg, "path", { d: "M16 20c-1 .7-2.3 1-4 1" });
    } else if (icon === "sparkles") {
      appendSvgChild(svg, "path", { d: "M12 3l1.8 4.2L18 9l-4.2 1.8L12 15l-1.8-4.2L6 9l4.2-1.8L12 3z" });
      appendSvgChild(svg, "path", { d: "M5 15l.9 2.1L8 18l-2.1.9L5 21l-.9-2.1L2 18l2.1-.9L5 15z" });
      appendSvgChild(svg, "path", { d: "M19 13l.7 1.6L21 15l-1.3.4L19 17l-.7-1.6L17 15l1.3-.4L19 13z" });
    } else if (icon === "help") {
      appendSvgChild(svg, "circle", { cx: "12", cy: "12", r: "9" });
      appendSvgChild(svg, "path", { d: "M9.8 9a2.5 2.5 0 0 1 4.4 1.7c0 1.7-2.2 2-2.2 3.6" });
      appendSvgChild(svg, "path", { d: "M12 17h.01" });
    } else {
      appendSvgChild(svg, "path", { d: "M21 15a4 4 0 0 1-4 4H8l-5 3V7a4 4 0 0 1 4-4h10a4 4 0 0 1 4 4z" });
    }

    return svg;
  }

  function appendSvgChild(svg, tagName, attrs) {
    var child = document.createElementNS("http://www.w3.org/2000/svg", tagName);
    Object.keys(attrs).forEach(function (key) {
      child.setAttribute(key, attrs[key]);
    });
    svg.appendChild(child);
    return child;
  }

  function initScrollRotation(speed) {
    state.rotationSpeed = speed || 0.5;
    updateLauncherRotation();

    if (state.launcherScrollBound) return;
    state.launcherScrollBound = true;
    window.addEventListener("scroll", handleLauncherScroll, { passive: true });
  }

  function handleLauncherScroll() {
    if (state.launcherScrollFrame) return;
    state.launcherScrollFrame = window.requestAnimationFrame(function () {
      state.launcherScrollFrame = 0;
      updateLauncherRotation();
    });
  }

  function updateLauncherRotation() {
    var svg = shadow.getElementById("chatio-launcher-svg");
    if (!svg) return;

    if (window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
      svg.style.transform = "";
      return;
    }

    var currentY = window.pageYOffset || document.documentElement.scrollTop || 0;
    if (state.launcherScrollOriginY === null) {
      state.launcherScrollOriginY = currentY;
    }

    var speed = state.rotationSpeed || 0.5;
    var deltaY = currentY - state.launcherScrollOriginY;
    var rotation = state.launcherRotationBase + deltaY * speed;
    svg.style.transform = "rotate(" + rotation + "deg)";
  }

  function startRingIntroAnimation() {
    var duration = 5000;

    function step(timestamp) {
      if (!state.ringIntro) return;
      if (!state.ringIntroStartedAt) state.ringIntroStartedAt = timestamp;

      var progress = Math.min((timestamp - state.ringIntroStartedAt) / duration, 1);
      var rotation = RING_INTRO_DEGREES * easeOutCubic(progress);
      setRingRotation(rotation);

      if (progress < 1) {
        state.ringIntroFrame = window.requestAnimationFrame(step);
        return;
      }

      state.ringIntroFrame = 0;
      state.ringIntroStartedAt = 0;
      state.launcherRotationBase = RING_INTRO_DEGREES;
      state.launcherScrollOriginY = getScrollY();
      state.ringIntro = false;
      elements.wrap.dataset.ringIntro = "false";
      setRingRotation(RING_INTRO_DEGREES);
      initScrollRotation(state.rotationSpeed || 0.5);
    }

    state.ringIntroFrame = window.requestAnimationFrame(step);
  }

  function setRingRotation(rotation) {
    var svg = shadow.getElementById("chatio-launcher-svg");
    if (svg) svg.style.transform = "rotate(" + rotation + "deg)";
  }

  function getScrollY() {
    return window.pageYOffset || document.documentElement.scrollTop || 0;
  }

  function easeOutCubic(value) {
    var t = Math.max(0, Math.min(value, 1));
    return 1 - Math.pow(1 - t, 3);
  }

  function normalizeLauncherText(value) {
    var text = String(value || "").replace(/\s+/g, " ").trim();
    return text || t.launcherFallback;
  }

  function buildRingText(text) {
    var upperText = text.toUpperCase();
    return upperText + " & " + upperText + " & " + upperText + " & " + upperText + " &";
  }

  function getLauncherMark() {
    var mark = String(initialConfig.launcherMark || config.launcherMark || "AI").replace(/\s+/g, "").trim();
    return (mark || "AI").slice(0, 4).toUpperCase();
  }

  function renderMessages() {
    // Remember whether the user was parked at the bottom before we re-render,
    // so a background refresh (poll/WS) doesn't yank them back down while they
    // are scrolling through history.
    var wasNearBottom = isNearBottom();
    elements.messages.textContent = "";

    if (!state.messages.length) {
      var empty = document.createElement("div");
      empty.className = "empty";
      empty.textContent = getWelcomeMessage();
      elements.messages.appendChild(empty);
      return;
    }

    state.messages.forEach(function (message) {
      var bubble = document.createElement("div");
      bubble.className = "bubble " + normalizeSender(message.sender_type);
      if (message.streaming && message.stream_id) {
        bubble.dataset.streamId = message.stream_id;
      }

      var meta = document.createElement("span");
      meta.className = "meta";
      meta.textContent = getSenderLabel(message.sender_type);

      var content = document.createElement("div");
      content.className = "message-content";
      if (message.sender_type === "assistant" && !message.streaming) {
        content.classList.add("markdown-content");
        content.appendChild(renderMarkdown(message.content));
      } else if (message.sender_type === "assistant" && message.streaming) {
        var hasRunningStep = (message.live_steps || []).some(function (step) {
          return step.status === "running";
        });
        content.classList.add("markdown-content");
        renderStreamingBlocks(
          content,
          message.content,
          hasRunningStep ? "正在分析并调用工具…" : "正在生成…"
        );
      } else {
        content.textContent = message.content;
      }

      bubble.appendChild(meta);
      if (message.sender_type === "assistant" && message.streaming) {
        var stepsSlot = document.createElement("div");
        stepsSlot.className = "live-steps-slot";
        renderLiveStepsSlot(stepsSlot, message.live_steps);
        bubble.appendChild(stepsSlot);
      }
      bubble.appendChild(content);

      // Render processing trace for assistant messages
      if (message.sender_type === "assistant" && message.processing_trace) {
        var traceElement = renderProcessingTrace(message.processing_trace);
        if (traceElement) {
          bubble.appendChild(traceElement);
        }
      }

      elements.messages.appendChild(bubble);
    });

    if (wasNearBottom) {
      elements.messages.scrollTop = elements.messages.scrollHeight;
    }
  }

  function renderLiveStepsSlot(slot, liveSteps) {
    slot.textContent = "";
    if (!liveSteps || !liveSteps.length) return;
    var liveTrace = renderProcessingTrace({
      steps: liveSteps.map(function (step) {
        return {
          type: "tool",
          tool_name: step.tool_name,
          title: step.title,
          summary: step.summary,
          status: step.status,
          duration_ms: step.duration_ms || 0,
        };
      }),
    }, true);
    if (liveTrace) {
      liveTrace.classList.add("live-steps");
      slot.appendChild(liveTrace);
    }
  }

  // 按 rAF 合并流式更新，原地只刷新对应的流式气泡 DOM，不清空其他历史消息
  function scheduleStreamingUpdate(streamId) {
    if (state.destroyed || !streamId) return;
    state.pendingStreamIds[streamId] = true;
    if (state.streamRenderFrame) return;
    state.streamRenderFrame = window.requestAnimationFrame(function () {
      state.streamRenderFrame = 0;
      if (state.destroyed) return;
      var ids = Object.keys(state.pendingStreamIds);
      state.pendingStreamIds = {};
      var needsFullRender = false;
      var wasNearBottom = isNearBottom();

      ids.forEach(function (id) {
        var message = state.messages.find(function (item) {
          return item.streaming && item.stream_id === id;
        });
        if (!message) return;

        var bubbles = elements.messages.querySelectorAll(".bubble[data-stream-id]");
        var targetBubble = null;
        for (var i = 0; i < bubbles.length; i++) {
          if (bubbles[i].dataset.streamId === id) {
            targetBubble = bubbles[i];
            break;
          }
        }
        if (!targetBubble) {
          needsFullRender = true;
          return;
        }

        var stepsSlot = targetBubble.querySelector(".live-steps-slot");
        if (stepsSlot) {
          renderLiveStepsSlot(stepsSlot, message.live_steps);
        }
        var contentEl = targetBubble.querySelector(".message-content");
        if (contentEl) {
          var hasRunningStep = (message.live_steps || []).some(function (step) {
            return step.status === "running";
          });
          contentEl.classList.add("markdown-content");
          renderStreamingBlocks(
            contentEl,
            message.content,
            hasRunningStep ? "正在分析并调用工具…" : "正在生成…"
          );
        }
      });

      if (needsFullRender) {
        renderMessages();
      } else if (wasNearBottom) {
        elements.messages.scrollTop = elements.messages.scrollHeight;
      }
    });
  }

  function renderProcessingTrace(trace, isLive) {
    if (!trace || !trace.steps || !trace.steps.length) {
      return null;
    }

    var container = document.createElement("div");
    container.className = "processing-trace";

    var header = document.createElement("div");
    header.className = "processing-header";
    header.textContent = isLive ? "实时处理进度" : "处理过程";
    container.appendChild(header);

    var stepsList = document.createElement("div");
    stepsList.className = "processing-steps";

    trace.steps.forEach(function(step) {
      var stepEl = document.createElement("div");
      stepEl.className = "processing-step";
      stepEl.dataset.type = step.type || "";

      if (step.type === "tool" && step.tool_name) {
        var tool = document.createElement("div");
        tool.className = "processing-tool";

        var toolLabel = document.createElement("span");
        toolLabel.className = "processing-tool-label";
        toolLabel.textContent = "工具";

        var toolName = document.createElement("span");
        toolName.className = "processing-tool-name";
        toolName.textContent = step.tool_name;

        tool.appendChild(toolLabel);
        tool.appendChild(toolName);
        stepEl.appendChild(tool);
      }

      var head = document.createElement("div");
      head.className = "processing-step-head";

      var title = document.createElement("div");
      title.className = "processing-step-title";
      title.textContent = step.title;

      var duration = document.createElement("span");
      duration.className = "processing-duration";
      duration.textContent = step.status === "running" ? "执行中…" : formatProcessingDuration(step.duration_ms);

      head.appendChild(title);
      head.appendChild(duration);

      var summary = document.createElement("div");
      summary.className = "processing-summary";
      summary.textContent = step.summary;

      stepEl.appendChild(head);
      stepEl.appendChild(summary);

      if (step.type === "tool") {
        var status = document.createElement("span");
        status.className = "processing-status";
        status.dataset.status = step.status || "failed";
        if (step.status === "running") {
          var dot = document.createElement("span");
          dot.className = "live-step-dot";
          status.appendChild(dot);
          status.appendChild(document.createTextNode("进行中"));
        } else {
          status.textContent = getProcessingStatusLabel(step.status);
        }
        stepEl.appendChild(status);
      }

      stepsList.appendChild(stepEl);
    });

    container.appendChild(stepsList);
    return container;
  }

  function formatProcessingDuration(duration) {
    var milliseconds = Number(duration) || 0;
    return milliseconds < 1000 ? milliseconds + " 毫秒" : (milliseconds / 1000).toFixed(2) + " 秒";
  }

  function getProcessingStatusLabel(status) {
    if (status === "success") return "成功";
    if (status === "skipped") return "已跳过";
    return "失败";
  }

  function isNearBottom() {
    var el = elements.messages;
    return el.scrollHeight - el.scrollTop - el.clientHeight < 80;
  }

  function renderError() {
    elements.error.textContent = state.error;
    elements.error.dataset.show = String(Boolean(state.error));
  }

  function renderComposer() {
    elements.send.disabled = state.sending;
    elements.input.disabled = state.sending;
    elements.send.textContent = state.sending ? t.sending : t.sendButton;
  }

  async function open() {
    if (state.destroyed) return;
    state.open = true;
    renderShell();
    await boot();
    startPolling();
    startConfigPolling();
    // Open the SSE as soon as we have a conversation so the visitor receives AI
    // replies instantly without waiting for their next outbound message.
    if (state.conversationId) connectSSE(state.conversationId);
    elements.input.focus();
    emitState("opened");
  }

  function close() {
    if (state.destroyed) return;
    state.open = false;
    stopPolling();
    stopConfigPolling();
    disconnectSSE();
    renderShell();
    emitState("closed");
  }

  function toggle() {
    if (state.open) {
      close();
    } else {
      open();
    }
  }

  async function boot() {
    if (state.destroyed || state.booted || state.loading) return;
    state.loading = true;
    state.error = "";
    renderShell();
    try {
      var settings = await fetchJson("/api/widget/config?site_key=" + encodeURIComponent(config.siteKey));
      if (state.destroyed) return;
      state.settings = settings;
      if (state.conversationId) {
        await refreshMessages();
      }
      state.booted = true;
    } catch (error) {
      state.booted = false;
      state.error = error.message || t.errorLoad;
    } finally {
      state.loading = false;
      if (!state.destroyed) renderShell();
    }
  }

  async function ensureConversation() {
    if (state.conversationId) return state.conversationId;
    var conversation = await fetchJson("/api/widget/conversations", {
      method: "POST",
      headers: {
        "X-Chatio-Site-Key": config.siteKey,
      },
      body: JSON.stringify({
        site_key: config.siteKey,
        visitor_id: state.visitorId,
        metadata: {
          page_url: window.location.href,
          page_title: document.title,
        },
      }),
    });
    state.conversationId = conversation.id;
    setStored(storageKey("conversation_id"), conversation.id);
    return conversation.id;
  }

  async function sendMessage() {
    var text = elements.input.value.trim();
    if (!text || state.sending) return;

    state.sending = true;
    state.error = "";
    elements.input.value = "";
    var localID = "local_" + Date.now();
    // Reuse the client_message_id of the last failed send with the same text so
    // the backend's ON CONFLICT dedup kicks in on retry instead of creating a
    // duplicate message.
    var clientMessageId;
    if (state.lastFailedSend && state.lastFailedSend.text === text) {
      clientMessageId = state.lastFailedSend.clientMessageId;
    } else {
      clientMessageId = createId("client_msg");
    }
    var messageAccepted = false;
    state.messages = state.messages.concat({
      id: localID,
      sender_type: "visitor",
      content: text,
      status: "sending",
      created_at: new Date().toISOString(),
    });
    renderShell();

    try {
      var conversationId = await ensureConversation();
      await fetchJson("/api/widget/messages", {
        method: "POST",
        headers: {
          "X-Chatio-Site-Key": config.siteKey,
          "X-Chatio-Visitor-ID": state.visitorId,
        },
        body: JSON.stringify({
          site_key: config.siteKey,
          conversation_id: conversationId,
          visitor_id: state.visitorId,
          client_message_id: clientMessageId,
          content: text,
        }),
      });
      messageAccepted = true;
      state.lastFailedSend = null;
      await refreshMessages();
      connectSSE(conversationId);
    } catch (error) {
      if (!messageAccepted) {
        state.messages = state.messages.filter(function (message) {
          return message.id !== localID;
        });
        elements.input.value = text;
        // Remember this attempt so a retry with the same text reuses the id.
        state.lastFailedSend = { text: text, clientMessageId: clientMessageId };
      }
      state.error = error.message || "消息发送失败";
    } finally {
      state.sending = false;
      renderShell();
    }
  }

  async function refreshMessages() {
    if (!state.conversationId) return;
    try {
      var result = await fetchJson(
        "/api/widget/conversations/" + encodeURIComponent(state.conversationId) + "/messages" +
        "?site_key=" + encodeURIComponent(config.siteKey) +
        "&visitor_id=" + encodeURIComponent(state.visitorId) +
        "&limit=50"
      );
      var persisted = result.items || [];
      var transient = state.messages.filter(function (message) {
        if (!message.streaming) return false;
        var startedAt = Date.parse(message.created_at || "");
        var hasCompletedReply = persisted.some(function (item) {
          return item.sender_type === "assistant" &&
            Date.parse(item.created_at || "") >= startedAt;
        });
        return !hasCompletedReply;
      });
      state.messages = persisted.concat(transient);
      state.error = "";
      renderShell();
    } catch (error) {
      state.error = error.message || "消息刷新失败";
      renderShell();
    }
  }

  function startPolling(intervalMs) {
    if (state.destroyed) return;
    stopPolling();
    var interval = intervalMs || config.pollIntervalMs;
    state.pollTimer = window.setInterval(function () {
      if (state.open && state.conversationId) refreshMessages();
    }, interval);
  }

  function stopPolling() {
    if (state.pollTimer) {
      window.clearInterval(state.pollTimer);
      state.pollTimer = null;
    }
  }

  function startConfigPolling() {
    if (state.destroyed) return;
    stopConfigPolling();
    state.configPollTimer = window.setInterval(async function () {
      try {
        var newSettings = await fetchJson("/api/widget/config?site_key=" + encodeURIComponent(config.siteKey));
        if (!state.destroyed) {
          state.settings = newSettings;
          renderShell();
        }
      } catch (error) {
        console.error("Config poll failed:", error);
      }
    }, 30000);
  }

  function stopConfigPolling() {
    if (state.configPollTimer) {
      window.clearInterval(state.configPollTimer);
      state.configPollTimer = null;
    }
  }

  function connectSSE(conversationId) {
    if (state.destroyed || !conversationId || config.mockScenario !== "live") return;
    if (state.sse) return; // Already connected
    if (state.sseReconnectTimer) {
      window.clearTimeout(state.sseReconnectTimer);
      state.sseReconnectTimer = null;
    }

    // Build SSE URL
    var sseUrl = config.apiBase + "/api/widget/conversations/" + encodeURIComponent(conversationId) + "/events";

    // Build headers for SSE connection
    var headers = {
      "X-Chatio-Visitor-ID": state.visitorId,
      "X-Chatio-Site-Key": config.siteKey,
    };
    if (state.sseLastEventId) {
      headers["Last-Event-ID"] = state.sseLastEventId;
    }

    // Use fetch with ReadableStream for SSE
    var abortController = new AbortController();
    state.sse = { abortController: abortController };

    fetch(sseUrl, {
      method: "GET",
      headers: headers,
      signal: abortController.signal,
    })
      .then(function (response) {
        if (!response.ok) {
          throw new Error("SSE connection failed: " + response.status);
        }
        if (!response.body) {
          throw new Error("No response body");
        }

        // Reset backoff on successful connection
        state.sseReconnectAttempts = 0;
        state.sseReconnectBackoff = 1000;
        emitState("sse-open");

        // Reduce polling frequency when SSE is connected
        stopPolling();
        startPolling(15000); // Slow down to 15s backup polling

        var reader = response.body.getReader();
        var decoder = new TextDecoder();
        var buffer = "";
        var currentEvent = { id: "", event: "", data: "" };

        function readStream() {
          if (state.destroyed || !state.sse) return;

          reader
            .read()
            .then(function (result) {
              if (result.done || state.destroyed || !state.sse) {
                // Stream ended
                if (state.sse) {
                  state.sse = null;
                  emitState("sse-closed");
                  scheduleSSEReconnect(conversationId);
                }
                return;
              }

              buffer += decoder.decode(result.value, { stream: true });
              var lines = buffer.split("\n");
              buffer = lines.pop() || "";
              for (var i = 0; i < lines.length; i++) {
                var line = lines[i];

                if (line.startsWith(":")) {
                  // Comment line (keep-alive ping)
                  continue;
                }

                if (line === "") {
                  // Empty line = end of event
                  if (currentEvent.data) {
                    handleSSEEvent(currentEvent);
                  }
                  currentEvent = { id: "", event: "", data: "" };
                  continue;
                }

                var colonIndex = line.indexOf(":");
                if (colonIndex === -1) continue;

                var field = line.substring(0, colonIndex);
                var value = line.substring(colonIndex + 1).trim();

                if (field === "id") {
                  currentEvent.id = value;
                } else if (field === "event") {
                  currentEvent.event = value;
                } else if (field === "data") {
                  currentEvent.data += (currentEvent.data ? "\n" : "") + value;
                }
              }

              // Continue reading
              readStream();
            })
            .catch(function (error) {
              if (state.destroyed || !state.sse) return;
              console.error("SSE read error:", error);
              state.sse = null;
              emitState("sse-closed");
              scheduleSSEReconnect(conversationId);
            });
        }

        readStream();
      })
      .catch(function (error) {
        if (state.destroyed) return;
        console.error("SSE connection error:", error);
        state.sse = null;
        emitState("sse-closed");
        scheduleSSEReconnect(conversationId);
      });
  }

  function handleSSEEvent(event) {
    if (!event.event || (event.event !== "new_message" && event.event.indexOf("message") !== 0)) return;

    try {
      var data = JSON.parse(event.data);
      var streamId = data.stream_id;

      if (event.event === "message.started" && streamId) {
        var hasExisting = state.messages.some(function (message) {
          return message.stream_id === streamId;
        });
        if (!hasExisting) {
          state.messages = state.messages.concat({
            id: "stream:" + streamId,
            stream_id: streamId,
            streaming: true,
            sender_type: "assistant",
            content: "",
            live_steps: [],
            created_at: new Date().toISOString(),
          });
        }
        renderShell();
        return;
      }

      if (event.event === "message.step" && streamId && data.step) {
        var foundStepStream = false;
        state.messages = state.messages.map(function (message) {
          if (message.stream_id !== streamId) return message;
          foundStepStream = true;
          var steps = (message.live_steps || []).slice();
          var idx = steps.findIndex(function (item) {
            return item.step_id === data.step.step_id;
          });
          if (idx >= 0) {
            steps[idx] = data.step;
          } else {
            steps.push(data.step);
          }
          return Object.assign({}, message, { live_steps: steps });
        });
        if (!foundStepStream) {
          state.messages = state.messages.concat({
            id: "stream:" + streamId,
            stream_id: streamId,
            streaming: true,
            sender_type: "assistant",
            content: "",
            live_steps: [data.step],
            created_at: new Date().toISOString(),
          });
          renderMessages();
        } else {
          scheduleStreamingUpdate(streamId);
        }
        return;
      }

      if (event.event === "message.delta" && streamId && data.delta) {
        var foundStream = false;
        state.messages = state.messages.map(function (message) {
          if (message.stream_id !== streamId) return message;
          foundStream = true;
          return Object.assign({}, message, {
            content: (message.content || "") + data.delta,
          });
        });
        if (!foundStream) {
          state.messages = state.messages.concat({
            id: "stream:" + streamId,
            stream_id: streamId,
            streaming: true,
            sender_type: "assistant",
            content: data.delta,
            live_steps: [],
            created_at: new Date().toISOString(),
          });
          renderMessages();
        } else {
          scheduleStreamingUpdate(streamId);
        }
        return;
      }

      if (event.event === "message.reset" && streamId) {
        state.messages = state.messages.map(function (message) {
          return message.stream_id === streamId
            ? Object.assign({}, message, { content: "" })
            : message;
        });
        scheduleStreamingUpdate(streamId);
        return;
      }

      if (event.event === "message.failed" && streamId) {
        state.messages = state.messages.filter(function (message) {
          return message.stream_id !== streamId;
        });
        renderShell();
        return;
      }

      if (event.event === "message" || event.event === "new_message" || event.event === "message.completed") {
        var msg = data.message;
        if (!msg) return;

        state.messages = state.messages.filter(function (message) {
          return message.stream_id !== streamId && message.id !== msg.id;
        });
        state.messages = state.messages.concat({
          id: msg.id,
          sender_type: msg.sender_type,
          content: msg.content,
          created_at: msg.created_at,
          processing_trace: data.processing_trace || msg.processing_trace,
        });
        if (event.id) {
          state.sseLastEventId = event.id;
        }
        renderShell();
      }
    } catch (error) {
      console.error("SSE message parse error:", error);
    }
  }

  function scheduleSSEReconnect(conversationId) {
    if (state.destroyed || state.sseReconnectTimer) return;
    // Only auto-reconnect while the panel is open and we have a conversation
    // Cap attempts so repeated failures don't loop forever
    if (!state.open || !state.conversationId || state.sseReconnectAttempts >= 5) {
      // Fall back to polling
      stopPolling();
      startPolling();
      return;
    }

    state.sseReconnectAttempts++;
    var backoff = state.sseReconnectBackoff || 1000;
    state.sseReconnectTimer = window.setTimeout(function () {
      state.sseReconnectTimer = null;
      state.sseReconnectBackoff = Math.min(backoff * 2, 10000);
      if (!state.destroyed && state.open && state.conversationId) {
        connectSSE(conversationId);
      }
    }, backoff);
  }

  function disconnectSSE() {
    if (state.sseReconnectTimer) {
      window.clearTimeout(state.sseReconnectTimer);
      state.sseReconnectTimer = null;
    }
    if (state.sse) {
      if (state.sse.abortController) {
        state.sse.abortController.abort();
      }
      state.sse = null;
    }
    // Restore normal polling frequency
    stopPolling();
    if (state.open && state.conversationId) {
      startPolling();
    }
  }

  async function fetchJson(path, options) {
    if (config.mockScenario !== "live") return mockFetchJson(path, options);
    var requestOptions = Object.assign({}, options || {});
    var headers = Object.assign({}, requestOptions.headers || {});
    if (requestOptions.body && !headers["Content-Type"]) {
      headers["Content-Type"] = "application/json";
    }
    requestOptions.headers = headers;

    var response;
    try {
      response = await fetch(config.apiBase + path, requestOptions);
    } catch (error) {
      throw new Error(t.errorConnect);
    }

    var body;
    try {
      body = await response.json();
    } catch (error) {
      throw new Error(t.errorResponse);
    }

    if (!response.ok || !body.success) {
      throw new Error((body.error && body.error.message) || t.errorRequest + response.status);
    }
    return body.data;
  }

  async function mockFetchJson(path, options) {
    var scenario = config.mockScenario;
    if (scenario === "offline") throw new Error(t.errorConnect);

    if (path.indexOf("/api/widget/config") === 0) {
      return {
        site_name: config.title,
        welcome_message: getWelcomeMessage(),
        appearance: {},
      };
    }

    if (path.indexOf("/api/widget/conversations/") === 0 && path.indexOf("/messages") > 0) {
      var now = new Date().toISOString();
      var items = [
        { id: "mock_1", sender_type: "visitor", content: "你们的产品可以接入自己的知识库吗？", created_at: now },
      ];
      if (scenario === "handoff") {
        items.push({ id: "mock_2", sender_type: "assistant", content: "可以。我已经检索到部署文档，也可以为你转接人工客服。", created_at: now });
        items.push({ id: "mock_3", sender_type: "admin", content: "你好，我来继续协助你确认私有化部署方案。", created_at: now });
      } else if (scenario === "long") {
        items.push({ id: "mock_2", sender_type: "assistant", content: "可以。ChatioHub 支持把产品文档、常见问题和内部说明写入知识库，通过向量检索与 BM25 搜索召回内容，再由 Rerank 选择更相关的片段。回答会保留引用来源，管理员可以在后台检查会话与检索结果。", created_at: now });
      } else if (scenario === "generating") {
        items.push({ id: "mock_2", sender_type: "system", content: "正在检索知识库并组织回复...", created_at: now });
      } else {
        items.push({ id: "mock_2", sender_type: "assistant", content: "可以，上传文档后即可用于客服问答，并保留检索来源。", created_at: now });
      }
      return { items: items };
    }

    if (path === "/api/widget/conversations" && options && options.method === "POST") {
      return { id: "mock_conversation" };
    }

    if (path === "/api/widget/messages" && options && options.method === "POST") {
      return { accepted: true };
    }

    return {};
  }

  function getWelcomeMessage() {
    return (
      initialConfig.welcomeMessage ||
      (state.settings && state.settings.welcome_message) ||
      t.welcomeMessage
    );
  }

  function readOrCreateVisitorId() {
    var key = storageKey("visitor_id");
    var existing = getStored(key);
    if (existing) return existing;
    var created = createId("visitor");
    setStored(key, created);
    return created;
  }

  function getStored(key) {
    try {
      return localStorage.getItem(key) || "";
    } catch (error) {
      return "";
    }
  }

  function setStored(key, value) {
    try {
      localStorage.setItem(key, value);
    } catch (error) {
      // Storage can be blocked in embedded contexts; the widget still works for the current page.
    }
  }

  function storageKey(name) {
    return "chatio_hub:" + config.siteKey + ":" + name;
  }

  function createId(prefix) {
    if (window.crypto && window.crypto.randomUUID) {
      return prefix + "_" + window.crypto.randomUUID();
    }
    return prefix + "_" + Date.now() + "_" + Math.random().toString(16).slice(2);
  }

  function getSide(position) {
    return String(position).indexOf("left") >= 0 ? "left" : "right";
  }

  function appearanceValue(localValue, remoteValue, legacyValue, fallback) {
    var hasLocal = localValue !== undefined && localValue !== null && localValue !== "";
    if (initialConfig.preferLocalAppearance && hasLocal) return localValue;
    if (remoteValue !== undefined && remoteValue !== null && remoteValue !== "") return remoteValue;
    if (hasLocal) return localValue;
    if (legacyValue !== undefined && legacyValue !== null && legacyValue !== "") return legacyValue;
    return fallback;
  }

  function normalizeSender(sender) {
    if (sender === "visitor") return "visitor";
    if (sender === "admin") return "admin";
    if (sender === "system") return "system";
    return "assistant";
  }

  function getSenderLabel(sender) {
    var type = normalizeSender(sender);
    if (type === "visitor") return t.senderVisitor;
    if (type === "admin") return t.senderAdmin;
    if (type === "system") return t.senderSystem;
    return t.senderAssistant;
  }

  function trimTrailingSlash(value) {
    return String(value).replace(/\/+$/, "");
  }

  function escapeCss(value) {
    return String(value).replace(/[<>"']/g, "");
  }
})();
