package detection

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Leet and homoglyph classes, used only for spellings that carry some other
// obfuscation signal (a symbol, a digit, a mixed script). Plain letter-only
// words go through the morphology whitelists instead, so ordinary vocabulary
// like "останусь" or "AnyConnect" never reaches these.
const (
	charABroad  = `[aа@я4]`
	charNBroad  = `(?:[нh]+|n)`
	charUBroad  = `[uуy]`
	charSBroad  = `[sсc$5]`
	charOBroad  = `[оo0]`
	charChBroad = `(?:[ч4]+|ch)`
	charKBroad  = `[кk]`
)

// Letter-only classes for spelled-out and punctuation-separated spellings.
// Digits and leet substitutes are excluded here: separated digits assemble
// scores ("0:4 к 0:0") and ratings ("0,4кОм") rather than the word.
const (
	charASep    = `[aая]`
	charNSep    = `[nн]`
	charUSep    = `[uу]`
	charSSep    = `[sс]`
	charOSep    = `[оo]`
	charChSep   = `[ч]`
	charChPunct = `(?:[ч]+|ch)`
	charKSep    = `[кk]`
)

// Cyrillic-only classes for self-censored spellings. Censoring with asterisks
// is a Russian-language habit here, and the Latin equivalents collide with
// shell globs and typo corrections ("ls an*", "i said an* not a").
const (
	charACyr  = `[ая]`
	charNCyr  = `[н]`
	charUCyr  = `[у]`
	charSCyr  = `[с]`
	charOCyr  = `[о]`
	charChCyr = `[ч]`
	charKCyr  = `[к]`
)

const (
	// wordStart/wordEnd anchor matches to word boundaries so words merely
	// containing the sequence (manuscript, Uranus, дочкой, садочку) don't
	// trigger. \p{L} covers every alphabet, including Ukrainian іїєґ and
	// Russian ё, which the old ASCII+А-я classes missed.
	wordStart = `(?:^|[^\p{L}])`
	wordEnd   = `(?:[^\p{L}]|$)`

	// strictEnd additionally rejects "_" so @-handles (@nus_singapore)
	// don't pass as word ends.
	strictEnd = `(?:$|[^\p{L}_])`

	// Decoration glue inside a word. Combining marks and zero-width
	// characters are absent because normalizeText removes them outright.
	decoSep = `[_*~=^+|\p{So}\p{Sk}]{0,16}`

	// The u|s boundary takes no decoration at all: any glue there bridges
	// "ану" into a following с-word ("Ану😡сядь", "ану*сам", "ану_сиди"),
	// and that phrase is far more common than a mention decorated at only
	// that one boundary. Spellings decorated at every boundary
	// (a🍑n🍑u🍑s, а*н*у*с) are caught by symGap instead.
	decoTailSep = ``

	// The Latin re-check drops "_", a word character in identifiers.
	decoSepLatin = `[*~=^+|\p{So}\p{Sk}]{0,16}`

	// Sentence punctuation is allowed at the head (a|n) and middle (n|u)
	// boundaries only. The u|s boundary is where every innocent collision
	// sits — "а-ну-сядь", "Ану,сідай", "а...ну...с работы еду",
	// "anu.singh@gmail.com", "ANU's", "AN/USC-38" — so "а-нус" and "ан.ус"
	// stay detectable while the particle "а-ну-с" does not fire.
	punctSep = `[.,\-'’‐‑–—−]{0,8}`

	// очко takes hyphens only: "оч." and "оч," are both the everyday
	// abbreviation of "очень" ("оч.ко мне зайдёшь?").
	punctSepOchko = `[\-‑–—]{0,8}`

	// Fully-separated spelling: EVERY gap is required. Symbols and digits
	// allowed (а.н.у.с, а1н1у1с), whitespace not. The Latin variant also
	// bars the comma, which would match code and data ("print(a,n,u,s)",
	// "SELECT a,n,u,s FROM t"); the Cyrillic "а,н,у,с" has no such twin.
	symGap      = `[^\p{L}\s]{1,6}`
	symGapLatin = `[^\p{L}\s,]{1,6}`

	// Spaced-out spelling ("а н у с"): every gap required, so "а ну сядь"
	// stays innocent. Only whitespace and pictographs count as gaps —
	// punctuation and operators would turn ordinary enumerations and code
	// ("a, n, u, s", "if (a > n && u < s)") into matches, and dots would
	// swallow initials ("а Н. у С.").
	spaceGap = `[\s\p{So}\p{Sk}]{1,8}`

	// A mask symbol may replace the middle letter, and must end the word:
	// otherwise "@ан_сергеев" and "an_size" read as masked spellings.
	maskU      = `[*#_?]{1,2}`
	maskULatin = `[*#?]{1,2}`

	// Continuation allowed after an obfuscated s-run. Plain words are judged
	// morphologically instead, so this only guards obfuscated candidates;
	// "я"/"ю" are absent because they only ever continued a following
	// с-word ("ану*сядь", "ану*сюда").
	broadGuard = `(?:$|[^\p{L}_]|[aeiouаеиоуыэёіїєнn])`

	// Latin matches take a narrower guard, and leet-initiated ones (@nus,
	// 4nus) may not continue with letters at all — otherwise real handles
	// (@nuseir) and names (Anushka) would pass.
	latinVowelGuard = `(?:$|[^\p{L}_]|[aeiou])`
)

