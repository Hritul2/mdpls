package render

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"
	texttemplate "text/template"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/styles"

	"github.com/Hritul2/mdpls/internal/config"
)

// Doc is one page to render.
type Doc struct {
	Title string
	Body  []byte // trusted HTML fragment (from Markdown or the index)
	Live  bool   // include the live-reload script
	Index bool   // a directory listing: refresh on any markdown change

	// Standalone pages (mdpls --html) carry their stylesheet inline and load
	// mermaid from MermaidSrc; a served page links /__mdpls/style.css and
	// loads the embedded bundle.
	CSS        string
	MermaidSrc string
}

// MermaidCDN is where standalone pages fetch mermaid from: the same version
// as the embedded bundle.
const MermaidCDN = "https://cdn.jsdelivr.net/npm/mermaid@11.4.1/dist/mermaid.min.js"

const mermaidLocal = "/__mdpls/mermaid.js"

var pageTmpl = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}</title>
{{if .CSS}}<style>
{{.CSS}}</style>{{else}}<link rel="stylesheet" href="/__mdpls/style.css">{{end}}
</head><body><main id="page"><article class="markdown-body" id="md">{{.Body}}</article></main>
<a class="mdpls-credit" href="https://github.com/Hritul2" target="_blank" rel="noopener"><svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true" fill="currentColor"><path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82a7.6 7.6 0 0 1 4 0c1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.01 8.01 0 0 0 16 8c0-4.42-3.58-8-8-8z"/></svg>made by Hritul2</a>
<script>
// Mermaid: ` + "```mermaid" + ` blocks arrive as <pre class="mermaid"> holding the source.
// The bundle is only fetched when a page has one.
(function () {
  var md = document.getElementById('md');
  var cache = {}, ready = null, queue = Promise.resolve(), seq = 0;

  function load() {
    if (ready) return ready;
    ready = new Promise(function (ok, fail) {
      var s = document.createElement('script');
      s.src = {{.MermaidSrc}};
      s.onload = function () {
        var cs = getComputedStyle(document.documentElement);
        function v(name) {
          var x = cs.getPropertyValue(name).trim();
          return /^#[0-9a-f]{3,8}$/i.test(x) ? x : undefined; // mermaid only understands real colours
        }
        var dark = cs.colorScheme.indexOf('dark') >= 0;
        window.mermaid.initialize({
          startOnLoad: false, securityLevel: 'strict', theme: 'base',
          fontFamily: cs.getPropertyValue('--font-body'),
          themeVariables: {
            darkMode: dark, background: v('--bg'),
            primaryColor: v('--surface') || (dark ? '#1a1a1a' : '#f6f8fa'),
            primaryTextColor: v('--text'), primaryBorderColor: v('--muted'),
            secondaryColor: v('--bg'), tertiaryColor: v('--bg'),
            lineColor: v('--muted'), textColor: v('--text'),
            clusterBkg: v('--bg'), clusterBorder: v('--border'),
            edgeLabelBackground: v('--surface'), noteBkgColor: v('--surface'),
            noteTextColor: v('--text'), noteBorderColor: v('--border'),
            fontFamily: cs.getPropertyValue('--font-body')
          }
        });
        ok(window.mermaid);
      };
      s.onerror = function () { ready = null; fail(new Error('could not load ' + s.src)); };
      document.head.appendChild(s);
    });
    return ready;
  }

  var MAG = '<svg viewBox="0 0 16 16" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" aria-hidden="true"><circle cx="7" cy="7" r="4.75"/><path d="M10.5 10.5 14 14M5 7h4M7 5v4"/></svg>';

  function show(pre, svg) {
    pre.innerHTML = svg;
    pre.dataset.done = '1';
    var b = document.createElement('button');
    b.type = 'button'; b.className = 'mermaid-zoom'; b.innerHTML = MAG;
    b.title = 'Magnify'; b.setAttribute('aria-label', 'Magnify diagram');
    pre.appendChild(b);
  }

  // Click a diagram (or its magnifier) to open it full screen:
  // scroll / pinch to zoom at the cursor, drag to pan, Esc to close.
  md.addEventListener('click', function (e) {
    var pre = e.target.closest && e.target.closest('pre.mermaid[data-done]:not(.mermaid-error)');
    if (pre && (e.target.closest('.mermaid-zoom') || !getSelection().toString())) magnify(pre);
  });

  function magnify(pre) {
    var src = pre.querySelector('svg');
    if (!src) return;
    var vb = src.viewBox && src.viewBox.baseVal, rect = src.getBoundingClientRect();
    var w = (vb && vb.width) || rect.width, h = (vb && vb.height) || rect.height;
    var opener = document.activeElement;

    var box = document.createElement('div');
    box.className = 'mermaid-lightbox';
    box.setAttribute('role', 'dialog'); box.setAttribute('aria-modal', 'true'); box.setAttribute('aria-label', 'Diagram');
    box.innerHTML = '<div class="mermaid-tools">' +
      '<button type="button" data-z="out" aria-label="Zoom out">−</button>' +
      '<span class="mermaid-pct"></span>' +
      '<button type="button" data-z="in" aria-label="Zoom in">+</button>' +
      '<button type="button" data-z="fit">Fit</button>' +
      '<button type="button" data-z="close" aria-label="Close">✕</button></div>';
    var svg = src.cloneNode(true);
    svg.removeAttribute('style');
    svg.setAttribute('width', w); svg.setAttribute('height', h);
    box.insertBefore(svg, box.firstChild);
    var pct = box.querySelector('.mermaid-pct');

    var s = 1, x = 0, y = 0;
    function apply() {
      svg.style.transform = 'translate(' + x + 'px,' + y + 'px) scale(' + s + ')';
      pct.textContent = Math.round(s * 100) + '%';
    }
    function fit() {
      s = Math.min(3, (innerWidth - 64) / w, (innerHeight - 112) / h);
      x = (innerWidth - w * s) / 2; y = (innerHeight - 48 - h * s) / 2;
      apply();
    }
    function zoomAt(f, cx, cy) {
      var ns = Math.min(10, Math.max(0.1, s * f));
      x = cx - (cx - x) * ns / s; y = cy - (cy - y) * ns / s; s = ns;
      apply();
    }
    function close() {
      box.remove();
      document.documentElement.style.overflow = '';
      removeEventListener('keydown', key, true);
      if (opener && opener.focus) opener.focus();
    }
    function key(e) {
      if (e.key === 'Escape') close();
      else if (e.key === '+' || e.key === '=') zoomAt(1.25, innerWidth / 2, innerHeight / 2);
      else if (e.key === '-') zoomAt(0.8, innerWidth / 2, innerHeight / 2);
      else if (e.key === '0') fit();
      else return;
      e.preventDefault(); e.stopPropagation();
    }

    box.addEventListener('wheel', function (e) {
      e.preventDefault();
      zoomAt(Math.exp(-e.deltaY * (e.ctrlKey ? 0.01 : 0.002)), e.clientX, e.clientY);
    }, { passive: false });

    var drag = null, moved = false;
    box.addEventListener('pointerdown', function (e) {
      if (e.target.closest('.mermaid-tools')) return;
      drag = { px: e.clientX, py: e.clientY, x: x, y: y, bg: e.target === box }; moved = false;
      box.setPointerCapture(e.pointerId); box.classList.add('dragging');
    });
    box.addEventListener('pointermove', function (e) {
      if (!drag) return;
      var dx = e.clientX - drag.px, dy = e.clientY - drag.py;
      if (Math.abs(dx) + Math.abs(dy) > 3) moved = true;
      x = drag.x + dx; y = drag.y + dy; apply();
    });
    box.addEventListener('pointerup', function (e) {
      if (!drag) return;
      var wasBg = drag.bg; // captured pointerup always targets box, so remember the press target
      drag = null; box.classList.remove('dragging');
      if (!moved && wasBg) close(); // a plain click on the backdrop
    });
    box.querySelector('.mermaid-tools').addEventListener('click', function (e) {
      var z = e.target.closest('button');
      if (!z) return;
      if (z.dataset.z === 'in') zoomAt(1.25, innerWidth / 2, innerHeight / 2);
      else if (z.dataset.z === 'out') zoomAt(0.8, innerWidth / 2, innerHeight / 2);
      else if (z.dataset.z === 'fit') fit();
      else close();
    });

    addEventListener('keydown', key, true);
    document.documentElement.style.overflow = 'hidden';
    document.body.appendChild(box);
    fit();
    box.querySelector('[data-z="close"]').focus();
  }
  function fail(pre, src, err) {
    pre.textContent = '';
    var msg = document.createElement('div');
    msg.className = 'mermaid-error-msg';
    msg.textContent = 'Mermaid: ' + ((err && err.message) || err);
    var code = document.createElement('code');
    code.textContent = src;
    pre.appendChild(msg); pre.appendChild(code);
    pre.classList.add('mermaid-error');
    pre.dataset.done = '1';
  }

  function draw() {
    var todo = [];
    md.querySelectorAll('pre.mermaid:not([data-done])').forEach(function (pre) {
      var src = pre.textContent;
      // Live refreshes repaint unchanged diagrams instantly, without flicker.
      if (cache[src]) show(pre, cache[src]); else todo.push([pre, src]);
    });
    if (!todo.length) return;
    load().then(function (mermaid) {
      todo.forEach(function (t) {
        // One at a time: mermaid's renders share global state.
        queue = queue.then(function () {
          var id = 'mdpls-mermaid-' + (++seq);
          return mermaid.render(id, t[1]).then(function (r) {
            cache[t[1]] = r.svg;
            if (t[0].isConnected) show(t[0], r.svg);
          }, function (err) {
            var stray = document.getElementById('d' + id);
            if (stray) stray.remove();
            if (t[0].isConnected) fail(t[0], t[1], err);
          });
        });
      });
    }, function (err) {
      todo.forEach(function (t) { fail(t[0], t[1], err); });
    });
  }
  window.mdplsDraw = draw;
  draw();
})();
</script>
{{if .Live}}<script>
(function () {
  var base = document.title, index = {{.Index}};
  var md = document.getElementById('md');

  // Index pages: remember which folders are open (per browser), so live
  // refreshes and reloads don't collapse them.
  var KEY = 'mdpls:open-folders';
  function load() { try { return JSON.parse(localStorage.getItem(KEY) || '[]'); } catch (e) { return []; } }
  function save() {
    var open = load().filter(function (p) { return !md.querySelector('details[data-dir="' + CSS.escape(p) + '"]'); });
    md.querySelectorAll('details[data-dir][open]').forEach(function (d) { open.push(d.dataset.dir); });
    try { localStorage.setItem(KEY, JSON.stringify(open)); } catch (e) {}
  }
  function restore() {
    load().forEach(function (p) {
      var d = md.querySelector('details[data-dir="' + CSS.escape(p) + '"]');
      if (d) d.open = true;
    });
  }
  function setAll(open) {
    md.querySelectorAll('details[data-dir]').forEach(function (d) { d.open = open; });
    save();
  }
  function controls() {
    var meta = md.querySelector('.mdpls-meta');
    if (!meta || !md.querySelector('details[data-dir]') || meta.querySelector('button')) return;
    var btn = document.createElement('button');
    btn.type = 'button'; btn.className = 'mdpls-btn';
    function sync() {
      var all = !md.querySelector('details[data-dir]:not([open])');
      btn.textContent = all ? 'Collapse all' : 'Expand all';
      btn.dataset.open = all ? '1' : '';
    }
    btn.onclick = function () { setAll(!btn.dataset.open); sync(); };
    meta.appendChild(btn); sync();
    md.addEventListener('toggle', sync, true);
  }
  if (index) {
    restore(); controls();
    document.addEventListener('toggle', function (e) { if (e.target.matches && e.target.matches('details[data-dir]')) save(); }, true);
  }

  var es = new EventSource('/__mdpls/events');
  es.onopen = function () { document.title = base; };
  es.onerror = function () { document.title = '\u23F8 ' + base; };
  es.onmessage = function (e) {
    if (!index && e.data !== decodeURIComponent(location.pathname)) return;
    fetch(location.pathname + '?partial=1', { cache: 'no-store' })
      .then(function (r) { return r.ok ? r.text() : null; })
      .then(function (h) {
        if (h === null) return;
        md.innerHTML = h;
        if (index) { restore(); controls(); }
        window.mdplsDraw();
      });
  };
})();
</script>{{end}}
</body></html>
`))

// Page wraps a fragment in a full HTML document.
func Page(d Doc) ([]byte, error) {
	src := d.MermaidSrc
	if src == "" {
		src = mermaidLocal
	}
	var buf bytes.Buffer
	err := pageTmpl.Execute(&buf, struct {
		Title      string
		Body       template.HTML
		Live       bool
		Index      bool
		CSS        template.CSS
		MermaidSrc string
	}{d.Title, template.HTML(d.Body), d.Live, d.Index, template.CSS(d.CSS), src})
	return buf.Bytes(), err
}

var cssTmpl = texttemplate.Must(texttemplate.New("css").Parse(`:root {
  color-scheme: {{.ColorScheme}};
  --bg: {{.Background}};
  --surface: {{.Surface}};
  --text: {{.Text}};
  --muted: {{.Muted}};
  --border: {{.Border}};
  --accent: {{.Accent}};
  --radius: {{.Radius}};
  --font-body: {{.FontBody}};
  --font-mono: {{.FontMono}};
}
`))

// baseCSS is the theme-independent part; it only reads the variables above.
const baseCSS = `
html, body { margin: 0; min-height: 100vh; background: var(--bg); }
main { max-width: var(--max-width); margin: 0 auto; padding: 3rem 1rem 6rem; }
::selection { background: var(--accent); color: var(--bg); }

