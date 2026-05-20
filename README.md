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

Every fresh scan writes a cache file to `$HOME/.trafix.cache`. Tracker URLs may
contain passkeys, so the cache is kept under the user's home directory and
written with `0600` permissions. Add `--cache` to build the dry-run plan from
that file instead of scanning qBittorrent again. If execution succeeds, `trafix`
updates the cache with the changed tracker URLs.

## qBittorrent Compatibility

`trafix` uses qBittorrent WebUI API v2 endpoints:

- `/api/v2/auth/login`
- `/api/v2/torrents/info`
- `/api/v2/torrents/trackers`
- `/api/v2/torrents/editTracker`

The required `editTracker` endpoint was added in Web API v2.2.0, so `trafix`
requires qBittorrent Web API v2.2.0 or newer. In practice, use qBittorrent
v4.1.4 or newer. qBittorrent v3.2.0-v4.0.x is not supported because it uses the
older WebUI API paths and does not provide this edit-tracker endpoint.

The official WebUI API docs list the v4 API page for qBittorrent v4.1-v4.6.x and
the current API page for qBittorrent v5.0+. See:

- <https://github.com/qbittorrent/qBittorrent/wiki/WebUI-API-%28qBittorrent-4.1%29>
- <https://github.com/qbittorrent/qBittorrent/wiki/WebUI-API-%28qBittorrent-5.0%29>
- <https://qbittorrent-api.readthedocs.io/en/v2024.1.58/apidoc/torrents.html#qbittorrentapi.TorrentsAPIMixIn.torrents_edit_tracker>

## Install

Install the latest GitHub release:

```sh
curl -fsSL https://raw.githubusercontent.com/we11adam/trafix/master/scripts/install.sh | sh
```

The script detects `linux`/`darwin`/`windows` and `amd64`/`arm64`, downloads the
matching release asset, and installs `trafix` to `$HOME/.local/bin` by default.
On Windows, run it from a POSIX shell such as Git Bash, MSYS, or Cygwin; it
installs `trafix.exe`.

Make sure `$HOME/.local/bin` is in your `PATH`:

```sh
export PATH="$HOME/.local/bin:$PATH"
```

Customize the install directory:

```sh
curl -fsSL https://raw.githubusercontent.com/we11adam/trafix/master/scripts/install.sh | INSTALL_DIR="$HOME/bin" sh
```

Install a specific release tag:

```sh
curl -fsSL https://raw.githubusercontent.com/we11adam/trafix/master/scripts/install.sh | VERSION=v0.1.0 sh
```

## Usage

```sh
trafix --old old.tracker.example --new new.tracker.example
trafix --old old.tracker.example --new new.tracker.example --execute
trafix --cache --old old.tracker.example --new new.tracker.example
```

Connection flags are optional:

```sh
trafix \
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
- `--cache`: `false`; when set, read `$HOME/.trafix.cache` instead of scanning
  qBittorrent

`--old` is the tracker URL substring to replace. `--new` is the replacement
substring. For every torrent, `trafix` reads its trackers and replaces all
matches with `strings.ReplaceAll`.

## Language

`trafix` checks `LC_ALL`, `LC_MESSAGES`, `LANG`, then `LANGUAGE`. If the first
configured locale starts with `zh`, user-facing output is printed in Chinese.
All other locales default to English.