// Morphology whitelists. These are closed sets on purpose: an open-ended rule
// flags everyday vocabulary — the reflexive verbs ending in -анусь (останусь,
// ебанусь, дістануся), names built on -ануся (Дануся, Занусси), and the
// dropped-space artifacts that read as "ану" plus a с-word (анусядь, анусами,
// ануснова).
const (
	cyrPrefixes = `(?:супер|мега|гіга|гига|ультра|турбо|недо|полу|напів|псевдо|квазі|квази|архи|архі|нано|міні|мини|макро|мікро|микро|екстра|экстра|гіпер|гипер|твій|твой|мій|мой|ваш|наш|свій|свой|його|его|її|ее|їх|их)`

	// Adjective endings are spelled out rather than allowed as "н plus any
	// letters": the loose form swallowed "ану" + с-words (ануснова,
	// анусними, ануснег).
	cyrAdjEndings = `н(?:ый|ий|ая|яя|ую|ою|ое|ее|ой|ого|ому|ым|ыми|ом|ые|ых|им|их|ні|ої|ій|а|у|і|о|е|ы)?`

	cyrEndings = `(?:[ауеыіи]|ом|ов|ів|ах|ик\p{Cyrillic}{0,3}|ищ\p{Cyrillic}{0,2}|яр\p{Cyrillic}{1,2}|ьк\p{Cyrillic}{0,2}|мен\p{Cyrillic}{0,2}|о[иіїй]д(?:а|у|е|ы|ов|ом|ами|ах)?|` + cyrAdjEndings + `)?`

	latPrefixes = `(?:super|mega|ultra|turbo|proto|my|your|his|her|the)`
	latEndings  = `(?:es|e|s|y|ish|like|less|face|hole|head|man|boy|lord|brain|gate)?`
)

const rtlOverride = '\u202E'