.markdown-body {
  font-family: var(--font-body); font-size: var(--font-size); line-height: var(--line-height);
  color: var(--text); word-wrap: break-word;
  -webkit-font-smoothing: antialiased; -moz-osx-font-smoothing: grayscale;
}
.markdown-body * { box-sizing: border-box; }
.markdown-body > :first-child { margin-top: 0; }
.markdown-body > :last-child { margin-bottom: 0; }

.markdown-body h1, .markdown-body h2, .markdown-body h3,
.markdown-body h4, .markdown-body h5, .markdown-body h6 {
  color: var(--text); font-weight: 600; letter-spacing: -0.02em; line-height: 1.25;
}
.markdown-body h1 { font-size: 2em; margin: 2rem 0 1rem; }
.markdown-body h2 { font-size: 1.5em; margin: 1.75rem 0 0.75rem; }
.markdown-body h3 { font-size: 1.25em; margin: 1.5rem 0 0.5rem; }
.markdown-body h4, .markdown-body h5, .markdown-body h6 { font-size: 1em; margin: 1.25rem 0 0.5rem; }
.markdown-body h6 { color: var(--muted); }
.markdown-body p { margin: 1rem 0; }

.markdown-body strong { color: var(--accent); font-weight: 700; }
.markdown-body a { color: var(--accent); text-decoration: underline; text-underline-offset: 3px; }
.markdown-body a:hover { opacity: 0.8; }

