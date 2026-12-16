# Description
Just for fun with very close friends

The bot watches chat messages and triggers on anus mentions in English, Russian, and Ukrainian
(anus/анус/очко), including declensions and obfuscated spellings — symbol separators, leetspeak,
mixed Latin/Cyrillic homoglyphs, spelled-out letters, self-censoring and coined compounds.
Everyday words that merely contain the same letters (останусь, Занусси, садочок, точка, очки,
manuscript, Uranus, AnyConnect) are deliberately left alone.

Detection lives in `service/detection`. Its behavior is pinned by ~600 table-driven test cases;
run them before changing anything there.

# Developing
1. `cp .env.dist .env`
2. `go mod download`
3. `go mod vendor`
4. `go build -o anus-bot .`

# Testing
- `go test ./...` — run all tests
- `go test ./service/detection/ -run TestIsAnusMention -v` — run the trigger detection suite

# Deploying
1. `cp bin/deploy.conf.sample bin/deploy.conf` and fill in the server details
2. Merge the change into `master` and push it
3. `./bin/deploy` from a clean `master` checkout that equals `origin/master` (the script refuses anything else) — pulls, builds and tests on the server, then swaps the binary and restarts the service
4. `./bin/deploy --restart-only` — restart without updating the code

The previous binary is kept as `anus-bot.previous`, and the script rolls back to it automatically
if the service fails to come up.