var (
	// Contiguous candidates with homoglyphs, leet, decoration, and masks.
	// Every candidate is validated by isAnusWordMention.
	anusBroadRegex = regexp.MustCompile(
		`(?i)` + wordStart + charABroad + `+` + decoSep + charNBroad + decoSep + `(?:` +
			charUBroad + `+` + decoTailSep + charSBroad + `+` + broadGuard +
			`|` + maskU + decoTailSep + charSBroad + `+` + strictEnd +
			`)`,
	)

	// Pure-Latin validation for candidates carrying no Cyrillic letter:
	// plain "n" (so "annus horribilis" stays innocent), no y/c/h
	// homoglyphs, and leet spellings must end at a hard word end.
	// Masks are deliberately absent here: "an*s", "an_s", and "ls an*s" are
	// shell globs, identifiers, and typo corrections far more often than
	// censored spellings, which in this chat are written in Cyrillic.
	anusLatinRegex = regexp.MustCompile(
		`(?i)` + wordStart + `(?:` +
			`a+` + decoSepLatin + `n` + decoSepLatin + `u+` + decoTailSep + `[s$5]+` + latinVowelGuard +
			`|[@4][a@4]*` + decoSepLatin + `n` + decoSepLatin + `u+` + decoTailSep + `[s$5]+` + strictEnd +
			`)`,
	)

	// Letter-only spellings broken by sentence punctuation (а-нус, ан.ус).
	anusPunctRegex = regexp.MustCompile(
		`(?i)` + wordStart + charASep + `+` + punctSep + charNSep + `+` + punctSep + charUSep + `+` + charSSep + `+` + broadGuard,
	)

	// Word-form whitelists, applied to every plain word in the text.
	cyrAnusWordRegex    = regexp.MustCompile(`(?i)^` + cyrPrefixes + `?[ая]+н+у+с+` + cyrEndings + `$`)
	latinAnusWordRegex  = regexp.MustCompile(`(?i)^` + latPrefixes + `?a+nu+s+` + latEndings + `$`)
	cyrOchkoWordRegex   = regexp.MustCompile(`(?i)^о+ч+(?:еч)?(?:к+(?:о+м+|о+|а+|у+|е+)|ц+і+)$`)
	latinOchkoWordRegex = regexp.MustCompile(`(?i)^o+ch+k+(?:o+m+|o+|a+|u+|e+)$`)

	wordScanRegex = regexp.MustCompile(`\p{L}+`)

	// The declension endings on their own, for validating what follows an
	// obfuscated candidate.
	cyrTailRegex   = regexp.MustCompile(`(?i)^` + cyrEndings + `$`)
	latinTailRegex = regexp.MustCompile(`(?i)^` + latEndings + `$`)

	// а.н.у.с / а,н,у,с / а1н1у1с and а н у с.
	anusSymSepRegex = regexp.MustCompile(
		`(?i)` + wordStart + `(?:` +
			charACyr + symGap + charNCyr + symGap + charUCyr + symGap + charSCyr +
			`|a` + symGapLatin + `n` + symGapLatin + `u` + symGapLatin + `s` +
			`)` + strictEnd,
	)
	anusSpacedRegex = regexp.MustCompile(
		`(?i)` + wordStart + charASep + spaceGap + charNSep + spaceGap + charUSep + spaceGap + charSSep + strictEnd,
	)

	// Self-censored spellings where masks replace whole letters.
	censoredAnusRegex = regexp.MustCompile(
		`(?i)` + wordStart + `(?:` +
			charACyr + `[*#]{2,3}` + charSCyr +
			`|[*#]` + charNCyr + charUCyr + charSCyr +
			`|` + charACyr + `[*#]` + charUCyr + charSCyr +
			`|` + charACyr + charNCyr + `[*#]{2,3}` +
			`)` + strictEnd,
	)
	censoredOchkoRegex = regexp.MustCompile(
		`(?i)` + wordStart + `(?:` +
			charOCyr + `[*#]{2}` + charOCyr +
			`|` + charOCyr + charChCyr + `[*#]` + charOCyr +
			`|` + charOCyr + `[*#]` + charKCyr + charOCyr +
			`|` + charOCyr + charChCyr + charKCyr + `[*#]` +
			`|` + charOCyr + charChCyr + `[*#]{2}` +
			`|[*#]` + charChCyr + charKCyr + charOCyr +
			`)` + strictEnd,
	)

	// очко with leet and the -еч- diminutive infix. Letter-only spellings
	// may also carry hyphens (оч-ко); leet ones may not, so decimal ratings
	// like "0.4кОм" stay innocent.
	ochkoBroadRegex = regexp.MustCompile(
		`(?i)` + wordStart + charOBroad + `+` + decoSep + charChBroad + decoSep +
			`(?:[еeё]+[ч4]+` + decoSep + `)?` + ochkoTail + wordEnd,
	)
	ochkoPunctRegex = regexp.MustCompile(
		`(?i)` + wordStart + charOSep + `+` + punctSepOchko + charChPunct + punctSepOchko +
			`(?:` + charKSep + `+` + punctSepOchko + `(?:` + charOSep + `[мm]|` + charOSep + `|[ауеuy])|[ц]+[іi])` + wordEnd,
	)
	ochkoSymSepRegex = regexp.MustCompile(
		`(?i)` + wordStart + charOSep + symGap + charChSep + symGap + charKSep + symGap + charOSep + strictEnd,
	)
	ochkoSpacedRegex = regexp.MustCompile(
		`(?i)` + wordStart + charOSep + spaceGap + charChSep + spaceGap + charKSep + spaceGap + charOSep + strictEnd,
	)

	cyrillicRegex = regexp.MustCompile(`\p{Cyrillic}`)
)

