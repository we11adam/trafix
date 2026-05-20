# trafix

[English](README.md)

`trafix` 通过 qBittorrent Web API 批量修改种子的 Tracker 地址。

默认会先 dry run：打印将要修改的 Tracker 地址，然后询问是否真正应用。
提示默认是 `No`，直接按回车不会修改任何内容。使用 `--execute` 可以跳过交互确认并直接执行。

执行完成后，`trafix` 会打印统计数据，包括尝试修改、成功修改和跳过数量。

准备 dry run 时，`trafix` 会打印当前动作，并在同一行内刷新 Tracker 扫描进度。种子数量较多时，每扫描 100 个种子会刷新一次进度，最后也会刷新到完成进度。

每次全新扫描都会写入 cache 文件，路径是 `$HOME/.trafix.cache`。Tracker URL 可能包含 passkey，所以 cache 放在用户 home 目录下，并以 `0600` 权限写入。使用 `--cache` 时，`trafix` 会直接从该文件生成 dry-run 计划，不再重新扫描 qBittorrent。执行成功后，`trafix` 也会把已修改的 Tracker URL 写回 cache。

## qBittorrent 兼容性

`trafix` 使用 qBittorrent WebUI API v2 端点：

- `/api/v2/auth/login`
- `/api/v2/torrents/info`
- `/api/v2/torrents/trackers`
- `/api/v2/torrents/editTracker`

其中必需的 `editTracker` 端点是在 Web API v2.2.0 中加入的，所以 `trafix` 要求 qBittorrent Web API v2.2.0 或更新版本。实际使用时，请使用 qBittorrent v4.1.4 或更新版本。qBittorrent v3.2.0-v4.0.x 使用旧版 WebUI API 路径，并且没有这个编辑 Tracker 的端点，因此不支持。

官方 WebUI API 文档中，v4 API 页面适用于 qBittorrent v4.1-v4.6.x，当前 API 页面适用于 qBittorrent v5.0+：

- <https://github.com/qbittorrent/qBittorrent/wiki/WebUI-API-%28qBittorrent-4.1%29>
- <https://github.com/qbittorrent/qBittorrent/wiki/WebUI-API-%28qBittorrent-5.0%29>
- <https://qbittorrent-api.readthedocs.io/en/v2024.1.58/apidoc/torrents.html#qbittorrentapi.TorrentsAPIMixIn.torrents_edit_tracker>

## 安装

从 GitHub 最新 release 安装：

```sh
curl -fsSL https://raw.githubusercontent.com/we11adam/trafix/master/scripts/install.sh | sh
```

脚本会自动识别 `linux`/`darwin`/`windows` 和 `amd64`/`arm64`，下载匹配的 release 产物，并默认安装到 `$HOME/.local/bin`。Windows 下请在 Git Bash、MSYS 或 Cygwin 这类 POSIX shell 中运行；脚本会安装为 `trafix.exe`。

请确保 `$HOME/.local/bin` 已经在 `PATH` 中：

```sh
export PATH="$HOME/.local/bin:$PATH"
```

自定义安装目录：

```sh
curl -fsSL https://raw.githubusercontent.com/we11adam/trafix/master/scripts/install.sh | INSTALL_DIR="$HOME/bin" sh
```

安装指定 release tag：

```sh
curl -fsSL https://raw.githubusercontent.com/we11adam/trafix/master/scripts/install.sh | VERSION=v0.1.0 sh
```

## 使用

先预览并交互确认：

```sh
trafix --old old.tracker.example --new new.tracker.example
```

直接执行：

```sh
trafix --old old.tracker.example --new new.tracker.example --execute
```

使用 cache 预览：

```sh
trafix --cache --old old.tracker.example --new new.tracker.example
```

连接参数可以省略：

```sh
trafix \
  --host http://localhost:8080 \
  --user admin \
  --pass adminadmin \
  --old old.tracker.example \
  --new new.tracker.example
```

## 默认值

- `--host`: `http://localhost:8080`，也可以用 `QBIT_HOST` 覆盖
- `--user`: `admin`，也可以用 `QBIT_USER` 覆盖
- `--pass`: `adminadmin`，也可以用 `QBIT_PASS` 覆盖
- `--execute`: `false`；不传时会询问 `Apply these changes? [y/N]` 或中文提示
- `--cache`: `false`；传入时从 `$HOME/.trafix.cache` 读取快照，不重新扫描 qBittorrent

`--old` 是要替换的旧 Tracker URL 片段，`--new` 是新的 Tracker URL 片段。
对每个种子，`trafix` 会读取它的 Tracker 列表，并用 `strings.ReplaceAll` 替换所有匹配项。

## 示例

将 HTTP 改成 HTTPS：

```sh
trafix \
  --old 'http://please.passthepopcorn.me' \
  --new 'https://please.passthepopcorn.me'
```

去掉端口：

```sh
trafix \
  --old 'https://please.passthepopcorn.me:2710/' \
  --new 'https://please.passthepopcorn.me/'
```

如果实际 Tracker 中端口后没有 `/`，则使用：

```sh
trafix \
  --old 'https://please.passthepopcorn.me:2710' \
  --new 'https://please.passthepopcorn.me'
```

确认预览无误后，可以加 `--execute` 直接执行。

## 语言

`trafix` 会按顺序检查 `LC_ALL`、`LC_MESSAGES`、`LANG`、`LANGUAGE`。
第一个非空 locale 以 `zh` 开头时，用户可见输出会使用中文；其它情况默认使用英文。

示例：

```sh
LC_ALL=zh_CN.UTF-8 trafix --help
```

## 注意

如果替换后的 Tracker URL 已经存在于同一个种子中，`trafix` 会跳过该项，避免 qBittorrent 返回冲突错误。
