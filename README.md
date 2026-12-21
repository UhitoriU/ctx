<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/hero-dark.svg">
  <img alt="ctx — context travels better together" src="docs/assets/hero-light.svg" width="560">
</picture>

<p>
  <a href="https://github.com/delightroom/ctx/releases"><img alt="Latest release" src="https://img.shields.io/github/v/release/delightroom/ctx?style=flat-square&color=4c8eda"></a>
  <a href="https://github.com/delightroom/ctx/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/delightroom/ctx/ci.yml?branch=main&style=flat-square&label=ci"></a>
  <a href="go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/delightroom/ctx?style=flat-square&logo=go&logoColor=white"></a>
  <img alt="Platforms" src="https://img.shields.io/badge/macOS%20%7C%20Linux-arm64%20%7C%20amd64-555?style=flat-square">
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/github/license/delightroom/ctx?style=flat-square"></a>
</p>

<p>
  <a href="#install">Install</a> ·
  <a href="#quick-start">Quick start</a> ·
  <a href="#the-dashboard">Dashboard</a> ·
  <a href="#commands">Commands</a> ·
  <a href="#protocol">Protocol</a> ·
  <a href="docs/security.md">Security</a>
</p>

</div>

---

**`ctx` shares a live Antigravity, Claude Code or Codex session over your private Tailscale
tailnet.** A teammate can read where you are and pick the work up — without
copying private session files, and without running a script you handed them.
What travels is a normalized, read-only history: no native session store is
written, and nothing host-authored executes on the other side.

## Install

This fork adds read-only Antigravity sharing. Build it on each Mac or Linux
machine with Go 1.26 or newer. The upstream installer and `ctx update` target
the original project and do not install this fork.

```bash
git clone https://github.com/UhitoriU/ctx.git
cd ctx
make build
export PATH="$PWD/bin:$PATH"
ctx
```