// Singular declension endings of "очко" (очко, очка, очку, очком, очке).
// Plural forms are excluded on purpose: "очки"/"очков"/"очок" almost always
// mean glasses or points.
const ochkoEnding = `(?:` + charOBroad + `+[мm]+|` + charOBroad + `+|[аa@4]+|[уyu]+|[еeё]+)`

// ochkoTail is the part after "оч": either к plus a singular ending, or the
// Ukrainian locative "в очці", where к mutates to ц.
const ochkoTail = `(?:` + charKBroad + `+` + decoSep + ochkoEnding + `|[цc]+[іi]+)`

// IsAnusMention reports whether the text mentions the anus in any supported
// spelling: English/Russian/Ukrainian words, their declensions, and
// obfuscated variants.
func IsAnusMention(text string) bool {
	result := false

	for _, variant := range normalizedVariants(text) {
		if true == result {
			break
		}

		result = containsMention(variant)

		// U+202E reverses rendering, so the visible word is the reverse of
		// the stored one ("суна" renders as "анус").
		if (false == result) && (true == strings.ContainsRune(variant, rtlOverride)) {
			result = containsMention(reverseRunes(variant))
		}
	}

	return result
}

// containsMention runs every pattern family against normalized text.
func containsMention(text string) bool {
	result := hasMentionWord(text) ||
		isAnusWordMention(text) ||
		anusSymSepRegex.MatchString(text) ||
		anusSpacedRegex.MatchString(text) ||
		censoredAnusRegex.MatchString(text) ||
		isOchkoMention(text) ||
		ochkoSymSepRegex.MatchString(text) ||
		ochkoSpacedRegex.MatchString(text) ||
		censoredOchkoRegex.MatchString(text)

	return result
}

// hasMentionWord checks every plain word in the text against the morphology
// whitelists. This is the path for unobfuscated mentions, including coined
// compounds (суперанус, anushole), and it accepts nothing outside the closed
// prefix and ending lists.
func hasMentionWord(text string) bool {
	result := false

	for _, word := range wordScanRegex.FindAllString(text, -1) {
		if (true == matchesWordMorphology(word)) || (true == matchesOchkoMorphology(word)) {
			result = true

			break
		}
	}

	return result
}

// isAnusWordMention validates obfuscated candidates. A candidate whose whole
// word the pattern also matches on its own carries no obfuscation and is left
// to hasMentionWord, which is what keeps анусядь and Anushka innocent.
func isAnusWordMention(text string) bool {
	result := false

	for _, span := range anusBroadRegex.FindAllStringIndex(text, -1) {
		if true == result {
			break
		}

		candidate := text[span[0]:span[1]]
		word := wordAround(text, span)

		if (true == anusBroadRegex.MatchString(word)) || (false == hasValidTail(text, span)) {
			result = false
		} else if true == cyrillicRegex.MatchString(candidate) {
			result = true
		} else {
			result = anusLatinRegex.MatchString(candidate)
		}
	}

	// Punctuation-separated candidates use letter-only classes with no
	// homoglyph or leet substitutes, so a separated one needs no further
	// script check.
	for _, span := range anusPunctRegex.FindAllStringIndex(text, -1) {
		if true == result {
			break
		}

		result = (false == anusPunctRegex.MatchString(wordAround(text, span))) && (true == hasValidTail(text, span))
	}

	return result
}

// hasValidTail reports whether the letters continuing the word after a
// candidate form a real declension ending. Without it, decorating the
// particle "а-ну" would revive the dropped-space phrases the morphology gate
// rejects: "а-нусиди" and "а.нусекунду" are "а ну сиди" and "а ну секунду",
// while "а-нусом" is a genuine mention.
func hasValidTail(text string, span []int) bool {
	tail := tailAfterCandidate(text, span)
	result := ("" == tail) || cyrTailRegex.MatchString(tail) || latinTailRegex.MatchString(tail)

	return result
}

