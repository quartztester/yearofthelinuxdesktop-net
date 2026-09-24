/*
 * Year of the Linux Desktop: behaviour. Everything here is progressive
 * enhancement; the page reads fine without it (default theme, all content
 * visible, anchors work, the distro quiz falls back to its quick-picks table).
 */
(function () {
	"use strict";

	var root = document.documentElement;
	var $ = function (sel, el) { return (el || document).querySelector(sel); };
	var $$ = function (sel, el) { return Array.prototype.slice.call((el || document).querySelectorAll(sel)); };

	/* ---------- themes ("rices") ----------
	 * To add a theme: add its CSS blocks to themes.css and an entry here. */
	var THEMES = [
		{ id: "tokyo-night", dark: "Tokyo Night", light: "Tokyo Night Day" },
		{ id: "catppuccin", dark: "Catppuccin Mocha", light: "Catppuccin Latte" },
		{ id: "dracula", dark: "Dracula", light: "Alucard" },
		{ id: "signal", dark: "Praxical Signal", light: "Praxical Signal Light" }
	];
	var DEFAULT_THEME = "signal";

	function store(key, value) {
		try { localStorage.setItem(key, value); } catch (e) { /* private mode */ }
	}

	function findTheme(id) {
		for (var i = 0; i < THEMES.length; i++) if (THEMES[i].id === id) return THEMES[i];
		return null;
	}

	function current() {
		var t = findTheme(root.getAttribute("data-theme")) || findTheme(DEFAULT_THEME);
		return { theme: t, mode: root.getAttribute("data-mode") === "light" ? "light" : "dark" };
	}

	function applyTheme(id, mode, persist) {
		var t = findTheme(id) || findTheme(DEFAULT_THEME);
		root.setAttribute("data-theme", t.id);
		root.setAttribute("data-mode", mode);
		if (persist) {
			store("yotld-theme", t.id);
			store("yotld-mode", mode);
		}
		syncThemeUI();
	}

	function syncThemeUI() {
		var c = current();
		var name = c.theme[c.mode];
		$$("[data-live='theme']").forEach(function (el) { el.textContent = name + " [" + c.mode + "]"; });
		$$(".rice-name").forEach(function (el) { el.textContent = name; });
		$$(".rice-option").forEach(function (btn) {
			var t = findTheme(btn.getAttribute("data-pick"));
			btn.setAttribute("aria-pressed", t && t.id === c.theme.id ? "true" : "false");
			btn.setAttribute("data-mode", c.mode);
			var label = btn.querySelector(".rice-label");
			if (label && t) label.textContent = t[c.mode];
		});
		$$("[data-set-mode]").forEach(function (btn) {
			btn.setAttribute("aria-pressed", btn.getAttribute("data-set-mode") === c.mode ? "true" : "false");
		});
		$$(".mode-btn").forEach(function (btn) {
			var toLight = c.mode === "dark";
			btn.setAttribute("aria-label", toLight ? "Switch to light mode" : "Switch to dark mode");
			btn.setAttribute("title", toLight ? "Light mode" : "Dark mode");
			var icon = btn.querySelector("i");
			if (icon) icon.className = toLight ? "bx bx-sun" : "bx bx-moon";
		});
	}

	function initTheme() {
		if (!findTheme(root.getAttribute("data-theme"))) root.setAttribute("data-theme", DEFAULT_THEME);
		if (root.getAttribute("data-mode") !== "light") root.setAttribute("data-mode", "dark");

		var list = $(".rice-options");
		if (list) THEMES.forEach(function (t) {
			var li = document.createElement("li");
			// each option is painted in its own theme so it previews itself
			li.innerHTML = "<button type='button' class='rice-option' data-pick='" + t.id + "' data-theme='" + t.id + "'>" +
				"<span class='rice-label'></span>" +
				"<span class='swatch-row' aria-hidden='true'><i></i><i></i><i></i><i></i><i></i><i></i></span>" +
				"<i class='bx bx-check rice-check' aria-hidden='true'></i></button>";
			list.appendChild(li);
		});
		syncThemeUI();

		var rice = $(".rice"), btn = $(".rice-btn"), menu = $("#rice-menu");
		if (rice && btn && menu) {
			var setOpen = function (open) {
				menu.hidden = !open;
				btn.setAttribute("aria-expanded", open ? "true" : "false");
				if (open) {
					var pressed = menu.querySelector(".rice-option[aria-pressed='true']");
					if (pressed) pressed.focus();
				}
			};
			btn.addEventListener("click", function () { setOpen(menu.hidden); });
			menu.addEventListener("click", function (e) {
				var opt = e.target.closest(".rice-option");
				if (opt) { applyTheme(opt.getAttribute("data-pick"), current().mode, true); return; }
				var mode = e.target.closest("[data-set-mode]");
				if (mode) applyTheme(current().theme.id, mode.getAttribute("data-set-mode"), true);
			});
			document.addEventListener("click", function (e) {
				if (!menu.hidden && !rice.contains(e.target)) setOpen(false);
			});
			document.addEventListener("keydown", function (e) {
				if (e.key === "Escape" && !menu.hidden) { setOpen(false); btn.focus(); }
			});
		}
		$$(".mode-btn").forEach(function (b) {
			b.addEventListener("click", function () {
				var c = current();
				applyTheme(c.theme.id, c.mode === "dark" ? "light" : "dark", true);
			});
		});
	}

	/* ---------- toast + live region ---------- */
	var toastTimer;
	function toast(html, plain) {
		var el = $(".toast");
		if (!el) {
			el = document.createElement("div");
			el.className = "toast";
			el.setAttribute("aria-hidden", "true");
			document.body.appendChild(el);
		}
		el.innerHTML = "<i class='bx bx-check-circle' aria-hidden='true'></i><span>" + html + "</span>";
		el.classList.add("is-shown");
		clearTimeout(toastTimer);
		toastTimer = setTimeout(function () { el.classList.remove("is-shown"); }, 2200);
		announce(plain);
	}

	function announce(msg) {
		var live = $("#announcer");
		if (!live) return;
		live.textContent = "";
		setTimeout(function () { live.textContent = msg; }, 30);
	}

	function escapeHTML(s) {
		return s.replace(/[&<>"]/g, function (c) { return { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]; });
	}

	function copyText(text) {
		if (navigator.clipboard && window.isSecureContext) return navigator.clipboard.writeText(text);
		return new Promise(function (resolve, reject) {
			var ta = document.createElement("textarea");
			ta.value = text;
			ta.setAttribute("readonly", "");
			ta.style.position = "fixed";
			ta.style.opacity = "0";
			document.body.appendChild(ta);
			ta.select();
			try { document.execCommand("copy") ? resolve() : reject(new Error("copy failed")); }
			catch (err) { reject(err); }
			document.body.removeChild(ta);
		});
	}

	/* ---------- sidebar: drawer on small screens ---------- */
	function initSidebar() {
		var side = $(".sidebar"), scrim = $(".scrim"), menuBtn = $(".menu-btn"), closeBtn = $(".side-close");
		if (!side || !menuBtn) return;
		function setOpen(open) {
			side.classList.toggle("is-open", open);
			if (scrim) scrim.hidden = !open;
			menuBtn.setAttribute("aria-expanded", open ? "true" : "false");
			if (open) {
				var cur = side.querySelector(".ws-item.is-current .ws-link") || side.querySelector(".ws-link");
				if (cur) cur.focus();
			}
		}
		menuBtn.addEventListener("click", function () { setOpen(!side.classList.contains("is-open")); });
		if (closeBtn) closeBtn.addEventListener("click", function () { setOpen(false); menuBtn.focus(); });
		if (scrim) scrim.addEventListener("click", function () { setOpen(false); });
		side.addEventListener("click", function (e) {
			if (e.target.closest(".side-nav a") && side.classList.contains("is-open")) setOpen(false);
		});
		document.addEventListener("keydown", function (e) {
			if (e.key === "Escape" && side.classList.contains("is-open")) { setOpen(false); menuBtn.focus(); }
		});
	}

	/* ---------- scroll tracking: sections, sub-sections, rail, category strip ---------- */
	function trackScroll() {
		if (!("IntersectionObserver" in window)) return;
		var line = { rootMargin: "-30% 0px -69% 0px" };
		var label = $(".ws-current");
		var items = $$(".ws-item");
		var byId = {};
		items.forEach(function (li) { byId[li.querySelector(".ws-link").getAttribute("href").slice(1)] = li; });

		// keep the active entry of a long, scrollable sub-list in view
		function reveal(a) {
			var box = a.closest(".sub-list--long");
			if (box && box.offsetParent && box.scrollHeight > box.clientHeight + 4) {
				box.scrollTop = a.offsetTop - box.clientHeight / 2 + a.offsetHeight / 2;
			}
		}
		function setSection(id) {
			items.forEach(function (li) { li.classList.toggle("is-current", li === byId[id]); });
			var li = byId[id];
			if (label) label.textContent = li ? li.querySelector(".ws-label").textContent : "";
			var active = li && li.querySelector(".sub-list a[aria-current]");
			if (active) reveal(active);
		}
		var secIO = new IntersectionObserver(function (entries) {
			entries.forEach(function (en) { if (en.isIntersecting) setSection(en.target.id); });
		}, line);
		$$("main > .sec[id]").forEach(function (s) { secIO.observe(s); });
		var hero = $(".hero");
		if (hero) new IntersectionObserver(function (en) {
			if (en[0].isIntersecting) setSection("");
		}, line).observe(hero);

		// sub-section links in the sidebar and the apps category strip
		var subLinks = $$(".sub-list a, .cats .cat[href^='#']");
		var subTargets = {};
		subLinks.forEach(function (a) {
			var id = a.getAttribute("href").slice(1);
			(subTargets[id] = subTargets[id] || []).push(a);
		});
		var strip = $(".cats");
		var subIO = new IntersectionObserver(function (entries) {
			entries.forEach(function (en) {
				if (!en.isIntersecting) return;
				var links = subTargets[en.target.id] || [];
				var lists = links.map(function (a) { return a.closest("ul, ol"); });
				subLinks.forEach(function (a) {
					if (lists.indexOf(a.closest("ul, ol")) !== -1) a.removeAttribute("aria-current");
				});
				links.forEach(function (a) {
					a.setAttribute("aria-current", "true");
					if (strip && strip.contains(a)) {
						var li = a.parentElement;
						strip.scrollTo({ left: li.offsetLeft - strip.clientWidth / 2 + li.clientWidth / 2, behavior: "smooth" });
					} else {
						reveal(a);
					}
				});
			});
		}, line);
		Object.keys(subTargets).forEach(function (id) {
			var t = document.getElementById(id);
			if (t) subIO.observe(t);
		});

		// the guide's own step rail
		var railLinks = $$(".rail > ol > li > a");
		var rail = $(".rail");
		var steps = railLinks.map(function (a) { return document.getElementById(a.getAttribute("href").slice(1)); });
		var railIO = new IntersectionObserver(function (entries) {
			entries.forEach(function (en) {
				if (!en.isIntersecting) return;
				var idx = steps.indexOf(en.target);
				railLinks.forEach(function (a, i) {
					if (i === idx) a.setAttribute("aria-current", "step");
					else a.removeAttribute("aria-current");
					a.classList.toggle("is-done", i < idx);
				});
				var a = railLinks[idx];
				if (rail && a && rail.scrollWidth > rail.clientWidth) {
					rail.scrollTo({ left: a.offsetLeft - 16, behavior: "smooth" });
				}
			});
		}, line);
		steps.forEach(function (s) { if (s) railIO.observe(s); });
	}

	/* ---------- copy-a-link anchors on headings ---------- */
	function initAnchors() {
		var pairs = [];
		$$("main > .sec[id]").forEach(function (s) { pairs.push([s.querySelector(".sec-title"), s.id]); });
		$$(".sub-head[id]").forEach(function (h) { pairs.push([h.querySelector(".sub-title"), h.id]); });
		$$(".step[id]").forEach(function (s) { pairs.push([s.querySelector(".step-title"), s.id]); });
		$$(".shelf[id]").forEach(function (s) { pairs.push([s.querySelector(".shelf-title"), s.id]); });
		$$("h3[id], h4[id]").forEach(function (h) { pairs.push([h, h.id]); });
		pairs.forEach(function (p) {
			var h = p[0], id = p[1];
			if (!h || h.querySelector(".h-anchor")) return;
			var a = document.createElement("a");
			a.className = "h-anchor";
			a.href = "#" + id;
			a.setAttribute("aria-label", "Copy a link to this section");
			a.setAttribute("title", "Copy link");
			a.innerHTML = "<i class='bx bx-link' aria-hidden='true'></i>";
			h.appendChild(a);
		});
		document.addEventListener("click", function (e) {
			var a = e.target.closest(".h-anchor");
			if (!a) return;
			var url = location.href.split("#")[0] + a.getAttribute("href");
			copyText(url).then(function () {
				toast("Link copied", "Link copied to the clipboard");
			}, function () { /* navigation still updates the address bar */ });
		});
	}

	/* ---------- keyboard: workspaces and search ---------- */
	function initKeys() {
		document.addEventListener("keydown", function (e) {
			if (e.defaultPrevented || e.ctrlKey || e.metaKey || e.altKey) return;
			var t = e.target;
			if (t && t.closest && t.closest("input, textarea, select, [contenteditable='true']")) return;
			if (/^[0-9]$/.test(e.key)) {
				var link = $(".ws-link[data-key='" + e.key + "']");
				if (link) { e.preventDefault(); link.click(); }
			} else if (e.key === "/") {
				var s = $("#app-search");
				if (s) {
					e.preventDefault();
					var bar = s.closest(".apps-bar");
					var apps = $("#apps");
					if (apps && apps.getBoundingClientRect().top > window.innerHeight) apps.scrollIntoView();
					s.focus({ preventScroll: !!bar });
				}
			}
		});
	}

	/* ---------- copy install commands ---------- */
	function initCopy() {
		document.addEventListener("click", function (e) {
			var btn = e.target.closest(".cmd-copy[data-command]");
			if (!btn) return;
			var cmd = btn.getAttribute("data-command");
			copyText(cmd).then(function () {
				var icon = btn.querySelector("i");
				btn.classList.add("is-copied");
				if (icon) icon.className = "bx bx-check";
				toast("Copied <code>" + escapeHTML(cmd) + "</code>", "Copied: " + cmd);
				clearTimeout(btn._t);
				btn._t = setTimeout(function () {
					btn.classList.remove("is-copied");
					if (icon) icon.className = "bx bx-terminal";
				}, 1600);
			}, function () { announce("Couldn't copy. The command is: " + cmd); });
		});
	}

	/* ---------- apps: search + filters ---------- */
	function initApps() {
		var section = $("#apps"), input = $("#app-search");
		if (!section || !input) return;
		var tiles = $$(".shelf .pkg", section).map(function (el) {
			var cmd = el.querySelector("[data-command]");
			return {
				el: el,
				text: (el.textContent + " " + (cmd ? cmd.getAttribute("data-command") : "")).toLowerCase().replace(/\s+/g, " "),
				flags: (el.getAttribute("data-flags") || "").split(" ")
			};
		});
		var cats = {};
		$$(".cats .cat[href^='#apps-']", section).forEach(function (a) {
			cats[a.getAttribute("href").slice(1)] = { li: a.parentElement, n: a.querySelector(".cat-n") };
		});
		var shelves = $$(".shelf[id]", section).map(function (el) {
			var count = el.querySelector(".shelf-count");
			return {
				el: el,
				count: count,
				original: count ? count.textContent : "",
				tiles: tiles.filter(function (t) { return el.contains(t.el); }),
				folds: $$(".fold", el),
				cat: cats[el.id]
			};
		});
		var filters = $$(".filter[data-filter]", section);
		var countEl = $(".apps-count", section), empty = $(".apps-empty", section);
		var total = tiles.length;
		input.placeholder = "Search " + total + " apps";

		function run() {
			var terms = input.value.toLowerCase().trim().split(/\s+/).filter(Boolean);
			var active = filters.filter(function (f) { return f.getAttribute("aria-pressed") === "true"; })
				.map(function (f) { return f.getAttribute("data-filter"); });
			var filtering = terms.length > 0 || active.length > 0;
			var shown = 0;
			tiles.forEach(function (t) {
				var ok = terms.every(function (w) { return t.text.indexOf(w) !== -1; }) &&
					active.every(function (f) { return t.flags.indexOf(f) !== -1; });
				t.el.hidden = !ok;
				if (ok) shown++;
			});
			shelves.forEach(function (s) {
				var n = s.tiles.filter(function (t) { return !t.el.hidden; }).length;
				s.el.hidden = filtering && n === 0;
				if (s.count) s.count.textContent = filtering ? n + " of " + s.tiles.length + " apps" : s.original;
				if (filtering) s.folds.forEach(function (f) { if (f.querySelector(".pkg:not([hidden])")) f.open = true; });
				if (s.cat) {
					s.cat.li.hidden = filtering && n === 0;
					if (s.cat.n) s.cat.n.textContent = filtering ? n : s.tiles.length;
				}
			});
			if (countEl) countEl.textContent = filtering ? shown + " of " + total + " apps" : total + " apps";
			if (empty) empty.hidden = shown !== 0;
		}

		var timer;
		input.addEventListener("input", function () { clearTimeout(timer); timer = setTimeout(run, 90); });
		input.addEventListener("keydown", function (e) {
			if (e.key === "Escape" && input.value) { input.value = ""; run(); }
		});
		filters.forEach(function (f) {
			f.addEventListener("click", function () {
				f.setAttribute("aria-pressed", f.getAttribute("aria-pressed") === "true" ? "false" : "true");
				run();
			});
		});
		section.addEventListener("click", function (e) {
			if (!e.target.closest("[data-clear]")) return;
			input.value = "";
			filters.forEach(function (f) { f.setAttribute("aria-pressed", "false"); });
			run();
			input.focus();
		});

		// keep anchored categories clear of the sticky toolbar
		var bar = $(".apps-bar", section);
		if (bar && "ResizeObserver" in window) {
			new ResizeObserver(function () {
				var sticky = getComputedStyle(bar).position === "sticky";
				root.style.setProperty("--apps-bar-h", sticky ? bar.offsetHeight + 12 + "px" : "0px");
			}).observe(bar);
		}
		run();
	}

	/* ---------- hero terminal ---------- */
	function initTerminal() {
		var term = $(".term[data-typing]");
		if (!term) return;
		if (window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
		var steps = $$("[data-reveal]", term);
		if (!steps.length) return;
		term.classList.add("is-typing");
		term.setAttribute("aria-busy", "true");

		function type(el, done) {
			var text = el.textContent, i = 0;
			el.textContent = "";
			(function tick() {
				el.textContent = text.slice(0, ++i);
				if (i < text.length) setTimeout(tick, 45 + Math.random() * 45);
				else setTimeout(done, 250);
			})();
		}
		var k = 0;
		(function next() {
			if (k >= steps.length) {
				term.classList.remove("is-typing");
				term.removeAttribute("aria-busy");
				return;
			}
			var el = steps[k++];
			el.classList.add("is-shown");
			var typed = el.querySelector("[data-type]");
			if (typed) type(typed, next);
			else setTimeout(next, parseInt(el.getAttribute("data-reveal"), 10) || 0);
		})();
	}

	/* ---------- distro quiz ----------
	 * Every answer adds points to candidate distros (data in #quiz-data);
	 * the result is the best match plus two alternatives, each with the
	 * reasons that earned its points. Skipping a question scores nothing. */
	function initQuiz() {
		var box = $("[data-quiz]"), dataEl = $("#quiz-data");
		if (!box || !dataEl) return;
		var data;
		try { data = JSON.parse(dataEl.textContent); } catch (e) { return; }
		var app = $(".quiz-app", box), picks = $(".quiz-picks", box);
		var Q = data.questions, C = data.candidates;
		var answers = [];
		var pos = 0;
		app.hidden = false;
		if (picks) picks.open = false;

		function h(tag, attrs, html) {
			var el = document.createElement(tag);
			Object.keys(attrs || {}).forEach(function (k) { el.setAttribute(k, attrs[k]); });
			if (html != null) el.innerHTML = html;
			return el;
		}

		function renderQuestion(focus) {
			var q = Q[pos];
			app.innerHTML = "";
			var prog = h("div", { "class": "quiz-progress" }, "<span>Question " + (pos + 1) + " of " + Q.length + "</span><span class='quiz-meter' style='--p:" + Math.round(pos / Q.length * 100) + "%'></span>");
			var title = h("h4", { "class": "quiz-q", tabindex: "-1" }, escapeHTML(q.text));
			app.appendChild(prog);
			app.appendChild(title);
			if (q.hint) app.appendChild(h("p", { "class": "quiz-hint" }, escapeHTML(q.hint)));
			var opts = h("div", { "class": "quiz-options", role: "group", "aria-label": q.text });
			q.options.forEach(function (o, i) {
				var b = h("button", { type: "button", "class": "quiz-opt", "data-i": i, "aria-pressed": answers[pos] === i ? "true" : "false" },
					"<i class='" + o.icon + "' aria-hidden='true'></i><span>" + escapeHTML(o.label) + "</span>" + (o.desc ? "<small>" + escapeHTML(o.desc) + "</small>" : ""));
				opts.appendChild(b);
			});
			app.appendChild(opts);
			var nav = h("div", { "class": "quiz-nav" });
			if (pos > 0) nav.appendChild(h("button", { type: "button", "class": "btn btn-sm", "data-act": "back" }, "<i class='bx bx-chevron-left' aria-hidden='true'></i>Back"));
			nav.appendChild(h("button", { type: "button", "class": "btn btn-sm quiz-skip", "data-act": "skip" }, "Not sure, skip"));
			app.appendChild(nav);
			if (focus) title.focus({ preventScroll: true });
		}

		function score() {
			var pts = {}, why = {}, notes = [];
			Object.keys(C).forEach(function (id) { pts[id] = C[id].base || 0; why[id] = []; });
			answers.forEach(function (ai, qi) {
				if (ai == null || ai < 0) return;
				var o = Q[qi].options[ai];
				Object.keys(o.score || {}).forEach(function (id) {
					pts[id] += o.score[id];
					if (o.why && o.why[id] && o.score[id] > 0) why[id].push({ text: o.why[id], w: o.score[id] });
				});
				if (o.note) notes.push(o.note);
			});
			var ranked = Object.keys(C).filter(function (id) { return pts[id] > -5; })
				.sort(function (a, b) { return pts[b] - pts[a] || (C[b].base || 0) - (C[a].base || 0); });
			// couch gaming on a GPU Deck mode can't use: say why it isn't the pick
			var pcQ = indexOfQ("pc"), gpuQ = indexOfQ("gpu");
			var gpu = gpuQ >= 0 ? Q[gpuQ].options[answers[gpuQ]] : null;
			if (pcQ >= 0 && answers[pcQ] === 2 && gpu && (gpu.score || {})["bazzite-deck"] <= -5 && data.deckGpuNote) notes.push(data.deckGpuNote);
			return { ranked: ranked, why: why, notes: notes };
		}

		function indexOfQ(id) {
			for (var i = 0; i < Q.length; i++) if (Q[i].id === id) return i;
			return -1;
		}

		function card(id, why, best) {
			var c = C[id];
			var reasons = why.sort(function (a, b) { return b.w - a.w; }).slice(0, best ? 3 : 2)
				.map(function (r) { return "<li>" + escapeHTML(r.text) + "</li>"; }).join("");
			return "<article class='pick-card" + (best ? " pick-card--best" : "") + "'>" +
				"<img class='pick-logo' src='" + c.icon + "' alt='' width='56' height='56'>" +
				"<h5 class='pick-name'>" + escapeHTML(c.name) + "<span class='pick-de'><img src='" + c.deIcon + "' alt='' width='16' height='16'>" + escapeHTML(c.de) + "</span></h5>" +
				"<p class='pick-blurb'>" + escapeHTML(c.blurb) + "</p>" +
				(reasons ? "<ul class='pick-why'>" + reasons + "</ul>" : "") +
				"<div class='pick-actions'><a class='btn btn-sm" + (best ? " btn-primary" : "") + "' href='" + c.url + "' target='_blank' rel='noopener'>Website</a></div>" +
				"</article>";
		}

		function renderResult() {
			var r = score();
			var summary = answers.map(function (ai, qi) {
				return ai == null || ai < 0 ? "" : "<li>" + escapeHTML(Q[qi].options[ai].label) + "</li>";
			}).join("");
			var best = r.ranked[0];
			var alts = r.ranked.slice(1, 3);
			app.innerHTML =
				"<div class='quiz-progress'><span>Your results</span><span class='quiz-meter' style='--p:100%'></span></div>" +
				"<div class='quiz-result'>" +
				"<h4 class='quiz-q' tabindex='-1'>Your best match</h4>" +
				card(best, r.why[best], true) +
				(alts.length ? "<h4>Also worth a look</h4><div class='pick-alts'>" + alts.map(function (id) { return card(id, r.why[id], false); }).join("") + "</div>" : "") +
				r.notes.map(function (n) { return "<p class='quiz-note'>" + escapeHTML(n) + "</p>"; }).join("") +
				(summary ? "<ul class='quiz-answers' aria-label='Your answers'>" + summary + "</ul>" : "") +
				"<div class='quiz-nav'><button type='button' class='btn btn-sm' data-act='back'><i class='bx bx-chevron-left' aria-hidden='true'></i>Change answers</button>" +
				"<button type='button' class='btn btn-sm' data-act='restart'><i class='bx bx-undo' aria-hidden='true'></i>Start over</button>" +
				"<a class='btn btn-sm quiz-skip' href='#os'>Compare all distros</a></div>" +
				"</div>";
			app.querySelector(".quiz-q").focus({ preventScroll: true });
			announce("Your best match: " + C[best].name + " with " + C[best].de + ".");
		}

		app.addEventListener("click", function (e) {
			var opt = e.target.closest(".quiz-opt");
			var act = e.target.closest("[data-act]");
			if (opt) {
				answers[pos] = parseInt(opt.getAttribute("data-i"), 10);
			} else if (act) {
				var a = act.getAttribute("data-act");
				if (a === "back") { pos = Math.max(0, pos - 1); renderQuestion(true); return; }
				if (a === "restart") { answers = []; pos = 0; renderQuestion(true); return; }
				if (a === "skip") answers[pos] = -1;
			} else {
				return;
			}
			pos++;
			if (pos >= Q.length) { pos = Q.length; renderResult(); }
			else renderQuestion(true);
		});
		renderQuestion(false);
	}

	/* ---------- fast-scroll handle (touch) ----------
	 * Phone browsers draw thin overlay scrollbars that CSS can't widen, so on
	 * touch screens a long page gets a grabbable handle on the right edge,
	 * like Android's fast scroller: it shows while scrolling and can be
	 * dragged to jump through the page. */
	function initFastScroll() {
		if (!window.matchMedia || !window.matchMedia("(pointer: coarse)").matches) return;
		var rail = document.createElement("div");
		rail.className = "fastscroll";
		rail.setAttribute("aria-hidden", "true");
		rail.innerHTML = "<span class='fastscroll-thumb'><i class='bx bx-chevron-up'></i><i class='bx bx-chevron-down'></i></span>";
		document.body.appendChild(rail);
		var thumb = rail.firstChild;
		var dragging = false, hideTimer = 0, grabOffset = 0;

		function metrics() {
			var top = parseFloat(getComputedStyle(document.documentElement).getPropertyValue("--top-h")) || 0;
			var track = window.innerHeight - top - thumb.offsetHeight - 16;
			var range = document.documentElement.scrollHeight - window.innerHeight;
			return { top: top + 8, track: Math.max(track, 1), range: Math.max(range, 1) };
		}
		function place() {
			var m = metrics();
			thumb.style.transform = "translateY(" + (m.top + (window.scrollY / m.range) * m.track) + "px)";
		}
		function show() {
			if (document.documentElement.scrollHeight < window.innerHeight * 3) return;
			rail.classList.add("is-visible");
			clearTimeout(hideTimer);
			if (!dragging) hideTimer = setTimeout(function () { rail.classList.remove("is-visible"); }, 1500);
		}
		window.addEventListener("scroll", function () { place(); show(); }, { passive: true });
		window.addEventListener("resize", place);
		thumb.addEventListener("pointerdown", function (e) {
			dragging = true;
			grabOffset = e.clientY - thumb.getBoundingClientRect().top;
			thumb.setPointerCapture(e.pointerId);
			rail.classList.add("is-dragging");
			show();
			e.preventDefault();
		});
		thumb.addEventListener("pointermove", function (e) {
			if (!dragging) return;
			var m = metrics();
			var ratio = Math.min(1, Math.max(0, (e.clientY - grabOffset - m.top) / m.track));
			window.scrollTo({ top: ratio * m.range, behavior: "instant" });
		});
		function release() {
			dragging = false;
			rail.classList.remove("is-dragging");
			show();
		}
		thumb.addEventListener("pointerup", release);
		thumb.addEventListener("pointercancel", release);
		place();
	}

	/* ---------- chmod calculator ---------- */
	function initChmod() {
		$$("[data-chmod]").forEach(function (box) {
			var inputs = $$("input[data-bit]", box);
			var num = $("[data-chmod-num]", box), sym = $("[data-chmod-sym]", box), say = $("[data-chmod-say]", box);
			var who = ["mike", "Group users", "Everyone else"];
			function join(v) {
				if (v.length < 2) return v[0];
				if (v.length === 2) return v[0] + " and " + v[1];
				return v.slice(0, -1).join(", ") + ", and " + v[v.length - 1];
			}
			function describe(d) {
				var v = [];
				if (d & 4) v.push("read");
				if (d & 2) v.push("write");
				if (d & 1) v.push("run");
				return v.length ? "can " + join(v) + " it" : "can't do anything with it";
			}
			function update() {
				var bits = 0;
				inputs.forEach(function (i) { if (i.checked) bits |= parseInt(i.getAttribute("data-bit"), 10); });
				var digits = [(bits >> 6) & 7, (bits >> 3) & 7, bits & 7];
				num.textContent = digits.join("");
				sym.textContent = "-" + digits.map(function (d) {
					return (d & 4 ? "r" : "-") + (d & 2 ? "w" : "-") + (d & 1 ? "x" : "-");
				}).join("");
				say.textContent = digits.map(function (d, i) { return who[i] + " " + describe(d); }).join(". ") + ".";
			}
			box.addEventListener("change", update);
			box.hidden = false;
			update();
		});
	}

	/* ---------- lite YouTube embeds (after @labnol) ---------- */
	function initYouTube() {
		$$(".youtube-player[data-id]").forEach(function (player) {
			var id = player.getAttribute("data-id");
			var title = player.getAttribute("data-title") || "YouTube video";
			var div = document.createElement("div");
			div.setAttribute("role", "button");
			div.setAttribute("tabindex", "0");
			div.setAttribute("aria-label", "Play video: " + title);
			var img = document.createElement("img");
			img.alt = "";
			img.loading = "lazy";
			img.decoding = "async";
			// maxres -> hq -> mq; YouTube answers a missing size with a 120x90
			// placeholder (HTTP 404 but decodable), so advance on tiny images too
			var urls = [
				"https://i.ytimg.com/vi_webp/" + id + "/maxresdefault.webp",
				"https://i.ytimg.com/vi/" + id + "/hqdefault.jpg",
				"https://i.ytimg.com/vi/" + id + "/mqdefault.jpg"
			];
			img.onerror = img.onload = function (ev) {
				if (ev.type === "load" && this.naturalWidth > 120) { this.onerror = this.onload = null; return; }
				if (urls.length) this.src = urls.shift();
				else this.onerror = this.onload = null;
			};
			img.src = urls.shift();
			var play = document.createElement("span");
			play.className = "play";
			div.appendChild(img);
			div.appendChild(play);
			function load() {
				var iframe = document.createElement("iframe");
				iframe.src = "https://www.youtube-nocookie.com/embed/" + id + "?autoplay=1";
				iframe.title = title;
				iframe.setAttribute("allowfullscreen", "");
				iframe.setAttribute("allow", "accelerometer; autoplay; encrypted-media; gyroscope; picture-in-picture; web-share");
				player.replaceChild(iframe, div);
			}
			div.addEventListener("click", load);
			div.addEventListener("keydown", function (e) {
				if (e.key === "Enter" || e.key === " ") { e.preventDefault(); load(); }
			});
			player.appendChild(div);
		});
	}

	/* ---------- reload on a #hash lands on the target ----------
	 * Chromium can skip fragment navigation on reload with smooth scrolling,
	 * and web fonts shift metrics after first layout. Re-anchor after parse,
	 * after load, and once fonts settle; engines already there are no-ops. */
	function scrollToFragment() {
		if (!location.hash) return;
		var id = location.hash.slice(1);
		try { id = decodeURIComponent(id); } catch (e) { /* keep raw */ }
		var target = document.getElementById(id);
		if (!target) return;
		var details = target.closest("details:not([open])");
		if (details) details.open = true;
		var prev = root.style.scrollBehavior;
		root.style.scrollBehavior = "auto";
		target.scrollIntoView();
		root.style.scrollBehavior = prev;
	}

	if (location.hash) {
		history.scrollRestoration = "manual";
		if (document.fonts && document.fonts.ready) {
			document.fonts.ready.then(function () {
				requestAnimationFrame(function () { requestAnimationFrame(scrollToFragment); });
			});
		}
	}
	window.addEventListener("load", scrollToFragment);

	function start() {
		initTheme();
		initSidebar();
		initAnchors();
		initKeys();
		initCopy();
		initApps();
		initYouTube();
		initQuiz();
		initChmod();
		initTerminal();
		initFastScroll();
		trackScroll();
		scrollToFragment();
	}

	if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", start);
	else start();
})();
