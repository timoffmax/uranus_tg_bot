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
