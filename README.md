# vmt — Voice Memos Transcription CLI

[![CI](https://github.com/matsubo/voice-memo-stt/actions/workflows/ci.yml/badge.svg)](https://github.com/matsubo/voice-memo-stt/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/matsubo/voice-memo-stt.svg)](https://pkg.go.dev/github.com/matsubo/voice-memo-stt)
[![Go Report Card](https://goreportcard.com/badge/github.com/matsubo/voice-memo-stt)](https://goreportcard.com/report/github.com/matsubo/voice-memo-stt)
[![Go Version](https://img.shields.io/github/go-mod/go-version/matsubo/voice-memo-stt)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](./LICENSE)
[![Release](https://img.shields.io/github/v/release/matsubo/voice-memo-stt?include_prereleases&sort=semver)](https://github.com/matsubo/voice-memo-stt/releases)
[![Platform: macOS](https://img.shields.io/badge/platform-macOS-lightgrey)](https://www.apple.com/macos/)

Transcribe macOS Voice Memos recordings via ElevenLabs Scribe. Single Go binary with CLI, TUI, Alfred/Raycast integration, and file-watch auto-transcription.

## Preview

### TUI (`vmt tui`)

```
┌───┬──────────────────────────────────────────┬───────────────────┬──────────┬─────────┐
│   │ Title                                    │ Date              │ Duration │   Chars │
├───┼──────────────────────────────────────────┼───────────────────┼──────────┼─────────┤
│ ⣾ │ AI Moderator Meeting                     │ 2026-04-15 11:33  │ 1h06m    │ ▱▰▰▰▱▱▱ │
│ ⣾ │ Lunch notes                              │ 2026-04-14 12:00  │ 15m23s   │ ▱▰▰▰▱▱▱ │
│ ✓ │ Product review Q2                        │ 2026-04-10 15:30  │ 45m12s   │  38,204 │
│   │ Quick idea                               │ 2026-04-08 09:05  │ 0m45s    │       - │
│ ✓ │ Team standup                             │ 2026-04-05 10:00  │ 30m34s   │  12,730 │
└───┴──────────────────────────────────────────┴───────────────────┴──────────┴─────────┘

⣾ 2 transcription jobs running
✓ done • ✗ failed • ↑/↓ navigate • enter transcribe • p preview • s settings • q quit (confirm)
```

Transcription jobs run in the background: press `enter`, confirm the cost, and you are
returned to the list while the job runs. You can keep browsing, open a preview, or
queue more recordings. The leftmost column tracks each recording's state — blank
(not transcribed), `⣾` (transcribing), `✓` (done), `✗` (failed) — and the footer
counts the jobs still in flight. Every row being transcribed is animated: the
`⣾` spins, and a bar sweeps through its `Chars` cell until the job ends.

`Chars` is the length of the transcript: the rune count of the `txt` output (or
of the first configured format when `txt` is not among them).

### Preview screen (`p` on a row)

```
[00:15] speaker_0: Good morning everyone, let's get started.
[00:23] speaker_1: Thanks. I'll share the updated numbers.
[01:04] speaker_0: Sounds good. What about the Q2 outlook?
[01:23] speaker_1: Up 18% year over year — details in the deck.
...

copied! • [txt] ←/→ switch format • c copy • e edit • esc back
```

The transcript scrolls with `↑/↓`; the help line stays pinned to the bottom.
`c` copies the whole transcript to the clipboard and flashes the screen to
confirm.

`e` opens the format currently on screen in your editor. The TUI steps aside
while the editor has the terminal, and re-reads the file when it exits, so edits
saved in the editor show up in the preview and in the list's `Chars` count. The
editor is resolved in this order:

```
config.editor → $VISUAL → $EDITOR → vi
```

```bash
vmt config set editor nvim     # or: export VMT_EDITOR=nvim
```

### Transcribe confirmation (`enter` on a row)

```
Transcribe: AI Moderator Meeting
Duration: 1h06m
Estimated cost: $0.2227

[y] confirm  [n/esc] cancel
```

### Settings (`s`)

```
Settings

  Engine       elevenlabs
> Model        < scribe_v3 >
  Language     < auto >
  Diarize      < true >
  API Key      sk-a***wxyz
  Output Dir   ~/Downloads/voice-memo-transcription
  Beep         < false >
               [x] txt
               [ ] md
               [x] json
               [ ] csv
               [ ] xml

←/→ change • ↑/↓ navigate • esc back
```

Every edit is written to `config.json` right away. `←/→` cycles the model,
language, diarization, and the beep, `space` checks a format on or off, and
`enter` opens a text field for the API key. The engine is fixed to ElevenLabs.
The API key is masked on screen (stored in `config.json` with `0600`
permissions).

`Beep` rings the terminal bell when a background transcription job finishes, so you
can start a long job and walk away. It is **off by default**, and it rings for
failures as well as successes. Whether the bell is audible, visual, or silent is
your terminal's setting (Terminal.app: Settings → Profiles → Advanced → Bell).

ElevenLabs Scribe is multilingual. `Language` cycles a short list of common
languages plus `auto` (auto-detect); the settings default is `auto`. Scribe
supports far more — set any ISO-639-1/639-3 code directly if it is not in the
list:

```bash
vmt config set language_code ko     # or leave empty for auto-detect
```

### CLI (`vmt list`)

```
$ vmt list
TITLE                 DATE              DURATION  PATH
AI Moderator Meeting  2026-04-15 11:33  1h06m     20260415_113326.m4a
Lunch notes           2026-04-14 12:00  15m23s    20260414_120000.m4a
Product review Q2     2026-04-10 15:30  45m12s    20260410_153000.m4a
Quick idea            2026-04-08 09:05  0m45s     20260408_090515.m4a
Team standup          2026-04-05 10:00  30m34s    20260405_100000.m4a
```

## Features

- **Read macOS Voice Memos directly** from its SQLite database (read-only, no data mutation)
- **Pluggable STT engines** — ElevenLabs Scribe (v3, v2, v2 medical), each engine declaring its own models and prices
- **Multi-format output** — txt, md, json, csv, xml generated from a single API call
- **Multilingual** — ElevenLabs Scribe handles many languages; pick one in settings or leave it on auto-detect
- **Speaker diarization** (via ElevenLabs `diarize`)
- **Interactive TUI** (bubbletea) — list, preview, clipboard copy
- **Editable settings** — change the ElevenLabs model, output formats, language, diarization, and API key from the `s` screen; every change is saved to `config.json` immediately
- **Edit transcripts in place** — open an output in `$EDITOR` (nvim, …) from the preview and correct it
- **Background transcription jobs** — jobs run concurrently while you keep using the list, with per-recording status and a running-job count
- **Completion beep** (opt-in) — ring the terminal bell when a background job finishes
- **Alfred Script Filter** — see [alfred-workflow/](alfred-workflow/)
- **Raycast extension** — searchable list with a ⌘K action panel, see [raycast-extension/](raycast-extension/)
- **File watcher** — auto-transcribe new recordings (foreground or launchd agent)
- **Cost estimate** before each transcription job

## Install

### Homebrew

```bash
brew install matsubo/tap/vmt
```

Updates: `brew upgrade vmt`. The tap lives at [matsubo/homebrew-tap](https://github.com/matsubo/homebrew-tap) and is published automatically by [goreleaser](https://goreleaser.com/) on every `v*` tag.

### From source

```bash
git clone https://github.com/matsubo/voice-memo-stt.git
cd voice-memo-stt
make build
# Binary at ./bin/vmt — move to your PATH:
sudo cp bin/vmt /usr/local/bin/
```

Requires Go 1.27+.

## Setup

Get an API key from [ElevenLabs](https://elevenlabs.io/app/settings/api-keys), then configure one of:

### Environment variable (recommended)

```bash
export ELEVENLABS_API_KEY=sk-xxxxx
```

Put it in `~/.zshrc` / `~/.config/fish/config.fish` to persist.

### Config file

```bash
vmt config set engines.elevenlabs.api_key sk-xxxxx
```

Written to `~/.config/vmt/config.json` with `0600` permissions. The key is masked in `vmt config` output.

Precedence: env var > config file > default.

## Usage

```bash
vmt list                       # list recordings
vmt list --json                # machine-readable
vmt transcribe <recording>     # transcribe one (with cost confirmation)
vmt transcribe --all --yes     # batch, skip prompts
vmt transcribe <recording> --yes --overwrite # transcribe a transcribed one again, no prompt
vmt preview <recording>        # print the transcript (first enabled format with an output)
vmt preview <recording> --format md # specific format
vmt config                     # show config (API key masked)
vmt config set <key> <value>   # update config
vmt config models             # list the configured engine's models and prices
vmt alfred [query]             # Alfred Script Filter JSON
vmt tui                        # interactive TUI
vmt watch                      # foreground watch + auto-transcribe
vmt watch --install            # register launchd agent (auto-start on login)
vmt watch --uninstall          # remove launchd agent
vmt --version                  # "vmt version <semver>"; development builds say "dev"
```

### TUI keys

| Screen   | Keys                                                           |
|----------|----------------------------------------------------------------|
| list     | `↑/↓` navigate • `enter` transcribe • `p` preview • `s` settings • `q` quit |
| confirm  | `y` confirm • `n`/`esc` cancel                                 |
| preview  | `↑/↓` scroll • `←/→` switch format • `c` copy to clipboard (pbcopy) • `e` edit in `$EDITOR` • `esc` back |
| settings | `↑/↓` navigate • `←/→` change model/language/diarize/beep • `space` toggle a format • `enter` edit API key • `esc` back |

The leftmost column of the list is a status column:

| Mark | Meaning                                                           |
|------|-------------------------------------------------------------------|
| (blank) | Pending — no output file in your configured `output_dir` |
| `⣾`  | Transcribing in the background (animated, with a moving bar under `Chars`) |
| `✓`  | Transcribed — at least one output file exists                     |
| `✗`  | The last transcription job failed (the error is shown above the list) |

Transcribed is decided by looking for output files in the **current** `output_dir`
and `output_formats`; vmt keeps no other record
([ADR 0001](docs/adr/0001-transcribed-is-derived-from-outputs.md)). Changing
either setting makes earlier recordings show as not transcribed, and
`vmt transcribe --all` would then transcribe and bill them again.

The footer lists only the keys that apply to the highlighted row: `p preview`
appears for a transcribed recording and is hidden (and does nothing) on one that
has not been transcribed yet.

Quitting while jobs are still running cancels them, so the quit prompt says how
many would be lost.

## Config

`~/.config/vmt/config.json`:

```json
{
  "engine": "elevenlabs",
  "output_formats": ["txt", "json"],
  "output_dir": "~/Downloads/voice-memo-transcription",
  "language_code": "",
  "diarize": true,
  "editor": "nvim",
  "beep_on_complete": false,
  "engines": {
    "elevenlabs": {
      "api_key": "sk-...",
      "model": "scribe_v3"
    }
  }
}
```

| Key | Env var | Default |
|---|---|---|
| `engines.elevenlabs.api_key` | `ELEVENLABS_API_KEY` | (none, required) |
| `engines.elevenlabs.model` | — | `scribe_v3` |
| `engine` | `VMT_ENGINE` | `elevenlabs` |
| `output_dir` | `VMT_OUTPUT_DIR` | `~/Downloads/voice-memo-transcription` |
| `language_code` | `VMT_LANGUAGE` | (empty → auto-detect) |
| `editor` | `VMT_EDITOR` | `$VISUAL`, then `$EDITOR`, then `vi` |
| `beep_on_complete` | — | `false` |

ElevenLabs models (pick one in settings with `←/→`, or
`vmt config set engines.elevenlabs.model <id>`; `vmt config models` lists them):

| Model | Use | Price |
|---|---|---|
| `scribe_v3` (default) | most accurate for recorded audio | $0.20 / hour |
| `scribe_v2` | previous generation | $0.20 / hour |
| `scribe_v2_medical` | clinical audio | $0.20 / hour |

Prices are ElevenLabs' self-serve batch list prices as of 2026-11-17
([changelog](https://elevenlabs.io/docs/changelog/2026/11/17)); the cost shown
before a transcription is an estimate, not the bill. `scribe_v1` is retired
([ElevenLabs answers it with `scribe_v3`](https://elevenlabs.io/docs/changelog/2026/11/30)),
so a config that still names it is rejected with the list of available models.
Realtime models are not offered because vmt uploads whole recordings.

## Output formats

All enabled formats are generated from one API call, written as `{stem}.{ext}` under `output_dir`.

- **txt** — `[00:15] speaker_0: Hello`
- **md** — `- **00:15** speaker_0: Hello`
- **json** — structured: file, recorded_at, duration, engine, model, segments
- **csv** — `time,speaker,text`
- **xml** — `<transcription ...><segment .../></transcription>`

Once written, each output is an independent file. Editing one (`e` in the
preview) does not update the other formats, and transcribing the same recording
again rewrites every format and discards those edits. vmt therefore never does
that silently: the CLI and TUI prompts warn before it, and a run without a
prompt (`--yes`) refuses a transcribed recording unless `--overwrite` is given.

## Watch mode

`vmt watch` monitors the Voice Memos directory with `fsnotify`. When a new `.m4a` appears, it waits 2 s (debounce — Voice Memos writes incrementally), transcribes, writes output, and fires a macOS notification.

Watch only transcribes **pending** recordings. A write to a recording that is
already transcribed — trimming it in Voice Memos, or iCloud re-syncing it — is
logged and skipped, so watch never bills again or overwrites edited outputs. To
transcribe such a recording again, use `vmt transcribe <recording>` (which asks)
or `--yes --overwrite`.

Watch only sees recordings that appear while it is running. Recordings made
while the Mac was off, or before the launchd agent was installed, stay pending;
pick them up with `vmt transcribe --all`, which shows the count and total
duration before it bills.

`vmt watch --install` generates `~/Library/LaunchAgents/com.matsubo.vmt.watch.plist` and loads it with `launchctl`. Logs go to `~/Library/Logs/vmt/watch.log`.

## Alfred workflow

The `alfred-workflow/` directory has a skeleton `info.plist`. Suggested wiring in Alfred:

- Keyword trigger: `vm`
- Script Filter: `/usr/local/bin/vmt alfred {query}`
- Run Script on selection: `/usr/local/bin/vmt transcribe --yes {query}`
- Cmd modifier: `/usr/local/bin/vmt preview {query}`

Transcribed recordings show a `✓` icon; pending ones show a dash. Only pending
recordings can be actioned with `↵`, so selecting a transcribed one never
transcribes it again; `⌘↵` previews any recording.

A Homebrew install ships the plist at `$(brew --prefix vmt)/share/vmt/alfred-workflow`.

## Raycast

[`raycast-extension/`](raycast-extension/) is a Raycast extension: a searchable
list of recordings with a `✓`/`○` status mark, and an action panel on
**⌘K** for each one.

```
Search Voice Memos
┌──────────────────────────────────────────────────────────────────────┐
│ ✓  AI Moderator Meeting     2,730 chars   1h06m    3 months ago      │
│ ✓  Lunch notes                412 chars   15m23s   3 months ago      │
│ ○  Product review Q2                      45m12s   3 months ago      │
│ ○  Quick idea                             0m45s    3 months ago      │
└──────────────────────────────────────────────────────────────────────┘
                                                  ⌘K  Actions
```

`↵` views the transcript or transcribes a pending recording; `⌘C` copies,
`⌘O` opens it, and `⌘⇧F` reveals it in Finder. "Transcribe Again" (in `⌘K`)
asks before it replaces the outputs. A dropdown
filters to transcribed or pending.

It has been submitted to the Raycast Store
([raycast/extensions#33991](https://github.com/raycast/extensions/pull/33991)).
Until it is listed, import it locally:

```bash
cd raycast-extension
npm install
npm run dev        # imports into Raycast and watches for changes
```

The extension stays in Raycast after you stop `npm run dev`. Run it again to
pick up code changes.

**Raycast needs Full Disk Access** (see below) or every command fails. See
[raycast-extension/README.md](raycast-extension/README.md) for details.

The extension shells out to `vmt list --json`, whose shape is a contract
declared in [`internal/listing`](internal/listing/listing.go): each recording
carries its status (transcribed or pending), character count, and absolute paths to every
written format.

Before its first vmt command in a session, the extension refuses a vmt older
than 0.6.0 (see [`version.ts`](raycast-extension/src/version.ts)). It reads
`vmt --version` (`vmt version <semver>`, set from the release tag by
`.goreleaser.yml`); a vmt that predates `--version`, or a development build,
passes only if `vmt transcribe --help` lists `--overwrite`, the flag 0.6.0
added.

`raycast-extension/` is published as-is to raycast/extensions, where its README
is the Store page, so it holds only what Store users run. Its tests live in
`raycast-extension-tests/`:

```bash
bun test raycast-extension-tests   # pure logic: output selection, error mapping, version gate (repo root)
cd raycast-extension
npm run build      # ray build: type-checks and bundles
npm run lint       # ray lint
npm run publish    # pushes the current extension to its raycast/extensions PR
```

## Data source

`vmt` reads the macOS Voice Memos SQLite DB at:

```
~/Library/Group Containers/group.com.apple.VoiceMemos.shared/Recordings/CloudRecordings.db
```

Audio files (`.m4a`) live in the same directory. If the file is missing, `vmt` returns `no Voice Memos recordings found`.

**The DB is opened in read-only mode.** `vmt` never writes to Voice Memos data.

### Full Disk Access

That directory is TCC-protected, so macOS only lets apps with **Full Disk
Access** read it. The grant is per calling app, not per binary: `vmt` works from
a Terminal that has it and fails when launched from one that does not — Raycast,
Alfred, or a launchd agent.

```
System Settings → Privacy & Security → Full Disk Access → add the app, then relaunch it
```

Without the grant, `vmt` reports:

```
Error: macOS denied access to the Voice Memos database — grant Full Disk Access …
```

## Architecture

```
cmd/vmt/main.go             — entrypoint
internal/
  voicememos/               — SQLite reader
  engine/                   — Engine interface, Model (id + hourly price)
    catalog/                — which Engines exist, their Models, building the configured one
    elevenlabs/             — ElevenLabs Scribe client and its Models
  formatter/                — txt/md/json/csv/xml output + output paths
  listing/                  — `vmt list --json` contract
  config/                   — JSON config + env var overrides
  alfred/                   — Alfred Script Filter JSON
  watcher/                  — fsnotify + debounce + launchd
  cli/                      — cobra commands
  tui/                      — bubbletea screens
raycast-extension/          — Raycast extension (TypeScript, consumes list --json)
raycast-extension-tests/    — bun tests for the extension's pure logic
```

Adding a new STT engine:

1. Create `internal/engine/<name>/client.go` implementing the `Engine` interface, with its `Models` list (default first).
2. Add an entry to `definitions` in `internal/engine/catalog/catalog.go`.
3. Add `engines.<name>.*` to config.

## Development

```bash
make build           # build to bin/vmt
make test            # go test ./...
make lint            # golangci-lint run ./...
```

Domain terms used in code and docs are defined in [GLOSSARY.md](GLOSSARY.md);
architectural decisions are recorded in [docs/adr/](docs/adr/).

Minimum test coverage per package: 80 %. Golden-file tests for formatters, in-memory SQLite for voicememos, httptest for the ElevenLabs client.

## License

MIT
