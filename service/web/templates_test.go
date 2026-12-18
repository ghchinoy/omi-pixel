package web

import (
	"bytes"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

var (
	moduleScriptRe = regexp.MustCompile(`(?s)<script type="module">(.*?)</script>`)
	esmImportRe    = regexp.MustCompile(`(?s)import\s*\{.*?\}\s*from\s*"[^"]+";`)
)

func extractInlineScript(t *testing.T) string {
	t.Helper()

	tmpl, err := ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates() error = %v", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, WebConfig{AuthDisabled: false}); err != nil {
		t.Fatalf("tmpl.Execute() error = %v", err)
	}

	matches := moduleScriptRe.FindStringSubmatch(buf.String())
	if len(matches) < 2 {
		t.Fatalf("could not find <script type=\"module\"> block in rendered SPA HTML")
	}

	script := esmImportRe.ReplaceAllString(matches[1], "")
	return strings.TrimSpace(script)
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
  const elements = new Map();
  for (const id of [
    "app-view",
    "app-live-region",
    "dup-live-region",
    "dup-compare-dialog",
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
    showSnack: () => {},
    fetch: async () => ({
      ok: true,
      status: 200,
      json: async () => apiSessions,
    }),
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
      activateView,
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
    elements,
    document: sandbox.document,
    setApiSessions(next) { apiSessions = next; },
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
		`from "https://esm.sh/@ghchinoy/lustrous-lit@0.3.1"`,
		`<h1 class="brand-heading">`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered SPA HTML missing %q", want)
		}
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
	inlineScript := extractInlineScript(t)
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