.markdown-body code {
  font-family: var(--font-mono); font-size: 0.85em;
  background: color-mix(in srgb, var(--text) 8%, transparent);
  border-radius: 4px; padding: 0.15em 0.4em; overflow-wrap: break-word;
}
.markdown-body pre {
  margin: 1.25rem 0; padding: 1.25rem; overflow-x: auto;
  font-size: 0.85em; line-height: 1.6; tab-size: 4;
  background: var(--surface);
  border: 1px solid color-mix(in srgb, var(--text) 10%, transparent);
  border-radius: var(--radius);
}
.markdown-body pre code { background: transparent; padding: 0; font-size: inherit; overflow-wrap: normal; }

.markdown-body blockquote {
  margin: 1.25rem 0; padding: 0 0 0 1rem;
  border-left: 3px solid color-mix(in srgb, var(--accent) 35%, transparent);
  color: color-mix(in srgb, var(--text) 60%, transparent); font-style: italic;
}
.markdown-body ul, .markdown-body ol { padding-left: 1.5rem; margin: 1rem 0; }
.markdown-body li { margin: 0.35rem 0; }
.markdown-body li::marker { color: color-mix(in srgb, var(--text) 50%, transparent); }
.markdown-body li:has(> input[type="checkbox"]) { list-style: none; }
.markdown-body li > input[type="checkbox"] { margin: 0 0.5em 0.2em -1.5rem; vertical-align: middle; accent-color: var(--accent); }

