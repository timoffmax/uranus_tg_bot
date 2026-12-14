---
paths:
  - "service/detection/**"
---

# Trigger detection (`service/detection/`)

`IsAnusMention(text)` is the trigger detector the whole bot revolves around. It is not a single regex; changing it without reading the tests will break something non-obvious.

## Tests are the contract

- Four table-driven test files, all running through `runMentionCases`:
  - `anus_mention_test.go`: hand-written baseline;
  - `anus_mention_corpus_test.go`: generated multilingual corpus;
  - `anus_mention_adversarial_test.go` and `anus_mention_regression_test.go`: from adversarial rounds where each case was empirically confirmed against an earlier revision.
- `TestIsAnusMentionAdversarialIntendedBehavior` records the accepted trade-offs. Read it before "fixing" an apparent miss.
- Extend the tests before touching the patterns: nearly every constant exists to keep some specific case passing, and the two directions genuinely pull against each other.
- Run the suite: `go test ./service/detection/ -run TestIsAnusMention -v` (needs no DB or network).

## Layer 1: `normalizedVariants`

- Returns two strings, and every pattern runs against both:
  - composed: NFKC + lowercase + drop `\p{Cf}` + a homoglyph rune map;
  - stripped: NFKD + lowercase + drop `\p{M}` and `\p{Cf}` + the same map.
- Both are needed. Trap: NFKD decomposes `й` into `и`+breve and `ё` into `е`+diaeresis, so stripping marks alone silently rewrites Cyrillic letters and every word form ending in `й` stops matching. The stripped variant defeats zalgo and accented `ânus`; the composed one keeps real letters intact.
- Dropping `\p{Cf}` (except U+202E, needed for the RTL-override check) means zero-width characters can neither hide the word nor glue two words together.
- The rune map covers lookalikes with no decomposition: Greek α/ν/σ/κ/ο, Armenian ո/ս, small-caps ᴀ/ɴ/ᴜ/ꜱ, emoji letters 🅰🅽🆄🆂, Cyrillic ѕ, U+2800/U+1680 → space, and Hangul fillers dropped (NFKD turns U+3164 into U+1160, so the map lists the decomposed forms).

## Layer 2: the word scan (`hasMentionWord`)

- The path for unobfuscated mentions. It walks every `\p{L}+` word and accepts only what matches a closed word-form whitelist: `cyrAnusWordRegex` (optional intensifier prefix + `[ая]+н+у+с+` + a closed ending list), `latinAnusWordRegex`, and the очко pair.
- Closed is the whole point: an open-ended "word contains анус" rule fires on `останусь`, `ебанусь`, `дістануся`, `Занусси`, `Дануся`, `Адрианус`, and `противотетанусная`, all everyday traffic.
- The ending list is likewise explicit rather than "н plus any letters", which had swallowed `ануснова` and `анусними`; the bare `о` ending is absent so `анусо мной` stays innocent.

## Layer 3: obfuscated-candidate validation (`isAnusWordMention`, `isOchkoMention`)

- Pattern families for leet, punctuation-separated, fully-separated (`symGap`), spaced-out (`spaceGap`), and censored (`а**с`) spellings.
- A candidate whose whole word the pattern also matches on its own carries no obfuscation, so it is left to the word scan; that keeps `анусядь` and `Anushka` innocent.
- The rest need only script consistency. Script folding applies only to mixed-script words, because folding Latin `annus` into Cyrillic would match the stretched-н rule.

## Position-aware separator classes

The subtlest part of the file.

- Every innocent collision found in testing puts its separator at the `u|s` boundary (`а-ну-сядь`, `Ану,сідай`, `а...ну...с работы еду`, `ану*сам`, `Ану😡сядь`, `anu.singh@gmail.com`, `ANU's`, `AN/USC-38`), while deliberate dodges split anywhere (`а-нус`, `ан.ус`).
- So `decoTailSep` is empty and punctuation is allowed at the head and middle boundaries only. Spellings decorated at every boundary (`а*н*у*с`, `a🍑n🍑u🍑s`) are caught by `symGap` instead.
- `spaceGap` accepts only whitespace and pictographs, since operators and commas would match ordinary code (`a, n, u, s`, `if (a > n && u < s)`).
- The Latin `symGap` additionally bars the comma (`print(a,n,u,s)`); the Cyrillic one need not.
- The censored patterns are Cyrillic-only, because the Latin equivalents collide with shell globs and typo corrections (`ls an*`, `i said an* not a`).
- A masked middle letter must end the word (`@ан_сергеев`, `an_size`).
