# Contributing to Honeydew

Thanks for helping. Honeydew is a [Laravel for Go](https://laravel.com/go) app with an Inertia, React, and TypeScript frontend. [AGENTS.md](AGENTS.md) describes the layout and the conventions, and the README's "Working on it" section gets it running.

## Issues

- A bug report helps most with what you did, what you expected, and what happened instead, plus your version (the image tag or commit) and how you run it.
- For a feature, say what you were trying to do around the house. Honeydew stays small on purpose: one household per install, one container, one SQLite file.

## Pull requests

- Keep a pull request to one change, and open an issue first for anything large.
- Run the checks CI runs: `gofmt -l .`, `go vet ./...`, `go test ./...`, `npm run types:check`, and `npm run check`.
- Add or change a feature test in `tests/feature` for behaviour you change.
- Anything you can do on a page should be something Claude can do over MCP too, through the same forms and rules. MCP tools never delete.
- Copy is plain and specific, in sentence case, with no em dashes or exclamation points.

## AI-assisted contributions

Most of Honeydew is written with AI coding agents, and contributions made that way are welcome. You're responsible for what you send: read the diff, run the checks, and say in the pull request if an agent wrote most of it.

## Security issues

Don't open a public issue for a vulnerability. [SECURITY.md](SECURITY.md) explains how to report one privately.

## License

By contributing, you agree that your contribution is licensed under the AGPL-3.0 ([LICENSE](LICENSE)), the same as the rest of Honeydew.
