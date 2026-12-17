// Optimistic like button: flips before the request, undoes on failure.
// htmx stays the transport; this file only reacts to its events.
(function () {
  "use strict";

  function nextState(s) {
    if (s.liked) {
      return { liked: false, count: Math.max(0, s.count - 1) };
    }
    return { liked: true, count: s.count + 1 };
  }

  function read(form) {
    var pressed = form.querySelector("button").getAttribute("aria-pressed");
    var count = parseInt(form.querySelector(".like__count").textContent, 10);
    return { liked: pressed === "true", count: isNaN(count) ? 0 : count };
  }

  function apply(form, s) {
    var url = form.getAttribute(s.liked ? "data-unlike-url" : "data-like-url");
    form.querySelector("button").setAttribute("aria-pressed", s.liked ? "true" : "false");
    form.querySelector("[data-like-label]").textContent = form.getAttribute(
      s.liked ? "data-label-remove" : "data-label-add",
    );
    form.querySelector(".like__count").textContent = String(s.count);
    form.setAttribute("action", url);
    form.setAttribute("hx-post", url);
  }

  function likeForm(evt) {
    var elt = (evt.detail && evt.detail.elt) || evt.target;
    if (!elt || typeof elt.hasAttribute !== "function" || !elt.hasAttribute("data-like")) {
      return null;
    }
    return elt;
  }

  // htmx fixes the path when it processes the element, so a later change of
  // hx-post is ignored. Send the request to the form's current action instead.
  function onConfig(evt) {
    var form = likeForm(evt);
    if (!form) return;
    evt.detail.path = form.getAttribute("action");
  }

  function onBefore(evt) {
    var form = likeForm(evt);
    if (!form) return;
    var before = read(form);
    form.likeSnapshot = before;
    form.querySelector("[data-like-alert]").textContent = "";
    apply(form, nextState(before));
  }

  function onAfter(evt) {
    var form = likeForm(evt);
    if (!form || evt.detail.successful || !form.likeSnapshot) return;
    apply(form, form.likeSnapshot);
    form.querySelector("[data-like-alert]").textContent = form.getAttribute("data-failed");
  }

  function init(doc) {
    doc.addEventListener("htmx:configRequest", onConfig);
    doc.addEventListener("htmx:beforeRequest", onBefore);
    doc.addEventListener("htmx:afterRequest", onAfter);
  }

  var api = { nextState: nextState, read: read, apply: apply, onConfig: onConfig, onBefore: onBefore, onAfter: onAfter, init: init };

  if (typeof module !== "undefined" && module.exports) {
    module.exports = api;
  }
  if (typeof document !== "undefined") {
    init(document);
  }
})();
