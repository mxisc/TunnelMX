package main

const viewsHTML = `
{{define "head"}}<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="theme-color" content="#090d16">
{{if .}}{{if .PreconnectOrigin}}<link rel="preconnect" href="{{.PreconnectOrigin}}">{{end}}{{end}}
<link rel="icon" type="image/png" href="{{iconURL}}">
<link rel="apple-touch-icon" href="{{iconURL}}">
<title>TunnelMX</title>
<style>
:root{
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
*{box-sizing:border-box}
html{scroll-behavior:smooth}
body{margin:0;font:14px/1.55 var(--font);color:var(--ink);background:var(--bg);-webkit-font-smoothing:antialiased;text-rendering:optimizeLegibility}
h1,h2,h3,p,ul{margin:0}
ul{padding:0;list-style:none}
a{color:var(--accent);text-decoration:none}
a:hover{text-decoration:underline;text-underline-offset:3px}
code{font-family:var(--mono);font-size:.9em}
button{font:inherit;color:inherit;cursor:pointer}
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
.shell{display:grid;grid-template-columns:260px minmax(0,1fr);height:100vh;overflow:hidden}
.sidebar{position:relative;height:100vh;display:flex;flex-direction:column;gap:22px;padding:22px 14px;
  overflow-y:auto;color:#94a3b8;border-right:1px solid rgba(255,255,255,.06);
  background:
    radial-gradient(420px 260px at 0% 0%,rgba(99,102,241,.28),transparent 70%),
    linear-gradient(180deg,#0b1120 0%,#070b14 100%)}
.sidebar::-webkit-scrollbar{width:6px}
.sidebar::-webkit-scrollbar-thumb{background:rgba(255,255,255,.14);border-radius:99px}
.nav{display:grid;gap:2px}
.nav-group{margin-top:10px}
.nav-label{display:block;padding:6px 12px 6px;font-size:10.5px;font-weight:700;letter-spacing:.12em;color:#64748b;text-transform:uppercase}
.nav a{display:flex;align-items:center;gap:10px;padding:9px 12px;border-radius:10px;color:#cbd5e1;
  font-size:13.5px;font-weight:500;text-decoration:none;transition:background .15s ease,color .15s ease}
.nav a svg{width:17px;height:17px;flex:none;opacity:.75;transition:opacity .15s ease}
.nav a:hover,.nav a:focus-visible{background:rgba(255,255,255,.07);color:#fff;text-decoration:none}
.nav a:hover svg{opacity:1}
.nav-pill{margin-left:auto;display:inline-flex;align-items:center;justify-content:center;min-width:20px;height:20px;padding:0 6px;
  border-radius:999px;background:rgba(255,255,255,.09);color:#cbd5e1;font-size:11px;font-weight:650;font-variant-numeric:tabular-nums}
.nav-pill.amber{background:rgba(245,158,11,.2);color:#fcd34d}
.nav-dot{margin-left:auto;width:7px;height:7px;border-radius:50%;background:#10b981;box-shadow:0 0 0 3px rgba(16,185,129,.2)}
body[data-pane="devices"] .nav a[href="#devices"],
body[data-pane="routes"] .nav a[href="#routes"],
body[data-pane="packages"] .nav a[href="#packages"],
body[data-pane="pipeline"] .nav a[href="#pipeline"],
body[data-pane="hot-update"] .nav a[href="#hot-update"],
body[data-pane="guest-auth"] .nav a[href="#guest-auth"],
body[data-pane="password"] .nav a[href="#password"],
body:not([data-pane]):not(:has(.pane:target)) .nav a[href="#devices"],
body:not([data-pane]):has(#devices:target) .nav a[href="#devices"],
body:not([data-pane]):has(#routes:target) .nav a[href="#routes"],
body:not([data-pane]):has(#packages:target) .nav a[href="#packages"],
body:not([data-pane]):has(#pipeline:target) .nav a[href="#pipeline"],
body:not([data-pane]):has(#hot-update:target) .nav a[href="#hot-update"],
body:not([data-pane]):has(#guest-auth:target) .nav a[href="#guest-auth"],
body:not([data-pane]):has(#password:target) .nav a[href="#password"]{
  background:linear-gradient(90deg,rgba(99,102,241,.28),rgba(99,102,241,.08));
  color:#fff;box-shadow:inset 0 0 0 1px rgba(129,140,248,.32)}
body[data-pane="devices"] .nav a[href="#devices"] svg,
body[data-pane="routes"] .nav a[href="#routes"] svg,
body[data-pane="packages"] .nav a[href="#packages"] svg,
body[data-pane="pipeline"] .nav a[href="#pipeline"] svg,
body[data-pane="hot-update"] .nav a[href="#hot-update"] svg,
body[data-pane="guest-auth"] .nav a[href="#guest-auth"] svg,
body[data-pane="password"] .nav a[href="#password"] svg,
body:not([data-pane]):not(:has(.pane:target)) .nav a[href="#devices"] svg,
body:not([data-pane]):has(#devices:target) .nav a[href="#devices"] svg,
body:not([data-pane]):has(#routes:target) .nav a[href="#routes"] svg,
body:not([data-pane]):has(#packages:target) .nav a[href="#packages"] svg,
body:not([data-pane]):has(#pipeline:target) .nav a[href="#pipeline"] svg,
body:not([data-pane]):has(#hot-update:target) .nav a[href="#hot-update"] svg,
body:not([data-pane]):has(#guest-auth:target) .nav a[href="#guest-auth"] svg,
body:not([data-pane]):has(#password:target) .nav a[href="#password"] svg{opacity:1;color:#a5b4fc}
.side-foot{margin-top:auto;padding:13px 14px;border:1px solid rgba(255,255,255,.08);border-radius:12px;background:rgba(255,255,255,.04)}
.side-foot-k{display:block;font-size:10.5px;font-weight:650;letter-spacing:.1em;color:#64748b;text-transform:uppercase}
.side-foot code{display:block;margin-top:4px;font-size:12px;line-height:1.45;color:#c7d2fe;overflow-wrap:anywhere}

.main{min-width:0;height:100vh;overflow-y:auto;display:flex;flex-direction:column}
.topbar{position:sticky;top:0;z-index:20;display:flex;align-items:center;justify-content:space-between;gap:16px;
  padding:14px 28px;background:rgba(244,245,248,.82);
  backdrop-filter:blur(12px);-webkit-backdrop-filter:blur(12px);border-bottom:1px solid var(--border)}
@media (prefers-color-scheme:dark){
  .topbar{background:rgba(9,13,22,.82)}
}
.live{display:inline-flex;align-items:center;gap:9px;height:32px;padding:0 13px 0 11px;border-radius:999px;
  background:var(--surface);border:1px solid var(--border);box-shadow:var(--shadow-sm);
  font-size:12.5px;font-weight:600;color:var(--ink-2)}
.live::before{content:"";width:8px;height:8px;border-radius:50%;background:var(--green-dot);animation:pulse-ring 2.4s infinite}
.topbar-actions{display:flex;align-items:center;gap:9px}
.content{width:100%;margin:0;padding:22px 28px 28px;flex:1;display:flex;flex-direction:column;gap:18px}

/* ---------- stats ---------- */
.stats{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:14px}
.stats.overview-strip{display:none}
body[data-pane="devices"] .stats.overview-strip,
body:not([data-pane]):not(:has(.pane:target)) .stats.overview-strip,
body:not([data-pane]):has(#devices:target) .stats.overview-strip{display:grid}

/* ---------- paged panes ---------- */
.pane{display:none;flex:1;flex-direction:column;gap:18px;min-height:0}
body[data-pane="devices"] #devices,
body[data-pane="routes"] #routes,
body[data-pane="packages"] #packages,
body[data-pane="pipeline"] #pipeline,
body[data-pane="hot-update"] #hot-update,
body[data-pane="guest-auth"] #guest-auth,
body[data-pane="password"] #password,
body:not([data-pane]):not(:has(.pane:target)) #devices,
body:not([data-pane]) .pane:target{display:flex;animation:pane-in .16s ease}
.pane-grid{display:grid;grid-template-columns:minmax(0,1.4fr) minmax(300px,.6fr);gap:18px;flex:1;align-items:stretch}
.pane-grid.builder{grid-template-columns:minmax(320px,380px) minmax(0,1fr)}
.pane-grid.even{grid-template-columns:minmax(0,1.1fr) minmax(340px,.9fr)}
.pane-card{display:flex;flex-direction:column;margin-bottom:0;height:100%}
.pane-card .list{flex:1;display:flex;flex-direction:column}
.pane-card .list > .empty{flex:1;align-content:center}
.kv-list{display:grid;gap:10px}
.kv-item{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:10px 12px;border-radius:10px;
  background:var(--surface-2);border:1px solid var(--border);font-size:12.5px}
.kv-item span{color:var(--muted);font-weight:500}
.kv-item strong,.kv-item code{color:var(--ink);font-weight:600;overflow-wrap:anywhere;text-align:right}
.guide-list{display:grid;gap:10px;margin-top:14px}
.guide-item{display:flex;align-items:flex-start;gap:10px;padding:11px 12px;border-radius:10px;
  background:var(--surface-2);border:1px solid var(--border);font-size:12.5px;line-height:1.55;color:var(--ink-2)}
.guide-num{display:grid;place-items:center;width:20px;height:20px;flex:none;border-radius:999px;
  background:var(--accent-soft);color:var(--accent);font-size:11px;font-weight:700;margin-top:1px}
.guide-item b{display:block;color:var(--ink);font-size:13px;margin-bottom:2px}
.pane-side-actions{display:flex;flex-wrap:wrap;gap:8px;margin-top:16px}
.stat{display:flex;align-items:center;gap:14px;padding:16px 18px;background:var(--surface);border:1px solid var(--border);
  border-radius:var(--radius);box-shadow:var(--shadow-card)}
.stat-icon{display:grid;place-items:center;width:42px;height:42px;flex:none;border-radius:12px;background:var(--accent-soft);color:var(--accent)}
.stat-icon svg{width:20px;height:20px}
.stat-icon.green{background:var(--green-bg);color:var(--green)}
.stat-icon.amber{background:var(--amber-bg);color:var(--amber)}
.stat-icon.slate{background:var(--surface-2);color:var(--ink-2);border:1px solid var(--border)}
.stat-body{display:grid;gap:2px;min-width:0}
.stat-body span{font-size:12px;font-weight:600;color:var(--muted)}
.stat-body strong{font-size:24px;line-height:1.15;font-weight:700;letter-spacing:-.03em;font-variant-numeric:tabular-nums}
.stat-body small{font-size:11.5px;color:var(--muted)}

/* ---------- cards ---------- */
.card{margin-bottom:20px;background:var(--surface);border:1px solid var(--border);border-radius:var(--radius);
  box-shadow:var(--shadow-card);scroll-margin-top:72px}
.card-head{display:flex;align-items:center;justify-content:space-between;gap:14px;flex-wrap:wrap;padding:16px 20px;border-bottom:1px solid var(--border)}
.card-title{display:flex;align-items:center;gap:12px;min-width:0}
.card-title h2{font-size:15.5px;line-height:1.35;font-weight:650;letter-spacing:-.015em}
.card-title-sub{font-size:12px;color:var(--muted);margin-top:1px}
.card-title-text{min-width:0}
.tile{display:grid;place-items:center;width:38px;height:38px;flex:none;border-radius:11px;background:var(--accent-soft);color:var(--accent)}
.tile svg{width:19px;height:19px}
.tile.green{background:var(--green-bg);color:var(--green)}
.tile.amber{background:var(--amber-bg);color:var(--amber)}
.tile.slate{background:var(--surface-2);color:var(--ink-2);border:1px solid var(--border)}
.card-body{padding:20px}
.subhead{display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap;
  padding:12px 20px;border-top:1px solid var(--border);border-bottom:1px solid var(--border);background:var(--surface-2)}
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
.row.is-pending{box-shadow:inset 3px 0 0 var(--amber-dot);background:rgba(245,158,11,.03)}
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
  background:var(--surface-2);border:1px solid var(--border);color:var(--ink-2);font-size:13.5px;font-weight:700;text-transform:uppercase;overflow:hidden}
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
.tag{display:inline-flex;align-items:center;height:22px;padding:0 8px;border-radius:6px;background:var(--surface-2);
  border:1px solid var(--border);font-size:11.5px;font-weight:600;color:var(--ink-2);white-space:nowrap}
.mono{font-family:var(--mono);font-size:11.5px;color:var(--muted);overflow-wrap:anywhere}
.arrow-sep{color:var(--muted);font-size:12px}
.status{display:inline-flex;align-items:center;gap:6px;height:24px;padding:0 9px 0 8px;border-radius:999px;
  background:var(--surface-2);border:1px solid var(--border);color:var(--ink-2);font-size:11.5px;font-weight:600;white-space:nowrap}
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
.archive-drawer > summary svg{width:15px;height:15px;transition:transform .18s ease}
.archive-drawer[open] > summary svg{transform:rotate(180deg)}
.archive-drawer .list{border-top:1px solid var(--border);background:var(--surface)}

/* ---------- buttons ---------- */
.btn{display:inline-flex;align-items:center;justify-content:center;gap:7px;height:38px;padding:0 14px;
  border:1px solid transparent;border-radius:var(--radius-sm);background:var(--surface);color:var(--ink);font-size:13px;font-weight:600;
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

/* ---------- forms ---------- */
.form{display:flex;flex-wrap:wrap;align-items:flex-end;gap:14px}
.form.stack{display:grid;gap:16px;align-items:stretch}
.form.split{justify-content:space-between;row-gap:12px}
.form-cols{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:14px}
.form-actions{display:flex;align-items:center;justify-content:flex-end;gap:9px;flex-wrap:wrap}
.field{display:grid;gap:6px;min-width:0}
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
.compound input{width:130px;border:0;border-radius:var(--radius-sm) 0 0 var(--radius-sm);box-shadow:none;background:transparent}
.compound input:focus{box-shadow:none}
.suffix{display:block;padding:0 11px;line-height:38px;border-left:1px solid var(--border);color:var(--muted);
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
.filter-pill{display:inline-flex;align-items:center;gap:6px;height:30px;padding:0 11px;border-radius:999px;
  border:1px solid var(--border-strong);background:var(--surface);color:var(--ink-2);font-size:12px;font-weight:600;
  transition:background .14s ease,border-color .14s ease,color .14s ease}
.filter-pill:hover{background:var(--surface-hover);color:var(--ink)}
.filter-pill.is-active{background:var(--accent-soft);border-color:var(--accent);color:var(--accent-ink)}
.dev-table{flex:1;display:flex;flex-direction:column}
.dev-head,.dev-row{display:grid;grid-template-columns:minmax(220px,1.5fr) minmax(150px,.95fr) 110px auto;
  align-items:center;gap:16px;padding:12px 20px;border-bottom:1px solid var(--border)}
.dev-head{background:var(--surface-2);font-size:11.5px;font-weight:700;letter-spacing:.04em;color:var(--muted);text-transform:uppercase;padding-top:10px;padding-bottom:10px}
.dev-head > :last-child{text-align:right}
.dev-row{transition:background .14s ease}
.dev-row:hover{background:var(--surface-hover)}
.dev-row.is-pending{box-shadow:inset 3px 0 0 var(--amber-dot);background:rgba(245,158,11,.03)}
.dev-row[hidden]{display:none}
.dev-ver{display:flex;align-items:center;gap:6px;flex-wrap:wrap;min-width:0}
.dev-actions{display:flex;align-items:center;justify-content:flex-end;gap:8px;flex-wrap:wrap}
.dev-actions > form{display:inline-flex;align-items:center;gap:8px;margin:0}

/* ---------- modals ---------- */
dialog.modal{margin:auto;padding:0;border:1px solid var(--border);border-radius:18px;background:var(--surface);
  color:var(--ink);width:min(460px,calc(100vw - 32px));box-shadow:var(--shadow-pop);overflow:hidden}
dialog.modal.wide{width:min(540px,calc(100vw - 32px))}
dialog.modal::backdrop{background:rgba(2,6,23,.58);backdrop-filter:blur(4px);-webkit-backdrop-filter:blur(4px)}
.modal-head{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:16px 20px;border-bottom:1px solid var(--border)}
.modal-head h3{font-size:15.5px;font-weight:650;letter-spacing:-.01em}
.modal-body{padding:20px;display:grid;gap:14px}
.modal-foot{display:flex;align-items:center;justify-content:flex-end;gap:9px;padding:14px 20px;
  border-top:1px solid var(--border);background:var(--surface-2)}

/* ---------- empty states ---------- */
.empty{display:grid;justify-items:center;gap:6px;padding:38px 20px;text-align:center;color:var(--muted)}
.empty-icon{display:grid;place-items:center;width:46px;height:46px;margin-bottom:4px;border-radius:13px;
  background:var(--surface-2);border:1px solid var(--border);color:var(--muted)}
.empty-icon svg{width:20px;height:20px}
.empty b{font-size:13.5px;font-weight:600;color:var(--ink-2)}
.empty span{font-size:12.5px;max-width:36ch}

/* ---------- provider grid ---------- */
.provider-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:12px;padding:18px 20px;border-top:1px solid var(--border)}
.provider-card{border:1px solid var(--border);border-radius:13px;background:var(--surface);overflow:hidden;transition:border-color .14s ease}
.provider-card:has(.provider[open]){border-color:var(--border-strong);grid-column:1 / -1}
.provider > summary{display:flex;align-items:center;gap:12px;padding:13px 15px;list-style:none;cursor:pointer;transition:background .14s ease}
.provider > summary::-webkit-details-marker{display:none}
.provider > summary:hover{background:var(--surface-hover)}
.provider > summary .row-text{flex:1}
.provider-chevron{display:grid;place-items:center;width:24px;height:24px;flex:none;color:var(--muted);transition:transform .2s ease}
.provider-chevron svg{width:15px;height:15px}
.provider[open] .provider-chevron{transform:rotate(180deg);color:var(--ink)}
.provider-form{display:flex;flex-wrap:wrap;align-items:flex-end;gap:14px;padding:16px;border-top:1px solid var(--border);background:var(--surface-2)}
.callback-row{flex-basis:100%;display:flex;align-items:center;gap:8px;flex-wrap:wrap;font-size:12px;color:var(--muted)}
.callback-row code{background:var(--surface);border:1px solid var(--border);padding:3px 8px;border-radius:7px;color:var(--ink-2);overflow-wrap:anywhere}

/* ---------- alerts ---------- */
.alert{display:flex;align-items:flex-start;gap:9px;padding:11px 13px;border-radius:11px;background:var(--red-bg);
  border:1px solid var(--red-border);color:var(--red);font-size:13px;font-weight:500;line-height:1.5}
.alert svg{width:16px;height:16px;flex:none;margin-top:2px}
.alert.top{margin-top:16px}

/* ---------- auth pages ---------- */
.auth-body{min-height:100vh;display:grid;place-items:center;padding:clamp(16px,3vw,40px);
  background:
    radial-gradient(900px 500px at 14% 8%,rgba(99,102,241,.16),transparent 60%),
    radial-gradient(800px 520px at 88% 92%,rgba(14,165,233,.13),transparent 62%),
    var(--bg)}
.auth-card{display:grid;grid-template-columns:1.02fr .98fr;width:min(100%,940px);overflow:hidden;
  background:var(--surface);border:1px solid var(--border);border-radius:24px;box-shadow:var(--shadow-pop)}
.auth-card.setup-card{width:min(100%,1020px);grid-template-columns:.86fr 1.14fr}
.auth-art{position:relative;display:flex;flex-direction:column;gap:28px;padding:34px;color:#fff;overflow:hidden;
  background:
    radial-gradient(520px 320px at 100% 0%,rgba(124,58,237,.52),transparent 62%),
    radial-gradient(480px 380px at 0% 100%,rgba(56,189,248,.24),transparent 60%),
    linear-gradient(160deg,#111834 0%,#070b14 100%)}
.auth-art::after{content:"";position:absolute;inset:0;pointer-events:none;opacity:.45;
  background-image:radial-gradient(rgba(255,255,255,.12) 1px,transparent 1px);background-size:22px 22px;
  -webkit-mask-image:radial-gradient(ellipse at 70% 35%,#000 10%,transparent 75%);
  mask-image:radial-gradient(ellipse at 70% 35%,#000 10%,transparent 75%)}
.auth-art > *{position:relative;z-index:1}
.auth-art-body{margin-top:auto;display:grid;gap:16px}
.art-title{font-size:clamp(24px,2.5vw,30px);line-height:1.22;font-weight:700;letter-spacing:-.03em}
.art-badges{display:flex;flex-wrap:wrap;gap:8px}
.art-badge{display:inline-flex;align-items:center;gap:6px;padding:5px 10px;border-radius:999px;
  background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.12);font-size:12px;color:#cbd5e1}
.auth-form{display:flex;flex-direction:column;justify-content:center;padding:clamp(26px,4.2vw,48px);min-width:0}
.auth-form h1{font-size:clamp(22px,2.4vw,26px);letter-spacing:-.03em;overflow-wrap:anywhere}
.auth-desc{margin-top:6px;font-size:13.5px;color:var(--muted)}
.eyebrow{display:inline-block;margin-bottom:8px;font-size:11px;font-weight:700;letter-spacing:.14em;color:var(--accent);text-transform:uppercase}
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
.code-pill{display:inline-flex;align-items:center;height:28px;padding:0 11px;border-radius:8px;background:var(--surface-2);
  border:1px solid var(--border);font-family:var(--mono);font-size:12px;color:var(--ink-2)}

/* ---------- responsive ---------- */
@media (max-width:1180px){
  .pane-grid,.pane-grid.builder,.pane-grid.even{grid-template-columns:1fr}
  .pane-card{height:auto}
}
@media (max-width:1100px){
  .stats{grid-template-columns:repeat(2,minmax(0,1fr))}
}
@media (max-width:1000px){
  .shell{grid-template-columns:minmax(0,1fr);height:auto;overflow:visible}
  .main{height:auto;overflow:visible}
  .sidebar{position:static;height:auto;flex-direction:row;align-items:center;gap:14px;padding:12px 16px;overflow:visible;min-width:0;border-right:0;border-bottom:1px solid rgba(255,255,255,.08)}
  .sidebar .brand-text small,.side-foot,.nav-label,.nav-pill,.nav-dot{display:none}
  .logo{width:34px;height:34px;border-radius:10px}
  .nav{display:flex;gap:4px;overflow-x:auto;padding-bottom:2px;margin-left:auto;min-width:0;max-width:100%}
  .nav-group{margin-top:0;display:flex;gap:4px}
  .nav a{padding:8px 10px;font-size:13px;white-space:nowrap}
  .nav a svg{width:16px;height:16px}
}
@media (max-width:860px){
  .auth-card,.auth-card.setup-card{grid-template-columns:1fr;width:min(100%,480px)}
  .auth-art{display:none}
  .mobile-brand{display:flex}
  .topbar{padding-top:14px}
  .provider-grid{grid-template-columns:1fr}
  .dev-head{display:none}
  .dev-row{grid-template-columns:1fr;gap:10px;padding:14px 15px}
  .dev-actions{justify-content:flex-start}
}
@media (max-width:640px){
  .topbar{padding:12px 15px}
  .content{padding:16px 15px 36px}
  .stats{grid-template-columns:1fr 1fr;gap:10px}
  .stat{padding:13px;gap:10px}
  .stat-icon{width:36px;height:36px;border-radius:10px}
  .stat-body strong{font-size:20px}
  .card-head,.card-body{padding-left:15px;padding-right:15px}
  .provider-grid{padding:14px 15px}
  .row{padding:12px 15px;flex-wrap:wrap}
  .row-side{width:100%;justify-content:space-between}
  .row-side > .status + .row-actions,
  .row-side > .status + form.row-actions{padding-left:0;border-left:0}
  .form-cols{grid-template-columns:1fr}
  .compound input{width:96px}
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
</style>
</head>{{end}}

{{define "glyph"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 20v-7.5a8 8 0 0 1 16 0V20"/><path d="M9.5 20v-7a2.5 2.5 0 0 1 5 0v7"/></svg>{{end}}

{{define "i-devices"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="2.5" y="4" width="19" height="12.5" rx="2.6"/><path d="M8 20.5h8M12 16.5v4"/></svg>{{end}}
{{define "i-globe"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M3 12h18"/><ellipse cx="12" cy="12" rx="4" ry="9"/></svg>{{end}}
{{define "i-box"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 8 12 3 3 8v8l9 5 9-5V8Z"/><path d="m3 8 9 5 9-5"/><path d="M12 13v8"/></svg>{{end}}
{{define "i-flow"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="6" cy="6" r="2.6"/><circle cx="6" cy="18" r="2.6"/><circle cx="18" cy="9" r="2.6"/><path d="M6 8.6v6.8M18 11.6c0 3-2.6 4.4-6 4.4"/></svg>{{end}}
{{define "i-users"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M16 21v-1.8a4 4 0 0 0-4-4H6.5a4 4 0 0 0-4 4V21"/><circle cx="9.2" cy="7" r="4"/><path d="M21.5 21v-1.8a4 4 0 0 0-3-3.8M16.2 3.3a4 4 0 0 1 0 7.5"/></svg>{{end}}
{{define "i-key"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="7.5" cy="15.5" r="3.8"/><path d="m10.4 12.9 8.6-8.6 2.5 2.5-3 3-2-2"/></svg>{{end}}
{{define "i-logout"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9 21H5.5A1.5 1.5 0 0 1 4 19.5v-15A1.5 1.5 0 0 1 5.5 3H9"/><path d="m16 16.5 4.5-4.5L16 7.5"/><path d="M20.5 12H9.5"/></svg>{{end}}
{{define "i-refresh"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20.5 12a8.5 8.5 0 1 1-2.5-6"/><path d="M20.5 3.5V9H15"/></svg>{{end}}
{{define "i-plus"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 5v14M5 12h14"/></svg>{{end}}
{{define "i-download"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20.5 15.5v3.5a1.8 1.8 0 0 1-1.8 1.8H5.3a1.8 1.8 0 0 1-1.8-1.8v-3.5"/><path d="m7.5 10.5 4.5 4.5 4.5-4.5"/><path d="M12 15V3"/></svg>{{end}}
{{define "i-external"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M15 3h6v6"/><path d="M10.5 13.5 21 3"/><path d="M21 14v5a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5"/></svg>{{end}}
{{define "i-trash"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3 6h18"/><path d="M8 6V4.2A1.2 1.2 0 0 1 9.2 3h5.6A1.2 1.2 0 0 1 16 4.2V6"/><path d="m18.5 6-.9 13.1A2 2 0 0 1 15.6 21H8.4a2 2 0 0 1-2-1.9L5.5 6"/><path d="M10 10.5v6M14 10.5v6"/></svg>{{end}}
{{define "i-pencil"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 20.5h9"/><path d="M16.7 3.3a2.4 2.4 0 0 1 3.4 3.4L7.5 19.3 3 20.5l1.2-4.5Z"/></svg>{{end}}
{{define "i-check"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m20 6.5-10.5 11L4 12"/></svg>{{end}}
{{define "i-x"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m18 6-12 12M6 6l12 12"/></svg>{{end}}
{{define "i-chevron"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m6 9 6 6 6-6"/></svg>{{end}}
{{define "i-shield"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 21.5s7.8-3.7 7.8-9.6V5.4L12 2.5 4.2 5.4v6.5c0 5.9 7.8 9.6 7.8 9.6Z"/><path d="m8.8 11.8 2.2 2.2 4.2-4.2"/></svg>{{end}}
{{define "i-clock"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M12 7v5.2l3.2 1.9"/></svg>{{end}}
{{define "i-alert"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M12 7.5v5.5M12 16.5h.01"/></svg>{{end}}
{{define "i-arrow-right"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 12h16"/><path d="m14 6 6 6-6 6"/></svg>{{end}}
{{define "i-lock"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="4" y="10.5" width="16" height="10" rx="2.4"/><path d="M8 10.5V7.5a4 4 0 0 1 8 0v3"/></svg>{{end}}
{{define "i-sparkles"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3v4M12 17v4M3 12h4M17 12h4M5.6 5.6l2.8 2.8M15.6 15.6l2.8 2.8M18.4 5.6l-2.8 2.8M8.4 15.6l-2.8 2.8"/></svg>{{end}}
{{define "i-search"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="11" cy="11" r="7"/><path d="m20 20-3.5-3.5"/></svg>{{end}}
{{define "i-info"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/></svg>{{end}}

{{define "brand"}}<span class="logo"><img src="{{iconURL}}" alt="" width="38" height="38"></span><span class="brand-text"><strong>TunnelMX</strong><small>内网穿透网关</small></span>{{end}}

{{define "login"}}{{template "head"}}<body class="auth-body">
<div class="auth-card">
  <aside class="auth-art">
    <a class="brand" href="/" data-pjax>{{template "brand"}}</a>
    <div class="auth-art-body">
      <h2 class="art-title">把家里的服务，<br>安全地带到任何地方。</h2>
      <div class="art-badges">
        <span class="art-badge">WSS 多路复用</span>
        <span class="art-badge">零公网端口暴露</span>
        <span class="art-badge">独立访客会话</span>
      </div>
    </div>
  </aside>
  <div class="auth-form">
    <a class="brand mobile-brand" href="/" data-pjax>{{template "brand"}}</a>
    <span class="eyebrow">控制台入口</span>
    <h1>登录管理后台</h1>
    <p class="auth-desc">输入管理员密码以管理内网设备、域名映射与访客权限。</p>
    <form method="post" action="/" class="form-list">
      <label class="field"><span class="label">管理员密码</span>
        <input id="password" type="password" data-password-name="password" {{if .LegacyPassword}}data-legacy-password{{else}}data-auth-salt="{{.AuthSalt}}" data-auth-nonce="{{.AuthNonce}}"{{end}} autocomplete="current-password" {{if .LoginError}}aria-describedby="login-error" autofocus{{end}} required>
      </label>
      {{if .LoginError}}<div class="alert" id="login-error" role="alert">{{template "i-alert"}}<span>{{.LoginError}}</span></div>{{end}}
      <button class="btn primary block">登录控制台</button>
    </form>
  </div>
</div>
<script src="{{packageSelectorURL}}" defer></script>
<script src="{{passwordScriptURL}}" defer></script>
</body></html>{{end}}

{{define "visit"}}{{template "head" .}}<body class="auth-body">
<div class="auth-card">
  <aside class="auth-art">
    <a class="brand" href="/" data-pjax>{{template "brand"}}</a>
    <div class="auth-art-body">
      <h2 class="art-title">仅需一次认证，<br>即可访问内网服务。</h2>
      <div class="art-badges">
        <span class="art-badge">HTTPS 加密传输</span>
        <span class="art-badge">按域名隔离会话</span>
      </div>
    </div>
  </aside>
  <div class="auth-form">
    <a class="brand mobile-brand" href="/" data-pjax>{{template "brand"}}</a>
    <span class="eyebrow">访客入口</span>
    <h1 class="guest-host">{{.Hostname}}</h1>
    {{if .GuestPassword}}
    <form method="post" class="form-list">
      <label class="field"><span class="label">访问密码</span>
        <input id="password" type="password" data-password-name="password" {{if .LegacyPassword}}data-legacy-password{{else}}data-auth-salt="{{.AuthSalt}}" data-auth-nonce="{{.AuthNonce}}"{{end}} autocomplete="current-password" {{if .LoginError}}aria-describedby="login-error" autofocus{{end}} required>
      </label>
      {{if .LoginError}}<div class="alert" id="login-error" role="alert">{{template "i-alert"}}<span>{{.LoginError}}</span></div>{{end}}
      <button class="btn primary block">验证并访问</button>
    </form>{{end}}
    {{if and .GuestPassword .GuestMethods}}<div class="divider">或使用第三方账号</div>{{end}}
    {{if .GuestMethods}}
    <div class="social-grid">{{range .GuestMethods}}<a class="social-btn" href="/.lanrelay/oauth/{{.ID}}/start?host={{$.Hostname}}&amp;next={{$.GuestNext}}">
      <span class="avatar p-{{.ID}}">{{initial .Name}}</span><span>{{.Name}}登录</span>
      <span class="go">{{template "i-arrow-right"}}</span></a>{{end}}</div>{{end}}
  </div>
</div>
<script src="{{packageSelectorURL}}" defer></script>
<script src="{{passwordScriptURL}}" defer></script>
</body></html>{{end}}

{{define "guest-status"}}{{template "head"}}<body class="auth-body">
<div class="simple-card">
  <span class="big-icon">{{template "i-alert"}}</span>
  <h1>{{.SetupError}}</h1>
  <p>{{.Hostname}}</p>
  <p class="code-pill">{{.GuestReference}}</p>
  <a class="btn primary" href="{{.GuestRetry}}">返回访客登录</a>
</div>
</body></html>{{end}}

{{define "request-error"}}{{template "head"}}<body class="auth-body">
<div class="simple-card">
  <span class="big-icon">{{template "i-alert"}}</span>
  <h1>请求未完成</h1>
  <p>{{.LoginError}}</p>
  <a class="btn primary" href="{{.GuestRetry}}">返回首页</a>
</div>
</body></html>{{end}}

{{define "setup"}}{{template "head"}}<body class="auth-body">
<div class="auth-card setup-card">
  <aside class="auth-art">
    <a class="brand" href="/" data-pjax>{{template "brand"}}</a>
    <div class="auth-art-body">
      <h2 class="art-title">三步完成部署。</h2>
    </div>
  </aside>
  <div class="auth-form">
    <a class="brand mobile-brand" href="/" data-pjax>{{template "brand"}}</a>
    <span class="eyebrow">首次部署</span>
    <h1>初始化 Server</h1>
    <p class="auth-desc">配置管理后台域名、泛域名后缀与初始访问密码。</p>
    {{if .SetupError}}<div class="alert top" role="alert">{{template "i-alert"}}<span>{{.SetupError}}</span></div>{{end}}
    <form method="post" action="/" autocomplete="off" class="form-list">
      <div class="form-cols">
        <label class="field"><span class="label">管理后台域名</span>
          <input id="setup-admin" name="admin" value="{{.SetupAdmin}}" placeholder="panel.example.com" maxlength="253" autocapitalize="none" required>
        </label>
        <label class="field"><span class="label">泛域名后缀</span>
          <input id="setup-domain" name="domain" value="{{.SetupDomain}}" placeholder="tunnel.example.com" maxlength="253" autocapitalize="none" required>
        </label>
      </div>
      <div class="form-cols">
        <label class="field"><span class="label">管理员密码</span>
          <input id="setup-password" data-password-name="admin_password" data-new-password type="password" minlength="10" maxlength="32" autocomplete="new-password" required>
        </label>
        <label class="field"><span class="label">访客密码</span>
          <input id="setup-viewer" data-password-name="viewer_password" data-new-password type="password" minlength="10" maxlength="32" autocomplete="new-password" required>
        </label>
      </div>
      <button class="btn primary block">完成初始化</button>
    </form>
  </div>
</div>
<script src="{{packageSelectorURL}}" defer></script>
<script src="{{passwordScriptURL}}" defer></script>
</body></html>{{end}}

{{define "setup-complete"}}{{template "head"}}<body class="auth-body">
<div class="simple-card">
  <span class="big-icon green">{{template "i-shield"}}</span>
  <h1>初始化完成</h1>
  <p>控制台已启用，现在可以前往管理后台接入设备并创建域名映射。</p>
  <a class="btn primary" href="{{.SetupLoginURL}}" data-pjax>{{template "i-arrow-right"}}打开管理后台</a>
</div>
</body></html>{{end}}

{{define "panel"}}{{template "head"}}<body class="app-body"{{if .ErrorSection}} data-pane="{{.ErrorSection}}"{{end}}><script src="{{paneScriptURL}}"></script>
<div class="shell">
  <aside class="sidebar">
    <a class="brand" href="/" data-pjax>{{template "brand"}}</a>
    <nav class="nav" aria-label="管理导航">
      <span class="nav-label">核心网络</span>
      <a href="#devices">{{template "i-devices"}}<span>内网设备</span>{{if .Pending}}<span class="nav-pill amber">{{.Pending}}</span>{{end}}</a>
      <a href="#routes">{{template "i-globe"}}<span>域名映射</span>{{if len .Routes}}<span class="nav-pill">{{len .Routes}}</span>{{end}}</a>
      <div class="nav-group">
        <span class="nav-label">客户端分发</span>
        <a href="#packages">{{template "i-box"}}<span>安装包</span></a>
        <a href="#pipeline">{{template "i-flow"}}<span>流水线设置</span>{{if .BuildReady}}<span class="nav-dot" title="已配置"></span>{{end}}</a>
        <a href="#hot-update">{{template "i-sparkles"}}<span>热更新</span>{{if .UpdateEnabled}}<span class="nav-dot" title="已启用"></span>{{end}}</a>
      </div>
      <div class="nav-group">
        <span class="nav-label">访问与安全</span>
        <a href="#guest-auth">{{template "i-users"}}<span>访客认证</span>{{if .PendingGuests}}<span class="nav-pill amber">{{.PendingGuests}}</span>{{end}}</a>
        <a href="#password">{{template "i-key"}}<span>修改密码</span></a>
      </div>
    </nav>
    <div class="side-foot"><span class="side-foot-k">泛域名后缀</span><code>*.{{.Domain}}</code></div>
  </aside>
  <div class="main">
    <div class="topbar">
      <span class="live">网关运行中 · {{.CurrentVersion}}</span>
      <div class="topbar-actions">
        <a class="btn secondary sm" href="#routes">{{template "i-plus"}}添加映射</a>
        <a class="btn primary sm" href="#packages">{{template "i-download"}}生成安装包</a>
        <form method="post" action="/"><input type="hidden" name="csrf" value="{{.CSRF}}"><button class="btn ghost sm" name="action" value="logout">{{template "i-logout"}}退出登录</button></form>
      </div>
    </div>
    <main class="content">
      <div class="stats overview-strip">
        <div class="stat"><span class="stat-icon green">{{template "i-devices"}}</span><div class="stat-body"><span>在线设备</span><strong>{{.Online}}</strong><small>已批准 {{.Approved}} 台</small></div></div>
        <div class="stat"><span class="stat-icon amber">{{template "i-clock"}}</span><div class="stat-body"><span>待审核</span><strong>{{.Pending}}</strong><small>待审访客 {{.PendingGuests}} 个</small></div></div>
        <div class="stat"><span class="stat-icon">{{template "i-globe"}}</span><div class="stat-body"><span>域名映射</span><strong>{{len .Routes}}</strong><small>*.{{.Domain}}</small></div></div>
        <div class="stat"><span class="stat-icon slate">{{template "i-shield"}}</span><div class="stat-body"><span>访客认证方式</span><strong>{{.EnabledMethods}}</strong><small>{{if .GuestPassword}}密码登录已启用{{else}}仅第三方登录{{end}}</small></div></div>
      </div>

      {{if .PanelError}}<div class="alert mb" role="alert" tabindex="-1" data-panel-error="{{.ErrorSection}}">{{template "i-alert"}}<span>{{.PanelError}}</span></div>{{end}}
      <section class="pane" id="devices">
        <div class="card pane-card">
          <div class="card-head">
            <div class="card-title"><span class="tile">{{template "i-devices"}}</span><div class="card-title-text"><h2>内网设备</h2><p class="card-title-sub">共 {{.Approved}} 台已批准 · {{.Online}} 台在线 · {{.Pending}} 台待审核</p></div></div>
            <div class="head-tools">
              {{if eq .UpdateNotice "pushed"}}<span class="status online" role="status">已推送热更新</span>{{end}}
              {{if and .UpdateEnabled (gt .Online 0)}}<form method="post" action="/"><input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="section" value="devices"><button class="btn primary sm" name="action" value="update-push-all">{{template "i-sparkles"}}全部热更新</button></form>{{end}}
              <button type="button" class="btn secondary sm" data-open-dialog="guide-dialog">{{template "i-info"}}接入指南</button>
              <a class="btn secondary sm" href="/#devices" data-pjax>{{template "i-refresh"}}刷新状态</a>
            </div>
          </div>
          {{if or (gt .Pending 0) (gt .Approved 0)}}
          <div class="toolbar">
            <label class="search-box">{{template "i-search"}}<input id="device-search" type="search" placeholder="搜索设备名称、ID、版本或平台..."></label>
            <div class="filter-pills" role="group" aria-label="按设备状态筛选">
              <button type="button" class="filter-pill is-active" data-device-filter="all">全部</button>
              <button type="button" class="filter-pill" data-device-filter="online">在线 ({{.Online}})</button>
              <button type="button" class="filter-pill" data-device-filter="offline">离线</button>
              {{if .Pending}}<button type="button" class="filter-pill" data-device-filter="pending">待审核 ({{.Pending}})</button>{{end}}
            </div>
          </div>
          <div class="dev-table">
            <div class="dev-head"><span>设备</span><span>版本与平台</span><span>状态</span><span>操作</span></div>
            {{range .Devices}}{{if ne .Review "rejected"}}<div class="dev-row {{if eq .Review "pending"}}is-pending{{end}}" data-device-row data-device-state="{{if eq .Review "pending"}}pending{{else if .Online}}online{{else}}offline{{end}}" data-device-search="{{.Name}} {{.ID}} {{.Version}} {{.Platform}}">
              <div class="row-main">
                <span class="avatar {{if .Online}}green{{else if eq .Review "pending"}}amber{{end}}">{{initial .Name}}</span>
                <div class="row-text"><b>{{.Name}}</b><div class="row-meta"><code>{{.ID}}</code>{{if .UpdateStatus}}<span class="tag">{{.UpdateStatus}}</span>{{end}}</div></div>
              </div>
              <div class="dev-ver">
                {{if .Version}}<span class="tag">{{.Version}}</span>{{end}}
                {{if .Platform}}<span class="tag">{{.Platform}}</span>{{end}}
                {{if and (not .Version) (not .Platform)}}<small class="mono">—</small>{{end}}
              </div>
              <div>
                {{if eq .Review "pending"}}<span class="status pending">待审核</span>{{else if .Online}}<span class="status online">在线</span>{{else}}<span class="status">离线</span>{{end}}
              </div>
              <div class="dev-actions">
                <form method="post" action="/"><input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="device" value="{{.ID}}">
                {{if eq .Review "pending"}}<button class="btn primary sm" name="action" value="device-approve">{{template "i-check"}}批准</button><button class="btn danger sm" name="action" value="device-reject">{{template "i-x"}}拒绝</button>
                {{else}}{{if .Online}}{{if $.UpdateEnabled}}<button class="btn {{if and $.UpdateLatestVersion (ne $.UpdateLatestVersion .Version)}}primary{{else}}secondary{{end}} sm" name="action" value="update-push-device">{{template "i-sparkles"}}{{if and $.UpdateLatestVersion (ne $.UpdateLatestVersion .Version)}}更新到 {{$.UpdateLatestVersion}}{{else}}更新{{end}}</button>{{else}}<a class="btn secondary sm" href="#hot-update" title="请先在「全平台热更新」配置清单并启用">{{template "i-sparkles"}}更新</a>{{end}}{{else}}<button type="button" class="btn secondary sm" disabled title="设备离线，上线后可推送更新">{{template "i-sparkles"}}更新</button>{{end}}<button class="btn danger sm" name="action" value="device-delete">{{template "i-trash"}}吊销</button>{{end}}</form>
                <button type="button" class="icon-btn" data-rename-id="{{.ID}}" data-rename-name="{{.Name}}" aria-label="重命名 {{.Name}}" title="重命名">{{template "i-pencil"}}</button>
              </div>
            </div>{{end}}{{end}}
            <div class="empty" id="device-filter-empty" hidden><span class="empty-icon">{{template "i-search"}}</span><b>没有匹配的设备</b><span>请调整搜索关键词或状态筛选条件。</span></div>
          </div>
          {{else}}
          <div class="list"><div class="empty"><span class="empty-icon">{{template "i-devices"}}</span><b>暂无活跃设备</b><span>在软路由、NAS 或电脑安装客户端后，设备会自动出现在此处。</span></div></div>
          {{end}}
          {{if .Rejected}}
          <details class="archive-drawer">
            <summary><span>已拒绝或已吊销设备 ({{.Rejected}})</span>{{template "i-chevron"}}</summary>
            <div class="list">
            {{range .Devices}}{{if eq .Review "rejected"}}<div class="row">
              <div class="row-main">
                <span class="avatar">{{initial .Name}}</span>
                <div class="row-text"><b>{{.Name}}</b><code>{{.ID}}</code></div>
              </div>
              <div class="row-side">
                <span class="status danger">已拒绝或吊销</span>
                <form method="post" action="/" class="row-actions"><input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="device" value="{{.ID}}">
                  <button class="btn ghost sm" name="action" value="device-purge">{{template "i-trash"}}彻底移除</button>
                </form>
              </div>
            </div>{{end}}{{end}}
            </div>
          </details>
          {{end}}
        </div>
      </section>

      <section class="pane" id="routes">
        <div class="pane-grid builder">
          <div class="card pane-card">
            <div class="card-head">
              <div class="card-title"><span class="tile green">{{template "i-plus"}}</span><div class="card-title-text"><h2>添加域名映射</h2><p class="card-title-sub">绑定固定 HTTPS 子域名到内网服务</p></div></div>
            </div>
            <div class="card-body">
            {{if .Approved}}
              <form method="post" action="/" class="form stack">
                <input type="hidden" name="csrf" value="{{.CSRF}}">
                <label class="field"><span class="label">子域名</span><span class="compound"><input name="host" placeholder="nas" maxlength="63" required><span class="suffix">.{{.Domain}}</span></span></label>
                <label class="field"><span class="label">目标设备</span><span class="select"><select name="device" required>{{range .Devices}}{{if eq .Review ""}}<option value="{{.ID}}">{{.Name}}{{if .Online}}（在线）{{else}}（离线）{{end}}</option>{{end}}{{end}}</select>{{template "i-chevron"}}</span></label>
                <label class="field"><span class="label">内网服务地址</span><input type="url" name="target" placeholder="http://192.168.1.10:5000" required></label>
                <button class="btn primary block" name="action" value="route-save">{{template "i-plus"}}保存映射</button>
              </form>
            {{else}}
              <div class="callout info"><span class="callout-icon">{{template "i-devices"}}</span><div class="callout-body"><strong>尚无已批准的内网设备</strong><span>请先在 <a href="#devices">内网设备</a> 批准至少一台设备，再创建子域名映射。</span></div></div>
            {{end}}
              <div class="guide-list">
                <div class="guide-item"><span class="guide-num">!</span><div><b>目标地址限制</b>仅允许私有 IP 或回环地址的 <code>http://</code> / <code>https://</code> 源站（<code>https://</code> 支持内网自签名证书）；保存同名子域名会覆盖旧映射并使旧访客会话失效。</div></div>
              </div>
            </div>
          </div>
          <div class="card pane-card">
            <div class="card-head">
              <div class="card-title"><span class="tile green">{{template "i-globe"}}</span><div class="card-title-text"><h2>已配置映射</h2><p class="card-title-sub">共 {{len .Routes}} 条固定 HTTPS 子域名转发规则</p></div></div>
            </div>
            <div class="list">
            {{range .Routes}}<div class="row">
              <div class="row-main">
                <span class="avatar accent">{{template "i-globe"}}</span>
                <div class="row-text"><b><a href="https://{{.Hostname}}" target="_blank" rel="noopener">{{.Hostname}}</a></b>
                  <div class="row-meta"><span class="tag">{{.Device}}</span><span class="arrow-sep">→</span><code class="mono">{{.Target}}</code></div>
                </div>
              </div>
              <div class="row-side"><div class="row-actions">
                <a class="icon-btn" href="https://{{.Hostname}}" target="_blank" rel="noopener" aria-label="打开 {{.Hostname}}" title="在新标签页打开">{{template "i-external"}}</a>
                <form method="post" action="/"><input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="host" value="{{.Hostname}}"><button class="icon-btn danger" name="action" value="route-delete" aria-label="删除映射 {{.Hostname}}" title="删除映射">{{template "i-trash"}}</button></form>
              </div></div>
            </div>{{else}}<div class="empty"><span class="empty-icon">{{template "i-globe"}}</span><b>暂无映射</b><span>在左侧填写子域名和内网地址即可创建转发规则。</span></div>{{end}}
            </div>
          </div>
        </div>
      </section>

      <section class="pane" id="packages">
        <div class="pane-grid builder">
          <div class="card pane-card">
            <div class="card-head">
              <div class="card-title"><span class="tile amber">{{template "i-box"}}</span><div class="card-title-text"><h2>生成安装包</h2><p class="card-title-sub">预置当前 Server 地址</p></div></div>
            </div>
            <div class="card-body">
            {{if .BuildReady}}<form class="form stack" id="package-build-form" method="post" action="/.lanrelay/build">
              <input type="hidden" name="csrf" value="{{.CSRF}}">
              <label class="field"><span class="label">系统 / 固件系列</span><span class="select"><select name="version">
                <option value="24.10">OpenWrt 24.10 (.ipk)</option><option value="25.12">OpenWrt 25.12 (.apk)</option>
                <option value="windows">Windows (.zip)</option><option value="darwin">macOS (.zip)</option><option value="linux">Linux (.zip)</option>
              </select>{{template "i-chevron"}}</span></label>
              <label class="field"><span class="label">架构 / 设备目标</span><span class="select"><select name="target" required>
                {{range packageTargets "openwrt"}}<option value="{{.ID}}" data-package-kind="openwrt">{{.Label}}</option>{{end}}
                {{range packageTargets "desktop"}}<option value="{{.ID}}" data-package-kind="desktop">{{.Label}}</option>{{end}}
              </select>{{template "i-chevron"}}</span></label>
              <button class="btn primary block">{{template "i-plus"}}生成安装包</button>
            </form>
            {{else}}<div class="callout"><span class="callout-icon">{{template "i-alert"}}</span><div class="callout-body"><strong>GitHub Actions 尚未配置</strong><span>请先在 <a href="#pipeline">流水线设置</a> 填写仓库与访问令牌，保存后即可一键生成安装包。</span></div></div>{{end}}
              <div class="guide-list">
                <div class="guide-item"><span class="guide-num">1</span><div><b>OpenWrt</b>24.10 生成 <code>.ipk</code>，25.12 生成 <code>.apk</code>，安装后由 <code>procd</code> 自动守护运行。</div></div>
                <div class="guide-item"><span class="guide-num">2</span><div><b>桌面端与 Linux</b>生成 <code>.zip</code> 压缩包，解压后运行 <code>start.cmd</code> 或 <code>./start.sh</code> 即可登记。</div></div>
              </div>
            </div>
          </div>
          <div class="card pane-card">
            <div class="card-head">
              <div class="card-title"><span class="tile amber">{{template "i-download"}}</span><div class="card-title-text"><h2>构建任务</h2><p class="card-title-sub">产物在 GitHub Actions 保留 7 天</p></div></div>
              <form id="package-refresh-form" method="post" action="/"><input type="hidden" name="csrf" value="{{.CSRF}}"><button class="btn secondary sm" name="action" value="refresh-packages">{{template "i-refresh"}}刷新状态</button></form>
            </div>
            <div class="list" id="package-jobs">
              {{template "package-jobs" .}}
            </div>
          </div>
        </div>
      </section>

      <section class="pane" id="pipeline">
        <div class="pane-grid">
          <div class="card pane-card">
            <div class="card-head">
              <div class="card-title"><span class="tile slate">{{template "i-flow"}}</span><div class="card-title-text"><h2>流水线设置</h2><p class="card-title-sub">使用自有 GitHub 仓库的 Actions 工作流构建客户端</p></div></div>
              {{if .BuildReady}}<span class="status online">已保存配置</span>{{else}}<span class="status">未配置</span>{{end}}
            </div>
            <div class="card-body">
              <form method="post" action="/" class="form stack" autocomplete="off"><input type="hidden" name="csrf" value="{{.CSRF}}">
                <div class="form-cols">
                  <label class="field"><span class="label">GitHub 仓库</span><input name="repo" value="{{.BuildRepo}}" placeholder="owner/repository" maxlength="200" required></label>
                  <label class="field"><span class="label">构建分支或标签</span><input name="ref" value="{{.BuildRef}}" maxlength="255" required></label>
                  <label class="field"><span class="label">GitHub 访问令牌</span><input type="password" name="token" maxlength="512" autocomplete="new-password" {{if .BuildReady}}placeholder="留空保留现有令牌"{{else}}placeholder="需要仓库 Actions 写权限" required{{end}}></label>
                  <label class="field"><span class="label">GitHub 加速链接（可选）</span><input name="accelerator" value="{{.BuildAccelerator}}" placeholder="https://proxy.example/{url}" maxlength="2048"></label>
                </div>
                <div class="form-actions"><button class="btn primary" name="action" value="pipeline-save">保存流水线设置</button></div>
              </form>
            </div>
          </div>
          <aside class="card pane-card">
            <div class="card-head">
              <div class="card-title"><span class="tile slate">{{template "i-box"}}</span><div class="card-title-text"><h2>配置说明</h2><p class="card-title-sub">GitHub Actions 接入要求</p></div></div>
            </div>
            <div class="card-body">
              <div class="guide-list" style="margin-top:0">
                <div class="guide-item"><span class="guide-num">1</span><div><b>工作流文件</b>仓库默认分支需包含 <code>.github/workflows/package-openwrt.yml</code>，且已启用 GitHub Actions。</div></div>
                <div class="guide-item"><span class="guide-num">2</span><div><b>令牌权限</b>建议使用仅授权目标仓库的细粒度 PAT，只需勾选 <code>Actions: Read &amp; Write</code>。更换仓库时需重填令牌。</div></div>
                <div class="guide-item"><span class="guide-num">3</span><div><b>下载加速</b>加速模板需包含 <code>{url}</code> 占位符（例如 <code>https://proxy.example/{url}</code>），将同时作用于「下载」与「复制链接」。</div></div>
              </div>
            </div>
          </aside>
        </div>
      </section>

      <section class="pane" id="hot-update">
        <div class="pane-grid">
          <div class="card pane-card">
            <div class="card-head">
              <div class="card-title"><span class="tile">{{template "i-sparkles"}}</span><div class="card-title-text"><h2>全平台热更新</h2><p class="card-title-sub">Ed25519 签名校验 + 平台原子替换，支持隧道实时推送与自动检查</p></div></div>
              <div class="head-tools">
                {{if eq .UpdateNotice "saved"}}<span class="status online" role="status">配置已保存</span>{{else if eq .UpdateNotice "checked"}}<span class="status info" role="status">清单已校验</span>{{else if eq .UpdateNotice "pushed"}}<span class="status online" role="status">已推送热更新</span>{{else if eq .UpdateNotice "server"}}<span class="status info" role="status">Server 正在重启</span>{{end}}
                {{if .UpdateEnabled}}<span class="status online">已启用</span>{{else}}<span class="status">未启用</span>{{end}}
              </div>
            </div>
            <div class="card-body">
              {{if .UpdateLastError}}<div class="alert mb" role="alert">{{template "i-alert"}}<span>清单校验失败：{{.UpdateLastError}}</span></div>{{end}}
              <form method="post" action="/" class="form stack" autocomplete="off"><input type="hidden" name="csrf" value="{{.CSRF}}">
                <div class="check-group">
                  <label class="check"><input type="checkbox" name="enabled" {{if .UpdateEnabled}}checked{{end}}>启用全平台热更新</label>
                  <label class="check"><input type="checkbox" name="auto_check" {{if .UpdateAutoCheck}}checked{{end}}>Agent 定时自动检查更新</label>
                  <label class="check"><input type="checkbox" name="allow_server_update" {{if .UpdateAllowServer}}checked{{end}}>允许后台热更新当前 Server</label>
                </div>
                <div class="form-cols">
                  <label class="field"><span class="label">更新清单地址（Signed Manifest URL）</span><input type="url" name="manifest_url" value="{{.UpdateManifestURL}}" placeholder="https://example.com/signed-manifest.json" maxlength="2048"></label>
                  <label class="field"><span class="label">Ed25519 验证公钥（Base64）</span><input name="public_key" value="{{.UpdatePublicKey}}" placeholder="32 字节 Base64 公钥（若二进制已内置则优先使用内置公钥）" maxlength="128"></label>
                  <label class="field"><span class="label">发布通道</span><span class="select"><select name="channel">
                    <option value="stable" {{if eq .UpdateChannel "stable"}}selected{{end}}>stable（稳定版）</option>
                    <option value="beta" {{if eq .UpdateChannel "beta"}}selected{{end}}>beta（测试版）</option>
                    <option value="canary" {{if eq .UpdateChannel "canary"}}selected{{end}}>canary（每日构建）</option>
                  </select>{{template "i-chevron"}}</span></label>
                  <label class="field"><span class="label">自动检查间隔（分钟）</span><input type="number" name="check_interval_mins" value="{{.UpdateInterval}}" min="5" max="10080" required></label>
                  <label class="field"><span class="label">下载加速链接模板（可选）</span><input name="download_proxy" value="{{.UpdateProxy}}" placeholder="https://proxy.example/{url}" maxlength="2048"></label>
                </div>
                <div class="form-actions"><button class="btn primary" name="action" value="update-save">保存热更新设置</button></div>
              </form>
            </div>
          </div>
          <aside class="card pane-card">
            <div class="card-head">
              <div class="card-title"><span class="tile slate">{{template "i-shield"}}</span><div class="card-title-text"><h2>版本与下发</h2><p class="card-title-sub">签名清单校验与实时推送</p></div></div>
              {{if .UpdateManifestURL}}<form method="post" action="/"><input type="hidden" name="csrf" value="{{.CSRF}}"><button class="btn secondary sm" name="action" value="update-check">{{template "i-refresh"}}检查清单</button></form>{{end}}
            </div>
            <div class="card-body">
              <div class="kv-list">
                <div class="kv-item"><span>当前 Server</span><code>{{.CurrentVersion}} · {{.CurrentPlatform}}</code></div>
                <div class="kv-item"><span>最新已验清单</span><strong>{{if .UpdateLatestVersion}}{{.UpdateLatestVersion}}{{else}}尚未检查{{end}}</strong></div>
                {{if .UpdateCheckedAt}}<div class="kv-item"><span>校验时间</span><code>{{.UpdateCheckedAt}}</code></div>{{end}}
              </div>
              {{if .UpdatePlatforms}}<div class="row-meta" style="margin-top:12px">{{range .UpdatePlatforms}}<span class="tag">{{.}}</span>{{end}}</div>{{end}}
              {{if .UpdateLatestNotes}}<p class="note">{{.UpdateLatestNotes}}</p>{{end}}
              <div class="pane-side-actions">
                {{if and .UpdateEnabled (gt .Online 0)}}<form method="post" action="/"><input type="hidden" name="csrf" value="{{.CSRF}}"><button class="btn secondary sm" name="action" value="update-push-all">{{template "i-sparkles"}}推送全部在线设备</button></form>{{end}}
                {{if .UpdateServerReady}}<form method="post" action="/"><input type="hidden" name="csrf" value="{{.CSRF}}"><button class="btn primary sm" name="action" value="update-server">{{template "i-download"}}热更新 Server ({{.UpdateLatestVersion}})</button></form>{{end}}
              </div>
              <p class="note">生成密钥与签名清单：<code>lanrelay keygen</code> 生成密钥对，使用 <code>LANRELAY_UPDATE_SIGNING_KEY=... lanrelay sign-manifest -manifest manifest.json -out signed-manifest.json</code> 签名后托管到 HTTPS 地址。</p>
            </div>
          </aside>
        </div>
      </section>

      <section class="pane" id="guest-auth">
        <div class="pane-grid even">
          <div class="card pane-card">
            <div class="card-head">
              <div class="card-title"><span class="tile">{{template "i-users"}}</span><div class="card-title-text"><h2>登录方式</h2><p class="card-title-sub">访客密码与第三方 OAuth 平台</p></div></div>
            </div>
            <div class="card-body">
              <form method="post" action="/" class="form split">
                <input type="hidden" name="csrf" value="{{.CSRF}}">
                <label class="check"><input type="checkbox" name="enabled" {{if .GuestPassword}}checked{{end}}>允许访客使用共享密码登录</label>
                <button class="btn secondary sm" name="action" value="guest-password">保存密码登录设置</button>
              </form>
            </div>
            <div class="provider-grid">
            {{range .GuestMethods}}<div class="provider-card"><details class="provider">
              <summary>
                <span class="avatar p-{{.ID}}">{{initial .Name}}</span>
                <div class="row-text"><b>{{.Name}}</b><small>{{if .ClientID}}已填写应用 ID{{else}}未填写凭据{{end}}</small></div>
                <span class="status {{if .Enabled}}online{{end}}">{{if .Enabled}}已启用{{else}}未启用{{end}}</span>
                <span class="provider-chevron">{{template "i-chevron"}}</span>
              </summary>
              <form method="post" action="/" class="provider-form" autocomplete="off">
                <input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="provider" value="{{.ID}}">
                <label class="field grow"><span class="label">应用 ID</span><input name="client_id" value="{{.ClientID}}" maxlength="512"></label>
                <label class="field grow"><span class="label">应用密钥</span><input type="password" name="secret" autocomplete="new-password" maxlength="2048" {{if .HasSecret}}placeholder="留空保留现有密钥"{{end}}></label>
                <label class="check"><input type="checkbox" name="enabled" {{if .Enabled}}checked{{end}}>启用</label>
                <button class="btn primary" name="action" value="guest-provider">保存设置</button>
                <div class="callback-row"><span>授权回调地址</span><code>{{.Callback}}</code><button type="button" class="btn secondary sm" data-copy-text="{{.Callback}}">复制</button></div>
              </form>
            </details></div>{{end}}
            </div>
          </div>
          <div class="card pane-card">
            <div class="card-head">
              <div class="card-title"><span class="tile slate">{{template "i-check"}}</span><div class="card-title-text"><h2>访客账号审批</h2><p class="card-title-sub">{{len .Guests}} 个第三方账号 · 待审核 {{.PendingGuests}} 个</p></div></div>
            </div>
            <div class="list">
            {{range .Guests}}<div class="row {{if eq .Status "pending"}}is-pending{{end}}">
              <div class="row-main">
                <span class="avatar {{if eq .Status "approved"}}green{{else if eq .Status "pending"}}amber{{end}}">{{initial .Name}}</span>
                <div class="row-text"><b>{{.Name}}</b><div class="row-meta"><span class="tag">{{.Provider}}</span><code class="mono">{{printf "%.12s" .ID}}</code></div></div>
              </div>
              <div class="row-side">
                <span class="status {{if eq .Status "pending"}}pending{{else if eq .Status "approved"}}online{{else}}danger{{end}}">{{if eq .Status "approved"}}已批准{{else if eq .Status "denied"}}已拒绝{{else}}待审核{{end}}</span>
                <form method="post" action="/" class="row-actions"><input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="guest" value="{{.ID}}">
                  {{if ne .Status "approved"}}<button class="btn primary sm" name="action" value="guest-approve">{{template "i-check"}}批准</button>{{end}}
                  {{if ne .Status "denied"}}<button class="btn danger sm" name="action" value="guest-deny">{{template "i-x"}}{{if eq .Status "approved"}}撤销{{else}}拒绝{{end}}</button>{{end}}
                  {{if eq .Status "denied"}}<button class="btn ghost sm" name="action" value="guest-delete">{{template "i-trash"}}移除</button>{{end}}
                </form>
              </div>
            </div>{{else}}<div class="empty"><span class="empty-icon">{{template "i-users"}}</span><b>暂无第三方账号</b><span>访客首次使用第三方登录授权后，会在此生成待审核记录。</span></div>{{end}}
            </div>
          </div>
        </div>
      </section>

      <section class="pane" id="password">
        <div class="pane-grid even">
          <div class="card pane-card">
            <div class="card-head">
              <div class="card-title"><span class="tile slate">{{template "i-key"}}</span><div class="card-title-text"><h2>修改管理员密码</h2><p class="card-title-sub">用于登录管理后台，保存后刷新当前管理员会话并使其他会话失效</p></div></div>
              {{if eq .PasswordUpdated "admin"}}<span class="status online" role="status">管理员密码已更新</span>{{end}}
            </div>
            <div class="card-body">
              <form method="post" action="/" class="form stack" data-password-form="admin">
                <input type="hidden" name="csrf" value="{{.CSRF}}">
                <input type="hidden" name="password_type" value="admin">
                <label class="field"><span class="label">当前管理员密码</span><input type="password" data-password-name="current_password" {{if .LegacyPassword}}data-legacy-password{{else}}data-auth-salt="{{.AuthSalt}}" data-auth-nonce="{{.AuthNonce}}"{{end}} autocomplete="current-password" required></label>
                <div class="form-cols">
                  <label class="field"><span class="label">新管理员密码</span><input type="password" data-password-name="new_password" data-new-password minlength="10" maxlength="32" autocomplete="new-password" required></label>
                  <label class="field"><span class="label">确认新管理员密码</span><input type="password" data-password-name="confirm_password" data-new-password minlength="10" maxlength="32" autocomplete="new-password" required></label>
                </div>
                <div class="form-actions"><button class="btn primary" name="action" value="password-change">{{template "i-lock"}}保存管理员密码</button></div>
              </form>
            </div>
          </div>
          <div class="card pane-card">
            <div class="card-head">
              <div class="card-title"><span class="tile">{{template "i-users"}}</span><div class="card-title-text"><h2>修改访客密码</h2><p class="card-title-sub">用于访客登录映射域名，保存后所有历史访客会话立即失效</p></div></div>
              <div class="head-tools">
                {{if eq .PasswordUpdated "viewer"}}<span class="status online" role="status">访客密码已更新</span>{{end}}
                {{if not .GuestPassword}}<span class="status">密码登录已关闭</span>{{end}}
              </div>
            </div>
            <div class="card-body">
              <form method="post" action="/" class="form stack" data-password-form="viewer">
                <input type="hidden" name="csrf" value="{{.CSRF}}">
                <input type="hidden" name="password_type" value="viewer">
                <label class="field"><span class="label">当前管理员密码</span><input type="password" data-password-name="current_password" {{if .LegacyPassword}}data-legacy-password{{else}}data-auth-salt="{{.AuthSalt}}" data-auth-nonce="{{.ViewerAuthNonce}}"{{end}} autocomplete="current-password" required></label>
                <div class="form-cols">
                  <label class="field"><span class="label">新访客密码</span><input type="password" data-password-name="new_password" data-new-password minlength="10" maxlength="32" autocomplete="new-password" required></label>
                  <label class="field"><span class="label">确认新访客密码</span><input type="password" data-password-name="confirm_password" data-new-password minlength="10" maxlength="32" autocomplete="new-password" required></label>
                </div>
                <div class="form-actions"><button class="btn primary" name="action" value="password-change">{{template "i-lock"}}保存访客密码</button></div>
              </form>
            </div>
          </div>
        </div>
        <aside class="card">
          <div class="card-head">
            <div class="card-title"><span class="tile slate">{{template "i-shield"}}</span><div class="card-title-text"><h2>认证与会话安全</h2><p class="card-title-sub">密码策略与会话生命周期</p></div></div>
          </div>
          <div class="card-body">
            <div class="kv-list">
              <div class="kv-item"><span>登录校验协议</span><strong>PBKDF2 + 一次性 HMAC</strong></div>
              <div class="kv-item"><span>密码存储算法</span><strong>PBKDF2-HMAC-SHA256 (600k)</strong></div>
              <div class="kv-item"><span>登录态有效期</span><strong>3 天（重启持久化）</strong></div>
            </div>
            <div class="guide-list">
              <div class="guide-item"><span class="guide-num">1</span><div><b>不传输明文密码</b>浏览器本地完成摘要与单次挑战签名，中间人或反代无法获取原始密码。</div></div>
              <div class="guide-item"><span class="guide-num">2</span><div><b>自动吊销旧会话</b>修改管理员或访客密码后，所有历史浏览器会话与待兑换授权码会立即失效。</div></div>
            </div>
          </div>
        </aside>
      </section>
    </main>
  </div>
</div>
<dialog id="rename-dialog" class="modal" aria-labelledby="rename-dialog-title">
  <form method="post" action="/">
    <input type="hidden" name="csrf" value="{{.CSRF}}">
    <input type="hidden" name="device" id="rename-device-id">
    <div class="modal-head">
      <h3 id="rename-dialog-title">重命名设备</h3>
      <button type="button" class="icon-btn" data-close-dialog aria-label="关闭">{{template "i-x"}}</button>
    </div>
    <div class="modal-body">
      <label class="field"><span class="label">设备名称</span>
        <input id="rename-device-name" name="name" maxlength="100" required>
      </label>
    </div>
    <div class="modal-foot">
      <button type="button" class="btn secondary sm" data-close-dialog>取消</button>
      <button class="btn primary sm" name="action" value="device-rename">保存名称</button>
    </div>
  </form>
</dialog>
<dialog id="guide-dialog" class="modal wide" aria-labelledby="guide-dialog-title">
  <div class="modal-head">
    <h3 id="guide-dialog-title">设备接入与网关概览</h3>
    <button type="button" class="icon-btn" data-close-dialog aria-label="关闭">{{template "i-x"}}</button>
  </div>
  <div class="modal-body">
    <div class="kv-list">
      <div class="kv-item"><span>当前 Server 版本</span><code>{{.CurrentVersion}}</code></div>
      <div class="kv-item"><span>运行平台</span><code>{{.CurrentPlatform}}</code></div>
      <div class="kv-item"><span>泛域名后缀</span><code>*.{{.Domain}}</code></div>
      <div class="kv-item"><span>热更新状态</span><strong>{{if .UpdateEnabled}}已启用（{{.UpdateChannel}}）{{else}}未启用{{end}}</strong></div>
    </div>
    <div class="guide-list" style="margin-top:0">
      <div class="guide-item"><span class="guide-num">1</span><div><b>生成预置客户端</b>前往「安装包」选择 OpenWrt 或桌面架构，生成带 Server 地址的包。</div></div>
      <div class="guide-item"><span class="guide-num">2</span><div><b>启动并批准设备</b>客户端运行后自动登记，在此处点击「批准」即可建立 WSS 隧道。</div></div>
      <div class="guide-item"><span class="guide-num">3</span><div><b>绑定子域名映射</b>批准后可在「域名映射」将固定子域名指向内网 HTTP(S) 服务。</div></div>
    </div>
  </div>
  <div class="modal-foot">
    <a class="btn secondary sm" href="#hot-update" data-close-dialog>{{template "i-sparkles"}}热更新设置</a>
    <a class="btn primary sm" href="#packages" data-close-dialog>{{template "i-download"}}生成安装包</a>
  </div>
</dialog>
<script src="{{packageSelectorURL}}" defer></script>
<script src="{{passwordScriptURL}}" defer></script>
</body></html>{{end}}

{{define "package-jobs"}}
        {{range .Builds}}<div class="row" data-build-id="{{.ID}}" {{if .Poll}}data-build-pending{{end}}>
          <div class="row-main">
            <span class="avatar accent">{{initial (buildLabel .Version .Target)}}</span>
            <div class="row-text"><b>{{buildLabel .Version .Target}}</b><small>{{.Created.Format "2006-01-02 15:04 UTC"}}</small></div>
          </div>
          <div class="row-side">
            <span class="status {{if eq .Status "可下载"}}online{{else if or (eq .Status "等待流水线") (eq .Status "正在打包") (eq .Status "已排队")}}pending{{else if or (hasPrefix .Status "构建未成功") (hasPrefix .Status "未找到") (hasPrefix .Status "无法连接") (hasPrefix .Status "产物查询")}}danger{{end}}">{{.Status}}</span>
            <div class="row-actions">
              {{if .RunURL}}<a class="btn secondary sm" href="{{.RunURL}}" target="_blank" rel="noopener">{{template "i-external"}}流水线</a>{{end}}
              {{if .DownloadURL}}
              <button type="button" class="btn secondary sm" data-copy-download aria-live="polite">复制链接</button>
              <a class="btn primary sm" data-download-link href="{{.DownloadURL}}" target="_blank" rel="noopener noreferrer">{{template "i-download"}}下载</a>
              {{end}}
              {{if $.CSRF}}<form method="post" action="/"><input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="build" value="{{.ID}}"><button class="icon-btn danger" name="action" value="build-delete" aria-label="移除构建记录" title="移除记录">{{template "i-trash"}}</button></form>{{end}}
            </div>
          </div>
        </div>{{else}}<div class="empty"><span class="empty-icon">{{template "i-box"}}</span><b>暂无打包任务</b><span>选择固件系列与架构后点击「生成安装包」即可触发构建。</span></div>{{end}}
{{end}}
`
