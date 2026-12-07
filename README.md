# TunnelMX

独立部署的 HTTP / HTTPS 内网穿透服务。内网 Agent 从软路由、NAS 或电脑出站连接公网节点。访客在控制台域名完成认证后，通过固定 HTTPS 子域名访问内网服务。

## 首次部署 Server

在状态文件所在目录启动 Server。状态文件不存在时，打开监听地址会进入初始化向导。

```sh
go build -o lanrelay .
./lanrelay serve -state lanrelay.json
```

默认可在 Server 本机打开 `http://127.0.0.1:8080/`。如果通过 SSH 管理 VPS，可以用 `ssh -L 8080:127.0.0.1:8080 user@vps` 将该入口转到本机浏览器。

初始化与登录应使用 HTTPS 或本机回环地址。浏览器在登录和验证当前密码时通过 Web Crypto 计算 PBKDF2-HMAC-SHA256 与一次性随机挑战码的 HMAC 证明，在初始化和修改新密码时仅发送 SHA-256 摘要，全程不传输明文密码，也不接受静态摘要重放登录。服务端以带随机盐的 PBKDF2-HMAC-SHA256 存储密码验证值，旧 bcrypt 密码首次验证成功后自动迁移。

在向导中填入后台域名、泛域名后缀及管理员密码和访客密码。两处可填写同一个域名，例如后台用 `tunnel.example.com`，映射用 `*.tunnel.example.com`。完成后 Server 立即启用后台，向导关闭。首次配置可通过本机或 SSH 转发完成。应用启动时会继续读取已有状态文件。

在 DNS 服务商把后台域名和 `*.tunnel.example.com` 指向公网入口，再配置覆盖两个名称的 HTTPS 证书。可以在现有 HTTPS 网关保留原始 Host 转发到默认的 `127.0.0.1:8080`，同时支持 WebSocket Upgrade 和长连接。也可以让 Server 直接处理 TLS：

```sh
./lanrelay serve -state lanrelay.json -listen :443 -cert /path/fullchain.pem -key /path/privkey.pem
```

自动化部署可继续使用 CLI。先通过环境变量 `LANRELAY_ADMIN_PASSWORD` 和 `LANRELAY_VIEWER_PASSWORD` 提供密码，再执行：

```sh
./lanrelay init -state lanrelay.json -admin panel.example.com -domain tunnel.example.com
```

## 修改密码

登录后台，打开 **修改密码**，选择管理员或访客密码，填写当前管理员密码和两遍新密码。保存后，本浏览器的管理员会话会更新，其他管理员会话和访客会话需要重新登录。

## 访客认证

后台的 **访客认证** 可以分别启停访客密码、QQ、微信扫码、GitHub、Google、Microsoft 和 Discord。现有实例保留密码登录，第三方登录默认关闭。至少保留一种登录方式。

1. 在对应平台创建网站应用或 Web OAuth 应用。在平台登记后台展示的完整 HTTPS 回调地址，例如 `https://panel.example.com/.lanrelay/oauth/github/callback`。
2. 在 TunnelMX 填写应用 ID 和密钥，勾选启用并保存。密钥写入权限为 0600 的 Server 状态文件，后台不回显。更换应用 ID 后需为新应用提供密钥。
3. 访客从映射域名进入登录页。第一次用第三方账号授权后会看到访客编号。管理员在 **访客账号** 核对编号并批准。访客重新登录后即可访问。撤销会使该账号的现有浏览器会话失效。

同一 Server 下的映射共享启用方式与访客账号审批。微信需要已获批的网站扫码登录能力。Microsoft 应用需要匹配 `common` 入口的账号类型。正式验收需用真实应用凭据和平台认可的公网回调域名。

## 接入设备

1. OpenWrt 在后台的 **安装包** 区域生成并安装预置 Server 地址的包。Windows、macOS 和 Linux 可用下面的命令启动预编译客户端。
2. 客户端启动后自动登记。在后台 **内网设备** 核对设备并批准。
3. 在后台添加映射，例如子域名 `nas` 指向该设备能访问的 `http://192.168.1.10:5000`。
4. 用外网浏览器打开 `https://nas.tunnel.example.com`，输入访客密码后进入内网页面。

桌面端首次启动时，用以下内容创建 `bootstrap.json`：

```json
{"server":"https://panel.example.com"}
```

```sh
./lanrelay-linux-amd64 agent -config agent.json -bootstrap bootstrap.json
```

```powershell
.\lanrelay-windows-amd64.exe agent -config agent.json -bootstrap bootstrap.json
```

客户端首次运行会生成包含设备身份的 `agent.json`。执行 `./scripts/build.sh` 可产出 Windows amd64 / arm64、macOS Intel / Apple Silicon，以及 Linux amd64 / arm64 / ARMv7 / MIPS / MIPSLE 二进制。

## 首版范围

- 单公网节点、单管理员和一个共享访客密码。访客通过认证后，每个映射域名有自己的浏览器会话。删除或改绑映射会立即让该映射的旧会话无法发起新请求。
- 内网目标必须是私有 IP 或回环 IP 的 HTTP(S) 源站。内网 HTTPS 后端允许自签名证书，转发会校验配置的内网地址，部署者需信任公网 Server，因为它决定 Agent 连接的目标。
- 一个 WSS 连接复用多条流。心跳间隔 15 秒。Agent 断线后使用带随机抖动的指数退避重连，退避上限 30 秒。设备离线时，已认证访问返回 503。连接恢复后，原域名可发起新请求。
- 状态文件使用单进程写入。浏览器登录态（管理员与访客）有效期 3 天，以会话摘要形式持久化保存，重启服务无需重新认证（退出登录、修改密码或撤销访客后立即失效）；设备凭据和映射从状态文件恢复。当前版本面向自托管，公网部署时可在外层网关为登录入口增加请求速率限制。
- 支持 HTTP(S) 与 WebSocket 转发。对有 Host、Origin 或可信代理限制的 NAS 应用，需按应用要求配置外部域名或可信代理。

