# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

A joke Telegram bot for a private chat of friends. It long-polls Telegram for messages, detects mentions of "anus" (including obfuscated latin/cyrillic lookalike spellings and the word "очко") via regex, replies with how much time passed since the previous mention in that chat, and records the mention in Postgres.

Note: the Go module is named `github.com/timoffmax/vocabulary-bot` for historical reasons — all internal imports use that path even though the repo is `uranus_tg_bot`.

## Commands

```sh
cp .env.dist .env        # then fill in TG_BOT_TOKEN and DB_* values
go mod download
go mod vendor
go build -o anus-bot .   # build
./anus-bot               # run (requires .env and a reachable Postgres)
go test ./...            # run tests (the detection suite needs no DB or network)
```

There is no linter config, Makefile, or CI. The compiled binary `anus-bot` is tracked in git, so a rebuild shows up as a modified file — on the server too, which is why the deploy script discards it before pulling.

## Deploying

`./bin/deploy` (or `--restart-only` to just bounce the service). It needs `bin/deploy.conf`, gitignored because it holds server details — copy `bin/deploy.conf.sample` and fill it in.

The script SSHes to the box, fast-forwards `/var/www/uranus_tg_bot` to `origin/master`, re-vendors, builds, and runs the test suite **before** swapping the live binary, keeping the old one as `anus-bot.previous`. It restarts `tg-anus-bot.service` (note the name — the unit is still described as "Vocabulary bot") and rolls back automatically if the service doesn't come up. Go lives at `/usr/local/go/bin` there and is not on the default non-login `PATH`, which is why the script exports it.

The bot runs as user `tgbot` from a `.env` on the server that is not in git.

## Architecture

Flow: `main.go` → `app.Run()` → `app/updates.go:listenForUpdates()` — an infinite long-polling loop calling Telegram `getUpdates` with an offset, dispatching each update to `processUpdate()`. A failed `getUpdates` (transport error or non-200 answer) sets `GetUpdates.Err`, and the loop waits 5 s instead of crashing. The HTTP client timeout (`request.HttpClientTimeout`) must stay above the long-poll timeout. The DB pool stays open between batches.

- **`model/api/request/`** — hand-rolled Telegram Bot API client (no SDK). `authorized_request.go` builds URLs from `https://api.telegram.org/bot{{token}}/{{method_name}}`; GET payloads are serialized to querystrings via `url` struct tags (go-querystring), POST payloads as JSON. Each API method has a wrapper struct in `request/message/`, `request/command/`, or `request/other/` whose `New*()` constructor **sends the request immediately** and stores the decoded result in `ResponsePayload`. Request payload structs live in `request/payload/`.
- **`model/api/response/`** — Telegram response structs (`TgUpdate`, `TgMessage`, `TgChat`, `TgUser`, …).
- **`service/detection/`** — `IsAnusMention(text)`, the trigger detector the whole bot revolves around. It is not a single regex; changing it without reading the tests will break something non-obvious. Three layers:

  1. **`normalizedVariants`** — returns **two** strings, and every pattern runs against both. The *composed* one is NFKC + lowercase + drop `\p{Cf}` + a homoglyph rune map; the *stripped* one is NFKD + lowercase + drop `\p{M}` and `\p{Cf}` + the same map. Both are needed, and this is a trap worth knowing: NFKD decomposes `й` into `и`+breve and `ё` into `е`+diaeresis, so stripping marks alone silently rewrites Cyrillic letters and every word form ending in `й` stops matching. The stripped variant is what defeats zalgo and accented `ânus`; the composed one keeps real letters intact. Dropping `\p{Cf}` (except U+202E, needed for the RTL-override check) means zero-width characters can neither hide the word nor glue two words together. The rune map covers lookalikes with no decomposition: Greek α/ν/σ/κ/ο, Armenian ո/ս, small-caps ᴀ/ɴ/ᴜ/ꜱ, emoji letters 🅰🅽🆄🆂, Cyrillic ѕ, U+2800/U+1680 → space, and Hangul fillers dropped (NFKD turns U+3164 into U+1160, so the map lists the *decomposed* forms).
  2. **The word scan** (`hasMentionWord`) — the path for unobfuscated mentions. It walks every `\p{L}+` word and accepts only what matches a **closed word-form whitelist**: `cyrAnusWordRegex` (optional intensifier prefix + `[ая]+н+у+с+` + a closed ending list), `latinAnusWordRegex`, and the очко pair. Closed is the whole point — an open-ended "word contains анус" rule fires on `останусь`, `ебанусь`, `дістануся`, `Занусси`, `Дануся`, `Адрианус`, and `противотетанусная`, all everyday traffic. The ending list is likewise explicit rather than "н plus any letters", which had swallowed `ануснова` and `анусними`; and the bare `о` ending is absent so `анусо мной` stays innocent.
  3. **Obfuscated-candidate validation** (`isAnusWordMention`, `isOchkoMention`) — pattern families for leet, punctuation-separated, fully-separated (`symGap`), spaced-out (`spaceGap`), and censored (`а**с`) spellings. A candidate whose *whole word* the pattern also matches on its own carries no obfuscation, so it is left to the word scan; that is what keeps `анусядь` and `Anushka` innocent. The rest need only script consistency, and script folding applies **only** to mixed-script words, because folding Latin `annus` into Cyrillic would match the stretched-н rule.

  The separator classes are deliberately **position-aware**, the subtlest part of the file. Every innocent collision found in testing puts its separator at the `u|s` boundary — `а-ну-сядь`, `Ану,сідай`, `а...ну...с работы еду`, `ану*сам`, `Ану😡сядь`, `anu.singh@gmail.com`, `ANU's`, `AN/USC-38` — while deliberate dodges split anywhere (`а-нус`, `ан.ус`). So `decoTailSep` is **empty** and punctuation is allowed at the head and middle boundaries only; spellings decorated at *every* boundary (`а*н*у*с`, `a🍑n🍑u🍑s`) are caught by `symGap` instead. `spaceGap` accepts only whitespace and pictographs, since operators and commas would match ordinary code (`a, n, u, s`, `if (a > n && u < s)`), and the Latin `symGap` additionally bars the comma (`print(a,n,u,s)`) where the Cyrillic one need not. The censored patterns are Cyrillic-only, because the Latin equivalents collide with shell globs and typo corrections (`ls an*`, `i said an* not a`). A masked middle letter must end the word (`@ан_сергеев`, `an_size`).

  Four table-driven test files are the contract, all running through `runMentionCases`: `anus_mention_test.go` (hand-written baseline), `anus_mention_corpus_test.go` (generated multilingual corpus), `anus_mention_adversarial_test.go`, and `anus_mention_regression_test.go` (both from adversarial rounds where each case was empirically confirmed against an earlier revision). `TestIsAnusMentionAdversarialIntendedBehavior` records the accepted trade-offs — read it before "fixing" an apparent miss. Extend the tests before touching the patterns: nearly every constant exists to keep some specific case passing, and the two directions genuinely pull against each other.
- **`database/`** — GORM + Postgres. A package-level singleton `DbConnection` is created in `init()`, and `init()` also runs `AutoMigrate` — so merely importing the `database` package connects to Postgres and migrates; the app cannot start without a live DB. There are no migration files: the schema is derived from the structs in `database/entity/`.
- **`service/db/`** — query helpers per entity (e.g. `GetPreviousAnusMessage(chatId)`, `CreateAnusMessage`).
- **`config/env.go`** — env-var getters; loads `.env` via godotenv in `init()`.

Chats are distinguished by `ChatId` stored as a string; message timestamps come from GORM's `CreatedAt`.
