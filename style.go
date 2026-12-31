package main

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"strings"
)

func gzipBytes(raw []byte) []byte {
	var buf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil
	}
	if _, err := gz.Write(raw); err != nil {
		return nil
	}
	if err := gz.Close(); err != nil {
		return nil
	}
	return buf.Bytes()
}

func acceptsGzip(r *http.Request) bool {
	for _, item := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		part := strings.TrimSpace(item)
		name, params, hasParams := strings.Cut(part, ";")
		if !strings.EqualFold(strings.TrimSpace(name), "gzip") {
			continue
		}
		if hasParams {
			for _, param := range strings.Split(params, ";") {
				k, v, ok := strings.Cut(strings.TrimSpace(param), "=")
				if ok && strings.EqualFold(strings.TrimSpace(k), "q") {
					val := strings.TrimSpace(v)
					if val == "0" || val == "0.0" || val == "0.00" || val == "0.000" {
						return false
					}
				}
			}
		}
		return true
	}
	return false
}

func serveStaticAsset(w http.ResponseWriter, r *http.Request, contentType, version string, raw, gz []byte) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	etag := `"` + version + `"`
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("ETag", etag)
	w.Header().Add("Vary", "Accept-Encoding")
	if r.URL.Query().Get("v") == version {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=300, must-revalidate")
	}
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	body := raw
	if len(gz) > 0 && len(gz) < len(raw) && acceptsGzip(r) {
		w.Header().Set("Content-Encoding", "gzip")
		body = gz
	}
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(body)
}

var (
	appStyleVersion = digest(appStyle)[:12]
	appStyleBytes   = []byte(appStyle)
	appStyleGzip    = gzipBytes(appStyleBytes)
)

func serveAppStyle(w http.ResponseWriter, r *http.Request) {
	serveStaticAsset(w, r, "text/css; charset=utf-8", appStyleVersion, appStyleBytes, appStyleGzip)
}

