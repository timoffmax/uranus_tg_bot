# Architecture

Flow: `main.go` → `app.Run()` → `app/updates.go:listenForUpdates()`. This is an infinite long-polling loop that calls Telegram `getUpdates` with an offset and dispatches each update to `processUpdate()`. A failed `getUpdates` (transport error or non-200 answer) sets `GetUpdates.Err`, and the loop waits 5 s instead of crashing. The DB pool stays open between batches.

- `model/api/request/`: hand-rolled Telegram Bot API client (no SDK).
  - `authorized_request.go` builds URLs from `https://api.telegram.org/bot{{token}}/{{method_name}}`.
  - GET payloads are serialized to querystrings via `url` struct tags (go-querystring); POST payloads as JSON.
  - Each API method has a wrapper struct in `request/message/`, `request/command/`, or `request/other/`. Its `New*()` constructor sends the request immediately and stores the decoded result in `ResponsePayload`.
  - Request payload structs live in `request/payload/`.
- `model/api/response/`: Telegram response structs (`TgUpdate`, `TgMessage`, `TgChat`, `TgUser`, …).
- `service/detection/`: `IsAnusMention(text)`, the trigger detector. Three layers: `normalizedVariants` (two normalized forms of the text), the closed word-form scan (`hasMentionWord`), and obfuscated-candidate validation (`isAnusWordMention`, `isOchkoMention`). Its behavior is pinned by four table-driven test files.
- `database/`: GORM + Postgres. A package-level singleton `DbConnection` is created in `init()`, and `init()` also runs `AutoMigrate`. There are no migration files: the schema is derived from the structs in `database/entity/`.
- `service/db/`: query helpers per entity (e.g. `GetPreviousAnusMessage(chatId)`, `CreateAnusMessage`).
- `config/env.go`: env-var getters; loads `.env` via godotenv in `init()`.

Chats are distinguished by `ChatId` stored as a string; message timestamps come from GORM's `CreatedAt`.
