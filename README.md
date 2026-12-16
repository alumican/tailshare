# tailshare

Serve a file, a directory, or an app running on this machine to your tailnet over HTTPS, and print its URL.
Only devices on your tailnet can open it. It stops after a set time or on Ctrl-C, and leaves nothing behind.
What is served for a path is decided by **adapters**, which you can add by dropping in a directory.

```sh
tailshare report.html              # a page and the files it refers to, for an hour
tailshare -t 0 ./dist              # a built site, until Ctrl-C
tailshare -t 10m App.ipa           # an iPhone install page, for ten minutes
tailshare --once --qr build.zip    # one download, by scanning the QR code with a phone
tailshare http://127.0.0.1:8765    # an app running on this machine, such as a dev server
url=$(tailshare -d -q notes.pdf)   # in the background; keep the URL
tailshare --list                   # what is being shared now
tailshare --stop all               # stop it all
```

## Usage

```
tailshare [options] <path>      serve a path
tailshare [options] <url>       share a server on this machine: http://127.0.0.1:8765[/path]
tailshare --list                show running shares
tailshare --stop <port|all>     stop running shares
tailshare --adapters            list the adapters
tailshare --which <path>        show which adapter would serve a path
tailshare --skill claude|codex  print the skill for an AI agent (SKILL.md)
```

