# TunnelMX

独立部署的 HTTP / HTTPS 内网穿透服务。内网 Agent 从软路由、NAS 或电脑出站连接公网节点。访客在控制台域名完成认证后，通过固定 HTTPS 子域名访问内网服务。

## 服务端初始化

需要 Go 1.23 或更新版本、公网节点、可管理的 DNS 和 TLS 证书。

1. 将控制台域名（例如 `panel.example.com`）和泛域名（例如 `*.tunnel.example.com`）解析到公网节点。
2. 申请覆盖控制台域名与泛域名的证书。可以使用证书服务，也可以用 DNS-01 完成泛域名验证。
3. 通过环境变量 `LANRELAY_ADMIN_PASSWORD` 和 `LANRELAY_VIEWER_PASSWORD` 提供两个独立密码。每个密码需为 12–72 字节。初始化会把密码哈希与域名写入状态文件。
4. 编译、初始化并启动。

```sh
go build -o lanrelay .
./lanrelay init -state lanrelay.json -admin panel.example.com -domain tunnel.example.com
./lanrelay serve -state lanrelay.json -listen :443 -cert /path/fullchain.pem -key /path/privkey.pem
```

也可以用已有 HTTPS 网关，把这两个域名转给默认的 `127.0.0.1:8080`。保留原始 Host，支持 WebSocket Upgrade 和长连接，并避免记录管理端授权回调的查询参数。明文监听仅接受回环地址。初始化配置控制台域名和泛域名后缀。日常新增、更换或移除服务域名直接在后台操作，泛解析一次配置即可。

## 接入设备

1. 登录 `https://panel.example.com`，创建设备并下载 `agent.json`。配置包含该设备的密钥，只在创建时下载。
2. 在能访问内网服务的设备上运行 Agent，妥善保护配置文件。
3. 后台添加映射，例如子域名 `nas` 指向该设备能访问的 `http://192.168.1.10:5000`。
4. 用外网浏览器打开 `https://nas.tunnel.example.com`，输入访客密码后进入内网页面。

```sh
./lanrelay-linux-amd64 agent -config /path/agent.json
```

```powershell
.\lanrelay-windows-amd64.exe agent -config .\agent.json
```

执行 `./scripts/build.sh` 可产出 Windows amd64 / arm64、macOS Intel / Apple Silicon，以及 Linux amd64 / arm64 / ARMv7 / MIPS / MIPSLE 二进制。桌面端通过命令行运行。

### OpenWrt

在 Linux 构建机上准备与固件版本、架构匹配的 OpenWrt SDK，并先运行 SDK 的 `make defconfig`。脚本会用对应 SDK 输出包。24.10 对应 `.ipk`，25.12 起对应 `.apk`。以 x86-64 为例：

```sh
./scripts/openwrt-package.sh /path/to/openwrt-sdk amd64
```

老版固件可用 `opkg install ./lanrelay_*.ipk`，apk 固件可用 `apk add --allow-untrusted ./lanrelay-*.apk` 安装自己构建的本地包。包内带 `procd` 服务。把后台下载的文件传到软路由后运行：

```sh
cp agent.json /etc/lanrelay/agent.json
chmod 600 /etc/lanrelay/agent.json
/etc/init.d/lanrelay enable
/etc/init.d/lanrelay restart
logread -e lanrelay
```

也可以直接使用对应 Linux 二进制。32 位 ARM 默认 ARMv7。目标板需要 ARMv5 或 ARMv6 时，打包前设置对应的 `GOARM`。MIPS 检查 CPU 字节序。

[OpenWrt 25.12 发布说明](https://lists.openwrt.org/pipermail/openwrt-announce/2026-March/000081.html)

## 首版范围

- 单公网节点、单管理员和一个共享访客密码。访客通过认证后，每个映射域名有自己的浏览器会话。删除或改绑映射会立即让该映射的旧会话无法发起新请求。
- 内网目标必须是私有 IP 或回环 IP 的 HTTP(S) 源站。HTTPS 后端证书必须受服务端信任，并匹配该 IP。会校验配置的内网地址，部署者需信任公网 Server，因为它决定 Agent 连接的目标。
- 一个 WSS 连接复用多条流。心跳间隔 15 秒。Agent 断线后使用带随机抖动的指数退避重连，退避上限 30 秒。设备离线时，已认证访问返回 503。连接恢复后，原域名可发起新请求。
- 状态文件使用单进程写入。重启服务会清除浏览器会话，设备凭据和映射从状态文件恢复。当前版本面向自托管，公网部署时可在外层网关为登录入口增加请求速率限制。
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

配置生效后，打开 **客户端安装包**。OpenWrt 24.10 生成 IPK，25.12 生成 APK，按软路由显示的固件目标选择。Windows、macOS 和 Linux 选择系统及架构后下载 ZIP，解压后运行 `start.cmd` 或 `./start.sh` 即可登记。包内带当前 Server 地址。发起后点「刷新状态」，构建成功后可直接下载安装包，产物保留七天。

工作流按源码和 CPU 架构缓存编译好的静态 Agent，只在没有匹配缓存时编译。打包始终在 GitHub runner 使用 OpenWrt SDK 完成。公网 Server 只向 GitHub 传当前 HTTPS 管理域名、固件系列、设备目标和任务 ID，后台下载时从对应的 ZIP 提取单个安装包。

预置地址的包安装后由 OpenWrt 的包管理器启动 `procd` 服务。Agent 首次运行生成设备 ID 和随机凭据，保存在本机的 `/etc/lanrelay/agent.json`。用户无需处理该文件。Server 保存凭据摘要，后台显示「待审核」。批准后 Agent 会建立隧道，管理员可为其配置映射。拒绝或吊销后，该设备身份无法建隧道。需要重新登记时，在软路由停止服务、移走旧设备配置，再启动服务。重新绑定到不同 Server 时，应先安装带新地址的包，再清除旧设备配置。

本地可使用与 CI 相同的脚本生成带地址的包：

```sh
LANRELAY_PACKAGE_SERVER=https://panel.example.com \
LANRELAY_PACKAGE_VERSION=25.12 LANRELAY_PACKAGE_TARGET=x86-64 \
./scripts/package-container.sh ./dist/lanrelay-linux-amd64 ./package-output
```

本地示例需要 Docker 和 Python 3。部分 OpenWrt 25.12 的 LuCI 版本会拒绝未经设备信任的第三方 APK。网页安装取决于设备信任的签名和 LuCI 版本。手动安装可用 `apk add --allow-untrusted ./package-output/lanrelay-openwrt-25.12-x86-64.apk` 安装。保持 Server HTTPS 证书对路由器可信。

[LuCI 本地 APK 上传问题](https://github.com/openwrt/luci/issues/8482)
