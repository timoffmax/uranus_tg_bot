# CLAUDE.md

A joke Telegram bot for a private chat of friends. It long-polls Telegram for messages, detects mentions of "anus" (including obfuscated latin/cyrillic lookalike spellings and the word "очко") via regex, replies with how much time passed since the previous mention in that chat, and records the mention in Postgres.

Architecture map: `docs/ARCHITECTURE.md`. Detection internals load as `.claude/rules/detection.md` when you open `service/detection/`.

## Commands

```sh
cp .env.dist .env        # then fill in TG_BOT_TOKEN and DB_* values
go mod download
go mod vendor
go build -o anus-bot .   # build
./anus-bot               # run (requires .env and a reachable Postgres)
go test ./...            # run tests (the detection suite needs no DB or network)
go test ./service/detection/ -run TestIsAnusMention -v   # trigger detection suite only
```

- There is no linter config, Makefile, or CI.

## Deploying

- A deploy means: merge into `master`, push, then run `./bin/deploy` from a clean `master` checkout. The script refuses anything else.
- Deploy only when the user types `/deploy` (the `deploy` skill: `./bin/deploy`, or `--restart-only` to just bounce the service). The project hook asks for confirmation when a command names `bin/deploy` literally; it is a safety net, not a guarantee (a glob such as `bin/dep*` passes).
- The live service is `tg-anus-bot.service`, and it runs as user `tgbot`.

## Gotchas

- The Go module is named `github.com/timoffmax/vocabulary-bot` for historical reasons. All internal imports use that path even though the repo is `uranus_tg_bot`.
- The compiled binary `anus-bot` is tracked in git, so a rebuild shows up as a modified file. That happens on the server too, which is why the deploy script discards it before pulling. Locally, a rebuilt binary makes the deploy refuse; restore it with `git checkout HEAD -- anus-bot`.
- Importing the `database` package connects to Postgres and runs `AutoMigrate` in `init()`; the app cannot start without a live DB. There are no migration files: the schema comes from the structs in `database/entity/`.
- The `New*()` constructors of the request wrappers in `model/api/request/` send the request immediately.
- The HTTP client timeout (`request.HttpClientTimeout`) must stay above the long-poll timeout.
- `service/detection/` is not a single regex. Extend the tests before you touch the patterns.