const appStyle = `:root{
  color-scheme:light dark;
  --bg:#f4f5f8;
  --bg-accent-1:rgba(79,70,229,.07);
  --bg-accent-2:rgba(14,165,233,.06);
  --surface:#ffffff;
  --surface-2:#f8fafc;
  --surface-hover:#f5f7ff;
  --ink:#0f172a;
  --ink-2:#334155;
  --muted:#64748b;
  --border:#e2e8f0;
  --border-strong:#cbd5e1;
  --accent:#4f46e5;
  --accent-hover:#4338ca;
  --accent-soft:#eef2ff;
  --accent-ink:#3730a3;
  --green:#059669;--green-bg:#ecfdf5;--green-border:#a7f3d0;--green-dot:#10b981;
  --amber:#d97706;--amber-bg:#fffbeb;--amber-border:#fde68a;--amber-dot:#f59e0b;
  --red:#dc2626;--red-bg:#fef2f2;--red-border:#fecaca;
  --radius:16px;
  --radius-sm:10px;
  --shadow-sm:0 1px 2px rgba(15,23,42,.05);
  --shadow-card:0 1px 2px rgba(15,23,42,.04),0 14px 32px -24px rgba(15,23,42,.22);
  --shadow-pop:0 24px 48px -16px rgba(15,23,42,.25),0 2px 6px rgba(15,23,42,.06);
  --ring:0 0 0 3px rgba(79,70,229,.18);
  --font:"Inter",-apple-system,BlinkMacSystemFont,"SF Pro Text","Segoe UI","PingFang SC","Hiragino Sans GB","Microsoft YaHei",sans-serif;
  --mono:ui-monospace,"SF Mono","JetBrains Mono",Menlo,Consolas,monospace;
}
@media (prefers-color-scheme:dark){
  :root{
    --bg:#090d16;
    --bg-accent-1:rgba(99,102,241,.14);
    --bg-accent-2:rgba(14,165,233,.10);
    --surface:#111827;
    --surface-2:#161f33;
    --surface-hover:#1a243b;
    --ink:#f1f5f9;
    --ink-2:#cbd5e1;
    --muted:#94a3b8;
    --border:#1f293d;
    --border-strong:#334155;
    --accent:#6366f1;
    --accent-hover:#818cf8;
    --accent-soft:rgba(99,102,241,.16);
    --accent-ink:#c7d2fe;
    --green:#34d399;--green-bg:rgba(16,185,129,.13);--green-border:rgba(16,185,129,.3);--green-dot:#10b981;
    --amber:#fbbf24;--amber-bg:rgba(245,158,11,.13);--amber-border:rgba(245,158,11,.3);--amber-dot:#f59e0b;
    --red:#f87171;--red-bg:rgba(239,68,68,.13);--red-border:rgba(239,68,68,.3);
    --shadow-sm:0 1px 2px rgba(0,0,0,.25);
    --shadow-card:0 1px 2px rgba(0,0,0,.35),0 18px 40px -24px rgba(0,0,0,.65);
    --shadow-pop:0 24px 48px -12px rgba(0,0,0,.7),0 2px 8px rgba(0,0,0,.4);
    --ring:0 0 0 3px rgba(99,102,241,.28);
  }
}
*{box-sizing:border-box;scrollbar-width:thin;scrollbar-color:var(--border-strong) transparent}
*::-webkit-scrollbar{width:6px;height:6px}
*::-webkit-scrollbar-track{background:transparent}
*::-webkit-scrollbar-thumb{background:var(--border-strong);border-radius:99px}
*::-webkit-scrollbar-thumb:hover{background:var(--muted)}
*::-webkit-scrollbar-corner{background:transparent}
[hidden]{display:none!important}
html{scroll-behavior:smooth}
body{margin:0;font:14px/1.55 var(--font);color:var(--ink);background:var(--bg);-webkit-font-smoothing:antialiased;text-rendering:optimizeLegibility}
h1,h2,h3,p,ul{margin:0}
ul{padding:0;list-style:none}
a{color:var(--accent);text-decoration:none}
a:hover{text-decoration:underline;text-underline-offset:3px}
code{font-family:var(--mono);font-size:.9em}
button{margin:0;font:inherit;color:inherit;cursor:pointer}
button,a,input,select,summary{touch-action:manipulation}
button:disabled{cursor:default;opacity:.48;pointer-events:none}
form[aria-busy="true"] button,a[aria-busy="true"]{opacity:.6;pointer-events:none;cursor:progress}
:focus-visible{outline:2px solid var(--accent);outline-offset:2px}
svg{display:block;width:16px;height:16px;flex:none}
::selection{background:rgba(99,102,241,.24)}

@keyframes pulse-ring{
  0%{box-shadow:0 0 0 0 rgba(16,185,129,.45)}
  70%{box-shadow:0 0 0 6px rgba(16,185,129,0)}
  100%{box-shadow:0 0 0 0 rgba(16,185,129,0)}
}
@keyframes pane-in{
  from{opacity:0;transform:translateY(4px)}
  to{opacity:1;transform:translateY(0)}
}

/* ---------- brand ---------- */
.brand{display:flex;align-items:center;gap:11px;min-width:0;color:var(--ink);text-decoration:none}
.brand:hover{text-decoration:none}
.logo{display:grid;place-items:center;width:38px;height:38px;flex:none;border-radius:11px;overflow:hidden;
  box-shadow:0 8px 20px -6px rgba(79,70,229,.55)}
.logo img{display:block;width:100%;height:100%}
.logo svg{width:20px;height:20px}
.brand-text{display:grid;line-height:1.18;min-width:0}
.brand-text strong{font-size:15px;font-weight:700;letter-spacing:-.02em}
.brand-text small{font-size:11px;color:var(--muted);font-weight:500}
.sidebar .brand,.auth-art .brand{color:#f8fafc}
.sidebar .brand-text small,.auth-art .brand-text small{color:#94a3b8}

/* ---------- shell ---------- */
.app-body{background:
  radial-gradient(960px 440px at 78% -10%,var(--bg-accent-1),transparent 62%),
  radial-gradient(840px 400px at 12% 0%,var(--bg-accent-2),transparent 58%),
  var(--bg)}
.shell{display:grid;grid-template-columns:256px minmax(0,1fr);height:100vh;overflow:hidden}
.sidebar{position:relative;height:100vh;display:flex;flex-direction:column;gap:22px;padding:22px 14px;
  overflow-y:auto;color:#94a3b8;border-right:1px solid rgba(255,255,255,.06);
  background:
    radial-gradient(420px 260px at 0% 0%,rgba(99,102,241,.28),transparent 70%),
    linear-gradient(180deg,#0b1120 0%,#070b14 100%)}
.sidebar::-webkit-scrollbar{width:6px}
.sidebar::-webkit-scrollbar-thumb{background:rgba(255,255,255,.14);border-radius:99px}
.nav{display:grid;gap:2px}
.nav-group{display:grid;gap:2px}
.nav-group + .nav-group{margin-top:10px}
.nav-label{display:block;padding:6px 12px 6px;font-size:10.5px;font-weight:700;letter-spacing:.12em;color:#64748b;text-transform:uppercase}
.nav a{display:flex;align-items:center;gap:10px;padding:9px 12px;border-radius:10px;color:#cbd5e1;
  font-size:13.5px;font-weight:500;text-decoration:none;transition:background .15s ease,color .15s ease}
.nav a svg{width:17px;height:17px;flex:none;opacity:.75;transition:opacity .15s ease}
.nav a:hover,.nav a:focus-visible{background:rgba(255,255,255,.07);color:#fff;text-decoration:none}
.nav a:hover svg{opacity:1}
.nav-pill{margin-left:auto;display:inline-flex;align-items:center;justify-content:center;min-width:20px;height:20px;padding:0 6px;
  border-radius:999px;background:rgba(255,255,255,.09);color:#cbd5e1;font-size:11px;font-weight:650;line-height:1;font-variant-numeric:tabular-nums}
.nav-pill.amber{background:rgba(245,158,11,.2);color:#fcd34d}
.nav-pill.danger{background:rgba(239,68,68,.22);color:#fca5a5}
.nav-dot{margin-left:auto;width:7px;height:7px;border-radius:50%;background:#10b981;box-shadow:0 0 0 3px rgba(16,185,129,.2)}
.nav-dot.amber{background:#f59e0b;box-shadow:0 0 0 3px rgba(245,158,11,.22)}
body[data-pane="devices"] .nav a[href="#devices"],
body[data-pane="routes"] .nav a[href="#routes"],
body[data-pane="packages"] .nav a[href="#packages"],
body[data-pane="access"] .nav a[href="#access"],
body[data-pane="security"] .nav a[href="#security"],
body[data-pane="updates"] .nav a[href="#updates"],
body[data-pane="audit"] .nav a[href="#audit"],
body:not([data-pane]):not(:has(.pane:target)) .nav a[href="#devices"],
body:not([data-pane]):has(#devices:target) .nav a[href="#devices"],
body:not([data-pane]):has(#routes:target) .nav a[href="#routes"],
body:not([data-pane]):has(#packages:target) .nav a[href="#packages"],
body:not([data-pane]):has(#access:target) .nav a[href="#access"],
body:not([data-pane]):has(#security:target) .nav a[href="#security"],
body:not([data-pane]):has(#updates:target) .nav a[href="#updates"],
body:not([data-pane]):has(#audit:target) .nav a[href="#audit"]{
  background:linear-gradient(90deg,rgba(99,102,241,.28),rgba(99,102,241,.08));
  color:#fff;box-shadow:inset 0 0 0 1px rgba(129,140,248,.32)}
body[data-pane="devices"] .nav a[href="#devices"] svg,
body[data-pane="routes"] .nav a[href="#routes"] svg,
body[data-pane="packages"] .nav a[href="#packages"] svg,
body[data-pane="access"] .nav a[href="#access"] svg,
body[data-pane="security"] .nav a[href="#security"] svg,
body[data-pane="updates"] .nav a[href="#updates"] svg,
body[data-pane="audit"] .nav a[href="#audit"] svg,
body:not([data-pane]):not(:has(.pane:target)) .nav a[href="#devices"] svg,
body:not([data-pane]):has(#devices:target) .nav a[href="#devices"] svg,
body:not([data-pane]):has(#routes:target) .nav a[href="#routes"] svg,
body:not([data-pane]):has(#packages:target) .nav a[href="#packages"] svg,
body:not([data-pane]):has(#access:target) .nav a[href="#access"] svg,
body:not([data-pane]):has(#security:target) .nav a[href="#security"] svg,
body:not([data-pane]):has(#updates:target) .nav a[href="#updates"] svg,
body:not([data-pane]):has(#audit:target) .nav a[href="#audit"] svg{opacity:1;color:#a5b4fc}
.side-foot{margin:auto -14px -22px;display:flex;align-items:center;gap:8px;padding:13px 20px;border-top:1px solid rgba(255,255,255,.08);color:#94a3b8}
.side-foot svg{width:14px;height:14px;flex:none;opacity:.75}
.side-foot code{font-size:12px;line-height:1.4;color:#cbd5e1;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}

.main{min-width:0;height:100vh;overflow-y:auto;display:flex;flex-direction:column}
.topbar{position:sticky;top:0;z-index:20;display:flex;align-items:center;justify-content:space-between;gap:16px;
  padding:14px 28px;background:rgba(244,245,248,.82);
  backdrop-filter:blur(12px);-webkit-backdrop-filter:blur(12px);border-bottom:1px solid var(--border)}
@media (prefers-color-scheme:dark){
  .topbar{background:rgba(9,13,22,.82)}
}
.topbar-left{display:flex;align-items:center;gap:10px;flex-wrap:wrap;min-width:0}
.live{display:inline-flex;align-items:center;justify-content:center;gap:9px;height:32px;padding:0 13px 0 11px;border-radius:999px;
  background:var(--surface);border:1px solid var(--border);box-shadow:var(--shadow-sm);
  font-size:12.5px;font-weight:600;line-height:1;color:var(--ink-2)}
.live::before{content:"";width:8px;height:8px;border-radius:50%;background:var(--green-dot);animation:pulse-ring 2.4s infinite}
.ver-pill{display:inline-flex;align-items:center;gap:8px;height:32px;padding:0 12px;border-radius:999px;
  background:var(--surface);border:1px solid var(--border);box-shadow:var(--shadow-sm);
  font-size:12px;font-weight:550;line-height:1;color:var(--muted);text-decoration:none;white-space:nowrap;
  transition:border-color .14s ease,background .14s ease}
.ver-pill:hover{border-color:var(--border-strong);background:var(--surface-hover);text-decoration:none}
.ver-pill code{font-size:12px;font-weight:650;color:var(--ink)}
.ver-pill .ver-sep{opacity:.45}
.ver-badge{display:inline-flex;align-items:center;height:20px;padding:0 7px;border-radius:999px;font-size:11px;font-weight:650;line-height:1}
.ver-badge.latest{background:var(--green-bg);color:var(--green)}
.ver-pill.is-outdated{border-color:var(--amber-border)}
.ver-pill.is-outdated .ver-badge{background:var(--amber-bg);color:var(--amber)}
.topbar-actions{display:flex;align-items:center;gap:9px}
.content{width:100%;margin:0;padding:22px 28px 28px;flex:1;display:flex;flex-direction:column;gap:18px}

/* ---------- metrics & single-card sections ---------- */
.metrics-bar{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));border-bottom:1px solid var(--border);background:var(--surface-2)}
.metric-cell{display:flex;align-items:center;gap:12px;padding:14px 18px;min-width:0;border-right:1px solid var(--border)}
.metric-cell:last-child{border-right:0}
.metric-link{color:inherit;text-decoration:none;transition:background .14s ease}
.metric-link:hover{background:var(--surface-hover);text-decoration:none}
.metric-link.is-outdated{background:rgba(245,158,11,.06)}
.metric-icon{display:grid;place-items:center;width:36px;height:36px;flex:none;border-radius:10px;background:var(--accent-soft);color:var(--accent)}
.metric-icon svg{width:18px;height:18px}
.metric-icon.green{background:var(--green-bg);color:var(--green)}
.metric-icon.amber{background:var(--amber-bg);color:var(--amber)}
.metric-icon.slate{background:var(--surface);color:var(--ink-2);border:1px solid var(--border)}
.metric-body{display:grid;gap:1px;min-width:0}
.metric-body span{font-size:11.5px;font-weight:600;color:var(--muted)}
.metric-body strong{font-size:20px;line-height:1.15;font-weight:700;letter-spacing:-.025em;font-variant-numeric:tabular-nums}
.metric-body small{font-size:11.5px;color:var(--muted);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}

/* ---------- paged panes ---------- */
.pane{display:none;flex:1;flex-direction:column;gap:18px;min-height:0}
body[data-pane="devices"] #devices,
body[data-pane="routes"] #routes,
body[data-pane="packages"] #packages,
body[data-pane="access"] #access,
body[data-pane="security"] #security,
body[data-pane="updates"] #updates,
body[data-pane="audit"] #audit,
body:not([data-pane]):not(:has(.pane:target)) #devices,
body:not([data-pane]) .pane:target{display:flex;animation:pane-in .16s ease}
.pane-card{display:flex;flex-direction:column;margin-bottom:0;flex:1}
.pane-card .list{flex:1;display:flex;flex-direction:column}
.pane-card .list > .empty{flex:1;align-content:center}
.card-bar{padding:16px 20px;border-bottom:1px solid var(--border);background:var(--surface-2)}
.card-section{padding:18px 20px}
.inline-form{display:grid;gap:12px;align-items:end}
.inline-form.packages-form{grid-template-columns:minmax(200px,1fr) minmax(240px,1.35fr) auto}
.inline-form .btn{height:40px}
.inline-form .compound input{flex:1 1 80px;width:auto;min-width:72px}
.kv-list{display:grid;gap:10px}
.kv-item{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:10px 12px;border-radius:10px;
  background:var(--surface-2);border:1px solid var(--border);font-size:12.5px}
.kv-item span{color:var(--muted);font-weight:500}
.kv-item strong,.kv-item code{color:var(--ink);font-weight:600;overflow-wrap:anywhere;text-align:right}
.guide-list{display:grid;gap:10px;margin-top:14px}
.guide-item{display:flex;align-items:flex-start;gap:10px;padding:11px 12px;border-radius:10px;
  background:var(--surface-2);border:1px solid var(--border);font-size:12.5px;line-height:1.55;color:var(--ink-2)}
.guide-num{display:grid;place-items:center;width:20px;height:20px;flex:none;border-radius:999px;
  background:var(--accent-soft);color:var(--accent);font-size:11px;font-weight:700;line-height:1;margin-top:1px}
.guide-item b{display:block;color:var(--ink);font-size:13px;margin-bottom:2px}
.pane-side-actions{display:flex;flex-wrap:wrap;gap:8px;margin-top:16px}
.ver-compare{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:14px}
.ver-box{display:grid;gap:6px;padding:15px 16px;border-radius:12px;background:var(--surface-2);border:1px solid var(--border)}
.ver-box.is-outdated{border-color:var(--amber-border)}
.ver-box-label{display:flex;align-items:center;gap:8px;font-size:12px;font-weight:600;color:var(--muted)}
.ver-box strong{font-size:22px;line-height:1.2;font-weight:700;letter-spacing:-.025em;font-variant-numeric:tabular-nums}
.ver-box code{font-size:12px;color:var(--muted)}

/* ---------- cards ---------- */
.card{margin-bottom:20px;background:var(--surface);border:1px solid var(--border);border-radius:var(--radius);
  box-shadow:var(--shadow-card);scroll-margin-top:72px}
.card-head{display:flex;align-items:center;justify-content:space-between;gap:14px;flex-wrap:wrap;padding:16px 20px;border-bottom:1px solid var(--border)}
.card-title{display:flex;align-items:center;gap:12px;min-width:0}
.card-title h2{font-size:15.5px;line-height:1.35;font-weight:650;letter-spacing:-.015em}
.card-title-text{min-width:0}
.tile{display:grid;place-items:center;width:38px;height:38px;flex:none;border-radius:11px;background:var(--accent-soft);color:var(--accent)}
.tile svg{width:19px;height:19px}
.tile.green{background:var(--green-bg);color:var(--green)}
.tile.amber{background:var(--amber-bg);color:var(--amber)}
.tile.slate{background:var(--surface-2);color:var(--ink-2);border:1px solid var(--border)}
.card-body{padding:20px}
.subhead{display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap;
  padding:12px 20px;border-top:1px solid var(--border);border-bottom:1px solid var(--border);background:var(--surface-2)}
.subhead.plain{border-top:0;border-radius:var(--radius) var(--radius) 0 0}
.subhead h3{font-size:12.5px;font-weight:650;letter-spacing:.01em;color:var(--ink-2)}
.subhead p{font-size:12px;color:var(--muted)}

/* ---------- callout ---------- */
.callout{display:flex;align-items:flex-start;gap:12px;padding:14px 16px;border-radius:12px;
  background:var(--amber-bg);border:1px solid var(--amber-border);color:var(--ink-2);font-size:13px;line-height:1.55}
.callout-icon{display:grid;place-items:center;width:30px;height:30px;flex:none;border-radius:9px;background:rgba(245,158,11,.15);color:var(--amber)}
.callout-icon svg{width:17px;height:17px}
.callout.info{background:var(--accent-soft);border-color:rgba(99,102,241,.25)}
.callout.info .callout-icon{background:rgba(99,102,241,.16);color:var(--accent)}
.callout-body{display:grid;gap:2px;min-width:0}
.callout-body strong{font-size:13.5px;font-weight:650;color:var(--ink)}
.callout-body a{font-weight:600}

/* ---------- rows ---------- */
.list{display:block}
.row{position:relative;display:flex;align-items:center;justify-content:space-between;gap:14px;
  padding:14px 20px;border-bottom:1px solid var(--border);transition:background .14s ease}
.row:last-child{border-bottom:0;border-radius:0 0 var(--radius) var(--radius)}
.row:hover{background:var(--surface-hover)}
.row-main{display:flex;align-items:center;gap:12px;min-width:0;flex:1}
.row-text{display:grid;gap:2px;min-width:0}
.row-text b{font-size:13.5px;font-weight:600;overflow-wrap:anywhere}
.row-text small,.row-text code{font-size:12px;color:var(--muted);overflow-wrap:anywhere}
.row-text b a{color:var(--ink)}
.row-text b a:hover{color:var(--accent)}
.row-meta{display:flex;align-items:center;gap:8px;flex-wrap:wrap;margin-top:2px}
.row-side{display:flex;align-items:center;justify-content:flex-end;gap:14px;flex-wrap:wrap;flex:none}
.row-actions{display:flex;align-items:center;gap:8px;flex-wrap:wrap}
.row-actions > form{display:inline-flex;align-items:center;gap:8px;margin:0}
.row-side > .status + .row-actions,
.row-side > .status + form.row-actions{padding-left:14px;border-left:1px solid var(--border)}
.head-tools{display:flex;align-items:center;gap:10px;flex-wrap:wrap}
.head-tools > .status + a,
.head-tools > .status + form{margin-left:2px}
.summary-strip{padding:0 0 16px;border-bottom:1px solid var(--border);margin-bottom:16px}
.summary-strip:hover{background:transparent}
.check-group{display:flex;align-items:center;gap:18px;flex-wrap:wrap}
.alert.mb{margin-bottom:16px}
.avatar{display:grid;place-items:center;width:36px;height:36px;flex:none;border-radius:10px;
  background:var(--surface-2);border:1px solid var(--border);color:var(--ink-2);font-size:13.5px;font-weight:700;line-height:1;text-transform:uppercase;overflow:hidden}
.avatar svg{width:17px;height:17px}
.avatar.accent{background:var(--accent-soft);border-color:transparent;color:var(--accent)}
.avatar.green{background:var(--green-bg);border-color:var(--green-border);color:var(--green)}
.avatar.amber{background:var(--amber-bg);border-color:var(--amber-border);color:var(--amber)}
.avatar.p-qq{background:#e0f2fe;border-color:transparent;color:#0284c7}
.avatar.p-wechat{background:#dcfce7;border-color:transparent;color:#15803d}
.avatar.p-github{background:#1e293b;border-color:transparent;color:#fff}
.avatar.p-google{background:#dbeafe;border-color:transparent;color:#1d4ed8}
.avatar.p-microsoft{background:#e0f2fe;border-color:transparent;color:#0369a1}
.avatar.p-discord{background:#e0e7ff;border-color:transparent;color:#4f46e5}
.tag{display:inline-flex;align-items:center;justify-content:center;height:22px;padding:0 8px;border-radius:6px;background:var(--surface-2);
  border:1px solid var(--border);font-size:11.5px;font-weight:600;line-height:1;color:var(--ink-2);white-space:nowrap}
.mono{font-family:var(--mono);font-size:11.5px;color:var(--muted);overflow-wrap:anywhere}
.arrow-sep{color:var(--muted);font-size:12px}
.status{display:inline-flex;align-items:center;justify-content:center;gap:6px;height:24px;padding:0 9px 0 8px;border-radius:999px;
  background:var(--surface-2);border:1px solid var(--border);color:var(--ink-2);font-size:11.5px;font-weight:600;line-height:1;white-space:nowrap}
.status::before{content:"";width:6px;height:6px;border-radius:50%;background:currentColor;flex:none}
.status.online{background:var(--green-bg);border-color:var(--green-border);color:var(--green)}
.status.online::before{animation:pulse-ring 2.4s infinite}
.status.pending{background:var(--amber-bg);border-color:var(--amber-border);color:var(--amber)}
.status.danger{background:var(--red-bg);border-color:var(--red-border);color:var(--red)}
.status.info{background:var(--accent-soft);border-color:transparent;color:var(--accent)}

/* ---------- archive drawer ---------- */
.archive-drawer{border-top:1px solid var(--border);background:var(--surface-2);border-radius:0 0 var(--radius) var(--radius)}
.archive-drawer > summary{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:12px 20px;
  list-style:none;cursor:pointer;font-size:12.5px;font-weight:600;color:var(--muted)}
.archive-drawer > summary::-webkit-details-marker{display:none}
.archive-drawer > summary:hover{color:var(--ink)}
.archive-drawer > summary svg{width:15px;height:15px;transform:rotate(-90deg);transition:transform .18s ease}
.archive-drawer[open] > summary svg{transform:rotate(0deg)}
.archive-drawer .list{border-top:1px solid var(--border);background:var(--surface)}

/* ---------- buttons ---------- */
.btn{display:inline-flex;align-items:center;justify-content:center;gap:7px;height:38px;padding:0 14px;
  border:1px solid transparent;border-radius:var(--radius-sm);background:var(--surface);color:var(--ink);font-size:13px;font-weight:600;line-height:1;text-align:center;
  white-space:nowrap;text-decoration:none;transition:background .14s ease,border-color .14s ease,box-shadow .14s ease,transform .06s ease}
.btn:hover{text-decoration:none}
.btn:active{transform:translateY(.5px)}
.btn svg{width:15px;height:15px;flex:none}
.btn.primary{background:linear-gradient(180deg,#5b54ee,#4f46e5);border-color:#4338ca;color:#fff;
  box-shadow:0 1px 2px rgba(15,23,42,.18),inset 0 1px 0 rgba(255,255,255,.18)}
.btn.primary:hover{background:linear-gradient(180deg,#635cf0,#4338ca)}
.btn.secondary{border-color:var(--border-strong);background:var(--surface);color:var(--ink-2);box-shadow:var(--shadow-sm)}
.btn.secondary:hover{background:var(--surface-2);color:var(--ink)}
.btn.ghost{border-color:transparent;background:transparent;color:var(--muted)}
.btn.ghost:hover{background:var(--surface-2);color:var(--ink)}
.btn.danger{border-color:var(--red-border);background:var(--surface);color:var(--red)}
.btn.danger:hover{background:var(--red-bg)}
.btn.warn{border-color:var(--amber-border);background:var(--surface);color:var(--amber)}
.btn.warn:hover{background:var(--amber-bg)}
.btn.sm{height:32px;padding:0 11px;font-size:12.5px;border-radius:8px;gap:6px}
.btn.sm svg{width:14px;height:14px}
.btn.block{width:100%;height:44px;font-size:13.5px}
.icon-btn{display:inline-grid;place-items:center;width:32px;height:32px;padding:0;border:1px solid var(--border-strong);
  border-radius:8px;background:var(--surface);color:var(--ink-2);box-shadow:var(--shadow-sm);
  transition:background .14s ease,color .14s ease,border-color .14s ease;text-decoration:none}
.icon-btn svg{width:14px;height:14px}
.icon-btn:hover{background:var(--surface-2);color:var(--ink);text-decoration:none}
.icon-btn.danger{border-color:var(--red-border);color:var(--red)}
.icon-btn.danger:hover{background:var(--red-bg);color:var(--red)}
.icon-btn.ghost-icon{border-color:transparent;background:transparent;box-shadow:none;color:var(--muted)}
.icon-btn.ghost-icon:hover{background:var(--surface-2);color:var(--ink)}
.icon-btn.ghost-icon.danger-hover:hover{background:var(--red-bg);color:var(--red)}

/* ---------- forms ---------- */
.form{display:flex;flex-wrap:wrap;align-items:flex-end;gap:14px}
.form.stack{display:grid;gap:16px;align-items:stretch}
.form.split{justify-content:space-between;row-gap:12px}
.form-cols{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:14px}
.form-cols.cols-3{grid-template-columns:repeat(3,minmax(0,1fr))}
.form-actions{display:flex;align-items:center;justify-content:flex-end;gap:9px;flex-wrap:wrap}
.field{display:grid;gap:6px;min-width:0}
.field.full{grid-column:1 / -1}
.field > .label{font-size:12px;font-weight:600;color:var(--ink-2)}
.field.grow{flex:1 1 240px}
.field.sm{flex:0 1 180px}
.field > small{font-size:11.5px;color:var(--muted)}
input,select{
  width:100%;height:40px;padding:0 12px;border:1px solid var(--border-strong);border-radius:var(--radius-sm);
  background:var(--surface);color:var(--ink);font:inherit;font-size:13.5px;box-shadow:var(--shadow-sm);
  transition:border-color .14s ease,box-shadow .14s ease;min-width:0}
input:hover,select:hover{border-color:var(--muted)}
input:focus,select:focus{outline:none;border-color:var(--accent);box-shadow:var(--ring)}
input::placeholder{color:var(--muted);opacity:.75}
select{appearance:none;padding-right:34px;cursor:pointer}
.select{position:relative;display:block;min-width:0}
.select > svg{position:absolute;right:11px;top:50%;transform:translateY(-50%);width:14px;height:14px;color:var(--muted);pointer-events:none}
input[type=checkbox],input[type=radio]{width:17px;height:17px;padding:0;margin:0;border:0;border-radius:0;background:none;accent-color:var(--accent);box-shadow:none;flex:none;cursor:pointer}
.check{display:flex;align-items:center;gap:9px;min-height:40px;font-size:13px;font-weight:550;color:var(--ink-2);cursor:pointer;white-space:nowrap}
.compound{display:flex;align-items:stretch;min-width:0;border:1px solid var(--border-strong);border-radius:var(--radius-sm);
  background:var(--surface);box-shadow:var(--shadow-sm);transition:border-color .14s ease,box-shadow .14s ease}
.compound:hover{border-color:var(--muted)}
.compound:focus-within{border-color:var(--accent);box-shadow:var(--ring)}
.compound input{flex:1 1 0;width:auto;min-width:0;border:0;border-radius:var(--radius-sm) 0 0 var(--radius-sm);box-shadow:none;background:transparent}
.compound input:focus{box-shadow:none}
.target-compound{overflow:hidden}
.target-compound .scheme-select{flex:0 0 82px;background:var(--surface-2);border-right:1px solid var(--border);transition:background .14s ease}
.target-compound .scheme-select:hover{background:var(--surface-hover)}
.target-compound .scheme-select select{height:38px;border:0;border-radius:0;box-shadow:none;background:transparent;padding:0 24px 0 12px;font-family:var(--mono);font-size:12.5px;font-weight:600;color:var(--ink)}
.target-compound .scheme-select select:focus{box-shadow:none}
.target-compound .scheme-select > svg{right:8px;width:13px;height:13px;color:var(--muted)}
.target-compound input{height:38px;border-radius:0;padding:0 12px}
.suffix{flex:none;display:block;padding:0 11px;line-height:38px;border-left:1px solid var(--border);color:var(--muted);
  font-size:12.5px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;max-width:34vw}
.note{margin-top:10px;font-size:12px;color:var(--muted);line-height:1.6}
.note code{background:var(--surface-2);border:1px solid var(--border);padding:2px 6px;border-radius:6px;color:var(--ink-2);overflow-wrap:anywhere}

/* ---------- device toolbar & table ---------- */
.toolbar{display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap;
  padding:13px 20px;border-bottom:1px solid var(--border);background:var(--surface-2)}
.search-box{position:relative;flex:1 1 260px;max-width:380px;min-width:200px}
.search-box svg{position:absolute;left:11px;top:50%;transform:translateY(-50%);width:15px;height:15px;color:var(--muted);pointer-events:none}
.search-box input{height:34px;padding-left:34px;font-size:13px}
.filter-pills{display:flex;align-items:center;gap:6px;flex-wrap:wrap}
.filter-pill{display:inline-flex;align-items:center;justify-content:center;gap:6px;height:30px;padding:0 12px;border-radius:999px;
  border:1px solid var(--border-strong);background:var(--surface);color:var(--ink-2);font-size:12px;font-weight:600;line-height:1;text-align:center;white-space:nowrap;
  transition:background .14s ease,border-color .14s ease,color .14s ease}
.filter-pill:hover{background:var(--surface-hover);color:var(--ink)}
.filter-pill.is-active{background:var(--accent-soft);border-color:var(--accent);color:var(--accent-ink)}
.tunnel-table-wrap{flex:1;width:100%;overflow:visible}
@media (max-width:1180px){.tunnel-table-wrap{overflow-x:auto}}
.tunnel-table{width:100%;border-collapse:collapse;font-size:13.5px}
.tunnel-table th{padding:10px 18px;text-align:left;font-size:11.5px;font-weight:700;letter-spacing:.04em;color:var(--muted);
  text-transform:uppercase;background:var(--surface-2);border-bottom:1px solid var(--border);white-space:nowrap}
.tunnel-table td{padding:12px 18px;border-bottom:1px solid var(--border);vertical-align:middle;color:var(--ink-2);white-space:nowrap}
.tunnel-table tbody tr:hover{background:var(--surface-hover)}
.tunnel-table tbody tr[hidden]{display:none}
.name-cell{display:inline-flex;align-items:center;gap:12px}
.name-cell b{font-size:13.5px;font-weight:600;color:var(--ink)}
.muted-dash{color:var(--muted);opacity:.65}
.host-stack{display:grid;gap:2px}
.host-cell{display:inline-flex;align-items:center;gap:7px}
.host-link{font-family:var(--mono);font-size:13px;font-weight:600;color:var(--ink)}
a.host-link:hover{color:var(--accent)}
.tcp-tag{background:var(--green-bg);border-color:var(--green-border);color:var(--green)}
.did-full{font-size:12px;color:var(--muted);white-space:nowrap}
.col-dev b{font-size:13.5px;font-weight:600;color:var(--ink)}
.tunnel-table th.col-act,.tunnel-table td.col-act{text-align:right}
.cell-actions{display:inline-flex;align-items:center;justify-content:flex-end;gap:8px}
.cell-actions > form{display:inline-flex;align-items:center;gap:8px;margin:0}
.row-act-btn{min-width:56px;padding:0 12px}

/* ---------- audit table ---------- */
.audit-filter-select{flex:0 0 160px}
.audit-filter-select select{height:34px;font-size:13px}
.audit-table{flex:1;display:flex;flex-direction:column}
.audit-head,.audit-row{display:grid;grid-template-columns:142px 86px 196px 76px 104px minmax(0,1fr);
  align-items:center;gap:12px;padding:11px 20px;border-bottom:1px solid var(--border)}
.audit-row > :first-child code{white-space:nowrap}
.audit-head{background:var(--surface-2);font-size:11.5px;font-weight:700;letter-spacing:.04em;color:var(--muted);text-transform:uppercase;padding-top:10px;padding-bottom:10px}
.audit-row{font-size:13px;transition:background .14s ease}
.audit-row:hover{background:var(--surface-hover)}
.audit-row[hidden]{display:none}
.audit-ip{min-width:0}
.audit-ip code{display:block;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.audit-actor{min-width:0;color:var(--ink-2);font-weight:500;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.audit-event{min-width:0;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.audit-event b{font-weight:600;color:var(--ink)}
.muted-inline{font-size:12px;color:var(--muted)}
.audit-detail{display:flex;align-items:center;gap:8px;flex-wrap:wrap;font-size:12.5px;color:var(--ink-2);overflow-wrap:anywhere}

/* ---------- modals ---------- */
dialog.modal{margin:auto;padding:0;border:1px solid var(--border);border-radius:18px;background:var(--surface);
  color:var(--ink);width:min(460px,calc(100vw - 32px));box-shadow:var(--shadow-pop);overflow:hidden}
dialog.modal:focus,dialog.modal:focus-visible{outline:none}
dialog.modal.wide{width:min(540px,calc(100vw - 32px))}
dialog.modal::backdrop{background:rgba(2,6,23,.58);backdrop-filter:blur(4px);-webkit-backdrop-filter:blur(4px)}
.modal-head{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:16px 20px;border-bottom:1px solid var(--border)}
.modal-head h3{font-size:15.5px;font-weight:650;letter-spacing:-.01em}
.modal-body{padding:20px;display:grid;gap:14px}
.modal-foot{display:flex;align-items:center;justify-content:flex-end;gap:9px;padding:14px 20px;
  border-top:1px solid var(--border);background:var(--surface-2)}
.cmd-box{margin:0;padding:12px 14px;border-radius:10px;background:var(--surface-2);border:1px solid var(--border);
  font-family:var(--mono);font-size:12px;line-height:1.6;color:var(--ink);white-space:pre-wrap;word-break:break-all;user-select:all}

/* ---------- empty states ---------- */
.empty{display:grid;justify-items:center;gap:6px;padding:38px 20px;text-align:center;color:var(--muted)}
.empty-icon{display:grid;place-items:center;width:46px;height:46px;margin-bottom:4px;border-radius:13px;
  background:var(--surface-2);border:1px solid var(--border);color:var(--muted)}
.empty-icon svg{width:20px;height:20px}
.empty b{font-size:13.5px;font-weight:600;color:var(--ink-2)}
.empty span{font-size:12.5px;max-width:36ch}

/* ---------- provider list ---------- */
.provider-list{display:block}
.provider-item{border-bottom:1px solid var(--border)}
.provider-item:last-child{border-bottom:0}
.provider > summary{display:flex;align-items:center;gap:12px;padding:13px 20px;list-style:none;cursor:pointer;transition:background .14s ease}
.provider > summary::-webkit-details-marker{display:none}
.provider > summary:hover{background:var(--surface-hover)}
.provider > summary .row-text{flex:1}
.provider-chevron{display:grid;place-items:center;width:24px;height:24px;flex:none;color:var(--muted);transform:rotate(-90deg);transition:transform .2s ease}
.provider-chevron svg{width:15px;height:15px}
.provider[open] .provider-chevron{transform:rotate(0deg);color:var(--ink)}
.provider-form{display:grid;gap:14px;padding:16px 20px;border-top:1px solid var(--border);background:var(--surface-2)}
.provider-fields{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr) auto;gap:12px;align-items:end}
.provider-fields .check{height:40px;align-items:center}
.settings-form{display:flex;flex-direction:column}
.subhead-hint{font-size:12px;font-weight:400;color:var(--muted)}
.subhead-tools{display:flex;align-items:center;gap:8px}
.save-bar{display:flex;align-items:center;justify-content:space-between;gap:14px;flex-wrap:wrap;padding:15px 20px;border-top:1px solid var(--border);border-bottom:1px solid var(--border);background:var(--surface-2)}
.save-bar:last-child{border-bottom:0}
.save-hint{font-size:12.5px;color:var(--muted)}
.dev-sub{font-size:11.5px;line-height:1.35;color:var(--muted)}
input.file-input{height:auto;padding:8px 10px;font-size:13px;cursor:pointer}
input.file-input::file-selector-button{margin-right:10px;padding:5px 11px;border:1px solid var(--border-strong);border-radius:7px;background:var(--surface-2);color:var(--ink-2);font:inherit;font-size:12px;font-weight:600;cursor:pointer;transition:background .14s ease,border-color .14s ease}
input.file-input::file-selector-button:hover{background:var(--surface-hover);color:var(--ink)}
.callback-row{display:flex;align-items:center;justify-content:space-between;gap:10px;flex-wrap:wrap;font-size:12px;color:var(--muted)}
.callback-meta{display:flex;align-items:center;gap:8px;flex-wrap:wrap;min-width:0}
.callback-row code{background:var(--surface);border:1px solid var(--border);padding:3px 8px;border-radius:7px;color:var(--ink-2);overflow-wrap:anywhere}

/* ---------- alerts ---------- */
.alert{display:flex;align-items:flex-start;gap:9px;padding:11px 13px;border-radius:11px;background:var(--red-bg);
  border:1px solid var(--red-border);color:var(--red);font-size:13px;font-weight:500;line-height:1.5}
.alert:focus,.alert:focus-visible{outline:none;box-shadow:none}
.alert svg{width:16px;height:16px;flex:none;margin-top:2px}
.alert.top{margin-top:16px}

/* ---------- auth pages ---------- */
.auth-body{position:relative;min-height:100vh;display:grid;place-items:center;padding:clamp(20px,4vw,56px);overflow-x:hidden;
  background:
    radial-gradient(920px 600px at 62% 18%,rgba(124,58,237,.46),transparent 62%),
    radial-gradient(840px 580px at 14% 88%,rgba(56,189,248,.24),transparent 60%),
    radial-gradient(640px 440px at 90% 90%,rgba(99,102,241,.22),transparent 60%),
    linear-gradient(160deg,#111834 0%,#070b14 100%)}
.auth-body::after{content:"";position:fixed;inset:0;pointer-events:none;opacity:.45;
  background-image:radial-gradient(rgba(255,255,255,.14) 1px,transparent 1px);background-size:24px 24px;
  -webkit-mask-image:radial-gradient(ellipse at 58% 36%,#000 12%,transparent 78%);
  mask-image:radial-gradient(ellipse at 58% 36%,#000 12%,transparent 78%)}
.auth-body > *{position:relative;z-index:1}
.auth-card{display:grid;grid-template-columns:minmax(0,1.1fr) minmax(360px,430px);align-items:center;gap:clamp(32px,6vw,88px);width:min(100%,1120px)}
.auth-card.setup-card{width:min(100%,1160px);grid-template-columns:minmax(0,.9fr) minmax(420px,540px)}
.auth-art{display:flex;flex-direction:column;justify-content:center;gap:28px;color:#fff}
.auth-art-body{display:grid;gap:18px}
.art-title{font-size:clamp(30px,3.6vw,44px);line-height:1.18;font-weight:700;letter-spacing:-.035em}
.auth-form{display:flex;flex-direction:column;justify-content:center;padding:clamp(28px,3.6vw,42px);min-width:0;
  background:rgba(255,255,255,.95);border:1px solid rgba(255,255,255,.55);border-radius:24px;
  box-shadow:0 28px 64px -20px rgba(2,6,23,.55),0 2px 10px rgba(2,6,23,.2);
  backdrop-filter:blur(20px);-webkit-backdrop-filter:blur(20px)}
@media (prefers-color-scheme:dark){
  .auth-form,.simple-card{background:rgba(15,23,42,.74);border-color:rgba(255,255,255,.1);
    box-shadow:0 28px 64px -18px rgba(0,0,0,.72),inset 0 1px 0 rgba(255,255,255,.06)}
}
.auth-form h1{font-size:clamp(22px,2.4vw,26px);letter-spacing:-.03em;overflow-wrap:anywhere}
.mobile-brand{display:none;margin-bottom:24px}
.auth-form form{margin-top:22px}
.form-list{display:grid;gap:14px}
.guest-host{font-size:clamp(20px,2.4vw,25px);line-height:1.25;font-weight:700;letter-spacing:-.025em;overflow-wrap:anywhere}
.social-grid{display:grid;gap:9px;margin-top:16px}
.social-btn{display:flex;align-items:center;gap:11px;height:44px;padding:0 12px;border:1px solid var(--border-strong);
  border-radius:11px;background:var(--surface);color:var(--ink);font-size:13.5px;font-weight:600;text-decoration:none;
  box-shadow:var(--shadow-sm);transition:background .14s ease,border-color .14s ease}
.social-btn:hover{background:var(--surface-hover);border-color:var(--accent);text-decoration:none}
.social-btn .avatar{width:28px;height:28px;border-radius:8px;font-size:11.5px}
.social-btn .go{margin-left:auto;display:grid;place-items:center;color:var(--muted)}
.social-btn .go svg{width:15px;height:15px}
.divider{display:flex;align-items:center;gap:12px;margin:20px 0 4px;color:var(--muted);font-size:11.5px;font-weight:600}
.divider::before,.divider::after{content:"";flex:1;height:1px;background:var(--border)}
.simple-card{display:grid;justify-items:center;gap:10px;width:min(100%,440px);padding:clamp(28px,5vw,42px);
  text-align:center;background:var(--surface);border:1px solid var(--border);border-radius:24px;box-shadow:var(--shadow-pop)}
.big-icon{display:grid;place-items:center;width:56px;height:56px;margin-bottom:6px;border-radius:16px;background:var(--amber-bg);color:var(--amber)}
.big-icon svg{width:26px;height:26px}
.big-icon.green{background:var(--green-bg);color:var(--green)}
.simple-card h1{font-size:22px;line-height:1.3;letter-spacing:-.02em;max-width:22ch}
.simple-card p{font-size:13.5px;color:var(--muted);line-height:1.6;max-width:34ch}
.simple-card .btn{margin-top:10px}
.code-pill{display:inline-flex;align-items:center;justify-content:center;height:28px;padding:0 11px;border-radius:8px;background:var(--surface-2);
  border:1px solid var(--border);font-family:var(--mono);font-size:12px;line-height:1;color:var(--ink-2)}

/* ---------- responsive ---------- */
@media (max-width:1100px){
  .metrics-bar{grid-template-columns:repeat(2,minmax(0,1fr))}
  .metric-cell:nth-child(2n){border-right:0}
  .metric-cell:nth-child(-n+2){border-bottom:1px solid var(--border)}
}
@media (max-width:1000px){
  .shell{grid-template-columns:minmax(0,1fr);height:auto;overflow:visible}
  .main{height:auto;overflow:visible}
  .sidebar{position:static;height:auto;flex-direction:row;align-items:center;gap:14px;padding:12px 16px;overflow:visible;min-width:0;border-right:0;border-bottom:1px solid rgba(255,255,255,.08)}
  .sidebar .brand-text small,.side-foot,.nav-label,.nav-pill,.nav-dot{display:none}
  .logo{width:34px;height:34px;border-radius:10px}
  .nav{display:flex;gap:4px;overflow-x:auto;padding-bottom:2px;margin-left:auto;min-width:0;max-width:100%}
  .nav-group{margin-top:0;display:flex;gap:4px}
  .nav-group + .nav-group{margin-top:0}
  .nav a{padding:8px 10px;font-size:13px;white-space:nowrap}
  .nav a svg{width:16px;height:16px}
}
@media (max-width:860px){
  .auth-card,.auth-card.setup-card{grid-template-columns:1fr;width:min(100%,440px)}
  .auth-art{display:none}
  .mobile-brand{display:flex}
  .topbar{padding-top:14px}
  .form-cols.cols-3,.inline-form.packages-form,.provider-fields{grid-template-columns:1fr}
  .audit-head{display:none}
  .audit-row{grid-template-columns:1fr;gap:6px;padding:12px 15px}
}
@media (max-width:640px){
  .topbar{padding:12px 15px;flex-wrap:wrap}
  .ver-pill{display:none}
  .ver-compare{grid-template-columns:1fr}
  .content{padding:16px 15px 36px}
  .metric-cell{padding:12px 14px;gap:10px}
  .metric-icon{width:32px;height:32px;border-radius:9px}
  .metric-body strong{font-size:18px}
  .audit-filter-select{flex:1 1 100%}
  .card-head,.card-body,.card-bar,.card-section,.provider > summary,.provider-form{padding-left:15px;padding-right:15px}
  .row{padding:12px 15px;flex-wrap:wrap}
  .row-side{width:100%;justify-content:space-between}
  .row-side > .status + .row-actions,
  .row-side > .status + form.row-actions{padding-left:0;border-left:0}
  .form-cols{grid-template-columns:1fr}
  .edit-pop{width:min(310px,calc(100vw - 30px));right:0}
  .row-actions{flex:1;justify-content:flex-end}
  .page-actions{width:100%}
  .page-actions .btn{flex:1}
  .subhead{padding-left:15px;padding-right:15px}
  .sidebar{flex-wrap:wrap;gap:10px 14px}
  .nav{width:100%;margin-left:0;order:2;padding-bottom:0;flex-wrap:wrap;overflow:visible;row-gap:2px}
  .nav a{padding:7px 9px;font-size:12.5px}
  .nav a svg{width:15px;height:15px}
}
@media (max-width:420px){
  .suffix{max-width:34vw;padding:0 9px}
}
@media (prefers-reduced-motion:reduce){
  *{scroll-behavior:auto!important;transition:none!important;animation:none!important}
}
` + designCSS