运行 `go test -race ./...` 验证管理操作、访客授权、代理、WebSocket 转发和重连。

## 从后台生成带 Server 地址的 OpenWrt 安装包

把项目源码及 `.github/workflows/package-openwrt.yml` 放到自己的 GitHub 仓库。工作流文件需要存在于默认分支。启用 GitHub Actions，在管理后台 **流水线设置** 填写仓库、分支或标签及具有仓库 Actions 写权限的访问令牌。保存后立即生效，令牌不会回显。更新同一仓库的分支时可以留空令牌。令牌保存在权限为 0600 的 Server 状态文件中。

也可通过 Server 的进程环境提供默认配置。后台保存的设置优先于环境变量。

| 环境变量 | 值 |
| --- | --- |
| `LANRELAY_GITHUB_REPO` | `owner/repository` |
| `LANRELAY_GITHUB_REF` | 要构建的分支或标签，默认 `main` |
| `LANRELAY_GITHUB_TOKEN` | 对该仓库具有 Actions 写权限的细粒度访问令牌 |

配置生效后，打开 **客户端安装包**。OpenWrt 24.10 生成 IPK，25.12 生成 APK，按软路由显示的固件目标选择。Windows、macOS 和 Linux 选择系统及架构后下载 ZIP，解压后运行 `start.cmd` 或 `./start.sh` 即可登记。包内带当前 Server 地址。构建成功后，点「下载」直接获取安装包，或点「复制链接」复制下载地址。GitHub 产物保留七天，私有仓库要求浏览器已登录有访问权限的 GitHub 账号。

可在「流水线设置」填写 GitHub 加速链接，例如 `https://proxy.example/{url}`。路径中的 `{url}` 直接替换为 GitHub 产物地址，查询参数中的 `{url}`（例如 `?url={url}`）则使用 URL 编码，「下载」和「复制链接」都会使用加速地址。加速服务需支持 GitHub Actions 产物及该仓库的访问权限。留空即使用 GitHub 原始下载地址。

工作流按源码和 CPU 架构缓存编译好的静态 Agent，只在没有匹配缓存时编译。OpenWrt 打包始终在 GitHub runner 使用 OpenWrt SDK 完成。公网 Server 只向 GitHub 传当前 HTTPS 管理域名、固件系列、设备目标和任务 ID，工作流直接上传单个 `.ipk`、`.apk` 或桌面端 `.zip` 产物，后台提供对应下载链接。

OpenWrt 客户端可在离线环境安装。客户端优先使用系统信任库，系统没有根证书时使用随二进制分发的 [Mozilla 根证书快照](https://curl.se/docs/caextract.html)（MPL-2.0）。

预置地址的包安装后由 OpenWrt 的包管理器启动 `procd` 服务。Agent 首次运行生成设备 ID 和随机凭据，保存在本机的 `/etc/lanrelay/agent.json`。用户无需处理该文件。Server 保存凭据摘要，后台显示「待审核」。批准后 Agent 会建立隧道，管理员可为其配置映射。拒绝或吊销后，该设备身份无法建隧道。需要重新登记时，在软路由停止服务、移走旧设备配置，再启动服务。重新绑定到不同 Server 时，应先安装带新地址的包，再清除旧设备配置。

本地可使用与 CI 相同的脚本生成带地址的包：

```sh
LANRELAY_PACKAGE_SERVER=https://panel.example.com \
LANRELAY_PACKAGE_VERSION=25.12 LANRELAY_PACKAGE_TARGET=x86-64 \
./scripts/package-container.sh ./dist/lanrelay-linux-amd64 ./package-output
```

本地示例需要 Docker 和 Python 3。部分 OpenWrt 25.12 的 LuCI 版本会拒绝未经设备信任的第三方 APK。网页安装取决于设备信任的签名和 LuCI 版本。手动安装可用 `apk add --allow-untrusted ./package-output/TunnelMX-x86-64.apk` 安装。保持 Server HTTPS 证书对路由器可信。

[LuCI 本地 APK 上传问题](https://github.com/openwrt/luci/issues/8482)

## 全平台热更新与三仓隔离架构

支持 Linux、macOS、Windows 与 OpenWrt Agent 及 Server 自身的安全热更新，源码、发版产物与私有打包流水线相互独立：

1. **源码仓（Public：`mxisc/TunnelMX`）**：仅托管开源代码与文档，源码标签发版不会自动触发二进制或安装包发版。
2. **发版仓（Public：`mxisc/TunnelMX-Releases`）**：保存一次 `UPDATE_SIGNING_KEY`（Ed25519 私钥，对应公钥已内置于 `version.go`），在 Actions 中手动触发 `Release` 工作流即可编译全平台二进制并签名生成 `signed-manifest.json`。管理后台热更新固定指向 `https://github.com/mxisc/TunnelMX-Releases/releases/latest/download/signed-manifest.json`，无需自建静态服务器。
3. **私有打包仓（Private，例如 `mxisc/TunnelMX-Builder`）**：在管理后台 **流水线设置** 指向独立的私有仓库运行 `package-openwrt.yml`（拉取公开源码仓构建），使包含个人后台地址的定制安装包和构建日志保持私有。
