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
        </div>{{else}}<div class="empty"><span class="empty-icon">{{template "i-box"}}</span><b>暂无打包任务</b><span>选择固件系列与架构后点击「生成安装包」即可触发构建。</span></div>{{end}}
{{end}}
`
