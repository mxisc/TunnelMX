package main

// designCSS applies the fresh light-first mint & sky palette with an opt-in cool dark theme.
const designCSS = `
:root,
:root[data-theme="light"]{
  color-scheme:light;
  --bg:#f2f7f9;
  --bg-accent-1:rgba(20,184,166,.10);
  --bg-accent-2:rgba(14,165,233,.09);
  --surface:#ffffff;
  --surface-2:#f7fbfc;
  --surface-hover:#edf6f8;
  --ink:#0f242c;
  --ink-2:#334e59;
  --muted:#647d88;
  --border:#dfebf0;
  --border-strong:#c6dce4;
  --accent:#0d9488;
  --accent-hover:#0f766e;
  --accent-soft:#e6f7f5;
  --accent-ink:#0f766e;
  --green:#059669;--green-bg:#ecfdf5;--green-border:#a7f3d0;--green-dot:#10b981;
  --amber:#d97706;--amber-bg:#fffbeb;--amber-border:#fde68a;--amber-dot:#f59e0b;
  --red:#e11d48;--red-bg:#fff1f2;--red-border:#fecdd3;
  --radius:14px;
  --shadow-sm:0 1px 2px rgba(15,36,44,.04);
  --shadow-card:0 1px 3px rgba(15,36,44,.04),0 10px 28px -20px rgba(13,148,136,.16);
  --shadow-pop:0 20px 44px -16px rgba(15,36,44,.18),0 2px 6px rgba(15,36,44,.06);
  --ring:0 0 0 3px rgba(20,184,166,.22);
}
:root[data-theme="dark"]{
  color-scheme:dark;
  --bg:#0b1519;
  --bg-accent-1:rgba(20,184,166,.12);
  --bg-accent-2:rgba(56,189,248,.09);
  --surface:#112027;
  --surface-2:#162830;
  --surface-hover:#1c323c;
  --ink:#ebf5f7;
  --ink-2:#bfd5de;
  --muted:#7ea0ae;
  --border:#1f3641;
  --border-strong:#2d4a58;
  --accent:#14b8a6;
  --accent-hover:#2dd4bf;
  --accent-soft:rgba(20,184,166,.16);
  --accent-ink:#5eead4;
  --green:#34d399;--green-bg:rgba(16,185,129,.14);--green-border:rgba(16,185,129,.3);--green-dot:#10b981;
  --amber:#fbbf24;--amber-bg:rgba(245,158,11,.14);--amber-border:rgba(245,158,11,.3);--amber-dot:#f59e0b;
  --red:#fb7185;--red-bg:rgba(244,63,94,.14);--red-border:rgba(244,63,94,.3);
  --shadow-sm:0 1px 2px rgba(0,0,0,.22);
  --shadow-card:0 1px 3px rgba(0,0,0,.28),0 16px 36px -24px rgba(0,0,0,.55);
  --shadow-pop:0 24px 48px -12px rgba(0,0,0,.65),0 2px 8px rgba(0,0,0,.35);
  --ring:0 0 0 3px rgba(20,184,166,.28);
}

/* Light fresh sidebar */
.sidebar{
  color:var(--muted);
  border-right:1px solid var(--border);
  background:
    radial-gradient(360px 220px at 0% 0%,rgba(20,184,166,.09),transparent 70%),
    linear-gradient(180deg,#ffffff 0%,#f5fafb 100%);
}
.sidebar::-webkit-scrollbar-thumb{background:var(--border-strong)}
.sidebar .brand{color:var(--ink)}
.sidebar .brand-text small{color:var(--muted)}
.logo{box-shadow:0 8px 18px -6px rgba(13,148,136,.35)}
.nav-label{color:var(--muted);letter-spacing:.08em}
.nav a{font-size:13.5px;color:var(--ink-2)}
.nav a svg{opacity:.72;color:var(--muted)}
.nav a:hover,.nav a:focus-visible{background:var(--surface-hover);color:var(--ink)}
.nav a:hover svg{opacity:1;color:var(--accent)}
.nav-pill{background:var(--surface-hover);color:var(--ink-2)}
.nav-pill.amber{background:var(--amber-bg);color:var(--amber)}
.nav-pill.danger{background:var(--red-bg);color:var(--red)}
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
  background:linear-gradient(90deg,rgba(20,184,166,.16),rgba(14,165,233,.06));
  color:var(--accent-ink);
  box-shadow:inset 0 0 0 1px rgba(13,148,136,.24);
  font-weight:600;
}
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
body:not([data-pane]):has(#audit:target) .nav a[href="#audit"] svg{opacity:1;color:var(--accent)}
.side-foot{border-top-color:var(--border);color:var(--muted)}
.side-foot code{color:var(--ink-2)}

/* Cool mint dark sidebar */
:root[data-theme="dark"] .sidebar{
  border-right-color:var(--border);
  background:
    radial-gradient(360px 220px at 0% 0%,rgba(20,184,166,.14),transparent 70%),
    linear-gradient(180deg,#0f1c22 0%,#091317 100%);
}
:root[data-theme="dark"] .topbar{background:rgba(17,32,39,.88)}
.topbar{background:rgba(255,255,255,.88)}

/* Fresh buttons & selection */
::selection{background:rgba(20,184,166,.22)}
.btn.primary{
  background:linear-gradient(180deg,#14b8a6,#0d9488);
  border-color:#0f766e;
  color:#fff;
  box-shadow:0 2px 6px -1px rgba(13,148,136,.32),inset 0 1px 0 rgba(255,255,255,.22);
}
.btn.primary:hover{background:linear-gradient(180deg,#0d9488,#0f766e)}
.callout.info{background:var(--accent-soft);border-color:rgba(13,148,136,.24)}
.callout.info .callout-icon{background:rgba(13,148,136,.15);color:var(--accent)}

/* Fresh auth & login pages */
.auth-body{
  background:
    radial-gradient(880px 560px at 18% 15%,rgba(20,184,166,.22),transparent 62%),
    radial-gradient(820px 520px at 84% 85%,rgba(14,165,233,.18),transparent 62%),
    linear-gradient(145deg,#e9f7f6 0%,#eef7fc 52%,#f4fafc 100%);
}
.auth-body::after{
  background-image:radial-gradient(rgba(13,148,136,.16) 1px,transparent 1px);
  opacity:.55;
}
.auth-art{color:#0f242c}
.auth-art .brand{color:#0f242c}
.auth-art .brand-text small{color:#52707c}
.auth-form,.simple-card{
  background:rgba(255,255,255,.92);
  border:1px solid rgba(198,220,228,.85);
  box-shadow:0 24px 56px -20px rgba(15,36,44,.16),0 2px 8px rgba(15,36,44,.05);
}
:root[data-theme="dark"] .auth-body{
  background:
    radial-gradient(880px 560px at 62% 18%,rgba(20,184,166,.24),transparent 62%),
    radial-gradient(820px 520px at 14% 88%,rgba(56,189,248,.18),transparent 60%),
    linear-gradient(160deg,#0f2027 0%,#091318 100%);
}
:root[data-theme="dark"] .auth-body::after{
  background-image:radial-gradient(rgba(255,255,255,.12) 1px,transparent 1px);
  opacity:.4;
}
:root[data-theme="dark"] .auth-art,
:root[data-theme="dark"] .auth-art .brand{color:#ebf5f7}
:root[data-theme="dark"] .auth-art .brand-text small{color:#7ea0ae}
:root[data-theme="dark"] .auth-form,
:root[data-theme="dark"] .simple-card{
  background:rgba(17,32,39,.82);
  border-color:rgba(255,255,255,.09);
  box-shadow:0 28px 64px -18px rgba(0,0,0,.65),inset 0 1px 0 rgba(255,255,255,.05);
}

/* Theme toggle icon visibility */
.theme-icon-sun{display:none}
.theme-icon-moon{display:block}
:root[data-theme="dark"] .theme-icon-sun{display:block}
:root[data-theme="dark"] .theme-icon-moon{display:none}

/* Full-bleed frameless workspace canvas */
.main{background:var(--surface)}
.content{padding:0;gap:0;background:var(--surface)}
.content > .alert{margin:16px 26px 0}
.pane{gap:0}
.pane-card{flex:1;margin:0;border:0;border-radius:0;box-shadow:none;background:transparent}
.pane-card .list{flex:1}
.pane-card .list > .empty{min-height:260px}
.pane-card .archive-drawer{margin-top:auto;border-radius:0}
.card-head{padding:20px 26px;gap:18px}
.card-title{gap:13px}
.card-title h2{font-size:19px;letter-spacing:-.02em}
.page-desc{margin:4px 0 0;font-size:12.5px;line-height:1.5;font-weight:400;color:var(--muted)}
.card-bar{padding:14px 26px}
.card-section{padding:20px 26px}
.toolbar{padding:13px 26px}
.subhead{padding:12px 26px}
.row{padding:14px 26px}
.row:last-child{border-radius:0}
.provider > summary{padding:15px 26px}
.provider-form{padding:16px 26px}
.save-bar{padding:16px 26px}
.audit-head,.audit-row{padding-left:26px;padding-right:26px}
.tunnel-table th,.tunnel-table td{padding-left:26px;padding-right:26px}
.empty{gap:8px;padding:48px 26px}
.empty b{font-size:14px}
.metrics-bar{gap:12px;padding:18px 26px;background:transparent}
.metrics-bar .metric-cell{border:1px solid var(--border);border-radius:11px;background:var(--surface-2);padding:15px 16px;min-width:0}
.metrics-bar .metric-link:hover{background:var(--surface-hover);border-color:var(--border-strong)}
@media (max-width:1000px){
  .sidebar{border-right:0;border-bottom:1px solid var(--border)}
}
@media (max-width:900px){.metrics-bar{grid-template-columns:repeat(2,minmax(0,1fr))}}
@media (max-width:640px){
  .content{padding:0;gap:0}
  .content > .alert{margin:12px 15px 0}
  .metrics-bar{padding:15px;gap:8px}
  .card-head,.card-bar,.card-section,.toolbar,.subhead,.row,.provider > summary,.provider-form,.save-bar,.audit-head,.audit-row,.tunnel-table th,.tunnel-table td{padding-left:15px;padding-right:15px}
  .card-title h2{font-size:17.5px}
}
`