.markdown-body table {
  display: table; width: 100%; margin: 1.25rem 0; font-size: 0.875em;
  border-collapse: separate; border-spacing: 0;
}
.markdown-body th, .markdown-body td {
  padding: 0.75rem 1.25rem; text-align: left; vertical-align: top;
  border-bottom: 1px solid color-mix(in srgb, var(--text) 8%, transparent);
}
.markdown-body th:first-child, .markdown-body td:first-child { border-left: 1px solid color-mix(in srgb, var(--text) 10%, transparent); }
.markdown-body th:last-child, .markdown-body td:last-child { border-right: 1px solid color-mix(in srgb, var(--text) 10%, transparent); }
.markdown-body th {
  font-weight: 500; background: color-mix(in srgb, var(--text) 4%, transparent);
  border-top: 1px solid color-mix(in srgb, var(--text) 10%, transparent);
}
.markdown-body th:first-child { border-top-left-radius: var(--radius); }
.markdown-body th:last-child { border-top-right-radius: var(--radius); }
.markdown-body tr:last-child td:first-child { border-bottom-left-radius: var(--radius); }
.markdown-body tr:last-child td:last-child { border-bottom-right-radius: var(--radius); }

/* Horizontal rule: a hollow node and a line */
.markdown-body hr {
  height: 10px; margin: 2rem 0; border: 0;
  background:
    radial-gradient(circle closest-side, transparent 3.6px,
      color-mix(in srgb, var(--text) 25%, transparent) 4.2px,
      color-mix(in srgb, var(--text) 25%, transparent) 4.8px, transparent 5px)
      left center / 10px 10px no-repeat,
    linear-gradient(var(--border), var(--border)) 26px 50% / calc(100% - 26px) 1px no-repeat;
}
.markdown-body img { max-width: 100%; border-radius: 8px; }
.markdown-body kbd {
  font: 0.75em var(--font-mono); padding: 3px 6px; border-radius: 4px;
  background: var(--surface); border: 1px solid var(--border);
  box-shadow: inset 0 -1px 0 var(--border);
}
.markdown-body details { margin: 1rem 0; }
.markdown-body summary { cursor: pointer; }
.markdown-body .footnotes { font-size: 0.875em; color: var(--muted); }

