# trafix

[English](README.md)

`trafix` 通过 qBittorrent Web API 批量修改种子的 Tracker 地址。

默认会先 dry run：打印将要修改的 Tracker 地址，然后询问是否真正应用。
提示默认是 `No`，直接按回车不会修改任何内容。使用 `--execute` 可以跳过交互确认并直接执行。

执行完成后，`trafix` 会打印统计数据，包括尝试修改、成功修改和跳过数量。

准备 dry run 时，`trafix` 会打印当前动作，并在同一行内刷新 Tracker 扫描进度。种子数量较多时，每扫描 100 个种子会刷新一次进度，最后也会刷新到完成进度。

每次全新扫描都会写入 cache 文件，路径是 `$HOME/.trafix.cache`。Tracker URL 可能包含 passkey，所以 cache 放在用户 home 目录下，并以 `0600` 权限写入。使用 `--cache` 时，`trafix` 会直接从该文件生成 dry-run 计划，不再重新扫描 qBittorrent。执行成功后，`trafix` 也会把已修改的 Tracker URL 写回 cache。

## 使用

先预览并交互确认：

```sh
go run . --old old.tracker.example --new new.tracker.example
```

直接执行：

```sh
go run . --old old.tracker.example --new new.tracker.example --execute
```

使用 cache 预览：

```sh
go run . --cache --old old.tracker.example --new new.tracker.example
```

连接参数可以省略：

```sh
go run . \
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
go run . \
  --old 'http://please.passthepopcorn.me' \
  --new 'https://please.passthepopcorn.me'
```

去掉端口：

```sh
go run . \
  --old 'https://please.passthepopcorn.me:2710/' \
  --new 'https://please.passthepopcorn.me/'
```

如果实际 Tracker 中端口后没有 `/`，则使用：

```sh
go run . \
  --old 'https://please.passthepopcorn.me:2710' \
  --new 'https://please.passthepopcorn.me'
```

确认预览无误后，可以加 `--execute` 直接执行。

## 语言

`trafix` 会按顺序检查 `LC_ALL`、`LC_MESSAGES`、`LANG`、`LANGUAGE`。
第一个非空 locale 以 `zh` 开头时，用户可见输出会使用中文；其它情况默认使用英文。

示例：

```sh
LC_ALL=zh_CN.UTF-8 go run . --help
```

## 注意

如果替换后的 Tracker URL 已经存在于同一个种子中，`trafix` 会跳过该项，避免 qBittorrent 返回冲突错误。
