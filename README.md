# Honeydew 2

The record of your house: every room, what's in it, what it needs, and what's been done to it. When you move, the record stays with the house.

The home screen is your house in cross-section, drawn from your own rooms. A light is on in any room where something is due. A dark house means nothing needs you.

![The Honeydew home screen: a house in cross-section with the utility room lit, next to what's due today and in the next two weeks](docs/screenshots/home.webp)

Self-hosted, one container, one SQLite file. Open source under the AGPL-3.0.

## What's in it

- **Rooms and things.** Each has facts worth looking up later, like a filter size or a wall color. Search answers with the fact itself.
- **Upkeep** that comes round again, every few months or tied to a month. Setting up a house fills in a schedule for what you say it has.
- **Jobs** with an end, from a dripping faucet to finishing the attic, with steps, a budget and costs.
- **A timeline** of everything that's happened, written as you mark things done.
- **Papers and people.** Manuals, receipts, photos, and who to call.
- **Plans.** Draw a room to scale as a blueprint, over a scan or photo if you have one, and see what fits.
- **Guests.** A link for a house sitter, a tenant or a buyer. They see the rooms you pick and can report a problem, which becomes a job.
- **Labels** with a QR code to stick on the furnace, and a printable breaker directory.
- **Reminders** by phone notification or email, or through a calendar feed.
- **Claude.** An MCP server, so you can walk around the house and tell Claude what you see, or describe a room and have it draw the plan.
- **A house file.** Download the whole record as one zip. The next owner imports it into their own Honeydew, or opens `index.html` inside it and reads it in a browser. Costs and people can be left out.

One install is one household, with as many houses as you like.

## Why "2"

Honeydew 2 is a fresh start. The first Honeydew (November 2025 to May 2026) was planned as a hosted service with free and paid tiers, built as a Next.js app on Cloudflare Workers with separate workers for the API, notifications and Claude, and a sync engine to keep them in step. It taught us a few things this version is built on:

- **One household, one install.** A record of your house belongs with you. Honeydew 2 is self-hosted and open source, with no accounts to sell and no tiers.
- **Small enough to run at home.** Four services and a sync layer took more care than the house did. This version is one container and one SQLite file.
- **Start from the house.** The first version was lists of tasks, documents and contractors joined by links. Here rooms and things come first, and everything else hangs off them.
- **Handing the record on is the point.** Transferring a house to the next owner was going to be a paid extra. The house file does it for free, and opens in a browser without Honeydew at all.

## Running it

You need Docker. Set `APP_URL` to the address you'll open it at:

```shell
APP_URL=http://192.168.1.20:8000 docker compose up -d --build
docker compose logs honeydew
```

Open the address. The setup page asks for a code, which appears in the log once you've opened the page.

Behind a reverse proxy that handles HTTPS, set `APP_URL` to the https address and `TRUSTED_PROXIES` to the proxy's address or network, such as `172.16.0.0/12`.

### Email

Reminders and password resets can go out by email. Set these in a `.env` file next to `compose.yml`:

```ini
MAIL_MAILER=smtp
MAIL_HOST=smtp.example.com
MAIL_PORT=587
MAIL_USERNAME=you@example.com
MAIL_PASSWORD=an-app-password
MAIL_FROM_ADDRESS=you@example.com
```

### Phone notifications

These need an https address. On an iPhone, add Honeydew to your home screen and open it from there, then turn notifications on in Settings.

### Claude

Settings has the address to add as a custom connector. claude.ai connects from the internet, so it needs Honeydew at a public https address. Claude Code can connect from inside your network with a token from Settings:

```shell
claude mcp add --transport http honeydew https://house.example.com/mcp --header "Authorization: Bearer <token>"
```

If your public address is behind Cloudflare, turn off its AI bot blocking for that address, or it stops Claude before the request arrives.

### Home Assistant

Settings has a JSON address with how many lights are on and why:

```yaml
rest:
    - resource: https://house.example.com/calendar/<token>/status.json
      scan_interval: 900
      sensor:
          - name: House lights
            value_template: '{{ value_json.lights }}'
            json_attributes: [due, needs, rooms]
```

### Backups

Everything is in the `honeydew` volume: the SQLite database, the uploaded files in `papers`, and the app key in `.app_key`. Keep the volume on a local disk, because SQLite's locking doesn't work over NFS or SMB.

To back up while Honeydew runs, write a complete copy of the database first, then copy the volume:

```shell
docker compose exec honeydew entrypoint backup storage/app/backup.sqlite
```

To restore, put `papers` and `.app_key` back in an empty volume, with `backup.sqlite` renamed to `honeydew.sqlite`.

### A forgotten password

```shell
docker compose exec honeydew entrypoint member:password you@example.com
```

## Working on it

Honeydew is built with [Laravel for Go](https://laravel.com/go), Inertia, React and Tailwind. You need Go 1.27 and Node.js 22.

```shell
cp .env.example .env
npm install
go run . key:generate
go run . migrate
npm run dev
```

Reminders go out from the scheduler, `go run . schedule:work`.

`go test ./...` runs the tests, and `npm run check` lints and typechecks the frontend. `AGENTS.md` has the conventions.

## How it's built

Honeydew is written with a lot of help from AI coding agents, mostly [Claude Code](https://claude.com/claude-code). A person decides what gets built, tries each change, and merges every pull request, and CI runs the Go and frontend checks on each one. If something in the code looks odd, please open an issue.

## Contributing and security

Issues and pull requests are welcome; [CONTRIBUTING.md](CONTRIBUTING.md) explains how. Report a vulnerability privately as [SECURITY.md](SECURITY.md) describes, never in a public issue.

## License

Honeydew is open source under the [GNU Affero General Public License v3.0](LICENSE) (AGPL-3.0). Copyright 2026 [Hudsonville Digital Foundry](https://hudsonvilledigital.com).

You can use, copy, change, and host it. If you change it and let people use your changed copy over a network, offer them its source code under the same license.