| Option | |
|---|---|
| `-p, --port PORT` | tailnet HTTPS port. Default: the first of 10443, 11443, … that `tailscale serve` does not use. A port in use is refused. |
| `-t, --time TIME` | Stop after TIME: `90` (seconds), `30s`, `10m`, `2h`, or `0` for never. Default: `1h`. |
| `-a, --as NAME` | Use this adapter whatever the path is: `ipa`, `html`, `dir`, `file`, … |
| `--once` | Stop once the thing has been downloaded completely: the file, the IPA (not its install page), the page. Ten seconds later, so a page can load the rest. A download in ranges counts when its last part has been sent. Not for a URL. |
| `--secret` | Put an unguessable token (128 bits) in the URL: `https://host:10443/<token>/report.html`. Opening it sets a cookie, so the page's own links that start with `/` work too; anything else is not found. |
| `--allow LOGIN` | Only let these tailnet users open it: their login (`alice@example.com`) or a glob (`*@example.com`). Repeat it, or separate with commas. Anyone else gets 403. |
| `--qr` | Also show the URL as a QR code on stderr, to open it with a phone camera. |
| `-d, --detach` | Serve in the background: print the URL and return at once. Stop it with `--stop`, or let `--time` end it. |
| `-j, --json` | Print one JSON object per line instead of plain text (serving, `--list`, `--adapters`, `--which`). |
| `-q, --quiet` | Print nothing to stderr: no messages, no request log. |
| `--list` | Show running shares: port, adapter, until when, URL, path. |
| `--stop TARGET` | Stop the share on port TARGET, or all of them with `all`. |
| `--adapters` | List the adapters in the order they are tried. |
| `--which PATH` | Show which adapter would serve PATH; serve nothing. |
| `--skill AGENT` | Print the skill that teaches an AI agent to use tailshare: `claude` (Claude Code) or `codex` (Codex). See [For AI agents](#for-ai-agents). |
| `-h, --help` / `-V, --version` | Show the help / the version. |

Short options without values can be combined: `-dqj`.

### Output and exit status

- **stdout** carries only the result: the URL when serving (one line), or the listing.
- **stderr** carries messages and the request log, unless `--quiet`. The log says who opened it, as tailscale tells: `14:05:09 GET /report.html 200 (alice@example.com)`.
- With `--json`, serving prints:

  ```json
  {"url": "https://host.tailnet.ts.net:10443/report.html", "port": 10443, "adapter": "html",
   "path": "/Users/me/report.html", "pid": 12345, "expires": "2026-01-01T12:00:00+0900"}
  ```

  `expires` is `null` with `--time 0`. `--list --json` prints the same object for each share.
- Exit status: `0` served and stopped normally (time up, `--once`, Ctrl-C, `--stop`) or the query succeeded; `1` an error (no such path, no adapter, port in use, tailscale not running, your home directory or the root of a disk given to serve, a URL that is not on this machine or does not answer, …); `2` wrong arguments.

### Sharing an app on this machine

Given a URL instead of a path, tailshare shares a server running on this machine, such as a dev server or a local web app, with everything it does for files: the tailnet only, HTTPS, `--time`, `--detach`, `--list`, `--stop`, `--secret`, `--allow`, and nothing left behind.

```sh
tailshare -d http://127.0.0.1:8765          # the whole server, opened at /
tailshare -d http://localhost:3000/studio   # opened at /studio
```

- Requests are passed on by tailshare itself, streaming both ways: uploads of any size, server-sent events, and upgraded connections (WebSocket).
- The app sees requests addressed to its own host (`Host: 127.0.0.1:8765`, which dev servers often check), with the address it was opened at in `X-Forwarded-Host`, `X-Forwarded-Proto: https`, and who asked in `Tailscale-User-Login`.
- Only `http://` servers on this machine (`127.0.0.1`, `::1`, `localhost`) can be shared, and only when something answers there.
- With `--secret`, links in the app that start with `/` work once the URL has been opened, through the cookie it sets.

### Who can open it

- Devices on your tailnet, and nobody else; `tailscale serve` never exposes it to the internet.
- `--allow` narrows that to the users you name. It goes by the login `tailscale serve` adds to each request (`Tailscale-User-Login`), which it removes from what a client sends, so it cannot be forged from the tailnet. Tagged devices have no login and are refused. Someone logged in to the serving machine itself can reach the local server directly; `--allow` does not guard against them.
- `--secret` makes the URL the key: only those you give it to can open it, even on a shared tailnet. Opening it sets a cookie for that share's port (`HttpOnly`, `Secure`, `SameSite=Lax`), which lets the page's own absolute links through.
- A directory that is your home directory, holds it, or is the root of a disk is refused. Serve the folder you mean.

### For scripts

- Use `-d -j` (or `-d -q`): the command returns as soon as the share is up, with the URL on stdout. Nothing else needs to keep running in your session.
- Find what is running with `--list --json`, and stop it with `--stop <port>`. Shares also stop by themselves after `--time` (one hour by default), so a forgotten one does not stay up.
- Use `--which --json <path>` to check what would be served before serving it.

### For AI agents

tailshare carries a skill (`SKILL.md`, the Agent Skills format) that tells an agent when and how to use it: share detached, hand over the URL as a link, stop what it started. There is one for Claude Code and one for Codex; they say the same, and the one for Claude Code also lets it run `tailshare` without asking each time (`allowed-tools`). Install them:

```sh
mkdir -p ~/.claude/skills/tailshare && tailshare --skill claude > ~/.claude/skills/tailshare/SKILL.md
mkdir -p ~/.codex/skills/tailshare && tailshare --skill codex > ~/.codex/skills/tailshare/SKILL.md
```

Run them again after updating tailshare. From a clone, link `skills/claude/tailshare` and `skills/codex/tailshare` there instead, so they follow `git pull`.

## Built-in adapters

| Adapter | Matches | Serves |
|---|---|---|
| `ipa` | `*.ipa` | An install page for iPhone, with its manifest and the IPA. The title and version come from the IPA's Info.plist. |
| `html` | `*.html` `*.htm` | The page and the local files it refers to, and nothing else: `src`, `href`, `srcset`, `poster`, `url()` and `@import` in styles, following on into style sheets. Other files in the directory, and anything outside it, are not served. |
| `dir` | a directory | The directory at `/`, so a built site finds its files where it expects them: its `index.html`, or a listing. Hidden entries at the top (`.git`, `.env`, …) are left out. |
| `file` | anything else | That one file, at `/<its name>`. |

- iOS installs only IPAs signed for development or ad hoc, on devices registered for them.
- The `html` adapter cannot see files a script loads by itself (`fetch`, …). Serve the directory for such pages.
- Nothing is copied: files are read from where they are when they are requested.

## Adding an adapter

An adapter of your own is a directory with two files. Put it in place and it is used from the next run; there is nothing to register.

```
30-apk/
├── match     # what it serves: the first comment describes it, then patterns
└── prepare   # an executable, in any language; templates and other files may sit beside it
```

```
# match
# Install page for an Android app
*.apk
```

- **Where:** `~/.config/tailshare/adapters/` (`%AppData%\tailshare\adapters` on Windows). Set `TAILSHARE_ADAPTER_PATH` (separated by `:`, or `;` on Windows) to look elsewhere; the first one found for a name wins.
- **Order:** your adapters and the built-in ones are tried together by name, and the first whose patterns match is used, so the leading number sets the priority. One of yours with the name of a built-in one (`99-file`) replaces it. `--as` takes the name without the number (`ipa`) or the whole name (`10-ipa`).
- **Patterns:** shell globs on the name of the path, case-insensitive, separated by spaces or lines; `#` starts a comment. Globs never match a directory; `@dir` matches any directory.
- An adapter whose `prepare` is not executable is skipped with a warning, and marked in `--adapters`. On Windows, `prepare.exe`, `prepare.cmd` or `prepare.bat`.

### The `prepare` contract

```
prepare <path> <site> <base-url>
```

| | |
|---|---|
| `<path>` | What to serve, as an absolute path. |
| `<site>` | An empty directory: whatever is put here is served under `<base-url>/`. Link to the path rather than copy it. |
| `<base-url>` | Where `<site>` is served: `https://<host>:<port>`, or `https://<host>:<port>/<token>` with `--secret`. For things that need absolute URLs, such as a manifest. |
| `TAILSHARE_ADAPTER_DIR` | The adapter's own directory, to read its templates from. |
| stdout | The last line is the path to open, such as `/` or `/report.html`. tailshare URL-encodes it. With `--once`, the share ends after this path has been downloaded completely. |
| exit status | Anything but 0 stops tailshare without serving; say why on stderr. |

A `prepare` that serves one file, as the built-in `file` adapter does:

```bash
#!/bin/bash
set -euo pipefail
input="$1" site="$2"
name="$(basename "$input")"
ln -s "$input" "$site/$name"
echo "/$name"
```

## How it works

1. The adapter decides what to serve. An adapter of your own fills a temporary directory.
2. tailshare serves it itself, on a free port of `127.0.0.1`.
3. It runs `tailscale serve --bg --https=<port> http://127.0.0.1:<port>` to expose that port to the tailnet. tailscale keeps that config; no process runs for it. (Up to 1.2, tailshare ran `tailscale serve` in the foreground instead, and with the macOS app that process grew by about 0.4 GB a day.) Since `--bg` would take a port from whatever uses it without a word, tailshare checks the port is free first, and shares starting at the same moment take turns.
4. While it serves, it checks once a minute that the port still proxies to it. If the config was turned off, or the port given to something else, the share stops with an error, since it can no longer be reached.
5. When the time is up, on `--once`, Ctrl-C or `--stop`, tailshare turns the port off, stops its server, and removes the temporary directory and its record. `--stop` returns once the port is free, so a share can take it again at once.

Running shares are recorded in `~/.local/state/tailshare/<port>` (or `$TAILSHARE_STATE_DIR`), which is how `--list` and `--stop` find them. A share that is gone without cleaning up after itself (killed with `-9`, a crash, a restart of the machine) leaves its config behind; the next `tailshare` cleans up after it (sharing, `--list` or `--stop`): its port is turned off if it still points at the share's own server, and its record, log and temporary directory are removed. Until then the port answers with an error, as nothing listens behind it.

### Moving running shares to a new version

A running share keeps the version it was started with. To move the shares running in the background to the `tailshare` on `PATH`, each on the same port (so its URL stays the same), with the same options and the time it has left:

```sh
scripts/restart-shares --dry-run   # what it would do
scripts/restart-shares
```

Do this once after updating from 1.2 or earlier, whose shares grow in memory. It leaves alone, and says why, shares started in a terminal, shares with `--secret` (their URL would change), and shares that would not start again now (their app does not answer, their file is gone).

The local server is needed because the macOS Tailscale app cannot serve files itself: `tailscale serve <path>` is blocked by its sandbox.

## Platforms

| Platform | Runs tailshare | Opens the URL | Installs an app from it |
|---|:-:|:-:|:-:|
| macOS | ✅ | ✅ | — |
| Linux | ⚠️ ¹ | ✅ | — |
| Windows | ⚠️ ² | ✅ | — |
| iOS, iPadOS | ❌ | ✅ | ✅ ³ |
| Android | ❌ | ✅ | ❌ ⁴ |

✅ works and is tested · ⚠️ builds, but has not been tried there · ❌ does not

- **Runs tailshare:** the machine whose files are served. **Opens the URL:** any device on the tailnet with Tailscale connected, in any browser. The certificate is a real one for the device's `ts.net` name, so there is no warning.
- ¹ `tailscale serve` needs root, or `sudo tailscale set --operator=$USER` once; tailshare says so when it is refused.
- ² `--stop` cannot ask a share to stop on Windows, so it ends it and cleans up for it. Adapters of your own need a way to make links in `<site>` (Developer Mode), or must copy.
- ³ The `ipa` adapter's install page, in Safari.
- ⁴ No built-in adapter: an APK is served by `file` as a download. See [Adding an adapter](#adding-an-adapter).

## Requirements

- `tailscale`, with HTTPS certificates enabled on the tailnet. If it is not on `PATH`, the one in `/Applications/Tailscale.app` (macOS) or `C:\Program Files\Tailscale` (Windows) is used.
- Nothing else at run time: tailshare is a single binary.
- To build it yourself: Go 1.24 or later (earlier ones make macOS binaries that recent macOS refuses to run). It uses the standard library only.

## Install

### From a release

Download the archive for your platform from [Releases](https://github.com/alumican/tailshare/releases) and put `tailshare` on your `PATH`. For example, on a Mac with Apple Silicon, into `~/.local/bin`:

```sh
mkdir -p ~/.local/bin
curl -fsSL https://github.com/alumican/tailshare/releases/latest/download/tailshare_darwin_arm64.tar.gz \
  | tar -xz -C ~/.local/bin tailshare
tailshare --version
```

| | Archive |
|---|---|
| macOS, Apple Silicon / Intel | `tailshare_darwin_arm64.tar.gz` / `tailshare_darwin_amd64.tar.gz` |
| Linux, x86-64 / ARM | `tailshare_linux_amd64.tar.gz` / `tailshare_linux_arm64.tar.gz` |
| Windows, x86-64 / ARM | `tailshare_windows_amd64.zip` / `tailshare_windows_arm64.zip` |

- Each archive holds the binary, `README.md` and `LICENSE`. The `latest/download/` URLs always get the newest release.
- To check an archive, download `SHA256SUMS` from the same release and run `shasum -a 256 -c --ignore-missing SHA256SUMS` (or `sha256sum -c --ignore-missing SHA256SUMS` on Linux) next to it.
- macOS: the binary is not signed. Downloaded with `curl` it just runs; downloaded with a browser, macOS blocks it until you run `xattr -d com.apple.quarantine tailshare`.
- Linux: `tailscale serve` needs root, so allow yourself once: `sudo tailscale set --operator=$USER`.
- Windows: unzip `tailshare.exe` into a folder on your `PATH`. Untested so far (see [Platforms](#platforms)).

### With Go

With Go 1.24 or later, into `$(go env GOPATH)/bin`:

```sh
go install github.com/alumican/tailshare/cmd/tailshare@latest
```

### From a clone

Build the binary into `bin/` and link it onto your `PATH`; build again after `git pull`:

```sh
git clone https://github.com/alumican/tailshare && cd tailshare
go build -o bin/ ./cmd/tailshare
ln -s "$PWD/bin/tailshare" ~/.local/bin/tailshare
```

### The skills for AI agents

To have Claude Code or Codex use tailshare on its own, install its skill: see [For AI agents](#for-ai-agents).

## Development

```sh
go build -o bin/ ./cmd/tailshare                                   # build for this machine
GOOS=linux GOARCH=arm64 go build -o bin/linux-arm64/ ./cmd/tailshare # for another platform
tests/run                                                          # go vet, go test, a build for each platform, the command line tests
tests/run --live                                                   # also serve over the tailnet with the real tailscale
scripts/release v1.2.3                                             # the release archives and SHA256SUMS, into dist/
```

A release is made by pushing a tag such as `v1.2.3`; GitHub Actions tests it and publishes the archives. See `CLAUDE.md` for the steps, the principles and how the tests work.

## License

MIT. See [LICENSE](LICENSE).
