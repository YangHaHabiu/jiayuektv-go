# 家悦K歌

家悦K歌是一套面向家庭和小包房的点歌系统。一台电脑或 NAS 保存曲库并运行服务端，电视负责播放，手机和平板可以扫码点歌、管理队列和发送互动效果。

| 入口 | 用途 |
| --- | --- |
| `/tv/` | 电视或投影大屏播放，支持切歌、原唱／伴唱切换和播放队列 |
| `/pad/` | 平板点歌台，支持浏览曲库、点歌和管理队列 |
| `/m/` | 手机点歌，支持扫码、拼音搜索、歌手分类和氛围互动 |
| `/admin/` | 管理曲库、访问密码、语种、风格和房间 |

本 fork 增加了安卓 TV 和网页版的客户端访问密码，并修复了网页脚本注入、管理员登录限速及 HTTPS 管理会话的 Cookie 设置。

## 快速开始

### 下载发布文件

到 [本仓库 Releases](https://github.com/YangHaHabiu/jiayuektv-go/releases) 下载所需文件，服务端和安卓客户端可以分别下载。

| 文件 | 用途 |
| --- | --- |
| `web.zip` | 服务端网页资源，解压后得到 `web/` |
| `ktv-server.exe`、`start.bat` | Windows x64 服务端和启动脚本 |
| `ktv-server-linux-amd64`、`ktv-server-linux-386`、`ktv-server-linux-arm64`、`ktv-server-linux-armv7`、`start.sh` | Linux 服务端和启动脚本，按设备架构选择一个服务端文件 |
| `jiayuektv-1.1.7.apk` | 安卓 TV 客户端（ARM64 / ARMv7），支持客户端访问密码 |

新建一个安装目录，把服务端文件、对应的启动脚本和解压出的 `web/` 放在同一层。下文以安装目录名 `build/` 为例。仅克隆 Git 仓库时，可以[从源码编译](#从源码编译)或使用 [Docker 部署](#docker-部署)。

### 1. 准备播放器组件和曲库

- 在 **Windows** 上准备 `ffmpeg.exe` 和 `ffprobe.exe`，把它们放在 `build/` 内，与 `start.bat` 同一层。系统已能通过 `PATH` 找到它们时，可以跳过这一步。
- 在 **Linux** 上安装发行版的 `ffmpeg` 软件包，并确认终端能运行 `ffmpeg -version` 和 `ffprobe -version`。例如 Ubuntu 或 Debian 可执行 `sudo apt install ffmpeg`。
- 在 `build/` 里新建 `mv/` 文件夹，放入几首本地 MV（如 MP4 或 MKV）。可用 `周杰伦 - 晴天.mp4` 这样的文件名，多个歌手用 `&` 分隔。

### 2. 启动服务端

| 系统 | 操作 |
| --- | --- |
| Windows | 打开 `build/`，双击 `start.bat` |
| Linux | 打开终端，进入复制后的 `build/` 目录，运行 `sh ./start.sh`。脚本会自动选择适合系统架构的服务端 |

保持启动窗口打开。想停止服务时，回到窗口按 `Ctrl+C`。下次使用时运行同一个脚本。

### 3. 设置后台并扫描曲库

1. 在运行服务端的电脑上打开[管理后台](http://localhost:8086/admin/)。
2. 首次使用按提示创建管理员密码，以后用这个密码登录。已有安装请用原密码，部署时也可以通过 `ADMIN_PASSWORD` 初始化。
3. 在「曲库管理 → 曲库来源」确认并启用曲库，点击「扫描曲库」。扫完就可以点歌。

### 4. 用电视播放、手机点歌

手机、电视和平板与服务器连到同一个局域网。在服务器上查看局域网 IP，例如 Windows 可在终端运行 `ipconfig`，找到正在使用的网卡的 IPv4 地址。假设服务器地址为 `192.168.1.10`，电视访问 `http://192.168.1.10:8086/tv/`，手机扫电视上的二维码点歌，也可打开 `http://192.168.1.10:8086/m/`。安卓电视也可以单独下载 `jiayuektv-1.1.7.apk` 安装，再到应用设置填写 `192.168.1.10:8086`。

歌曲和歌手头像可分别放在 `mv/` 和 `singer/`（头像文件名用 `歌手名.jpg`）。后台设置与播放记录保存在首次启动后生成的 `data/`。换机器时，把整个目录一起复制，就能一起带走曲库和已有数据。

如果后台打不开，先确认启动窗口还在运行。默认端口 `8086` 已被占用时，可改用 `8087`。Windows 在 PowerShell 中设置 `$env:PORT = '8087'` 后运行 `.\start.bat`，Linux 运行 `PORT=8087 sh ./start.sh`，浏览器也改用 `8087`。只有其他设备打不开时，确认它们与服务器在同一局域网，并检查防火墙是否允许内网访问该端口。

## Docker 部署

### 从腾讯云拉取镜像

适用于 Windows Docker Desktop（Linux 容器模式）、Linux、飞牛等支持 Docker Compose 的 NAS。镜像同时支持 `linux/amd64` 和 `linux/arm64`，Docker 会自动选择当前设备的版本。 仓库支持匿名拉取。

新建一个目录，把下方内容保存为 `compose.yaml`。运行时，数据库写入 `data/`，本地歌曲放到 `mv/`，歌手头像放到 `singer/`。

```yaml
services:
  jiayue-ktv:
    image: ccr.ccs.tencentyun.com/yanghaha/jiayuektv-go:v2
    restart: unless-stopped
    ports:
      - "8086:8080"
    environment:
      TZ: Asia/Shanghai
      LANG: C.UTF-8
    volumes:
      - ./data:/data
      - ./mv:/mv/library
      - ./singer:/singer
      # - ./mv-net:/mv-net/library
```

在 `compose.yaml` 所在目录打开终端，依次运行。NAS 的 Docker 管理界面也可以粘贴同一份 Compose 配置。

```sh
docker compose pull
docker compose up -d
```

本机打开 [http://localhost:8086/admin/](http://localhost:8086/admin/)，按[快速开始](#快速开始)设置管理员密码、启用曲库并扫描。从其他设备访问时，把 `localhost` 换成服务器的局域网 IP。`8086` 被占用时，修改 `8086:8080` 左侧的宿主机端口。

已有部署沿用现有 Compose 项目和数据挂载，备份 `data/` 后更新镜像地址并重建服务。Linux 宿主机有可用的 VAAPI 渲染节点时，可给服务添加 `devices:`，把 `/dev/dri` 映射到容器的 `/dev/dri`。

### 从源码构建

克隆或下载本仓库源码，把上方 YAML 保存为 `compose.local.yaml`，与 [Dockerfile](Dockerfile) 放在同一目录。将示例的 `image: ...` 一行替换为 `build: .`，然后运行。

```sh
docker compose -f compose.local.yaml up -d --build
```

已有预编译 Linux 服务端时，也可使用 [Dockerfile.single](Dockerfile.single)。用 `SERVER_BINARY` 指定构建上下文中的文件，二进制须与目标镜像架构一致。

```sh
docker build -f Dockerfile.single --build-arg SERVER_BINARY=build/ktv-server-linux-amd64 -t jiayuektv-fork:local .
```

飞牛 FPK、群晖 SPK 和威联通 QPKG 等上游安装包仍可在[上游 Releases](https://github.com/chuanwen168/jiayuektv-go/releases)查看。

## 从源码编译

| 平台 | 本地构建文件 | Go 目标 |
| --- | --- | --- |
| Windows 64 位 | `ktv-server.exe` | `windows/amd64` |
| Linux x86 64 位 | `ktv-server-linux-amd64` | `linux/amd64` |
| Linux x86 32 位 | `ktv-server-linux-386` | `linux/386` |
| Linux ARM 64 位 | `ktv-server-linux-arm64` | `linux/arm64` |
| Linux ARMv7 32 位 | `ktv-server-linux-armv7` | `linux/arm`，`GOARM=7` |

从源码编译需要 Go 1.27.1 或同系列更新的补丁版本。以下为 Linux x86 64 位的交叉编译示例，其他平台使用表中对应的目标和文件名。也可通过 PowerShell 的 `$env:变量名` 设置相同的环境变量后执行 `go build`。

```sh
mkdir -p build
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags="-s -w" -o build/ktv-server-linux-amd64 .
```

编译完成后，可以在项目根目录直接运行服务端。以下示例使用仓库里的 `web/`，把数据和 MV 分别放在根目录的 `data/` 和 `mv/`。启动后打开[管理后台](http://localhost:8086/admin/)，按[快速开始](#快速开始)设置密码和扫描曲库。

Windows 在 PowerShell 中运行。

```powershell
$env:PORT = '8086'
$env:DATA_DIR = Join-Path $PWD 'data'
$env:MV_DIR = Join-Path $PWD 'mv'
.\build\ktv-server.exe
```

Linux 以 x86 64 位版本为例。其他架构使用表中对应的文件名。

```sh
PORT=8086 DATA_DIR="$PWD/data" MV_DIR="$PWD/mv" ./build/ktv-server-linux-amd64
```

## 目录配置与多房间

脚本默认以自身目录为基准。启动前可通过 `PORT`、`DATA_DIR`、`MV_DIR`、`MV_NET_DIR`、`SINGER_DIR` 和 `WEB_DIR` 覆盖端口及目录。多个本地或网盘曲库可放在 `mv/` 或 `mv-net/` 下的不同子目录，在后台逐个启用。

多房间模式在后台「多房间管理」里开启。每个房间有独立队列和播放状态。手机通过电视二维码进入对应房间，每个房间安排一台设备负责播放。切换房间使用独立的切换密码，默认值为 `8888`，可在后台修改。

## 客户端访问密码与公网 HTTPS

后台的「客户端访问密码」默认关闭。勾选后设置至少 12 个字符的密码，网页版 TV、PAD、手机点歌端和支持该功能的安卓 TV 客户端都需要验证。管理员继续使用单独的后台密码。

点击密码框右侧的小眼睛可以显示或隐藏已保存的密码。旧版本保存的密码需输入并保存一次才能回显。迁移时保留 `data/` 中的 `.client-access-key`。客户端会话最长为 7 天，改密或服务重启后需要重新验证。

管理员登录每个来源每分钟最多尝试 8 次，同时有全局限额。反向代理后的来源限额按应用实际看到的代理地址计数。超过限额时，服务会返回 `429` 和 `Retry-After`。

公网部署使用 HTTPS 反向代理，并让服务端 HTTP 端口仅在回环或内网可达。反向代理需转发原始 `Host`、支持 WebSocket 升级，并覆盖 `X-Forwarded-Proto` 为实际的入口协议。HTTPS 管理会话使用 `Secure` Cookie，局域网 HTTP 仍可使用独立的管理会话。

## 安卓 TV 客户端

本项目的安卓 TV 客户端支持 Android 6.0 及以上，提供直连和 HLS 播放模式。安装 APK 后进入「设置 → 服务端与连接」，填写 `192.168.1.10:8086` 这类局域网地址。公网连接填写完整的 `https://` 地址，服务端开启客户端访问验证时一并填写访问密码。

Release 中的 `jiayuektv-1.1.7.apk` 基于官方 1.1.7 安装包修改。原设置页在服务器地址下增加一个访问密码输入框，应用名称及包名沿用上游。APK 已重新签名，安装前需先卸载同包名的官方版。仓库里的旧版客户端和这份发布包分别构建。改包过程见[官方 APK 补丁说明](android/official-1.1.7-patch/README.md)。

安卓源码位于 [android/](android/)，包含 `arm64`、`armv7` 和调试用 `x86` 构建变体。使用当前 fork 打包的 APK 才能使用本 fork 的客户端访问密码功能。

## 常见问题

- **搜不到歌曲**：确认曲库已挂载、后台已启用该来源，并重新扫描。
- **手机页面提示扫码**：多房间模式下直接打开 `/m/` 需要房间信息，请扫描电视上的二维码。
- **原唱／伴唱无法切换**：曲目需要同时包含两条音轨。遇到电视解码兼容问题，可以尝试 HLS 模式。
- **换机器后想保留曲库设置和历史**：迁移完整的 `data/`，并尽量沿用应用看到的曲库路径。路径变化后，在后台重新启用来源并扫描。

## 上游与许可

本项目基于 [chuanwen168/jiayuektv-go](https://github.com/chuanwen168/jiayuektv-go)。感谢清风渡客提供的手机端界面参考，以及向上游提交问题和建议的 @ZJF、@yanfang、@Amen、@阿桥、@Yingziba、@RJ1863、@YLKK、@林涛606、@Hzming、@电脑小爽、@957127195-prog、@@xinphon、@hzming、@522853725 等用户。

项目沿用上游声明的 MIT 开源许可。歌曲版权归原权利人所有，请使用自有版权或已经获得授权的曲库。
