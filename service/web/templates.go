package web

import (
	"html/template"
)

// WebConfig holds public client-side Firebase configuration injected via environment variables.
type WebConfig struct {
	APIKey            string
	AppID             string
	MessagingSenderID string
	ProjectID         string
	AuthDomain        string
	StorageBucket     string
	AuthDisabled      bool
	CSPNonce          string
}

var DefaultWebConfig = WebConfig{}

const spaTemplate = `<!doctype html>
<html lang="en" data-theme="system" class="lustrous-root">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Omi-Pixel Review</title>
  <link rel="icon" href="data:image/svg+xml,<svg xmlns=%22http://www.w3.org/2000/svg%22 viewBox=%220 0 100 100%22><text y=%22.9em%22 font-size=%2290%22>🎙️</text></svg>" />

  <!-- Lustrous Design System (@ghchinoy/lustrous-lit@0.3.1) -->
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/@ghchinoy/lustrous-lit@0.3.1/fonts/lustrous-fonts.css" integrity="sha384-f3RN3zbRgDKIEU4Gp10/RdpbX37uamh0Wx/3jZ18sdoRahDmkz2BKq2z2RNVr9/L" crossorigin="anonymous" />
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/@ghchinoy/lustrous-lit@0.3.1/dist/lustrous-theme.css" integrity="sha384-PQP8FI9Pa8AnMC9v1iptJ1etpgmKBizavh1fC2yGmFP07rLAHG2GjBKg8XCc/5PH" crossorigin="anonymous" />

  <style>
    * { box-sizing: border-box; }
    body {
      margin: 0;
      min-height: 100vh;
      background-color: var(--lustrous-color-background, #0b0f17);
      color: var(--lustrous-color-on-background, #e2e8f0);
      font-family: var(--lustrous-font-sans, system-ui, -apple-system, sans-serif);
    }
    .page-shell {
      max-width: 920px;
      margin: 0 auto;
      padding: var(--lustrous-space-xl, 20px) var(--lustrous-space-l, 16px) var(--lustrous-space-4xl, 48px);
    }
    .app-header {
      border-bottom: 1px solid var(--lustrous-color-outline-variant, #334155);
      padding-bottom: var(--lustrous-space-l, 16px);
      margin-bottom: var(--lustrous-space-2xl, 24px);
    }
    .brand-heading {
      margin: 0;
      font: inherit;
      line-height: inherit;
    }
    .brand-link {
      display: inline-flex;
      align-items: center;
      gap: var(--lustrous-space-s, 8px);
      background: transparent;
      border: 0;
      padding: 0;
      color: inherit;
      cursor: pointer;
      text-decoration: none;
    }
    .session-card,
    .turn-card {
      display: block;
      width: 100%;
      text-align: left;
    }
    .turn-card[data-active="true"] {
      outline: 2px solid var(--lustrous-color-primary, #60a5fa);
      outline-offset: -2px;
    }
    .meta-row {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: var(--lustrous-space-m, 12px);
      color: var(--lustrous-color-on-surface-variant, #94a3b8);
      font-size: 0.85rem;
    }
    .meta-item {
      display: inline-flex;
      align-items: center;
      gap: 4px;
    }
    audio {
      width: 100%;
      height: 40px;
      border-radius: var(--lustrous-radius-s, 6px);
    }
    [hidden] {
      display: none !important;
    }
    .code-snippet {
      margin: 0;
      padding: var(--lustrous-space-m, 12px);
      border-radius: var(--lustrous-radius-m, 10px);
      background: var(--lustrous-color-code-background, #0d131f);
      color: var(--lustrous-color-code-primary-text, #f1f5f9);
      font-family: var(--lustrous-font-code, monospace);
      font-size: 0.82rem;
      overflow-x: auto;
      text-align: left;
    }
    .centered-state {
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      text-align: center;
      padding: var(--lustrous-space-4xl, 48px) var(--lustrous-space-l, 16px);
      gap: var(--lustrous-space-m, 12px);
    }
    .auth-shell {
      max-width: 480px;
      margin: var(--lustrous-space-3xl, 32px) auto;
    }
    .theme-switcher {
      min-width: 190px;
    }
    .dup-banner-list {
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-s, 8px);
    }
    .dup-pair-row {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      justify-content: space-between;
      gap: var(--lustrous-space-s, 8px);
      padding-top: var(--lustrous-space-s, 8px);
      border-top: 1px solid var(--lustrous-color-outline-variant, #334155);
    }
    .dup-pair-row:first-child {
      border-top: 0;
      padding-top: 0;
    }
    .dup-dialog {
      width: min(880px, calc(100vw - 32px));
      max-height: calc(100vh - 48px);
      padding: 0;
      border: 1px solid var(--lustrous-color-outline-variant, #334155);
      border-radius: var(--lustrous-radius-xl, 16px);
      background: var(--lustrous-color-surface-bright, #111827);
      color: var(--lustrous-color-on-surface, #e2e8f0);
      overflow-y: auto;
    }
    .dup-dialog::backdrop {
      background: rgba(2, 6, 23, 0.72);
      backdrop-filter: blur(4px);
    }
    .dup-dialog-inner {
      padding: var(--lustrous-space-xl, 20px);
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-l, 16px);
    }
    .dup-grid {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: var(--lustrous-space-m, 12px);
    }
    @media (max-width: 720px) {
      .dup-grid {
        grid-template-columns: 1fr;
      }
    }
    .dup-col {
      border: 1px solid var(--lustrous-color-outline-variant, #334155);
      border-radius: var(--lustrous-radius-l, 12px);
      padding: var(--lustrous-space-m, 12px);
      background: var(--lustrous-color-surface-container, #0f172a);
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-s, 8px);
    }
    .dup-snippet {
      margin: 0;
      padding: var(--lustrous-space-s, 8px);
      border-radius: var(--lustrous-radius-s, 6px);
      background: var(--lustrous-color-background, #0b0f17);
      color: var(--lustrous-color-on-surface-variant, #94a3b8);
      font-size: 0.82rem;
      line-height: 1.4;
      white-space: pre-wrap;
    }
    #dup-dialog-error:empty {
      display: none;
    }
    .dup-actions {
      display: flex;
      flex-wrap: wrap;
      justify-content: flex-end;
      gap: var(--lustrous-space-s, 8px);
      padding-top: var(--lustrous-space-s, 8px);
      border-top: 1px solid var(--lustrous-color-outline-variant, #334155);
    }
    .speakers-roster {
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-s, 8px);
      margin-top: var(--lustrous-space-s, 8px);
    }
    .speaker-roster-details > summary {
      list-style: none;
      cursor: pointer;
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      justify-content: space-between;
      gap: var(--lustrous-space-s, 8px);
    }
    .speaker-roster-details > summary::-webkit-details-marker {
      display: none;
    }
    .speaker-roster-chevron {
      display: inline-block;
      transition: transform 0.15s ease;
      font-size: 0.78rem;
      color: var(--lustrous-color-on-surface-variant, #94a3b8);
    }
    .speaker-roster-details[open] .speaker-roster-chevron {
      transform: rotate(90deg);
    }
    .speaker-row {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      justify-content: space-between;
      gap: var(--lustrous-space-s, 8px);
      padding: var(--lustrous-space-s, 8px) var(--lustrous-space-m, 12px);
      border-radius: var(--lustrous-radius-m, 10px);
      background: var(--lustrous-color-surface-bright, #111827);
      border: 1px solid var(--lustrous-color-outline-variant, #334155);
    }
    .speaker-row-left {
      display: flex;
      align-items: center;
      gap: var(--lustrous-space-s, 8px);
      flex-wrap: wrap;
    }
    .speaker-row-controls {
      display: flex;
      align-items: center;
      gap: var(--lustrous-space-xs, 6px);
      flex-wrap: wrap;
    }
    .speaker-name-input {
      padding: 6px 10px;
      border-radius: var(--lustrous-radius-s, 6px);
      border: 1px solid var(--lustrous-color-outline-variant, #334155);
      background: var(--lustrous-color-background, #0b0f17);
      color: var(--lustrous-color-on-background, #e2e8f0);
      font: inherit;
      font-size: 0.88rem;
      min-width: 150px;
    }
    .speaker-name-input:focus {
      outline: 2px solid var(--lustrous-color-primary, #60a5fa);
      outline-offset: 1px;
    }
    .turn-speaker-btn {
      display: inline-flex;
      align-items: center;
      gap: 4px;
      background: transparent;
      border: 0;
      padding: 0;
      cursor: pointer;
    }
    .turn-speaker-btn:hover {
      opacity: 0.85;
    }
    #app-view:focus-visible,
    #app-view lustrous-text[heading="2"][tabindex="-1"]:focus-visible {
      outline: 2px solid var(--lustrous-color-primary, #60a5fa);
      outline-offset: 4px;
      border-radius: var(--lustrous-radius-s, 6px);
    }
  </style>

  <!-- Firebase App & Auth SDKs (Compat) -->
  <script src="https://www.gstatic.com/firebasejs/13.4.0/firebase-app-compat.js" integrity="sha384-vUeQRrZnYEGSJG28QTRheyEPzsOvJZ7eZtcwAXRYwqdXxbds3zzelpA5IkfJst4T" crossorigin="anonymous"></script>
  <script src="https://www.gstatic.com/firebasejs/13.4.0/firebase-auth-compat.js" integrity="sha384-8vGoPNF0eSBQDVwYPTtpMBKGLPlwt3i4Fcm0S2n/yBS9Hm/K73f8BEbq5QVm8LGu" crossorigin="anonymous"></script>
</head>
<body>
  <div class="page-shell">
    <header class="app-header">
      <lustrous-flex align="center" justify="space-between" gap="m" wrap="wrap">
        <h1 class="brand-heading">
          <button id="brand-home-btn" class="brand-link" type="button" aria-label="Omi-Pixel Review Home">
            <lustrous-icon name="mic" tone="primary" size="l"></lustrous-icon>
            <lustrous-text variant="title-large">Omi-Pixel Review</lustrous-text>
          </button>
        </h1>

        <lustrous-flex align="center" gap="s" wrap="wrap">
          <lustrous-segmented-control
            id="theme-switcher"
            class="theme-switcher"
            label="Color theme"
            size="s"
          ></lustrous-segmented-control>
          <div id="header-actions"></div>
        </lustrous-flex>
      </lustrous-flex>
    </header>

    <main id="app-view" tabindex="-1">
      <div class="centered-state" role="status">
        <lustrous-spinner size="l"></lustrous-spinner>
        <lustrous-text variant="body-medium" muted>Initializing authentication…</lustrous-text>
      </div>
    </main>
  </div>

  <dialog id="dup-compare-dialog" class="dup-dialog" aria-labelledby="dup-dialog-title">
    <div id="dup-dialog-content"></div>
    <lustrous-live-region id="dup-live-region" region-role="status"></lustrous-live-region>
  </dialog>
  <lustrous-live-region id="app-live-region" region-role="status"></lustrous-live-region>

  <script type="module"{{if .CSPNonce}} nonce="{{.CSPNonce}}"{{end}}>
    import {
      readLustrousThemePreference,
      setLustrousTheme,
      showSnack,
    } from "/static/lustrous-lit-0.3.1.bundle.js";

    const APP_TITLE = "Omi-Pixel Review";
    let liveRegionCounter = 0;
    const liveRegionDebounceTimers = new Map();
    const liveRegionLastByDedupeKey = new Map();

    function getActiveLiveRegion() {
      const dupDialog = document.getElementById("dup-compare-dialog");
      const inModal = Boolean(dupDialog && dupDialog.open);
      return document.getElementById(inModal ? "dup-live-region" : "app-live-region");
    }

    function commitLiveAnnouncement(text, dedupeKey) {
      const region = getActiveLiveRegion();
      if (!region) return;
      if (dedupeKey) {
        if (liveRegionLastByDedupeKey.get(dedupeKey) === text) {
          return;
        }
        liveRegionLastByDedupeKey.set(dedupeKey, text);
      }
      liveRegionCounter += 1;
      region.setAttribute("announcement-key", String(liveRegionCounter));
      region.setAttribute("message", text);
    }

    function announceStatus(message, options = {}) {
      const text = typeof message === "string" ? message.trim() : "";
      if (!text) return;
      const debounceMs = typeof options.debounceMs === "number" && options.debounceMs > 0 ? options.debounceMs : 0;
      const dedupeKey = typeof options.dedupeKey === "string" && options.dedupeKey ? options.dedupeKey : "";
      const timerKey = dedupeKey || "default";

      if (liveRegionDebounceTimers.has(timerKey)) {
        clearTimeout(liveRegionDebounceTimers.get(timerKey));
        liveRegionDebounceTimers.delete(timerKey);
      }

      if (debounceMs > 0) {
        const timerId = setTimeout(() => {
          liveRegionDebounceTimers.delete(timerKey);
          commitLiveAnnouncement(text, dedupeKey);
        }, debounceMs);
        liveRegionDebounceTimers.set(timerKey, timerId);
      } else {
        commitLiveAnnouncement(text, dedupeKey);
      }
    }

    function clearModalLiveRegion() {
      const region = document.getElementById("dup-live-region");
      if (region) {
        region.setAttribute("message", "");
      }
      for (const key of Array.from(liveRegionLastByDedupeKey.keys())) {
        if (key.startsWith("modal-")) {
          liveRegionLastByDedupeKey.delete(key);
        }
      }
    }

    function renderLoadingState(message, options = {}) {
      const text = message || "Loading…";
      if (options.announce !== false) {
        announceStatus(text, {
          dedupeKey: options.dedupeKey,
          debounceMs: options.debounceMs,
        });
      }
      return (
        '<div class="centered-state" role="status">' +
        '<lustrous-spinner size="l"></lustrous-spinner>' +
        '<lustrous-text variant="body-medium" muted>' + escapeHtml(text) + '</lustrous-text>' +
        '</div>'
      );
    }

    function renderStatusBanner(options = {}) {
      const variant = options.variant || "info";
      const role = options.role || (variant === "error" ? "alert" : "status");
      const attrs = ['role="' + escapeHtml(role) + '"', 'variant="' + escapeHtml(variant) + '"'];
      if (options.id) attrs.push('id="' + escapeHtml(options.id) + '"');
      if (options.icon) attrs.push('icon="' + escapeHtml(options.icon) + '"');
      if (options.heading) attrs.push('heading="' + escapeHtml(options.heading) + '"');
      if (options.primaryAction) attrs.push('primary-action="' + escapeHtml(options.primaryAction) + '"');

      const innerHtml = options.bodyHtml !== undefined ? options.bodyHtml : escapeHtml(options.message || "");
      const announcement = options.announceText || [options.heading, options.message].filter(Boolean).join(". ");
      if (options.announce !== false && announcement) {
        announceStatus(announcement, {
          dedupeKey: options.dedupeKey,
          debounceMs: options.debounceMs,
        });
      }
      return '<lustrous-banner ' + attrs.join(" ") + '>' + innerHtml + '</lustrous-banner>';
    }

    function escapeAttrValue(value) {
      return String(value ?? "").replace(/\\/g, "\\\\").replace(/"/g, '\\"');
    }

    function duplicatePairKey(idA, idB) {
      return [String(idA || ""), String(idB || "")].sort().join("::");
    }

    function turnKeyForSegment(seg, idx) {
      const start = typeof seg?.start === "number" && Number.isFinite(seg.start) ? seg.start : 0;
      return start + ":" + idx;
    }

    function buildSessionListSnapshot(sessions, pairs) {
      return JSON.stringify({
        sessions: Array.isArray(sessions) ? sessions : [],
        duplicates: Array.isArray(pairs)
          ? pairs.map((p) => ({
              key: duplicatePairKey(p.a?.id, p.b?.id),
              a: p.a?.id || "",
              b: p.b?.id || "",
              reason: p.reason || "",
              tone: p.tone || "",
            }))
          : [],
      });
    }

    function hasClassName(el, cls) {
      return Boolean(el && el.classList && typeof el.classList.contains === "function" && el.classList.contains(cls));
    }

    function resolveFocusedElementInRoot(root) {
      if (!root || !document.activeElement) return null;
      let el = document.activeElement;
      while (el && typeof el.getRootNode === "function") {
        if (typeof root.contains === "function" && root.contains(el)) break;
        const rootNode = el.getRootNode();
        if (rootNode && rootNode.host) {
          el = rootNode.host;
        } else {
          break;
        }
      }
      if (!el) return null;
      if (typeof root.contains === "function") {
        if (!root.contains(el)) return null;
      } else if (el !== root) {
        return null;
      }
      return el;
    }

    function focusElementSafe(el, options = { preventScroll: true }) {
      if (!el || typeof el.focus !== "function") return false;
      el.focus(options);
      const active = document.activeElement;
      if (!active) return true;
      if (active === el) return true;
      if (typeof el.contains === "function" && el.contains(active)) return true;
      if (el.shadowRoot && el.shadowRoot.activeElement) return true;
      return false;
    }

    function queryFocusTarget(root, selector) {
      if (!selector) return null;
      if (selector.startsWith("#")) {
        const byId = document.getElementById(selector.slice(1));
        if (byId) return byId;
      }
      if (root && typeof root.querySelector === "function") {
        const inRoot = root.querySelector(selector);
        if (inRoot) return inRoot;
      }
      const main = document.getElementById("app-view");
      if (main && main !== root && typeof main.querySelector === "function") {
        const inMain = main.querySelector(selector);
        if (inMain) return inMain;
      }
      if (typeof document.querySelector === "function") {
        return document.querySelector(selector);
      }
      return null;
    }

    function captureFocusDescriptor(root) {
      let el = resolveFocusedElementInRoot(root);
      while (el) {
        if (hasClassName(el, "speaker-name-input")) {
          return {
            type: "speaker-input",
            speakerId: el.getAttribute("data-speaker-input"),
            value: el.value,
            selectionStart: el.selectionStart,
            selectionEnd: el.selectionEnd,
          };
        }
        if (hasClassName(el, "turn-speaker-btn")) {
          const turnKey = el.getAttribute("data-turn-key");
          if (turnKey !== null) {
            return { type: "turn-speaker-btn", turnKey };
          }
        }
        if (hasClassName(el, "turn-card")) {
          const turnKey = el.getAttribute("data-turn-key");
          if (turnKey !== null) {
            return { type: "turn-card", turnKey };
          }
        }
        if (hasClassName(el, "session-card")) {
          const sessionId = el.getAttribute("data-session-id");
          if (sessionId !== null) {
            const cards = typeof root.querySelectorAll === "function"
              ? Array.from(root.querySelectorAll(".session-card"))
              : [];
            const idx = cards.indexOf(el);
            return { type: "session-card", sessionId, index: idx >= 0 ? idx : 0 };
          }
        }
        if (hasClassName(el, "compare-dup-btn")) {
          const pairKey = el.getAttribute("data-pair-key");
          if (pairKey !== null) {
            const btns = typeof root.querySelectorAll === "function"
              ? Array.from(root.querySelectorAll(".compare-dup-btn"))
              : [];
            const idx = btns.indexOf(el);
            return { type: "compare-dup-btn", pairKey, index: idx >= 0 ? idx : 0 };
          }
        }
        if (hasClassName(el, "speaker-save-btn")) {
          const speakerId = el.getAttribute("data-speaker-id");
          if (speakerId !== null) {
            return { type: "speaker-save-btn", speakerId };
          }
        }
        if (hasClassName(el, "speaker-me-btn")) {
          const speakerId = el.getAttribute("data-speaker-id");
          if (speakerId !== null) {
            return { type: "speaker-me-btn", speakerId };
          }
        }
        if (el.id) {
          return { type: "id", id: el.id };
        }
        if (el === root || !el.parentElement) break;
        el = el.parentElement;
      }
      return null;
    }

    function restoreFocusDescriptor(root, descriptor, fallbackSelector = null) {
      if (!descriptor) return false;
      const focusOpts = { preventScroll: true };
      let target = null;

      if (descriptor.type === "speaker-input") {
        target = queryFocusTarget(root, '.speaker-name-input[data-speaker-input="' + escapeAttrValue(descriptor.speakerId) + '"]');
        if (target) {
          const details = document.getElementById("speaker-roster-details");
          if (details) details.open = true;
          target.value = descriptor.value;
          if (focusElementSafe(target, focusOpts)) {
            if (
              typeof target.setSelectionRange === "function" &&
              typeof descriptor.selectionStart === "number" &&
              typeof descriptor.selectionEnd === "number"
            ) {
              target.setSelectionRange(descriptor.selectionStart, descriptor.selectionEnd);
            }
            return true;
          }
        }
      } else if (descriptor.type === "turn-speaker-btn") {
        target = queryFocusTarget(root, '.turn-speaker-btn[data-turn-key="' + escapeAttrValue(descriptor.turnKey) + '"]');
        if (focusElementSafe(target, focusOpts)) return true;
      } else if (descriptor.type === "turn-card") {
        target = queryFocusTarget(root, '.turn-card[data-turn-key="' + escapeAttrValue(descriptor.turnKey) + '"]');
        if (focusElementSafe(target, focusOpts)) return true;
      } else if (descriptor.type === "session-card") {
        target = queryFocusTarget(root, '.session-card[data-session-id="' + escapeAttrValue(descriptor.sessionId) + '"]');
        if (focusElementSafe(target, focusOpts)) return true;
        const cards = root && typeof root.querySelectorAll === "function"
          ? Array.from(root.querySelectorAll(".session-card"))
          : [];
        if (cards.length > 0) {
          const adjIdx = Math.min(Math.max(0, descriptor.index || 0), cards.length - 1);
          if (focusElementSafe(cards[adjIdx], focusOpts)) return true;
        }
      } else if (descriptor.type === "compare-dup-btn") {
        target = queryFocusTarget(root, '.compare-dup-btn[data-pair-key="' + escapeAttrValue(descriptor.pairKey) + '"]');
        if (focusElementSafe(target, focusOpts)) return true;
        const btns = root && typeof root.querySelectorAll === "function"
          ? Array.from(root.querySelectorAll(".compare-dup-btn"))
          : [];
        if (btns.length > 0) {
          const nextIdx = Math.min(Math.max(0, descriptor.index || 0), btns.length - 1);
          if (focusElementSafe(btns[nextIdx], focusOpts)) return true;
        }
      } else if (descriptor.type === "speaker-save-btn") {
        target = queryFocusTarget(root, '.speaker-save-btn[data-speaker-id="' + escapeAttrValue(descriptor.speakerId) + '"]');
        if (target) {
          const details = document.getElementById("speaker-roster-details");
          if (details) details.open = true;
          if (focusElementSafe(target, focusOpts)) return true;
        }
      } else if (descriptor.type === "speaker-me-btn") {
        target = queryFocusTarget(root, '.speaker-me-btn[data-speaker-id="' + escapeAttrValue(descriptor.speakerId) + '"]');
        if (target) {
          const details = document.getElementById("speaker-roster-details");
          if (details) details.open = true;
          if (focusElementSafe(target, focusOpts)) return true;
        }
      } else if (descriptor.type === "id") {
        target = document.getElementById(descriptor.id) || queryFocusTarget(root, "#" + descriptor.id);
        if (focusElementSafe(target, focusOpts)) return true;
      }

      if (fallbackSelector) {
        const fallback = queryFocusTarget(root, fallbackSelector);
        if (focusElementSafe(fallback, focusOpts)) return true;
        const main = document.getElementById("app-view");
        if (main && focusElementSafe(main, focusOpts)) return true;
      }
      return false;
    }

    function activateView(viewName, options = {}) {
      const { moveFocus = false, announce = moveFocus, announcement, token } = options;
      const cleanName = (viewName || "").trim();
      document.title = cleanName ? cleanName + " - " + APP_TITLE : APP_TITLE;

      if (moveFocus) {
        const focusToken = token !== undefined ? token : navigationToken;
        requestAnimationFrame(() => {
          if (!isCurrentNavigation(focusToken)) return;
          const main = document.getElementById("app-view");
          const heading = main ? main.querySelector('lustrous-text[heading="2"]') : null;
          const focusTarget = heading || main;
          if (focusTarget && typeof focusTarget.focus === "function") {
            focusTarget.focus();
            if (document.activeElement !== focusTarget && main && focusTarget !== main) {
              main.focus();
            }
          }
        });
      }

      if (announce) {
        announceStatus(announcement || cleanName || APP_TITLE);
      }
    }

    // 1. Theme Initialization (Light / System / Dark)
    const THEME_STORAGE_KEY = "omi-pixel-theme";
    const initialTheme = readLustrousThemePreference(THEME_STORAGE_KEY, "system");
    setLustrousTheme(initialTheme, { storageKey: THEME_STORAGE_KEY });

    const themeSwitcher = document.getElementById("theme-switcher");
    if (themeSwitcher) {
      themeSwitcher.options = [
        { value: "light", label: "Light", icon: "lightMode" },
        { value: "system", label: "Auto", icon: "contrast" },
        { value: "dark", label: "Dark", icon: "darkMode" },
      ];
      themeSwitcher.value = initialTheme;
      themeSwitcher.addEventListener("lustrous-change", (e) => {
        const next = e.detail?.value || "system";
        setLustrousTheme(next, { storageKey: THEME_STORAGE_KEY });
      });
    }

    // 2. Firebase Auth Config
    const authDisabled = {{.AuthDisabled}};
    const firebaseConfig = {
      apiKey: "{{.APIKey}}",
      authDomain: "{{.AuthDomain}}",
      projectId: "{{.ProjectID}}",
      storageBucket: "{{.StorageBucket}}",
      messagingSenderId: "{{.MessagingSenderID}}",
      appId: "{{.AppID}}"
    };

    const SPEAKER_TONES = ["cobalt", "emerald", "amber", "rose", "violet", "teal"];
    let auth = null;
    let currentUser = null;
    let currentIdToken = null;
    let activePollTimer = null;
    let navigationToken = 0;
    let hasBootedAuth = false;
    let cachedSessions = [];
    let cachedDuplicatePairs = [];
    let cachedDuplicateSessionIds = new Set();
    let activeSessionListSnapshot = "";
    let currentSearchQuery = "";
    let lastSessionStatuses = new Map();
    let lastDetailSessionStatus = { id: null, status: null };
    let activeSessionAudio = {
      sessionId: null,
      blobUrl: null,
      sizeBytes: 0,
      inFlightPromise: null,
      abortController: null,
    };
    let activeDupBlobUrls = [];
    const activeDupAbortControllers = new Set();
    const activeDupAudioInFlight = new Map();

    function nextNavigationToken() {
      navigationToken += 1;
      return navigationToken;
    }

    function isCurrentNavigation(token) {
      return token === navigationToken;
    }

    document.getElementById("brand-home-btn")?.addEventListener("click", () => navigate("/"));

    if (authDisabled) {
      currentUser = { email: "dev-user@localhost", displayName: "Local Dev" };
      currentIdToken = "dev-bypass-token";
      renderHeaderUser(currentUser);
      routeView({ moveFocus: false });
    } else if (!firebaseConfig.apiKey) {
      renderConfigMissing();
    } else {
      if (!firebase.apps.length) {
        firebase.initializeApp(firebaseConfig);
      }
      auth = firebase.auth();

      auth.onAuthStateChanged(async (user) => {
        const isInitialBoot = !hasBootedAuth;
        hasBootedAuth = true;
        currentUser = user;
        if (user) {
          try {
            currentIdToken = await user.getIdToken();
            renderHeaderUser(user);
            routeView({ moveFocus: !isInitialBoot });
          } catch (e) {
            console.error("Failed to get ID token", e);
            renderAuthGate("Failed to obtain authentication token: " + e.message);
          }
        } else {
          currentIdToken = null;
          renderHeaderGuest();
          renderAuthGate();
        }
      });
    }

    function renderHeaderUser(user) {
      const el = document.getElementById("header-actions");
      if (!el) return;
      const name = user.displayName || user.email;
      el.innerHTML =
        '<lustrous-flex align="center" gap="s" wrap="wrap">' +
        '<lustrous-text variant="label-medium" muted title="' + escapeHtml(user.email) + '">' + escapeHtml(name) + '</lustrous-text>' +
        '<lustrous-button id="nav-sessions-btn" variant="outline" size="s">Sessions</lustrous-button>' +
        '<lustrous-button id="sign-out-btn" variant="tonal" size="s">Sign Out</lustrous-button>' +
        '</lustrous-flex>';
      document.getElementById("nav-sessions-btn")?.addEventListener("click", () => navigate("/"));
      document.getElementById("sign-out-btn")?.addEventListener("click", signOut);
    }

    function renderHeaderGuest() {
      const el = document.getElementById("header-actions");
      if (el) el.innerHTML = "";
    }

    async function signInWithGoogle() {
      const provider = new firebase.auth.GoogleAuthProvider();
      try {
        await auth.signInWithPopup(provider);
      } catch (e) {
        console.error("Sign-in failed", e);
        renderAuthGate("Google Sign-In failed: " + e.message);
      }
    }

    async function signOut() {
      clearPollTimer();
      cleanupSessionAudio();
      cleanupDupBlobUrls();
      if (auth) {
        await auth.signOut();
      }
    }

    function renderConfigMissing() {
      clearPollTimer();
      cleanupSessionAudio();
      cleanupDupBlobUrls();
      nextNavigationToken();
      const main = document.getElementById("app-view");
      main.innerHTML =
        '<div class="auth-shell">' +
        '<lustrous-box background="surface-bright" border border-radius="xl" shadow="1" padding="2xl">' +
        '<lustrous-flex direction="column" gap="m">' +
        '<lustrous-icon name="settings" tone="primary" size="xl"></lustrous-icon>' +
        '<lustrous-text variant="headline-small" heading="2" tabindex="-1">Firebase Web Config Required</lustrous-text>' +
        '<lustrous-text variant="body-medium" muted>Set your Firebase Web application parameters in <code>infra/.env</code> (or run <code>make run-local-noauth</code> for offline dev):</lustrous-text>' +
        '<pre class="code-snippet">FIREBASE_API_KEY=your-web-api-key\nFIREBASE_APP_ID=your-web-app-id\nFIREBASE_MESSAGING_SENDER_ID=your-sender-id</pre>' +
        '</lustrous-flex>' +
        '</lustrous-box>' +
        '</div>';
      activateView("Setup Required", { moveFocus: true });
    }

    function renderAuthGate(errorMsg) {
      clearPollTimer();
      cleanupSessionAudio();
      cleanupDupBlobUrls();
      nextNavigationToken();
      const main = document.getElementById("app-view");
      const errorHtml = errorMsg
        ? renderStatusBanner({ variant: "error", icon: "warning", message: errorMsg })
        : "";
      main.innerHTML =
        '<div class="auth-shell">' +
        '<lustrous-box background="surface-bright" border border-radius="xl" shadow="1" padding="2xl">' +
        '<lustrous-flex direction="column" align="center" gap="l" style="text-align:center;">' +
        '<lustrous-icon name="lock" tone="primary" size="xl"></lustrous-icon>' +
        '<lustrous-text variant="headline-small" heading="2" tabindex="-1">Authentication Required</lustrous-text>' +
        '<lustrous-text variant="body-medium" muted>Sign in with your authorized Google account to review Omi wearable conversations, diarized transcripts, and 16kHz WAV recordings.</lustrous-text>' +
        errorHtml +
        '<lustrous-button id="google-signin-btn" variant="accent" icon="lock">Sign in with Google</lustrous-button>' +
        '</lustrous-flex>' +
        '</lustrous-box>' +
        '</div>';
      document.getElementById("google-signin-btn")?.addEventListener("click", signInWithGoogle);
      activateView("Sign In", { moveFocus: true, announce: !errorMsg });
    }

    // 3. API Helpers
    async function apiRequest(endpoint, options = {}) {
      if (!currentIdToken) throw new Error("Unauthenticated");
      const makeHeaders = (tok) => Object.assign({}, options.headers || {}, {
        "Authorization": "Bearer " + tok,
      });
      let resp = await fetch(endpoint, Object.assign({}, options, { headers: makeHeaders(currentIdToken) }));
      if (
        resp.status === 401 &&
        !(options.signal && options.signal.aborted) &&
        currentUser &&
        typeof currentUser.getIdToken === "function"
      ) {
        currentIdToken = await currentUser.getIdToken(true);
        resp = await fetch(endpoint, Object.assign({}, options, { headers: makeHeaders(currentIdToken) }));
      }
      if (resp.status === 403) {
        const err = new Error("ACCESS_DENIED");
        err.status = 403;
        throw err;
      }
      if (!resp.ok) {
        const err = new Error("API error: HTTP " + resp.status);
        err.status = resp.status;
        throw err;
      }
      return resp;
    }

    async function apiFetch(endpoint) {
      const resp = await apiRequest(endpoint);
      return resp.json();
    }

    // 4. Views Routing
    function clearPollTimer() {
      if (activePollTimer) {
        clearTimeout(activePollTimer);
        activePollTimer = null;
      }
    }

    function navigate(path) {
      clearPollTimer();
      cleanupSessionAudio();
      window.history.pushState({}, "", path);
      routeView({ moveFocus: true });
    }

    window.addEventListener("popstate", () => routeView({ moveFocus: true }));
    window.addEventListener("pagehide", () => {
      cleanupSessionAudio();
      cleanupDupBlobUrls();
    });

    function routeView(options = {}) {
      clearPollTimer();
      cleanupSessionAudio();
      cleanupDupBlobUrls();
      if (!currentUser) return;
      const token = nextNavigationToken();
      const moveFocus = Boolean(options.moveFocus);
      const path = window.location.pathname;
      if (path.indexOf("/sessions/") === 0) {
        const id = path.substring(10);
        renderSessionDetail(id, false, { moveFocus, token });
      } else {
        renderSessionList(false, { moveFocus, token });
      }
    }

    function statusBadgeTone(status) {
      switch (status) {
        case "completed": return "positive";
        case "processing": return "warning";
        case "failed": return "error";
        case "recording": return "cobalt";
        default: return "default";
      }
    }

    // 5. Session List View
    async function renderSessionList(silent = false, options = {}) {
      const token = options.token !== undefined
        ? options.token
        : (silent ? navigationToken : nextNavigationToken());
      const focusSelector = !silent && typeof options.focusSelector === "string" ? options.focusSelector : null;
      const moveFocus = !silent && Boolean(options.moveFocus);
      const main = document.getElementById("app-view");
      if (!silent) {
        activeSessionListSnapshot = "";
        liveRegionLastByDedupeKey.delete("session-search-results");
        main.innerHTML = renderLoadingState("Loading conversations…");
      }

      try {
        const nextSessions = (await apiFetch("/api/sessions")) || [];
        if (!isCurrentNavigation(token)) return;

        const changedTransitions = [];
        if (silent) {
          for (const item of nextSessions) {
            const prevStatus = lastSessionStatuses.get(item.id);
            if (prevStatus && prevStatus !== item.status) {
              changedTransitions.push({
                title: item.title || "Untitled Conversation",
                status: item.status,
              });
            }
          }
        }
        lastSessionStatuses = new Map(nextSessions.map((item) => [item.id, item.status]));
        const nextDuplicatePairs = findDuplicatePairs(nextSessions);
        const nextSnapshot = buildSessionListSnapshot(nextSessions, nextDuplicatePairs);

        cachedSessions = nextSessions;
        cachedDuplicatePairs = nextDuplicatePairs;
        cachedDuplicateSessionIds = new Set();
        for (const pair of cachedDuplicatePairs) {
          cachedDuplicateSessionIds.add(pair.a.id);
          cachedDuplicateSessionIds.add(pair.b.id);
        }

        const hasMountedList = Boolean(document.getElementById("sessions-cards"));
        if (silent && hasMountedList && nextSnapshot === activeSessionListSnapshot) {
          activateView("Recorded Conversations", { moveFocus: false, announce: false, token });
        } else {
          activeSessionListSnapshot = nextSnapshot;
          if (silent && hasMountedList) {
            renderDuplicatesBanner(cachedDuplicatePairs, { token });
            updateSessionCards({ announceSearch: false });
          } else {
            paintSessionList({ silent, token });
          }
          if (focusSelector) {
            activateView("Recorded Conversations", { moveFocus: false, announce: false, token });
            requestAnimationFrame(() => {
              if (!isCurrentNavigation(token)) return;
              const currentMain = document.getElementById("app-view");
              const target = queryFocusTarget(currentMain, focusSelector);
              if (!focusElementSafe(target, { preventScroll: true })) {
                activateView("Recorded Conversations", { moveFocus: true, announce: false, token });
              }
            });
          } else {
            activateView("Recorded Conversations", { moveFocus, announce: moveFocus, token });
          }
        }

        if (silent && changedTransitions.length > 0) {
          const failedItem = changedTransitions.find((t) => t.status === "failed");
          if (failedItem) {
            announceStatus("Conversation " + failedItem.title + " failed processing.");
          } else {
            const first = changedTransitions[0];
            announceStatus("Conversation " + first.title + " status changed to " + first.status + ".");
          }
        }

        if (cachedSessions.some((item) => item.status === "processing")) {
          clearPollTimer();
          activePollTimer = setTimeout(() => {
            if (isCurrentNavigation(token) && window.location.pathname === "/") {
              renderSessionList(true);
            }
          }, 8000);
        }
      } catch (e) {
        if (!isCurrentNavigation(token)) return;
        if (e.message === "ACCESS_DENIED") {
          renderAccessDenied();
        } else {
          main.innerHTML = renderStatusBanner({
            variant: "error",
            icon: "warning",
            message: "Failed to load sessions: " + e.message,
          });
          activateView("Error", { moveFocus: !silent, announce: false, token });
        }
      }
    }

    function paintSessionList(options = {}) {
      const main = document.getElementById("app-view");
      main.innerHTML =
        '<lustrous-flex direction="column" gap="l">' +
        '<lustrous-flex align="center" justify="space-between" gap="m" wrap="wrap">' +
        '<lustrous-flex direction="column" gap="xs">' +
        '<lustrous-text variant="headline-small" heading="2" tabindex="-1">Recorded Conversations</lustrous-text>' +
        '<lustrous-text id="sessions-count" variant="body-small" muted></lustrous-text>' +
        '</lustrous-flex>' +
        '<lustrous-flex align="center" gap="s">' +
        '<lustrous-search-bar id="session-search" variant="outlined" size="s" placeholder="Search sessions…" value="' + escapeHtml(currentSearchQuery) + '"></lustrous-search-bar>' +
        '<lustrous-button id="refresh-list-btn" variant="outline" size="s" icon="refresh">Refresh</lustrous-button>' +
        '</lustrous-flex>' +
        '</lustrous-flex>' +
        '<div id="duplicates-banner"></div>' +
        '<lustrous-flex id="sessions-cards" direction="column" gap="m"></lustrous-flex>' +
        '</lustrous-flex>';

      const searchEl = document.getElementById("session-search");
      if (searchEl) {
        searchEl.addEventListener("input", (e) => {
          currentSearchQuery = e.target.value || "";
          updateSessionCards({ announceSearch: true });
        });
        searchEl.addEventListener("lustrous-search", (e) => {
          currentSearchQuery = e.detail?.value || "";
          updateSessionCards({ announceSearch: true });
        });
        searchEl.addEventListener("lustrous-clear", () => {
          currentSearchQuery = "";
          updateSessionCards({ announceSearch: true });
        });
      }
      document.getElementById("refresh-list-btn")?.addEventListener("click", () =>
        renderSessionList(false, { focusSelector: "#refresh-list-btn" })
      );
      renderDuplicatesBanner(cachedDuplicatePairs, { token: options.token });
      updateSessionCards({ announceSearch: !options.silent, token: options.token });
    }

    function updateSessionCards(options = {}) {
      const container = document.getElementById("sessions-cards");
      const countEl = document.getElementById("sessions-count");
      if (!container) return;

      const q = currentSearchQuery.trim().toLowerCase();
      const filtered = q
        ? cachedSessions.filter((s) =>
            (s.title || "").toLowerCase().includes(q) ||
            (s.summary || "").toLowerCase().includes(q) ||
            (s.device_id || "").toLowerCase().includes(q)
          )
        : cachedSessions;

      const countText = filtered.length + " of " + cachedSessions.length + " session(s)";
      if (countEl) {
        countEl.textContent = countText;
      }

      if (options.announceSearch !== false) {
        let searchAnnouncement = countText;
        if (cachedSessions.length === 0) {
          searchAnnouncement = countText + ". No recorded sessions yet.";
        } else if (filtered.length === 0) {
          searchAnnouncement = countText + '. No conversations match "' + currentSearchQuery + '".';
        }
        announceStatus(searchAnnouncement, {
          debounceMs: 300,
          dedupeKey: "session-search-results",
        });
      }

      let cardsHtml = "";
      if (cachedSessions.length === 0) {
        cardsHtml =
          '<lustrous-box background="surface-container" border border-radius="l" padding="2xl">' +
          '<div class="centered-state">' +
          '<lustrous-icon name="micOff" size="xl"></lustrous-icon>' +
          '<lustrous-text variant="title-medium" heading="3">No recorded sessions yet</lustrous-text>' +
          '<lustrous-text variant="body-medium" muted>Connect your Omi wearable on Pixel and record a conversation to review it here.</lustrous-text>' +
          '</div>' +
          '</lustrous-box>';
      } else if (filtered.length === 0) {
        cardsHtml =
          '<lustrous-box background="surface-container" border border-radius="l" padding="xl">' +
          '<div class="centered-state">' +
          '<lustrous-text variant="body-medium" muted>No conversations match "' + escapeHtml(currentSearchQuery) + '".</lustrous-text>' +
          '</div>' +
          '</lustrous-box>';
      } else {
        for (const s of filtered) {
          const ts = s.started_at || s.created_at;
          const dateStr = ts
            ? new Date(ts).toLocaleDateString("en-US", { month: "short", day: "numeric", hour: "2-digit", minute: "2-digit" })
            : "-";
          const durStr = s.duration_seconds > 0 ? Math.round(s.duration_seconds) + "s" : "";
          const tone = statusBadgeTone(s.status);

          const isSmart = s.transcription_mode === "smart" || Boolean(s.has_smart_transcript) || Boolean(s.smart_transcript);
          cardsHtml +=
            '<lustrous-pressable class="session-card" data-session-id="' + escapeHtml(s.id) + '" background="surface-bright" border border-radius="l" padding="l" shadow="1">' +
            '<lustrous-flex direction="column" gap="s">' +
            '<lustrous-flex align="center" justify="space-between" gap="m">' +
            '<lustrous-text variant="title-medium" max-lines="1">' + escapeHtml(s.title || "Untitled Conversation") + '</lustrous-text>' +
            '<lustrous-flex align="center" gap="xs">' +
            (cachedDuplicateSessionIds.has(s.id) ? '<lustrous-badge size="compact" tone="warning">DUPLICATE</lustrous-badge>' : "") +
            (isSmart ? '<lustrous-badge size="compact" tone="cobalt">SMART</lustrous-badge>' : "") +
            '<lustrous-badge size="compact" tone="' + tone + '">' + escapeHtml((s.status || "unknown").toUpperCase()) + '</lustrous-badge>' +
            '</lustrous-flex>' +
            '</lustrous-flex>' +
            (s.summary
              ? '<lustrous-text variant="body-medium" muted max-lines="2">' + escapeHtml(s.summary) + '</lustrous-text>'
              : "") +
            '<div class="meta-row">' +
            '<span class="meta-item"><lustrous-icon name="clock" size="xs"></lustrous-icon>' + escapeHtml(dateStr) + '</span>' +
            (durStr ? '<span class="meta-item">' + escapeHtml(durStr) + '</span>' : "") +
            (s.device_id ? '<span class="meta-item"><lustrous-icon name="smartphone" size="xs"></lustrous-icon>' + escapeHtml(s.device_id) + '</span>' : "") +
            (s.has_audio ? '<span class="meta-item"><lustrous-icon name="volumeUp" size="xs" tone="primary"></lustrous-icon>16kHz WAV</span>' : "") +
            '</div>' +
            '</lustrous-flex>' +
            '</lustrous-pressable>';
        }
      }

      const savedFocus = captureFocusDescriptor(container);
      container.innerHTML = cardsHtml;
      container.querySelectorAll(".session-card").forEach((card) => {
        card.addEventListener("click", () => {
          const sid = card.getAttribute("data-session-id");
          if (sid) navigate("/sessions/" + sid);
        });
      });

      if (savedFocus) {
        const focusToken = options.token !== undefined ? options.token : navigationToken;
        requestAnimationFrame(() => {
          if (!isCurrentNavigation(focusToken)) return;
          const currentContainer = document.getElementById("sessions-cards");
          if (!currentContainer) return;
          restoreFocusDescriptor(currentContainer, savedFocus, "#refresh-list-btn");
        });
      }
    }

    // 6. Session Detail View
    let activeDetailSession = null;
    let activeDetailSegments = [];
    let activeDetailSnapshot = "";

    function cleanupSessionAudio() {
      if (activeSessionAudio.abortController) {
        try {
          activeSessionAudio.abortController.abort();
        } catch (_) {}
        activeSessionAudio.abortController = null;
      }
      if (activeSessionAudio.blobUrl) {
        URL.revokeObjectURL(activeSessionAudio.blobUrl);
        activeSessionAudio.blobUrl = null;
      }
      activeSessionAudio.sessionId = null;
      activeSessionAudio.sizeBytes = 0;
      activeSessionAudio.inFlightPromise = null;
    }

    function formatLoadAudioLabel(session) {
      let bytes = 0;
      if (session && session.audio_bytes > 0) {
        bytes = session.audio_bytes;
      } else if (session && session.duration_seconds > 0) {
        bytes = Math.round(session.duration_seconds * 32000 + 44);
      }
      if (bytes <= 0) return "Load audio";
      if (bytes < 1024 * 1024) {
        return "Load audio (" + Math.max(1, Math.round(bytes / 1024)) + " KB)";
      }
      return "Load audio (" + (bytes / (1024 * 1024)).toFixed(1) + " MB)";
    }

    function setButtonDisabled(btn, disabled) {
      if (!btn) return;
      btn.disabled = Boolean(disabled);
      if (disabled) {
        if (typeof btn.setAttribute === "function") btn.setAttribute("disabled", "");
      } else if (typeof btn.removeAttribute === "function") {
        btn.removeAttribute("disabled");
      }
    }

    function playAudioSafely(player) {
      if (!player || typeof player.play !== "function") return;
      try {
        const res = player.play();
        if (res && typeof res.catch === "function") {
          res.catch(() => {});
        }
      } catch (_) {}
    }

    function attachSessionAudioToDom(blobUrl, sizeBytes, options = {}) {
      const player = document.getElementById("session-audio-player");
      const loadRow = document.getElementById("session-audio-load-row");
      const loadBtn = document.getElementById("load-audio-btn");
      const statusText = document.getElementById("audio-status-text");
      if (!player) return null;
      const shouldMoveFocus = Boolean(
        document.activeElement &&
        ((loadBtn && document.activeElement === loadBtn) ||
          (loadRow && typeof loadRow.contains === "function" && loadRow.contains(document.activeElement)))
      );
      player.src = blobUrl;
      player.hidden = false;
      if (loadRow) loadRow.hidden = true;
      const readyMsg = "Audio loaded (" + (sizeBytes / 1024 / 1024).toFixed(1) + " MB)";
      if (statusText) statusText.textContent = readyMsg;
      if (typeof options.currentTime === "number" && options.currentTime > 0) {
        player.currentTime = options.currentTime;
      }
      if (shouldMoveFocus) {
        focusElementSafe(player, { preventScroll: true });
      }
      if (options.autoplay) {
        playAudioSafely(player);
      }
      return readyMsg;
    }

    function buildSpeakerRosterStats(session, segs) {
      const labels = (session && session.speaker_labels) ? session.speaker_labels : {};
      const userId = (session && typeof session.user_speaker_id === "number") ? session.user_speaker_id : null;
      const byId = new Map();
      for (const seg of segs) {
        const sid = typeof seg.speaker_id === "number" ? seg.speaker_id : 0;
        const dur = Math.max(0, (seg.end || 0) - (seg.start || 0));
        if (!byId.has(sid)) {
          byId.set(sid, {
            speakerId: sid,
            displayName: seg.speaker || ("Speaker " + (sid + 1)),
            customLabel: labels[String(sid)] || "",
            turns: 0,
            talkSeconds: 0,
            isUser: userId !== null ? sid === userId : Boolean(seg.is_user),
          });
        }
        const entry = byId.get(sid);
        entry.turns += 1;
        entry.talkSeconds += dur;
      }
      return Array.from(byId.values()).sort((a, b) => a.speakerId - b.speakerId);
    }

    function renderSpeakerRosterPanel(session, segs, preserveOpenState = false) {
      const container = document.getElementById("speaker-roster-container");
      if (!container) return;
      const roster = buildSpeakerRosterStats(session, segs);
      if (roster.length === 0) {
        container.innerHTML = "";
        return;
      }

      const unlabeledCount = roster.filter((sp) => !sp.customLabel).length;
      const existingDetails = document.getElementById("speaker-roster-details");
      const shouldBeOpen = preserveOpenState && existingDetails
        ? existingDetails.open
        : unlabeledCount > 0;

      let rowsHtml = "";
      for (const sp of roster) {
        const tone = SPEAKER_TONES[Math.abs(sp.speakerId) % SPEAKER_TONES.length];
        const talkLabel = sp.turns + " turn" + (sp.turns === 1 ? "" : "s") +
          (sp.talkSeconds > 0 ? " · " + formatDurationShort(sp.talkSeconds) : "");
        const defaultName = "Speaker " + (sp.speakerId + 1);
        rowsHtml +=
          '<div class="speaker-row" data-roster-speaker-id="' + sp.speakerId + '">' +
          '<div class="speaker-row-left">' +
          '<lustrous-badge tone="' + tone + '">' + escapeHtml(sp.displayName) + (sp.isUser ? ' (Me)' : '') + '</lustrous-badge>' +
          '<lustrous-text variant="body-small" muted>' + escapeHtml(talkLabel) + '</lustrous-text>' +
          '</div>' +
          '<div class="speaker-row-controls">' +
          '<input type="text" class="speaker-name-input" data-speaker-input="' + sp.speakerId + '" ' +
          'value="' + escapeHtml(sp.customLabel) + '" placeholder="' + escapeHtml(defaultName) + '" ' +
          'aria-label="Name for ' + escapeHtml(defaultName) + '" maxlength="80" />' +
          '<lustrous-button class="speaker-save-btn" data-speaker-id="' + sp.speakerId + '" variant="outline" size="s" aria-label="Save name for ' + escapeHtml(sp.displayName) + '">Save</lustrous-button>' +
          '<lustrous-togglable-button class="speaker-me-btn" data-speaker-id="' + sp.speakerId + '" size="s"' + (sp.isUser ? ' selected' : '') + ' aria-label="Me for ' + escapeHtml(sp.displayName) + '">' +
          'Me' + (sp.isUser ? '<span aria-hidden="true"> ✓</span>' : '') +
          '</lustrous-togglable-button>' +
          '</div>' +
          '</div>';
      }

      const summarySubtitle = unlabeledCount > 0
        ? unlabeledCount + " unlabeled — click to rename or collapse"
        : "All labeled — click to edit";

      container.innerHTML =
        '<lustrous-box background="surface-container" border border-radius="l" padding="l">' +
        '<details id="speaker-roster-details" class="speaker-roster-details"' + (shouldBeOpen ? ' open' : '') + '>' +
        '<summary>' +
        '<lustrous-flex align="center" gap="s">' +
        '<span class="speaker-roster-chevron" aria-hidden="true">▶</span>' +
        '<lustrous-text variant="title-small" heading="3">Speakers (' + roster.length + ')</lustrous-text>' +
        (unlabeledCount === 0
          ? '<lustrous-badge tone="success">All labeled</lustrous-badge>'
          : '<lustrous-badge tone="warning">' + unlabeledCount + ' unlabeled</lustrous-badge>') +
        '</lustrous-flex>' +
        '<lustrous-text variant="body-small" muted>' + escapeHtml(summarySubtitle) + '</lustrous-text>' +
        '</summary>' +
        '<div class="speakers-roster">' + rowsHtml + '</div>' +
        '</details>' +
        '</lustrous-box>';

      container.querySelectorAll(".speaker-save-btn").forEach((btn) => {
        btn.addEventListener("click", () => {
          const sid = Number(btn.getAttribute("data-speaker-id"));
          const input = container.querySelector('.speaker-name-input[data-speaker-input="' + sid + '"]');
          if (input) saveSpeakerLabel(session.id, sid, input.value, '.speaker-save-btn[data-speaker-id="' + sid + '"]');
        });
      });
      container.querySelectorAll(".speaker-name-input").forEach((input) => {
        input.addEventListener("keydown", (e) => {
          if (e.key === "Enter") {
            e.preventDefault();
            const sid = Number(input.getAttribute("data-speaker-input"));
            saveSpeakerLabel(session.id, sid, input.value, '.speaker-name-input[data-speaker-input="' + sid + '"]');
          }
        });
      });
      container.querySelectorAll(".speaker-me-btn").forEach((btn) => {
        btn.addEventListener("lustrous-change", (e) => {
          e.preventDefault();
          const sid = Number(btn.getAttribute("data-speaker-id"));
          const markAsMe = Boolean(e.detail && e.detail.selected);
          toggleUserSpeaker(session.id, sid, markAsMe);
        });
      });
    }

    function applyUpdatedSpeakerDetail(detail, focusSelector = null) {
      activeDetailSession = detail.Session || detail;
      activeDetailSegments = detail.segments || [];
      activeDetailSnapshot = JSON.stringify({ session: activeDetailSession, segments: activeDetailSegments });
      renderSpeakerRosterPanel(activeDetailSession, activeDetailSegments, true);

      if (focusSelector) {
        const restoreFocus = () => {
          const rosterEl = document.getElementById("speaker-roster-container");
          const focusTarget = rosterEl ? rosterEl.querySelector(focusSelector) : null;
          if (!focusTarget) return;
          if (focusTarget.updateComplete && typeof focusTarget.updateComplete.then === "function") {
            focusTarget.updateComplete.then(() => focusTarget.focus());
          } else {
            focusTarget.focus();
          }
        };
        restoreFocus();
        requestAnimationFrame(restoreFocus);
      }

      const turnsEl = document.getElementById("transcript-turns");
      if (turnsEl) {
        const cards = turnsEl.querySelectorAll(".turn-card");
        cards.forEach((card, idx) => {
          const seg = activeDetailSegments[idx];
          if (!seg) return;
          card.setAttribute("background", seg.is_user ? "user-bubble" : "surface-bright");
          const badge = card.querySelector(".turn-speaker-badge");
          if (badge) {
            badge.textContent = seg.speaker + (seg.is_user ? " (Me)" : "");
          }
        });
      }
    }

    async function saveSpeakerLabel(sessionId, speakerId, newName, focusSelector = null) {
      const activeBeforeSave = document.activeElement;
      try {
        const labels = {};
        labels[String(speakerId)] = (newName || "").trim();
        const resp = await apiRequest("/api/sessions/" + sessionId + "/speakers", {
          method: "PATCH",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ speaker_labels: labels }),
        });
        const detail = await resp.json();
        const shouldRestoreFocus = Boolean(focusSelector) && document.activeElement === activeBeforeSave;
        applyUpdatedSpeakerDetail(detail, shouldRestoreFocus ? focusSelector : null);
        const msg = labels[String(speakerId)] ? "Speaker renamed to " + labels[String(speakerId)] : "Speaker name cleared";
        showSnack(msg, { variant: "positive" });
      } catch (e) {
        showSnack("Failed to update speaker: " + e.message, { variant: "error" });
      }
    }

    async function toggleUserSpeaker(sessionId, speakerId, markAsMe) {
      try {
        const payload = markAsMe ? { user_speaker_id: speakerId } : { clear_user: true };
        const resp = await apiRequest("/api/sessions/" + sessionId + "/speakers", {
          method: "PATCH",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(payload),
        });
        const detail = await resp.json();
        applyUpdatedSpeakerDetail(detail, '.speaker-me-btn[data-speaker-id="' + speakerId + '"]');
        const msg = markAsMe ? "Marked speaker as Me" : "Cleared Me assignment";
        showSnack(msg, { variant: "positive" });
      } catch (e) {
        showSnack("Failed to update speaker: " + e.message, { variant: "error" });
      }
    }

    function focusSpeakerEditor(speakerId) {
      const details = document.getElementById("speaker-roster-details");
      if (details) details.open = true;
      const input = document.querySelector('.speaker-name-input[data-speaker-input="' + speakerId + '"]');
      if (input) {
        input.scrollIntoView({ behavior: "smooth", block: "center" });
        input.focus();
        input.select();
      }
    }

    async function renderSessionDetail(sessionId, silent = false, options = {}) {
      const token = options.token !== undefined
        ? options.token
        : (silent ? navigationToken : nextNavigationToken());
      const moveFocus = !silent && Boolean(options.moveFocus);
      const main = document.getElementById("app-view");
      if (!silent) {
        if (activeSessionAudio.sessionId === sessionId && activeSessionAudio.inFlightPromise) {
          cleanupSessionAudio();
        }
        liveRegionLastByDedupeKey.delete("session-detail-status:" + sessionId);
        liveRegionLastByDedupeKey.delete("audio-status:" + sessionId);
        main.innerHTML = renderLoadingState("Loading conversation…");
      }

      try {
        const detail = await apiFetch("/api/sessions/" + sessionId);
        if (!isCurrentNavigation(token)) return;

        const s = detail.Session || detail;
        const segs = detail.segments || [];
        const sessionTitle = (s.title || "").trim() || "Conversation Session";
        const snapshot = JSON.stringify({ session: s, segments: segs });

        if (
          silent &&
          activeDetailSession &&
          activeDetailSession.id === s.id &&
          snapshot === activeDetailSnapshot &&
          document.getElementById("back-sessions-btn")
        ) {
          activateView(sessionTitle, { moveFocus: false, announce: false });
          if (s.status === "processing") {
            clearPollTimer();
            activePollTimer = setTimeout(() => {
              if (isCurrentNavigation(token) && window.location.pathname === "/sessions/" + sessionId) {
                renderSessionDetail(sessionId, true);
              }
            }, 5000);
          }
          return;
        }

        const savedFocus = silent ? captureFocusDescriptor(main) : null;
        let prevAudioTime = 0;
        let prevAudioPlaying = false;
        if (silent && activeSessionAudio.sessionId === sessionId && activeSessionAudio.blobUrl) {
          const existingPlayer = document.getElementById("session-audio-player");
          if (existingPlayer) {
            if (typeof existingPlayer.currentTime === "number" && existingPlayer.currentTime > 0) {
              prevAudioTime = existingPlayer.currentTime;
            }
            prevAudioPlaying = existingPlayer.paused === false;
          }
        }
        if (activeSessionAudio.sessionId && activeSessionAudio.sessionId !== sessionId) {
          cleanupSessionAudio();
        }
        if (!s.has_audio && activeSessionAudio.sessionId === sessionId) {
          cleanupSessionAudio();
        }

        activeDetailSession = s;
        activeDetailSegments = segs;
        activeDetailSnapshot = snapshot;

        const statusChanged =
          lastDetailSessionStatus.id !== sessionId ||
          lastDetailSessionStatus.status !== s.status;
        lastDetailSessionStatus = { id: sessionId, status: s.status };
        const shouldAnnounceStatus = !silent || statusChanged;

        const ts = s.started_at || s.created_at;
        const dateStr = ts ? new Date(ts).toLocaleString() : "-";
        const durStr = s.duration_seconds > 0 ? s.duration_seconds.toFixed(1) + "s" : "";
        const isSmart = s.transcription_mode === "smart" || Boolean(s.smart_transcript);
        const hasSmartTranscript = Boolean(s.smart_transcript && s.smart_transcript.trim());

        let statusBannerHtml = "";
        if (s.status === "processing") {
          statusBannerHtml = renderStatusBanner({
            variant: "warning",
            heading: "Diarizing in Background…",
            bodyHtml:
              '<lustrous-flex align="center" gap="m">' +
              '<lustrous-spinner size="s"></lustrous-spinner>' +
              '<lustrous-text variant="body-medium" shimmer>Gemini Transcribe 1 is separating speakers and generating a summary. This page refreshes automatically.</lustrous-text>' +
              '</lustrous-flex>',
            announceText: "Diarizing in Background. Gemini Transcribe 1 is separating speakers and generating a summary. This page refreshes automatically.",
            announce: shouldAnnounceStatus,
            dedupeKey: "session-detail-status:" + sessionId,
          });
        } else if (s.status === "failed" && s.has_audio) {
          statusBannerHtml = renderStatusBanner({
            id: "retry-diarize-banner",
            variant: "error",
            icon: "warning",
            heading: "Diarization Failed",
            primaryAction: "Retry Diarization",
            message: "Audio is safely stored in Cloud Storage. Retry diarization whenever ready.",
            announce: shouldAnnounceStatus,
            dedupeKey: "session-detail-status:" + sessionId,
          });
        } else if (silent && statusChanged && s.status === "completed") {
          announceStatus("Conversation diarization completed.", {
            dedupeKey: "session-detail-status:" + sessionId,
          });
        }

        const summaryHtml = s.summary
          ? '<lustrous-banner variant="info" icon="chatSpark2" heading="AI Summary">' + escapeHtml(s.summary) + '</lustrous-banner>'
          : "";

        let turnsHtml = "";
        if (segs.length === 0) {
          turnsHtml =
            '<lustrous-box background="surface-container" border border-radius="l" padding="xl">' +
            '<div class="centered-state">' +
            '<lustrous-text variant="body-medium" muted>' +
            (s.status === "processing" ? "Waiting for diarized speaker turns…" : "No diarized segments available yet.") +
            '</lustrous-text>' +
            '</div>' +
            '</lustrous-box>';
        } else {
          for (let idx = 0; idx < segs.length; idx++) {
            const seg = segs[idx];
            const turnKey = turnKeyForSegment(seg, idx);
            const tone = SPEAKER_TONES[Math.abs(seg.speaker_id || 0) % SPEAKER_TONES.length];
            const turnBg = seg.is_user ? "user-bubble" : "surface-bright";
            turnsHtml +=
              '<lustrous-pressable class="turn-card" data-turn-key="' + escapeHtml(turnKey) + '" data-start="' + seg.start + '" background="' + turnBg + '" border border-radius="l" padding="l">' +
              '<lustrous-flex direction="column" gap="s">' +
              '<lustrous-flex align="center" justify="space-between" gap="m">' +
              '<button type="button" class="turn-speaker-btn" data-turn-key="' + escapeHtml(turnKey) + '" data-speaker-id="' + (seg.speaker_id || 0) + '" title="Click to rename speaker">' +
              '<lustrous-badge class="turn-speaker-badge" tone="' + tone + '">' + escapeHtml(seg.speaker) + (seg.is_user ? ' (Me)' : '') + '</lustrous-badge>' +
              '</button>' +
              '<span class="meta-item"><lustrous-icon name="playArrow" size="xs"></lustrous-icon>' + seg.start.toFixed(1) + 's – ' + seg.end.toFixed(1) + 's</span>' +
              '</lustrous-flex>' +
              '<lustrous-text variant="body-large">' + escapeHtml(seg.text) + '</lustrous-text>' +
              '</lustrous-flex>' +
              '</lustrous-pressable>';
          }
        }

        const smartPanelHtml = hasSmartTranscript
          ? '<lustrous-box id="smart-transcript-panel" background="surface-bright" border border-radius="l" padding="xl">' +
            '<lustrous-flex direction="column" gap="m">' +
            '<lustrous-flex align="center" gap="s">' +
            '<lustrous-badge tone="cobalt">SMART CORRECTED</lustrous-badge>' +
            '<lustrous-text variant="body-small" muted>Disfluencies removed &amp; inline verbal self-corrections resolved by Gemini Transcribe 1 Smart mode.</lustrous-text>' +
            '</lustrous-flex>' +
            '<lustrous-text variant="body-large" style="line-height:1.7;">' + escapeHtml(s.smart_transcript) + '</lustrous-text>' +
            '</lustrous-flex>' +
            '</lustrous-box>'
          : "";

        const hasLoadedSessionAudio = Boolean(
          s.has_audio && activeSessionAudio.sessionId === sessionId && activeSessionAudio.blobUrl
        );
        const isLoadingSessionAudio = Boolean(
          s.has_audio && activeSessionAudio.sessionId === sessionId && activeSessionAudio.inFlightPromise
        );
        const audioPlayerHtml = s.has_audio
          ? '<lustrous-box id="audio-player-container" background="surface-container" border border-radius="l" padding="l">' +
            '<lustrous-flex direction="column" gap="s">' +
            '<lustrous-flex align="center" justify="space-between" gap="m" wrap="wrap">' +
            '<lustrous-flex align="center" gap="s">' +
            '<lustrous-icon name="volumeUp" tone="primary" size="s"></lustrous-icon>' +
            '<lustrous-text variant="title-small">Session Recording (16kHz WAV)</lustrous-text>' +
            '</lustrous-flex>' +
            '<lustrous-text id="audio-status-text" variant="body-small" muted>' +
            (isLoadingSessionAudio ? "Loading audio…" : "Click Load audio or select any turn to listen") +
            '</lustrous-text>' +
            '</lustrous-flex>' +
            '<lustrous-flex id="session-audio-load-row" align="center" justify="space-between" gap="m" wrap="wrap"' +
            (hasLoadedSessionAudio ? " hidden" : "") +
            '>' +
            '<lustrous-button id="load-audio-btn" variant="outline" size="s" icon="download"' +
            (isLoadingSessionAudio ? " disabled" : "") +
            '>' + escapeHtml(formatLoadAudioLabel(s)) + '</lustrous-button>' +
            '<lustrous-text variant="body-small" muted>Audio is loaded on demand to save bandwidth</lustrous-text>' +
            '</lustrous-flex>' +
            '<audio id="session-audio-player" controls preload="metadata"' +
            (hasLoadedSessionAudio ? "" : " hidden") +
            '></audio>' +
            '</lustrous-flex>' +
            '</lustrous-box>'
          : "";

        main.innerHTML =
          '<lustrous-flex direction="column" gap="l">' +
          '<lustrous-flex align="center" justify="space-between" gap="m" wrap="wrap">' +
          '<lustrous-button id="back-sessions-btn" variant="on-surface-variant" size="s" icon="arrowBack">Back to Sessions</lustrous-button>' +
          '<lustrous-flex align="center" gap="s">' +
          '<lustrous-button id="copy-transcript-btn" variant="outline" size="s" icon="copy">Copy</lustrous-button>' +
          '<lustrous-dialog id="delete-dialog" modal dismissible heading="Delete Conversation?" primary-action="Delete" secondary-action="Cancel">' +
          '<lustrous-button id="delete-session-btn" slot="trigger" variant="tonal" size="s" icon="delete">Delete</lustrous-button>' +
          'This permanently deletes the recording transcript, speaker turns, and stored 16kHz WAV audio.' +
          '</lustrous-dialog>' +
          '</lustrous-flex>' +
          '</lustrous-flex>' +

          '<lustrous-box background="surface-bright" border border-radius="xl" padding="xl" shadow="1">' +
          '<lustrous-flex direction="column" gap="s">' +
          '<lustrous-flex align="center" justify="space-between" gap="m" wrap="wrap">' +
          '<lustrous-text variant="headline-medium" heading="2" tabindex="-1">' + escapeHtml(sessionTitle) + '</lustrous-text>' +
          '<lustrous-flex align="center" gap="xs">' +
          (isSmart ? '<lustrous-badge tone="cobalt">SMART</lustrous-badge>' : "") +
          '<lustrous-badge tone="' + statusBadgeTone(s.status) + '">' + escapeHtml((s.status || "unknown").toUpperCase()) + '</lustrous-badge>' +
          '</lustrous-flex>' +
          '</lustrous-flex>' +
          '<div class="meta-row">' +
          '<span class="meta-item"><lustrous-icon name="clock" size="xs"></lustrous-icon>' + escapeHtml(dateStr) + '</span>' +
          (durStr ? '<span class="meta-item">Duration: ' + escapeHtml(durStr) + '</span>' : "") +
          (s.language ? '<span class="meta-item">Language: ' + escapeHtml(s.language) + '</span>' : "") +
          '</div>' +
          '</lustrous-flex>' +
          '</lustrous-box>' +

          statusBannerHtml +

          audioPlayerHtml +

          summaryHtml +

          '<div id="speaker-roster-container"></div>' +

          '<lustrous-flex align="center" justify="space-between" gap="m" wrap="wrap">' +
          '<lustrous-text variant="title-large" heading="3">' +
          (hasSmartTranscript ? "Transcript" : "Diarized Transcript (" + segs.length + " turns)") +
          '</lustrous-text>' +
          (hasSmartTranscript
            ? '<lustrous-segmented-control id="transcript-view-switcher" label="Transcript view" size="s"></lustrous-segmented-control>'
            : "") +
          '</lustrous-flex>' +
          smartPanelHtml +
          '<lustrous-flex id="transcript-turns" direction="column" gap="m"' +
          (hasSmartTranscript ? ' style="display:none;"' : "") +
          '>' + turnsHtml + '</lustrous-flex>' +
          '</lustrous-flex>';

        // Wire Smart vs Diarized view switcher when Smart transcript is present
        if (hasSmartTranscript) {
          const switcher = document.getElementById("transcript-view-switcher");
          const smartPanel = document.getElementById("smart-transcript-panel");
          const turnsPanel = document.getElementById("transcript-turns");
          if (switcher) {
            switcher.options = [
              { value: "smart", label: "Smart Transcript" },
              { value: "diarized", label: "Diarized (" + segs.length + ")" },
            ];
            switcher.value = "smart";
            switcher.addEventListener("lustrous-change", (e) => {
              const mode = e.detail?.value || "smart";
              if (smartPanel) smartPanel.style.display = mode === "smart" ? "" : "none";
              if (turnsPanel) turnsPanel.style.display = mode === "diarized" ? "" : "none";
            });
          }
        }

        // Wire event listeners (zero inline onclick)
        renderSpeakerRosterPanel(activeDetailSession, activeDetailSegments);
        document.getElementById("back-sessions-btn")?.addEventListener("click", () => navigate("/"));
        document.getElementById("copy-transcript-btn")?.addEventListener("click", () => {
          copyTranscriptToClipboard(activeDetailSession || s, activeDetailSegments || segs);
        });
        document.getElementById("retry-diarize-banner")?.addEventListener("lustrous-action", (e) => {
          if (e.detail?.action === "primary") {
            reprocessSession(sessionId);
          }
        });
        document.getElementById("delete-dialog")?.addEventListener("lustrous-action", async (e) => {
          if (e.detail?.action === "primary") {
            await deleteSession(sessionId);
          }
        });
        main.querySelectorAll(".turn-speaker-btn").forEach((btn) => {
          btn.addEventListener("click", (e) => {
            e.stopPropagation();
            const sid = Number(btn.getAttribute("data-speaker-id") || "0");
            focusSpeakerEditor(sid);
          });
        });
        main.querySelectorAll(".turn-card").forEach((card) => {
          card.addEventListener("click", () => {
            const start = parseFloat(card.getAttribute("data-start") || "0");
            seekAudio(start);
          });
        });

        if (s.has_audio) {
          document.getElementById("load-audio-btn")?.addEventListener("click", () => {
            loadAudioPlayer(sessionId, token, { autoplay: true });
          });
          if (hasLoadedSessionAudio) {
            attachSessionAudioToDom(activeSessionAudio.blobUrl, activeSessionAudio.sizeBytes, {
              currentTime: prevAudioTime,
              autoplay: prevAudioPlaying,
            });
          }
        }

        if (savedFocus) {
          requestAnimationFrame(() => {
            if (!isCurrentNavigation(token)) return;
            const currentMain = document.getElementById("app-view");
            if (!currentMain) return;
            const restored = restoreFocusDescriptor(currentMain, savedFocus, null);
            if (!restored) {
              activateView(sessionTitle, { moveFocus: true, announce: false, token });
            }
          });
        }

        activateView(sessionTitle, { moveFocus, announce: moveFocus, token });

        if (s.status === "processing") {
          clearPollTimer();
          activePollTimer = setTimeout(() => {
            if (isCurrentNavigation(token) && window.location.pathname === "/sessions/" + sessionId) {
              renderSessionDetail(sessionId, true);
            }
          }, 5000);
        }
      } catch (e) {
        if (!isCurrentNavigation(token)) return;
        if (e.message === "ACCESS_DENIED") {
          renderAccessDenied();
        } else {
          main.innerHTML = renderStatusBanner({
            variant: "error",
            icon: "warning",
            message: "Failed to load conversation: " + e.message,
          });
          activateView("Error", { moveFocus: !silent, announce: false, token });
        }
      }
    }

    async function copyTranscriptToClipboard(session, segs) {
      const lines = ["Title: " + (session.title || "Conversation")];
      if (session.summary) {
        lines.push("", "Summary:", session.summary);
      }
      if (session.smart_transcript) {
        lines.push("", "Smart Corrected Transcript:", session.smart_transcript);
      }
      if (segs.length > 0) {
        lines.push("", "Diarized Transcript:");
        for (const seg of segs) {
          lines.push("[" + seg.start.toFixed(1) + "s] " + seg.speaker + ": " + seg.text);
        }
      }
      try {
        await navigator.clipboard.writeText(lines.join("\n"));
        showSnack("Transcript copied to clipboard", { variant: "positive" });
      } catch (e) {
        showSnack("Failed to copy transcript", { variant: "error" });
      }
    }

    async function reprocessSession(sessionId) {
      try {
        await apiRequest("/api/sessions/" + sessionId + "/reprocess?async=true", { method: "POST" });
        showSnack("Re-diarization started in background", { variant: "positive" });
        await renderSessionDetail(sessionId, false, { moveFocus: true });
      } catch (e) {
        showSnack("Failed to retry diarization: " + e.message, { variant: "error" });
      }
    }

    async function deleteSession(sessionId) {
      try {
        await apiRequest("/api/sessions/" + sessionId, { method: "DELETE" });
        showSnack("Conversation deleted", { variant: "positive" });
        navigate("/");
      } catch (e) {
        showSnack("Failed to delete session: " + e.message, { variant: "error" });
      }
    }

    async function loadAudioPlayer(sessionId, token, options = {}) {
      const player = document.getElementById("session-audio-player");
      if (!player) return null;
      const silent = Boolean(options.silent);
      const autoplay = Boolean(options.autoplay);
      const dedupeKey = "audio-status:" + sessionId;

      if (activeSessionAudio.sessionId && activeSessionAudio.sessionId !== sessionId) {
        cleanupSessionAudio();
      }

      if (activeSessionAudio.sessionId === sessionId && activeSessionAudio.blobUrl) {
        attachSessionAudioToDom(activeSessionAudio.blobUrl, activeSessionAudio.sizeBytes, { autoplay });
        return activeSessionAudio.blobUrl;
      }

      if (activeSessionAudio.sessionId === sessionId && activeSessionAudio.inFlightPromise) {
        const existingUrl = await activeSessionAudio.inFlightPromise;
        if (existingUrl && autoplay && (token === undefined || isCurrentNavigation(token))) {
          attachSessionAudioToDom(existingUrl, activeSessionAudio.sizeBytes, { autoplay: true });
        }
        return existingUrl;
      }

      const loadBtn = document.getElementById("load-audio-btn");
      const statusText = document.getElementById("audio-status-text");
      const controller = typeof AbortController !== "undefined" ? new AbortController() : null;
      activeSessionAudio.sessionId = sessionId;
      activeSessionAudio.abortController = controller;

      const fetchPromise = (async () => {
        try {
          setButtonDisabled(loadBtn, true);
          if (!silent) {
            if (statusText) statusText.textContent = "Loading audio…";
            announceStatus("Loading session audio…", { dedupeKey });
          }

          const resp = await apiRequest(
            "/api/sessions/" + sessionId + "/audio",
            controller ? { signal: controller.signal } : {}
          );
          if (
            (controller && controller.signal.aborted) ||
            (token !== undefined && !isCurrentNavigation(token)) ||
            activeSessionAudio.abortController !== controller
          ) {
            return null;
          }

          const blob = await resp.blob();
          if (
            (controller && controller.signal.aborted) ||
            (token !== undefined && !isCurrentNavigation(token)) ||
            activeSessionAudio.abortController !== controller
          ) {
            return null;
          }

          const blobUrl = URL.createObjectURL(blob);
          if (
            (controller && controller.signal.aborted) ||
            (token !== undefined && !isCurrentNavigation(token)) ||
            activeSessionAudio.abortController !== controller
          ) {
            URL.revokeObjectURL(blobUrl);
            return null;
          }

          activeSessionAudio.blobUrl = blobUrl;
          activeSessionAudio.sizeBytes = blob.size || 0;
          const readyMsg = attachSessionAudioToDom(blobUrl, activeSessionAudio.sizeBytes, { autoplay });
          if (readyMsg) {
            announceStatus(readyMsg, { dedupeKey });
          }
          return blobUrl;
        } catch (e) {
          if (
            (controller && controller.signal.aborted) ||
            (e && e.name === "AbortError") ||
            (token !== undefined && !isCurrentNavigation(token))
          ) {
            return null;
          }
          if (e && e.status === 404) {
            const container = document.getElementById("audio-player-container");
            if (container) container.hidden = true;
            return null;
          }
          if (e && e.message === "ACCESS_DENIED") {
            renderAccessDenied();
            return null;
          }
          setButtonDisabled(document.getElementById("load-audio-btn"), false);
          console.error("Failed to load audio stream", e);
          const errMsg = e && e.status ? "Audio unavailable (HTTP " + e.status + ")" : "Audio stream error";
          const currentStatusText = document.getElementById("audio-status-text");
          if (currentStatusText) currentStatusText.textContent = errMsg;
          announceStatus(errMsg, { dedupeKey });
          return null;
        } finally {
          if (activeSessionAudio.abortController === controller) {
            activeSessionAudio.abortController = null;
          }
          if (activeSessionAudio.inFlightPromise === fetchPromise) {
            activeSessionAudio.inFlightPromise = null;
          }
        }
      })();

      activeSessionAudio.inFlightPromise = fetchPromise;
      return fetchPromise;
    }

    async function seekAudio(startTimeSec) {
      if (!activeDetailSession || !activeDetailSession.has_audio) return;
      const sessionId = activeDetailSession.id;
      const token = navigationToken;
      let blobUrl = activeSessionAudio.sessionId === sessionId ? activeSessionAudio.blobUrl : null;
      if (!blobUrl) {
        blobUrl = await loadAudioPlayer(sessionId, token, { autoplay: false });
      }
      if (!blobUrl || !isCurrentNavigation(token)) return;
      const player = document.getElementById("session-audio-player");
      if (!player) return;
      if (!player.src) {
        attachSessionAudioToDom(blobUrl, activeSessionAudio.sizeBytes, { autoplay: false });
      }
      player.currentTime = startTimeSec;
      playAudioSafely(player);
    }

    // 7. Duplicate Detection & Side-by-Side Resolution
    function cleanupDupBlobUrls() {
      for (const controller of activeDupAbortControllers) {
        try {
          controller.abort();
        } catch (_) {}
      }
      activeDupAbortControllers.clear();
      activeDupAudioInFlight.clear();
      for (const url of activeDupBlobUrls) {
        URL.revokeObjectURL(url);
      }
      activeDupBlobUrls = [];
    }

    function formatDurationShort(sec) {
      if (!sec || sec <= 0) return "0s";
      const s = Math.round(sec);
      const mins = Math.floor(s / 60);
      const rem = s % 60;
      return mins > 0 ? mins + "m " + rem + "s" : rem + "s";
    }

    function formatBytesMb(bytes) {
      if (!bytes || bytes <= 0) return "—";
      if (bytes < 1024 * 1024) return Math.round(bytes / 1024) + " KB";
      return (bytes / (1024 * 1024)).toFixed(2) + " MB";
    }

    function findDuplicatePairs(sessions) {
      const pairs = [];
      if (!Array.isArray(sessions) || sessions.length < 2) {
        return pairs;
      }

      const meta = new Array(sessions.length);
      for (let i = 0; i < sessions.length; i++) {
        const s = sessions[i];
        const startMs = Date.parse(s.started_at || s.created_at || "");
        // Use actual audio duration rather than finished_at (which reflects server
        // diarization/upload completion time and can lag behind recording end on retries).
        const durMs = Math.max(0, s.duration_seconds || 0) * 1000;
        const hasValidWindow = Number.isFinite(startMs) && durMs > 0;
        const dismissed = Array.isArray(s.duplicate_dismissed_ids) && s.duplicate_dismissed_ids.length > 0
          ? new Set(s.duplicate_dismissed_ids)
          : null;
        meta[i] = {
          startMs,
          durMs,
          endMs: hasValidWindow ? startMs + durMs : NaN,
          hasValidWindow,
          dismissed,
        };
      }

      for (let i = 0; i < sessions.length; i++) {
        const a = sessions[i];
        const ma = meta[i];
        for (let j = i + 1; j < sessions.length; j++) {
          const b = sessions[j];
          const mb = meta[j];
          if ((ma.dismissed && ma.dismissed.has(b.id)) || (mb.dismissed && mb.dismissed.has(a.id))) {
            continue;
          }

          if (a.audio_sha256 && b.audio_sha256 && a.audio_sha256 === b.audio_sha256) {
            pairs.push({ a, b, reason: "Exact duplicate audio", tone: "warning" });
            continue;
          }
          if (a.duplicate_of === b.id || b.duplicate_of === a.id) {
            pairs.push({ a, b, reason: "Alternate upload for same session", tone: "warning" });
            continue;
          }

          if (!ma.hasValidWindow || !mb.hasValidWindow) continue;

          const overlapMs = Math.min(ma.endMs, mb.endMs) - Math.max(ma.startMs, mb.startMs);
          const minDurMs = Math.min(ma.durMs, mb.durMs);

          const significantOverlap =
            (overlapMs >= 5000 && overlapMs >= minDurMs * 0.5) ||
            Math.abs(ma.startMs - mb.startMs) <= 15 * 1000;

          if (significantOverlap) {
            pairs.push({ a, b, reason: "Overlapping recording window", tone: "cobalt" });
          }
        }
      }
      return pairs;
    }

    function renderDuplicatesBanner(pairs, options = {}) {
      const el = document.getElementById("duplicates-banner");
      if (!el) return;
      const savedFocus = captureFocusDescriptor(el);
      const focusToken = options.token !== undefined ? options.token : navigationToken;

      if (!pairs.length) {
        el.innerHTML = "";
        if (savedFocus) {
          requestAnimationFrame(() => {
            if (!isCurrentNavigation(focusToken)) return;
            const currentEl = document.getElementById("duplicates-banner");
            restoreFocusDescriptor(currentEl, savedFocus, 'lustrous-text[heading="2"]');
          });
        }
        return;
      }

      let rowsHtml = "";
      pairs.forEach((p, idx) => {
        const diffSec = Math.round(Math.abs((p.a.duration_seconds || 0) - (p.b.duration_seconds || 0)));
        const diffLabel = diffSec > 0 ? " · " + formatDurationShort(diffSec) + " length difference" : "";
        const pairKey = duplicatePairKey(p.a.id, p.b.id);
        rowsHtml +=
          '<div class="dup-pair-row">' +
          '<lustrous-flex direction="column" gap="xs">' +
          '<lustrous-flex align="center" gap="xs" wrap="wrap">' +
          '<lustrous-badge tone="' + escapeHtml(p.tone) + '">' + escapeHtml(p.reason) + '</lustrous-badge>' +
          '<lustrous-text variant="body-small" muted>' +
          escapeHtml(formatDurationShort(p.a.duration_seconds)) + ' vs ' + escapeHtml(formatDurationShort(p.b.duration_seconds)) + escapeHtml(diffLabel) +
          '</lustrous-text>' +
          '</lustrous-flex>' +
          '<lustrous-text variant="body-medium">' +
          escapeHtml(p.a.title || p.a.id) + '  ↔  ' + escapeHtml(p.b.title || p.b.id) +
          '</lustrous-text>' +
          '</lustrous-flex>' +
          '<lustrous-button class="compare-dup-btn" data-pair-idx="' + idx + '" data-pair-key="' + escapeHtml(pairKey) + '" variant="outline" size="s">Compare &amp; Resolve</lustrous-button>' +
          '</div>';
      });

      el.innerHTML =
        '<lustrous-box background="surface-container" border border-radius="l" padding="l">' +
        '<lustrous-flex direction="column" gap="s">' +
        '<lustrous-flex align="center" gap="s">' +
        '<lustrous-icon name="warning" tone="warning" size="m"></lustrous-icon>' +
        '<lustrous-text variant="title-small" heading="3">' +
        pairs.length + ' possible duplicate recording pair' + (pairs.length === 1 ? '' : 's') + ' detected' +
        '</lustrous-text>' +
        '</lustrous-flex>' +
        '<div class="dup-banner-list">' + rowsHtml + '</div>' +
        '</lustrous-flex>' +
        '</lustrous-box>';

      el.querySelectorAll(".compare-dup-btn").forEach((btn) => {
        btn.addEventListener("click", () => {
          const idx = Number(btn.getAttribute("data-pair-idx"));
          const pair = pairs[idx];
          if (pair) openDuplicateCompareModal(pair.a.id, pair.b.id, pair.reason);
        });
      });

      if (savedFocus) {
        requestAnimationFrame(() => {
          if (!isCurrentNavigation(focusToken)) return;
          const currentEl = document.getElementById("duplicates-banner");
          if (!currentEl) return;
          restoreFocusDescriptor(currentEl, savedFocus, 'lustrous-text[heading="2"]');
        });
      }
    }

    async function loadModalAudioPlayer(playerId, statusId, sessionId, label, options = {}) {
      const targets = Array.isArray(options.targets) && options.targets.length > 0
        ? options.targets
        : [{ playerId, statusId, loadBtnId: options.loadBtnId || null }];
      const primaryPlayer = document.getElementById(playerId);
      if (!primaryPlayer) return null;

      const cacheKey = options.cacheKey || playerId;
      if (activeDupAudioInFlight.has(cacheKey)) {
        return activeDupAudioInFlight.get(cacheKey);
      }

      const prefix = label ? label + ": " : "";
      const dedupeKey = "modal-audio:" + cacheKey;
      const controller = typeof AbortController !== "undefined" ? new AbortController() : null;
      if (controller) activeDupAbortControllers.add(controller);

      const promise = (async () => {
        try {
          const loadingMsg = "Loading audio…";
          for (const t of targets) {
            const st = document.getElementById(t.statusId);
            if (st) st.textContent = loadingMsg;
            if (t.loadBtnId) setButtonDisabled(document.getElementById(t.loadBtnId), true);
          }
          announceStatus(prefix + loadingMsg, { dedupeKey });

          const resp = await apiRequest(
            "/api/sessions/" + sessionId + "/audio",
            controller ? { signal: controller.signal } : {}
          );
          if (controller && controller.signal.aborted) return null;

          const blob = await resp.blob();
          if (controller && controller.signal.aborted) return null;

          const url = URL.createObjectURL(blob);
          if (controller && controller.signal.aborted) {
            URL.revokeObjectURL(url);
            return null;
          }

          activeDupBlobUrls.push(url);
          const readyMsg = "Audio ready (" + (blob.size / (1024 * 1024)).toFixed(2) + " MB)";
          let focusPlayer = null;
          for (const t of targets) {
            const p = document.getElementById(t.playerId);
            const btn = t.loadBtnId ? document.getElementById(t.loadBtnId) : null;
            if (btn && document.activeElement === btn && p) {
              focusPlayer = p;
            }
            if (p) {
              p.src = url;
              p.hidden = false;
            }
            if (btn) btn.hidden = true;
            const st = document.getElementById(t.statusId);
            if (st) st.textContent = readyMsg;
          }
          if (focusPlayer) {
            focusElementSafe(focusPlayer, { preventScroll: true });
          }
          announceStatus(prefix + readyMsg, { dedupeKey });
          if (options.autoplay !== false) {
            playAudioSafely(document.getElementById(playerId));
          }
          return url;
        } catch (e) {
          if ((controller && controller.signal.aborted) || (e && e.name === "AbortError")) {
            return null;
          }
          console.error("Failed to load duplicate modal audio", e);
          const errMsg = e && e.status ? "Audio unavailable (HTTP " + e.status + ")" : "Audio load error";
          for (const t of targets) {
            const st = document.getElementById(t.statusId);
            if (st) st.textContent = errMsg;
            if (t.loadBtnId) setButtonDisabled(document.getElementById(t.loadBtnId), false);
          }
          announceStatus(prefix + errMsg, { dedupeKey });
          return null;
        } finally {
          if (controller) activeDupAbortControllers.delete(controller);
          if (activeDupAudioInFlight.get(cacheKey) === promise) {
            activeDupAudioInFlight.delete(cacheKey);
          }
        }
      })();

      activeDupAudioInFlight.set(cacheKey, promise);
      return promise;
    }

    function transcriptPreviewText(detail) {
      const segs = Array.isArray(detail.segments) ? detail.segments : [];
      if (!segs.length) return "(No transcript segments)";
      const first = segs[0].speaker + ": " + segs[0].text;
      if (segs.length === 1) return first;
      const last = segs[segs.length - 1].speaker + ": " + segs[segs.length - 1].text;
      return first + "\n…\n" + last;
    }

    async function openDuplicateCompareModal(idA, idB, reason) {
      const dialog = document.getElementById("dup-compare-dialog");
      const content = document.getElementById("dup-dialog-content");
      if (!dialog || !content) return;

      cleanupDupBlobUrls();
      clearModalLiveRegion();
      dialog.onclose = () => {
        cleanupDupBlobUrls();
        clearModalLiveRegion();
      };
      if (!dialog.open) dialog.showModal();

      content.innerHTML =
        '<div class="dup-dialog-inner">' +
        renderLoadingState("Loading recording details for comparison…") +
        '</div>';

      try {
        const [a, b] = await Promise.all([
          apiFetch("/api/sessions/" + idA),
          apiFetch("/api/sessions/" + idB),
        ]);
        renderDuplicateCompareContent(dialog, a, b, reason);
      } catch (e) {
        content.innerHTML =
          '<div class="dup-dialog-inner">' +
          renderStatusBanner({
            variant: "error",
            icon: "warning",
            message: "Failed to load comparison: " + e.message,
          }) +
          '<div class="dup-actions"><lustrous-button id="dup-close-btn" variant="outline" size="s">Close</lustrous-button></div>' +
          '</div>';
        document.getElementById("dup-close-btn")?.addEventListener("click", () => dialog.close());
      }
    }

    function renderDuplicateCompareContent(dialog, a, b, reason) {
      const durA = a.duration_seconds || 0;
      const durB = b.duration_seconds || 0;
      const diffSec = Math.round(Math.abs(durA - durB));
      const sameHash = Boolean(a.audio_sha256 && b.audio_sha256 && a.audio_sha256 === b.audio_sha256);

      function renderCol(item, otherDur, label, playerId, statusId, loadBtnId) {
        const segCount = Array.isArray(item.segments) ? item.segments.length : 0;
        const isLonger = diffSec > 0 && (item.duration_seconds || 0) > otherDur;
        const ts = item.started_at || item.created_at;
        const timeStr = ts ? new Date(ts).toLocaleString("en-US", { month: "short", day: "numeric", hour: "2-digit", minute: "2-digit", second: "2-digit" }) : "—";
        const idleAudioHint = sameHash ? "Identical audio — loads both players" : "Click Load audio to listen";
        return (
          '<div class="dup-col">' +
          '<lustrous-flex align="center" justify="space-between" gap="xs" wrap="wrap">' +
          '<lustrous-text variant="label-medium" muted>' + escapeHtml(label) + ' · ' + escapeHtml(item.id) + '</lustrous-text>' +
          '<lustrous-flex align="center" gap="xs">' +
          (isLonger ? '<lustrous-badge tone="success">+' + escapeHtml(formatDurationShort(diffSec)) + ' longer</lustrous-badge>' : '') +
          '<lustrous-badge tone="' + statusBadgeTone(item.status) + '">' + escapeHtml((item.status || "unknown").toUpperCase()) + '</lustrous-badge>' +
          '</lustrous-flex>' +
          '</lustrous-flex>' +
          '<lustrous-text variant="title-medium">' + escapeHtml(item.title || "Untitled Conversation") + '</lustrous-text>' +
          '<div class="meta-row">' +
          '<span class="meta-item">Duration: <strong>' + escapeHtml(formatDurationShort(item.duration_seconds)) + '</strong></span>' +
          '<span class="meta-item">Size: <strong>' + escapeHtml(formatBytesMb(item.audio_bytes)) + '</strong></span>' +
          '<span class="meta-item">Segments: <strong>' + segCount + '</strong></span>' +
          '</div>' +
          '<lustrous-text variant="body-small" muted>Started: ' + escapeHtml(timeStr) + ' · Mode: ' + escapeHtml(item.transcription_mode || "verbatim") + '</lustrous-text>' +
          (item.has_audio
            ? '<lustrous-button id="' + loadBtnId + '" class="dup-load-audio-btn" variant="outline" size="s" icon="download">' + escapeHtml(formatLoadAudioLabel(item)) + '</lustrous-button>' +
              '<audio id="' + playerId + '" controls preload="metadata" hidden></audio>' +
              '<lustrous-text id="' + statusId + '" variant="body-small" muted>' + escapeHtml(idleAudioHint) + '</lustrous-text>'
            : '<lustrous-text variant="body-small" muted>No audio file</lustrous-text>') +
          '<pre class="dup-snippet">' + escapeHtml(transcriptPreviewText(item)) + '</pre>' +
          '</div>'
        );
      }

      const content = document.getElementById("dup-dialog-content");
      if (!content) return;
      content.innerHTML =
        '<div class="dup-dialog-inner">' +
        '<lustrous-flex align="center" justify="space-between" gap="s" wrap="wrap">' +
        '<lustrous-flex direction="column" gap="xs">' +
        '<lustrous-text id="dup-dialog-title" variant="title-large" heading="2">Compare Duplicate Recordings</lustrous-text>' +
        '<lustrous-flex align="center" gap="xs" wrap="wrap">' +
        '<lustrous-badge tone="warning">' + escapeHtml(reason) + '</lustrous-badge>' +
        (sameHash
          ? '<lustrous-badge tone="cobalt">Identical audio (SHA-256 match)</lustrous-badge>'
          : '<lustrous-badge tone="neutral">Different audio payloads</lustrous-badge>') +
        '</lustrous-flex>' +
        '</lustrous-flex>' +
        '<lustrous-button id="dup-close-btn" variant="ghost" size="s">Close</lustrous-button>' +
        '</lustrous-flex>' +
        '<div class="dup-grid">' +
        renderCol(a, durB, "Recording A", "dup-audio-a", "dup-audio-status-a", "dup-load-audio-a") +
        renderCol(b, durA, "Recording B", "dup-audio-b", "dup-audio-status-b", "dup-load-audio-b") +
        '</div>' +
        '<div id="dup-dialog-error"></div>' +
        '<div class="dup-actions">' +
        '<lustrous-button id="dup-keep-both-btn" variant="outline" size="s">Keep Both</lustrous-button>' +
        '<lustrous-button id="dup-keep-a-btn" variant="primary" size="s">Keep A (Delete B)</lustrous-button>' +
        '<lustrous-button id="dup-keep-b-btn" variant="primary" size="s">Keep B (Delete A)</lustrous-button>' +
        '</div>' +
        '</div>';

      const sharedTargets = (sameHash && a.has_audio && b.has_audio)
        ? [
            { playerId: "dup-audio-a", statusId: "dup-audio-status-a", loadBtnId: "dup-load-audio-a" },
            { playerId: "dup-audio-b", statusId: "dup-audio-status-b", loadBtnId: "dup-load-audio-b" },
          ]
        : null;

      if (a.has_audio) {
        document.getElementById("dup-load-audio-a")?.addEventListener("click", () => {
          loadModalAudioPlayer("dup-audio-a", "dup-audio-status-a", a.id, "Recording A", {
            loadBtnId: "dup-load-audio-a",
            targets: sharedTargets,
            cacheKey: sharedTargets ? "shared" : "dup-audio-a",
            autoplay: true,
          });
        });
      }
      if (b.has_audio) {
        document.getElementById("dup-load-audio-b")?.addEventListener("click", () => {
          loadModalAudioPlayer("dup-audio-b", "dup-audio-status-b", b.id, "Recording B", {
            loadBtnId: "dup-load-audio-b",
            targets: sharedTargets,
            cacheKey: sharedTargets ? "shared" : "dup-audio-b",
            autoplay: true,
          });
        });
      }
      announceStatus("Comparison details ready.", { dedupeKey: "modal-compare-ready" });

      document.getElementById("dup-close-btn")?.addEventListener("click", () => dialog.close());
      document.getElementById("dup-keep-a-btn")?.addEventListener("click", () =>
        resolveDuplicatePair(dialog, [a.id], [b.id], "Kept Recording A and deleted Recording B.")
      );
      document.getElementById("dup-keep-b-btn")?.addEventListener("click", () =>
        resolveDuplicatePair(dialog, [b.id], [a.id], "Kept Recording B and deleted Recording A.")
      );
      document.getElementById("dup-keep-both-btn")?.addEventListener("click", () =>
        resolveDuplicatePair(dialog, [a.id, b.id], [], "Kept both recordings and dismissed duplicate warning.")
      );
    }

    async function resolveDuplicatePair(dialog, keepIds, deleteIds, successMsg) {
      const errorEl = document.getElementById("dup-dialog-error");
      if (errorEl) errorEl.innerHTML = "";
      try {
        await apiRequest("/api/sessions/resolve-duplicate", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ keep_ids: keepIds, delete_ids: deleteIds }),
        });
        dialog.close();
        showSnack(successMsg);
        await renderSessionList(false, { focusSelector: ".compare-dup-btn", moveFocus: true });
      } catch (e) {
        const bannerHtml = renderStatusBanner({
          variant: "error",
          icon: "warning",
          message: "Failed to resolve duplicate: " + e.message,
        });
        if (errorEl) {
          errorEl.innerHTML = bannerHtml;
        }
      }
    }

    function renderAccessDenied() {
      clearPollTimer();
      cleanupSessionAudio();
      cleanupDupBlobUrls();
      nextNavigationToken();
      const main = document.getElementById("app-view");
      const email = currentUser ? currentUser.email : "";
      main.innerHTML =
        '<div class="auth-shell">' +
        '<lustrous-box background="surface-bright" border border-radius="xl" shadow="1" padding="2xl">' +
        '<lustrous-flex direction="column" align="center" gap="m" style="text-align:center;">' +
        '<lustrous-icon name="warning" tone="error" size="xl"></lustrous-icon>' +
        '<lustrous-text variant="headline-small" heading="2" tabindex="-1">Access Denied</lustrous-text>' +
        '<lustrous-text variant="body-medium" muted>Your account (' + escapeHtml(email) + ') is authenticated, but is not on the authorized users allowlist.</lustrous-text>' +
        '<pre class="code-snippet">make authorize EMAIL=' + escapeHtml(email || "you@gmail.com") + '</pre>' +
        '<lustrous-button id="denied-signout-btn" variant="outline">Sign Out</lustrous-button>' +
        '</lustrous-flex>' +
        '</lustrous-box>' +
        '</div>';
      document.getElementById("denied-signout-btn")?.addEventListener("click", signOut);
      activateView("Access Denied", { moveFocus: true });
    }

    function escapeHtml(str) {
      if (!str) return "";
      return String(str)
        .replace(/&/g, "&amp;")
        .replace(/</g, "&lt;")
        .replace(/>/g, "&gt;")
        .replace(/"/g, "&quot;")
        .replace(/'/g, "&#039;");
    }
  </script>
</body>
</html>
`

// ParseTemplates returns the parsed SPA HTML template.
func ParseTemplates() (*template.Template, error) {
	return template.New("spa").Parse(spaTemplate)
}
