package main

const viewsHTML = `
{{define "head"}}<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>TunnelMX</title><style>
:root{color-scheme:light;--canvas:#f5f7fb;--surface:#fff;--ink:#172034;--muted:#5e6a80;--border:#e2e7ef;--blue:#2857db;--blue-bg:#edf2ff;--green:#176345;--amber:#845008;--radius:17px}
*{box-sizing:border-box}body{margin:0;font:14px/1.55 system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;background:var(--canvas);color:var(--ink)}
a{color:var(--blue);text-underline-offset:3px}a:hover{text-decoration-thickness:2px}button,input,select{font:inherit}button,a{touch-action:manipulation}button:focus-visible,a:focus-visible,input:focus-visible,select:focus-visible{outline:3px solid #6f91ff;outline-offset:3px}button{cursor:pointer}button:disabled{cursor:default;opacity:.55}
.brand{display:flex;align-items:center;gap:11px;font-size:16px;font-weight:750;letter-spacing:-.02em;color:var(--ink);text-decoration:none}.mark{display:grid;place-items:center;width:32px;height:32px;border-radius:10px;background:var(--blue);color:white;font-size:15px;font-weight:800;letter-spacing:0}
.top{height:70px;border-bottom:1px solid var(--border);background:var(--surface);display:flex;align-items:center;justify-content:space-between;padding:0 clamp(20px,4vw,56px)}
.layout{display:grid;grid-template-columns:208px minmax(0,1fr);min-height:calc(100vh - 70px)}
nav{background:#f9faff;border-right:1px solid var(--border);padding:29px 15px}.nav-links{position:sticky;top:20px;display:grid;gap:5px}
nav a{display:flex;align-items:center;gap:12px;padding:10px 13px;border-radius:10px;color:var(--muted);font-weight:650;text-decoration:none}nav a:hover,nav a:focus-visible{background:var(--blue-bg);color:var(--blue)}nav i{display:inline-block;width:9px;height:9px;border:1.5px solid currentColor;border-radius:3px}
main{padding:clamp(22px,4vw,56px);min-width:0}.page-heading{display:flex;align-items:end;justify-content:space-between;gap:18px;flex-wrap:wrap;margin-bottom:22px}
h1,h2,p{margin:0}h1{font-size:clamp(27px,3vw,39px);line-height:1.2;letter-spacing:-.055em}h2{font-size:18px;letter-spacing:-.025em}.muted,small{color:var(--muted)}
.summary{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:14px;margin-bottom:23px}.metric{padding:15px 19px;background:var(--surface);border:1px solid var(--border);border-radius:14px}.metric strong{display:block;font-size:26px;line-height:1.35;letter-spacing:-.04em}
section.card{margin:0 0 19px;background:var(--surface);border:1px solid var(--border);border-radius:var(--radius);box-shadow:0 3px 12px #16254607;overflow:hidden;scroll-margin-top:15px}
.card-title{padding:18px 20px;display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap}.card-body{padding:0 20px 18px}
form{margin:0}.fields{display:flex;align-items:end;gap:10px 12px;flex-wrap:wrap}.fields label{display:grid;gap:5px;font-size:12px;font-weight:700;color:var(--muted)}.fields label.grow{flex:1 1 230px}
input,select,.suffix{height:41px;border:1px solid var(--border);border-radius:9px;background:white;color:var(--ink);padding:0 11px;min-width:0}.compound{display:flex;align-items:center}.compound input{border-radius:9px 0 0 9px;width:110px}.suffix{display:flex;align-items:center;border-left:0;border-radius:0 9px 9px 0;background:#f7f9fd;max-width:45vw;overflow:hidden;text-overflow:ellipsis}
.btn{height:41px;display:inline-flex;align-items:center;justify-content:center;padding:0 14px;border:1px solid transparent;border-radius:9px;font-weight:700;white-space:nowrap;text-decoration:none}.primary{background:var(--blue);color:#fff}.primary:hover{background:#2148b8}.secondary{border-color:var(--border);background:#fff;color:var(--ink)}.secondary:hover{background:#f1f4fb}.compact{height:33px;padding:0 10px;font-size:12px}.danger{color:#9b3337}
.list{border-top:1px solid var(--border)}.row{display:flex;align-items:center;justify-content:space-between;gap:10px 18px;padding:12px 20px;border-bottom:1px solid var(--border);flex-wrap:wrap}.row:last-child{border-bottom:0}.row-name{display:grid;min-width:0;overflow-wrap:anywhere;gap:2px}.row-actions{display:flex;align-items:center;gap:7px;flex-wrap:wrap}.row-name b{font-weight:700}.empty{padding:18px 20px;color:var(--muted);font-size:13px}
.status{display:inline-flex;align-items:center;gap:5px;font-size:12px;font-weight:700;border-radius:999px;padding:3px 9px;background:#eef1f6;color:#4e5a71;white-space:nowrap}.status::before{content:"";width:6px;height:6px;border-radius:50%;background:currentColor}.online{background:#e7f7ee;color:var(--green)}.pending{background:#fff4df;color:var(--amber)}
.note{margin-top:9px;font-size:12px}.setup{padding:11px 13px;border-radius:10px;background:#f3f6ff;color:#414f70;overflow-wrap:anywhere}
.login-page{min-height:100vh;display:grid;place-items:center;padding:22px;background:radial-gradient(ellipse at 25% 15%,#dce7ff,transparent 48%),var(--canvas)}.login-box{background:white;border:1px solid var(--border);border-radius:24px;width:min(100%,420px);padding:clamp(21px,5vw,40px);box-shadow:0 24px 80px #243c7217}.login-box h1{margin:25px 0 19px;font-size:29px;overflow-wrap:anywhere}.login-box form{display:grid;gap:9px}.login-box label{font-weight:650;color:var(--muted)}
@media(max-width:760px){.layout{display:block}.top{height:60px}nav{padding:9px 16px;border-right:0;border-bottom:1px solid var(--border)}.nav-links{display:flex;flex-wrap:wrap}nav a{padding:7px 9px}main{padding:19px 14px}.metric{padding:10px}.metric strong{font-size:22px}.summary{gap:8px}.card-title,.card-body,.row,.empty{padding-left:14px;padding-right:14px}}
</style></head>{{end}}
{{define "logo"}}<span class="mark" aria-hidden="true">T</span><span>TunnelMX</span>{{end}}
{{define "login"}}{{template "head"}}<body class="login-page"><div class="login-box"><div class="brand">{{template "logo"}}</div>
<h1>管理员登录</h1><form method="post"><label for="password">管理员密码</label><input id="password" type="password" name="password" autocomplete="current-password" required><button class="btn primary">登录</button></form></div></body></html>{{end}}
{{define "visit"}}{{template "head"}}<body class="login-page"><div class="login-box"><div class="brand">{{template "logo"}}</div>
<h1>{{.Hostname}}</h1><form method="post"><label for="password">访问密码</label><input id="password" type="password" name="password" autocomplete="current-password" required><button class="btn primary">访问服务</button></form></div></body></html>{{end}}
{{define "panel"}}{{template "head"}}<body>
<header class="top"><a class="brand" href="/">{{template "logo"}}</a><form method="post"><input type="hidden" name="csrf" value="{{.CSRF}}"><button class="btn secondary compact" name="action" value="logout">退出登录</button></form></header>
<div class="layout">
<nav aria-label="管理导航"><div class="nav-links"><a href="#devices"><i></i>内网设备</a><a href="#routes"><i></i>域名映射</a><a href="#packages"><i></i>安装包</a><a href="#pipeline"><i></i>流水线设置</a></div></nav>
<main>
<div class="page-heading"><h1>管理后台</h1><span class="muted">*.{{.Domain}}</span></div>
<div class="summary"><div class="metric"><small>在线设备</small><strong>{{.Online}}</strong></div><div class="metric"><small>待审核设备</small><strong>{{.Pending}}</strong></div><div class="metric"><small>域名映射</small><strong>{{len .Routes}}</strong></div></div>
<section class="card" id="devices"><div class="card-title"><h2>内网设备</h2><form method="post"><input type="hidden" name="csrf" value="{{.CSRF}}"><button class="btn secondary compact" name="action" value="refresh-devices">刷新设备</button></form></div>
<div class="card-body"><form method="post" class="fields"><input type="hidden" name="csrf" value="{{.CSRF}}"><label>手动接入<input name="name" placeholder="设备名称" maxlength="100" required></label><button class="btn secondary" name="action" value="device-add">创建设备并下载配置</button></form></div>
<div class="list">{{range .Devices}}<div class="row"><div class="row-name"><b>{{.Name}}</b><small>{{.ID}}</small></div><div class="row-actions">
{{if eq .Review "pending"}}<span class="status pending">待审核</span>{{else if eq .Review "rejected"}}<span class="status">已拒绝或吊销</span>{{else if .Online}}<span class="status online">在线</span>{{else}}<span class="status">离线</span>{{end}}
{{if ne .Review "rejected"}}<form class="row-actions" method="post"><input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="device" value="{{.ID}}">
{{if eq .Review "pending"}}<button class="btn primary compact" name="action" value="device-approve">批准</button><button class="btn secondary compact danger" name="action" value="device-reject">拒绝</button>
{{else}}<button class="btn secondary compact danger" name="action" value="device-delete">吊销</button>{{end}}</form>{{end}}</div></div>
{{else}}<p class="empty">暂无设备</p>{{end}}</div></section>
<section class="card" id="routes"><div class="card-title"><h2>域名映射</h2></div>
{{if .Approved}}<div class="card-body"><form method="post" class="fields"><input type="hidden" name="csrf" value="{{.CSRF}}">
<label>子域名<span class="compound"><input name="host" placeholder="nas" maxlength="63" required><span class="suffix">.{{.Domain}}</span></span></label>
<label>设备<select name="device" required>{{range .Devices}}{{if eq .Review ""}}<option value="{{.ID}}">{{.Name}}</option>{{end}}{{end}}</select></label>
<label class="grow">内网服务地址<input type="url" name="target" placeholder="http://192.168.1.10:5000" required></label><button class="btn primary" name="action" value="route-save">保存映射</button></form></div>{{end}}
<div class="list">{{range .Routes}}<div class="row"><div class="row-name"><b><a href="https://{{.Hostname}}">{{.Hostname}}</a></b><small>{{.Device}} · {{.Target}}</small></div>
<form method="post"><input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="host" value="{{.Hostname}}"><button class="btn secondary compact danger" name="action" value="route-delete">删除映射</button></form></div>{{else}}<p class="empty">{{if .Approved}}暂无映射{{else}}设备获批后可以添加映射。{{end}}</p>{{end}}</div></section>
<section class="card" id="packages"><div class="card-title"><h2>客户端安装包</h2><form method="post"><input type="hidden" name="csrf" value="{{.CSRF}}"><button class="btn secondary compact" name="action" value="refresh-packages">刷新状态</button></form></div>
<div class="card-body">{{if .BuildReady}}<form class="fields" method="post" action="/.lanrelay/build">
<input type="hidden" name="csrf" value="{{.CSRF}}"><label>固件系列<select name="version"><option>24.10</option><option>25.12</option></select></label>
<label>设备目标<select name="target">{{range packageTargets "openwrt"}}<option value="{{.ID}}">{{.Label}}</option>{{end}}</select></label><button class="btn primary">生成 OpenWrt 包</button></form>
<form class="fields" method="post" action="/.lanrelay/build" style="margin-top:14px">
<input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="version" value="desktop">
<label>系统和架构<select name="target">{{range packageTargets "desktop"}}<option value="{{.ID}}">{{.Label}}</option>{{end}}</select></label>
<button class="btn primary">生成客户端 ZIP</button></form>
<p class="muted note">安装包预置 Server 地址。设备安装后自动登记，批准后方可转发。</p>
{{else}}<p class="setup">GitHub Actions 尚未配置。<a href="#pipeline">配置流水线</a>后即可生成安装包。</p>{{end}}</div>
<div class="list">{{range .Builds}}<div class="row"><div class="row-name"><b>{{buildLabel .Version .Target}}</b><small>{{.Created.Format "2006-01-02 15:04 UTC"}} · {{.Status}}</small></div>
<div class="row-actions">{{if .RunURL}}<a class="btn secondary compact" href="{{.RunURL}}">流水线</a>{{end}}{{if .Download}}<a class="btn primary compact" href="/.lanrelay/build?id={{.ID}}">下载安装包</a>{{end}}</div></div>
{{else}}<p class="empty">暂无打包任务</p>{{end}}</div></section>
<section class="card" id="pipeline"><div class="card-title"><h2>流水线设置</h2>{{if .BuildReady}}<span class="status online">已保存配置</span>{{else}}<span class="status">未配置</span>{{end}}</div>
<div class="card-body"><form method="post" class="fields" autocomplete="off"><input type="hidden" name="csrf" value="{{.CSRF}}">
<label class="grow">GitHub 仓库<input name="repo" value="{{.BuildRepo}}" placeholder="owner/repository" maxlength="200" required></label>
<label>构建分支或标签<input name="ref" value="{{.BuildRef}}" maxlength="255" required></label>
<label class="grow">GitHub 访问令牌<input type="password" name="token" maxlength="512" autocomplete="new-password" {{if .BuildReady}}placeholder="留空保留现有令牌"{{else}}placeholder="需要仓库 Actions 写权限" required{{end}}></label>
<button class="btn primary" name="action" value="pipeline-save">保存设置</button></form>
<p class="muted note">仓库默认分支需要包含 <code>.github/workflows/package-openwrt.yml</code>。</p></div></section>
</main></div></body></html>{{end}}
`
