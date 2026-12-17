"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");

const scriptPath = path.join(__dirname, "..", "..", "static", "likes.js");
const likes = require(scriptPath);

const ID = "0b9a7c1e-5d3f-4a2b-8c6d-1e2f3a4b5c6d";

// Fake element: attributes map, text content, children found by selector.
function el(attrs = {}, text = "") {
  const a = { ...attrs };
  return {
    textContent: text,
    children: {},
    getAttribute: (n) => (n in a ? a[n] : null),
    setAttribute: (n, v) => {
      a[n] = String(v);
    },
    hasAttribute: (n) => n in a,
    querySelector(sel) {
      return this.children[sel] || null;
    },
  };
}

function makeForm({ liked, count }) {
  const form = el({
    "data-like": "",
    action: liked ? `/posts/${ID}/unlike` : `/posts/${ID}/like`,
    "hx-post": liked ? `/posts/${ID}/unlike` : `/posts/${ID}/like`,
    "data-like-url": `/posts/${ID}/like`,
    "data-unlike-url": `/posts/${ID}/unlike`,
    "data-label-add": "ADD TEXT",
    "data-label-remove": "REMOVE TEXT",
    "data-failed": "FAILED TEXT",
  });
  const button = el({ "aria-pressed": liked ? "true" : "false" });
  const countEl = el({}, String(count));
  const label = el({}, liked ? "REMOVE TEXT" : "ADD TEXT");
  const alert = el({ role: "alert", "data-like-alert": "" }, "");
  form.children = {
    "button.like": button,
    "button": button,
    ".like__count": countEl,
    "[data-like-label]": label,
    "[data-like-alert]": alert,
  };
  return { form, button, countEl, label, alert };
}

const before = (form) => likes.onBefore({ target: form, detail: { elt: form } });
const after = (form, successful) =>
  likes.onAfter({ target: form, detail: { elt: form, successful } });

function snapshotOf(f) {
  return {
    pressed: f.button.getAttribute("aria-pressed"),
    label: f.label.textContent,
    count: f.countEl.textContent,
    action: f.form.getAttribute("action"),
    hxPost: f.form.getAttribute("hx-post"),
  };
}

test("nextState: unliked 4 becomes liked 5", () => {
  assert.deepEqual(likes.nextState({ liked: false, count: 4 }), { liked: true, count: 5 });
});

test("nextState: liked 5 becomes unliked 4", () => {
  assert.deepEqual(likes.nextState({ liked: true, count: 5 }), { liked: false, count: 4 });
});

test("nextState: liked 1 becomes unliked 0", () => {
  assert.deepEqual(likes.nextState({ liked: true, count: 1 }), { liked: false, count: 0 });
});

test("nextState: liked 0 becomes unliked 0, never negative", () => {
  assert.deepEqual(likes.nextState({ liked: true, count: 0 }), { liked: false, count: 0 });
});

test("read: gets liked and count from the DOM", () => {
  const f = makeForm({ liked: true, count: 7 });
  assert.deepEqual(likes.read(f.form), { liked: true, count: 7 });
});

test("onBefore: flips a unliked form to liked", () => {
  const f = makeForm({ liked: false, count: 4 });
  before(f.form);
  assert.equal(f.button.getAttribute("aria-pressed"), "true");
  assert.equal(f.label.textContent, "REMOVE TEXT");
  assert.equal(f.countEl.textContent, "5");
  assert.equal(f.form.getAttribute("action"), `/posts/${ID}/unlike`);
  assert.equal(f.form.getAttribute("hx-post"), `/posts/${ID}/unlike`);
});

test("onBefore: flips a liked form to unliked", () => {
  const f = makeForm({ liked: true, count: 5 });
  before(f.form);
  assert.equal(f.button.getAttribute("aria-pressed"), "false");
  assert.equal(f.label.textContent, "ADD TEXT");
  assert.equal(f.countEl.textContent, "4");
  assert.equal(f.form.getAttribute("action"), `/posts/${ID}/like`);
  assert.equal(f.form.getAttribute("hx-post"), `/posts/${ID}/like`);
});

