# TunnelMX

**自托管 4/7 层内网穿透网关、多端客户端与访客权限控制一体化 Web 面板**

`Go 1.23+` · `CGO_ENABLED=0 单二进制` · `HTTP / HTTPS / TCP over WSS` · `yamux 多路复用` · `OpenWrt & 桌面端`

[核心特性](#核心特性) · [技术栈](#技术栈) · [目录结构](#目录结构) · [生产部署](#生产部署) · [客户端使用](#客户端使用) · [安全与更新](#安全与更新)

TunnelMX 基于单二进制 Go 服务与内嵌 Web 控制面构建，无需外部数据库，将设备审批、4/7 层穿透映射、访客认证、纯访问端 4 层客户端与在线热更新整合在一个轻量网关中。

## 核心特性

### 4/7 层统一穿透

- 支持 `HTTP` / `HTTPS` / `WebSocket`（7 层）与通用 `TCP`（4 层）内网服务映射
- 隧道流量统一经 `443 / WSS` 与 `yamux` 多路复用传输，无需额外公网端口，兼容 7 层反向代理与 CDN
- 支持单设备在线状态、暂停/恢复穿透，修改或删除映射时实时切断活跃连接

### 纯访问端 4 层客户端（`client`）

- 与被访问端共用同一二进制，`client` 模式**不建立反向隧道**，仅作访问端不暴露本机
- 内嵌本地回环 Web 界面（默认 `127.0.0.1:17890`），输入映射域名后向面板探测类型，仅 4 层隧道显示「连接 / 断开」按钮
- 复用面板访客密码、第三方 OAuth 或管理员密码统一认证，亦兼容无界面 `tcp` 命令行模式

### 访客认证与权限

- 支持访客密码及 `QQ`、`微信扫码`、`GitHub`、`Google`、`Microsoft`、`Discord` OAuth 登录
- 第三方新访客需管理员审批，支持随时吊销并立即失效；7 层按域名隔离会话并持久化 3 天

### 多端分发与运维安全

- 支持 OpenWrt（`24.10` IPK / `25.12` APK）与 Windows / macOS / Linux 全架构构建，内置 Mozilla 根证书快照
- 登录采用 `PBKDF2-HMAC-SHA256` 挑战证明，内置防爆破封禁、审计日志与 Ed25519 签名热更新

## 技术栈

- **后端与客户端**：Go `1.23+`（`CGO_ENABLED=0` 零 CGO）
- **隧道传输**：`coder/websocket`、`hashicorp/yamux`、`golang.org/x/crypto`
- **前端界面**：内嵌服务端模板与原生 CSS / JS（支持深浅色主题与 PJAX）
- **状态存储**：单文件 JSON（权限 `0600`，原子写入）

## 目录结构

```text
main.go                  CLI 入口（init / serve / agent / client / tcp / version）
gateway.go / agent.go    公网网关、7 层反代与内网 Agent 反向隧道
tcp_tunnel.go            4 层 TCP-over-WSS 转发、域名探测与客户端认证
client_ui.go             纯访问端 4 层客户端内嵌本地 Web 界面
panel.go / views.go      管理后台逻辑与内嵌前端资源（含 style / pjax / script）
password.go / bruteforce.go / audit.go  认证加密、防爆破与审计日志
guest_oauth.go / oauth_providers.go     第三方 OAuth 与访客审批
updater.go / builds.go   签名热更新与 GitHub Actions 打包调度
certs/                   内置 Mozilla 根证书快照
packaging/openwrt/       OpenWrt 服务脚本与 LuCI 状态视图
scripts/                 全平台编译与打包脚本
```

## 生产部署

### 1. 构建二进制

```bash
go build -o lanrelay .
# 或交叉编译全平台静态二进制至 dist/
./scripts/build.sh
```

### 2. 启动与初始化

```bash
./lanrelay serve -state lanrelay.json
```

默认监听 `127.0.0.1:8080`。首次启动打开 Web 界面即可通过初始化向导配置管理域名、泛域名后缀与管理员/访客密码（无界面环境可用 `LANRELAY_ADMIN_PASSWORD` / `LANRELAY_VIEWER_PASSWORD` 配合 `./lanrelay init` 完成）。

### 3. 配置 HTTPS 反向代理

将后台域名与泛域名 `*.tunnel.example.com` 指向公网入口并配置对应证书，由 Nginx / Caddy 保留原始 `Host` 并透传 WebSocket：

```nginx
proxy_http_version 1.1;
proxy_set_header Host $host;
proxy_set_header Upgrade $http_upgrade;
proxy_set_header Connection $connection_upgrade;
proxy_pass http://127.0.0.1:8080;
```

也可直接由 Server 终止 TLS：

```bash
./lanrelay serve -state lanrelay.json -listen :443 -cert /path/fullchain.pem -key /path/privkey.pem
```

## 客户端使用

### 1. 被访问端（`agent`）

- **OpenWrt / 桌面预置包**：可在后台 **客户端打包** 通过 GitHub Actions 工作流（`.github/workflows/package-openwrt.yml`，环境变量支持 `LANRELAY_GITHUB_REPO` / `LANRELAY_GITHUB_REF` / `LANRELAY_GITHUB_TOKEN`）生成预置服务端地址的安装包；OpenWrt 安装即自动运行，桌面端解压后执行 `start.sh` / `start.cmd`。
- **手动启动**：创建 `bootstrap.json`（`{"server":"https://panel.example.com"}`）后执行：

```bash
./lanrelay agent -config agent.json -bootstrap bootstrap.json
```

设备首次启动会自动登记，在后台批准后即可为其添加 7 层（`http` / `https`）或 4 层（`tcp`）映射。

### 2. 纯访问端 4 层客户端（`client`）

访问端设备运行 `client` 子命令（或桌面包中的 `client.sh` / `client.cmd`），不建立任何入站反向隧道：

```bash
./lanrelay client
```

浏览器打开本地界面后输入目标映射域名，完成面板访客或管理员认证即可探测路由类型；仅确认是 4 层 TCP 映射时显示 **连接 / 断开** 按钮，按需启停本机 `127.0.0.1:<端口>` 转发。无界面环境仍兼容单路由令牌直连：

```bash
./lanrelay tcp -url https://rdp.tunnel.example.com -listen 127.0.0.1:13389 -token <64位令牌>
```

## 安全与更新

- 明文 HTTP 与本地客户端界面仅允许监听回环地址，公网入口需经 HTTPS 暴露；套用 CDN 时应关闭缓存并开启 WebSocket 透传
- 穿透目标仅限私有或回环 IP，纯访问端 `client` 零入站暴露
- 支持基于 Ed25519 签名校验的 Agent 与 Server 在线热更新，可在管理后台检查并推送更新