// tailAfterCandidate returns the word's remaining letters after a candidate's
// s-run, including the letter the guard consumed.
func tailAfterCandidate(text string, span []int) string {
	lastRune, size := utf8.DecodeLastRuneInString(text[span[0]:span[1]])

	// The word ends here unless broadGuard closed the candidate on a letter,
	// which belongs to the tail rather than to the s-run.
	if false == isGuardLetter(lastRune) {
		return ""
	}

	start := span[1] - size
	end := start

	for end < len(text) {
		r, size := utf8.DecodeRuneInString(text[end:])

		if false == isWordRune(r) {
			break
		}

		end += size
	}

	return text[start:end]
}

// isGuardLetter reports whether the rune is one broadGuard accepts as a
// trailing letter.
func isGuardLetter(r rune) bool {
	return strings.ContainsRune("aeiouаеиоуыэёіїєнn", r)
}

// isOchkoMention validates obfuscated очко candidates the same way.
func isOchkoMention(text string) bool {
	result := false
	spans := append(ochkoBroadRegex.FindAllStringIndex(text, -1), ochkoPunctRegex.FindAllStringIndex(text, -1)...)

	for _, span := range spans {
		if true == result {
			break
		}

		word := wordAround(text, span)
		isPlain := ochkoBroadRegex.MatchString(word) || ochkoPunctRegex.MatchString(word)

		result = (false == isPlain)
	}

	return result
}

// matchesWordMorphology checks a plain word against the whitelist of its
// script. Folding is only for genuinely mixed spellings: folding a
// single-script word would erase the distinction the whitelists rely on —
// Cyrillic "аннус" is a stretched mention, Latin "annus" is a Latin word.
func matchesWordMorphology(word string) bool {
	var result bool

	if true == isMixedScript(word) {
		result = cyrAnusWordRegex.MatchString(foldToCyrillic(word)) ||
			latinAnusWordRegex.MatchString(foldToLatin(word))
	} else {
		result = cyrAnusWordRegex.MatchString(word) || latinAnusWordRegex.MatchString(word)
	}

	return result
}

// matchesOchkoMorphology is the очко counterpart of matchesWordMorphology.
func matchesOchkoMorphology(word string) bool {
	var result bool

	if true == isMixedScript(word) {
		result = cyrOchkoWordRegex.MatchString(foldToCyrillic(word))
	} else {
		result = cyrOchkoWordRegex.MatchString(word) || latinOchkoWordRegex.MatchString(word)
	}

	return result
}

// isMixedScript reports whether the word combines Cyrillic and Latin letters,
// which is how homoglyph obfuscation (аnus, ануs) shows up.
func isMixedScript(word string) bool {
	hasCyrillic := false
	hasLatin := false

	for _, r := range word {
		if true == unicode.Is(unicode.Cyrillic, r) {
			hasCyrillic = true
		} else if true == unicode.Is(unicode.Latin, r) {
			hasLatin = true
		}
	}

	return (true == hasCyrillic) && (true == hasLatin)
}

// wordAround expands a candidate span to the letter run containing its first
// letter. Expansion starts from the candidate's own letters, not from the
// span edges, which may hold the boundary characters the pattern consumed.
func wordAround(text string, span []int) string {
	start := letterStart(text, span)
	end := start

	for 0 < start {
		r, size := utf8.DecodeLastRuneInString(text[:start])

		if false == isWordRune(r) {
			break
		}

		start -= size
	}

	for end < len(text) {
		r, size := utf8.DecodeRuneInString(text[end:])

		if false == isWordRune(r) {
			break
		}

		end += size
	}

	return text[start:end]
}

// letterStart returns the offset of the first letter inside a span.
func letterStart(text string, span []int) int {
	result := span[0]

	for result < span[1] {
		r, size := utf8.DecodeRuneInString(text[result:span[1]])

		if true == isWordRune(r) {
			break
		}

		result += size
	}

	return result
}

