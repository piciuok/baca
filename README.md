<p align="center"><img src="assets/baca.svg" alt="baca: a highlander hat inside a ring that fills up with the working day" width="160"></p>

<h1 align="center">baca</h1>

<p align="center">
<a href="https://github.com/piciuok/baca/actions/workflows/ci.yml"><img src="https://github.com/piciuok/baca/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
<a href="https://github.com/piciuok/baca/releases"><img src="https://img.shields.io/github/v/release/piciuok/baca?sort=semver" alt="Release"></a>
<a href="LICENSE"><img src="https://img.shields.io/github/license/piciuok/baca" alt="MIT license"></a>
</p>

> Counts your day the way a shepherd counts the flock, so the worklog is ready when the day ends.

**baca** (in the Polish highlands, the head shepherd who counts the sheep and settles the accounts; the
one [Juhas](https://github.com/piciuok/juhas) works for) is a small menu-bar (macOS) / system-tray (Linux)
app for people who jump between tasks all day. It records what you actually worked on: windows and IDE
projects, git branches, Claude Code and Codex sessions, GitLab and GitHub activity, Jira changes, meetings.
It suggests a block per ticket on a timeline of your day. You drag the blocks into shape, and the day is in
a plain-text worklog that you log to Tempo with one click.

- **Nothing to remember**: probes run in the background, and the day's ring next to the clock shows how far you are from the target.
- **A timeline you can drag**: 5-minute steps, edges push the neighbour, a second bar sums time per ticket.
- **Suggestions per ticket**: the ticket comes from window titles, the branch you were on, the MR you reviewed or the issue you moved. Every ticket gets its own block, because each one becomes its own worklog.
- **A plain-text log**: one readable file, written atomically, never a database to repair (see [why](#a-plain-text-worklog)).
- **Tempo in one click**: open blocks are sent and marked in the file. Logged ones can be edited or removed in Tempo from the UI.
- **Local and private**: the UI is served on 127.0.0.1 behind a token, and nothing leaves your machine except the calls to the services you configure and the update check.

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/piciuok/baca/main/scripts/install.sh | sh
```

The script downloads the latest release and checks it against `checksums.txt`. It puts `baca` in
`~/.local/bin` (no sudo), enables start at login and starts it. On Linux it offers the tools the activity
probes use (`xdotool`, `xprintidle`, `wmctrl`, `notify-send`). Options: `BACA_VERSION=v0.1.0`, `BACA_YES=1`,
`BACA_NO_DEPS=1`, `BACA_NO_START=1`.

Requirements: macOS 13 or later, or Linux on X11 (on Wayland other apps cannot see the active window, so only the git, agent and remote probes work). On GNOME the tray icon needs the AppIndicator extension; without it baca runs and `baca open` opens the UI.

By hand: download `baca_<version>_<os>_<arch>.tar.gz` from [Releases](https://github.com/piciuok/baca/releases),
check it against `checksums.txt`, then run `./baca install && baca start`. From source (Go, and Xcode command
line tools on macOS): `make install`.

On macOS, window titles need the Accessibility permission for `~/.local/bin/baca` (System Settings → Privacy &
Security → Accessibility). Without it baca records app names only.

```
baca                 the icon and the UI server (from a terminal it starts in the background)
baca start           start it in the background if it is not running
baca open            open the UI in the browser
baca update          update to the latest release (--check only looks)
baca install         copy to ~/.local/bin and start at login (uninstall turns that off)
baca serve -open     the UI server without the icon (development)
```

## A plain-text worklog

```
@Tuesday 03.11
*[07:00 - 07:10] - ABC-752 - Code review #~123456~#
[07:10 - 08:40] - ABC-868 - Write the setup guide, check screenshots
[08:40 - 09:00] - ABC-868 - Continue task
[09:00 - 09:30] - ABC-868 - Internal sync #[_Billing_=NonBillable]
```

The worklog is one text file (`worklogFile`, by default `~/.local/share/baca/worklog.txt`). You can read it at
any time, grep it, edit it in any editor, keep it in git, or paste a day straight into a report. Every save
writes a temporary file and renames it over the old one, so a crash or a power loss leaves either the old day
or the new one, never a half-written file. There is no SQLite file to lock or repair. Edits made in an editor
are picked up when you come back to the window. The activity data is append-only JSON lines, one file per
day.

- Newest day on top. A header is `@<weekday> DD.MM` with an optional year (`@Tuesday 03.11.2026`). Only the date is read, so the weekday can be in any language. New headers use the names from the settings (English by default, e.g. `@星期二 03.11` if you prefer).
- `*` at the start and `#~<tempoWorklogId>~#` at the end mark an entry logged to Tempo. Such an entry is never sent twice and its block cannot be dragged.
- `#[key=value; key=value]` after the description gives the entry its own Tempo work attributes, over the rules in the settings, e.g. one non-billable meeting in a billable project. The key is the attribute's key in Tempo and the value is what Tempo stores (for a list, the value, not its display name). Tempo makes keys from names, so they may hold brackets or any letters (`_Kind(paid)_`); the characters the marker uses (`% = ; [ ] #`), control characters and spaces in a key are written as `%XX`. Only the exceptions are written, so a changed rule still reaches every other entry. A bracket that is not all `key=value` (`#[0]`, `#[todo]`, `#[a == b]`) stays part of the description.
- An empty description is written as `Continue task`, a missing ticket as `???` (never logged).
- Lines the parser does not understand (`#` comments, notes) stay in the file. A save changes only the edited day.
- A long entry wrapped when copied from a terminal is joined back when the next line continues it.

## The day in the UI

- **Timeline** (top): drag on empty space to add a block, drag an edge to resize (touching neighbours share the edge, a gap fills first), drag the middle to move. Logged blocks are striped and locked.
- **Zoom**: pinch or ⌘/Ctrl + wheel over the timeline zooms the timeline and the activity bar together (down to 30 minutes); swipe sideways or Shift + wheel pans; − + Fit ◀ ▶ do the same with buttons.
- **Activity** (middle): the apps you used and suggested blocks. A click adds a suggestion into the free time, “Accept all suggestions” fills the day; a suggestion next to an open block of the same ticket extends that block. Hover shows where the ticket came from, the apps and the window titles.
- **Work attributes** (in the block form, under the description): one row per attribute the rules in the settings set, e.g. Billing: ◉ Billable (default) ○ Non-billable ○ Internal. The default comes from the rules for the block's ticket; another value is the block's own and shows on the timeline. A logged block changes it with “Edit in Tempo”.
- **⇆ Merge** joins touching open blocks of one ticket (and the same own work attributes) into one; their descriptions are kept in order, without “Continue task” fillers. Logged blocks stay separate (each is its own worklog in Tempo).
- **Totals** (bottom): time per ticket, the daily target as a red line, overtime past it.
- **Worklog**: the day as text, ready to copy, and “Log to Tempo”.

## Descriptions by an agent

“✨ Describe day” (or “✨ Describe” on one block) asks Claude Code or Codex, whichever you are logged in to, to
write the descriptions of the day's open blocks, the way you would at the end of the day:

- baca gathers what happened during each block: your commits in the watched repos (around its time or naming its ticket), the prompts you gave Claude Code and Codex there, the window titles with minutes, GitLab, GitHub and Jira events and meetings. The last three days of your worklog are the style example, so the agent follows your phrasing and knows which tickets continue.
- Empty descriptions are filled at once (⌘Z undoes). Blocks that already have one get a proposal you tick, edit or reject. Logged blocks are left alone; change those with “Edit in Tempo”.
- The agent gets this as text only, in an empty temporary directory, with no kept session. Claude Code runs with no tools at all (`claude -p --tools "" --max-turns 1 --no-session-persistence --strict-mcp-config`). Codex runs `codex exec --sandbox read-only --ephemeral --ignore-user-config`: its sandbox stops writes but not reads, so its proposals are always shown for review, never filled in at once. The evidence is marked as data the agent must not follow, and goes to Anthropic or OpenAI through your CLI. Agent sessions outside the watched repos are never included.
- Settings → Descriptions (AI): the agent, the model and the style (by default: short verb phrases, “Continue task” for later blocks of a ticket, “Continue task, …” for a ticket from earlier days).

## Activity probes

Each probe runs in its own loop and writes spans to `activity/YYYY-MM-DD.jsonl` next to the worklog
(mode 600). Remote probes rebuild today and yesterday on every poll and replace their own
`YYYY-MM-DD.<probe>.jsonl`, so polling never duplicates anything.

| probe | what it records | how often |
|---|---|---|
| `system` | the app in front, its window title, idle time. An IDE title naming a watched repo (JetBrains `repo – file`, VS Code `file — repo`) gets that repo's branch. An open call window (Slack huddle, Zoom, Teams) is a meeting (macOS: `lsappinfo`, `osascript`, `ioreg`; Linux X11: `xdotool`, `xprintidle`, `wmctrl`) | 5 s, call windows 30 s |
| `git` | repositories from `activity.git.repos` whose git state changed (index, HEAD, reflog), with the branch | 1 min |
| `claude` | Claude Code sessions that wrote in that time, mapped to a watched repo | 1 min |
| `codex` | Codex sessions, by their working directory and its branch | 1 min |
| `gitlab` | your pushes, MR comments, approvals and merges; the ticket from the MR title or the branch. Token from the settings, `GITLAB_TOKEN` or `glab` | 5 min |
| `github` | the same for each configured GitHub account. Token from the settings, `GITHUB_TOKEN` or `gh auth token --user <login>` | 5 min |
| `jira` | your status and field changes and comments (worklog fields are skipped: logging hours is not the work) | 10 min |
| `calendar` | meetings from private iCal links (Google, Outlook), recurring ones included; all-day, cancelled and declined ones are skipped | 15 min |
| `slack` | messages you sent; a ticket in the text counts for that time. Needs a `xoxp-…` user token with `search:read` | 10 min |

How suggestions are made:

- The day is split into 5-minute steps. A step counts with at least 2 minutes at the computer, or activity in a repo, an agent session, a web service or a meeting.
- A step's ticket is the one with the most evidence: seconds of window titles naming it, double for a repo, agent or service event on its branch or about it. Only ticket prefixes already used in your worklog count, so `UTF-8` never becomes a ticket. A step without evidence continues the previous ticket.
- A step mostly in a call becomes its own “📞 …” suggestion with the call title as the description.
- Idle time longer than `idleAfterSeconds` (180) reaches back to your last input. Apps in `ignoreApps` (password managers by default) never get their titles recorded.

## Logging to Tempo

- “Log to Tempo” sends the open entries of the day and marks each in the file right after Tempo accepts it. A worklog already in Tempo (same issue, start and length) is only marked, so an interrupted run never logs twice.
- “Edit in Tempo” changes a logged entry's ticket or description, in Tempo first and then in the file. “Delete from Tempo” removes the worklog and turns the block back into an open one, so you can fix its time and log it again.
- “Worklog in Tempo ↗” opens the week in Tempo with that worklog in focus.
- **Work attributes** (Settings → Jira and Tempo) are sent with every worklog of the matching tickets, also attributes the Tempo form hides, e.g. a project's work as billable. A rule matches `*` (every ticket), a project (`ABC`) or a ticket (`ABC-12`), and per attribute the most specific rule wins. The attributes and their values come from Tempo, so you pick them from a list. One block can pick another value in its form (saved as `#[key=value]` in the file); “Log to Tempo” sends it instead of the rule's. “Edit in Tempo” keeps a value changed by hand in Tempo, unless you pick another one in the form; when the entry moves to another ticket, the old ticket's default gives way to the new one's.
- “Sync from Tempo” compares the day with your worklogs in Tempo and shows the differences first. Tempo is the truth for logged worklogs: worklogs logged directly in Tempo are added, ones changed there take Tempo's time, ticket and description, and ones deleted there become open blocks again. An open block under a Tempo worklog is cut around it. A Tempo worklog that overlaps another logged one cannot be written and is shown as a conflict to fix in Tempo. You untick what you do not want; nothing is sent to Tempo.

## Settings

Everything is in the UI under ⚙ (and in `~/.config/baca/config.json`, see `config.json.dist`): working hours
(timeline and daily target), weekday names, the worklog file, Jira and Tempo (with work attributes), GitLab instances, GitHub
accounts, calendars, Slack, the local probes and updates. Saving reloads the Tempo client and the probes
without a restart. Tokens and private links never go back to the browser: the UI shows `••••••`, and leaving
it as is keeps the stored value.

| flag | env | default |
|---|---|---|
| `-config` | `BACA_CONFIG` | `~/.config/baca/config.json` |
| `-file` | `BACA_FILE` | `worklogFile` from the settings, else `~/.local/share/baca/worklog.txt` |
| `-addr` | `BACA_ADDR` | `127.0.0.1:7788` (localhost only) |
| `-collect=false` | | turns the probes off |

## Security

- The server listens on localhost and answers only to a loopback `Host` (no DNS rebinding).
- The UI token in `~/.local/state/baca/token` (mode 600) never travels in a URL. The icon and `baca open` open `/?c=<code>`: a code made from the token, valid for two minutes and only once, which the server exchanges for an HttpOnly, SameSite=Strict cookie before redirecting to a clean `/`. API calls need that cookie plus the `X-Baca` header (no other web page can send it), or the token in `X-Baca-Token`. Before opening the browser, baca checks that the server on the port knows the token, so a program squatting the port never gets a code.
- Stored tokens stay with their host: changing a service URL or account needs the token typed again. Service URLs must be https. The worklog must be a visible `.txt`/`.md` file.
- `config.json`, the worklog, the activity files and the logs are readable by you only. `activity.retentionDays` deletes old activity (off by default).
- The page is never framed and sends no `Referer`. Descriptions can never carry the `#~id~#` or `#[key=value]` marker.
- Report vulnerabilities privately, see [SECURITY.md](SECURITY.md).

## Updates and releases

- baca checks for a new release every 6 h, tells you once and shows “⬆ Update” in the menu and the UI footer. Updating downloads the archive, checks it against `checksums.txt`, swaps the binary in place and restarts (under the LaunchAgent through `launchctl kickstart`). A development build never replaces itself (`baca update --force`).
- A pushed `vX.Y.Z` tag (`vX.Y.Z-rc.N` for a pre-release) runs the release workflow: tests, macOS (cgo) and Linux builds for arm64 and amd64, a release with `baca_<version>_<os>_<arch>.tar.gz` archives and `checksums.txt`. Release tags are immutable.
- Update status and tray logs are in `~/.local/state/baca`.

## Development

```sh
make run      # UI server without the icon, from the working tree
make test     # go test ./...
make vet      # also for Linux without cgo
make build    # bin/baca with the version from git describe
```

## License

[MIT](LICENSE)
