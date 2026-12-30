package web

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func extractInlineScript(t *testing.T) string {
	t.Helper()

	data, err := os.ReadFile("assets/app.js")
	if err != nil {
		t.Fatalf("os.ReadFile(assets/app.js) error = %v", err)
	}
	return strings.TrimSpace(string(data))
}

func runNodeScript(t *testing.T, script string) {
	t.Helper()

	nodePath, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed; skipping SPA JavaScript regression test")
	}

	cmd := exec.Command(nodePath, "-")
	cmd.Stdin = strings.NewReader(script)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node execution failed: %v\noutput:\n%s", err, string(out))
	}
}

func buildHarnessPrefix(inlineScript string) string {
	return `
const assert = require("node:assert/strict");
const vm = require("node:vm");

function makeMockElement(id = "") {
  return {
    id,
    innerHTML: "",
    textContent: "",
    value: "",
    style: {},
    open: false,
    listeners: new Map(),
    attributes: new Map(),
    addEventListener(type, fn) {
      if (!this.listeners.has(type)) this.listeners.set(type, []);
      this.listeners.get(type).push(fn);
    },
    dispatchEvent(type, eventObj = {}) {
      const fns = this.listeners.get(type) || [];
      for (const fn of fns) {
        fn(eventObj);
      }
    },
    setAttribute(k, v) { this.attributes.set(k, v); },
    getAttribute(k) { return this.attributes.get(k) ?? null; },
    querySelector() { return null; },
    querySelectorAll() { return []; },
    focus() {},
  };
}

function createSpaContext(initialSessions = []) {
  let apiSessions = initialSessions;
  let customFetch = null;
  const snackCalls = [];
  const elements = new Map();
  for (const id of [
    "app-view",
    "app-live-region",
    "dup-live-region",
    "dup-compare-dialog",
    "dup-dialog-content",
    "dup-dialog-error",
    "header-actions",
    "theme-switcher",
    "brand-home-btn",
    "sessions-cards",
    "sessions-count",
    "duplicates-banner",
    "session-search",
    "refresh-list-btn",
  ]) {
    elements.set(id, makeMockElement(id));
  }
  const dupDialog = elements.get("dup-compare-dialog");
  dupDialog.showModal = function () {
    this.open = true;
  };
  dupDialog.close = function () {
    this.open = false;
    if (typeof this.onclose === "function") this.onclose();
  };

  let dateParseCalls = 0;
  const RealDate = Date;
  const InstrumentedDate = new Proxy(RealDate, {
    get(target, prop, receiver) {
      if (prop === "parse") {
        return function (...args) {
          dateParseCalls += 1;
          return RealDate.parse(...args);
        };
      }
      const val = Reflect.get(target, prop, receiver);
      return typeof val === "function" ? val.bind(target) : val;
    },
  });

  const sandbox = {
    console,
    Date: InstrumentedDate,
    Math,
    Number,
    Array,
    Object,
    String,
    Boolean,
    Set,
    Map,
    Promise,
    Error,
    JSON,
    URL,
    setTimeout: () => 1,
    clearTimeout: () => {},
    requestAnimationFrame: (cb) => cb(),
    readLustrousThemePreference: () => "system",
    setLustrousTheme: () => {},
    showSnack: (msg, opts) => {
      snackCalls.push({ msg, opts: opts || null, dialogOpen: dupDialog.open });
    },
    fetch: async (...args) => {
      if (typeof customFetch === "function") {
        return customFetch(...args);
      }
      return {
        ok: true,
        status: 200,
        json: async () => apiSessions,
      };
    },
    document: {
      title: "",
      activeElement: null,
      getElementById(id) {
        return elements.get(id) || null;
      },
    },
    window: {
      location: { pathname: "/" },
      history: { pushState() {} },
      addEventListener() {},
    },
    navigator: { clipboard: { writeText: async () => {} } },
  };

  vm.createContext(sandbox);
  vm.runInContext(` + "`" + strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(inlineScript, `\`, `\\`), "`", "\\`"), "${", `\${`) + "`" + ` + ` + "`" + `
    let __findDuplicatePairsCalls = 0;
    let __renderDuplicatesBannerCalls = 0;
    const __origFindDuplicatePairs = findDuplicatePairs;
    const __origRenderDuplicatesBanner = renderDuplicatesBanner;
    findDuplicatePairs = function (...args) {
      __findDuplicatePairsCalls += 1;
      return __origFindDuplicatePairs.apply(this, args);
    };
    renderDuplicatesBanner = function (...args) {
      __renderDuplicatesBannerCalls += 1;
      return __origRenderDuplicatesBanner.apply(this, args);
    };

    globalThis.__spa = {
      setAuth() {
        currentUser = { email: "test@localhost", displayName: "Test User" };
        currentIdToken = "test-token";
      },
      renderSessionList,
      paintSessionList,
      updateSessionCards,
      renderSpeakerRosterPanel,
      saveSpeakerLabel,
      activateView,
      openDuplicateCompareModal,
      closeDuplicateCompareModal,
      renderDuplicateCompareContent,
      getLastDupCompareOpener: () => lastDupCompareOpener,
      updateSessionCards,
      resolveDuplicatePair,
      findDuplicatePairs: __origFindDuplicatePairs,
      getCachedDuplicatePairs: () => cachedDuplicatePairs,
      getCachedDuplicateSessionIds: () => cachedDuplicateSessionIds,
      getCounts: () => ({
        findDuplicatePairs: __findDuplicatePairsCalls,
        renderDuplicatesBanner: __renderDuplicatesBannerCalls,
      }),
      resetCounts() {
        __findDuplicatePairsCalls = 0;
        __renderDuplicatesBannerCalls = 0;
      },
    };
  ` + "`" + `, sandbox);

  sandbox.__spa.setAuth();

  return {
    spa: sandbox.__spa,
    sandbox,
    elements,
    document: sandbox.document,
    setApiSessions(next) { apiSessions = next; },
    setFetchImpl(fn) { customFetch = fn; },
    getSnackCalls() { return snackCalls.slice(); },
    resetSnackCalls() { snackCalls.length = 0; },
    getDateParseCalls() { return dateParseCalls; },
    resetDateParseCalls() { dateParseCalls = 0; },
  };
}
`
}

func TestFindDuplicatePairsEquivalenceAndHoistedDateParse(t *testing.T) {
	inlineScript := extractInlineScript(t)
	harness := buildHarnessPrefix(inlineScript) + `
function referenceFindDuplicatePairs(sessions) {
  const pairs = [];
  for (let i = 0; i < sessions.length; i++) {
    for (let j = i + 1; j < sessions.length; j++) {
      const a = sessions[i];
      const b = sessions[j];
      const da = Array.isArray(a.duplicate_dismissed_ids) ? a.duplicate_dismissed_ids : [];
      const db = Array.isArray(b.duplicate_dismissed_ids) ? b.duplicate_dismissed_ids : [];
      if (da.includes(b.id) || db.includes(a.id)) continue;

      if (a.audio_sha256 && b.audio_sha256 && a.audio_sha256 === b.audio_sha256) {
        pairs.push({ a, b, reason: "Exact duplicate audio", tone: "warning" });
        continue;
      }
      if (a.duplicate_of === b.id || b.duplicate_of === a.id) {
        pairs.push({ a, b, reason: "Alternate upload for same session", tone: "warning" });
        continue;
      }

      const startA = Date.parse(a.started_at || a.created_at || "");
      const startB = Date.parse(b.started_at || b.created_at || "");
      if (!Number.isFinite(startA) || !Number.isFinite(startB)) continue;

      const durAMs = Math.max(0, a.duration_seconds || 0) * 1000;
      const durBMs = Math.max(0, b.duration_seconds || 0) * 1000;
      if (durAMs <= 0 || durBMs <= 0) continue;

      const endA = startA + durAMs;
      const endB = startB + durBMs;
      const overlapMs = Math.min(endA, endB) - Math.max(startA, startB);
      const minDurMs = Math.min(durAMs, durBMs);

      const significantOverlap =
        (overlapMs >= 5000 && overlapMs >= minDurMs * 0.5) ||
        Math.abs(startA - startB) <= 15 * 1000;

      if (significantOverlap) {
        pairs.push({ a, b, reason: "Overlapping recording window", tone: "cobalt" });
      }
    }
  }
  return pairs;
}

const simplify = (pairs) => pairs.map((p) => ({
  a: p.a.id,
  b: p.b.id,
  reason: p.reason,
  tone: p.tone,
}));

const ctx = createSpaContext();

// 1. Empty and single-element lists
ctx.resetDateParseCalls();
assert.equal(ctx.spa.findDuplicatePairs([]).length, 0);
assert.equal(ctx.spa.findDuplicatePairs([{ id: "solo", started_at: "2026-06-01T10:00:00Z", duration_seconds: 60 }]).length, 0);
assert.equal(ctx.getDateParseCalls(), 0, "lists with < 2 sessions should not call Date.parse");

// 2. Comprehensive equivalence dataset covering all match rules and edge cases
const sessions = [
  // Exact audio_sha256 match with invalid/missing timestamps and zero duration
  { id: "hash-a", title: "Hash A", audio_sha256: "deadbeef", started_at: "not-a-date", duration_seconds: 0, duplicate_dismissed_ids: "not-an-array" },
  { id: "hash-b", title: "Hash B", audio_sha256: "deadbeef", started_at: "", duration_seconds: 0, duplicate_dismissed_ids: null },

  // duplicate_of match in forward and reverse directions with missing timestamps
  { id: "alt-a", title: "Alt A", duplicate_of: "alt-b", duration_seconds: 0, duplicate_dismissed_ids: { bad: true } },
  { id: "alt-b", title: "Alt B", duration_seconds: -5 },
  { id: "alt-c", title: "Alt C", duplicate_of: "alt-b", duration_seconds: 0 },

  // Overlapping window (>= 5s and >= 50% of shorter duration), using created_at fallback
  { id: "ov-a", title: "Overlap A", started_at: "2026-06-01T12:00:00Z", duration_seconds: 120 },
  { id: "ov-b", title: "Overlap B", created_at: "2026-06-01T12:01:00Z", duration_seconds: 80 },

  // Start time within 15s even though durations are short / overlap < 50%
  { id: "near-a", title: "Near A", started_at: "2026-06-01T14:00:00Z", duration_seconds: 10 },
  { id: "near-b", title: "Near B", started_at: "2026-06-01T14:00:15Z", duration_seconds: 10 },

  // Dismissed pair (via a.duplicate_dismissed_ids and via b.duplicate_dismissed_ids)
  { id: "dis-a", title: "Dismissed A", audio_sha256: "same-dismissed", duplicate_dismissed_ids: ["dis-b"] },
  { id: "dis-b", title: "Dismissed B", audio_sha256: "same-dismissed" },
  { id: "dis-c", title: "Dismissed C", started_at: "2026-06-01T16:00:00Z", duration_seconds: 60 },
  { id: "dis-d", title: "Dismissed D", started_at: "2026-06-01T16:00:05Z", duration_seconds: 60, duplicate_dismissed_ids: ["dis-c"] },

  // Non-duplicates: >15s apart and insufficient overlap
  { id: "sep-a", title: "Separate A", started_at: "2026-06-01T18:00:00Z", duration_seconds: 60 },
  { id: "sep-b", title: "Separate B", started_at: "2026-06-01T18:00:56Z", duration_seconds: 60 },

  // Zero duration with identical start timestamp should skip overlap check
  { id: "zero-a", title: "Zero A", started_at: "2026-06-01T20:00:00Z", duration_seconds: 0 },
  { id: "zero-b", title: "Zero B", started_at: "2026-06-01T20:00:00Z", duration_seconds: 60 },
];

const expected = simplify(referenceFindDuplicatePairs(sessions));

ctx.resetDateParseCalls();
const actual = Array.from(ctx.spa.findDuplicatePairs(sessions), (p) => ({
  a: p.a.id,
  b: p.b.id,
  reason: p.reason,
  tone: p.tone,
}));
const parseCalls = ctx.getDateParseCalls();

assert.deepEqual(actual, expected, "findDuplicatePairs output must match reference implementation");
assert.equal(parseCalls, sessions.length, "Date.parse must be called once per session in linear pre-pass");
`
	runNodeScript(t, harness)
}

func TestSearchInputSkipsDuplicateScanAndBannerRender(t *testing.T) {
	inlineScript := extractInlineScript(t)
	harness := buildHarnessPrefix(inlineScript) + `
(async () => {
  const sessions = [
    {
      id: "s1",
      title: "Alpha Standup",
      summary: "Morning sync",
      device_id: "pixel-9",
      status: "completed",
      started_at: "2026-06-01T09:00:00Z",
      duration_seconds: 120,
      audio_sha256: "dup-hash-1",
    },
    {
      id: "s2",
      title: "Alpha Standup Copy",
      summary: "Morning sync retry",
      device_id: "pixel-9",
      status: "completed",
      started_at: "2026-06-01T09:00:02Z",
      duration_seconds: 120,
      audio_sha256: "dup-hash-1",
    },
    {
      id: "s3",
      title: "Design Review",
      summary: "Quarterly planning",
      device_id: "pixel-9",
      status: "completed",
      started_at: "2026-06-01T11:00:00Z",
      duration_seconds: 180,
      audio_sha256: "unique-hash-3",
    },
  ];

  const ctx = createSpaContext(sessions);

  const counts = () => JSON.parse(JSON.stringify(ctx.spa.getCounts()));

  // 1. Initial load computes duplicates once and renders banner once
  ctx.spa.resetCounts();
  ctx.resetDateParseCalls();
  await ctx.spa.renderSessionList(false);

  assert.deepEqual(counts(), {
    findDuplicatePairs: 1,
    renderDuplicatesBanner: 1,
  });
  assert.equal(ctx.getDateParseCalls(), sessions.length);
  assert.equal(ctx.spa.getCachedDuplicatePairs().length, 1);
  assert.equal(ctx.spa.getCachedDuplicateSessionIds().has("s1"), true);
  assert.equal(ctx.spa.getCachedDuplicateSessionIds().has("s2"), true);
  assert.equal(ctx.spa.getCachedDuplicateSessionIds().has("s3"), false);
  assert.ok(ctx.elements.get("duplicates-banner").innerHTML.includes("possible duplicate recording pair"));
  assert.ok(ctx.elements.get("sessions-cards").innerHTML.includes("DUPLICATE"));

  // 2. Typing in #session-search must trigger zero duplicate scans, zero banner re-renders, zero Date.parse calls
  ctx.spa.resetCounts();
  ctx.resetDateParseCalls();
  const searchEl = ctx.elements.get("session-search");
  for (const text of ["a", "al", "alp", "alpha"]) {
    searchEl.dispatchEvent("input", { target: { value: text } });
  }
  searchEl.dispatchEvent("lustrous-search", { detail: { value: "Alpha" } });
  searchEl.dispatchEvent("lustrous-clear", {});

  assert.deepEqual(counts(), {
    findDuplicatePairs: 0,
    renderDuplicatesBanner: 0,
  }, "search keystrokes must not invoke findDuplicatePairs or renderDuplicatesBanner");
  assert.equal(ctx.getDateParseCalls(), 0, "search keystrokes must not call Date.parse");

  // Verify filtered search still renders DUPLICATE badge from cachedDuplicateSessionIds
  searchEl.dispatchEvent("input", { target: { value: "Alpha" } });
  assert.equal(ctx.elements.get("sessions-count").textContent, "2 of 3 session(s)");
  assert.ok(ctx.elements.get("sessions-cards").innerHTML.includes("DUPLICATE"));
  assert.equal(ctx.spa.getCounts().findDuplicatePairs, 0);
  assert.equal(ctx.spa.getCounts().renderDuplicatesBanner, 0);
  assert.equal(ctx.getDateParseCalls(), 0);

  // 3. Silent background poll updates cached duplicates and refreshes the banner
  ctx.setApiSessions([
    { ...sessions[0], duplicate_dismissed_ids: ["s2"] },
    sessions[1],
    sessions[2],
  ]);
  ctx.spa.resetCounts();
  ctx.resetDateParseCalls();
  await ctx.spa.renderSessionList(true);

  assert.deepEqual(counts(), {
    findDuplicatePairs: 1,
    renderDuplicatesBanner: 1,
  });
  assert.equal(ctx.getDateParseCalls(), 3);
  assert.equal(ctx.spa.getCachedDuplicatePairs().length, 0);
  assert.equal(ctx.spa.getCachedDuplicateSessionIds().size, 0);
  assert.equal(ctx.elements.get("duplicates-banner").innerHTML, "");
  assert.equal(ctx.elements.get("sessions-cards").innerHTML.includes("DUPLICATE"), false);

  // 4. Empty session list resets cached duplicate state and clears stale banners
  ctx.setApiSessions(sessions);
  await ctx.spa.renderSessionList(false);
  assert.equal(ctx.spa.getCachedDuplicatePairs().length, 1);
  assert.ok(ctx.elements.get("duplicates-banner").innerHTML.length > 0);

  ctx.setApiSessions([]);
  ctx.spa.resetCounts();
  ctx.resetDateParseCalls();
  await ctx.spa.renderSessionList(false);

  assert.equal(ctx.spa.getCachedDuplicatePairs().length, 0);
  assert.equal(ctx.spa.getCachedDuplicateSessionIds().size, 0);
  assert.equal(ctx.elements.get("duplicates-banner").innerHTML, "");
  assert.equal(ctx.getDateParseCalls(), 0);
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, harness)
}

func TestLustrousUpgradeAndHeadingSemantics(t *testing.T) {
	tmpl, err := ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates() error = %v", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, WebConfig{AuthDisabled: true}); err != nil {
		t.Fatalf("tmpl.Execute() error = %v", err)
	}
	html := buf.String()

	for _, forbidden := range []string{
		"@ghchinoy/lustrous-lit@0.3.0",
		"@ghchinoy/lustrous-lit@0.3.1",
		"lustrous-lit-0.3.1.bundle.js",
	} {
		if strings.Contains(html, forbidden) {
			t.Errorf("rendered SPA HTML still references %q", forbidden)
		}
	}
	for _, want := range []string{
		`https://cdn.jsdelivr.net/npm/@ghchinoy/lustrous-lit@0.8.0/fonts/lustrous-fonts.css`,
		`integrity="sha384-u2fpKkvxJ0PEIwzC8X4aOU+1bNwHVcG2qq35K85sjXeSmDCRm6K83MNcYHKNpv5q"`,
		`https://cdn.jsdelivr.net/npm/@ghchinoy/lustrous-lit@0.8.0/dist/lustrous-theme.css`,
		`integrity="sha384-0UQ4sIAh3RTzRuziCY7tG0xHssKHtZ2AjRRx52GD8JlcXtbdQUQX8iBb0MbNaBiP"`,
		`href="/static/app.css"`,
		`<link rel="modulepreload" href="/static/app.js" />`,
		`<link rel="modulepreload" href="/static/lustrous-lit-0.8.0.bundle.js" />`,
		`src="/static/app.js"`,
		`window.__OMI_CONFIG__`,
		`<h1 class="brand-heading">`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered SPA HTML missing %q", want)
		}
	}

	inlineScript := extractInlineScript(t)
	if !strings.Contains(inlineScript, `"/static/lustrous-lit-0.8.0.bundle.js"`) {
		t.Errorf("assets/app.js missing vendored lustrous 0.8.0 bundle reference")
	}
	if strings.Contains(inlineScript, "lustrous-lit-0.3.1.bundle.js") {
		t.Errorf("assets/app.js still references lustrous-lit-0.3.1.bundle.js")
	}
	if strings.Contains(inlineScript, `id="dup-close-btn" variant="ghost"`) {
		t.Errorf("assets/app.js #dup-close-btn must not use unsupported variant=\"ghost\"")
	}

	// Ensure #brand-home-btn does not nest heading="1" inside the button (which hides the h1 from assistive tech).
	brandBtnIdx := strings.Index(html, `id="brand-home-btn"`)
	if brandBtnIdx == -1 {
		t.Fatalf("rendered SPA HTML missing #brand-home-btn")
	}
	brandBtnEnd := strings.Index(html[brandBtnIdx:], `</button>`)
	if brandBtnEnd == -1 {
		t.Fatalf("rendered SPA HTML missing closing </button> for #brand-home-btn")
	}
	brandBtnMarkup := html[brandBtnIdx : brandBtnIdx+brandBtnEnd]
	if strings.Contains(brandBtnMarkup, `heading="1"`) {
		t.Errorf("#brand-home-btn must not nest heading=\"1\" inside <button>: %s", brandBtnMarkup)
	}

	// Verify activateView focuses lustrous-text[heading="2"] when present, falling back to #app-view.
	harness := buildHarnessPrefix(inlineScript) + `
const ctx = createSpaContext();
const main = ctx.elements.get("app-view");
let focused = [];
const mockH2 = {
  focus() {
    focused.push("h2");
    ctx.document.activeElement = mockH2;
  },
};
main.focus = function () {
  focused.push("main");
  ctx.document.activeElement = main;
};
main.querySelector = function (sel) {
  return sel === 'lustrous-text[heading="2"]' ? mockH2 : null;
};

ctx.spa.activateView("Recorded Conversations", { moveFocus: true, announce: false });
assert.deepEqual(focused, ["h2"], "activateView must focus lustrous-text[heading=\"2\"] when present");
assert.equal(ctx.document.activeElement, mockH2);
assert.equal(ctx.document.title, "Recorded Conversations - Omi-Pixel Review");

// When no h2 is present, activateView falls back to #app-view.
focused = [];
main.querySelector = () => null;
ctx.spa.activateView("Loading", { moveFocus: true, announce: false });
assert.deepEqual(focused, ["main"], "activateView must fall back to #app-view when no heading=\"2\" exists");
assert.equal(ctx.document.activeElement, main);
`
	runNodeScript(t, harness)
}