test("onBefore: empties the alert slot", () => {
  const f = makeForm({ liked: false, count: 1 });
  f.alert.textContent = "old alert";
  before(f.form);
  assert.equal(f.alert.textContent, "");
});

test("onAfter successful: state stays optimistic and no alert", () => {
  const f = makeForm({ liked: false, count: 4 });
  before(f.form);
  const flipped = snapshotOf(f);
  after(f.form, true);
  assert.deepEqual(snapshotOf(f), flipped);
  assert.equal(f.alert.textContent, "");
});

test("onAfter failed: restores the snapshot and shows the failed text", () => {
  const f = makeForm({ liked: false, count: 4 });
  const original = snapshotOf(f);
  before(f.form);
  after(f.form, false);
  assert.deepEqual(snapshotOf(f), original);
  assert.equal(f.alert.textContent, "FAILED TEXT");
});

test("onAfter failed on an unlike restores the liked state", () => {
  const f = makeForm({ liked: true, count: 1 });
  const original = snapshotOf(f);
  before(f.form);
  after(f.form, false);
  assert.deepEqual(snapshotOf(f), original);
});

test("a second failure leaves one alert text, a new click empties it", () => {
  const f = makeForm({ liked: false, count: 4 });
  before(f.form);
  after(f.form, false);
  before(f.form);
  assert.equal(f.alert.textContent, "");
  after(f.form, false);
  assert.equal(f.alert.textContent, "FAILED TEXT");
});

test("events from elements without data-like are ignored", () => {
  const other = el({ id: "x" });
  assert.doesNotThrow(() => {
    likes.onBefore({ target: other, detail: { elt: other } });
    likes.onAfter({ target: other, detail: { elt: other, successful: false } });
  });
});

test("init registers exactly the three htmx listeners on the given object", () => {
  const calls = [];
  const doc = { addEventListener: (name, fn) => calls.push([name, fn]) };
  likes.init(doc);
  assert.equal(calls.length, 3);
  assert.deepEqual(
    calls.map((c) => c[0]).sort(),
    ["htmx:afterRequest", "htmx:beforeRequest", "htmx:configRequest"],
  );
  const byName = Object.fromEntries(calls);
  assert.equal(byName["htmx:beforeRequest"], likes.onBefore);
  assert.equal(byName["htmx:afterRequest"], likes.onAfter);
  assert.equal(byName["htmx:configRequest"], likes.onConfig);
});

// htmx fixes the request path when it processes the element, so a later change
// of hx-post is ignored. The request must go to the form's current action.
test("the request goes to the current action, not the path htmx captured", () => {
  const f = makeForm({ liked: true, count: 3 }); // an earlier click flipped it: action is /unlike
  const evt = {
    target: f.form,
    detail: { elt: f.form, verb: "post", path: `/posts/${ID}/like` },
  };
  likes.onConfig(evt);
  assert.equal(evt.detail.path, `/posts/${ID}/unlike`);
});

test("a second click after an undo goes back to /like", () => {
  const f = makeForm({ liked: false, count: 3 }); // an undo flipped it back: action is /like
  const evt = {
    target: f.form,
    detail: { elt: f.form, verb: "post", path: `/posts/${ID}/unlike` },
  };
  likes.onConfig(evt);
  assert.equal(evt.detail.path, `/posts/${ID}/like`);
});

test("configRequest from elements without data-like keeps its path", () => {
  const other = el({ id: "x", action: "/elsewhere" });
  const evt = { target: other, detail: { elt: other, verb: "post", path: "/keep" } };
  likes.onConfig(evt);
  assert.equal(evt.detail.path, "/keep");
});

test("the script has no fetch, no XMLHttpRequest and no Portuguese text", () => {
  const src = fs.readFileSync(scriptPath, "utf8");
  assert.doesNotMatch(src, /\bfetch\s*\(/);
  assert.doesNotMatch(src, /XMLHttpRequest/);
  assert.doesNotMatch(src, /[À-ÿ]/);
  assert.doesNotMatch(src, /\b(Curtir|Descurtir|curtida|Não foi possível)\b/i);
});
