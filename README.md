<div align="center">

<img src="web/public/icon.svg" width="96" height="96" alt="Jellynfo logo">

# Jellynfo

**Who watched what, and when.**

Viewing history for your Jellyfin or Emby server, as timelines, answers and reports.

[![Release](https://img.shields.io/github/v/release/RollerSweet/jellynfo?label=release&color=2eb3a6)](https://github.com/RollerSweet/jellynfo/releases)
[![Build](https://img.shields.io/github/actions/workflow/status/RollerSweet/jellynfo/release.yml?branch=main&label=build)](https://github.com/RollerSweet/jellynfo/actions/workflows/release.yml)
[![Image](https://img.shields.io/badge/image-ghcr.io-8a80f5)](https://github.com/RollerSweet/jellynfo/pkgs/container/jellynfo)
![Platforms](https://img.shields.io/badge/platforms-amd64%20%7C%20arm64-e8c052)
[![License](https://img.shields.io/badge/license-AGPL--3.0-f06a45)](LICENSE)

[Quick start](#quick-start) ·
[Screenshots](#screenshots) ·
[Settings](#settings) ·
[Security](#security) ·
[API](#api) ·
[Development](#development)

<picture>
  <source media="(prefers-color-scheme: light)" srcset="docs/images/overview-light.webp">
  <img src="docs/images/overview.webp" alt="The overview page: four running streams and a timeline of who watched what today">
</picture>

</div>

## Features

- **Live now.** Every running stream: who, on which device, how far along, and whether the
  server has to transcode it and why.
- **Full history.** Filter by person, title, device, library, result or date by finishing a
  sentence. See it as a list, a day or a week.
- **Answers.** Common questions such as "when was this last played?" are already answered.
- **Playback health.** What plays directly, what gets transcoded, the reason, and what would
  stop it.
- **Clean-up.** Which titles nobody plays, and how much space they take. Jellynfo gives you
  the list and never deletes anything itself.
- **Insights and Rewind.** Habits, binges, shared taste, and a whole year in numbers.
- **Reports.** Build your own page of numbers, save it as PDF, PNG, HTML, CSV or JSON, or have
  it sent every day, week or month.
- **Alerts** through Discord, Slack, Telegram, ntfy, Gotify, Pushover or a webhook.
- **Brings your past along.** Imports from Jellystat, from the Playback Reporting plugin, and
  from what Jellyfin itself remembers.
- **Accounts for the household.** Administrators and viewers. A viewer can be limited to their
  own history.
- **Small and private.** One program and one PostgreSQL database, no tracking, dark and light
  theme, and a layout for phones.

## Screenshots

<sub>All titles, people and devices in these pictures are invented.</sub>

<table>
  <tr>
    <td width="50%"><img src="docs/images/live.webp" alt="Live now page with four streams"><br><b>Live now.</b> What is sent, what arrives, and why.</td>
    <td width="50%"><img src="docs/images/history.webp" alt="History page with a chart and a list of plays"><br><b>History.</b> Finish the sentence to filter it.</td>
  </tr>
  <tr>
    <td><img src="docs/images/library.webp" alt="Library page with posters sorted by when they were last played"><br><b>Library.</b> Every title, by when it was last played.</td>
    <td><img src="docs/images/answers.webp" alt="Answers page showing when a film was last played and by whom"><br><b>Answers.</b> Ask, instead of building a query.</td>
  </tr>
  <tr>
    <td><img src="docs/images/playback.webp" alt="Playback page with reasons for transcoding"><br><b>Playback.</b> Why videos get transcoded, and the fix.</td>
    <td><img src="docs/images/clean-up.webp" alt="Clean-up page with movies by size and time since the last play"><br><b>Clean-up.</b> Large files nobody watches.</td>
  </tr>
  <tr>
    <td><img src="docs/images/rewind.webp" alt="Rewind page with one bar for every day of the year"><br><b>Rewind.</b> The year, one bar a day.</td>
    <td><img src="docs/images/insights.webp" alt="Insights page comparing this year with last year"><br><b>Insights.</b> Patterns in what you own and watch.</td>
  </tr>
  <tr>
    <td><img src="docs/images/people.webp" alt="People page with one card per person"><br><b>People.</b> One page per person, and who shares whose taste.</td>
    <td align="center"><img src="docs/images/phone.webp" width="220" alt="The overview on a phone"><br><b>On your phone.</b></td>
  </tr>
</table>

## Quick start

You need Docker with Compose, and a Jellyfin or Emby server.

**1.** Get the files:

```bash
git clone https://github.com/RollerSweet/jellynfo.git && cd jellynfo
```

**2.** Make a `.env` file with random secrets:

```bash
./scripts/setup.sh
```

**3.** Start it:

```bash
docker compose up -d
```

**4.** Read the temporary password:

```bash
docker compose logs app
```

Open `http://<this machine>:5359`, sign in as `admin`, and choose your own password. The
temporary one then stops working. The page takes it from there: connect your server, and
bring your older history if you have any.

## Connect your server

All of this happens in the browser. There are three ways to connect Jellyfin:

| Way | What happens |
| --- | --- |
| **Quick Connect** | Type the code Jellynfo shows into Jellyfin. Nothing else to do. |
| **Administrator sign-in** | Name and password are used once, to make a key. The password is not stored. |
| **API key** | Make one in Jellyfin, under Dashboard, API keys. |

If Jellyfin runs on the same machine, use the address of the machine, such as
`http://10.0.0.10:8096`, or `http://host.docker.internal:8096`. `localhost` does not work,
because inside a container that is the container itself.

"Address for links" is what your browser opens when you click **Open in Jellyfin**. Set it
when you reach Jellyfin through another address than Jellynfo does. You can change it under
Settings, Servers.

### Bring your history

- **From Jellystat:** Settings, Older history. Either give the address of Jellystat and an
  API key from its settings, or upload a backup file it made. Both can be repeated; plays
  that are already here are not added twice.
- **From the Playback Reporting plugin:** Settings, Older history, one button.
- **From Jellyfin itself:** when each person last watched a title, and how often, is there
  from the first day without importing anything.

## Update

```bash
git pull && docker compose pull && docker compose up -d
```

The database is brought up to date on its own. What changed is on the
[releases page](https://github.com/RollerSweet/jellynfo/releases).

| Image tag | Follows |
| --- | --- |
| `latest` | Every release |
| `1.1` | Small updates of one version |
| `1.1.0` | Exactly this release |

## Settings

Everything is optional. Set it in `.env`; [`.env.example`](.env.example) explains each one.
After a change, run `docker compose up -d --force-recreate`.

| Name | Default | What it does |
| --- | --- | --- |
| `SECRET_KEY` | random, in the data volume | Encrypts stored keys and tokens |
| `POSTGRES_PASSWORD` | random | Between the app and its database |
| `JELLYNFO_PORT` | `5359` | Port on this machine |
| `JELLYNFO_BIND` | `0.0.0.0` | Address on this machine |
| `BASE_PATH` | none | For a proxy that serves it under a path |
| `TRUSTED_PROXIES` | none | Addresses of your reverse proxy |
| `ADMIN_USERNAME` | `admin` | Name of the first account |
| `TZ` | that of your browser at set-up | Time zone for days and hours |
| `JELLYFIN_URL`, `JELLYFIN_PUBLIC_URL`, `JELLYFIN_API_KEY` | none | Connects without the set-up page |
| `DATA_FOLDER`, `DATABASE_FOLDER` | Docker volumes | Folders to use instead |
| `POSTGRES_USER`, `POSTGRES_DB` | `jellynfo` | Choose before the first start |
| `GEOLITE_ACCOUNT_ID`, `GEOLITE_LICENSE_KEY` | none | Places for streams from elsewhere |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |

<details>
<summary><b>Behind a reverse proxy</b></summary>

<br>

Use https when Jellynfo can be reached from the internet. Set these in `.env`:

```
JELLYNFO_BIND=127.0.0.1
TRUSTED_PROXIES=172.18.0.0/16
```

`TRUSTED_PROXIES` is the address, or range, of your proxy. Without it everyone seems to have
the address of the proxy: the activity log can't tell visitors apart, and wrong passwords from
one of them make the others wait a little too. When it is missing, the About page and the log
name the address to enter.

`JELLYNFO_BIND=127.0.0.1` is for a proxy that runs on this machine itself. If it is a
container, leave it empty, or put both in one Docker network. To serve Jellynfo under a path,
set `BASE_PATH=/jellynfo` and let the proxy pass the path on unchanged. The proxy should send
`X-Forwarded-Proto`, so that the sign-in cookie is only used over https.

Live updates use a long-lasting connection (`/api/events`), so the proxy should not buffer it.
Traefik, Caddy and nginx work as they are; Jellynfo sends the header nginx needs.

</details>

## Backups

Jellynfo makes a backup every night and keeps the last seven, in its data volume. Download
them, make one now, or put one back under Settings, Backups.

A backup holds your history, settings and accounts. Keys and tokens inside it stay encrypted
with your `SECRET_KEY`, so keep a copy of `.env` in a safe place too.

Each backup is signed with that key. When you restore one that was made with another key, or
that someone changed, only the history and the settings are trusted: other accounts stay
switched off until you allow them, API keys are gone, alerts are off, and the server has to be
connected again.

## If something goes wrong

| What happened | What to do |
| --- | --- |
| Forgot your password | `docker compose exec app /jellynfo reset-password admin` shows a new temporary one |
| Lost the phone for the second step | The same command, or a backup code |
| `SECRET_KEY` was changed or lost | `docker compose run --rm app accept-new-key`, then connect your server again |
| Something looks odd | `docker compose logs app`, and Settings, Activity log |

## Security

- **Locked-down containers.** The app starts as root only to read the secret, then continues as
  a user without any rights, in a container without a shell where nothing but `/data` can be
  written. The database has no port on your machine and no way to the internet.
- **Secrets stay out of sight.** `.env` reaches the containers as a file only they can read, so
  `docker inspect` does not show its values.
- **Strong storage.** Passwords are stored as Argon2id. Keys of your server, tokens and two-step
  secrets are encrypted with AES-256-GCM. Session cookies and API keys are only stored as keyed
  hashes.
- **Careful sign-in.** Two-step sign-in, a list of signed-in devices, and a log of what was
  changed by whom. Wrong passwords make everyone who tries wait longer each time, but a browser
  you signed in with before is counted apart, so nobody can lock you out.
- **Password again for what matters.** Accounts, API keys, backups, and a new address for your
  server or an alert. Then not again for 15 minutes.
- **Limited API keys.** A key can only read, or start tasks. It stops working when the
  administrator who made it is no longer one.
- **Limited viewers.** A viewer who is limited to one person sees nothing of the others. Viewers
  open the reports you share with them, with the numbers they may see.
- **Nothing from elsewhere.** A strict content policy: the page loads nothing from other websites.

Jellynfo sends nothing about you anywhere. It only talks to your media server, to the addresses
you enter for alerts and imports, to MaxMind if you give it an account there, and to GitHub if
you switch on the check for newer versions in Settings.

## API

Make a key under Settings, API keys, and send it as `X-Api-Key`.

| Address | Gives |
| --- | --- |
| `GET /api/v1/live` | What is playing now |
| `GET /api/v1/summary?days=30` | Plays, hours, people, titles |
| `GET /api/v1/history?limit=100` | Plays, newest first |
| `GET /api/v1/titles?sort=last` | Titles with their last play |
| `GET /api/v1/people`, `GET /api/v1/libraries` | People and libraries |
| `POST /api/v1/tasks/sync` | Starts a task: `sync`, `quick`, `plugin` or `backup` |

## Development

You need Go 1.26 or newer and Node 24 or newer. Build the website first, because the program
carries it inside:

```bash
cd web && npm ci && npm run build
```

```bash
go test ./...
```

To run your own copy instead of the published image:

```bash
docker build -t ghcr.io/rollersweet/jellynfo:latest .
```

| Folder | What is in it |
| --- | --- |
| `cmd/jellynfo` | Start and command line |
| `internal/core` | Watching the server, tasks, alerts, backups, imports |
| `internal/web` | The HTTP API |
| `internal/report` | Reports and their files |
| `internal/store` | The database |
| `web` | The page, in Svelte |

### Contributing

Bug reports, ideas and pull requests are welcome. Pull requests run the same tests as `main`.

Every push to `main` that changes the app makes a new image and a release. The start of the
commit message sets the version and the place in the notes:

| Commit message | Version | In the notes under |
| --- | --- | --- |
| `feat: ...` | 1.2.3 to 1.3.0 | New features |
| `fix: ...` | 1.2.3 to 1.2.4 | Fixes |
| `feat!: ...` | 1.2.3 to 2.0.0 | Marked as breaking |
| anything else | 1.2.3 to 1.2.4 | Improvements, maintenance or other changes |

## License

[AGPL-3.0](LICENSE). You may use, change and share Jellynfo. If you share a changed version, or
let others use it over a network, you have to offer them its source code under the same license.

## Disclaimer

- **No warranty.** Jellynfo is provided as it is. As far as the law allows, its authors are not liable
  for any damage from using it. Sections 15 to 17 of the [license](LICENSE) say this in full.
- **Independent.** Jellynfo is not affiliated with or endorsed by Jellyfin, Emby, Jellystat, MaxMind or
  any other project or company named here. Names and trademarks belong to their owners and are only used
  to say what Jellynfo works with.
- **No media.** Jellynfo shows statistics about a server you already run. It does not provide,
  download or share films, series or music.
- **Your server, your responsibility.** Jellynfo records what people watch, when, and from which address.
  Whoever runs it decides what is kept, and has to tell those people and follow the privacy law that
  applies. The authors never receive any of it.
- **Places** are optional and need your own MaxMind account, under
  [their terms](https://www.maxmind.com/en/geolite2/eula). This product includes GeoLite Data created by
  MaxMind, available from https://www.maxmind.com. Places are rough, and not meant to find a person or a home.

Notices of the open source work inside are in [licenses.txt](web/public/licenses.txt), and in the app
under About. If you think something here uses your work without permission, please
[open an issue](https://github.com/RollerSweet/jellynfo/issues).
