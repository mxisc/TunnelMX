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
<link rel="stylesheet" href="{{styleURL}}">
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
{{define "i-upload"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20.5 15.5v3.5a1.8 1.8 0 0 1-1.8 1.8H5.3a1.8 1.8 0 0 1-1.8-1.8v-3.5"/><path d="m16.5 8.5-4.5-4.5-4.5 4.5"/><path d="M12 4v12"/></svg>{{end}}
{{define "i-bell"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M6.5 9.5a5.5 5.5 0 1 1 11 0c0 4.5 2 6 2 6H4.5s2-1.5 2-6Z"/><path d="M10 19.5a2 2 0 0 0 4 0"/></svg>{{end}}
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
{{define "i-log"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9 5H7a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V7a2 2 0 0 0-2-2h-2"/><rect x="9" y="3" width="6" height="4" rx="1.2"/><path d="M9 12h6M9 16h4"/></svg>{{end}}
{{define "i-pause"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="6" y="4.5" width="4" height="15" rx="1"/><rect x="14" y="4.5" width="4" height="15" rx="1"/></svg>{{end}}
{{define "i-play"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polygon points="6.5 4.5 19.5 12 6.5 19.5 6.5 4.5"/></svg>{{end}}
{{define "i-terminal"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3" y="4" width="18" height="16" rx="2.4"/><path d="m7.5 9.5 3 2.5-3 2.5M12.5 14.5h4"/></svg>{{end}}
{{define "i-copy"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15H4.5A1.5 1.5 0 0 1 3 13.5v-9A1.5 1.5 0 0 1 4.5 3h9A1.5 1.5 0 0 1 15 4.5V5"/></svg>{{end}}
{{define "i-more"}}<svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><circle cx="5" cy="12" r="1.75"/><circle cx="12" cy="12" r="1.75"/><circle cx="19" cy="12" r="1.75"/></svg>{{end}}
{{define "i-sun"}}<svg class="theme-icon-sun" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="4.2"/><path d="M12 2.5v2.2M12 19.3v2.2M4.9 4.9l1.6 1.6M17.5 17.5l1.6 1.6M2.5 12h2.2M19.3 12h2.2M4.9 19.1l1.6-1.6M17.5 6.5l1.6-1.6"/></svg>{{end}}
{{define "i-moon"}}<svg class="theme-icon-moon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20.4 14.6A8.5 8.5 0 1 1 9.4 3.6a6.8 6.8 0 0 0 11 11Z"/></svg>{{end}}

{{define "brand"}}<span class="logo"><img src="{{iconURL}}" alt="" width="38" height="38"></span><span class="brand-text"><strong>TunnelMX</strong><small>内网穿透网关</small></span>{{end}}

{{define "login"}}{{template "head"}}<body class="auth-body">
<div class="auth-card">
  <aside class="auth-art">
    <a class="brand" href="/" data-pjax>{{template "brand"}}</a>
    <div class="auth-art-body">
      <h2 class="art-title">把家里的服务，<br>安全地带到任何地方。</h2>
    </div>
  </aside>
  <div class="auth-form">
    <a class="brand mobile-brand" href="/" data-pjax>{{template "brand"}}</a>
    <h1>登录管理后台</h1>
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
    </div>
  </aside>
  <div class="auth-form">
    <a class="brand mobile-brand" href="/" data-pjax>{{template "brand"}}</a>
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

{{define "client-auth"}}{{template "head" .}}<body class="auth-body">
<div class="auth-card">
  <aside class="auth-art">
    <a class="brand" href="/" data-pjax>{{template "brand"}}</a>
    <div class="auth-art-body">
      <h2 class="art-title">一次访客认证，<br>即可连接内网服务。</h2>
    </div>
  </aside>
  <div class="auth-form">
    <a class="brand mobile-brand" href="/" data-pjax>{{template "brand"}}</a>
    <h1 class="guest-host">{{if .Hostname}}{{.Hostname}}{{else}}TunnelMX 客户端{{end}}</h1>
    {{if .GuestPassword}}
    <form method="post" class="form-list" data-password-form="viewer">
      <input type="hidden" name="mode" value="viewer">
      <label class="field"><span class="label">访客密码</span>
        <input id="client-viewer-password" type="password" data-password-name="password" {{if .LegacyPassword}}data-legacy-password{{else}}data-auth-salt="{{.AuthSalt}}" data-auth-nonce="{{.AuthNonce}}"{{end}} autocomplete="current-password" {{if .LoginError}}aria-describedby="login-error" autofocus{{end}} required>
      </label>
      {{if .LoginError}}<div class="alert" id="login-error" role="alert">{{template "i-alert"}}<span>{{.LoginError}}</span></div>{{end}}
      <button class="btn primary block">验证并授权客户端</button>
    </form>{{end}}
    {{if and .GuestPassword .GuestMethods}}<div class="divider">或使用第三方账号</div>{{end}}
    {{if .GuestMethods}}
    <div class="social-grid">{{range .GuestMethods}}<a class="social-btn" href="/.lanrelay/oauth/{{.ID}}/start?host={{$.Hostname}}&amp;client_callback={{$.ClientCallback}}&amp;client_state={{$.ClientState}}">
      <span class="avatar p-{{.ID}}">{{initial .Name}}</span><span>{{.Name}}登录</span>
      <span class="go">{{template "i-arrow-right"}}</span></a>{{end}}</div>{{end}}
    <details class="archive-drawer client-admin-drawer" style="margin-top:16px;border:1px solid var(--border);border-radius:12px" {{if or .AdminLoginOpen (and (not .GuestPassword) (not .GuestMethods))}}open{{end}}>
      <summary><span>使用管理员密码登录</span><span style="display:inline-flex;transform:rotate(-90deg);transition:transform .18s ease" class="client-drawer-arrow">{{template "i-chevron"}}</span></summary>
      <style>.client-admin-drawer > summary svg{transform:none!important}.client-admin-drawer[open] > summary .client-drawer-arrow{transform:rotate(0deg)!important}</style>
      <div style="padding:14px 16px;border-top:1px solid var(--border)">
        <form method="post" class="form-list" data-password-form="admin">
          <input type="hidden" name="mode" value="admin">
          <label class="field"><span class="label">管理员密码</span>
            <input id="client-admin-password" type="password" data-password-name="password" {{if .AdminLegacyPassword}}data-legacy-password{{else}}data-auth-salt="{{.AdminAuthSalt}}" data-auth-nonce="{{.AdminAuthNonce}}"{{end}} autocomplete="current-password" required>
          </label>
          {{if .AdminLoginError}}<div class="alert" role="alert">{{template "i-alert"}}<span>{{.AdminLoginError}}</span></div>{{end}}
          <button class="btn secondary block">以管理员身份授权</button>
        </form>
      </div>
    </details>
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
    <h1>初始化 Server</h1>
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
  <a class="btn primary" href="{{.SetupLoginURL}}" data-pjax>{{template "i-arrow-right"}}打开管理后台</a>
</div>
</body></html>{{end}}

{{define "panel"}}{{template "head"}}<body class="app-body"{{if .ErrorSection}} data-pane="{{.ErrorSection}}"{{end}}><script src="{{paneScriptURL}}"></script>
<div class="shell">
  <aside class="sidebar">
    <a class="brand" href="/" data-pjax>{{template "brand"}}</a>
    <nav class="nav" aria-label="管理导航">
      <div class="nav-group">
        <span class="nav-label">连接</span>
        <a href="#devices">{{template "i-devices"}}<span>内网设备</span>{{if .Pending}}<span class="nav-pill amber">{{.Pending}}</span>{{end}}</a>
        <a href="#routes">{{template "i-globe"}}<span>域名映射</span>{{if len .Routes}}<span class="nav-pill">{{len .Routes}}</span>{{end}}</a>
        <a href="#packages">{{template "i-box"}}<span>客户端打包</span></a>
      </div>
      <div class="nav-group">
        <span class="nav-label">访问</span>
        <a href="#access">{{template "i-users"}}<span>访客权限</span>{{if .PendingGuests}}<span class="nav-pill amber">{{.PendingGuests}}</span>{{end}}</a>
        <a href="#security">{{template "i-shield"}}<span>安全设置</span>{{if len .BlockedIPs}}<span class="nav-pill danger">{{len .BlockedIPs}}</span>{{end}}</a>
      </div>
      <div class="nav-group">
        <span class="nav-label">运维</span>
        <a href="#audit">{{template "i-log"}}<span>日志审计</span></a>
        <a href="#updates">{{template "i-sparkles"}}<span>版本更新</span>{{if .UpdateAvailable}}<span class="nav-dot amber" title="发现线上新版本 {{.UpdateLatestVersion}}"></span>{{end}}</a>
      </div>
    </nav>
    <div class="side-foot" title="泛域名后缀">
      {{template "i-globe"}}<code>*.{{.Domain}}</code>
    </div>
  </aside>
  <div class="main">
    <div class="topbar">
      <div class="topbar-left">
        <span class="live">运行中</span>
        <a class="ver-pill {{if .UpdateAvailable}}is-outdated{{end}}" href="#updates">
          <span>当前 <code>{{.CurrentVersion}}</code></span>
          <span class="ver-sep">/</span>
          <span>线上 <code>{{if .UpdateLatestVersion}}{{.UpdateLatestVersion}}{{else}}获取中{{end}}</code></span>
          {{if .UpdateAvailable}}<span class="ver-badge">有新版本</span>{{else if .UpdateLatestVersion}}<span class="ver-badge latest">已是最新</span>{{end}}
        </a>
      </div>
      <div class="topbar-actions">
        <button type="button" class="icon-btn" data-theme-toggle aria-label="切换浅色或深色主题" title="切换主题">{{template "i-sun"}}{{template "i-moon"}}</button>
        <form method="post" action="/"><input type="hidden" name="csrf" value="{{.CSRF}}"><button class="btn ghost sm" name="action" value="logout">{{template "i-logout"}}退出登录</button></form>
      </div>
    </div>
    <main class="content">
      {{if .PanelError}}<div class="alert" role="alert" tabindex="-1" data-panel-error="{{.ErrorSection}}">{{template "i-alert"}}<span>{{.PanelError}}</span></div>{{end}}
      <section class="pane" id="devices">
        <div class="card pane-card">
          <div class="card-head">
            <div class="card-title"><span class="tile">{{template "i-devices"}}</span><div class="card-title-text"><h2>内网设备</h2><p class="page-desc">审批并管理接入的内网设备</p></div></div>
            <div class="head-tools">
              {{if eq .UpdateNotice "pushed"}}<span class="status online" role="status">已推送热更新</span>{{end}}
              <button type="button" class="btn secondary sm" data-open-dialog="guide-dialog">{{template "i-info"}}接入指南</button>
              <a class="btn secondary sm" href="/#devices" data-pjax>{{template "i-refresh"}}刷新</a>
              {{if and .UpdateEnabled (gt .Connected 0)}}<form method="post" action="/"><input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="section" value="devices"><button class="btn primary sm" name="action" value="update-push-all">{{template "i-sparkles"}}全部热更新</button></form>{{end}}
            </div>
          </div>
          <div class="metrics-bar">
            <div class="metric-cell"><span class="metric-icon green">{{template "i-devices"}}</span><div class="metric-body"><span>在线设备</span><strong>{{.Online}}</strong><small>已批准 {{.Approved}} 台{{if .Paused}} · 已暂停 {{.Paused}} 台{{end}}</small></div></div>
            <div class="metric-cell"><span class="metric-icon amber">{{template "i-clock"}}</span><div class="metric-body"><span>待审核</span><strong>{{.Pending}}</strong><small>待审访客 {{.PendingGuests}} 个</small></div></div>
            <div class="metric-cell"><span class="metric-icon">{{template "i-globe"}}</span><div class="metric-body"><span>域名映射</span><strong>{{len .Routes}}</strong><small>网页 {{.WebRoutes}} · TCP {{.TCPRoutes}}</small></div></div>
            <div class="metric-cell {{if .UpdateAvailable}}is-outdated{{end}}">
              <span class="metric-icon {{if .UpdateAvailable}}amber{{else}}slate{{end}}">{{template "i-sparkles"}}</span>
              <div class="metric-body"><span>版本状态</span><strong>{{.CurrentVersion}}</strong><small>线上 {{if .UpdateLatestVersion}}{{.UpdateLatestVersion}}{{else}}检查中{{end}}{{if .UpdateAvailable}} · 可升级{{else if .UpdateLatestVersion}} · 最新{{end}}</small></div>
            </div>
          </div>
          {{if or (gt .Pending 0) (gt .Approved 0)}}
          <div class="toolbar">
            <label class="search-box">{{template "i-search"}}<input id="device-search" type="search" placeholder="搜索设备名称、设备 ID、版本或平台..."></label>
            <div class="filter-pills" role="group" aria-label="按设备状态筛选">
              <button type="button" class="filter-pill is-active" data-device-filter="all">全部</button>
              <button type="button" class="filter-pill" data-device-filter="online">在线</button>
              {{if .Paused}}<button type="button" class="filter-pill" data-device-filter="paused">已暂停</button>{{end}}
              <button type="button" class="filter-pill" data-device-filter="offline">离线</button>
              {{if .Pending}}<button type="button" class="filter-pill" data-device-filter="pending">待审核</button>{{end}}
            </div>
          </div>
          <div class="tunnel-table-wrap">
            <table class="tunnel-table">
              <thead>
                <tr>
                  <th>设备</th>
                  <th>设备 ID</th>
                  <th>版本</th>
                  <th>平台</th>
                  <th>状态</th>
                  <th class="col-act">操作</th>
                </tr>
              </thead>
              <tbody>
              {{range .Devices}}{{if ne .Review "rejected"}}<tr class="{{if eq .Review "pending"}}is-pending{{else if .Paused}}is-paused{{end}}" data-device-row data-device-state="{{if eq .Review "pending"}}pending{{else if .Paused}}paused{{else if .Online}}online{{else}}offline{{end}}" data-device-search="{{.Name}} {{.ID}} {{.Version}} {{.Platform}} {{.PeerIP}}">
                <td class="col-name">
                  <div class="name-cell">
                    <span class="avatar {{if eq .Review "pending"}}amber{{else if .Paused}}amber{{else if .Online}}green{{end}}">{{initial .Name}}</span>
                    <div class="host-stack">
                      <b>{{.Name}}</b>
                      {{if .Online}}<small class="mono dev-sub">{{if .PeerIP}}{{.PeerIP}}{{end}}{{if .Uptime}}{{if .PeerIP}} · {{end}}在线 {{.Uptime}}{{end}}{{if gt .ActiveConns 0}} · {{.ActiveConns}} 活跃连接{{end}}</small>{{else if .LastOffline}}<small class="mono dev-sub">{{.LastOffline}}</small>{{end}}
                      {{if .UpdateStatus}}<span class="tag">{{.UpdateStatus}}</span>{{end}}
                    </div>
                  </div>
                </td>
                <td class="col-did"><code class="mono did-full">{{.ID}}</code></td>
                <td class="col-ver">{{if .Version}}<code class="mono">{{.Version}}</code>{{else}}<small class="mono">—</small>{{end}}</td>
                <td class="col-plat">{{if .Platform}}<code class="mono">{{.Platform}}</code>{{else}}<small class="mono">—</small>{{end}}</td>
                <td class="col-state">
                  {{if eq .Review "pending"}}<span class="status pending">待审核</span>{{else if .Paused}}<span class="status pending" title="{{if .Online}}设备在线，穿透已暂停{{else}}设备离线，穿透已暂停{{end}}">已暂停</span>{{else if .Online}}<span class="status online">在线</span>{{else}}<span class="status">离线</span>{{end}}
                </td>
                <td class="col-act">
                  <div class="cell-actions">
                    <form method="post" action="/"><input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="device" value="{{.ID}}">
                    {{if eq .Review "pending"}}
                      <button class="btn primary sm row-act-btn" name="action" value="device-approve">批准</button>
                      <button class="btn danger sm row-act-btn" name="action" value="device-reject">拒绝</button>
                    {{else}}
                      {{if .Paused}}<button class="btn primary sm row-act-btn" name="action" value="device-resume">恢复</button>{{else}}<button class="btn warn sm row-act-btn" name="action" value="device-pause">暂停</button>{{end}}
                      {{if .Online}}{{if $.UpdateEnabled}}<button class="btn {{if and $.UpdateLatestVersion (ne $.UpdateLatestVersion .Version)}}primary{{else}}secondary{{end}} sm row-act-btn" name="action" value="update-push-device">{{if and $.UpdateLatestVersion (ne $.UpdateLatestVersion .Version)}}更新 {{$.UpdateLatestVersion}}{{else}}更新{{end}}</button>{{else}}<a class="btn secondary sm row-act-btn" href="#updates" title="请先在「版本更新」启用热更新">更新</a>{{end}}{{else}}<button type="button" class="btn secondary sm row-act-btn" disabled title="设备离线，上线后可推送更新">更新</button>{{end}}
                      <button class="btn danger sm row-act-btn" name="action" value="device-delete">吊销</button>
                    {{end}}
                    </form>
                    <button type="button" class="icon-btn" data-rename-id="{{.ID}}" data-rename-name="{{.Name}}" aria-label="重命名 {{.Name}}" title="重命名">{{template "i-pencil"}}</button>
                  </div>
                </td>
              </tr>{{end}}{{end}}
              </tbody>
            </table>
            <div class="empty" id="device-filter-empty" hidden><span class="empty-icon">{{template "i-search"}}</span><b>没有匹配的设备</b></div>
          </div>
          {{else}}
          <div class="list"><div class="empty"><span class="empty-icon">{{template "i-devices"}}</span><b>暂无活跃设备</b><span>完成设备接入后，状态将在此显示</span></div></div>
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
        <div class="card pane-card">
          <div class="card-head">
            <div class="card-title"><span class="tile green">{{template "i-globe"}}</span><div class="card-title-text"><h2>域名映射</h2><p class="page-desc">配置子域名到内网 HTTP(S) 与 TCP 服务的转发规则</p></div></div>
            <div class="head-tools">
              <a class="btn secondary sm" href="/#routes" data-pjax>{{template "i-refresh"}}刷新</a>
              {{if .Approved}}<button type="button" class="btn primary sm" data-open-route-dialog="">{{template "i-plus"}}添加映射</button>{{end}}
            </div>
          </div>
          {{if not .Approved}}
          <div class="card-bar">
            <div class="callout info"><span class="callout-icon">{{template "i-devices"}}</span><div class="callout-body"><strong>尚无已批准的内网设备</strong><span>请先在 <a href="#devices">内网设备</a> 批准至少一台设备，再添加域名映射。</span></div></div>
          </div>
          {{end}}
          {{if .Routes}}
          <div class="toolbar">
            <label class="search-box">{{template "i-search"}}<input id="route-search" type="search" placeholder="搜索服务名称、映射域名、内网地址或所属设备..."></label>
            <div class="filter-pills" role="group" aria-label="按协议筛选">
              <button type="button" class="filter-pill is-active" data-route-filter="all">全部</button>
              <button type="button" class="filter-pill" data-route-filter="web">网页</button>
              <button type="button" class="filter-pill" data-route-filter="tcp">TCP</button>
            </div>
          </div>
          <div class="tunnel-table-wrap">
            <table class="tunnel-table">
              <thead>
                <tr>
                  <th>名称</th>
                  <th>映射域名</th>
                  <th>所属设备</th>
                  <th>状态</th>
                  <th class="col-act">操作</th>
                </tr>
              </thead>
              <tbody>
              {{range .Routes}}<tr class="{{if .Paused}}is-paused{{end}}" data-route-row data-route-kind="{{if .IsTCP}}tcp{{else}}web{{end}}" data-route-search="{{.DisplayName}} {{.Hostname}} {{.Target}} {{.Device}} {{.DeviceID}}">
                <td class="col-name">
                  <div class="name-cell">
                    <span class="avatar {{if .IsTCP}}green{{else}}accent{{end}}">{{initial .DisplayName}}</span>
                    <b>{{.DisplayName}}</b>
                  </div>
                </td>
                <td class="col-host">
                  <div class="host-stack">
                    <div class="host-cell">
                      {{if .IsTCP}}
                      <span class="tag tcp-tag">TCP</span>
                      <span class="host-link">{{.Hostname}}</span>
                      {{else}}
                      <a class="host-link" href="https://{{.Hostname}}" target="_blank" rel="noopener">{{.Hostname}}</a>
                      {{end}}
                    </div>
                    <small class="mono">{{.Target}}</small>
                  </div>
                </td>
                <td class="col-dev"><b>{{.Device}}</b></td>
                <td class="col-state">
                  {{if .RoutePaused}}<span class="status pending" title="该映射已暂停">已暂停</span>{{else if .DevicePaused}}<span class="status pending" title="所属设备穿透已暂停">设备已暂停</span>{{else if .Online}}<span class="status online">在线</span>{{else}}<span class="status">离线</span>{{end}}
                </td>
                <td class="col-act">
                  <div class="cell-actions">
                    {{if .Paused}}
                      <button type="button" class="btn secondary sm row-act-btn" disabled title="{{if .RoutePaused}}该映射已暂停{{else}}所属设备已暂停{{end}}">{{if .IsTCP}}连接{{else}}打开{{end}}</button>
                    {{else if .IsTCP}}
                      <button type="button" class="btn secondary sm row-act-btn" data-tcp-host="{{.Hostname}}" data-tcp-target="{{.Target}}" data-tcp-token="{{.Token}}">连接</button>
                    {{else}}
                      <a class="btn secondary sm row-act-btn" href="https://{{.Hostname}}" target="_blank" rel="noopener">打开</a>
                    {{end}}
                    <form method="post" action="/"><input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="host" value="{{.Hostname}}">
                      {{if .RoutePaused}}<button class="btn primary sm row-act-btn" name="action" value="route-resume">恢复</button>{{else}}<button class="btn warn sm row-act-btn" name="action" value="route-pause">暂停</button>{{end}}
                    </form>
                    <button type="button" class="icon-btn" data-edit-route-host="{{.Hostname}}" data-edit-route-name="{{.Name}}" data-edit-route-device="{{.DeviceID}}" data-edit-route-target="{{.Target}}" aria-label="编辑映射 {{.Hostname}}" title="编辑映射">{{template "i-pencil"}}</button>
                    <form method="post" action="/"><input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="host" value="{{.Hostname}}"><button class="icon-btn danger" name="action" value="route-delete" aria-label="删除映射 {{.Hostname}}" title="删除映射">{{template "i-trash"}}</button></form>
                  </div>
                </td>
              </tr>{{end}}
              </tbody>
            </table>
            <div class="empty" id="route-filter-empty" hidden><span class="empty-icon">{{template "i-search"}}</span><b>没有匹配的映射</b></div>
          </div>
          {{else}}
          <div class="list"><div class="empty"><span class="empty-icon">{{template "i-globe"}}</span><b>暂无域名映射</b>{{if .Approved}}<span>点击右上角「添加映射」创建第一条转发规则</span>{{end}}</div></div>
          {{end}}
        </div>
      </section>

      <section class="pane" id="packages">
        <div class="card pane-card">
          <div class="card-head">
            <div class="card-title"><span class="tile amber">{{template "i-box"}}</span><div class="card-title-text"><h2>客户端打包</h2><p class="page-desc">配置构建流水线，生成并查看安装包</p></div></div>
            <div class="head-tools">
              {{if .BuildReady}}<span class="status online">流水线已就绪</span>{{else}}<span class="status">未配置</span>{{end}}
              <button type="button" class="btn secondary sm" data-open-dialog="pipeline-dialog">{{template "i-flow"}}流水线配置</button>
              <form id="package-refresh-form" method="post" action="/"><input type="hidden" name="csrf" value="{{.CSRF}}"><button class="btn secondary sm" name="action" value="refresh-packages">{{template "i-refresh"}}刷新状态</button></form>
            </div>
          </div>
          <div class="card-bar">
          {{if .BuildReady}}<form class="inline-form packages-form" id="package-build-form" method="post" action="/.lanrelay/build">
            <input type="hidden" name="csrf" value="{{.CSRF}}">
            <label class="field"><span class="label">系统 / 固件系列</span><span class="select"><select name="version">
              <option value="24.10">OpenWrt 24.10 (.ipk)</option><option value="25.12">OpenWrt 25.12 (.apk)</option>
              <option value="windows">Windows (.zip)</option><option value="darwin">macOS (.zip)</option><option value="linux">Linux (.zip)</option>
            </select>{{template "i-chevron"}}</span></label>
            <label class="field"><span class="label">架构 / 设备目标</span><span class="select"><select name="target" required>
              {{range packageTargets "openwrt"}}<option value="{{.ID}}" data-package-kind="openwrt">{{.Label}}</option>{{end}}
              {{range packageTargets "desktop"}}<option value="{{.ID}}" data-package-kind="desktop">{{.Label}}</option>{{end}}
            </select>{{template "i-chevron"}}</span></label>
            <button class="btn primary">{{template "i-plus"}}生成安装包</button>
          </form>
          {{else}}<div class="callout"><span class="callout-icon">{{template "i-alert"}}</span><div class="callout-body"><strong>构建流水线尚未配置</strong><span>请先配置 GitHub Actions 仓库与访问令牌。</span><div><button type="button" class="btn secondary sm" data-open-dialog="pipeline-dialog">{{template "i-flow"}}立即配置</button></div></div></div>{{end}}
          </div>
          <div class="list" id="package-jobs">
            {{template "package-jobs" .}}
          </div>
        </div>
      </section>

      <section class="pane" id="access">
        <div class="card pane-card">
          <div class="card-head">
            <div class="card-title"><span class="tile">{{template "i-users"}}</span><div class="card-title-text"><h2>访客权限</h2><p class="page-desc">管理访客登录方式与授权</p></div></div>
            <div class="head-tools">
              {{if eq .AccessNotice "saved_password"}}<span class="status online" role="status">访客设置与密码已保存</span>{{else if eq .AccessNotice "saved"}}<span class="status online" role="status">访客设置已保存</span>{{else if eq .PasswordUpdated "viewer"}}<span class="status online" role="status">访客密码已更新</span>{{end}}
              {{if not .GuestPassword}}<span class="status">密码登录已关闭</span>{{end}}
            </div>
          </div>
          <form id="access-form" method="post" action="/" class="settings-form" data-password-form="viewer" data-password-optional autocomplete="off">
            <input type="hidden" name="csrf" value="{{.CSRF}}">
            <input type="hidden" name="action" value="access-save">
            <input type="hidden" name="password_type" value="viewer">
            <div class="subhead"><h3>共享密码登录</h3><span class="subhead-hint">密码留空则不修改</span></div>
            <div class="card-section form stack">
              <div class="check-group">
                <label class="check"><input type="checkbox" name="guest_password_enabled" {{if .GuestPassword}}checked{{end}}>允许访客使用共享密码登录</label>
              </div>
              <div class="form-cols cols-3">
                <label class="field"><span class="label">当前管理员密码</span><input type="password" data-password-name="current_password" {{if .LegacyPassword}}data-legacy-password{{else}}data-auth-salt="{{.AuthSalt}}" data-auth-nonce="{{.ViewerAuthNonce}}"{{end}} autocomplete="current-password" placeholder="修改密码时填写"></label>
                <label class="field"><span class="label">新访客密码</span><input type="password" data-password-name="new_password" data-new-password minlength="10" maxlength="32" autocomplete="new-password" placeholder="10–32 位，留空不修改"></label>
                <label class="field"><span class="label">确认新访客密码</span><input type="password" data-password-name="confirm_password" data-new-password minlength="10" maxlength="32" autocomplete="new-password" placeholder="再次输入新访客密码"></label>
              </div>
            </div>
            <div class="subhead"><h3>第三方登录</h3><span class="subhead-hint">展开配置后可统一保存</span></div>
            <div class="provider-list">
            {{range .GuestMethods}}<div class="provider-item"><details class="provider">
              <summary>
                <span class="avatar p-{{.ID}}">{{initial .Name}}</span>
                <div class="row-text"><b>{{.Name}}</b>{{if .ClientID}}<code class="mono">{{.ClientID}}</code>{{end}}</div>
                <span class="status {{if .Enabled}}online{{end}}">{{if .Enabled}}已启用{{else}}未启用{{end}}</span>
                <span class="provider-chevron">{{template "i-chevron"}}</span>
              </summary>
              <div class="provider-form">
                <div class="provider-fields">
                  <label class="field"><span class="label">应用 ID</span><input name="provider_{{.ID}}_client_id" value="{{.ClientID}}" maxlength="512"></label>
                  <label class="field"><span class="label">应用密钥</span><input type="password" name="provider_{{.ID}}_secret" autocomplete="new-password" maxlength="2048" {{if .HasSecret}}placeholder="留空保留现有密钥"{{end}}></label>
                  <label class="check"><input type="checkbox" name="provider_{{.ID}}_enabled" {{if .Enabled}}checked{{end}}>启用</label>
                </div>
                <div class="callback-row">
                  <div class="callback-meta"><span>授权回调地址</span><code>{{.Callback}}</code><button type="button" class="btn secondary sm" data-copy-text="{{.Callback}}">复制</button></div>
                  {{if .DocURL}}<a class="btn secondary sm" href="{{.DocURL}}" target="_blank" rel="noopener noreferrer">{{template "i-external"}}官方配置文档</a>{{end}}
                </div>
              </div>
            </details></div>{{end}}
            </div>
            <div class="save-bar">
              <span class="save-hint">密码与密钥留空将保持原配置不变</span>
              <button class="btn primary" name="action" value="access-save">{{template "i-check"}}保存设置</button>
            </div>
          </form>
          <div class="subhead"><h3>访客账号审批</h3></div>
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
          </div>{{else}}<div class="empty"><span class="empty-icon">{{template "i-users"}}</span><b>暂无第三方账号</b></div>{{end}}
          </div>
        </div>
      </section>

      <section class="pane" id="security">
        <div class="card pane-card">
          <div class="card-head">
            <div class="card-title"><span class="tile green">{{template "i-shield"}}</span><div class="card-title-text"><h2>安全设置</h2><p class="page-desc">配置登录保护与访问策略</p></div></div>
            <div class="head-tools">
              {{if eq .SecurityNotice "saved_password"}}<span class="status online" role="status">安全设置与密码已保存</span>{{else if eq .SecurityNotice "saved"}}<span class="status online" role="status">安全设置已保存</span>{{else if eq .SecurityNotice "notify_ok"}}<span class="status online" role="status">测试通知已发送</span>{{else if eq .SecurityNotice "restored"}}<span class="status online" role="status">配置已从备份恢复</span>{{else if eq .SecurityNotice "unblocked"}}<span class="status online" role="status">已解除 IP 封禁</span>{{else if eq .SecurityNotice "cleared"}}<span class="status online" role="status">已清空封禁列表</span>{{else if eq .PasswordUpdated "admin"}}<span class="status online" role="status">管理员密码已更新</span>{{end}}
              {{if .BruteEnabled}}<span class="status online">防爆破已启用</span>{{else}}<span class="status">防爆破已关闭</span>{{end}}
              {{if .NotifyEnabled}}<span class="status online">通知已启用</span>{{end}}
              {{if len .BlockedIPs}}<span class="status danger">已封禁 {{len .BlockedIPs}} 个 IP</span>{{end}}
              <form method="post" action="/" data-no-pjax><input type="hidden" name="csrf" value="{{.CSRF}}"><button class="btn secondary sm" name="action" value="state-export">{{template "i-download"}}导出备份</button></form>
              <button type="button" class="btn secondary sm" data-open-dialog="restore-dialog">{{template "i-upload"}}导入恢复</button>
            </div>
          </div>
          <form id="notify-test-form" method="post" action="/" hidden><input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="action" value="notify-test"></form>
          <form id="security-form" method="post" action="/" class="settings-form" data-password-form="admin" data-password-optional autocomplete="off">
            <input type="hidden" name="csrf" value="{{.CSRF}}">
            <input type="hidden" name="action" value="security-save">
            <input type="hidden" name="password_type" value="admin">
            <div class="subhead"><h3>登录防爆破</h3></div>
            <div class="card-section form stack">
              <div class="check-group">
                <label class="check"><input type="checkbox" name="enabled" {{if .BruteEnabled}}checked{{end}}>启用登录防爆破</label>
                <label class="check"><input type="checkbox" name="protect_guest" {{if .BruteProtectGuest}}checked{{end}}>同时保护访客密码登录</label>
              </div>
              <div class="form-cols cols-3">
                <label class="field"><span class="label">失败次数阈值</span><input type="number" name="max_failures" value="{{.BruteMaxFailures}}" min="3" max="50" required></label>
                <label class="field"><span class="label">统计窗口（分钟）</span><input type="number" name="window_mins" value="{{.BruteWindowMins}}" min="1" max="1440" required></label>
                <label class="field"><span class="label">封禁时长（分钟）</span><input type="number" name="lock_minutes" value="{{.BruteLockMinutes}}" min="1" max="10080" required></label>
              </div>
            </div>
            <div class="subhead">
              <h3>事件通知</h3>
              <div class="subhead-tools">
                {{if .NotifyHasURL}}<button type="submit" class="btn secondary sm" form="notify-test-form">{{template "i-bell"}}发送测试</button>{{end}}
              </div>
            </div>
            <div class="card-section form stack">
              <div class="check-group">
                <label class="check"><input type="checkbox" name="notify_enabled" {{if .NotifyEnabled}}checked{{end}}>启用事件通知</label>
                <label class="check"><input type="checkbox" name="notify_device_offline" {{if .NotifyDeviceOffline}}checked{{end}}>设备离线告警</label>
                <label class="check"><input type="checkbox" name="notify_pending_review" {{if .NotifyPendingReview}}checked{{end}}>新设备 / 访客待审核</label>
                <label class="check"><input type="checkbox" name="notify_brute_ban" {{if .NotifyBruteBan}}checked{{end}}>登录防爆破封禁</label>
              </div>
              <div class="form-cols cols-3">
                <label class="field"><span class="label">推送渠道</span>
                  <span class="select"><select name="notify_channel">
                    <option value="bark" {{if eq .NotifyChannel "bark"}}selected{{end}}>Bark 推送</option>
                    <option value="webhook" {{if eq .NotifyChannel "webhook"}}selected{{end}}>通用 Webhook（飞书 / 自定义）</option>
                  </select>{{template "i-chevron"}}</span>
                </label>
                <label class="field"><span class="label">推送地址</span>
                  <input type="password" name="notify_url" autocomplete="new-password" maxlength="2048" placeholder="{{if .NotifyHasURL}}已配置（{{.NotifyURLMasked}}），留空保持不变{{else}}https://api.day.app/设备Key 或 Webhook URL{{end}}">
                </label>
                <label class="field"><span class="label">离线确认延迟（分钟）</span>
                  <input type="number" name="notify_offline_delay" value="{{.NotifyOfflineDelay}}" min="0" max="60" required>
                </label>
              </div>
            </div>
            <div class="subhead"><h3>管理员密码</h3><span class="subhead-hint">留空则不修改</span></div>
            <div class="card-section form stack">
              <div class="form-cols cols-3">
                <label class="field"><span class="label">当前管理员密码</span><input type="password" data-password-name="current_password" {{if .LegacyPassword}}data-legacy-password{{else}}data-auth-salt="{{.AuthSalt}}" data-auth-nonce="{{.AuthNonce}}"{{end}} autocomplete="current-password" placeholder="修改密码时填写"></label>
                <label class="field"><span class="label">新管理员密码</span><input type="password" data-password-name="new_password" data-new-password minlength="10" maxlength="32" autocomplete="new-password" placeholder="10–32 位，留空不修改"></label>
                <label class="field"><span class="label">确认新管理员密码</span><input type="password" data-password-name="confirm_password" data-new-password minlength="10" maxlength="32" autocomplete="new-password" placeholder="再次输入新管理员密码"></label>
              </div>
            </div>
            <div class="save-bar">
              <span class="save-hint">密码与推送地址留空将保持原配置不变</span>
              <button class="btn primary" name="action" value="security-save">{{template "i-check"}}保存设置</button>
            </div>
          </form>
          {{if len .BlockedIPs}}
          <div class="subhead">
            <h3>当前封禁 IP</h3>
            <form method="post" action="/"><input type="hidden" name="csrf" value="{{.CSRF}}"><button class="btn danger sm" name="action" value="bruteforce-clear">{{template "i-trash"}}全部解封</button></form>
          </div>
          <div class="list">
          {{range .BlockedIPs}}<div class="row">
            <div class="row-main">
              <span class="avatar">{{template "i-lock"}}</span>
              <div class="row-text"><code class="mono">{{.IP}}</code>
                <div class="row-meta">{{if .Reason}}<span class="tag">{{.Reason}}</span>{{end}}{{if .Target}}<span class="tag">{{.Target}}</span>{{end}}<small class="muted-inline">失败 {{.Failures}} 次 · 剩余 {{.Remaining}} · 解封于 {{.ExpiresAt}}</small></div>
              </div>
            </div>
            <div class="row-side">
              <form method="post" action="/" class="row-actions"><input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="ip" value="{{.IP}}">
                <button class="btn secondary sm" name="action" value="bruteforce-unblock">{{template "i-check"}}解封</button>
              </form>
            </div>
          </div>{{end}}
          </div>
          {{end}}
        </div>
      </section>

      <section class="pane" id="updates">
        <div class="card pane-card">
          <div class="card-head">
            <div class="card-title"><span class="tile">{{template "i-sparkles"}}</span><div class="card-title-text"><h2>版本更新</h2><p class="page-desc">检查版本并管理更新</p></div></div>
            <div class="head-tools">
              {{if eq .UpdateNotice "saved"}}<span class="status online" role="status">配置已保存</span>{{else if eq .UpdateNotice "checked"}}<span class="status info" role="status">已刷新线上版本</span>{{else if eq .UpdateNotice "pushed"}}<span class="status online" role="status">已推送热更新</span>{{else if eq .UpdateNotice "server"}}<span class="status info" role="status">Server 正在重启</span>{{end}}
              {{if .UpdateEnabled}}<span class="status online">热更新已启用</span>{{else}}<span class="status">未启用</span>{{end}}
              <form method="post" action="/"><input type="hidden" name="csrf" value="{{.CSRF}}"><button class="btn secondary sm" name="action" value="update-check">{{template "i-refresh"}}检查线上版本</button></form>
            </div>
          </div>
          <div class="card-section">
            {{if .UpdateLastError}}<div class="alert mb" role="alert">{{template "i-alert"}}<span>获取线上版本失败：{{.UpdateLastError}}</span></div>{{end}}
            <div class="ver-compare">
              <div class="ver-box">
                <span class="ver-box-label">当前版本</span>
                <strong>{{.CurrentVersion}}</strong>
                <code>{{.CurrentPlatform}}</code>
              </div>
              <div class="ver-box {{if .UpdateAvailable}}is-outdated{{end}}">
                <span class="ver-box-label">线上版本{{if .UpdateAvailable}} <span class="status pending">可更新</span>{{else if .UpdateLatestVersion}} <span class="status online">已是最新</span>{{end}}</span>
                <strong>{{if .UpdateLatestVersion}}{{.UpdateLatestVersion}}{{else}}尚未获取{{end}}</strong>
                <code>{{if .UpdateCheckedAt}}检查于 {{.UpdateCheckedAt}}{{else}}等待检查{{end}}</code>
              </div>
            </div>
            {{if .UpdatePlatforms}}<div class="row-meta" style="margin-top:12px">{{range .UpdatePlatforms}}<span class="tag">{{.}}</span>{{end}}</div>{{end}}
            {{if .UpdateLatestNotes}}<p class="note">{{.UpdateLatestNotes}}</p>{{end}}
            {{if or .UpdateServerReady (and .UpdateEnabled (gt .Online 0))}}
            <div class="pane-side-actions">
              {{if .UpdateServerReady}}<form method="post" action="/"><input type="hidden" name="csrf" value="{{.CSRF}}"><button class="btn primary sm" name="action" value="update-server">{{template "i-download"}}更新 Server 到 {{.UpdateLatestVersion}}</button></form>{{end}}
              {{if and .UpdateEnabled (gt .Online 0)}}<form method="post" action="/"><input type="hidden" name="csrf" value="{{.CSRF}}"><button class="btn secondary sm" name="action" value="update-push-all">{{template "i-sparkles"}}推送全部在线设备{{if .OutdatedDevices}} ({{.OutdatedDevices}} 台待升){{end}}</button></form>{{end}}
            </div>
            {{end}}
          </div>
          <form id="updates-form" method="post" action="/" class="settings-form" autocomplete="off">
            <input type="hidden" name="csrf" value="{{.CSRF}}">
            <input type="hidden" name="action" value="update-save">
            <div class="subhead"><h3>热更新策略</h3></div>
            <div class="card-section form stack">
              <div class="check-group">
                <label class="check"><input type="checkbox" name="enabled" {{if .UpdateEnabled}}checked{{end}}>启用全平台热更新</label>
                <label class="check"><input type="checkbox" name="auto_check" {{if .UpdateAutoCheck}}checked{{end}}>Agent 定时自动检查更新</label>
                <label class="check"><input type="checkbox" name="allow_server_update" {{if .UpdateAllowServer}}checked{{end}}>允许后台热更新当前 Server</label>
              </div>
              <div class="form-cols cols-3">
                <label class="field"><span class="label">自动检查间隔（分钟）</span><input type="number" name="check_interval_mins" value="{{.UpdateInterval}}" min="5" max="10080" required></label>
                <label class="field"><span class="label">下载加速（可选）</span><input name="download_proxy" value="{{.UpdateProxy}}" placeholder="https://gh-proxy.org" maxlength="2048"></label>
                <label class="field"><span class="label">Ed25519 验证公钥（可选）</span><input name="public_key" value="{{.UpdatePublicKey}}" placeholder="留空默认使用内置公钥，仅自签构建需覆盖" maxlength="128"></label>
              </div>
            </div>
            <div class="save-bar">
              <span class="save-hint">保存后立即应用到当前网关与在线设备策略</span>
              <button class="btn primary" name="action" value="update-save">{{template "i-check"}}保存设置</button>
            </div>
          </form>
        </div>
      </section>

      <section class="pane" id="audit">
        <div class="card pane-card">
          <div class="card-head">
            <div class="card-title"><span class="tile slate">{{template "i-log"}}</span><div class="card-title-text"><h2>日志审计</h2><p class="page-desc">查看访问与操作记录</p></div></div>
            <div class="head-tools">
              <a class="btn secondary sm" href="/#audit" data-pjax>{{template "i-refresh"}}刷新日志</a>
              {{if .AuditLogs}}<form method="post" action="/"><input type="hidden" name="csrf" value="{{.CSRF}}"><button class="btn danger sm" name="action" value="audit-clear">{{template "i-trash"}}清空日志</button></form>{{end}}
            </div>
          </div>
          {{if .AuditLogs}}
          <div class="toolbar">
            <label class="search-box">{{template "i-search"}}<input id="audit-search" type="search" placeholder="搜索角色、事件、来源或详情..."></label>
            <span class="select audit-filter-select">
              <select id="audit-filter" aria-label="按日志类型筛选">
                <option value="all">全部</option>
                <option value="auth">登录鉴权</option>
                <option value="device">设备隧道</option>
                <option value="route">域名映射</option>
                <option value="system">系统运维</option>
                <option value="warn">异常警告</option>
              </select>{{template "i-chevron"}}
            </span>
          </div>
          <div class="audit-table">
            <div class="audit-head"><span>时间</span><span>分类</span><span>来源</span><span>角色</span><span>事件</span><span>详情</span></div>
            {{range .AuditLogs}}<div class="audit-row {{if eq .Level "error"}}is-error{{else if eq .Level "warn"}}is-warn{{end}}" data-audit-row data-audit-cat="{{.Category}}" data-audit-level="{{.Level}}" data-audit-search="{{.Event}} {{.Actor}} {{.Target}} {{.IP}} {{.Detail}} {{.CategoryLabel}}">
              <div><code class="mono" title="{{.TimeFull}}">{{.TimeShort}}</code></div>
              <div><span class="status {{if eq .Level "error"}}danger{{else if eq .Level "warn"}}pending{{else}}info{{end}}">{{.CategoryLabel}}</span></div>
              <div class="audit-ip">{{if .IP}}<code class="mono" title="{{.IP}}">{{.IP}}</code>{{else}}<small class="mono">—</small>{{end}}</div>
              <div class="audit-actor" {{if .Actor}}title="{{.Actor}}"{{end}}>{{if .Actor}}{{.Actor}}{{else}}<small class="mono">—</small>{{end}}</div>
              <div class="audit-event"><b title="{{.Event}}">{{.Event}}</b></div>
              <div class="audit-detail">{{if .Detail}}<span>{{.Detail}}</span>{{else}}<small class="mono">—</small>{{end}}</div>
            </div>{{end}}
            <div class="empty" id="audit-filter-empty" hidden><span class="empty-icon">{{template "i-search"}}</span><b>没有匹配的审计记录</b></div>
          </div>
          {{else}}
          <div class="list"><div class="empty"><span class="empty-icon">{{template "i-log"}}</span><b>暂无审计日志</b></div></div>
          {{end}}
        </div>
      </section>
    </main>
  </div>
</div>
<dialog id="route-dialog" class="modal" aria-labelledby="route-dialog-title">
  <form method="post" action="/" autocomplete="off">
    <input type="hidden" name="csrf" value="{{.CSRF}}">
    <div class="modal-head">
      <h3 id="route-dialog-title">添加域名映射</h3>
      <button type="button" class="icon-btn" data-close-dialog aria-label="关闭">{{template "i-x"}}</button>
    </div>
    <div class="modal-body">
      <label class="field"><span class="label">名称</span>
        <input id="route-name-input" name="name" placeholder="例如 ESXI、群晖 NAS（可选）" maxlength="64">
      </label>
      <label class="field"><span class="label">目标设备</span>
        <span class="select"><select name="device" id="route-device-select" required>{{range .Devices}}{{if eq .Review ""}}<option value="{{.ID}}">{{.Name}}{{if .Paused}}（已暂停）{{else if .Online}}（在线）{{else}}（离线）{{end}}</option>{{end}}{{end}}</select>{{template "i-chevron"}}</span>
      </label>
      <label class="field"><span class="label">子域名</span>
        <span class="compound"><input id="route-host-input" name="host" placeholder="vm" maxlength="63" required><span class="suffix">.{{.Domain}}</span></span>
      </label>
      <label class="field"><span class="label">内网服务地址</span>
        <span class="compound target-compound"><span class="select scheme-select"><select name="scheme" id="route-scheme" aria-label="协议"><option value="http">http</option><option value="https">https</option><option value="tcp">tcp</option></select>{{template "i-chevron"}}</span><input type="text" name="target" id="route-target" placeholder="192.168.1.10:5000" required></span>
      </label>
    </div>
    <div class="modal-foot">
      <button type="button" class="btn secondary sm" data-close-dialog>取消</button>
      <button class="btn primary sm" name="action" value="route-save">{{template "i-check"}}保存映射</button>
    </div>
  </form>
</dialog>
<dialog id="tcp-connect-dialog" class="modal wide" aria-labelledby="tcp-dialog-title">
  <div class="modal-head">
    <h3 id="tcp-dialog-title">TCP 隧道连接</h3>
    <button type="button" class="icon-btn" data-close-dialog aria-label="关闭">{{template "i-x"}}</button>
  </div>
  <div class="modal-body">
    <div class="kv-list">
      <div class="kv-item"><span>映射域名</span><code id="tcp-dialog-host"></code></div>
      <div class="kv-item"><span>内网目标</span><code id="tcp-dialog-target"></code></div>
      <div class="kv-item"><span>本机连接地址</span><code id="tcp-dialog-local"></code></div>
    </div>
    <pre class="cmd-box"><code id="tcp-dialog-cmd"></code></pre>
  </div>
  <div class="modal-foot">
    <form method="post" action="/" style="margin-right:auto"><input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="host" id="tcp-reset-host"><button class="btn danger sm" name="action" value="route-reset-token">重置令牌</button></form>
    <button type="button" class="btn secondary sm" data-close-dialog>关闭</button>
    <button type="button" class="btn primary sm" id="tcp-copy-btn" data-copy-text="">{{template "i-copy"}}复制命令</button>
  </div>
</dialog>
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
      <div class="kv-item"><span>当前版本</span><code>{{.CurrentVersion}} · {{.CurrentPlatform}}</code></div>
      <div class="kv-item"><span>线上版本</span><code>{{if .UpdateLatestVersion}}{{.UpdateLatestVersion}}{{else}}获取中{{end}}</code></div>
      <div class="kv-item"><span>泛域名后缀</span><code>*.{{.Domain}}</code></div>
      <div class="kv-item"><span>热更新状态</span><strong>{{if .UpdateEnabled}}已启用{{else}}未启用{{end}}</strong></div>
    </div>
    <div class="guide-list" style="margin-top:0">
      <div class="guide-item"><span class="guide-num">1</span><div><b>生成预置客户端</b>前往「客户端打包」选择 OpenWrt 或桌面架构，生成带 Server 地址的包。</div></div>
      <div class="guide-item"><span class="guide-num">2</span><div><b>启动并批准设备</b>客户端运行后自动登记，在此处点击「批准」即可建立 WSS 隧道。</div></div>
      <div class="guide-item"><span class="guide-num">3</span><div><b>绑定子域名映射</b>批准后前往「域名映射」将固定子域名指向内网 HTTP(S) 或 TCP 服务。</div></div>
    </div>
  </div>
  <div class="modal-foot">
    <a class="btn secondary sm" href="#updates" data-close-dialog>{{template "i-sparkles"}}版本更新</a>
    <a class="btn primary sm" href="#packages" data-close-dialog>{{template "i-download"}}生成安装包</a>
  </div>
</dialog>
<dialog id="pipeline-dialog" class="modal wide" aria-labelledby="pipeline-dialog-title">
  <form method="post" action="/" autocomplete="off">
    <input type="hidden" name="csrf" value="{{.CSRF}}">
    <div class="modal-head">
      <h3 id="pipeline-dialog-title">构建流水线设置</h3>
      <button type="button" class="icon-btn" data-close-dialog aria-label="关闭">{{template "i-x"}}</button>
    </div>
    <div class="modal-body">
      <div class="form-cols">
        <label class="field"><span class="label">GitHub 仓库</span><input name="repo" value="{{.BuildRepo}}" placeholder="owner/repository" maxlength="200" required></label>
        <label class="field"><span class="label">构建分支或标签</span><input name="ref" value="{{.BuildRef}}" maxlength="255" required></label>
        <label class="field"><span class="label">GitHub 访问令牌</span><input type="password" name="token" maxlength="512" autocomplete="new-password" {{if .BuildReady}}placeholder="留空保留现有令牌"{{else}}placeholder="需要仓库 Actions 写权限" required{{end}}></label>
        <label class="field"><span class="label">GitHub 加速链接（可选）</span><input name="accelerator" value="{{.BuildAccelerator}}" placeholder="https://gh-proxy.org" maxlength="2048"></label>
      </div>
    </div>
    <div class="modal-foot">
      <button type="button" class="btn secondary sm" data-close-dialog>取消</button>
      <button class="btn primary sm" name="action" value="pipeline-save">保存流水线设置</button>
    </div>
  </form>
</dialog>
<dialog id="restore-dialog" class="modal" aria-labelledby="restore-dialog-title">
  <form method="post" action="/.lanrelay/restore" enctype="multipart/form-data" data-password-form="restore" autocomplete="off">
    <input type="hidden" name="csrf" value="{{.CSRF}}">
    <div class="modal-head">
      <h3 id="restore-dialog-title">导入恢复配置</h3>
      <button type="button" class="icon-btn" data-close-dialog aria-label="关闭">{{template "i-x"}}</button>
    </div>
    <div class="modal-body">
      <div class="callout"><span class="callout-icon">{{template "i-alert"}}</span><div class="callout-body"><strong>将覆盖当前网关配置</strong><span>恢复前会自动留存旧状态备份文件，恢复后会吊销其他会话并同步设备路由。</span></div></div>
      <label class="field"><span class="label">选择备份文件（.json）</span>
        <input class="file-input" type="file" name="backup_file" accept=".json,application/json" required>
      </label>
      <label class="field"><span class="label">当前管理员密码</span>
        <input type="password" data-password-name="current_password" {{if .LegacyPassword}}data-legacy-password{{else}}data-auth-salt="{{.AuthSalt}}" data-auth-nonce="{{.RestoreAuthNonce}}"{{end}} autocomplete="current-password" placeholder="输入当前管理员密码以确认恢复" required>
      </label>
    </div>
    <div class="modal-foot">
      <button type="button" class="btn secondary sm" data-close-dialog>取消</button>
      <button class="btn danger sm">{{template "i-upload"}}确认覆盖恢复</button>
    </div>
  </form>
</dialog>
<script src="{{packageSelectorURL}}" defer></script>
<script src="{{passwordScriptURL}}" defer></script>
</body></html>{{end}}

{{define "package-jobs"}}
        {{range .Builds}}<div class="row" data-build-id="{{.ID}}" {{if .Poll}}data-build-pending{{end}}{{if .Stale}} data-build-stale{{end}}>
          <div class="row-main">
            <span class="avatar accent">{{initial (buildLabel .Version .Target)}}</span>
            <div class="row-text"><b>{{buildLabel .Version .Target}}</b><small>{{.Created.Format "2006-01-02 15:04 UTC"}}</small></div>
          </div>
          <div class="row-side">
            <span class="status {{if eq .Status "可下载"}}online{{else if or (eq .Status "等待流水线") (eq .Status "正在同步") (eq .Status "正在打包") (eq .Status "已排队")}}pending{{else if or (hasPrefix .Status "构建未成功") (hasPrefix .Status "未找到") (hasPrefix .Status "无法连接") (hasPrefix .Status "产物查询")}}danger{{end}}">{{.Status}}</span>
            <div class="row-actions">
              {{if .RunURL}}<a class="btn secondary sm" href="{{.RunURL}}" target="_blank" rel="noopener">{{template "i-external"}}流水线</a>{{end}}
              {{if .DownloadURL}}
              <button type="button" class="btn secondary sm" data-copy-download aria-live="polite">复制链接</button>
              <a class="btn primary sm" data-download-link href="{{.DownloadURL}}" target="_blank" rel="noopener noreferrer">{{template "i-download"}}下载</a>
              {{end}}
              {{if $.CSRF}}<form method="post" action="/"><input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="build" value="{{.ID}}"><button class="icon-btn danger" name="action" value="build-delete" aria-label="移除构建记录" title="移除记录">{{template "i-trash"}}</button></form>{{end}}
            </div>
          </div>
        </div>{{else}}<div class="empty"><span class="empty-icon">{{template "i-box"}}</span><b>暂无打包任务</b><span>配置流水线后，即可生成客户端安装包</span></div>{{end}}
{{end}}
`