// isWordRune reports whether the rune is a letter for word-boundary purposes.
func isWordRune(r rune) bool {
	return unicode.IsLetter(r)
}

// foldToCyrillic and foldToLatin unify homoglyph spellings so a mixed-script
// word can be checked against a single script's morphology.
func foldToCyrillic(text string) string {
	return strings.Map(func(r rune) rune {
		result := r

		switch r {
		case 'a':
			result = 'а'
		case 'n':
			result = 'н'
		case 'u', 'y':
			result = 'у'
		case 's', 'c':
			result = 'с'
		case 'o':
			result = 'о'
		case 'k':
			result = 'к'
		}

		return result
	}, text)
}

func foldToLatin(text string) string {
	return strings.Map(func(r rune) rune {
		result := r

		switch r {
		case 'а':
			result = 'a'
		case 'н':
			result = 'n'
		case 'у':
			result = 'u'
		case 'с':
			result = 's'
		case 'о':
			result = 'o'
		case 'к':
			result = 'k'
		}

		return result
	}, text)
}

// normalizedVariants returns the forms the patterns are matched against. Both
// apply compatibility folding (fullwidth ａｎｕｓ, math 𝓪𝓷𝓾𝓼), lowercasing, a
// rune map for lookalikes with no decomposition (Greek α, small caps ᴀ,
// Cyrillic ѕ), and removal of zero-width characters — which stops invisibles
// from gluing two words into a false match.
//
// Both drop leftover combining marks, which defeats decoration (zalgo) and
// keeps stress marks from splitting words ("очка́х"). They differ in what
// survives that: NFKC composes й and ё back into single letters first, while
// NFKD leaves them decomposed so the marks are stripped along with the
// decoration on an accented "ânus". Both are needed — NFKD alone would
// rewrite й into и and ё into е, quietly breaking every word form ending in
// one, and NFKC alone would never undo an accent.
func normalizedVariants(text string) []string {
	lowered := strings.ToLower(text)

	composed := strings.Map(mapHomoglyphRune, strings.Map(dropMarkRune, norm.NFKC.String(lowered)))
	stripped := strings.Map(mapHomoglyphRune, strings.Map(dropMarkRune, norm.NFKD.String(lowered)))

	result := []string{composed}

	if stripped != composed {
		result = append(result, stripped)
	}

	return result
}

// dropFormatRune removes zero-width formatting, except the right-to-left
// override, which IsAnusMention still needs to see.
func dropFormatRune(r rune) rune {
	result := r

	if (rtlOverride != r) && (true == unicode.Is(unicode.Cf, r)) {
		result = -1
	}

	return result
}

// dropMarkRune removes combining marks on top of the formatting characters.
func dropMarkRune(r rune) rune {
	result := dropFormatRune(r)

	if (rtlOverride != r) && (true == unicode.Is(unicode.M, r)) {
		result = -1
	}

	return result
}

// mapHomoglyphRune converts visual-lookalike codepoints to the plain letters
// the character classes cover. Blank-rendering fillers are dropped, and space
// lookalikes become real spaces so they can't glue two words together.
func mapHomoglyphRune(r rune) rune {
	result := r

	switch r {
	case '⠀', ' ': // braille blank, ogham space render as spaces
		result = ' '
	case '\u3164', '\u115F', '\u1160': // hangul fillers render as nothing at all
		result = -1
	case 'α', 'ɑ', 'ᴀ', '🅰', '🅐':
		result = 'a'
	case 'η', 'ո', 'ɴ', 'ν', 'ᴎ', '🅽', '🅝':
		result = 'n'
	case 'υ', 'ս', 'ᴜ', '🆄', '🅤':
		result = 'u'
	case 'ς', 'σ', 'ѕ', 'ꜱ', 'ʂ', '🆂', '🅢':
		result = 's'
	case 'ο', 'ᴏ', '🅾', '🅞':
		result = 'o'
	case 'ĸ', 'κ', 'ᴋ':
		result = 'k'
	case 'ᴄ':
		result = 'c'
	case 'ʜ':
		result = 'h'
	}

	return result
}

// reverseRunes returns the text with its runes in reverse order.
func reverseRunes(text string) string {
	runes := []rune(text)

	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}