func buildDomHarnessPrefix(inlineScript string) string {
	return `
const assert = require("node:assert/strict");
const vm = require("node:vm");

function parseAttributes(attrStr) {
  const attrs = new Map();
  const re = /([a-zA-Z0-9_:-]+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+)))?/g;
  let m;
  while ((m = re.exec(attrStr)) !== null) {
    const name = m[1];
    const val = m[2] !== undefined ? m[2] : (m[3] !== undefined ? m[3] : (m[4] !== undefined ? m[4] : ""));
    attrs.set(name, val);
  }
  return attrs;
}

function createDomSpaContext(options = {}) {
  let apiSessions = options.sessions || [];
  let apiDetails = options.details || {};
  let fetchError = null;
  let deferredRaf = Boolean(options.deferredRaf);
  const rafQueue = [];

  const body = { tagName: "BODY", id: "", contains: () => false };
  const doc = {
    title: "",
    body,
    activeElement: body,
    getElementById(id) {
      return findById(rootNodes, id);
    },
    querySelector(sel) {
      for (const n of rootNodes) {
        if (matchesSelector(n, sel)) return n;
        const found = n.querySelector(sel);
        if (found) return found;
      }
      return null;
    },
  };

  function findById(nodes, id) {
    for (const n of nodes) {
      if (n.id === id) return n;
      const found = findById(n.children, id);
      if (found) return found;
    }
    return null;
  }

  function matchesSelector(node, selector) {
    const sel = selector.trim();
    if (!sel) return false;
    // Support combinations like tag.class[attr="val"], #id, .class, tag[attr="val"]
    let rest = sel;
    if (rest.startsWith("#")) {
      const m = /^#([a-zA-Z0-9_-]+)/.exec(rest);
      if (!m || node.id !== m[1]) return false;
      rest = rest.slice(m[0].length);
    } else if (/^[a-zA-Z][a-zA-Z0-9-]*/.test(rest)) {
      const m = /^([a-zA-Z][a-zA-Z0-9-]*)/.exec(rest);
      if (node.tagName.toLowerCase() !== m[1].toLowerCase()) return false;
      rest = rest.slice(m[0].length);
    }
    while (rest.length > 0) {
      if (rest.startsWith(".")) {
        const m = /^\.([a-zA-Z0-9_-]+)/.exec(rest);
        if (!m || !node.classList.contains(m[1])) return false;
        rest = rest.slice(m[0].length);
      } else if (rest.startsWith("[")) {
        const m = /^\[([a-zA-Z0-9_:-]+)(?:="((?:\\.|[^"\\])*)")?\]/.exec(rest);
        if (!m) return false;
        const attrName = m[1];
        const expected = m[2] !== undefined ? m[2].replace(/\\"/g, '"').replace(/\\\\/g, '\\') : null;
        if (!node.attributes.has(attrName)) return false;
        if (expected !== null && node.attributes.get(attrName) !== expected) return false;
        rest = rest.slice(m[0].length);
      } else {
        return false;
      }
    }
    return true;
  }

  function makeNode(tagName, attrsMap = new Map(), parent = null) {
    let _innerHTML = "";
    const classes = new Set((attrsMap.get("class") || "").split(/\s+/).filter(Boolean));
    const node = {
      tagName: tagName.toUpperCase(),
      id: attrsMap.get("id") || "",
      attributes: new Map(attrsMap),
      classList: {
        contains(c) { return classes.has(c); },
        add(c) { classes.add(c); },
      },
      parentElement: parent,
      children: [],
      listeners: new Map(),
      style: {},
      textContent: "",
      value: attrsMap.get("value") || "",
      open: attrsMap.has("open"),
      get disabled() {
        return node.attributes.has("disabled");
      },
      set disabled(val) {
        if (val) {
          node.attributes.set("disabled", "");
          if (doc.activeElement && (doc.activeElement === node || node.contains(doc.activeElement))) {
            doc.activeElement = doc.body;
          }
        } else {
          node.attributes.delete("disabled");
        }
      },
      get hidden() {
        return node.attributes.has("hidden");
      },
      set hidden(val) {
        if (val) {
          node.attributes.set("hidden", "");
          if (doc.activeElement && (doc.activeElement === node || node.contains(doc.activeElement))) {
            doc.activeElement = doc.body;
          }
        } else {
          node.attributes.delete("hidden");
        }
      },
      selectionStart: 0,
      selectionEnd: 0,
      innerHTMLWrites: 0,
      lastFocusOptions: null,
      focusCalls: 0,
      get innerHTML() {
        return _innerHTML;
      },
      set innerHTML(html) {
        node.innerHTMLWrites += 1;
        if (doc.activeElement && node.contains(doc.activeElement) && doc.activeElement !== node) {
          doc.activeElement = doc.body;
        }
        _innerHTML = String(html || "");
        node.children = parseHtmlChildren(_innerHTML, node);
      },
      contains(other) {
        let cur = other;
        while (cur) {
          if (cur === node) return true;
          cur = cur.parentElement;
        }
        return false;
      },
      getRootNode() {
        return doc;
      },
      addEventListener(type, fn) {
        if (!node.listeners.has(type)) node.listeners.set(type, []);
        node.listeners.get(type).push(fn);
      },
      dispatchEvent(type, eventObj = {}) {
        const fns = node.listeners.get(type) || [];
        for (const fn of fns) {
          fn(eventObj);
        }
      },
      setAttribute(k, v) {
        node.attributes.set(k, String(v));
        if (k === "id") node.id = String(v);
        if ((k === "disabled" || k === "hidden") && doc.activeElement && (doc.activeElement === node || node.contains(doc.activeElement))) {
          doc.activeElement = doc.body;
        }
      },
      removeAttribute(k) {
        node.attributes.delete(k);
      },
      getAttribute(k) {
        return node.attributes.has(k) ? node.attributes.get(k) : null;
      },
      playCalls: 0,
      paused: true,
      currentTime: 0,
      play() {
        node.playCalls += 1;
        node.paused = false;
        return Promise.resolve();
      },
      querySelector(sel) {
        const all = node.querySelectorAll(sel);
        return all.length > 0 ? all[0] : null;
      },
      querySelectorAll(sel) {
        const results = [];
        function walk(n) {
          for (const child of n.children) {
            if (matchesSelector(child, sel)) results.push(child);
            walk(child);
          }
        }
        walk(node);
        return results;
      },
      focus(opts) {
        if (node.disabled) return;
        let cur = node;
        while (cur) {
          if (cur.hidden) return;
          cur = cur.parentElement;
        }
        node.focusCalls += 1;
        node.lastFocusOptions = opts || null;
        doc.activeElement = node;
      },
      setSelectionRange(start, end) {
        node.selectionStart = start;
        node.selectionEnd = end;
      },
      scrollIntoView() {},
      select() {},
    };
    return node;
  }

  const VOID_TAGS = new Set(["input", "br", "hr", "img", "meta", "link", "source"]);

  function parseHtmlChildren(html, parent) {
    const stack = [parent];
    parent.children = [];
    const tagRe = /<(\/?)([a-zA-Z][a-zA-Z0-9-]*)([^>]*?)(\/?)>/g;
    let m;
    while ((m = tagRe.exec(html)) !== null) {
      const isClose = m[1] === "/";
      const tag = m[2].toLowerCase();
      const attrStr = m[3] || "";
      const isSelfClose = m[4] === "/" || VOID_TAGS.has(tag);
      if (isClose) {
        for (let i = stack.length - 1; i > 0; i--) {
          if (stack[i].tagName.toLowerCase() === tag) {
            stack.length = i;
            break;
          }
        }
      } else {
        const curParent = stack[stack.length - 1];
        const el = makeNode(tag, parseAttributes(attrStr), curParent);
        curParent.children.push(el);
        if (!isSelfClose) {
          stack.push(el);
        }
      }
    }
    return parent.children;
  }

  const dupDialogNode = makeNode("dialog", new Map([["id", "dup-compare-dialog"], ["aria-labelledby", "dup-dialog-title"]]));
  const dupContentNode = makeNode("div", new Map([["id", "dup-dialog-content"]]), dupDialogNode);
  dupDialogNode.children.push(dupContentNode);
  dupDialogNode.showModal = function () {
    this.open = true;
  };
  dupDialogNode.close = function () {
    this.open = false;
    if (typeof this.onclose === "function") this.onclose();
  };

  const shareDialogNode = makeNode("dialog", new Map([["id", "share-session-dialog"], ["aria-labelledby", "share-dialog-title"]]));
  const shareContentNode = makeNode("div", new Map([["id", "share-dialog-content"]]), shareDialogNode);
  const shareLiveRegionNode = makeNode("div", new Map([["id", "share-live-region"]]), shareDialogNode);
  shareDialogNode.children.push(shareContentNode, shareLiveRegionNode);
  shareDialogNode.showModal = function () {
    this.open = true;
  };
  shareDialogNode.close = function () {
    this.open = false;
    if (typeof this.onclose === "function") this.onclose();
  };

  const mcpDialogNode = makeNode("dialog", new Map([["id", "mcp-tokens-dialog"], ["aria-labelledby", "mcp-dialog-title"]]));
  const mcpContentNode = makeNode("div", new Map([["id", "mcp-dialog-content"]]), mcpDialogNode);
  const mcpLiveRegionNode = makeNode("div", new Map([["id", "mcp-live-region"]]), mcpDialogNode);
  mcpDialogNode.children.push(mcpContentNode, mcpLiveRegionNode);
  mcpDialogNode.showModal = function () {
    this.open = true;
  };
  mcpDialogNode.close = function () {
    this.open = false;
    if (typeof this.onclose === "function") this.onclose();
  };

  const downloadedAnchors = [];
  body.children = [];
  body.appendChild = function (el) {
    el.parentElement = body;
    body.children.push(el);
    return el;
  };
  body.removeChild = function (el) {
    const idx = body.children.indexOf(el);
    if (idx >= 0) body.children.splice(idx, 1);
    el.parentElement = null;
    return el;
  };
  doc.createElement = function (tag) {
    const el = makeNode(tag);
    el.href = "";
    el.download = "";
    el.clicked = false;
    el.click = function () {
      el.clicked = true;
      downloadedAnchors.push({ href: el.href, download: el.download });
    };
    el.remove = function () {
      if (el.parentElement && typeof el.parentElement.removeChild === "function") {
        el.parentElement.removeChild(el);
      }
    };
    return el;
  };

  const rootNodes = [
    makeNode("a", new Map([["href", "#app-view"], ["class", "skip-link"]])),
    makeNode("main", new Map([["id", "app-view"], ["tabindex", "-1"]])),
    makeNode("div", new Map([["id", "app-live-region"]])),
    makeNode("div", new Map([["id", "dup-live-region"]])),
    dupDialogNode,
    shareDialogNode,
    mcpDialogNode,
    makeNode("div", new Map([["id", "header-actions"]])),
    makeNode("div", new Map([["id", "theme-switcher"]])),
    makeNode("button", new Map([["id", "brand-home-btn"]])),
  ];

  let blobCounter = 0;
  const createdBlobs = [];
  const createdBlobUrls = [];
  const revokedBlobUrls = [];
  const snackCalls = [];
  const clipboardWrites = [];
  let clipboardError = null;
  let customFetch = null;
  const windowListeners = new Map();

  class MockBlob {
    constructor(parts, opts = {}) {
      this.parts = Array.isArray(parts) ? parts.slice() : [parts];
      this.type = opts.type || "";
      this.textContent = this.parts.map((p) => String(p ?? "")).join("");
      this.size = this.textContent.length;
      createdBlobs.push(this);
    }
  }

  const sandbox = {
    console,
    Date,
    Math,
    Number,
    Array,
    Object,
    String,
    Boolean,
    Set,
    Map,
    Promise,
    Error,
    JSON,
    Blob: MockBlob,
    AbortController,
    URL: {
      createObjectURL: () => {
        blobCounter += 1;
        const u = "blob:mock-" + blobCounter;
        createdBlobUrls.push(u);
        return u;
      },
      revokeObjectURL: (u) => {
        revokedBlobUrls.push(u);
      },
    },
    setTimeout: () => 1,
    clearTimeout: () => {},
    requestAnimationFrame: (cb) => {
      if (deferredRaf) {
        rafQueue.push(cb);
      } else {
        cb();
      }
    },
    readLustrousThemePreference: () => "system",
    setLustrousTheme: () => {},
    showSnack: (msg, opts) => {
      snackCalls.push({ message: msg, opts: opts || null });
    },
    fetch: async (url, options) => {
      if (typeof customFetch === "function") {
        return customFetch(url, options);
      }
      if (fetchError) {
        return { ok: false, status: fetchError, json: async () => ({}) };
      }
      if (url === "/api/sessions") {
        return { ok: true, status: 200, json: async () => apiSessions };
      }
      if (url === "/api/sessions/resolve-duplicate") {
        return { ok: true, status: 200, json: async () => ({ ok: true }) };
      }
      if (url.endsWith("/reprocess?async=true")) {
        return { ok: true, status: 200, json: async () => ({ ok: true }) };
      }
      if (url.endsWith("/audio")) {
        return { ok: false, status: 404 };
      }
      if (url.startsWith("/api/sessions/")) {
        const id = url.slice("/api/sessions/".length);
        return { ok: true, status: 200, json: async () => apiDetails[id] || { Session: { id, title: "Session " + id, status: "completed" }, segments: [] } };
      }
      return { ok: true, status: 200, json: async () => ({}) };
    },
    document: doc,
    window: {
      location: { pathname: "/" },
      history: {
        pushState(_state, _title, path) {
          sandbox.window.location.pathname = path;
        },
      },
      addEventListener(type, fn) {
        if (!windowListeners.has(type)) windowListeners.set(type, []);
        windowListeners.get(type).push(fn);
      },
      dispatchEvent(type, ev = {}) {
        for (const fn of windowListeners.get(type) || []) {
          fn(ev);
        }
      },
    },
    navigator: {
      clipboard: {
        writeText: async (text) => {
          if (clipboardError) throw clipboardError;
          clipboardWrites.push(text);
        },
      },
    },
  };

  vm.createContext(sandbox);
  vm.runInContext(` + "`" + strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(inlineScript, `\`, `\\`), "`", "\\`"), "${", `\${`) + "`" + ` + ` + "`" + `
    let __renderDuplicatesBannerCalls = 0;
    let __updateSessionCardsCalls = 0;
    let __buildSessionListSnapshotCalls = 0;
    const __origRenderDuplicatesBanner = renderDuplicatesBanner;
    const __origUpdateSessionCards = updateSessionCards;
    const __origBuildSessionListSnapshot = buildSessionListSnapshot;
    renderDuplicatesBanner = function (...args) {
      __renderDuplicatesBannerCalls += 1;
      return __origRenderDuplicatesBanner.apply(this, args);
    };
    updateSessionCards = function (...args) {
      __updateSessionCardsCalls += 1;
      return __origUpdateSessionCards.apply(this, args);
    };
    buildSessionListSnapshot = function (...args) {
      __buildSessionListSnapshotCalls += 1;
      return __origBuildSessionListSnapshot.apply(this, args);
    };

    globalThis.__spa = {
      setAuth(customUser) {
        currentUser = customUser || { email: "test@localhost", displayName: "Test User" };
        currentIdToken = "test-token";
      },
      setCaller(caller) {
        currentCaller = caller ? normalizeCaller(caller) : null;
      },
      fetchCurrentCaller,
      canModifySession,
      isSharedWithViewer,
      formatSessionMarkdown,
      buildMarkdownFilename,
      copyMarkdownToClipboard,
      downloadSessionMarkdown,
      openShareSessionModal,
      resummarizeSession,
      saveSpeakerLabel,
      getCachedSessions: () => cachedSessions.slice(),
      renderSessionList,
      renderSessionDetail,
      applyUpdatedSpeakerDetail,
      resolveDuplicatePair,
      reprocessSession,
      navigate,
      routeView,
      renderHeaderUser,
      renderAuthGate,
      renderAccessDenied,
      signOut,
      loadAudioPlayer,
      seekAudio,
      openDuplicateCompareModal,
      closeDuplicateCompareModal,
      renderDuplicateCompareContent,
      getLastDupCompareOpener: () => lastDupCompareOpener,
      updateSessionCards,
      captureFocusDescriptor,
      restoreFocusDescriptor,
      getActiveSessionAudio: () => activeSessionAudio,
      getActiveDupBlobUrls: () => activeDupBlobUrls.slice(),
      getCounts: () => ({
        renderDuplicatesBanner: __renderDuplicatesBannerCalls,
        updateSessionCards: __updateSessionCardsCalls,
        buildSessionListSnapshot: __buildSessionListSnapshotCalls,
      }),
      resetCounts() {
        __renderDuplicatesBannerCalls = 0;
        __updateSessionCardsCalls = 0;
        __buildSessionListSnapshotCalls = 0;
      },
    };
  ` + "`" + `, sandbox);

  sandbox.__spa.setAuth();

  return {
    spa: sandbox.__spa,
    document: doc,
    window: sandbox.window,
    setApiSessions(next) { apiSessions = next; },
    setApiDetail(id, detail) { apiDetails[id] = detail; },
    setFetchError(status) { fetchError = status; },
    setFetchImpl(fn) { customFetch = fn; },
    setClipboardError(err) { clipboardError = err; },
    getClipboardWrites() { return clipboardWrites.slice(); },
    getSnackCalls() { return snackCalls.slice(); },
    resetSnackCalls() { snackCalls.length = 0; },
    getCreatedBlobs() { return createdBlobs.slice(); },
    getDownloadedAnchors() { return downloadedAnchors.slice(); },
    getCreatedBlobUrls() { return createdBlobUrls.slice(); },
    getRevokedBlobUrls() { return revokedBlobUrls.slice(); },
    setDeferredRaf(val) { deferredRaf = val; },
    flushRaf() {
      while (rafQueue.length > 0) {
        const fn = rafQueue.shift();
        fn();
      }
    },
  };
}
`
}

func TestSessionListPollingSnapshotAndFocusPreservation(t *testing.T) {
	inlineScript := extractInlineScript(t)
	harness := buildDomHarnessPrefix(inlineScript) + `
(async () => {
  const initialSessions = [
    {
      id: "s1",
      title: "Morning Standup",
      status: "completed",
      started_at: "2026-06-01T09:00:00Z",
      duration_seconds: 120,
      audio_sha256: "dup-1",
    },
    {
      id: "s2",
      title: "Morning Standup Copy",
      status: "processing",
      started_at: "2026-06-01T09:00:05Z",
      duration_seconds: 120,
      audio_sha256: "dup-1",
    },
    {
      id: "s3",
      title: "Afternoon Sync",
      status: "completed",
      started_at: "2026-06-01T14:00:00Z",
      duration_seconds: 90,
      audio_sha256: "dup-2",
    },
    {
      id: "s4",
      title: "Afternoon Sync Copy",
      status: "completed",
      started_at: "2026-06-01T14:00:02Z",
      duration_seconds: 90,
      audio_sha256: "dup-2",
    },
  ];

  const ctx = createDomSpaContext({ sessions: initialSessions });
  await ctx.spa.renderSessionList(false);

  // 1. Unchanged silent poll skips DOM replacement and preserves exact activeElement node
  const cardsEl = ctx.document.getElementById("sessions-cards");
  const bannerEl = ctx.document.getElementById("duplicates-banner");
  const card1 = cardsEl.querySelector('.session-card[data-session-id="s1"]');
  assert.ok(card1, "expected session card s1");
  card1.focus();

  const cardsWritesBefore = cardsEl.innerHTMLWrites;
  const bannerWritesBefore = bannerEl.innerHTMLWrites;
  ctx.spa.resetCounts();

  await ctx.spa.renderSessionList(true);

  assert.equal(cardsEl.innerHTMLWrites, cardsWritesBefore, "unchanged silent poll must not overwrite #sessions-cards");
  assert.equal(bannerEl.innerHTMLWrites, bannerWritesBefore, "unchanged silent poll must not overwrite #duplicates-banner");
  assert.equal(ctx.spa.getCounts().renderDuplicatesBanner, 0);
  assert.equal(ctx.spa.getCounts().updateSessionCards, 0);
  assert.equal(ctx.document.activeElement, card1, "activeElement must remain on the exact same node");

  // 1b. Typing in #session-search does not recompute buildSessionListSnapshot, and subsequent unchanged poll still skips DOM replacement
  const searchInput = ctx.document.getElementById("session-search");
  assert.ok(searchInput, "expected #session-search");
  ctx.spa.resetCounts();
  searchInput.dispatchEvent("input", { target: { value: "Morning" } });
  searchInput.dispatchEvent("input", { target: { value: "" } });
  assert.equal(ctx.spa.getCounts().buildSessionListSnapshot, 0, "search keystrokes must not recompute buildSessionListSnapshot");
  const cardsWritesAfterSearch = cardsEl.innerHTMLWrites;
  ctx.spa.resetCounts();
  await ctx.spa.renderSessionList(true);
  assert.equal(cardsEl.innerHTMLWrites, cardsWritesAfterSearch, "unchanged silent poll after search must still skip #sessions-cards rewrite");
  assert.equal(ctx.spa.getCounts().updateSessionCards, 0);
  const cardsWritesBeforeChangedPoll = cardsEl.innerHTMLWrites;

  // 2. Changed silent poll restores focus to matching .session-card with preventScroll
  const updatedSessions = initialSessions.map((s) =>
    s.id === "s2" ? { ...s, status: "completed" } : s
  );
  ctx.setApiSessions(updatedSessions);
  await ctx.spa.renderSessionList(true);

  assert.equal(cardsEl.innerHTMLWrites, cardsWritesBeforeChangedPoll + 1, "changed silent poll should update #sessions-cards");
  assert.notEqual(ctx.document.activeElement, ctx.document.body, "focus must not drop to body");
  assert.equal(ctx.document.activeElement.getAttribute("data-session-id"), "s1");
  assert.equal(ctx.document.activeElement.lastFocusOptions?.preventScroll, true);

  // 3. Removed .session-card falls back to adjacent card, then #refresh-list-btn when empty
  const card2 = cardsEl.querySelector('.session-card[data-session-id="s2"]');
  card2.focus();
  ctx.setApiSessions(updatedSessions.filter((s) => s.id !== "s2"));
  await ctx.spa.renderSessionList(true);
  assert.equal(ctx.document.activeElement.getAttribute("data-session-id"), "s3", "removed card should fall back to adjacent card");

  ctx.setApiSessions([]);
  await ctx.spa.renderSessionList(true);
  assert.equal(ctx.document.activeElement.id, "refresh-list-btn", "empty list should fall back to #refresh-list-btn");

  // 4. Changed silent poll restores focus to matching .compare-dup-btn by data-pair-key
  ctx.setApiSessions(initialSessions);
  await ctx.spa.renderSessionList(false);
  const dupBtn1 = ctx.document.getElementById("duplicates-banner").querySelector('.compare-dup-btn[data-pair-key="s1::s2"]');
  assert.ok(dupBtn1, "expected compare-dup-btn with stable data-pair-key");
  dupBtn1.focus();

  ctx.setApiSessions(initialSessions.map((s) => (s.id === "s1" ? { ...s, title: "Morning Standup Updated" } : s)));
  await ctx.spa.renderSessionList(true);
  assert.equal(ctx.document.activeElement.getAttribute("data-pair-key"), "s1::s2");
  assert.equal(ctx.document.activeElement.lastFocusOptions?.preventScroll, true);

  // 5. Removed .compare-dup-btn falls back to next duplicate button, then list heading="2"
  ctx.setApiSessions(initialSessions.map((s) => (s.id === "s1" ? { ...s, duplicate_dismissed_ids: ["s2"] } : s)));
  await ctx.spa.renderSessionList(true);
  assert.equal(ctx.document.activeElement.getAttribute("data-pair-key"), "s3::s4", "removed duplicate button should fall back to next duplicate button");

  ctx.setApiSessions(initialSessions.map((s) => {
    if (s.id === "s1") return { ...s, duplicate_dismissed_ids: ["s2"] };
    if (s.id === "s3") return { ...s, duplicate_dismissed_ids: ["s4"] };
    return s;
  }));
  await ctx.spa.renderSessionList(true);
  assert.equal(ctx.document.activeElement.tagName, "LUSTROUS-TEXT");
  assert.equal(ctx.document.activeElement.getAttribute("heading"), "2", "when no duplicate buttons remain, focus should fall back to list heading=\"2\"");
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, harness)
}

func TestUserTriggeredRefreshAndActionFocus(t *testing.T) {
	inlineScript := extractInlineScript(t)
	harness := buildDomHarnessPrefix(inlineScript) + `
(async () => {
  const twoPairs = [
    { id: "s1", title: "Pair 1A", status: "completed", started_at: "2026-06-01T09:00:00Z", duration_seconds: 60, audio_sha256: "h1" },
    { id: "s2", title: "Pair 1B", status: "completed", started_at: "2026-06-01T09:00:01Z", duration_seconds: 60, audio_sha256: "h1" },
    { id: "s3", title: "Pair 2A", status: "completed", started_at: "2026-06-01T10:00:00Z", duration_seconds: 60, audio_sha256: "h2" },
    { id: "s4", title: "Pair 2B", status: "completed", started_at: "2026-06-01T10:00:01Z", duration_seconds: 60, audio_sha256: "h2" },
  ];

  const ctx = createDomSpaContext({ sessions: twoPairs });
  await ctx.spa.renderSessionList(false);

  // 1. Clicking #refresh-list-btn keeps focus on #refresh-list-btn on success
  const refreshBtn = ctx.document.getElementById("refresh-list-btn");
  assert.ok(refreshBtn);
  refreshBtn.focus();
  refreshBtn.dispatchEvent("click");
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.equal(ctx.document.activeElement.id, "refresh-list-btn", "clicking Refresh must restore focus to #refresh-list-btn");

  // 2. Clicking #refresh-list-btn moves focus to #app-view on error (not document.body)
  ctx.setFetchError(500);
  ctx.document.getElementById("refresh-list-btn").dispatchEvent("click");
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.equal(ctx.document.activeElement.id, "app-view", "refresh error must move focus to error view instead of body");
  ctx.setFetchError(null);

  // 3. resolveDuplicatePair closes dialog and moves focus to next .compare-dup-btn when duplicates remain
  await ctx.spa.renderSessionList(false);
  const onePairRemaining = twoPairs.slice(2);
  ctx.setApiSessions(onePairRemaining);
  let dialogClosed = false;
  const mockDialog = { close() { dialogClosed = true; } };
  await ctx.spa.resolveDuplicatePair(mockDialog, ["s1"], ["s2"], "Kept A");
  assert.equal(dialogClosed, true, "resolveDuplicatePair must close dialog");
  assert.equal(ctx.document.activeElement.getAttribute("data-pair-key"), "s3::s4", "resolveDuplicatePair must focus next .compare-dup-btn");

  // 4. resolveDuplicatePair moves focus to list heading="2" when no duplicates remain
  ctx.setApiSessions([twoPairs[2]]);
  dialogClosed = false;
  await ctx.spa.resolveDuplicatePair(mockDialog, ["s3"], ["s4"], "Kept A");
  assert.equal(dialogClosed, true);
  assert.equal(ctx.document.activeElement.tagName, "LUSTROUS-TEXT");
  assert.equal(ctx.document.activeElement.getAttribute("heading"), "2", "resolveDuplicatePair must fall back to list heading=\"2\"");

  // 5. reprocessSession moves focus to detail heading="2"
  ctx.setApiDetail("s1", {
    Session: { id: "s1", title: "Retry Session", status: "processing", has_audio: true },
    segments: [],
  });
  await ctx.spa.reprocessSession("s1");
  assert.equal(ctx.document.activeElement.tagName, "LUSTROUS-TEXT");
  assert.equal(ctx.document.activeElement.getAttribute("heading"), "2", "reprocessSession must focus detail heading=\"2\"");
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, harness)
}

func TestSessionDetailPollingFocusAndNavigationRaceGuard(t *testing.T) {
	inlineScript := extractInlineScript(t)
	harness := buildDomHarnessPrefix(inlineScript) + `
(async () => {
  const baseDetail = {
    Session: {
      id: "d1",
      title: "Processing Interview",
      status: "processing",
      has_audio: false,
      speaker_labels: { "0": "Host" },
    },
    segments: [
      { speaker_id: 0, speaker: "Host", start: 1.5, end: 4.0, text: "Welcome everyone." },
      { speaker_id: 1, speaker: "Speaker 2", start: 5.0, end: 8.2, text: "Thanks for having me." },
    ],
  };

  const ctx = createDomSpaContext({
    sessions: [{ id: "d1", title: "Processing Interview", status: "processing", started_at: "2026-06-01T09:00:00Z", duration_seconds: 60 }],
    details: { d1: baseDetail },
  });

  await ctx.spa.renderSessionDetail("d1", false, { moveFocus: true });

  // 1. Unchanged 5-second silent poll skips re-render and keeps exact activeElement node
  const main = ctx.document.getElementById("app-view");
  const turnPlayBtn0 = main.querySelector('.turn-play-btn[data-turn-key="1.5:0"]');
  assert.ok(turnPlayBtn0, "expected turn-play-btn with data-turn-key=\"1.5:0\"");
  turnPlayBtn0.focus();
  const mainWritesBefore = main.innerHTMLWrites;

  await ctx.spa.renderSessionDetail("d1", true);
  assert.equal(main.innerHTMLWrites, mainWritesBefore, "unchanged detail poll must not overwrite #app-view");
  assert.equal(ctx.document.activeElement, turnPlayBtn0);

  // 2. Changed poll restores focus to .turn-play-btn
  const detailV2 = {
    Session: baseDetail.Session,
    segments: [
      ...baseDetail.segments,
      { speaker_id: 0, speaker: "Host", start: 9.0, end: 11.0, text: "Let us dive in." },
    ],
  };
  ctx.setApiDetail("d1", detailV2);
  await ctx.spa.renderSessionDetail("d1", true);
  assert.equal(ctx.document.activeElement.classList.contains("turn-play-btn"), true);
  assert.equal(ctx.document.activeElement.getAttribute("data-turn-key"), "1.5:0");
  assert.equal(ctx.document.activeElement.lastFocusOptions?.preventScroll, true);

  // 3. Changed poll restores focus to .turn-speaker-btn
  const turnBtn0 = main.querySelector('.turn-speaker-btn[data-turn-key="1.5:0"]');
  assert.ok(turnBtn0, "expected turn-speaker-btn with data-turn-key=\"1.5:0\"");
  turnBtn0.focus();
  const detailV3 = {
    Session: baseDetail.Session,
    segments: [
      ...detailV2.segments,
      { speaker_id: 1, speaker: "Speaker 2", start: 12.0, end: 14.0, text: "Sounds good." },
    ],
  };
  ctx.setApiDetail("d1", detailV3);
  await ctx.spa.renderSessionDetail("d1", true);
  assert.equal(ctx.document.activeElement.classList.contains("turn-speaker-btn"), true);
  assert.equal(ctx.document.activeElement.getAttribute("data-turn-key"), "1.5:0");
  assert.equal(ctx.document.activeElement.lastFocusOptions?.preventScroll, true);

  // 4. Changed poll restores focus to #delete-session-btn
  const deleteBtn = ctx.document.getElementById("delete-session-btn");
  assert.ok(deleteBtn, "expected #delete-session-btn trigger");
  deleteBtn.focus();
  const detailV4 = {
    Session: baseDetail.Session,
    segments: [
      ...detailV3.segments,
      { speaker_id: 0, speaker: "Host", start: 15.0, end: 17.0, text: "First question." },
    ],
  };
  ctx.setApiDetail("d1", detailV4);
  await ctx.spa.renderSessionDetail("d1", true);
  assert.equal(ctx.document.activeElement.id, "delete-session-btn");
  assert.equal(ctx.document.activeElement.lastFocusOptions?.preventScroll, true);

  // 5. Changed poll restores focus, value, and caret selection to .speaker-name-input
  const speakerInput = main.querySelector('.speaker-name-input[data-speaker-input="0"]');
  assert.ok(speakerInput, "expected speaker-name-input");
  speakerInput.value = "Alice Host";
  speakerInput.selectionStart = 2;
  speakerInput.selectionEnd = 5;
  speakerInput.focus();
  const detailV5 = {
    Session: baseDetail.Session,
    segments: [
      ...detailV4.segments,
      { speaker_id: 1, speaker: "Speaker 2", start: 18.0, end: 20.0, text: "Great question." },
    ],
  };
  ctx.setApiDetail("d1", detailV5);
  await ctx.spa.renderSessionDetail("d1", true);
  assert.equal(ctx.document.activeElement.classList.contains("speaker-name-input"), true);
  assert.equal(ctx.document.activeElement.getAttribute("data-speaker-input"), "0");
  assert.equal(ctx.document.activeElement.value, "Alice Host");
  assert.equal(ctx.document.activeElement.selectionStart, 2);
  assert.equal(ctx.document.activeElement.selectionEnd, 5);
  assert.equal(ctx.document.getElementById("speaker-roster-details").open, true);

  // 5b. Changed poll when all speakers are labeled reopens #speaker-roster-details for .speaker-save-btn and .speaker-me-btn
  const allLabeledSession = {
    ...baseDetail.Session,
    speaker_labels: { "0": "Host", "1": "Guest" },
  };
  const allLabeledV1 = {
    Session: allLabeledSession,
    segments: detailV5.segments,
  };
  ctx.setApiDetail("d1", allLabeledV1);
  await ctx.spa.renderSessionDetail("d1", false, { moveFocus: true });
  assert.equal(ctx.document.getElementById("speaker-roster-details").open, false, "all-labeled roster starts collapsed");

  ctx.document.getElementById("speaker-roster-details").open = true;
  const saveBtn0 = main.querySelector('.speaker-save-btn[data-speaker-id="0"]');
  assert.ok(saveBtn0, "expected speaker-save-btn");
  saveBtn0.focus();
  const allLabeledV2 = {
    Session: allLabeledSession,
    segments: [
      ...allLabeledV1.segments,
      { speaker_id: 0, speaker: "Host", start: 21.0, end: 23.0, text: "Follow-up." },
    ],
  };
  ctx.setApiDetail("d1", allLabeledV2);
  await ctx.spa.renderSessionDetail("d1", true);
  assert.equal(ctx.document.getElementById("speaker-roster-details").open, true, "speaker-save-btn focus restore must reopen #speaker-roster-details");
  assert.equal(ctx.document.activeElement.classList.contains("speaker-save-btn"), true);
  assert.equal(ctx.document.activeElement.getAttribute("data-speaker-id"), "0");
  assert.equal(ctx.document.activeElement.lastFocusOptions?.preventScroll, true);

  const meBtn1 = main.querySelector('.speaker-me-btn[data-speaker-id="1"]');
  assert.ok(meBtn1, "expected speaker-me-btn");
  meBtn1.focus();
  const allLabeledV3 = {
    Session: allLabeledSession,
    segments: [
      ...allLabeledV2.segments,
      { speaker_id: 1, speaker: "Guest", start: 24.0, end: 26.0, text: "Thanks!" },
    ],
  };
  ctx.setApiDetail("d1", allLabeledV3);
  await ctx.spa.renderSessionDetail("d1", true);
  assert.equal(ctx.document.getElementById("speaker-roster-details").open, true, "speaker-me-btn focus restore must reopen #speaker-roster-details");
  assert.equal(ctx.document.activeElement.classList.contains("speaker-me-btn"), true);
  assert.equal(ctx.document.activeElement.getAttribute("data-speaker-id"), "1");
  assert.equal(ctx.document.activeElement.lastFocusOptions?.preventScroll, true);

  // 6. Removed detail control falls back to detail heading="2" via activateView
  const turnPlayLast = main.querySelector('.turn-play-btn[data-turn-key="18:5"]');
  assert.ok(turnPlayLast);
  turnPlayLast.focus();
  ctx.setApiDetail("d1", { Session: { ...baseDetail.Session, status: "completed" }, segments: [baseDetail.segments[0]] });
  await ctx.spa.renderSessionDetail("d1", true);
  assert.equal(ctx.document.activeElement.tagName, "LUSTROUS-TEXT");
  assert.equal(ctx.document.activeElement.getAttribute("heading"), "2", "removed detail control must fall back to detail heading=\"2\"");

  // 7. Navigation race guard: stale RAF focus restoration does not steal focus after navigating away
  ctx.setDeferredRaf(true);
  await ctx.spa.renderSessionList(false);
  ctx.flushRaf();
  const listCard = ctx.document.getElementById("sessions-cards").querySelector('.session-card[data-session-id="d1"]');
  assert.ok(listCard);
  listCard.focus();

  ctx.setApiSessions([{ id: "d1", title: "Processing Interview Updated", status: "completed", started_at: "2026-06-01T09:00:00Z", duration_seconds: 60 }]);
  await ctx.spa.renderSessionList(true);
  // Before flushing the list's focus-restoration RAF, navigate to detail view
  ctx.spa.navigate("/sessions/d1");
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  ctx.flushRaf();

  assert.equal(ctx.document.activeElement.tagName, "LUSTROUS-TEXT");
  assert.equal(ctx.document.activeElement.getAttribute("heading"), "2", "stale list RAF must not steal focus from newly navigated detail view");
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, harness)
}

func TestDuplicateCompareModalErrorBannerAndLiveRegion(t *testing.T) {
	inlineScript := extractInlineScript(t)
	harness := buildHarnessPrefix(inlineScript) + `
(async () => {
  const ctx = createSpaContext([]);
  const dialog = ctx.elements.get("dup-compare-dialog");
  const content = ctx.elements.get("dup-dialog-content");
  const errorSlot = ctx.elements.get("dup-dialog-error");
  const dupLiveRegion = ctx.elements.get("dup-live-region");

  const detailA = {
    id: "sess-a",
    title: "Standup A",
    status: "completed",
    duration_seconds: 120,
    has_audio: false,
    segments: [{ speaker: "Speaker 1", text: "Hello" }],
  };
  const detailB = {
    id: "sess-b",
    title: "Standup B",
    status: "completed",
    duration_seconds: 118,
    has_audio: false,
    segments: [{ speaker: "Speaker 1", text: "Hello" }],
  };

  // 1. Opening compare modal for recordings without audio updates #dup-live-region to ready state
  //    and renders #dup-dialog-error directly above .dup-actions.
  ctx.setFetchImpl(async (url) => {
    if (url === "/api/sessions/sess-a") return { ok: true, status: 200, json: async () => detailA };
    if (url === "/api/sessions/sess-b") return { ok: true, status: 200, json: async () => detailB };
    return { ok: true, status: 200, json: async () => [] };
  });

  await ctx.spa.openDuplicateCompareModal("sess-a", "sess-b", "Overlapping recording window");
  assert.equal(dialog.open, true, "compare dialog should remain open");
  assert.equal(
    dupLiveRegion.getAttribute("message"),
    "Comparison details ready.",
    "#dup-live-region must clear stale loading text when neither recording has audio"
  );
  const errorSlotIdx = content.innerHTML.indexOf('<div id="dup-dialog-error"></div>');
  const actionsIdx = content.innerHTML.indexOf('<div class="dup-actions">');
  assert.ok(errorSlotIdx !== -1, "expected #dup-dialog-error slot inside compare dialog");
  assert.ok(actionsIdx > errorSlotIdx, "#dup-dialog-error must appear directly above .dup-actions");

  // 2. Failed resolveDuplicatePair renders role="alert" banner inside #dup-dialog-error,
  //    updates #dup-live-region, keeps dialog open, and skips showSnack.
  ctx.resetSnackCalls();
  const readyKey = Number(dupLiveRegion.getAttribute("announcement-key"));
  ctx.setFetchImpl(async (url) => {
    if (url === "/api/sessions/resolve-duplicate") {
      return { ok: false, status: 500, json: async () => ({}) };
    }
    return { ok: true, status: 200, json: async () => [] };
  });

  await ctx.spa.resolveDuplicatePair(dialog, ["sess-a"], ["sess-b"], "Kept Recording A and deleted Recording B.");
  assert.equal(dialog.open, true, "compare dialog must stay open on resolve error");
  assert.equal(ctx.getSnackCalls().length, 0, "showSnack must not be called while modal is open on error");
  assert.match(
    errorSlot.innerHTML,
    /<lustrous-banner[^>]*role="alert"[^>]*variant="error"[^>]*icon="warning"[^>]*>Failed to resolve duplicate: API error: HTTP 500<\/lustrous-banner>/,
    "expected role=alert error banner inside #dup-dialog-error"
  );
  assert.equal(
    dupLiveRegion.getAttribute("message"),
    "Failed to resolve duplicate: API error: HTTP 500",
    "#dup-live-region must announce duplicate resolution error"
  );
  const firstErrKey = Number(dupLiveRegion.getAttribute("announcement-key"));
  assert.ok(firstErrKey > readyKey, "announcement-key must increment on error");

  // 3. Repeated failure clears #dup-dialog-error before sending request and re-announces the same error.
  let clearedBeforeRequest = false;
  ctx.setFetchImpl(async (url) => {
    if (url === "/api/sessions/resolve-duplicate") {
      clearedBeforeRequest = errorSlot.innerHTML === "";
      return { ok: false, status: 500, json: async () => ({}) };
    }
    return { ok: true, status: 200, json: async () => [] };
  });

  await ctx.spa.resolveDuplicatePair(dialog, ["sess-a"], ["sess-b"], "Kept Recording A and deleted Recording B.");
  assert.equal(clearedBeforeRequest, true, "#dup-dialog-error must be cleared before retrying resolveDuplicatePair");
  assert.equal(ctx.getSnackCalls().length, 0, "showSnack must still not be called on repeated error");
  assert.match(errorSlot.innerHTML, /role="alert"/, "error banner must be re-inserted on repeated failure");
  const secondErrKey = Number(dupLiveRegion.getAttribute("announcement-key"));
  assert.ok(secondErrKey > firstErrKey, "announcement-key must increment again on repeated identical error");

  // 4. Successful resolution clears #dup-dialog-error, closes the dialog before calling showSnack,
  //    and shows the success snackbar.
  ctx.setFetchImpl(async (url) => {
    if (url === "/api/sessions/resolve-duplicate") {
      return { ok: true, status: 200, json: async () => ({ ok: true }) };
    }
    return { ok: true, status: 200, json: async () => [] };
  });

  await ctx.spa.resolveDuplicatePair(dialog, ["sess-a"], ["sess-b"], "Kept Recording A and deleted Recording B.");
  assert.equal(errorSlot.innerHTML, "", "#dup-dialog-error must be cleared on retry/success");
  assert.equal(dialog.open, false, "dialog must close on successful resolution");
  const snacks = ctx.getSnackCalls();
  assert.equal(snacks.length, 1, "showSnack must be called once on success");
  assert.equal(snacks[0].msg, "Kept Recording A and deleted Recording B.");
  assert.equal(snacks[0].dialogOpen, false, "dialog.close() must run before showSnack()");
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, harness)
}

func TestSaveSpeakerLabelFocusRestoration(t *testing.T) {
	inlineScript := extractInlineScript(t)
	harness := buildHarnessPrefix(inlineScript) + `
(async () => {
  const ctx = createSpaContext();
  const snacks = [];
  ctx.sandbox.showSnack = (message, opts) => {
    snacks.push({ message, opts });
  };

  let rosterGeneration = 0;
  let nextSaveBtnUpdateResolve = null;
  let currentControls = null;
  let renderCount = 0;

  function buildSpeakerControls(generation) {
    const controls = {
      generation,
      inputs: new Map(),
      saveBtns: new Map(),
      meBtns: new Map(),
    };
    for (const sid of [0, 1]) {
      const input = makeMockElement("input-" + generation + "-" + sid);
      input.setAttribute("data-speaker-input", String(sid));
      input.focusCalls = 0;
      input.focus = function () {
        input.focusCalls += 1;
        ctx.document.activeElement = input;
      };
      controls.inputs.set(sid, input);

      const saveBtn = makeMockElement("save-" + generation + "-" + sid);
      saveBtn.setAttribute("data-speaker-id", String(sid));
      saveBtn.focusCalls = 0;
      saveBtn.updateCompleteResolved = false;
      saveBtn.updateComplete = new Promise((resolve) => {
        if (nextSaveBtnUpdateResolve === "defer" && sid === 1) {
          nextSaveBtnUpdateResolve = () => {
            saveBtn.updateCompleteResolved = true;
            resolve();
          };
        } else {
          saveBtn.updateCompleteResolved = true;
          resolve();
        }
      });
      saveBtn.focus = function () {
        saveBtn.focusCalls += 1;
        ctx.document.activeElement = saveBtn;
      };
      controls.saveBtns.set(sid, saveBtn);

      const meBtn = makeMockElement("me-" + generation + "-" + sid);
      meBtn.setAttribute("data-speaker-id", String(sid));
      controls.meBtns.set(sid, meBtn);
    }
    return controls;
  }

  const body = makeMockElement("body");
  ctx.document.activeElement = body;

  const rosterContainer = makeMockElement("speaker-roster-container");
  let _rosterHtml = "";
  Object.defineProperty(rosterContainer, "innerHTML", {
    get() { return _rosterHtml; },
    set(val) {
      _rosterHtml = String(val || "");
      renderCount += 1;
      // Replacing innerHTML destroys old controls and resets focus to BODY if activeElement was inside roster
      if (currentControls) {
        const allOld = [
          ...currentControls.inputs.values(),
          ...currentControls.saveBtns.values(),
          ...currentControls.meBtns.values(),
        ];
        if (allOld.includes(ctx.document.activeElement)) {
          ctx.document.activeElement = body;
        }
      }
      rosterGeneration += 1;
      currentControls = buildSpeakerControls(rosterGeneration);
    },
  });
  rosterContainer.querySelectorAll = (sel) => {
    if (!currentControls) return [];
    if (sel === ".speaker-save-btn") return Array.from(currentControls.saveBtns.values());
    if (sel === ".speaker-name-input") return Array.from(currentControls.inputs.values());
    if (sel === ".speaker-me-btn") return Array.from(currentControls.meBtns.values());
    return [];
  };
  rosterContainer.querySelector = (sel) => {
    if (!currentControls) return null;
    const inputMatch = /^\.speaker-name-input\[data-speaker-input="(\d+)"\]$/.exec(sel);
    if (inputMatch) return currentControls.inputs.get(Number(inputMatch[1])) || null;
    const saveMatch = /^\.speaker-save-btn\[data-speaker-id="(\d+)"\]$/.exec(sel);
    if (saveMatch) return currentControls.saveBtns.get(Number(saveMatch[1])) || null;
    const meMatch = /^\.speaker-me-btn\[data-speaker-id="(\d+)"\]$/.exec(sel);
    if (meMatch) return currentControls.meBtns.get(Number(meMatch[1])) || null;
    return null;
  };
  ctx.elements.set("speaker-roster-container", rosterContainer);

  const session = {
    id: "sess-diarized-1",
    title: "Diarized Sync",
    status: "completed",
    speaker_labels: {},
  };
  const segments = [
    { speaker_id: 0, speaker: "Speaker 1", start: 0, end: 3, text: "Hello." },
    { speaker_id: 1, speaker: "Speaker 2", start: 4, end: 7, text: "Hi there." },
  ];

  let nextFetchHandler = null;
  ctx.sandbox.fetch = async (url, init) => {
    if (nextFetchHandler) return nextFetchHandler(url, init);
    throw new Error("unexpected fetch: " + url);
  };

  const flushMicrotasks = async () => {
    for (let i = 0; i < 6; i += 1) {
      await new Promise((r) => setImmediate(r));
    }
  };

  // Initial render of speaker roster
  ctx.spa.renderSpeakerRosterPanel(session, segments, false);
  assert.equal(renderCount, 1);

  // 1. Pressing Enter in .speaker-name-input restores focus to the re-rendered input
  const input0Before = currentControls.inputs.get(0);
  input0Before.value = "Alice";
  input0Before.focus();
  assert.equal(ctx.document.activeElement, input0Before);

  nextFetchHandler = async (url, init) => {
    assert.equal(url, "/api/sessions/sess-diarized-1/speakers?include_segments=false");
    assert.equal(init.method, "PATCH");
    assert.deepEqual(JSON.parse(init.body), { speaker_labels: { "0": "Alice" } });
    return {
      ok: true,
      status: 200,
      json: async () => ({ ...session, speaker_labels: { "0": "Alice" } }),
    };
  };

  let prevented = false;
  input0Before.dispatchEvent("keydown", {
    key: "Enter",
    preventDefault() { prevented = true; },
  });
  assert.equal(prevented, true);
  await flushMicrotasks();

  const input0After = currentControls.inputs.get(0);
  assert.notEqual(input0After, input0Before, "roster re-render must replace the old input element");
  assert.equal(ctx.document.activeElement, input0After, "Enter save must restore focus to re-rendered .speaker-name-input[data-speaker-input=\"0\"]");
  assert.ok(input0After.focusCalls >= 1);
  assert.equal(snacks[snacks.length - 1].message, "Speaker renamed to Alice");
  assert.equal(snacks[snacks.length - 1].opts.variant, "positive");

  // 2. Clicking .speaker-save-btn restores focus after awaiting Lit updateComplete
  const input1Before = currentControls.inputs.get(1);
  const saveBtn1Before = currentControls.saveBtns.get(1);
  input1Before.value = "Bob";
  saveBtn1Before.focus();
  assert.equal(ctx.document.activeElement, saveBtn1Before);

  nextSaveBtnUpdateResolve = "defer";
  nextFetchHandler = async (url, init) => {
    assert.equal(url, "/api/sessions/sess-diarized-1/speakers?include_segments=false");
    assert.equal(init.method, "PATCH");
    assert.deepEqual(JSON.parse(init.body), { speaker_labels: { "1": "Bob" } });
    return {
      ok: true,
      status: 200,
      json: async () => ({ ...session, speaker_labels: { "0": "Alice", "1": "Bob" } }),
    };
  };

  saveBtn1Before.dispatchEvent("click", {});
  await flushMicrotasks();

  const saveBtn1After = currentControls.saveBtns.get(1);
  assert.notEqual(saveBtn1After, saveBtn1Before);
  assert.equal(typeof nextSaveBtnUpdateResolve, "function", "expected deferred updateComplete resolver");
  assert.equal(saveBtn1After.focusCalls, 0, "focus must wait for Lit updateComplete before focusing lustrous-button");

  const resolveUpdate = nextSaveBtnUpdateResolve;
  nextSaveBtnUpdateResolve = null;
  resolveUpdate();
  await flushMicrotasks();

  assert.equal(ctx.document.activeElement, saveBtn1After, "Save button click must restore focus to re-rendered .speaker-save-btn[data-speaker-id=\"1\"] after updateComplete");
  assert.ok(saveBtn1After.focusCalls >= 1);
  assert.equal(snacks[snacks.length - 1].message, "Speaker renamed to Bob");

  // 3. Focus moved to another control while PATCH is in flight does not steal focus back
  const input0Flight = currentControls.inputs.get(0);
  input0Flight.value = "Alice Updated";
  input0Flight.focus();
  const externalControl = makeMockElement("delete-session-btn");
  externalControl.focus = function () {
    ctx.document.activeElement = externalControl;
  };

  let resolvePatch;
  nextFetchHandler = () => new Promise((resolve) => {
    resolvePatch = () => resolve({
      ok: true,
      status: 200,
      json: async () => ({
        Session: { ...session, speaker_labels: { "0": "Alice Updated", "1": "Bob" } },
        segments: [
          { ...segments[0], speaker: "Alice Updated" },
          { ...segments[1], speaker: "Bob" },
        ],
      }),
    });
  });

  const inFlightPromise = ctx.spa.saveSpeakerLabel(
    session.id,
    0,
    "Alice Updated",
    '.speaker-name-input[data-speaker-input="0"]'
  );
  // Simulate user tabbing to another control while request is pending
  externalControl.focus();
  assert.equal(ctx.document.activeElement, externalControl);

  resolvePatch();
  await inFlightPromise;
  await flushMicrotasks();

  assert.equal(ctx.document.activeElement, externalControl, "in-flight focus move must not be stolen back to speaker input");
  assert.equal(currentControls.inputs.get(0).focusCalls, 0);

  // 4. Failed PATCH response keeps existing DOM and focus intact and shows error snack
  const input1Fail = currentControls.inputs.get(1);
  input1Fail.focus();
  const renderCountBeforeFail = renderCount;

  nextFetchHandler = async () => ({
    ok: false,
    status: 500,
    text: async () => "Internal Server Error",
    json: async () => ({ error: "boom" }),
  });

  await ctx.spa.saveSpeakerLabel(
    session.id,
    1,
    "Should Fail",
    '.speaker-name-input[data-speaker-input="1"]'
  );
  await flushMicrotasks();

  assert.equal(renderCount, renderCountBeforeFail, "failed PATCH must not re-render speaker roster");
  assert.equal(ctx.document.activeElement, input1Fail, "failed PATCH must preserve existing focused control");
  assert.ok(snacks[snacks.length - 1].message.startsWith("Failed to update speaker:"));
  assert.equal(snacks[snacks.length - 1].opts.variant, "error");
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, harness)
}

func TestSessionDetailLazyAudioAndBlobLifecycle(t *testing.T) {
	inlineScript := extractInlineScript(t)
	harness := buildDomHarnessPrefix(inlineScript) + `
(async () => {
  const flush = () => new Promise((r) => setImmediate(r));

  const sessWithAudio = {
    Session: {
      id: "s-audio-1",
      title: "Product Sync",
      status: "processing",
      has_audio: true,
      audio_bytes: 2 * 1024 * 1024,
      duration_seconds: 65,
    },
    segments: [
      { speaker_id: 0, speaker: "Host", start: 12.5, end: 18.0, text: "Let us review metrics." },
    ],
  };
  const sessWithoutAudio = {
    Session: {
      id: "s-no-audio",
      title: "Transcript Only",
      status: "completed",
      has_audio: false,
    },
    segments: [
      { speaker_id: 0, speaker: "Host", start: 0, end: 4.0, text: "Text only." },
    ],
  };
  const sessSecondAudio = {
    Session: {
      id: "s-audio-2",
      title: "Second Meeting",
      status: "completed",
      has_audio: true,
      audio_bytes: 1024 * 1024,
      duration_seconds: 32,
    },
    segments: [
      { speaker_id: 0, speaker: "Host", start: 4.2, end: 9.0, text: "Second session turn." },
    ],
  };

  const ctx = createDomSpaContext({
    sessions: [],
    details: {
      "s-audio-1": sessWithAudio,
      "s-no-audio": sessWithoutAudio,
      "s-audio-2": sessSecondAudio,
    },
  });

  const audioRequests = [];
  let tokenRefreshCount = 0;
  let force401Once = true;
  let pendingAudioResolve = null;
  let pendingAudioSignal = null;

  ctx.spa.setAuth({
    email: "test@localhost",
    displayName: "Test User",
    async getIdToken(forceRefresh) {
      if (forceRefresh) {
        tokenRefreshCount += 1;
        return "refreshed-token-" + tokenRefreshCount;
      }
      return "test-token";
    },
  });

  ctx.setFetchImpl(async (url, options = {}) => {
    if (url.endsWith("/audio")) {
      audioRequests.push({ url, auth: options.headers && options.headers.Authorization, signal: options.signal });
      if (force401Once) {
        force401Once = false;
        return { ok: false, status: 401 };
      }
      if (pendingAudioResolve === "DEFER") {
        pendingAudioSignal = options.signal || null;
        return await new Promise((resolve, reject) => {
          if (options.signal) {
            options.signal.addEventListener("abort", () => {
              const err = new Error("Aborted");
              err.name = "AbortError";
              reject(err);
            });
          }
          pendingAudioResolve = resolve;
        });
      }
      return {
        ok: true,
        status: 200,
        blob: async () => ({ size: 2 * 1024 * 1024 }),
      };
    }
    if (url.startsWith("/api/sessions/")) {
      const id = url.slice("/api/sessions/".length);
      const map = {
        "s-audio-1": sessWithAudio,
        "s-no-audio": sessWithoutAudio,
        "s-audio-2": sessSecondAudio,
      };
      return { ok: true, status: 200, json: async () => map[id] };
    }
    return { ok: true, status: 200, json: async () => [] };
  });

  // 1. Opening session with has_audio: false omits #audio-player-container and makes 0 audio fetches.
  await ctx.spa.renderSessionDetail("s-no-audio", false);
  assert.equal(ctx.document.getElementById("audio-player-container"), null, "has_audio:false must omit #audio-player-container");
  assert.equal(audioRequests.length, 0, "has_audio:false must make zero /audio fetches");

  // 2. Opening session with has_audio: true renders #load-audio-btn and makes 0 audio fetches on open.
  await ctx.spa.renderSessionDetail("s-audio-1", false);
  assert.ok(ctx.document.getElementById("audio-player-container"), "has_audio:true must render #audio-player-container");
  const loadBtn = ctx.document.getElementById("load-audio-btn");
  assert.ok(loadBtn, "expected compact #load-audio-btn");
  assert.equal(audioRequests.length, 0, "opening session detail must make zero /audio fetches");

  // 3. Clicking #load-audio-btn routes through apiRequest (refreshes token on 401), hydrates player, moves focus, and plays.
  assert.equal(ctx.document.getElementById("session-audio-player").hidden, true, "unloaded player must use hidden attribute");
  assert.equal(ctx.document.getElementById("session-audio-load-row").hidden, false);
  loadBtn.focus();
  loadBtn.dispatchEvent("click", {});
  await flush();
  await flush();

  assert.equal(tokenRefreshCount, 1, "401 on audio fetch must trigger Firebase token refresh via apiRequest");
  assert.equal(audioRequests.length, 2, "expected initial 401 + 1 retried audio fetch");
  assert.equal(audioRequests[0].auth, "Bearer test-token");
  assert.equal(audioRequests[1].auth, "Bearer refreshed-token-1");
  assert.equal(ctx.getCreatedBlobUrls().length, 1);
  const firstBlobUrl = ctx.getCreatedBlobUrls()[0];
  const player1 = ctx.document.getElementById("session-audio-player");
  assert.equal(player1.src, firstBlobUrl);
  assert.equal(player1.hidden, false, "hydrated player must clear hidden attribute");
  assert.equal(player1.playCalls, 1, "clicking Load audio must start playback");
  assert.equal(ctx.document.getElementById("session-audio-load-row").hidden, true, "load row must be hidden via hidden attribute");
  assert.equal(ctx.document.activeElement, player1, "hiding focused #load-audio-btn must move focus to revealed <audio>");

  // 4. Silent poll re-render of same session reuses existing Blob URL with 0 new audio fetches and 0 revocations.
  player1.currentTime = 9.5;
  sessWithAudio.segments = [
    ...sessWithAudio.segments,
    { speaker_id: 1, speaker: "Guest", start: 20.0, end: 24.0, text: "New segment from poll." },
  ];
  await ctx.spa.renderSessionDetail("s-audio-1", true);
  assert.equal(audioRequests.length, 2, "silent poll re-render must not trigger a new audio fetch");
  assert.equal(ctx.getRevokedBlobUrls().length, 0, "silent poll re-render must not revoke active session Blob URL");
  const playerAfterPoll = ctx.document.getElementById("session-audio-player");
  assert.equal(playerAfterPoll.src, firstBlobUrl, "silent poll must reattach existing Blob URL");
  assert.equal(playerAfterPoll.currentTime, 9.5, "silent poll must preserve playback position");

  // 5. Navigating to another session revokes the prior session Blob URL.
  ctx.spa.navigate("/sessions/s-audio-2");
  await flush();
  await flush();
  assert.deepEqual(ctx.getRevokedBlobUrls(), [firstBlobUrl], "navigate must revoke prior session Blob URL");
  assert.equal(audioRequests.length, 2, "navigating to second session must not eagerly fetch audio");

  // 6. Clicking .turn-card does not fetch audio; clicking .turn-play-btn fetches audio on demand, seeks to data-start, and starts playback.
  const turnCard = ctx.document.getElementById("app-view").querySelector(".turn-card");
  assert.ok(turnCard, "expected .turn-card in second session");
  assert.equal(turnCard.tagName, "LUSTROUS-BOX", ".turn-card must be a non-interactive <lustrous-box>");
  turnCard.dispatchEvent("click", {});
  await flush();
  assert.equal(audioRequests.length, 2, "clicking .turn-card container must not trigger audio fetch");

  const turnPlayBtn = ctx.document.getElementById("app-view").querySelector(".turn-play-btn");
  assert.ok(turnPlayBtn, "expected .turn-play-btn in second session");
  turnPlayBtn.dispatchEvent("click", {});
  await flush();
  await flush();

  assert.equal(audioRequests.length, 3, "clicking .turn-play-btn must fetch audio once on demand");
  assert.equal(ctx.getCreatedBlobUrls().length, 2);
  const secondBlobUrl = ctx.getCreatedBlobUrls()[1];
  const player2 = ctx.document.getElementById("session-audio-player");
  assert.equal(player2.src, secondBlobUrl);
  assert.equal(player2.currentTime, 4.2, "seekAudio must seek to turn start time after lazy load");
  assert.equal(player2.playCalls, 1, "seekAudio must start playback");

  // 7. pagehide revokes active Blob URL.
  ctx.window.dispatchEvent("pagehide", {});
  assert.deepEqual(ctx.getRevokedBlobUrls(), [firstBlobUrl, secondBlobUrl], "pagehide must revoke active session Blob URL");

  // 8. In-flight session audio fetch is aborted on navigate / renderAuthGate / renderAccessDenied / signOut.
  for (const trigger of ["navigate", "renderAuthGate", "renderAccessDenied", "signOut"]) {
    await ctx.spa.renderSessionDetail("s-audio-2", false);
    pendingAudioResolve = "DEFER";
    pendingAudioSignal = null;
    const btn = ctx.document.getElementById("load-audio-btn");
    btn.dispatchEvent("click", {});
    await flush();
    assert.ok(pendingAudioSignal, trigger + ": expected AbortSignal passed to audio fetch");
    assert.equal(pendingAudioSignal.aborted, false);

    if (trigger === "navigate") ctx.spa.navigate("/");
    if (trigger === "renderAuthGate") ctx.spa.renderAuthGate();
    if (trigger === "renderAccessDenied") ctx.spa.renderAccessDenied();
    if (trigger === "signOut") await ctx.spa.signOut();

    await flush();
    assert.equal(pendingAudioSignal.aborted, true, trigger + " must abort in-flight session audio fetch");
    pendingAudioResolve = null;
  }

  // 9. Non-silent same-session re-render (e.g. reprocessSession) while WAV fetch is in flight
  //    aborts the stale fetch and leaves the re-rendered #load-audio-btn enabled and clickable.
  await ctx.spa.renderSessionDetail("s-audio-2", false);
  pendingAudioResolve = "DEFER";
  pendingAudioSignal = null;
  ctx.document.getElementById("load-audio-btn").dispatchEvent("click", {});
  await flush();
  assert.ok(pendingAudioSignal, "expected in-flight AbortSignal before reprocessSession");
  assert.equal(pendingAudioSignal.aborted, false);
  const staleSignal = pendingAudioSignal;

  // Trigger non-silent re-render for the same sessionId (as reprocessSession does)
  pendingAudioResolve = null;
  await ctx.spa.reprocessSession("s-audio-2");
  await flush();
  assert.equal(staleSignal.aborted, true, "non-silent same-session re-render must abort stale in-flight audio fetch");
  const reRenderedBtn = ctx.document.getElementById("load-audio-btn");
  assert.ok(reRenderedBtn, "expected re-rendered #load-audio-btn");
  assert.equal(reRenderedBtn.disabled, false, "re-rendered #load-audio-btn must not be stuck disabled");
  assert.equal(reRenderedBtn.getAttribute("disabled"), null, "re-rendered #load-audio-btn must not have disabled attribute");
  assert.equal(reRenderedBtn.getAttribute("aria-disabled"), null, "re-rendered #load-audio-btn must not be stuck aria-disabled");
  assert.equal(reRenderedBtn.getAttribute("aria-busy"), null, "re-rendered #load-audio-btn must not be stuck aria-busy");

  // Clicking the re-rendered #load-audio-btn must succeed normally.
  const audioCountBeforeRetry = audioRequests.length;
  reRenderedBtn.dispatchEvent("click", {});
  await flush();
  await flush();
  assert.equal(audioRequests.length, audioCountBeforeRetry + 1, "clicking re-rendered #load-audio-btn must issue a fresh audio fetch");
  assert.equal(ctx.document.getElementById("session-audio-player").hidden, false);
  assert.equal(ctx.document.getElementById("session-audio-load-row").hidden, true);
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, harness)
}

func TestDuplicateCompareModalLazySharedAudioAndAbortCleanup(t *testing.T) {
	inlineScript := extractInlineScript(t)
	harness := buildDomHarnessPrefix(inlineScript) + `
(async () => {
  const flush = () => new Promise((r) => setImmediate(r));

  const dupA = {
    id: "dup-a",
    title: "Take A",
    status: "completed",
    duration_seconds: 60,
    audio_bytes: 1920044,
    audio_sha256: "same-sha-256",
    has_audio: true,
    segments: [{ speaker: "Speaker 1", text: "Hello" }],
  };
  const dupB = {
    id: "dup-b",
    title: "Take B",
    status: "completed",
    duration_seconds: 60,
    audio_bytes: 1920044,
    audio_sha256: "same-sha-256",
    has_audio: true,
    segments: [{ speaker: "Speaker 1", text: "Hello" }],
  };
  const diffB = {
    ...dupB,
    id: "diff-b",
    audio_sha256: "different-sha-256",
  };

  const ctx = createDomSpaContext({ sessions: [], details: {} });
  const audioFetches = [];
  let deferAudio = false;
  let capturedSignals = [];

  ctx.setFetchImpl(async (url, options = {}) => {
    if (url === "/api/sessions/dup-a") return { ok: true, status: 200, json: async () => dupA };
    if (url === "/api/sessions/dup-b") return { ok: true, status: 200, json: async () => dupB };
    if (url === "/api/sessions/diff-b") return { ok: true, status: 200, json: async () => diffB };
    if (url.endsWith("/audio")) {
      audioFetches.push({ url, signal: options.signal });
      if (deferAudio) {
        capturedSignals.push(options.signal);
        return await new Promise((_resolve, reject) => {
          if (options.signal) {
            options.signal.addEventListener("abort", () => {
              const err = new Error("Aborted");
              err.name = "AbortError";
              reject(err);
            });
          }
        });
      }
      return { ok: true, status: 200, blob: async () => ({ size: 1920044 }) };
    }
    return { ok: true, status: 200, json: async () => [] };
  });

  // 1. Opening duplicate compare modal makes 0 audio fetches on open.
  await ctx.spa.openDuplicateCompareModal("dup-a", "dup-b", "Exact duplicate audio");
  assert.equal(audioFetches.length, 0, "opening duplicate compare modal must make zero audio fetches");

  const loadBtnA = ctx.document.getElementById("dup-load-audio-a");
  const loadBtnB = ctx.document.getElementById("dup-load-audio-b");
  assert.ok(loadBtnA && loadBtnB, "expected per-column Load audio buttons");

  // 2. Clicking Load audio on a sameHash pair issues 1 fetch, hydrates both players, uses hidden attribute, and moves focus.
  assert.equal(ctx.document.getElementById("dup-audio-a").hidden, true);
  assert.equal(ctx.document.getElementById("dup-audio-b").hidden, true);
  loadBtnA.focus();
  loadBtnA.dispatchEvent("click", {});
  await flush();
  await flush();

  assert.equal(audioFetches.length, 1, "sameHash pair must issue exactly 1 audio fetch");
  assert.equal(ctx.getCreatedBlobUrls().length, 1, "sameHash pair must create exactly 1 Blob URL");
  const sharedUrl = ctx.getCreatedBlobUrls()[0];
  const playerA = ctx.document.getElementById("dup-audio-a");
  const playerB = ctx.document.getElementById("dup-audio-b");
  assert.equal(playerA.src, sharedUrl, "#dup-audio-a must receive shared Blob URL");
  assert.equal(playerB.src, sharedUrl, "#dup-audio-b must receive the exact same shared Blob URL");
  assert.equal(playerA.hidden, false);
  assert.equal(playerB.hidden, false);
  assert.equal(loadBtnA.hidden, true);
  assert.equal(loadBtnB.hidden, true);
  assert.equal(ctx.document.activeElement, playerA, "hiding focused #dup-load-audio-a must move focus to #dup-audio-a");

  // 3. Closing modal revokes activeDupBlobUrls.
  const dialog = ctx.document.getElementById("dup-compare-dialog");
  dialog.close();
  assert.deepEqual(ctx.getRevokedBlobUrls(), [sharedUrl], "closing modal must revoke all activeDupBlobUrls");
  assert.equal(ctx.spa.getActiveDupBlobUrls().length, 0);

  // 4. Closing modal while fetches are in-flight aborts all in-flight modal audio fetches.
  deferAudio = true;
  capturedSignals = [];
  await ctx.spa.openDuplicateCompareModal("dup-a", "diff-b", "Overlapping recording window");
  assert.equal(audioFetches.length, 1, "opening non-sameHash modal must still make zero audio fetches");

  ctx.document.getElementById("dup-load-audio-a").dispatchEvent("click", {});
  ctx.document.getElementById("dup-load-audio-b").dispatchEvent("click", {});
  await flush();
  assert.equal(capturedSignals.length, 2, "expected 2 independent in-flight modal fetches for non-sameHash pair");
  assert.equal(capturedSignals[0].aborted, false);
  assert.equal(capturedSignals[1].aborted, false);

  dialog.close();
  await flush();
  assert.equal(capturedSignals[0].aborted, true, "closing modal must abort in-flight Recording A fetch");
  assert.equal(capturedSignals[1].aborted, true, "closing modal must abort in-flight Recording B fetch");

  // 5. Browser popstate (routeView) cleans up activeDupBlobUrls and aborts in-flight modal fetches.
  deferAudio = false;
  await ctx.spa.openDuplicateCompareModal("dup-a", "dup-b", "Exact duplicate audio");
  ctx.document.getElementById("dup-load-audio-a").dispatchEvent("click", {});
  await flush();
  await flush();
  assert.equal(ctx.spa.getActiveDupBlobUrls().length, 1);
  const popstateUrl = ctx.spa.getActiveDupBlobUrls()[0];

  ctx.window.dispatchEvent("popstate", {});
  await flush();
  assert.equal(ctx.spa.getActiveDupBlobUrls().length, 0, "popstate routeView must clear activeDupBlobUrls");
  assert.ok(ctx.getRevokedBlobUrls().includes(popstateUrl), "popstate routeView must revoke modal Blob URL");
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, harness)
}

func TestAuthDisabledOmitsFirebaseScripts(t *testing.T) {
	tmpl, err := ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates() error = %v", err)
	}

	var disabledBuf bytes.Buffer
	if err := tmpl.Execute(&disabledBuf, WebConfig{AuthDisabled: true, CSPNonce: "nonce-1"}); err != nil {
		t.Fatalf("tmpl.Execute(AuthDisabled=true) error = %v", err)
	}
	disabledHTML := disabledBuf.String()
	if strings.Contains(disabledHTML, "firebase-app-compat.js") || strings.Contains(disabledHTML, "firebase-auth-compat.js") {
		t.Errorf("AuthDisabled=true HTML must omit Firebase CDN scripts")
	}
	if !strings.Contains(strings.Join(strings.Fields(disabledHTML), " "), "authDisabled: true") {
		t.Errorf("AuthDisabled=true HTML missing authDisabled: true in window.__OMI_CONFIG__")
	}

	var enabledBuf bytes.Buffer
	if err := tmpl.Execute(&enabledBuf, WebConfig{AuthDisabled: false, APIKey: "k", CSPNonce: "nonce-2"}); err != nil {
		t.Fatalf("tmpl.Execute(AuthDisabled=false) error = %v", err)
	}
	enabledHTML := enabledBuf.String()
	enabledNormalized := strings.Join(strings.Fields(enabledHTML), " ")
	for _, want := range []string{
		`<script defer src="https://www.gstatic.com/firebasejs/13.4.0/firebase-app-compat.js"`,
		`<script defer src="https://www.gstatic.com/firebasejs/13.4.0/firebase-auth-compat.js"`,
		`authDisabled: false`,
		`<link rel="modulepreload" href="/static/app.js" />`,
		`<link rel="modulepreload" href="/static/lustrous-lit-0.8.0.bundle.js" />`,
	} {
		if !strings.Contains(enabledNormalized, want) {
			t.Errorf("AuthDisabled=false HTML missing %q", want)
		}
	}
}

func TestAuthDisabledHidesSignOutAndOfflineLustrousFallbackBoots(t *testing.T) {
	appScript := extractInlineScript(t)
	escapedScript := strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(appScript, `\`, `\\`), "`", "\\`"), "${", `\${`)

	script := `
const assert = require("node:assert/strict");
const vm = require("node:vm");

function makeMockElement(id = "") {
  return {
    id,
    innerHTML: "",
    textContent: "",
    value: "",
    style: {},
    open: false,
    listeners: new Map(),
    attributes: new Map(),
    addEventListener(type, fn) {
      if (!this.listeners.has(type)) this.listeners.set(type, []);
      this.listeners.get(type).push(fn);
    },
    setAttribute(k, v) { this.attributes.set(k, v); },
    getAttribute(k) { return this.attributes.get(k) ?? null; },
    querySelector() { return null; },
    querySelectorAll() { return []; },
    focus() {},
  };
}

function runBoot(authDisabled) {
  const elements = new Map();
  for (const id of [
    "app-view",
    "app-live-region",
    "dup-live-region",
    "dup-compare-dialog",
    "header-actions",
    "theme-switcher",
    "brand-home-btn",
  ]) {
    elements.set(id, makeMockElement(id));
  }
  const storage = new Map();
  const docElAttrs = new Map();
  const fetchUrls = [];
  const warnings = [];

  const sandbox = {
    console: {
      log() {},
      warn(...args) { warnings.push(args.join(" ")); },
      error() {},
    },
    Date,
    Math,
    Number,
    Array,
    Object,
    String,
    Boolean,
    Set,
    Map,
    Promise,
    Error,
    JSON,
    URL,
    setTimeout: () => 1,
    clearTimeout: () => {},
    requestAnimationFrame: (cb) => cb(),
    fetch: async (url) => {
      fetchUrls.push(url);
      return { ok: true, status: 200, json: async () => [] };
    },
    document: {
      title: "",
      activeElement: null,
      documentElement: {
        setAttribute(k, v) { docElAttrs.set(k, v); },
        getAttribute(k) { return docElAttrs.get(k) ?? null; },
      },
      getElementById(id) { return elements.get(id) || null; },
    },
    window: {
      __OMI_CONFIG__: {
        authDisabled,
        firebaseConfig: { apiKey: "" },
      },
      localStorage: {
        getItem(k) { return storage.has(k) ? storage.get(k) : null; },
        setItem(k, v) { storage.set(k, String(v)); },
      },
      location: { pathname: "/" },
      history: { pushState() {} },
      addEventListener() {},
    },
    navigator: { clipboard: { writeText: async () => {} } },
  };

  vm.createContext(sandbox);
  vm.runInContext(` + "`" + escapedScript + "`" + ` + ` + "`" + `
    globalThis.__test = {
      initLustrousHelpers,
      renderHeaderUser,
      showSnack: (...args) => showSnack(...args),
      setLustrousTheme: (...args) => setLustrousTheme(...args),
      readLustrousThemePreference: (...args) => readLustrousThemePreference(...args),
    };
  ` + "`" + `, sandbox);

  return { sandbox, elements, storage, docElAttrs, fetchUrls, warnings };
}

(async () => {
  // 1. AuthDisabled=true: boots routeView, omits #sign-out-btn, survives failed Lustrous dynamic import.
  const noAuth = runBoot(true);
  await new Promise((r) => setTimeout(r, 0));

  const headerHtml = noAuth.elements.get("header-actions").innerHTML;
  assert.ok(headerHtml.includes("nav-sessions-btn"), "header should include Sessions button");
  assert.ok(!headerHtml.includes("sign-out-btn"), "header must omit #sign-out-btn when authDisabled is true");
  assert.ok(noAuth.fetchUrls.includes("/api/sessions"), "routeView must boot and fetch /api/sessions when authDisabled is true");

  const loaded = await noAuth.sandbox.__test.initLustrousHelpers(() => Promise.reject(new Error("offline")));
  assert.equal(loaded, false, "initLustrousHelpers must return false when bundle import fails");
  noAuth.sandbox.__test.setLustrousTheme("dark", { storageKey: "omi-pixel-theme" });
  assert.equal(noAuth.docElAttrs.get("data-theme"), "dark");
  assert.equal(noAuth.sandbox.__test.readLustrousThemePreference("omi-pixel-theme", "system"), "dark");
  noAuth.sandbox.__test.showSnack("Saved offline");
  assert.equal(noAuth.elements.get("app-live-region").getAttribute("message"), "Saved offline");

  // 2. AuthDisabled=false: renderHeaderUser includes #sign-out-btn.
  const withAuth = runBoot(false);
  withAuth.sandbox.__test.renderHeaderUser({ email: "user@example.com", displayName: "User" });
  assert.ok(
    withAuth.elements.get("header-actions").innerHTML.includes("sign-out-btn"),
    "header must include #sign-out-btn when authDisabled is false"
  );
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, script)
}

func TestSkipLinkNavLandmarkAndRouteFocus(t *testing.T) {
	tmpl, err := ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates() error = %v", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, WebConfig{AuthDisabled: false}); err != nil {
		t.Fatalf("tmpl.Execute() error = %v", err)
	}
	html := buf.String()

	// 1. Skip link must be the first child inside <body> before <header class="app-header">,
	//    targeting #app-view, and <main id="app-view" tabindex="-1"> must exist.
	bodyIdx := strings.Index(html, "<body>")
	skipIdx := strings.Index(html, `<a href="#app-view" class="skip-link">Skip to main content</a>`)
	headerIdx := strings.Index(html, `<header class="app-header">`)
	if bodyIdx == -1 || skipIdx == -1 || headerIdx == -1 {
		t.Fatalf("missing expected shell markup: body=%d skip=%d header=%d", bodyIdx, skipIdx, headerIdx)
	}
	betweenBodyAndSkip := strings.TrimSpace(html[bodyIdx+len("<body>") : skipIdx])
	if betweenBodyAndSkip != "" {
		t.Errorf("skip link must be the first child inside <body>, found %q before it", betweenBodyAndSkip)
	}
	if skipIdx > headerIdx {
		t.Errorf("skip link (idx %d) must precede <header class=\"app-header\"> (idx %d)", skipIdx, headerIdx)
	}
	if !strings.Contains(html, `<main id="app-view" tabindex="-1">`) {
		t.Errorf("rendered HTML missing <main id=\"app-view\" tabindex=\"-1\">")
	}

	// 2. app.css must define focus-revealed .skip-link styles using Lustrous tokens and suppress non-keyboard focus rings on #app-view.
	cssBytes, err := os.ReadFile("assets/app.css")
	if err != nil {
		t.Fatalf("os.ReadFile(assets/app.css) error = %v", err)
	}
	css := string(cssBytes)
	for _, want := range []string{
		".skip-link {",
		".skip-link:focus,",
		".skip-link:focus-visible {",
		"--lustrous-color-primary",
		"--lustrous-color-on-primary",
		"--lustrous-radius-s",
		"#app-view:focus:not(:focus-visible)",
		"outline: none;",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("assets/app.css missing %q", want)
		}
	}

	// 3. Runtime DOM tests: skip link click focus, <nav aria-label="Primary">, <lustrous-link href="/"> aria-current="page" sync,
	//    modified-click pass-through, renderAccessDenied aria-current clearing, route-change focus movement, and silent polling focus preservation.
	inlineScript := extractInlineScript(t)
	harness := buildDomHarnessPrefix(inlineScript) + `
(async () => {
  const sessions = [
    {
      id: "s1",
      title: "Product Roadmap Sync",
      summary: "Reviewed accessibility roadmap",
      device_id: "pixel-9",
      status: "completed",
      started_at: "2026-06-01T09:00:00Z",
      duration_seconds: 45,
    },
  ];
  const details = {
    s1: {
      Session: sessions[0],
      segments: [{ speaker: "Speaker 1", speaker_id: 0, start: 0, end: 4, text: "Hello team." }],
    },
  };

  const ctx = createDomSpaContext({ sessions, details });
  ctx.spa.setAuth();
  ctx.spa.renderHeaderUser({ email: "user@example.com", displayName: "Test User" });

  // Verify <nav aria-label="Primary"> wraps <lustrous-link id="nav-sessions-btn" href="/"> while #sign-out-btn stays outside <nav>.
  const headerActions = ctx.document.getElementById("header-actions");
  const nav = headerActions.querySelector('nav[aria-label="Primary"]');
  assert.ok(nav, 'header must contain <nav aria-label="Primary">');
  const navSessionsLink = nav.querySelector("#nav-sessions-btn");
  assert.ok(navSessionsLink, '#nav-sessions-btn must be inside <nav aria-label="Primary">');
  assert.equal(navSessionsLink.tagName, "LUSTROUS-LINK", "#nav-sessions-btn must be a <lustrous-link> so Shadow DOM forwards aria-current");
  assert.equal(navSessionsLink.getAttribute("href"), "/", '#nav-sessions-btn must have href="/" so lustrous-link renders <a> and forwards aria-current');
  assert.equal(nav.querySelector("#sign-out-btn"), null, "#sign-out-btn must remain outside <nav>");
  assert.ok(headerActions.querySelector("#sign-out-btn"), "#sign-out-btn must still render in #header-actions");
  assert.equal(navSessionsLink.getAttribute("aria-current"), "page", 'aria-current="page" must be set on "/"');

  // Verify activating .skip-link moves document.activeElement to <main id="app-view">.
  const skipLink = ctx.document.querySelector(".skip-link");
  const main = ctx.document.getElementById("app-view");
  assert.ok(skipLink, ".skip-link must exist in DOM");
  let prevented = false;
  skipLink.dispatchEvent("click", { preventDefault() { prevented = true; } });
  assert.equal(prevented, true, "skip link click handler should prevent hash jump");
  assert.equal(ctx.document.activeElement, main, "activating .skip-link must focus <main id=\"app-view\">");

  // Initial list render (non-route boot) then navigate to /sessions/s1: focus moves inside #app-view and aria-current clears.
  await ctx.spa.renderSessionList(false, { moveFocus: false });
  ctx.spa.navigate("/sessions/s1");
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(navSessionsLink.getAttribute("aria-current"), null, 'aria-current must be cleared on "/sessions/s1"');
  assert.notEqual(ctx.document.activeElement, ctx.document.body, "navigating to detail must not leave focus on body");
  assert.equal(main.contains(ctx.document.activeElement), true, "navigating to detail must move focus into #app-view");

  // Modified clicks on #nav-sessions-btn must not be intercepted (allow open-in-new-tab).
  let modPrevented = false;
  navSessionsLink.dispatchEvent("click", { button: 0, metaKey: true, preventDefault() { modPrevented = true; } });
  assert.equal(modPrevented, false, "metaKey click on #nav-sessions-btn must not call preventDefault");
  assert.equal(ctx.window.location.pathname, "/sessions/s1", "metaKey click must not hijack SPA route");

  // Silent background poll on detail must leave document.activeElement unchanged.
  const copyBtn = ctx.document.getElementById("copy-transcript-btn");
  assert.ok(copyBtn, "#copy-transcript-btn must exist on detail view");
  copyBtn.focus();
  await ctx.spa.renderSessionDetail("s1", true);
  assert.equal(ctx.document.activeElement, copyBtn, "silent detail poll must not move activeElement");

  // Unmodified click on #nav-sessions-btn intercepts and navigates back to /, restoring aria-current="page".
  let navPrevented = false;
  navSessionsLink.dispatchEvent("click", { button: 0, preventDefault() { navPrevented = true; } });
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(navPrevented, true, "unmodified click on #nav-sessions-btn must preventDefault and SPA-navigate");
  assert.equal(ctx.window.location.pathname, "/", "unmodified click on #nav-sessions-btn must navigate to /");
  assert.equal(navSessionsLink.getAttribute("aria-current"), "page", 'aria-current="page" must be restored on "/"');
  assert.notEqual(ctx.document.activeElement, ctx.document.body, "navigating back to list must not leave focus on body");
  assert.equal(main.contains(ctx.document.activeElement), true, "navigating back to list must move focus into #app-view");

  // Rendering Access Denied while pathname is "/" must clear aria-current on #nav-sessions-btn.
  ctx.spa.renderAccessDenied();
  assert.equal(navSessionsLink.getAttribute("aria-current"), null, 'renderAccessDenied() must clear aria-current even on "/"');
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, harness)
}

func TestSignInWithGoogleGuardsMissingFirebase(t *testing.T) {
	appScript := extractInlineScript(t)
	escapedScript := strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(appScript, `\`, `\\`), "`", "\\`"), "${", `\${`)

	script := `
const assert = require("node:assert/strict");
const vm = require("node:vm");

function makeMockElement(id = "") {
  return {
    id,
    innerHTML: "",
    textContent: "",
    value: "",
    style: {},
    open: false,
    listeners: new Map(),
    attributes: new Map(),
    addEventListener(type, fn) {
      if (!this.listeners.has(type)) this.listeners.set(type, []);
      this.listeners.get(type).push(fn);
    },
    setAttribute(k, v) { this.attributes.set(k, v); },
    getAttribute(k) { return this.attributes.get(k) ?? null; },
    querySelector() { return null; },
    querySelectorAll() { return []; },
    focus() {},
  };
}

const elements = new Map();
for (const id of [
  "app-view",
  "app-live-region",
  "dup-live-region",
  "dup-compare-dialog",
  "header-actions",
  "theme-switcher",
  "brand-home-btn",
]) {
  elements.set(id, makeMockElement(id));
}

const storage = new Map();
const docElAttrs = new Map();

const sandbox = {
  console: { log() {}, warn() {}, error() {} },
  Date,
  Math,
  Number,
  Array,
  Object,
  String,
  Boolean,
  Set,
  Map,
  Promise,
  Error,
  JSON,
  URL,
  setTimeout: () => 1,
  clearTimeout: () => {},
  requestAnimationFrame: (cb) => cb(),
  fetch: async () => ({ ok: true, status: 200, json: async () => [] }),
  document: {
    title: "",
    activeElement: null,
    documentElement: {
      setAttribute(k, v) { docElAttrs.set(k, v); },
      getAttribute(k) { return docElAttrs.get(k) ?? null; },
    },
    getElementById(id) { return elements.get(id) || null; },
  },
  window: {
    __OMI_CONFIG__: {
      authDisabled: false,
      firebaseConfig: { apiKey: "test-api-key" },
    },
    localStorage: {
      getItem(k) { return storage.has(k) ? storage.get(k) : null; },
      setItem(k, v) { storage.set(k, String(v)); },
    },
    location: { pathname: "/" },
    history: { pushState() {} },
    addEventListener() {},
  },
  navigator: { clipboard: { writeText: async () => {} } },
};

vm.createContext(sandbox);
vm.runInContext(` + "`" + escapedScript + "`" + ` + ` + "`" + `
  globalThis.__test = { signInWithGoogle };
` + "`" + `, sandbox);

(async () => {
  const initialHtml = elements.get("app-view").innerHTML;
  assert.ok(
    initialHtml.includes("Firebase SDK failed to load. Check your network connection and reload."),
    "boot with authDisabled=false and undefined firebase must show network error banner"
  );

  // Clear app-view to verify signInWithGoogle() re-renders the guarded error banner without throwing.
  elements.get("app-view").innerHTML = "";
  await sandbox.__test.signInWithGoogle();

  const afterClickHtml = elements.get("app-view").innerHTML;
  assert.ok(
    afterClickHtml.includes("Firebase SDK failed to load. Check your network connection and reload."),
    "signInWithGoogle() must guard missing firebase and render network error banner"
  );
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, script)
}

func TestTurnCardSiblingControlsAndAccessibility(t *testing.T) {
	inlineScript := extractInlineScript(t)
	harness := buildDomHarnessPrefix(inlineScript) + `
(async () => {
  const detail = {
    Session: {
      id: "turn-a11y-1",
      title: "Product Roadmap Sync",
      status: "completed",
      has_audio: false,
      user_speaker_id: 0,
      speaker_labels: { "0": 'Alice "Lead" <PM>' },
    },
    segments: [
      {
        speaker_id: 0,
        speaker: 'Alice "Lead" <PM>',
        is_user: true,
        start: 0.0,
        end: 14.2,
        text: "Let us review the Q1 priorities.",
      },
      {
        speaker_id: 1,
        speaker: "Speaker 2",
        is_user: false,
        start: 14.5,
        end: 29.8,
        text: "Sounds good.",
      },
    ],
  };

  const ctx = createDomSpaContext({
    sessions: [{ id: "turn-a11y-1", title: "Product Roadmap Sync", status: "completed" }],
    details: { "turn-a11y-1": detail },
  });

  await ctx.spa.renderSessionDetail("turn-a11y-1", false, { moveFocus: true });

  const main = ctx.document.getElementById("app-view");
  assert.ok(!main.innerHTML.includes('<lustrous-pressable class="turn-card"'), "turn-card must not use lustrous-pressable");
  assert.ok(main.innerHTML.includes('<lustrous-box class="turn-card"'), "turn-card must use lustrous-box");

  const cards = main.querySelectorAll(".turn-card");
  assert.equal(cards.length, 2, "expected 2 turn cards");
  for (const card of cards) {
    assert.equal(card.tagName, "LUSTROUS-BOX");
  }

  // First turn: escaped quotes & angle brackets in aria-label, plus sibling play button
  const speakerBtn0 = cards[0].querySelector(".turn-speaker-btn");
  const playBtn0 = cards[0].querySelector(".turn-play-btn");
  assert.ok(speakerBtn0, "expected .turn-speaker-btn in turn 0");
  assert.ok(playBtn0, "expected .turn-play-btn in turn 0");
  assert.equal(speakerBtn0.tagName, "BUTTON");
  assert.equal(playBtn0.tagName, "BUTTON");
  assert.equal(speakerBtn0.parentElement, playBtn0.parentElement, "speaker and play buttons must be siblings");
  assert.equal(
    speakerBtn0.getAttribute("aria-label"),
    "Alice &quot;Lead&quot; &lt;PM&gt; (Me), rename speaker",
    "speaker button aria-label must HTML-escape quotes and angle brackets"
  );
  assert.equal(playBtn0.getAttribute("aria-label"), "Play 0.0s – 14.2s");
  assert.ok(
    main.innerHTML.includes("<span>0.0s – 14.2s</span>"),
    "expected visible timestamp label 0.0s – 14.2s inside .turn-play-btn"
  );
  assert.ok(
    playBtn0.getAttribute("aria-label").includes("0.0s – 14.2s"),
    "WCAG 2.5.3 Label in Name: .turn-play-btn aria-label must contain exact visible text"
  );
  assert.equal(playBtn0.getAttribute("data-start"), "0");

  // Second turn
  const speakerBtn1 = cards[1].querySelector(".turn-speaker-btn");
  const playBtn1 = cards[1].querySelector(".turn-play-btn");
  assert.equal(speakerBtn1.getAttribute("aria-label"), "Speaker 2, rename speaker");
  assert.equal(playBtn1.getAttribute("aria-label"), "Play 14.5s – 29.8s");
  assert.ok(
    playBtn1.getAttribute("aria-label").includes("14.5s – 29.8s"),
    "WCAG 2.5.3 Label in Name: second .turn-play-btn aria-label must contain exact visible text"
  );

  // Clicking play button when session has no audio is a safe no-op
  playBtn0.dispatchEvent("click", {});

  // Dynamic speaker rename + (Me) swap updates both badge text and aria-label
  ctx.spa.applyUpdatedSpeakerDetail({
    Session: {
      ...detail.Session,
      user_speaker_id: 1,
      speaker_labels: { "0": "Alice", "1": "Bob" },
    },
    segments: [
      { ...detail.segments[0], speaker: "Alice", is_user: false },
      { ...detail.segments[1], speaker: "Bob", is_user: true },
    ],
  });

  assert.equal(cards[0].querySelector(".turn-speaker-badge").textContent, "Alice");
  assert.equal(speakerBtn0.getAttribute("aria-label"), "Alice, rename speaker");
  assert.equal(cards[1].querySelector(".turn-speaker-badge").textContent, "Bob (Me)");
  assert.equal(speakerBtn1.getAttribute("aria-label"), "Bob (Me), rename speaker");
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, harness)
}

func TestCodeSnippetReflowConstraints(t *testing.T) {
	cssBytes, err := fs.ReadFile(AssetsFS(""), "app.css")
	if err != nil {
		t.Fatalf("fs.ReadFile(AssetsFS(\"\"), \"app.css\") error = %v", err)
	}
	css := string(cssBytes)

	start := strings.Index(css, ".code-snippet {")
	if start == -1 {
		t.Fatalf("app.css missing .code-snippet rule")
	}
	end := strings.Index(css[start:], "}")
	if end == -1 {
		t.Fatalf("app.css .code-snippet rule missing closing brace")
	}
	rule := css[start : start+end+1]

	for _, decl := range []string{
		"width: 100%;",
		"max-width: 100%;",
		"min-width: 0;",
		"overflow-x: auto;",
	} {
		if !strings.Contains(rule, decl) {
			t.Errorf(".code-snippet rule missing %q:\n%s", decl, rule)
		}
	}
}

func TestSpeakerInputContrastAndLabels(t *testing.T) {
	cssBytes, err := os.ReadFile("assets/app.css")
	if err != nil {
		t.Fatalf("os.ReadFile(assets/app.css) error = %v", err)
	}
	css := string(cssBytes)

	inputRuleIdx := strings.Index(css, ".speaker-name-input {")
	if inputRuleIdx == -1 {
		t.Fatalf("assets/app.css missing .speaker-name-input rule")
	}
	inputRuleEnd := strings.Index(css[inputRuleIdx:], "}")
	if inputRuleEnd == -1 {
		t.Fatalf("assets/app.css missing closing brace for .speaker-name-input rule")
	}
	inputRule := css[inputRuleIdx : inputRuleIdx+inputRuleEnd+1]
	if strings.Contains(inputRule, "--lustrous-color-outline-variant") {
		t.Errorf(".speaker-name-input must not use low-contrast --lustrous-color-outline-variant:\n%s", inputRule)
	}
	if !strings.Contains(inputRule, "border: 1px solid var(--lustrous-color-outline, #8496ae);") {
		t.Errorf(".speaker-name-input must use --lustrous-color-outline for borders:\n%s", inputRule)
	}

	placeholderIdx := strings.Index(css, ".speaker-name-input::placeholder {")
	if placeholderIdx == -1 {
		t.Fatalf("assets/app.css missing .speaker-name-input::placeholder rule")
	}
	placeholderEnd := strings.Index(css[placeholderIdx:], "}")
	if placeholderEnd == -1 {
		t.Fatalf("assets/app.css missing closing brace for .speaker-name-input::placeholder rule")
	}
	placeholderRule := css[placeholderIdx : placeholderIdx+placeholderEnd+1]
	for _, want := range []string{
		"color: var(--lustrous-color-on-surface-variant, #9aa9be);",
		"opacity: 1;",
	} {
		if !strings.Contains(placeholderRule, want) {
			t.Errorf(".speaker-name-input::placeholder missing %q:\n%s", want, placeholderRule)
		}
	}

	labelIdx := strings.Index(css, ".speaker-name-label {")
	if labelIdx == -1 {
		t.Fatalf("assets/app.css missing .speaker-name-label rule")
	}
	labelEnd := strings.Index(css[labelIdx:], "}")
	if labelEnd == -1 {
		t.Fatalf("assets/app.css missing closing brace for .speaker-name-label rule")
	}
	labelRule := css[labelIdx : labelIdx+labelEnd+1]
	for _, want := range []string{
		"color: var(--lustrous-color-on-surface-variant, #9aa9be);",
		"font-size: 0.84rem;",
		"font-weight: 500;",
	} {
		if !strings.Contains(labelRule, want) {
			t.Errorf(".speaker-name-label missing %q:\n%s", want, labelRule)
		}
	}

	inlineScript := extractInlineScript(t)
	harness := buildHarnessPrefix(inlineScript) + `
const ctx = createSpaContext();
const rosterContainer = makeMockElement("speaker-roster-container");
ctx.elements.set("speaker-roster-container", rosterContainer);

const session = {
  id: "sess-turns-3",
  title: "Product Design Review",
  status: "completed",
  speaker_labels: {},
};
const segments = [
  { speaker_id: 0, speaker: "Speaker 1", start: 0, end: 12, text: "Hello." },
  { speaker_id: 1, speaker: "Speaker 2", start: 13, end: 29, text: "World." },
  { speaker_id: 2, speaker: "Speaker 3", start: 30, end: 46, text: "Review." },
];

ctx.spa.renderSpeakerRosterPanel(session, segments, false);
const html = rosterContainer.innerHTML;

for (const [sid, defaultName] of [[0, "Speaker 1"], [1, "Speaker 2"], [2, "Speaker 3"]]) {
  const inputId = "speaker-name-input-" + sid;
  const wantLabel = '<label class="speaker-name-label" for="' + inputId + '">Name</label>';
  const wantInputPrefix = '<input type="text" id="' + inputId + '" class="speaker-name-input" data-speaker-input="' + sid + '" ';
  const wantAria = 'aria-label="Name for ' + defaultName + '"';

  const labelPos = html.indexOf(wantLabel);
  const inputPos = html.indexOf(wantInputPrefix);
  assert.notEqual(labelPos, -1, "missing explicit label for speaker " + sid);
  assert.notEqual(inputPos, -1, "missing input with stable id for speaker " + sid);
  assert.equal(labelPos + wantLabel.length, inputPos, "label must immediately precede input for speaker " + sid);
  assert.ok(html.includes(wantAria), "input must preserve aria-label for " + defaultName);
}
`
	runNodeScript(t, harness)
}

func TestSessionCardHeaderAndBadgeRowsWrap(t *testing.T) {
	inlineScript := extractInlineScript(t)
	harness := buildDomHarnessPrefix(inlineScript) + `
(async () => {
  const sessions = [
    {
      id: "dup-smart-1",
      title: "Architecture Design Review",
      status: "completed",
      transcription_mode: "smart",
      has_smart_transcript: true,
      started_at: "2026-06-01T09:00:00Z",
      duration_seconds: 180,
      audio_sha256: "same-audio-hash",
    },
    {
      id: "dup-smart-2",
      title: "Architecture Design Review Copy",
      status: "completed",
      transcription_mode: "smart",
      has_smart_transcript: true,
      started_at: "2026-06-01T09:00:05Z",
      duration_seconds: 180,
      audio_sha256: "same-audio-hash",
    },
  ];

  const ctx = createDomSpaContext({ sessions });
  await ctx.spa.renderSessionList(false);

  const cardsEl = ctx.document.getElementById("sessions-cards");
  const card = cardsEl.querySelector('.session-card[data-session-id="dup-smart-1"]');
  assert.ok(card, "expected duplicate Smart session card");

  const cardBody = card.children[0];
  assert.ok(cardBody && cardBody.tagName === "LUSTROUS-FLEX", "expected outer column lustrous-flex");

  const headerRow = cardBody.children[0];
  assert.ok(headerRow && headerRow.tagName === "LUSTROUS-FLEX", "expected header lustrous-flex");
  assert.equal(headerRow.getAttribute("wrap"), "wrap", "session card header row must set wrap=\"wrap\"");

  const badgeRow = headerRow.children[1];
  assert.ok(badgeRow && badgeRow.tagName === "LUSTROUS-FLEX", "expected nested badge lustrous-flex");
  assert.equal(badgeRow.getAttribute("wrap"), "wrap", "session card badge row must set wrap=\"wrap\"");

  const badges = badgeRow.querySelectorAll("lustrous-badge");
  assert.equal(badges.length, 3, "duplicate Smart session card must render 3 badges");
  assert.equal(badges[0].getAttribute("tone"), "warning", "first badge should be DUPLICATE warning badge");
  assert.equal(badges[1].getAttribute("tone"), "cobalt", "second badge should be SMART cobalt badge");
  assert.equal(badges[2].getAttribute("tone"), "positive", "third badge should be COMPLETED positive badge");

  assert.ok(cardsEl.innerHTML.includes(">DUPLICATE</lustrous-badge>"), "expected DUPLICATE badge text");
  assert.ok(cardsEl.innerHTML.includes(">SMART</lustrous-badge>"), "expected SMART badge text");
  assert.ok(cardsEl.innerHTML.includes(">COMPLETED</lustrous-badge>"), "expected COMPLETED badge text");
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, harness)
}

func TestAccessibleLabelsDialogAudioAndCompareButtons(t *testing.T) {
	tmpl, err := ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates() error = %v", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, WebConfig{AuthDisabled: true}); err != nil {
		t.Fatalf("tmpl.Execute() error = %v", err)
	}
	html := buf.String()
	if !strings.Contains(html, `<dialog id="dup-compare-dialog" class="dup-dialog" aria-labelledby="dup-dialog-title">`) {
		t.Fatalf("rendered SPA HTML missing aria-labelledby=\"dup-dialog-title\" on #dup-compare-dialog")
	}

	inlineScript := extractInlineScript(t)
	harness := buildDomHarnessPrefix(inlineScript) + `
(async () => {
  // 1. Compare buttons (.compare-dup-btn) have pair-specific aria-label starting with "Compare & Resolve"
  const sessions = [
    {
      id: "s-special-a",
      title: 'Q&A <"Alpha">',
      status: "completed",
      started_at: "2026-06-01T09:00:00Z",
      duration_seconds: 120,
      audio_sha256: "hash-pair-1",
    },
    {
      id: "s-special-b",
      title: "Team's Sync",
      status: "completed",
      started_at: "2026-06-01T09:00:05Z",
      duration_seconds: 115,
      audio_sha256: "hash-pair-1",
    },
    {
      id: "s-untitled-a",
      title: "   ",
      status: "completed",
      started_at: "2026-06-01T11:00:00Z",
      duration_seconds: 60,
      audio_sha256: "hash-pair-2",
    },
    {
      id: "s-untitled-b",
      title: "",
      status: "completed",
      started_at: "2026-06-01T11:00:05Z",
      duration_seconds: 65,
      audio_sha256: "hash-pair-2",
    },
  ];

  const ctx = createDomSpaContext({ sessions });
  await ctx.spa.renderSessionList(false);

  const banner = ctx.document.getElementById("duplicates-banner");
  const compareBtns = banner.querySelectorAll(".compare-dup-btn");
  assert.equal(compareBtns.length, 2, "expected 2 compare buttons for 2 duplicate pairs");
  assert.equal(
    compareBtns[0].getAttribute("aria-label"),
    "Compare &amp; Resolve: Q&amp;A &lt;&quot;Alpha&quot;&gt; and Team&#039;s Sync",
    "compare button must escape special characters and start with Compare & Resolve"
  );
  assert.equal(
    compareBtns[1].getAttribute("aria-label"),
    "Compare &amp; Resolve: s-untitled-a and s-untitled-b",
    "compare button must fall back to session id when title is empty/whitespace"
  );
  assert.notEqual(
    compareBtns[0].getAttribute("aria-label"),
    compareBtns[1].getAttribute("aria-label"),
    "compare buttons for different pairs must have distinct aria-label values"
  );

  // 2. #dup-compare-dialog renders #dup-dialog-title and working #dup-close-btn in loading, error, and loaded states
  const dialog = ctx.document.getElementById("dup-compare-dialog");
  const content = ctx.document.getElementById("dup-dialog-content");

  let resolvePendingFetch;
  const pendingPromise = new Promise((resolve) => {
    resolvePendingFetch = resolve;
  });
  ctx.setFetchImpl(async () => pendingPromise);

  const loadingRun = ctx.spa.openDuplicateCompareModal("s-special-a", "s-special-b", "Exact duplicate audio");
  assert.equal(dialog.open, true, "dialog should open immediately in loading state");
  assert.ok(
    content.querySelector("#dup-dialog-title"),
    "loading state must render #dup-dialog-title so aria-labelledby resolves"
  );
  assert.ok(
    content.innerHTML.includes('id="dup-dialog-title"'),
    "loading state HTML must contain #dup-dialog-title"
  );
  const loadingCloseBtn = content.querySelector("#dup-close-btn");
  assert.ok(loadingCloseBtn, "loading state must render #dup-close-btn");
  loadingCloseBtn.dispatchEvent("click");
  assert.equal(dialog.open, false, "clicking #dup-close-btn in loading state must close dialog");

  // Unblock loading promise so it settles cleanly
  resolvePendingFetch({
    ok: true,
    status: 200,
    json: async () => ({
      id: "s-special-a",
      title: "Same Title",
      status: "completed",
      duration_seconds: 100,
      has_audio: true,
      segments: [],
    }),
  });
  await loadingRun;

  // Error state
  ctx.setFetchImpl(async () => ({ ok: false, status: 500, json: async () => ({}) }));
  await ctx.spa.openDuplicateCompareModal("s-special-a", "s-special-b", "Exact duplicate audio");
  assert.equal(dialog.open, true, "dialog should remain open in error state");
  assert.ok(
    content.querySelector("#dup-dialog-title"),
    "error state must render #dup-dialog-title so aria-labelledby resolves"
  );
  const errorCloseBtns = content.querySelectorAll("#dup-close-btn");
  assert.equal(errorCloseBtns.length, 1, "error state must render exactly one #dup-close-btn");
  errorCloseBtns[0].dispatchEvent("click");
  assert.equal(dialog.open, false, "clicking #dup-close-btn in error state must close dialog");

  // Loaded state with identical titles + special characters
  const identicalA = {
    id: "dup-1",
    title: 'Design & "Review"',
    status: "completed",
    duration_seconds: 120,
    has_audio: true,
    segments: [],
  };
  const identicalB = {
    id: "dup-2",
    title: 'Design & "Review"',
    status: "completed",
    duration_seconds: 118,
    has_audio: true,
    segments: [],
  };
  ctx.setFetchImpl(async (url) => {
    if (url === "/api/sessions/dup-1") return { ok: true, status: 200, json: async () => identicalA };
    if (url === "/api/sessions/dup-2") return { ok: true, status: 200, json: async () => identicalB };
    return { ok: true, status: 200, json: async () => [] };
  });
  await ctx.spa.openDuplicateCompareModal("dup-1", "dup-2", "Overlapping recording window");
  assert.ok(content.querySelector("#dup-dialog-title"), "loaded state must render #dup-dialog-title");
  const audioA = content.querySelector("#dup-audio-a");
  const audioB = content.querySelector("#dup-audio-b");
  assert.ok(audioA && audioB, "loaded state must render both #dup-audio-a and #dup-audio-b");
  assert.equal(
    audioA.getAttribute("aria-label"),
    "Recording A audio: Design &amp; &quot;Review&quot;",
    "#dup-audio-a must include Recording A prefix and escaped title"
  );
  assert.equal(
    audioB.getAttribute("aria-label"),
    "Recording B audio: Design &amp; &quot;Review&quot;",
    "#dup-audio-b must include Recording B prefix and escaped title"
  );
  assert.notEqual(
    audioA.getAttribute("aria-label"),
    audioB.getAttribute("aria-label"),
    "modal audio players must remain distinguishable even when recording titles are identical"
  );

  // Loaded state with missing titles falls back to Untitled Conversation
  ctx.setFetchImpl(async (url) => {
    if (url === "/api/sessions/u-1") return { ok: true, status: 200, json: async () => ({ id: "u-1", title: "", status: "completed", duration_seconds: 30, has_audio: true, segments: [] }) };
    if (url === "/api/sessions/u-2") return { ok: true, status: 200, json: async () => ({ id: "u-2", title: "  ", status: "completed", duration_seconds: 30, has_audio: true, segments: [] }) };
    return { ok: true, status: 200, json: async () => [] };
  });
  await ctx.spa.openDuplicateCompareModal("u-1", "u-2", "Exact duplicate audio");
  assert.equal(
    content.querySelector("#dup-audio-a").getAttribute("aria-label"),
    "Recording A audio: Untitled Conversation"
  );
  assert.equal(
    content.querySelector("#dup-audio-b").getAttribute("aria-label"),
    "Recording B audio: Untitled Conversation"
  );

  // 3. #session-audio-player in session detail view has escaped aria-label with fallback
  ctx.setFetchImpl(async (url) => {
    if (url === "/api/sessions/detail-1") {
      return {
        ok: true,
        status: 200,
        json: async () => ({
          id: "detail-1",
          title: 'Sync & <"Launch">',
          status: "completed",
          duration_seconds: 90,
          has_audio: true,
          segments: [],
        }),
      };
    }
    if (url === "/api/sessions/detail-empty") {
      return {
        ok: true,
        status: 200,
        json: async () => ({
          id: "detail-empty",
          title: "   ",
          status: "completed",
          duration_seconds: 45,
          has_audio: true,
          segments: [],
        }),
      };
    }
    return { ok: true, status: 200, json: async () => [] };
  });

  await ctx.spa.renderSessionDetail("detail-1", false);
  const player1 = ctx.document.getElementById("session-audio-player");
  assert.ok(player1, "expected #session-audio-player on session detail view");
  assert.equal(
    player1.getAttribute("aria-label"),
    "Session recording audio: Sync &amp; &lt;&quot;Launch&quot;&gt;",
    "#session-audio-player must escape special characters in aria-label"
  );

  await ctx.spa.renderSessionDetail("detail-empty", false);
  const player2 = ctx.document.getElementById("session-audio-player");
  assert.ok(player2, "expected #session-audio-player when title is empty");
  assert.equal(
    player2.getAttribute("aria-label"),
    "Session recording audio: Conversation Session",
    "#session-audio-player must fall back to Conversation Session when title is empty"
  );
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, harness)
}

func TestStaticHandlerETagAndConditionalRequests(t *testing.T) {
	handler := StaticHandler()

	// 1. Embedded unversioned SPA assets (/app.js, /app.css) emit strong quoted SHA-256 ETags
	//    and support exact, weak (W/), comma-separated, and wildcard (*) If-None-Match 304s.
	for _, asset := range []string{"app.js", "app.css"} {
		raw, err := fs.ReadFile(AssetsFS(""), asset)
		if err != nil {
			t.Fatalf("fs.ReadFile(AssetsFS(\"\"), %q) error = %v", asset, err)
		}
		sum := sha256.Sum256(raw)
		wantETag := fmt.Sprintf(`"%x"`, sum)

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/"+asset, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /%s status = %d, want %d", asset, rec.Code, http.StatusOK)
		}
		if got := rec.Header().Get("ETag"); got != wantETag {
			t.Errorf("GET /%s ETag = %q, want %q", asset, got, wantETag)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
			t.Errorf("GET /%s Cache-Control = %q, want %q", asset, got, "no-cache")
		}

		// Matching If-None-Match cases must return 304 Not Modified with empty body + ETag + Cache-Control.
		matchingHeaders := []struct {
			name   string
			method string
			val    string
		}{
			{"exact_get", http.MethodGet, wantETag},
			{"exact_head", http.MethodHead, wantETag},
			{"weak_prefix", http.MethodGet, "W/" + wantETag},
			{"comma_list", http.MethodGet, `"stale-1", W/` + wantETag + `, "stale-2"`},
			{"wildcard", http.MethodGet, "*"},
		}
		for _, tc := range matchingHeaders {
			t.Run(asset+"/"+tc.name, func(t *testing.T) {
				req := httptest.NewRequest(tc.method, "/"+asset, nil)
				req.Header.Set("If-None-Match", tc.val)
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)
				if rec.Code != http.StatusNotModified {
					t.Errorf("%s /%s If-None-Match=%q status = %d, want %d", tc.method, asset, tc.val, rec.Code, http.StatusNotModified)
				}
				if rec.Body.Len() != 0 {
					t.Errorf("%s /%s 304 body len = %d, want 0", tc.method, asset, rec.Body.Len())
				}
				if got := rec.Header().Get("ETag"); got != wantETag {
					t.Errorf("%s /%s 304 ETag = %q, want %q", tc.method, asset, got, wantETag)
				}
				if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
					t.Errorf("%s /%s 304 Cache-Control = %q, want %q", tc.method, asset, got, "no-cache")
				}
			})
		}

		// Non-matching If-None-Match must return 200 OK with full body and current ETag.
		mismatchReq := httptest.NewRequest(http.MethodGet, "/"+asset, nil)
		mismatchReq.Header.Set("If-None-Match", `"deadbeef"`)
		mismatchRec := httptest.NewRecorder()
		handler.ServeHTTP(mismatchRec, mismatchReq)
		if mismatchRec.Code != http.StatusOK {
			t.Errorf("GET /%s mismatched If-None-Match status = %d, want %d", asset, mismatchRec.Code, http.StatusOK)
		}
		if !bytes.Equal(mismatchRec.Body.Bytes(), raw) {
			t.Errorf("GET /%s mismatched If-None-Match body mismatch", asset)
		}
		if got := mismatchRec.Header().Get("ETag"); got != wantETag {
			t.Errorf("GET /%s mismatched If-None-Match ETag = %q, want %q", asset, got, wantETag)
		}
	}

	// 2. Versioned vendored bundle retains immutable caching; .html and missing paths return 404 with no ETag.
	bundleRec := httptest.NewRecorder()
	handler.ServeHTTP(bundleRec, httptest.NewRequest(http.MethodGet, "/lustrous-lit-0.8.0.bundle.js", nil))
	if bundleRec.Code != http.StatusOK {
		t.Fatalf("GET /lustrous-lit-0.8.0.bundle.js status = %d, want %d", bundleRec.Code, http.StatusOK)
	}
	if got := bundleRec.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Errorf("bundle Cache-Control = %q, want immutable", got)
	}

	for _, blocked := range []string{"/index.html", "/missing.js", "/"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, blocked, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want %d", blocked, rec.Code, http.StatusNotFound)
		}
		if got := rec.Header().Get("ETag"); got != "" {
			t.Errorf("GET %s ETag = %q, want empty", blocked, got)
		}
		if got := rec.Header().Get("Cache-Control"); got != "" {
			t.Errorf("GET %s Cache-Control = %q, want empty", blocked, got)
		}
	}

	// 3. WEB_DEV_DIR dev mode serves Cache-Control: no-store with NO ETag and never returns 304.
	devDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(devDir, "app.js"), []byte(`console.log("dev");`), 0o600); err != nil {
		t.Fatalf("WriteFile(dev app.js) error = %v", err)
	}
	devHandler := StaticHandlerWithDevDir(devDir)
	devReq := httptest.NewRequest(http.MethodGet, "/app.js", nil)
	devReq.Header.Set("If-None-Match", "*")
	devRec := httptest.NewRecorder()
	devHandler.ServeHTTP(devRec, devReq)
	if devRec.Code != http.StatusOK {
		t.Errorf("dev GET /app.js with If-None-Match=* status = %d, want %d", devRec.Code, http.StatusOK)
	}
	if got := devRec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("dev GET /app.js Cache-Control = %q, want %q", got, "no-store")
	}
	if got := devRec.Header().Get("ETag"); got != "" {
		t.Errorf("dev GET /app.js ETag = %q, want empty", got)
	}
}

func TestDeferredAudioLoadFocusPreservation(t *testing.T) {
	inlineScript := extractInlineScript(t)
	harness := buildDomHarnessPrefix(inlineScript) + `
(async () => {
  const flush = () => new Promise((r) => setImmediate(r));

  const sessA = {
    Session: {
      id: "focus-sess-1",
      title: "Focus Preservation Sync",
      status: "completed",
      has_audio: true,
      audio_bytes: 1024 * 1024,
      duration_seconds: 32,
    },
    segments: [
      { speaker_id: 0, speaker: "Host", start: 0, end: 5.0, text: "Hello." },
    ],
  };

  const dupSameA = {
    id: "dup-same-a",
    title: "Same Take A",
    status: "completed",
    duration_seconds: 60,
    audio_bytes: 1920044,
    audio_sha256: "identical-hash-xyz",
    has_audio: true,
    segments: [{ speaker: "Speaker 1", text: "Hi" }],
  };
  const dupSameB = {
    id: "dup-same-b",
    title: "Same Take B",
    status: "completed",
    duration_seconds: 60,
    audio_bytes: 1920044,
    audio_sha256: "identical-hash-xyz",
    has_audio: true,
    segments: [{ speaker: "Speaker 1", text: "Hi" }],
  };
  const dupDiffB = {
    ...dupSameB,
    id: "dup-diff-b",
    audio_sha256: "other-hash-999",
  };

  const ctx = createDomSpaContext({
    sessions: [],
    details: { "focus-sess-1": sessA },
  });

  // 0. Sanity-check mock DOM harness: setting native disabled on a focused button MUST blur to document.body
  //    (ensuring regression tests genuinely catch native disabled focus loss).
  await ctx.spa.renderSessionDetail("focus-sess-1", false);
  const probeBtn = ctx.document.getElementById("load-audio-btn");
  probeBtn.focus();
  assert.equal(ctx.document.activeElement, probeBtn);
  probeBtn.disabled = true;
  assert.equal(ctx.document.activeElement, ctx.document.body, "mock DOM must blur activeElement when native disabled is set");
  probeBtn.disabled = false;

  let audioBehavior = null;
  let audioFetchCount = 0;

  ctx.setFetchImpl(async (url, options = {}) => {
    if (url === "/api/sessions/dup-same-a") return { ok: true, status: 200, json: async () => dupSameA };
    if (url === "/api/sessions/dup-same-b") return { ok: true, status: 200, json: async () => dupSameB };
    if (url === "/api/sessions/dup-diff-b") return { ok: true, status: 200, json: async () => dupDiffB };
    if (url === "/api/sessions/focus-sess-1") return { ok: true, status: 200, json: async () => sessA };
    if (url.endsWith("/audio")) {
      audioFetchCount += 1;
      return audioBehavior(url, options);
    }
    return { ok: true, status: 200, json: async () => [] };
  });

  // 1. Session detail: clicking #load-audio-btn sets aria-disabled="true" + aria-busy="true" (NOT native disabled),
  //    preserves focus while in-flight, blocks re-entry clicks, and moves focus to <audio> on completion.
  let resolveAudio = null;
  audioBehavior = () => new Promise((resolve) => { resolveAudio = resolve; });
  audioFetchCount = 0;

  await ctx.spa.renderSessionDetail("focus-sess-1", false);
  const loadBtn1 = ctx.document.getElementById("load-audio-btn");
  loadBtn1.focus();
  assert.equal(ctx.document.activeElement, loadBtn1);

  loadBtn1.dispatchEvent("click", {});
  await flush();

  assert.equal(audioFetchCount, 1, "expected 1 audio fetch");
  assert.equal(loadBtn1.disabled, false, "#load-audio-btn must NOT use native disabled during fetch");
  assert.equal(loadBtn1.getAttribute("disabled"), null, "#load-audio-btn must NOT have disabled attribute");
  assert.equal(loadBtn1.getAttribute("aria-disabled"), "true", "#load-audio-btn must set aria-disabled=\"true\" while loading");
  assert.equal(loadBtn1.getAttribute("aria-busy"), "true", "#load-audio-btn must set aria-busy=\"true\" while loading");
  assert.equal(ctx.document.activeElement, loadBtn1, "keyboard focus must remain on #load-audio-btn while fetch is in flight");

  // Re-entry click while aria-disabled/aria-busy must be ignored.
  loadBtn1.dispatchEvent("click", {});
  await flush();
  assert.equal(audioFetchCount, 1, "re-entry click while loading must not start a duplicate fetch");

  resolveAudio({ ok: true, status: 200, blob: async () => ({ size: 1024 * 1024 }) });
  await flush();
  await flush();

  const player1 = ctx.document.getElementById("session-audio-player");
  assert.equal(ctx.document.activeElement, player1, "focus must move to #session-audio-player when #load-audio-btn stayed focused");
  assert.equal(loadBtn1.getAttribute("aria-disabled"), null);
  assert.equal(loadBtn1.getAttribute("aria-busy"), null);

  // 2. Session detail tabbed-away case: if user tabs to #copy-transcript-btn while audio loads, do NOT yank focus.
  ctx.spa.navigate("/");
  await flush();
  await ctx.spa.renderSessionDetail("focus-sess-1", false);
  const loadBtn2 = ctx.document.getElementById("load-audio-btn");
  const copyBtn2 = ctx.document.getElementById("copy-transcript-btn");
  assert.ok(loadBtn2 && copyBtn2);
  loadBtn2.focus();
  loadBtn2.dispatchEvent("click", {});
  await flush();
  copyBtn2.focus();
  assert.equal(ctx.document.activeElement, copyBtn2);

  resolveAudio({ ok: true, status: 200, blob: async () => ({ size: 1024 * 1024 }) });
  await flush();
  await flush();
  assert.equal(ctx.document.activeElement, copyBtn2, "completion must NOT yank focus when user tabbed away");

  // 3. Session detail HTTP 404 (focus inside #audio-player-container): announces 404, hides container, moves focus cleanly to heading.
  ctx.spa.navigate("/");
  await flush();
  audioBehavior = async () => ({ ok: false, status: 404 });
  await ctx.spa.renderSessionDetail("focus-sess-1", false);
  const loadBtn404 = ctx.document.getElementById("load-audio-btn");
  loadBtn404.focus();
  loadBtn404.dispatchEvent("click", {});
  await flush();
  await flush();

  assert.equal(ctx.document.getElementById("audio-player-container").hidden, true, "404 must hide #audio-player-container");
  assert.match(
    ctx.document.getElementById("app-live-region").getAttribute("message") || "",
    /404/,
    "404 must call announceStatus on #app-live-region"
  );
  assert.notEqual(ctx.document.activeElement, ctx.document.body, "404 must not drop focus to document.body");
  assert.equal(ctx.document.activeElement.tagName, "LUSTROUS-TEXT");
  assert.equal(ctx.document.activeElement.getAttribute("heading"), "2", "404 must move focus to session heading");

  // 3b. Session detail HTTP 404 (tabbed away): hides container and announces, without yanking focus.
  ctx.spa.navigate("/");
  await flush();
  audioBehavior = () => new Promise((resolve) => { resolveAudio = resolve; });
  await ctx.spa.renderSessionDetail("focus-sess-1", false);
  const loadBtn404Tab = ctx.document.getElementById("load-audio-btn");
  const copyBtn404Tab = ctx.document.getElementById("copy-transcript-btn");
  loadBtn404Tab.focus();
  loadBtn404Tab.dispatchEvent("click", {});
  await flush();
  copyBtn404Tab.focus();
  resolveAudio({ ok: false, status: 404 });
  await flush();
  await flush();
  assert.equal(ctx.document.getElementById("audio-player-container").hidden, true);
  assert.equal(ctx.document.activeElement, copyBtn404Tab, "404 must not yank focus if user tabbed outside audio container");

  // 4. Session detail HTTP 500: clears aria-disabled & aria-busy, announces error, keeps focus on retry button.
  ctx.spa.navigate("/");
  await flush();
  audioBehavior = async () => ({ ok: false, status: 500 });
  await ctx.spa.renderSessionDetail("focus-sess-1", false);
  const loadBtn500 = ctx.document.getElementById("load-audio-btn");
  loadBtn500.focus();
  loadBtn500.dispatchEvent("click", {});
  await flush();
  await flush();

  assert.equal(loadBtn500.getAttribute("aria-disabled"), null, "500 must clear aria-disabled");
  assert.equal(loadBtn500.getAttribute("aria-busy"), null, "500 must clear aria-busy");
  assert.equal(ctx.document.activeElement, loadBtn500, "500 must keep focus on #load-audio-btn for retry");
  assert.equal(ctx.document.getElementById("app-live-region").getAttribute("message"), "Audio unavailable (HTTP 500)");

  // 5. Session detail network error: clears aria-disabled & aria-busy, announces error, keeps focus on retry button.
  audioBehavior = async () => { throw new TypeError("Failed to fetch"); };
  loadBtn500.dispatchEvent("click", {});
  await flush();
  await flush();

  assert.equal(loadBtn500.getAttribute("aria-disabled"), null, "network error must clear aria-disabled");
  assert.equal(loadBtn500.getAttribute("aria-busy"), null, "network error must clear aria-busy");
  assert.equal(ctx.document.activeElement, loadBtn500, "network error must keep focus on #load-audio-btn");
  assert.equal(ctx.document.getElementById("app-live-region").getAttribute("message"), "Audio stream error");

  // 6. Compare modal (sameHash): aria-disabled + aria-busy on both buttons, re-entry blocked, focus moves to #dup-audio-a.
  audioFetchCount = 0;
  audioBehavior = () => new Promise((resolve) => { resolveAudio = resolve; });
  await ctx.spa.openDuplicateCompareModal("dup-same-a", "dup-same-b", "Exact duplicate audio");
  const dupBtnA = ctx.document.getElementById("dup-load-audio-a");
  const dupBtnB = ctx.document.getElementById("dup-load-audio-b");
  dupBtnA.focus();
  dupBtnA.dispatchEvent("click", {});
  await flush();

  assert.equal(audioFetchCount, 1);
  assert.equal(dupBtnA.disabled, false);
  assert.equal(dupBtnB.disabled, false);
  assert.equal(dupBtnA.getAttribute("aria-disabled"), "true");
  assert.equal(dupBtnA.getAttribute("aria-busy"), "true");
  assert.equal(dupBtnB.getAttribute("aria-disabled"), "true");
  assert.equal(dupBtnB.getAttribute("aria-busy"), "true");
  assert.equal(ctx.document.activeElement, dupBtnA, "focus must stay on #dup-load-audio-a during sameHash fetch");

  // Clicking #dup-load-audio-b while sameHash fetch is in flight must be guarded.
  dupBtnB.dispatchEvent("click", {});
  await flush();
  assert.equal(audioFetchCount, 1, "sameHash sibling button click must be blocked while loading");

  resolveAudio({ ok: true, status: 200, blob: async () => ({ size: 1920044 }) });
  await flush();
  await flush();
  assert.equal(ctx.document.activeElement, ctx.document.getElementById("dup-audio-a"), "sameHash completion must move focus to #dup-audio-a");

  // 7. Compare modal (sameHash) tabbed-away to #dup-keep-a-btn: do NOT yank focus on completion.
  await ctx.spa.openDuplicateCompareModal("dup-same-a", "dup-same-b", "Exact duplicate audio");
  const dupBtnA2 = ctx.document.getElementById("dup-load-audio-a");
  const keepABtn = ctx.document.getElementById("dup-keep-a-btn");
  dupBtnA2.focus();
  dupBtnA2.dispatchEvent("click", {});
  await flush();
  keepABtn.focus();
  assert.equal(ctx.document.activeElement, keepABtn);

  resolveAudio({ ok: true, status: 200, blob: async () => ({ size: 1920044 }) });
  await flush();
  await flush();
  assert.equal(ctx.document.activeElement, keepABtn, "modal audio completion must NOT yank focus when user tabbed away");

  // 8. Compare modal (sameHash) user tabs to sibling #dup-load-audio-b while loading -> focus moves cleanly to #dup-audio-b.
  await ctx.spa.openDuplicateCompareModal("dup-same-a", "dup-same-b", "Exact duplicate audio");
  const dupBtnA3 = ctx.document.getElementById("dup-load-audio-a");
  const dupBtnB3 = ctx.document.getElementById("dup-load-audio-b");
  dupBtnA3.focus();
  dupBtnA3.dispatchEvent("click", {});
  await flush();
  dupBtnB3.focus();
  assert.equal(ctx.document.activeElement, dupBtnB3);

  resolveAudio({ ok: true, status: 200, blob: async () => ({ size: 1920044 }) });
  await flush();
  await flush();
  assert.equal(ctx.document.activeElement, ctx.document.getElementById("dup-audio-b"), "tabbing to #dup-load-audio-b during sameHash load must transfer focus to #dup-audio-b when hidden");

  // 9. Compare modal (non-sameHash) HTTP 500 & network error keep focus on respective retry buttons and announce status.
  await ctx.spa.openDuplicateCompareModal("dup-same-a", "dup-diff-b", "Overlapping recording window");
  const diffBtnA = ctx.document.getElementById("dup-load-audio-a");
  const diffBtnB = ctx.document.getElementById("dup-load-audio-b");

  audioBehavior = async () => ({ ok: false, status: 500 });
  diffBtnA.focus();
  diffBtnA.dispatchEvent("click", {});
  await flush();
  await flush();
  assert.equal(diffBtnA.getAttribute("aria-disabled"), null);
  assert.equal(diffBtnA.getAttribute("aria-busy"), null);
  assert.equal(ctx.document.activeElement, diffBtnA, "modal 500 must keep focus on #dup-load-audio-a");
  assert.equal(ctx.document.getElementById("dup-live-region").getAttribute("message"), "Recording A: Audio unavailable (HTTP 500)");

  audioBehavior = async () => { throw new TypeError("offline"); };
  diffBtnB.focus();
  diffBtnB.dispatchEvent("click", {});
  await flush();
  await flush();
  assert.equal(diffBtnB.getAttribute("aria-disabled"), null);
  assert.equal(diffBtnB.getAttribute("aria-busy"), null);
  assert.equal(ctx.document.activeElement, diffBtnB, "modal network error must keep focus on #dup-load-audio-b");
  assert.equal(ctx.document.getElementById("dup-live-region").getAttribute("message"), "Recording B: Audio load error");
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, harness)
}

func TestFormatSessionMarkdownAndExportActions(t *testing.T) {
	inlineScript := extractInlineScript(t)
	harness := buildDomHarnessPrefix(inlineScript) + `
(async () => {
  const flush = () => new Promise((r) => setImmediate(r));
  const ctx = createDomSpaContext();
  ctx.spa.setCaller({ uid: "viewer-1", email: "viewer@example.com", role: "member", is_admin: false, auth_disabled: false });

  // 1. Verbatim session with speaker_labels, user_speaker_id, summary, and shared owner
  const verbatimSession = {
    id: "sess_abc123",
    owner_uid: "owner-9",
    owner_email: "alice@example.com",
    title: "Q4 Roadmap & <Launch> \"v2\"\nFollow-up",
    started_at: "2026-06-01T15:30:00Z",
    duration_seconds: 95,
    transcription_mode: "verbatim",
    language: "en-US",
    status: "completed",
    summary: "Discussed Q4 milestones & owners.",
    speaker_labels: { "0": "Dr. O'Connor", "1": "Bob" },
    user_speaker_id: 1,
    segments: [
      { speaker_id: 0, speaker: "Speaker 1", start: 0, end: 14.4, text: "Let's review <Q4> & targets." },
      { speaker_id: 1, speaker: "Speaker 2", start: 14.8, end: 75.2, text: "Sounds good — ship it!" },
    ],
  };

  const md1 = ctx.spa.formatSessionMarkdown(verbatimSession);
  assert.ok(md1.startsWith('# Q4 Roadmap & <Launch> "v2" Follow-up\n\n'), "title should normalize newlines without HTML-escaping: " + md1);
  assert.ok(md1.includes("- **Date:** 2026-06-01T15:30:00Z\n"));
  assert.ok(md1.includes("- **Duration:** 1m 35s\n"));
  assert.ok(md1.includes("- **Mode:** Verbatim\n"));
  assert.ok(md1.includes("- **Language:** en-US\n"));
  assert.ok(md1.includes("- **Shared by:** alice@example.com\n"));
  assert.ok(md1.includes("## Summary\n\nDiscussed Q4 milestones & owners.\n"));
  assert.ok(!md1.includes("## Smart Transcript"));
  assert.ok(md1.includes("## Transcript\n\n**Dr. O'Connor** _(0:00 – 0:14)_: Let's review <Q4> & targets.\n"));
  assert.ok(md1.includes("**Bob (Me)** _(0:14 – 1:15)_: Sounds good — ship it!\n"));

  // Verify exposed window.__OMI_SPA__.formatSessionMarkdown matches
  assert.equal(ctx.window.__OMI_SPA__.formatSessionMarkdown(verbatimSession), md1);

  // 2. Smart mode session with missing summary
  ctx.spa.setCaller({ uid: "owner-9", email: "alice@example.com", role: "member", is_admin: false, auth_disabled: false });
  const smartSession = {
    id: "smart-77",
    owner_uid: "owner-9",
    owner_email: "alice@example.com",
    title: "   ",
    created_at: "2026-06-02T10:00:00Z",
    duration_seconds: 42,
    transcription_mode: "smart",
    status: "completed",
    summary: "   ",
    smart_transcript: "Clean corrected monologue with zero filler words.",
    segments: [],
  };
  const md2 = ctx.spa.formatSessionMarkdown(smartSession);
  assert.ok(md2.startsWith("# Untitled Conversation\n\n"));
  assert.ok(md2.includes("- **Mode:** Smart\n"));
  assert.ok(!md2.includes("- **Shared by:**"), "owner export must not include Shared by line");
  assert.ok(!md2.includes("## Summary"), "missing summary must omit ## Summary");
  assert.ok(md2.includes("## Smart Transcript\n\nClean corrected monologue with zero filler words.\n"));
  assert.ok(!md2.includes("## Transcript\n"), "empty segments must omit ## Transcript");

  // 3. Slugified filename safety
  assert.equal(ctx.spa.buildMarkdownFilename(verbatimSession), "q4-roadmap-launch-v2-follow-up-sess_abc123.md");
  assert.equal(ctx.spa.buildMarkdownFilename({ id: "../bad/id", title: "!!!" }), "conversation-badid.md");

  // 4. Copy Markdown & Download .md buttons on Session Detail
  ctx.setApiDetail("sess_abc123", {
    Session: verbatimSession,
    segments: verbatimSession.segments,
  });
  await ctx.spa.renderSessionDetail("sess_abc123", false);

  const copyMdBtn = ctx.document.getElementById("copy-markdown-btn");
  const dlMdBtn = ctx.document.getElementById("download-markdown-btn");
  assert.ok(copyMdBtn, "expected #copy-markdown-btn on completed session detail");
  assert.ok(dlMdBtn, "expected #download-markdown-btn on completed session detail");

  ctx.resetSnackCalls();
  copyMdBtn.dispatchEvent("click", {});
  await flush();
  assert.equal(ctx.getClipboardWrites().length, 1);
  assert.ok(ctx.getClipboardWrites()[0].includes("**Dr. O'Connor** _(0:00 – 0:14)_:"));
  assert.equal(ctx.getSnackCalls()[0].message, "Markdown copied to clipboard");
  assert.equal(ctx.getSnackCalls()[0].opts?.variant, "positive");

  // Copy Markdown clipboard failure -> error snackbar
  ctx.resetSnackCalls();
  ctx.setClipboardError(new Error("permission denied"));
  copyMdBtn.dispatchEvent("click", {});
  await flush();
  assert.equal(ctx.getSnackCalls()[0].message, "Failed to copy Markdown");
  assert.equal(ctx.getSnackCalls()[0].opts?.variant, "error");
  ctx.setClipboardError(null);

  // Download .md -> text/markdown;charset=utf-8 Blob, safe filename, revokeObjectURL called
  ctx.resetSnackCalls();
  dlMdBtn.dispatchEvent("click", {});
  const blobs = ctx.getCreatedBlobs();
  assert.equal(blobs.length, 1, "expected 1 Blob created for download");
  assert.equal(blobs[0].type, "text/markdown;charset=utf-8");
  assert.ok(blobs[0].textContent.includes("# Q4 Roadmap"));

  const downloads = ctx.getDownloadedAnchors();
  assert.equal(downloads.length, 1, "expected 1 anchor click for download");
  assert.equal(downloads[0].download, "q4-roadmap-launch-v2-follow-up-sess_abc123.md");
  assert.equal(ctx.getCreatedBlobUrls().length, 1);
  assert.deepEqual(ctx.getRevokedBlobUrls(), ctx.getCreatedBlobUrls(), "download object URL must be revoked immediately after click");
  assert.equal(ctx.getSnackCalls()[0].opts?.variant, "positive");
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, harness)
}

func TestShareSessionDialogAndCallerIdentity(t *testing.T) {
	// Verify rendered index.html contains #share-session-dialog with aria-labelledby
	tmpl, err := ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates() error = %v", err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, WebConfig{AuthDisabled: true}); err != nil {
		t.Fatalf("tmpl.Execute() error = %v", err)
	}
	html := buf.String()
	for _, want := range []string{
		`<dialog id="share-session-dialog" class="share-dialog" aria-labelledby="share-dialog-title">`,
		`<div id="share-dialog-content"></div>`,
		`<lustrous-live-region id="share-live-region" region-role="status"></lustrous-live-region>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("index.html missing %q", want)
		}
	}

	inlineScript := extractInlineScript(t)
	harness := buildDomHarnessPrefix(inlineScript) + `
(async () => {
  const flush = () => new Promise((r) => setImmediate(r));
  const ctx = createDomSpaContext();

  // 1. GET /api/me populates caller identity and ACL helpers
  ctx.setFetchImpl(async (url) => {
    if (url === "/api/me") {
      return {
        ok: true,
        status: 200,
        json: async () => ({
          uid: "owner-uid-1",
          email: "owner@example.com",
          role: "member",
          is_admin: false,
          auth_disabled: false,
        }),
      };
    }
    return { ok: true, status: 200, json: async () => ({}) };
  });
  const caller = await ctx.spa.fetchCurrentCaller();
  assert.equal(caller.uid, "owner-uid-1");
  assert.equal(caller.email, "owner@example.com");
  assert.equal(caller.is_admin, false);
  assert.equal(ctx.spa.canModifySession({ owner_uid: "owner-uid-1" }), true);
  assert.equal(ctx.spa.canModifySession({ owner_uid: "" }), true);
  assert.equal(ctx.spa.canModifySession({ owner_uid: "other-uid" }), false);
  assert.equal(ctx.spa.isSharedWithViewer({ owner_uid: "other-uid" }), true);
  assert.equal(ctx.spa.isSharedWithViewer({ owner_uid: "owner-uid-1" }), false);

  // Graceful fallback when /api/me fails (404)
  ctx.spa.setCaller(null);
  ctx.spa.setAuth({ uid: "fallback-uid", email: "fb@example.com", displayName: "Fallback" });
  ctx.setFetchImpl(async () => ({ ok: false, status: 404, text: async () => "not found" }));
  assert.equal(await ctx.spa.fetchCurrentCaller(), null);
  assert.equal(ctx.spa.canModifySession({ owner_uid: "fallback-uid" }), true);
  assert.equal(ctx.spa.canModifySession({ owner_uid: "someone-else" }), false);
  assert.equal(ctx.spa.canModifySession({ owner_uid: "" }), true);

  // 2. Owner Share UI flow: open dialog, validate, duplicate guard, PATCH add, PATCH remove, error, Escape close + focus restore
  ctx.spa.setCaller({ uid: "owner-uid-1", email: "owner@example.com", role: "member", is_admin: false, auth_disabled: false });
  const detailSession = {
    id: "share-sess-1",
    owner_uid: "owner-uid-1",
    owner_email: "owner@example.com",
    shared_with: ["existing@example.com"],
    title: "Architecture Review",
    status: "completed",
    has_audio: true,
  };
  const patchRequests = [];
  let patchFailStatus = null;

  ctx.setFetchImpl(async (url, opts = {}) => {
    if (url === "/api/sessions/share-sess-1") {
      return { ok: true, status: 200, json: async () => ({ Session: detailSession, segments: [] }) };
    }
    if (url === "/api/sessions/share-sess-1/sharing" && opts.method === "PATCH") {
      const body = JSON.parse(opts.body);
      patchRequests.push(body);
      if (patchFailStatus) {
        return { ok: false, status: patchFailStatus, text: async () => "invalid recipient in shared_with" };
      }
      detailSession.shared_with = body.shared_with;
      return { ok: true, status: 200, json: async () => ({ ...detailSession }) };
    }
    return { ok: true, status: 200, json: async () => [] };
  });

  await ctx.spa.renderSessionDetail("share-sess-1", false);
  const shareBtn = ctx.document.getElementById("share-session-btn");
  assert.ok(shareBtn, "owner must see #share-session-btn");
  shareBtn.focus();
  assert.equal(ctx.document.activeElement, shareBtn);

  shareBtn.dispatchEvent("click", {});
  const dialog = ctx.document.getElementById("share-session-dialog");
  assert.equal(dialog.open, true, "clicking Share must open #share-session-dialog");
  assert.equal(dialog.getAttribute("aria-labelledby"), "share-dialog-title");
  assert.equal(ctx.document.activeElement.id, "share-email-input", "opening Share dialog must move focus to #share-email-input");

  // Verify label and allowlist helper note
  const content = ctx.document.getElementById("share-dialog-content");
  const labelEl = content.querySelector('label[for="share-email-input"]');
  assert.ok(labelEl, "expected <label for=\"share-email-input\">");
  assert.ok(content.innerHTML.includes("make authorize EMAIL=..."), "expected allowlist helper note in Share dialog");

  // Verify existing recipient rendered via textContent with accessible Remove aria-label
  const emailSpans = content.querySelectorAll(".share-recipient-email");
  assert.equal(emailSpans.length, 1);
  assert.equal(emailSpans[0].textContent, "existing@example.com");
  const removeBtns = content.querySelectorAll(".share-remove-btn");
  assert.equal(removeBtns[0].getAttribute("aria-label"), "Remove existing@example.com from shared list");

  // Client-side invalid email rejected without API call
  const input = ctx.document.getElementById("share-email-input");
  const addBtn = ctx.document.getElementById("share-add-btn");
  input.value = "not-an-email";
  addBtn.dispatchEvent("click", {});
  assert.equal(patchRequests.length, 0, "invalid email must not call PATCH /sharing");
  assert.equal(ctx.document.getElementById("share-dialog-error-text").textContent, "Enter a valid email address.");

  // Duplicate email (mixed case + whitespace) rejected without API call
  input.value = "  EXISTING@Example.com ";
  addBtn.dispatchEvent("click", {});
  assert.equal(patchRequests.length, 0, "duplicate email must not call PATCH /sharing");
  assert.match(ctx.document.getElementById("share-dialog-error-text").textContent, /already in the shared list/);

  // Owner self-share rejected without API call
  input.value = "OWNER@example.com";
  addBtn.dispatchEvent("click", {});
  assert.equal(patchRequests.length, 0, "owner email must not call PATCH /sharing");

  // Valid new recipient triggers PATCH with trimmed lowercase email
  ctx.resetSnackCalls();
  input.value = "  Colleague@Example.COM  ";
  addBtn.dispatchEvent("click", {});
  await flush();
  await flush();

  assert.equal(patchRequests.length, 1);
  assert.deepEqual(patchRequests[0], { shared_with: ["existing@example.com", "colleague@example.com"] });
  const updatedEmails = ctx.document.getElementById("share-dialog-content").querySelectorAll(".share-recipient-email");
  assert.equal(updatedEmails.length, 2);
  assert.equal(updatedEmails[1].textContent, "colleague@example.com");
  assert.equal(ctx.document.getElementById("share-live-region").getAttribute("message"), "Shared with colleague@example.com");
  assert.equal(ctx.getSnackCalls()[0].message, "Shared with colleague@example.com");
  assert.equal(ctx.document.activeElement.id, "share-email-input", "focus should return to #share-email-input after add");

  // Remove first recipient triggers PATCH without it
  ctx.resetSnackCalls();
  const removeBtn0 = ctx.document.getElementById("share-dialog-content").querySelectorAll(".share-remove-btn")[0];
  removeBtn0.dispatchEvent("click", {});
  await flush();
  await flush();

  assert.equal(patchRequests.length, 2);
  assert.deepEqual(patchRequests[1], { shared_with: ["colleague@example.com"] });
  const afterRemove = ctx.document.getElementById("share-dialog-content").querySelectorAll(".share-recipient-email");
  assert.equal(afterRemove.length, 1);
  assert.equal(afterRemove[0].textContent, "colleague@example.com");
  assert.equal(ctx.getSnackCalls()[0].message, "Removed existing@example.com from shared list");

  // Server error renders inline error and keeps dialog open
  patchFailStatus = 400;
  const input2 = ctx.document.getElementById("share-email-input");
  input2.value = "bad-server@example.com";
  ctx.document.getElementById("share-add-btn").dispatchEvent("click", {});
  await flush();
  await flush();
  assert.equal(dialog.open, true, "dialog must stay open on PATCH error");
  assert.match(ctx.document.getElementById("share-dialog-error-text").textContent, /Failed to update sharing/);
  patchFailStatus = null;

  // Escape closes dialog and restores focus to #share-session-btn
  dialog.dispatchEvent("keydown", { key: "Escape", preventDefault() {} });
  assert.equal(dialog.open, false, "Escape must close #share-session-dialog");
  assert.equal(ctx.document.activeElement.id, "share-session-btn", "closing Share dialog must restore focus to #share-session-btn");
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, harness)
}

func TestReadOnlyViewerModeListAndDetail(t *testing.T) {
	inlineScript := extractInlineScript(t)
	harness := buildDomHarnessPrefix(inlineScript) + `
(async () => {
  const flush = () => new Promise((r) => setImmediate(r));
  const unsafeOwnerEmail = 'alice+<b>xss</b>@example.com';
  const sharedSessions = [
    {
      id: "shared-1",
      owner_uid: "owner-1",
      owner_email: unsafeOwnerEmail,
      shared_with: ["viewer@example.com"],
      title: "Shared Product Sync",
      status: "completed",
      started_at: "2026-06-01T09:00:00Z",
      duration_seconds: 120,
      audio_sha256: "dup-shared-hash",
      has_audio: true,
    },
    {
      id: "shared-2",
      owner_uid: "owner-1",
      owner_email: unsafeOwnerEmail,
      shared_with: ["viewer@example.com"],
      title: "Shared Product Sync Duplicate",
      status: "completed",
      started_at: "2026-06-01T09:00:03Z",
      duration_seconds: 120,
      audio_sha256: "dup-shared-hash",
      has_audio: true,
    },
  ];

  const ctx = createDomSpaContext({ sessions: sharedSessions });
  ctx.spa.setCaller({ uid: "viewer-2", email: "viewer@example.com", role: "member", is_admin: false, auth_disabled: false });

  // 1. Session List renders SHARED badge & safe textContent "Shared by ..." and hides duplicate resolve banner for read-only pairs
  await ctx.spa.renderSessionList(false);
  const cardsEl = ctx.document.getElementById("sessions-cards");
  assert.ok(cardsEl.querySelector(".shared-badge"), "shared session list card must render SHARED badge");
  const sharedMeta = cardsEl.querySelector('.shared-by-text[data-shared-session-id="shared-1"]');
  assert.ok(sharedMeta, "shared session list card must render .shared-by-text");
  assert.equal(sharedMeta.textContent, "Shared by " + unsafeOwnerEmail, "owner_email must be set via safe textContent");
  assert.equal(cardsEl.innerHTML.includes("<b>xss</b>"), false, "owner_email must never be injected into innerHTML");
  assert.equal(ctx.document.getElementById("duplicates-banner").innerHTML, "", "read-only viewer must not see duplicate resolve banner");

  // 2. Session Detail in read-only viewer mode
  let audioFetched = false;
  ctx.setFetchImpl(async (url) => {
    if (url === "/api/sessions/shared-1") {
      return {
        ok: true,
        status: 200,
        json: async () => ({
          Session: {
            ...sharedSessions[0],
            summary: "Key takeaways.",
            speaker_labels: { "0": "Alice" },
          },
          segments: [
            { speaker_id: 0, speaker: "Alice", start: 0, end: 12.5, text: "Welcome everyone." },
          ],
        }),
      };
    }
    if (url === "/api/sessions/shared-1/audio") {
      audioFetched = true;
      return { ok: true, status: 200, blob: async () => ({ size: 512 * 1024 }) };
    }
    return { ok: true, status: 200, json: async () => [] };
  });

  await ctx.spa.renderSessionDetail("shared-1", false);

  // Shared header badge & safe textContent
  assert.ok(ctx.document.getElementById("detail-shared-badge"), "detail header must show SHARED badge");
  const detailSharedBy = ctx.document.getElementById("detail-shared-by-text");
  assert.ok(detailSharedBy);
  assert.equal(detailSharedBy.textContent, "Shared by " + unsafeOwnerEmail);
  assert.equal(ctx.document.getElementById("app-view").innerHTML.includes("<b>xss</b>"), false);

  // Owner-only write controls MUST be absent
  assert.equal(ctx.document.getElementById("share-session-btn"), null, "viewer must not see #share-session-btn");
  assert.equal(ctx.document.getElementById("delete-dialog"), null, "viewer must not see #delete-dialog");
  assert.equal(ctx.document.getElementById("delete-session-btn"), null, "viewer must not see #delete-session-btn");
  assert.equal(ctx.document.getElementById("resummarize-btn"), null, "viewer must not see #resummarize-btn");
  assert.equal(ctx.document.getElementById("speaker-roster-container").querySelectorAll(".speaker-name-input").length, 0, "viewer must not see speaker edit inputs");
  assert.equal(ctx.document.getElementById("speaker-roster-container").querySelectorAll(".speaker-save-btn").length, 0, "viewer must not see speaker Save buttons");
  assert.equal(ctx.document.getElementById("speaker-roster-container").querySelectorAll(".speaker-me-btn").length, 0, "viewer must not see speaker Me buttons");
  assert.equal(ctx.document.getElementById("transcript-turns").querySelectorAll(".turn-speaker-btn").length, 0, "viewer must not see clickable rename speaker buttons on turns");

  // Read-only actions MUST be preserved
  assert.ok(ctx.document.getElementById("copy-transcript-btn"), "viewer must keep #copy-transcript-btn");
  assert.ok(ctx.document.getElementById("copy-markdown-btn"), "viewer must keep #copy-markdown-btn");
  assert.ok(ctx.document.getElementById("download-markdown-btn"), "viewer must keep #download-markdown-btn");
  assert.ok(ctx.document.getElementById("audio-player-container"), "viewer must keep audio player");
  const playBtn = ctx.document.getElementById("transcript-turns").querySelector(".turn-play-btn");
  assert.ok(playBtn, "viewer must keep .turn-play-btn");
  playBtn.dispatchEvent("click", {});
  await flush();
  await flush();
  assert.equal(audioFetched, true, "viewer clicking turn play button must load and play audio");
  assert.equal(ctx.document.getElementById("session-audio-player").playCalls, 1);

  // Duplicate compare modal omits resolve buttons for read-only pairs
  ctx.spa.renderDuplicateCompareContent(
    ctx.document.getElementById("dup-compare-dialog"),
    { ...sharedSessions[0], segments: [] },
    { ...sharedSessions[1], segments: [] },
    "Exact duplicate audio"
  );
  assert.equal(ctx.document.getElementById("dup-keep-a-btn"), null, "viewer must not see duplicate resolve actions");
  assert.equal(ctx.document.getElementById("dup-keep-both-btn"), null, "viewer must not see Keep Both action");
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, harness)
}

func TestResummarizeWithSpeakerNamesInPlace(t *testing.T) {
	inlineScript := extractInlineScript(t)
	harness := buildDomHarnessPrefix(inlineScript) + `
(async () => {
  const flush = () => new Promise((r) => setImmediate(r));
  const initialSession = {
    id: "resum-1",
    owner_uid: "owner-1",
    title: "Speaker 1 and Speaker 2 Sync",
    summary: "Speaker 1 asked Speaker 2 about the release.",
    status: "completed",
    has_audio: true,
    speaker_labels: {},
  };
  const initialSegments = [
    { speaker_id: 0, speaker: "Speaker 1", start: 0, end: 5, text: "When is the release?" },
    { speaker_id: 1, speaker: "Speaker 2", start: 5, end: 10, text: "Next Tuesday." },
  ];

  const ctx = createDomSpaContext({ sessions: [initialSession] });
  ctx.spa.setCaller({ uid: "owner-1", email: "owner@example.com", role: "member", is_admin: false, auth_disabled: false });

  let resolveResummarize = null;
  let resummarizeCalls = 0;
  let lastResummarizeBody = null;
  let resummarizeFail = false;

  ctx.setFetchImpl(async (url, opts = {}) => {
    if (url === "/api/sessions") {
      return { ok: true, status: 200, json: async () => [initialSession] };
    }
    if (url === "/api/sessions/resum-1") {
      return { ok: true, status: 200, json: async () => ({ Session: initialSession, segments: initialSegments }) };
    }
    if (url === "/api/sessions/resum-1/speakers" && opts.method === "PATCH") {
      return {
        ok: true,
        status: 200,
        json: async () => ({
          Session: { ...initialSession, speaker_labels: { "0": "Alice" } },
          segments: [
            { ...initialSegments[0], speaker: "Alice" },
            initialSegments[1],
          ],
        }),
      };
    }
    if (url === "/api/sessions/resum-1/resummarize" && opts.method === "POST") {
      resummarizeCalls += 1;
      lastResummarizeBody = opts.body;
      if (resummarizeFail) {
        return { ok: false, status: 500, text: async () => "vertex quota exceeded" };
      }
      return new Promise((resolve) => {
        resolveResummarize = resolve;
      });
    }
    return { ok: true, status: 200, json: async () => ({}) };
  });

  // Load list first so cachedSessions contains resum-1
  await ctx.spa.renderSessionList(false);
  await ctx.spa.renderSessionDetail("resum-1", false);

  const btn = ctx.document.getElementById("resummarize-btn");
  assert.ok(btn, "owner on completed session with segments must see #resummarize-btn");
  assert.equal(btn.getAttribute("variant"), "outline");
  assert.equal(ctx.document.getElementById("resummarize-hint").hidden, true);

  // Saving speaker label highlights #resummarize-btn and reveals #resummarize-hint
  await ctx.spa.saveSpeakerLabel("resum-1", 0, "Alice");
  assert.equal(btn.getAttribute("variant"), "accent", "saving speaker name must highlight #resummarize-btn");
  assert.equal(ctx.document.getElementById("resummarize-hint").hidden, false);
  assert.match(ctx.document.getElementById("resummarize-hint").textContent, /Speaker names updated/);

  // Click #resummarize-btn: sets aria-busy + aria-disabled while in-flight and prevents double-submits
  ctx.resetSnackCalls();
  btn.dispatchEvent("click", {});
  await flush();

  assert.equal(resummarizeCalls, 1);
  assert.equal(lastResummarizeBody, "{}");
  assert.equal(btn.getAttribute("aria-busy"), "true");
  assert.equal(btn.getAttribute("aria-disabled"), "true");

  // Re-entry click while in-flight must be ignored
  btn.dispatchEvent("click", {});
  await flush();
  assert.equal(resummarizeCalls, 1, "double-submit while in-flight must be blocked");

  // Resolve 200 OK -> updates title & summary in place + cachedSessions + snackbar
  resolveResummarize({
    ok: true,
    status: 200,
    json: async () => ({
      id: "resum-1",
      title: "Alice Release Sync",
      summary: "Alice confirmed the release ships next Tuesday.",
      status: "completed",
      segments: [
        { ...initialSegments[0], speaker: "Alice" },
        initialSegments[1],
      ],
    }),
  });
  await flush();
  await flush();

  assert.equal(btn.getAttribute("aria-busy"), null);
  assert.equal(btn.getAttribute("aria-disabled"), null);
  assert.equal(btn.getAttribute("variant"), "outline");
  assert.equal(ctx.document.getElementById("resummarize-hint").hidden, true);
  assert.equal(ctx.document.getElementById("detail-session-title").textContent, "Alice Release Sync");
  assert.equal(ctx.document.title, "Alice Release Sync - Omi-Pixel Review");
  assert.equal(ctx.document.getElementById("session-summary-text").textContent, "Alice confirmed the release ships next Tuesday.");
  assert.equal(ctx.spa.getCachedSessions()[0].title, "Alice Release Sync");
  assert.equal(ctx.spa.getCachedSessions()[0].summary, "Alice confirmed the release ships next Tuesday.");
  assert.equal(ctx.getSnackCalls()[0].message, "Summary refreshed with speaker names");
  assert.equal(ctx.getSnackCalls()[0].opts?.variant, "positive");

  // Error case surfaces error snackbar and clears aria-busy
  resummarizeFail = true;
  ctx.resetSnackCalls();
  btn.dispatchEvent("click", {});
  await flush();
  await flush();
  assert.equal(btn.getAttribute("aria-busy"), null);
  assert.equal(ctx.getSnackCalls()[0].opts?.variant, "error");
  assert.match(ctx.getSnackCalls()[0].message, /vertex quota exceeded/);
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, harness)
}

func TestFailedDiarizationCauseBannerAndSanitization(t *testing.T) {
	inlineScript := extractInlineScript(t)
	harness := buildDomHarnessPrefix(inlineScript) + `
(async () => {
  const flush = () => new Promise((r) => setImmediate(r));
  const ctx = createDomSpaContext();
  ctx.spa.setCaller({ uid: "owner-1", email: "owner@example.com", role: "member", is_admin: false, auth_disabled: false });

  let reprocessCalls = 0;
  const xssErr = '   Vertex AI returned <img src=x onerror=alert(1)> timeout   ';

  ctx.setFetchImpl(async (url, opts = {}) => {
    if (url === "/api/sessions/fail-with-msg") {
      return {
        ok: true,
        status: 200,
        json: async () => ({
          Session: {
            id: "fail-with-msg",
            owner_uid: "owner-1",
            title: "Failed Sync",
            status: "failed",
            has_audio: true,
            error_message: xssErr,
          },
          segments: [],
        }),
      };
    }
    if (url === "/api/sessions/fail-empty-msg") {
      return {
        ok: true,
        status: 200,
        json: async () => ({
          Session: {
            id: "fail-empty-msg",
            owner_uid: "owner-1",
            title: "Failed Sync No Cause",
            status: "failed",
            has_audio: true,
            error_message: "   ",
          },
          segments: [],
        }),
      };
    }
    if (url === "/api/sessions/fail-with-msg/reprocess?async=true" && opts.method === "POST") {
      reprocessCalls += 1;
      return { ok: true, status: 200, json: async () => ({ ok: true }) };
    }
    return { ok: true, status: 200, json: async () => ({}) };
  });

  // 1. Failed session with error_message renders trimmed textContent (never raw HTML) + Reprocess button for owner
  await ctx.spa.renderSessionDetail("fail-with-msg", false);
  const banner1 = ctx.document.getElementById("session-failed-banner");
  const msg1 = ctx.document.getElementById("session-failed-message");
  assert.ok(banner1, "expected #session-failed-banner for failed session");
  assert.equal(banner1.getAttribute("variant"), "error");
  assert.equal(banner1.getAttribute("primary-action"), "Reprocess");
  assert.equal(msg1.textContent, "Vertex AI returned <img src=x onerror=alert(1)> timeout");
  assert.equal(ctx.document.getElementById("app-view").innerHTML.includes("<img src=x"), false, "error_message must never be interpolated into innerHTML");

  // Triggering Reprocess action calls POST /reprocess?async=true
  banner1.dispatchEvent("lustrous-action", { detail: { action: "primary" } });
  await flush();
  await flush();
  assert.equal(reprocessCalls, 1, "Reprocess banner action must invoke /reprocess?async=true");

  // 2. Failed session with empty error_message falls back to clear generic message
  await ctx.spa.renderSessionDetail("fail-empty-msg", false);
  const msg2 = ctx.document.getElementById("session-failed-message");
  assert.ok(msg2.textContent.length > 0, "empty error_message must show generic fallback copy");
  assert.match(msg2.textContent, /Diarization did not complete/);

  // 3. Read-only viewer viewing a failed session sees error_message WITHOUT Reprocess action
  ctx.spa.setCaller({ uid: "viewer-9", email: "viewer@example.com", role: "member", is_admin: false, auth_disabled: false });
  await ctx.spa.renderSessionDetail("fail-with-msg", false);
  const viewerBanner = ctx.document.getElementById("session-failed-banner");
  assert.ok(viewerBanner, "viewer should still see failure cause banner");
  assert.equal(viewerBanner.getAttribute("primary-action"), null, "read-only viewer must not see Reprocess button");
  assert.equal(ctx.document.getElementById("session-failed-message").textContent, "Vertex AI returned <img src=x onerror=alert(1)> timeout");
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, harness)
}

func TestDuplicateCompareModalKeyboardFocusLifecycle(t *testing.T) {
	inlineScript := extractInlineScript(t)
	harness := buildDomHarnessPrefix(inlineScript) + `
(async () => {
  const flush = () => new Promise((r) => setImmediate(r));

  const sessions = [
    {
      id: "dup-a",
      title: "Morning Sync A",
      status: "completed",
      started_at: "2026-06-01T09:00:00Z",
      duration_seconds: 120,
      audio_sha256: "hash-pair-1",
      has_audio: true,
    },
    {
      id: "dup-b",
      title: "Morning Sync B",
      status: "completed",
      started_at: "2026-06-01T09:00:03Z",
      duration_seconds: 118,
      audio_sha256: "hash-pair-1",
      has_audio: true,
    },
    {
      id: "dup-c",
      title: "Afternoon Sync A",
      status: "completed",
      started_at: "2026-06-01T14:00:00Z",
      duration_seconds: 90,
      audio_sha256: "hash-pair-2",
      has_audio: false,
    },
    {
      id: "dup-d",
      title: "Afternoon Sync B",
      status: "completed",
      started_at: "2026-06-01T14:00:02Z",
      duration_seconds: 90,
      audio_sha256: "hash-pair-2",
      has_audio: false,
    },
  ];

  const ctx = createDomSpaContext({ sessions });
  await ctx.spa.renderSessionList(false);

  const dialog = ctx.document.getElementById("dup-compare-dialog");
  const content = ctx.document.getElementById("dup-dialog-content");
  const compareBtns = ctx.document.getElementById("duplicates-banner").querySelectorAll(".compare-dup-btn");
  assert.equal(compareBtns.length, 2, "expected 2 duplicate compare trigger buttons");

  // Wrap showModal to assert initial loading content is built BEFORE showModal() is called.
  const origShowModal = dialog.showModal.bind(dialog);
  let titlePresentBeforeShowModal = false;
  let titleTabindexBeforeShowModal = null;
  let closeBtnPresentBeforeShowModal = false;
  dialog.showModal = function () {
    const titleEl = content.querySelector("#dup-dialog-title");
    const closeEl = content.querySelector("#dup-close-btn");
    titlePresentBeforeShowModal = Boolean(titleEl);
    titleTabindexBeforeShowModal = titleEl ? titleEl.getAttribute("tabindex") : null;
    closeBtnPresentBeforeShowModal = Boolean(closeEl);
    origShowModal();
  };

  let resolveFetchA = null;
  let resolveFetchB = null;
  let fetchMode = "pending";

  ctx.setFetchImpl(async (url) => {
    if (url === "/api/sessions") {
      return { ok: true, status: 200, json: async () => sessions };
    }
    if (url === "/api/sessions/resolve-duplicate") {
      return { ok: true, status: 200, json: async () => ({ ok: true }) };
    }
    if (fetchMode === "error") {
      return { ok: false, status: 500, text: async () => "internal failure" };
    }
    if (fetchMode === "pending") {
      if (url === "/api/sessions/dup-a") {
        return new Promise((r) => { resolveFetchA = r; });
      }
      if (url === "/api/sessions/dup-b") {
        return new Promise((r) => { resolveFetchB = r; });
      }
    }
    if (url === "/api/sessions/dup-a") {
      return { ok: true, status: 200, json: async () => ({ ...sessions[0], segments: [] }) };
    }
    if (url === "/api/sessions/dup-b") {
      return { ok: true, status: 200, json: async () => ({ ...sessions[1], segments: [] }) };
    }
    return { ok: true, status: 200, json: async () => [] };
  });

  // 1. Focus opener button and trigger modal open via click
  const openerBtn1 = compareBtns[0];
  openerBtn1.focus();
  assert.equal(ctx.document.activeElement, openerBtn1);

  openerBtn1.dispatchEvent("click", {});

  assert.equal(dialog.open, true, "dialog must be open immediately");
  assert.equal(titlePresentBeforeShowModal, true, "#dup-dialog-title must be rendered BEFORE dialog.showModal()");
  assert.equal(titleTabindexBeforeShowModal, "-1", "#dup-dialog-title must have tabindex=\"-1\"");
  assert.equal(closeBtnPresentBeforeShowModal, true, "#dup-close-btn must be rendered BEFORE dialog.showModal()");
  assert.equal(ctx.document.activeElement.id, "dup-dialog-title", "opening modal must move focus deterministically to #dup-dialog-title");
  assert.equal(dialog.contains(ctx.document.activeElement), true, "initial modal focus must be inside dialog");

  // 2. Loading -> Loaded transition preserves focus inside dialog (never document.body)
  resolveFetchA({ ok: true, status: 200, json: async () => ({ ...sessions[0], segments: [] }) });
  resolveFetchB({ ok: true, status: 200, json: async () => ({ ...sessions[1], segments: [] }) });
  await flush();
  await flush();

  assert.notEqual(ctx.document.activeElement, ctx.document.body, "loading -> loaded transition must NEVER drop focus to document.body");
  assert.equal(dialog.contains(ctx.document.activeElement), true, "focus must remain inside dialog after loaded content renders");
  assert.equal(ctx.document.activeElement.id, "dup-dialog-title", "focus should land on #dup-dialog-title after loaded content renders");

  // 3. Close button restores focus to triggering opener and clears lastDupCompareOpener
  const loadedCloseBtn = ctx.document.getElementById("dup-close-btn");
  assert.ok(loadedCloseBtn);
  loadedCloseBtn.dispatchEvent("click", {});
  assert.equal(dialog.open, false);
  assert.equal(ctx.document.activeElement, openerBtn1, "Close button must restore focus to triggering opener button");
  assert.equal(ctx.spa.getLastDupCompareOpener(), null, "lastDupCompareOpener must be cleared on close");

  // 4. User tabs to #dup-close-btn during loading -> loaded transition preserves focus on #dup-close-btn
  fetchMode = "pending";
  const openerBtn2 = compareBtns[1];
  openerBtn2.focus();
  const openRun2 = ctx.spa.openDuplicateCompareModal("dup-a", "dup-b", "Exact duplicate audio");
  const loadingCloseBtn = ctx.document.getElementById("dup-close-btn");
  loadingCloseBtn.focus();
  assert.equal(ctx.document.activeElement, loadingCloseBtn);

  resolveFetchA({ ok: true, status: 200, json: async () => ({ ...sessions[0], segments: [] }) });
  resolveFetchB({ ok: true, status: 200, json: async () => ({ ...sessions[1], segments: [] }) });
  await openRun2;

  assert.notEqual(ctx.document.activeElement, ctx.document.body, "loading -> loaded must not drop focus from #dup-close-btn to body");
  assert.equal(ctx.document.activeElement.id, "dup-close-btn", "focus on matching interactive control (#dup-close-btn) should be preserved across loading -> loaded");

  // 5. Escape key closes dialog and restores focus to openerBtn2
  dialog.dispatchEvent("keydown", { key: "Escape", preventDefault() {} });
  assert.equal(dialog.open, false, "Escape must close #dup-compare-dialog");
  assert.equal(ctx.document.activeElement, openerBtn2, "Escape must restore focus to triggering opener button");
  assert.equal(ctx.spa.getLastDupCompareOpener(), null);

  // 6. Loading -> Error transition keeps focus inside dialog (never document.body)
  fetchMode = "error";
  openerBtn1.focus();
  await ctx.spa.openDuplicateCompareModal("dup-a", "dup-b", "Exact duplicate audio");
  assert.equal(dialog.open, true);
  assert.notEqual(ctx.document.activeElement, ctx.document.body, "error state must not drop focus to document.body");
  assert.equal(dialog.contains(ctx.document.activeElement), true, "error state must keep focus inside dialog");
  assert.equal(ctx.document.activeElement.id, "dup-dialog-title");
  ctx.document.getElementById("dup-close-btn").dispatchEvent("click", {});
  assert.equal(ctx.document.activeElement, openerBtn1, "closing error state must restore focus to opener");

  // 7. Detached opener fallback: if opener is removed from DOM before close, fall back to connected heading/control (never body)
  fetchMode = "resolved";
  openerBtn1.focus();
  await ctx.spa.openDuplicateCompareModal("dup-a", "dup-b", "Exact duplicate audio");
  assert.equal(dialog.open, true);
  // Detach opener by clearing #duplicates-banner while modal is open
  ctx.document.getElementById("duplicates-banner").innerHTML = "";
  dialog.dispatchEvent("keydown", { key: "Escape", preventDefault() {} });
  assert.equal(dialog.open, false);
  assert.notEqual(ctx.document.activeElement, openerBtn1, "must not focus detached opener");
  assert.notEqual(ctx.document.activeElement, ctx.document.body, "must not drop focus to document.body when opener is detached");
  assert.equal(ctx.document.activeElement.tagName, "LUSTROUS-TEXT");
  assert.equal(ctx.document.activeElement.getAttribute("heading"), "2", "detached opener must fall back to list heading=\"2\"");
  assert.equal(ctx.spa.getLastDupCompareOpener(), null);

  // 8. Closing modal while fetch is still in-flight ignores stale resolution and preserves opener focus
  await ctx.spa.renderSessionList(false);
  const freshOpener = ctx.document.getElementById("duplicates-banner").querySelector(".compare-dup-btn");
  fetchMode = "pending";
  freshOpener.focus();
  const cancelledRun = ctx.spa.openDuplicateCompareModal("dup-a", "dup-b", "Exact duplicate audio");
  ctx.document.getElementById("dup-close-btn").dispatchEvent("click", {});
  assert.equal(dialog.open, false);
  assert.equal(ctx.document.activeElement, freshOpener);
  resolveFetchA({ ok: true, status: 200, json: async () => ({ ...sessions[0], segments: [] }) });
  resolveFetchB({ ok: true, status: 200, json: async () => ({ ...sessions[1], segments: [] }) });
  await cancelledRun;
  assert.equal(dialog.open, false, "stale fetch resolution must not reopen closed dialog");
  assert.equal(ctx.document.activeElement, freshOpener, "stale fetch resolution must not steal focus from opener");
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, harness)
}

func TestSessionSearchKeystrokeFreeFilteringAndClearDedup(t *testing.T) {
	inlineScript := extractInlineScript(t)
	harness := buildDomHarnessPrefix(inlineScript) + `
(async () => {
  const sessions = [
    {
      id: "s1",
      title: "Alpha Standup",
      summary: "Morning triage and roadmap",
      device_id: "pixel-9-pro",
      owner_email: "alice@example.com",
      status: "completed",
      started_at: "2026-06-01T09:00:00Z",
      duration_seconds: 120,
      has_audio: true,
    },
    {
      id: "s2",
      title: "Beta Retro",
      summary: "Sprint retrospective notes",
      device_id: "pixel-8",
      owner_email: "bob@example.com",
      status: "completed",
      started_at: "2026-06-01T10:30:00Z",
      duration_seconds: 240,
      has_audio: false,
    },
    {
      id: "s3",
      title: "Design Critique",
      summary: "Alpha mockups review",
      device_id: "omi-cv1",
      owner_email: "carol@example.com",
      status: "completed",
      started_at: "2026-06-01T14:00:00Z",
      duration_seconds: 95,
      has_audio: true,
    },
  ];

  // Instrument Date.prototype.toLocaleDateString to verify zero per-keystroke date formatting.
  let localeDateCalls = 0;
  const origToLocaleDateString = Date.prototype.toLocaleDateString;
  Date.prototype.toLocaleDateString = function (...args) {
    localeDateCalls += 1;
    return origToLocaleDateString.apply(this, args);
  };

  try {
    const ctx = createDomSpaContext({ sessions });
    await ctx.spa.renderSessionList(false);

    const cardsEl = ctx.document.getElementById("sessions-cards");
    const countEl = ctx.document.getElementById("sessions-count");
    const emptyEl = ctx.document.getElementById("sessions-search-empty");
    const emptyTextEl = ctx.document.getElementById("sessions-search-empty-text");
    const searchEl = ctx.document.getElementById("session-search");

    assert.equal(localeDateCalls, sessions.length, "initial load must format each session date exactly once");
    assert.equal(countEl.textContent, "3 of 3 session(s)");
    assert.equal(emptyEl.hidden, true);
    assert.equal(cardsEl.hidden, false);

    // Capture exact DOM node references and initial innerHTML write count.
    const cardBefore1 = cardsEl.querySelector('.session-card[data-session-id="s1"]');
    const cardBefore2 = cardsEl.querySelector('.session-card[data-session-id="s2"]');
    const cardBefore3 = cardsEl.querySelector('.session-card[data-session-id="s3"]');
    assert.ok(cardBefore1 && cardBefore2 && cardBefore3, "expected all 3 session cards mounted");
    const initialWrites = cardsEl.innerHTMLWrites;

    // 1. Typing queries toggles hidden attribute WITHOUT recreating DOM nodes or formatting dates.
    searchEl.dispatchEvent("input", { target: { value: "a" } });
    searchEl.dispatchEvent("input", { target: { value: "al" } });
    searchEl.dispatchEvent("input", { target: { value: "Alpha" } });

    assert.equal(cardsEl.innerHTMLWrites, initialWrites, "search keystrokes must NEVER rewrite #sessions-cards innerHTML");
    assert.equal(localeDateCalls, sessions.length, "search keystrokes must NEVER reformat dates");
    assert.equal(cardsEl.querySelector('.session-card[data-session-id="s1"]'), cardBefore1, "s1 card DOM node identity must be preserved");
    assert.equal(cardsEl.querySelector('.session-card[data-session-id="s2"]'), cardBefore2, "s2 card DOM node identity must be preserved");
    assert.equal(cardsEl.querySelector('.session-card[data-session-id="s3"]'), cardBefore3, "s3 card DOM node identity must be preserved");

    // "Alpha" matches s1 (title) and s3 (summary), hides s2.
    assert.equal(cardBefore1.hidden, false);
    assert.equal(cardBefore2.hidden, true);
    assert.equal(cardBefore3.hidden, false);
    assert.equal(cardBefore2.getAttribute("style"), null, "card hiding must use hidden attribute, NOT inline style");
    assert.equal(emptyEl.hidden, true);
    assert.equal(cardsEl.hidden, false);
    assert.equal(countEl.textContent, "2 of 3 session(s)");

    // Match by device_id and owner_email
    searchEl.dispatchEvent("input", { target: { value: "pixel-8" } });
    assert.equal(cardBefore1.hidden, true);
    assert.equal(cardBefore2.hidden, false);
    assert.equal(cardBefore3.hidden, true);
    assert.equal(countEl.textContent, "1 of 3 session(s)");

    searchEl.dispatchEvent("input", { target: { value: "CAROL@example.com" } });
    assert.equal(cardBefore1.hidden, true);
    assert.equal(cardBefore2.hidden, true);
    assert.equal(cardBefore3.hidden, false);
    assert.equal(countEl.textContent, "1 of 3 session(s)");

    // 2. Non-matching query toggles empty-search notice cleanly with safe textContent and hides all cards without rebuilding.
    const xssQuery = "<img src=x onerror=alert(1)>";
    searchEl.dispatchEvent("input", { target: { value: xssQuery } });
    assert.equal(cardsEl.innerHTMLWrites, initialWrites, "zero-match search must not wipe #sessions-cards");
    assert.equal(cardBefore1.hidden, true);
    assert.equal(cardBefore2.hidden, true);
    assert.equal(cardBefore3.hidden, true);
    assert.equal(cardsEl.hidden, true);
    assert.equal(emptyEl.hidden, false, "empty-search notice must be visible when 0 cards match");
    assert.equal(emptyEl.getAttribute("style"), null, "empty-search notice must use hidden attribute, NOT inline style");
    assert.equal(emptyTextEl.textContent, 'No conversations match "' + xssQuery + '".');
    assert.equal(countEl.textContent, "0 of 3 session(s)");

    // 3. Clearing search restores all cards (same DOM nodes!) and deduplicates back-to-back clear events.
    let countTextWrites = 0;
    let countTextVal = countEl.textContent;
    Object.defineProperty(countEl, "textContent", {
      get() { return countTextVal; },
      set(v) { countTextWrites += 1; countTextVal = v; },
      configurable: true,
    });

    searchEl.dispatchEvent("input", { target: { value: "" } });
    assert.equal(cardsEl.innerHTMLWrites, initialWrites, "clearing search must not rewrite #sessions-cards");
    assert.equal(countTextWrites, 1, "first clear event should update count once");
    assert.equal(countEl.textContent, "3 of 3 session(s)");
    assert.equal(emptyEl.hidden, true);
    assert.equal(cardsEl.hidden, false);
    assert.equal(cardBefore1.hidden, false);
    assert.equal(cardBefore2.hidden, false);
    assert.equal(cardBefore3.hidden, false);

    // Back-to-back lustrous-clear & lustrous-search with same normalized empty query must be immediate no-ops.
    searchEl.dispatchEvent("lustrous-clear", {});
    searchEl.dispatchEvent("lustrous-search", { detail: { value: "   " } });
    searchEl.dispatchEvent("input", { target: { value: "" } });
    assert.equal(countTextWrites, 1, "duplicate back-to-back clear events must be immediate no-ops");

    // Duplicate non-empty query (input + lustrous-search with same normalized value) must also be a no-op.
    searchEl.dispatchEvent("input", { target: { value: "Beta" } });
    assert.equal(countTextWrites, 2);
    searchEl.dispatchEvent("lustrous-search", { detail: { value: "  beta  " } });
    assert.equal(countTextWrites, 2, "duplicate lustrous-search with same normalized query must be an immediate no-op");

    // 4. Existing click listeners on preserved cards still work after filtering.
    assert.equal(cardsEl.querySelector('.session-card[data-session-id="s2"]'), cardBefore2);
    cardBefore2.dispatchEvent("click", {});
    assert.equal(ctx.window.location.pathname, "/sessions/s2", "preserved card click listener must remain active");

    // 5. Return to list and verify changed silent poll rebuilds ONCE and applies active filter without double-rendering.
    ctx.window.location.pathname = "/";
    await ctx.spa.renderSessionList(false);
    const cardsEl2 = ctx.document.getElementById("sessions-cards");
    const countEl2 = ctx.document.getElementById("sessions-count");
    const searchEl2 = ctx.document.getElementById("session-search");
    // Search query "Beta" is still active after returning to list
    assert.equal(countEl2.textContent, "1 of 3 session(s)");
    const writesBeforePoll = cardsEl2.innerHTMLWrites;

    ctx.setApiSessions([
      ...sessions,
      {
        id: "s4",
        title: "Beta Launch Prep",
        summary: "Final checklist",
        device_id: "pixel-9",
        status: "completed",
        started_at: "2026-06-01T16:00:00Z",
        duration_seconds: 60,
      },
    ]);
    await ctx.spa.renderSessionList(true);

    assert.equal(cardsEl2.innerHTMLWrites, writesBeforePoll + 1, "changed silent poll must rebuild cards exactly once (no double render)");
    assert.equal(countEl2.textContent, "2 of 4 session(s)", "active search filter must be applied immediately during poll rebuild");
    assert.equal(cardsEl2.querySelector('.session-card[data-session-id="s1"]').hidden, true);
    assert.equal(cardsEl2.querySelector('.session-card[data-session-id="s2"]').hidden, false);
    assert.equal(cardsEl2.querySelector('.session-card[data-session-id="s3"]').hidden, true);
    assert.equal(cardsEl2.querySelector('.session-card[data-session-id="s4"]').hidden, false);

    // Subsequent keystroke after poll rebuild again does 0 innerHTML writes.
    const cardS4 = cardsEl2.querySelector('.session-card[data-session-id="s4"]');
    searchEl2.dispatchEvent("input", { target: { value: "Launch" } });
    assert.equal(cardsEl2.innerHTMLWrites, writesBeforePoll + 1);
    assert.equal(cardsEl2.querySelector('.session-card[data-session-id="s4"]'), cardS4);
    assert.equal(cardS4.hidden, false);
    assert.equal(ctx.document.getElementById("sessions-count").textContent, "1 of 4 session(s)");
  } finally {
    Date.prototype.toLocaleDateString = origToLocaleDateString;
  }
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, harness)
}

func TestMCPTokensDialogAndSecretScrubbing(t *testing.T) {
	tmpl, err := ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates() error = %v", err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, WebConfig{AuthDisabled: false}); err != nil {
		t.Fatalf("tmpl.Execute() error = %v", err)
	}
	html := buf.String()
	for _, want := range []string{
		`<dialog id="mcp-tokens-dialog" class="share-dialog mcp-dialog" aria-labelledby="mcp-dialog-title">`,
		`<div id="mcp-dialog-content"></div>`,
		`<lustrous-live-region id="mcp-live-region" region-role="status"></lustrous-live-region>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("index.html missing %q", want)
		}
	}

	inlineScript := extractInlineScript(t)
	harness := buildDomHarnessPrefix(inlineScript) + `
(async () => {
  const flush = () => new Promise((r) => setImmediate(r));
  const ctx = createDomSpaContext();
  ctx.spa.setAuth({ uid: "uid-1", email: "user@example.com", displayName: "User" });

  let tokens = [];
  ctx.setFetchImpl(async (url, opts = {}) => {
    const method = (opts.method || "GET").toUpperCase();
    if (url === "/api/me") {
      return {
        ok: true,
        status: 200,
        json: async () => ({
          uid: "uid-1",
          email: "user@example.com",
          role: "member",
          is_admin: false,
          auth_disabled: false,
          mcp_enabled: true,
        }),
      };
    }
    if (url === "/api/mcp/tokens" && method === "GET") {
      return { ok: true, status: 200, json: async () => ({ mcp_enabled: true, tokens }) };
    }
    if (url === "/api/mcp/tokens" && method === "POST") {
      const parsed = JSON.parse(opts.body);
      const rec = {
        id: "pat_1234567890abcdef",
        prefix: "omi_pat_testpref",
        name: parsed.name,
        scopes: ["omi:read"],
        created_at: "2026-12-30T19:00:00Z",
        expires_at: "2027-03-30T19:00:00Z",
      };
      tokens = [rec, ...tokens];
      return {
        ok: true,
        status: 201,
        json: async () => ({ token: "omi_pat_testpref_supersecretvalue", record: rec }),
      };
    }
    if (url === "/api/mcp/tokens/pat_1234567890abcdef" && method === "DELETE") {
      tokens = tokens.filter((t) => t.id !== "pat_1234567890abcdef");
      return { ok: true, status: 200, json: async () => ({ status: "revoked", id: "pat_1234567890abcdef" }) };
    }
    return { ok: true, status: 200, json: async () => ({}) };
  });

  await ctx.spa.fetchCurrentCaller();
  const mcpBtn = ctx.document.getElementById("mcp-access-btn");
  assert.ok(mcpBtn, "#mcp-access-btn must render when /api/me reports mcp_enabled: true");

  mcpBtn.dispatchEvent("click", {});
  await flush();
  await flush();

  const dialog = ctx.document.getElementById("mcp-tokens-dialog");
  assert.equal(dialog.open, true, "MCP dialog must open on click");
  assert.ok(ctx.document.getElementById("mcp-empty-state"), "empty state should render initially");

  const nameInput = ctx.document.getElementById("mcp-token-name-input");
  nameInput.value = "Agent Workbench";
  ctx.document.getElementById("mcp-create-btn").dispatchEvent("click", {});
  await flush();
  await flush();

  const secretEl = ctx.document.getElementById("mcp-new-token-value");
  assert.ok(secretEl, "new plaintext token must be revealed once after creation");
  assert.equal(secretEl.textContent, "omi_pat_testpref_supersecretvalue");
  assert.equal(ctx.document.getElementById("mcp-dialog-content").querySelectorAll(".mcp-revoke-btn").length, 1);

  ctx.document.getElementById("mcp-dialog-content").querySelectorAll(".mcp-revoke-btn")[0].dispatchEvent("click", {});
  await flush();
  await flush();
  assert.equal(tokens.length, 0, "revoked token should be removed");

  dialog.close();
  assert.equal(ctx.document.getElementById("mcp-dialog-content").innerHTML, "", "closing MCP modal must clear DOM secret");
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	runNodeScript(t, harness)
}
