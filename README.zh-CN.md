# Gemini Desktop Linux

原生 Linux Gemini 社区客户端，界面使用 Rust / iced，后台使用 Go，通过本地 Unix socket 通信。**不是网页套壳**。

本仓库是 [KyongSik-Yoon/gemini-desktop-linux](https://github.com/KyongSik-Yoon/gemini-desktop-linux) 的社区分支，基于 `v0.2.1`（`30e2d6d`），保留原作者的 MIT 许可证与版权声明。与 Google 无隶属关系；Gemini 名称归相应权利人所有。

## 本分支的改动

- 简体中文界面、设置、托盘菜单、文件选择器提示及常见错误提示。
- 系统通知跟随界面语言，涵盖远程任务和定时任务；任务名称等用户内容保持原文。
- Wayland 标题栏采用 FreeType / Fontconfig 字体回退，处理中文标题显示方框的问题。
- 后台连接支持环境变量配置的 HTTP(S) 代理。
- Google 要求接受条款时，在原生界面显示服务器提供的当前条款；只有用户勾选并点击确认才提交，提交前再次核对版本及内容。
- 修复界面比后台先启动时的连接竞态、拥塞时丢失流式终止错误、缓存失效后旧请求回填等问题。
- 限制 RPC 解压后的负载大小，避免损坏配置被默认配置覆盖，减少常规日志中的敏感标识。

## 构建与安装

需要 Go 1.27.4 或更新的兼容版本，以及稳定版 Rust。本分支验证使用 Rust 1.100.1。

Ubuntu / Debian 的编译依赖示例：

```bash
sudo apt install build-essential pkg-config libfontconfig1-dev libfreetype6-dev fonts-noto-cjk libnotify-bin
git clone https://github.com/liutingqiu/gemini-desktop-linux.git
cd gemini-desktop-linux
./install.sh
```

安装器把两个程序装入 `~/.local/bin/`，并安装桌面入口及图标。已有登录配置或服务时，默认会处理 systemd 用户服务；若要自行管理服务，可用 `./install.sh --no-service`。

可选功能依赖：文件选择器需要桌面 portal；Wayland 截图可能需要 `grim` / `slurp`，X11 可使用 ImageMagick / `scrot`；录音需要 `pw-record` 或 `arecord`。桌面环境对截图和电脑控制的支持不同，不能据此保证所有环境均可用。

## 账号与权限

**有 Google 账号仍需完成客户端 OAuth 配置。** 仓库不提供 OAuth Client Secret、访问令牌或官方应用二进制。按上游支持的方式自行准备凭据，再执行：

```bash
gemini-remote extract-keys /path/to/Gemini.app
gemini-remote login
gemini-remote service install
gemini-ui
```

`extract-keys` 只读取你自行提供的本地应用路径。账号和地区是否可用、模型和服务权限由 Google 决定，社区客户端无法保证。

新配置默认关闭远程电脑执行。已有用户的明确配置保持不变。需要远程执行时，请在设置中主动开启，并核对允许访问的目录。后台具备文件、Shell、Python、MCP 和桌面操作能力；目录设置不是完整的操作系统沙箱，不应向不信任的提示或会话开放这些能力。

## 中文与通知

在设置的语言选项中选择「简体中文」。界面、托盘和后续系统通知随之切换；重启后保留。已经出现在通知中心的旧韩语通知不会被重新翻译，服务器返回的任务名和内容也不会被自动翻译。

如中文显示方框，请确认安装了 Noto CJK 字体后重新启动客户端。本分支专门启用了 Wayland 标题栏字体回退，界面内容与标题栏使用不同的字体渲染路径。

## 代理

前台启动可设置：

```bash
export HTTP_PROXY=http://127.0.0.1:7897
export HTTPS_PROXY=http://127.0.0.1:7897
export NO_PROXY=localhost,127.0.0.1,::1
```

systemd 用户服务需要单独设置。执行 `systemctl --user edit gemini-remote.service`，加入以下内容并保存：

```ini
[Service]
Environment="HTTP_PROXY=http://127.0.0.1:7897"
Environment="HTTPS_PROXY=http://127.0.0.1:7897"
Environment="NO_PROXY=localhost,127.0.0.1,::1"
```

然后执行 `systemctl --user daemon-reload` 和 `systemctl --user restart gemini-remote.service`。请按自己的代理地址修改；这些代理设置不是应用的固定端口。

## 验证与反馈

```bash
./scripts/perf-guard.sh --full
gemini-remote doctor
```

第一条执行静态性能检查、Go vet / 竞态测试、Rust 测试和 Clippy。`doctor` 会检查本机环境及服务连接，其输出可能含本机或账号信息，提交问题前请脱敏。具体修复范围见 [分支说明](docs/FORK_NOTES.md)。

这是使用非公开桌面协议的社区项目，服务器变化可能导致功能失效。测试通过不代表不存在所有问题，也不代表已完成所有桌面环境、地区和账号类型的验证。

## 许可证

[MIT](LICENSE)，保留上游作者 KyongSik Yoon 的版权声明。