/* Mermaid diagrams: source shows until the SVG is drawn */
.markdown-body pre.mermaid { color: var(--muted); }
.markdown-body pre.mermaid[data-done] { color: var(--text); text-align: center; font-family: var(--font-body); line-height: normal; }
.markdown-body pre.mermaid svg { max-width: 100%; height: auto; }
.markdown-body pre.mermaid.mermaid-error { text-align: left; font-family: var(--font-mono); }
.markdown-body .mermaid-error-msg { color: var(--accent); margin-bottom: 0.75rem; white-space: pre-wrap; }
.markdown-body pre.mermaid[data-done] { position: relative; cursor: zoom-in; }
.markdown-body pre.mermaid.mermaid-error { cursor: auto; }
.mermaid-zoom {
  position: absolute; top: 0.6rem; right: 0.6rem; display: grid; place-items: center;
  width: 2rem; height: 2rem; padding: 0; cursor: pointer;
  color: var(--muted); background: var(--bg); border: 1px solid var(--border); border-radius: 8px;
  opacity: 0; transition: opacity 150ms ease-out, color 150ms ease-out;
}
.markdown-body pre.mermaid:hover .mermaid-zoom, .mermaid-zoom:focus-visible { opacity: 1; }
.mermaid-zoom:hover { color: var(--accent); }
@media (hover: none) { .mermaid-zoom { opacity: 1; } }