Connect both devices to the same Tailscale network with MagicDNS and
[HTTPS enabled](https://tailscale.com/docs/how-to/set-up-https-certificates).
Restrict access to TCP 8443 to trusted peers. Anyone who can reach this port
can read the shared feed.

### Share an Antigravity conversation

1. Start `ctx`, press `a` for all sessions and filter with `/antigravity`.
   Press Enter to apply the filter. Select a session and use `v` to review it.
2. Press Esc and then `h` to share only that session. Leave the terminal open.
3. On the other computer, run `ctx tail -f ctx://HOST/FEED` with the address
   printed by the host. Stop sharing with Ctrl-C on the host.

For two-way viewing, repeat with the computers reversed in separate terminals.
Each host serves one conversation on its default port. The command-line
equivalent for selecting a conversation is:

```bash
ctx host ls --all
ctx host --name demo --source "/path/from/the/SOURCE/column/transcript.jsonl"
```

The reader looks for `brain/<id>/.system_generated/logs/transcript.jsonl`
under `~/.gemini/antigravity`, `~/.gemini/antigravity-ide` and
`~/.gemini/antigravity-cli`. The transcript does not identify a workspace
reliably. Antigravity sessions appear only in the all-sessions view, with an
ID-based label. A bare `ctx host` never selects them.

The feed includes earlier and new user requests, assistant replies, tool names
and completion statuses. These messages may contain sensitive data. Tool
arguments, raw tool output, thinking fields, attachments and system prompts
stay local for Antigravity. Review the session before sharing.
`ctx continue` can still start a fresh Claude Code or Codex session only.

<details>
<summary>Original upstream installer (without Antigravity)</summary>

macOS and Linux:

```bash
curl -fsSL https://delightroom.github.io/ctx/install.sh | sh
ctx
```

The installer detects the operating system and architecture, downloads the
matching release, verifies its SHA-256 checksum, and installs `ctx` into
`~/.local/bin`. It does not require `sudo`. A first standalone install ends
with the dog-and-cat string-phone still plus the installed version, platform,
standalone installation method, and binary path; updates do not replay it.

Pin a release or choose an installation directory when needed:

```bash
curl -fsSL https://delightroom.github.io/ctx/install.sh | \
  sh -s -- --version v0.2.0

curl -fsSL https://delightroom.github.io/ctx/install.sh | \
  sh -s -- --install-dir "$HOME/bin"
```

</details>

**Requirements** — Tailscale with MagicDNS and HTTPS enabled, on both ends.
Claude Code or Codex is needed only for `ctx continue`.

## Quick start

```bash
# 1. on the machine with the session — stays in the foreground, Ctrl-C stops it
ctx host --name payments-debug
#    → ctx://dev-laptop/payments-debug

# 2. on a teammate's machine, same tailnet
ctx ls                                         # discover hosts and their feeds
ctx tail ctx://dev-laptop/payments-debug       # read the shared context
ctx continue ctx://dev-laptop/payments-debug --with claude
```

`continue` means continue the work, not import the session — it starts a fresh
agent from a pinned, quarantined digest.

## The dashboard

Run `ctx` with no arguments in a terminal to open the context dashboard.
`ctx tui` is the explicit equivalent.

```text
$ ctx

ctx dev  |  TAILNET dev-laptop  |  AGENTS Claude Code + Codex
╭─────────────────────────────────────╮╭───────────────────────────────────╮
│ > LOCAL SESSIONS  WORKSPACE  2      ││   SHARED CONTEXTS  2             │
│ > Claude  payments           14s ago││   review-host/release-review Codex│
│   Codex   ctx                 2m ago││   api-host/payment-debug   Claude│
╰─────────────────────────────────────╯╰───────────────────────────────────╯
╭─────────────────────────────────────────────────────────────────────────╮
│ SELECTION  LOCAL                                                        │
│ Claude · payments · 14s ago · session claude-1                          │
│ Enter / h  Host this session                                            │
│ SESSION PEEK                                                            │
│ Current   Make the retry path observable without changing its behavior. │
│ Activity  42 events · 6 you · 8 agent · 12 tool calls · Bash, Read      │
│ History   42 entries · v inspect full screen                            │
│ RECENT TURNS                                                            │
│ Agent     The focused tests now pass.                                   │
│ Workspace /work/payments                                                │
│ Source    ~/.claude/projects/.../claude-1.jsonl                         │
╰─────────────────────────────────────────────────────────────────────────╯
tab focus  ↑↓ move  v inspect  enter actions  / filter  r refresh  ? help
```

The left panel starts with the current Claude Code and Codex workspace.
Press `a` to include Antigravity and all other local workspaces. The right
panel discovers shared contexts reachable over Tailscale. Both inventories
load independently, so local browsing remains available if the tailnet is
offline or a peer does not respond.

Rest on a session to populate `SESSION PEEK` with its current request, activity
counts, recently used tool names, and up to four recent human/agent turns. The
summary is deterministic and extractive: it uses the same normalized event
parser and display redaction rules as `ctx host`, and never calls a local or
cloud LLM.

Press `v` to replace the dashboard with the selected session's full-screen
transcript. A page uses the terminal's available height, with one chronological
entry per row and page 1 representing the newest history. Use `PageUp` or `[`
for older pages, `PageDown` or `]` for newer pages, and `Home`/`End` to jump to
the oldest/newest page. `Esc` returns to the dashboard. Resizing the terminal
keeps approximately the same position in history. Local pages stream from the
native session without retaining the complete transcript. Shared pages browse
the bounded, revision-pinned digest already fetched from the provider.

Message excerpts are redacted and terminal-safe. Tool calls show only the tool
name; raw arguments and tool-result contents remain hidden. Preview selection
changes are debounced and obsolete reads are cancelled. Moving back to a local
row checks the source file again; press `r` to refresh inventories and the
selected preview.

Press `Enter` for the available actions, or use `h`, `t`, `f`, and `c` to host,
tail, follow, or continue directly. The dashboard exits before handing control
to the regular command, keeping those long-running and interactive flows
predictable.

The dashboard requires at least a `60x18` terminal and switches from
side-by-side panels to a stacked layout below 100 columns. Press `?` inside it,
or run `ctx tui --help`, for the complete key reference.

Bare `ctx` opens the dashboard only in an interactive terminal. Scripts and CI
receive ordinary help output and should continue to use explicit commands.
Its roughly two-second string-phone intro is skippable with any key. Set
`CTX_NO_ANIMATION=1` to keep the final first-install artwork but disable motion
in both the installer and dashboard.

## Commands

| Command | What it does |
| --- | --- |
| `ctx tui` | Open the context dashboard (same as bare `ctx`). |
| `ctx host` | Share the current workspace's newest session over the tailnet. |
| `ctx host ls` | List local sessions. Use `--all` for Antigravity. |
| `ctx ls` | Discover tailnet hosts and their feeds. |
| `ctx tail` | Print, or follow, a shared context. |
| `ctx continue` | Start a new agent from a pinned neutral digest. |
| `ctx doctor` | Diagnose Tailscale, session discovery, and the install. |
| `ctx update` | Update using the original installation method. |
| `ctx completion` | Emit shell completion for zsh, bash, or fish. |

The Unix manual page is available at [`docs/ctx.1`](docs/ctx.1) and can be
opened from a checkout with `man ./docs/ctx.1`.

### Host

Run from the project whose current session should be shared:

```bash
ctx host
ctx host --name payments-debug
```

`ctx` discovers the newest Claude or Codex session associated with the current
working directory, starts a loopback HTTP server, and runs Tailscale Serve on
HTTPS port `8443`. The command stays in the foreground; `Ctrl-C` stops both the
backend and the Tailscale proxy.

Use an explicit session when discovery is ambiguous:

```bash
ctx host --source ~/.claude/projects/.../session.jsonl
```

List every hostable Claude Code and Codex session for the current workspace:

```bash
ctx host ls
```

Sessions are sorted newest first. The listing includes the provider, project,
last-modified time, session ID, and exact source path accepted by
`ctx host --source`.

Scan all local session stores, including Antigravity:

```bash
ctx host ls --all
ctx host ls --json
```

Discovery reads session metadata only; conversation events are not rendered by
the listing command.

For local development without Tailscale:

```bash
ctx host --no-tailscale --source testdata/claude.jsonl
```

The command prints a portable locator such as:

```text
ctx://dev-laptop/payments-debug
```

### List

List feeds from a known host:

```bash
ctx ls dev-laptop
```

With no host, `ctx ls` probes online Tailscale peers on the ctx Serve port:

```bash
ctx ls
```

Use `ctx ls --json` for machine-readable output.

### Tail

Print the latest neutral context:

```bash
ctx tail ctx://dev-laptop/payments-debug
```

Follow new revisions using ETag polling:

```bash
ctx tail -f dev-laptop/payments-debug
```

Remote content is printed with `Q>` quarantine markers.

In an interactive terminal, `ctx tail` without a locator opens a feed selector.

### Continue

Start a new interactive agent with a pinned neutral digest:

```bash
ctx continue ctx://dev-laptop/payments-debug --with claude
ctx continue ctx://dev-laptop/payments-debug --with codex
```

To inspect the exact prompt without launching an agent:

```bash
ctx continue dev-laptop/payments-debug --print
```

`continue` means continue the work, not import the native session. It does not
write to `~/.claude/projects`, `~/.codex/sessions`, or Codex SQLite state.

In an interactive terminal, `ctx continue` without a locator opens a feed
selector.

### Diagnose and update

Inspect Tailscale connectivity, session discovery, installed agents, and the
installation method:

```bash
ctx doctor
ctx doctor --json
```

To update this fork, pull the latest changes and run `make build` again.
For upstream installations only, use:

```bash
ctx update
```

`ctx` delegates Homebrew-managed installations back to Homebrew and updates
standalone installations through the canonical installer.

Generate basic shell completion:

```bash
ctx completion zsh
ctx completion bash
ctx completion fish
```

## Protocol

The v1 service exposes three read-only endpoints:

| Endpoint | Returns |
| --- | --- |
| `GET /v1/feeds` | The feeds this host is serving. |
| `GET /v1/feeds/{feed}/manifest` | Feed metadata and the current revision. |
| `GET /v1/feeds/{feed}/digest` | The normalized, quarantined context. |

See [docs/protocol.md](docs/protocol.md) and
[docs/security.md](docs/security.md).

## Why

Agent sessions contain useful intent, decisions, constraints, tool history,
and unfinished work. Existing sharing approaches commonly copy private session
formats or ask the consumer to run a script supplied by the host.

`ctx` uses a smaller contract:

- the producer runs a packaged local binary;
- Tailscale Serve supplies HTTPS, identity, and tailnet policy;
- consumers make ordinary read-only HTTP requests;
- `continue` starts a new session from a neutral, quarantined digest;
- no native Claude/Codex session store is modified.

## Development

Requirements:

- Go 1.26 or newer;
- Tailscale with MagicDNS and HTTPS enabled;
- Claude Code or Codex only when using `ctx continue`.

```bash
make build
make check
go test -race ./...
```

Run the development TUI without replacing an installed release:

```bash
make run-dev
```

This builds `ctx` into `~/.local/share/ctx/dev/bin` and prepends that directory
to `PATH` for the spawned process only. For repeated explicit commands:

```bash
make install-dev
PATH="$HOME/.local/share/ctx/dev/bin:$PATH" ctx version
PATH="$HOME/.local/share/ctx/dev/bin:$PATH" ctx doctor
```

Remove only the development binary:

```bash
make uninstall-dev
hash -r
```

An existing Homebrew or standalone `ctx` is never overwritten. To replace the
development build with the latest standalone release:

```bash
make uninstall-dev
curl -fsSL https://delightroom.github.io/ctx/install.sh | sh
hash -r
"$HOME/.local/bin/ctx" version
```

Release tags are built for macOS and Linux on amd64 and arm64 using GoReleaser.
See [docs/distribution.md](docs/distribution.md) for the installer and publishing
contract.

The README hero is generated from the same frames the TUI and installer play:

```bash
python3 scripts/gen-readme-hero.py
```

## License

[MIT](LICENSE) © DelightRoom
