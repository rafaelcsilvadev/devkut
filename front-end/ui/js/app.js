/* devkut base layout script. UI only: mock data, no network calls. */
(() => {
  "use strict";

  // Rules mirrored from the API contract (openapi.yaml).
  const RULES = {
    username: /^[a-zA-Z0-9_]{3,30}$/,
    emailMax: 254,
    passwordMin: 8,
    passwordMaxBytes: 72,
    postMax: 280,
  };

  const $ = (sel, root = document) => root.querySelector(sel);
  const codePoints = (s) => [...s].length;
  const byteLength = (s) => new TextEncoder().encode(s).length;

  function toast(message) {
    const el = $("#toast");
    if (!el) return;
    el.textContent = message;
    el.classList.add("is-visible");
    setTimeout(() => el.classList.remove("is-visible"), 2500);
  }

  function setError(form, name, message) {
    const slot = $(`[data-error-for="${name}"]`, form);
    const input = form.elements[name];
    if (slot) slot.textContent = message || "";
    if (input) input.setAttribute("aria-invalid", message ? "true" : "false");
  }

  function validate(form, rules) {
    let ok = true;
    for (const [name, check] of Object.entries(rules)) {
      const message = check(form.elements[name].value);
      setError(form, name, message);
      if (message) ok = false;
    }
    return ok;
  }

  const checks = {
    username: (v) => (RULES.username.test(v.trim()) ? "" : "Use 3 a 30 letras, números ou _."),
    email: (v) =>
      /^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(v.trim()) && v.length <= RULES.emailMax ? "" : "Informe um e-mail válido.",
    password: (v) =>
      v.length < RULES.passwordMin
        ? "A senha precisa de ao menos 8 caracteres."
        : byteLength(v) > RULES.passwordMaxBytes
          ? "A senha passa de 72 bytes."
          : "",
    loginPassword: (v) => (v ? "" : "Informe a senha."),
  };

  /* ---------- Auth pages ---------- */
  function initAuth(form, rules, target) {
    form.addEventListener("submit", (e) => {
      e.preventDefault();
      if (!validate(form, rules)) return;
      // TODO: call the API (front-end service). For now, go straight to the feed.
      location.href = target;
    });
  }

  /* ---------- Feed ---------- */
  const MOCK = [
    { id: "1", text: "Primeiro post no devkut! 🎉", author: "rafael", ago: 2, likes: 3, liked: true },
    { id: "2", text: "Go + htmx é uma combinação muito boa para projetos pequenos.", author: "ana_dev", ago: 45, likes: 12, liked: false },
    { id: "3", text: "Testes antes do código. Sempre ver vermelho primeiro.", author: "bia", ago: 180, likes: 0, liked: false },
  ];

  function timeAgo(minutes) {
    if (minutes < 1) return "agora";
    if (minutes < 60) return `${minutes} min`;
    if (minutes < 1440) return `${Math.floor(minutes / 60)} h`;
    return `${Math.floor(minutes / 1440)} d`;
  }

  function renderPost(post) {
    const node = $("#post-template").content.firstElementChild.cloneNode(true);
    $(".avatar", node).textContent = post.author[0];
    $(".post__author", node).textContent = `@${post.author}`;
    $(".post__time", node).textContent = timeAgo(post.ago);
    $(".post__text", node).textContent = post.text; // textContent: never innerHTML
    const like = $(".like", node);
    const count = $(".like__count", node);
    const paint = () => {
      like.setAttribute("aria-pressed", String(post.liked));
      count.textContent = post.likes;
    };
    like.addEventListener("click", () => {
      post.liked = !post.liked;
      post.likes += post.liked ? 1 : -1;
      paint();
    });
    paint();
    return node;
  }

  function initFeed() {
    const feed = $("#feed");
    const form = $("#post-form");
    const input = $("#post-text");
    const counter = $("#post-counter");
    const submit = $("#post-submit");
    const more = $("#load-more");

    const show = (posts) => {
      feed.replaceChildren(...posts.map(renderPost));
      if (!posts.length) feed.innerHTML = '<p class="empty">Nada por aqui ainda. Publique o primeiro post.</p>';
    };
    const posts = [...MOCK];
    show(posts);
    more.hidden = true; // no more pages in the mock

    const update = () => {
      const left = RULES.postMax - codePoints(input.value);
      counter.textContent = left;
      counter.classList.toggle("is-near", left <= 20 && left >= 0);
      counter.classList.toggle("is-over", left < 0);
      submit.disabled = !input.value.trim() || left < 0;
    };
    input.addEventListener("input", update);

    form.addEventListener("submit", (e) => {
      e.preventDefault();
      const text = input.value.trim();
      if (!text || codePoints(text) > RULES.postMax) return;
      // TODO: POST /posts through the front-end service.
      posts.unshift({ id: String(Date.now()), text, author: "voce", ago: 0, likes: 0, liked: false });
      show(posts);
      form.reset();
      update();
      toast("Post publicado");
    });
    update();
  }

  /* ---------- Boot ---------- */
  const login = $('[data-page="login"]');
  const register = $('[data-page="register"]');
  if (login) initAuth(login, { email: checks.email, password: checks.loginPassword }, "index.html");
  if (register) initAuth(register, { username: checks.username, email: checks.email, password: checks.password }, "login.html");
  if (document.body.dataset.page === "feed") initFeed();
})();
