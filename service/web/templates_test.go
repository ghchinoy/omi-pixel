package web

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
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
      renderDuplicateCompareContent,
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

	if strings.Contains(html, "@ghchinoy/lustrous-lit@0.3.0") {
		t.Errorf("rendered SPA HTML still references @ghchinoy/lustrous-lit@0.3.0")
	}
	for _, want := range []string{
		`https://cdn.jsdelivr.net/npm/@ghchinoy/lustrous-lit@0.3.1/fonts/lustrous-fonts.css`,
		`https://cdn.jsdelivr.net/npm/@ghchinoy/lustrous-lit@0.3.1/dist/lustrous-theme.css`,
		`href="/static/app.css"`,
		`src="/static/app.js"`,
		`window.__OMI_CONFIG__`,
		`<h1 class="brand-heading">`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered SPA HTML missing %q", want)
		}
	}

	inlineScript := extractInlineScript(t)
	if !strings.Contains(inlineScript, `"/static/lustrous-lit-0.3.1.bundle.js"`) {
		t.Errorf("assets/app.js missing vendored lustrous bundle reference")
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
      disabled: attrsMap.has("disabled"),
      get hidden() {
        return node.attributes.has("hidden");
      },
      set hidden(val) {
        if (val) {
          node.attributes.set("hidden", "");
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

  const dupDialogNode = makeNode("dialog", new Map([["id", "dup-compare-dialog"]]));
  const dupContentNode = makeNode("div", new Map([["id", "dup-dialog-content"]]), dupDialogNode);
  dupDialogNode.children.push(dupContentNode);
  dupDialogNode.showModal = function () {
    this.open = true;
  };
  dupDialogNode.close = function () {
    this.open = false;
    if (typeof this.onclose === "function") this.onclose();
  };

  const rootNodes = [
    makeNode("a", new Map([["href", "#app-view"], ["class", "skip-link"]])),
    makeNode("main", new Map([["id", "app-view"], ["tabindex", "-1"]])),
    makeNode("div", new Map([["id", "app-live-region"]])),
    makeNode("div", new Map([["id", "dup-live-region"]])),
    dupDialogNode,
    makeNode("div", new Map([["id", "header-actions"]])),
    makeNode("div", new Map([["id", "theme-switcher"]])),
    makeNode("button", new Map([["id", "brand-home-btn"]])),
  ];

  let blobCounter = 0;
  const createdBlobUrls = [];
  const revokedBlobUrls = [];
  let customFetch = null;
  const windowListeners = new Map();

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
    showSnack: () => {},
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
    navigator: { clipboard: { writeText: async () => {} } },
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
      renderDuplicateCompareContent,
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
    assert.equal(url, "/api/sessions/sess-diarized-1/speakers");
    assert.equal(init.method, "PATCH");
    assert.deepEqual(JSON.parse(init.body), { speaker_labels: { "0": "Alice" } });
    return {
      ok: true,
      status: 200,
      json: async () => ({
        Session: { ...session, speaker_labels: { "0": "Alice" } },
        segments: [
          { ...segments[0], speaker: "Alice" },
          segments[1],
        ],
      }),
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
    assert.equal(url, "/api/sessions/sess-diarized-1/speakers");
    assert.equal(init.method, "PATCH");
    assert.deepEqual(JSON.parse(init.body), { speaker_labels: { "1": "Bob" } });
    return {
      ok: true,
      status: 200,
      json: async () => ({
        Session: { ...session, speaker_labels: { "0": "Alice", "1": "Bob" } },
        segments: [
          { ...segments[0], speaker: "Alice" },
          { ...segments[1], speaker: "Bob" },
        ],
      }),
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
		"firebase-app-compat.js",
		"firebase-auth-compat.js",
		"authDisabled: false",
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
  assert.equal(playBtn0.getAttribute("aria-label"), "Play 0.0s to 14.2s");
  assert.equal(playBtn0.getAttribute("data-start"), "0");

  // Second turn
  const speakerBtn1 = cards[1].querySelector(".turn-speaker-btn");
  const playBtn1 = cards[1].querySelector(".turn-play-btn");
  assert.equal(speakerBtn1.getAttribute("aria-label"), "Speaker 2, rename speaker");
  assert.equal(playBtn1.getAttribute("aria-label"), "Play 14.5s to 29.8s");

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
