# trafix

[简体中文](README.zh-CN.md)

`trafix` updates qBittorrent tracker URLs through the qBittorrent Web API.

By default it starts with a dry run: it logs the tracker URL changes it would
make, then asks whether to apply them. The prompt defaults to `No`, so pressing
Enter does not call the edit endpoint. Add `--execute` to skip the prompt and
apply the changes immediately.

After execution completes, `trafix` prints a summary with attempted, applied,
and skipped change counts.

While preparing the dry run, `trafix` prints the current action and updates
tracker scan progress in place. For large libraries it refreshes the same
progress line every 100 torrents and once at the end.

## Usage

```sh
go run . --old old.tracker.example --new new.tracker.example
go run . --old old.tracker.example --new new.tracker.example --execute
```

Connection flags are optional:

```sh
go run . \
  --host http://localhost:8080 \
  --user admin \
  --pass adminadmin \
  --old old.tracker.example \
  --new new.tracker.example
```

Defaults:

- `--host`: `http://localhost:8080`, or `QBIT_HOST` when set
- `--user`: `admin`, or `QBIT_USER` when set
- `--pass`: `adminadmin`, or `QBIT_PASS` when set
- `--execute`: `false`; without it, `trafix` asks `Apply these changes? [y/N]`

`--old` is the tracker URL substring to replace. `--new` is the replacement
substring. For every torrent, `trafix` reads its trackers and replaces all
matches with `strings.ReplaceAll`.

## Language

`trafix` checks `LC_ALL`, `LC_MESSAGES`, `LANG`, then `LANGUAGE`. If the first
configured locale starts with `zh`, user-facing output is printed in Chinese.
All other locales default to English.
