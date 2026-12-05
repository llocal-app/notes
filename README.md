# Notes

[![Run on llocal](https://llocal.app/run.svg)](https://llocal.app/run/notes)

Notes a team keeps together. Anyone who can open the app adds a note, and everyone sees it
with who wrote it.

It is a small app on [llocal's kit](https://github.com/llocal-app/kit): one Go server, one
SQLite file and a page of plain HTML. It has no login of its own: whatever runs it signs
people in and tells it who is there.

An AI agent connected to llocal can read and add notes as the person who connected it, and
tick them off. The three `app.Tool` calls in `main.go` make it so: each names one of the routes
and says what it does, and the kit does the rest.

## Run it

On llocal, press the button above. llocal builds it, puts it behind sign-in at an address of
its own, and offers each new version as an update you choose to take.

On your own computer, with Go 1.24 or newer:

```bash
git clone https://github.com/llocal-app/notes && cd notes
go run llocal.app/kit/cmd/llocal-dev
```

Then open http://localhost:8000.

## What is in it

- `main.go`: the server and its routes.
- `db/migrations/`: the tables, one numbered file a change.
- `web/index.html`: the page.
- `llocal.json`: how it is built and started.

## Licence

MIT. See `LICENSE`.