/* Magnified diagram: full screen, zoom and pan */
.mermaid-lightbox {
  position: fixed; inset: 0; z-index: 100; overflow: hidden; cursor: grab; touch-action: none;
  background: color-mix(in srgb, var(--bg) 94%, transparent); backdrop-filter: blur(6px);
  animation: mdpls-fade 150ms ease-out;
}
.mermaid-lightbox.dragging { cursor: grabbing; }
.mermaid-lightbox > svg { position: absolute; top: 0; left: 0; max-width: none; transform-origin: 0 0; user-select: none; }
.mermaid-tools {
  position: fixed; bottom: 1.25rem; left: 50%; transform: translateX(-50%);
  display: flex; align-items: center; gap: 0.15rem; padding: 0.3rem;
  font: 500 0.8rem var(--font-body); color: var(--muted);
  background: var(--surface); border: 1px solid var(--border); border-radius: 999px;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.3); cursor: default;
}
.mermaid-tools button {
  font: inherit; color: var(--text); background: transparent; border: 0; border-radius: 999px;
  min-width: 2rem; height: 2rem; padding: 0 0.65rem; cursor: pointer;
}
.mermaid-tools button:hover { background: color-mix(in srgb, var(--text) 8%, transparent); }
.mermaid-tools button:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
.mermaid-pct { min-width: 3.2rem; text-align: center; font-variant-numeric: tabular-nums; }
@keyframes mdpls-fade { from { opacity: 0; } }
@media (prefers-reduced-motion: reduce) { .mermaid-lightbox { animation: none; } .mermaid-zoom { transition: none; } }
@media print { .mermaid-zoom { display: none; } }

/* Credit, bottom right */
.mdpls-credit {
  position: fixed; right: 1.25rem; bottom: 0.9rem; display: inline-flex; align-items: center; gap: 0.45rem;
  font: 500 0.78rem var(--font-body); letter-spacing: 0.02em; text-decoration: none;
  /* engraved: text sits a shade off the page colour, lit edge below, shadow edge above */
  color: color-mix(in srgb, var(--text) 32%, var(--bg));
  text-shadow: 0 1px 0 color-mix(in srgb, var(--text) 16%, transparent), 0 -1px 0 rgba(0, 0, 0, 0.28);
  transition: color 200ms ease-out;
}
.mdpls-credit svg { filter: drop-shadow(0 1px 0 color-mix(in srgb, var(--text) 16%, transparent)) drop-shadow(0 -1px 0 rgba(0, 0, 0, 0.28)); }
.mdpls-credit:hover { color: color-mix(in srgb, var(--text) 55%, var(--bg)); }
@media print { .mdpls-credit { display: none; } }

/* Index pages: a collapsible folder tree */
.markdown-body h1.mdpls-title { position: relative; display: inline-block; cursor: default; }
.markdown-body h1.mdpls-title::after {
  content: attr(data-path); position: absolute; left: 0; top: 100%; margin-top: 0.25rem;
  font: 400 0.8rem var(--font-mono); color: var(--text); background: var(--surface);
  border: 1px solid var(--border); border-radius: 6px; padding: 0.3em 0.6em;
  white-space: nowrap; pointer-events: none; z-index: 10;
  opacity: 0; filter: blur(4px); transform: translateY(-3px);
  transition: opacity 100ms ease-out, filter 100ms ease-out, transform 100ms ease-out;
}
.markdown-body h1.mdpls-title:hover::after {
  opacity: 1; filter: blur(0); transform: none;
  transition-duration: 160ms;
}
@media (prefers-reduced-motion: reduce) { .markdown-body h1.mdpls-title::after { transition: none; filter: none; transform: none; } }
.mdpls-meta { color: var(--muted); display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 0.75rem; font-size: 0.875em; padding-bottom: 0.75rem; margin-bottom: 0.75rem; border-bottom: 1px solid var(--border); }
.mdpls-btn {
  font: inherit; color: var(--accent); background: transparent; border: 0;
  padding: 0.1em 0.25em; cursor: pointer; border-radius: 4px;
}
.mdpls-btn:hover { text-decoration: underline; }
.markdown-body ul.mdpls-tree { list-style: none; margin: 0; padding-left: 0; }
.markdown-body ul.mdpls-tree ul.mdpls-tree {
  margin-left: 0.55rem; padding-left: 1rem;
  border-left: 1px solid var(--border);
}
.markdown-body ul.mdpls-tree li { margin: 0.1rem 0; }
.markdown-body .mdpls-dir { margin: 0; }
.markdown-body .mdpls-dir > summary {
  list-style: none; cursor: pointer; display: flex; align-items: center; gap: 0.5rem;
  padding: 0.2rem 0; color: var(--text); font-weight: 500; user-select: none;
}
.markdown-body .mdpls-dir > summary::-webkit-details-marker { display: none; }
.markdown-body .mdpls-dir > summary::before {
  content: ""; width: 0.4rem; height: 0.4rem; flex: none;
  border-right: 1.5px solid var(--muted); border-bottom: 1.5px solid var(--muted);
  transform: rotate(-45deg); transition: transform 120ms ease; margin: 0 0.15rem;
}
.markdown-body .mdpls-dir[open] > summary::before { transform: rotate(45deg); }
.markdown-body .mdpls-dir > summary:hover .mdpls-name { color: var(--accent); }
.markdown-body .mdpls-count {
  font-size: 0.75em; color: var(--muted); font-weight: 400;
  border: 1px solid var(--border); border-radius: 999px; padding: 0 0.5em; line-height: 1.5;
}
.markdown-body .mdpls-file { padding: 0.15rem 0 0.15rem 1.1rem; }
.markdown-body .mdpls-file a { text-decoration: none; color: var(--accent); }
.markdown-body .mdpls-file a:hover { color: var(--accent); text-decoration: underline; }
@media (prefers-reduced-motion: reduce) { .markdown-body .mdpls-dir > summary::before { transition: none; } }
`

// CSS builds the full stylesheet for a theme: variables, layout, and the
// chroma code style.
func CSS(t config.Theme) (string, error) {
	var b strings.Builder
	if err := cssTmpl.Execute(&b, t); err != nil {
		return "", err
	}
	fmt.Fprintf(&b, ":root { --font-size: %s; --line-height: %s; --max-width: %s; }\n", t.FontSize, t.LineHeight, t.MaxWidth)
	b.WriteString(baseCSS)

	style := styles.Get(t.CodeStyle)
	if err := chromahtml.New(chromahtml.WithClasses(true)).WriteCSS(&b, style); err != nil {
		return "", err
	}
	// Keep code blocks on the theme's surface so they match the page.
	b.WriteString("\n.markdown-body pre.chroma { background: var(--surface); }\n")
	return b.String(), nil
}
