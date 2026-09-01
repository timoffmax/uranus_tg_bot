package detection

import "testing"

// Regression suite from the adversarial verification round: every case was
// empirically confirmed against the previous implementation as a false
// positive or false negative, and the expectations below encode the fixed
// behavior.

func TestIsAnusMentionAdversarialFalsePositives(t *testing.T) {
	runMentionCases(t, []mentionCase{
		// Comma/punctuation-no-space phrase bridges
		{"а,ну,сядь", false},
		{"а,ну,с ним поговорю", false},
		{"а,ну,сама попробуй", false},
		{"а,ну,с богом", false},
		{"я,ну,с работы еду", false},
		{"а…ну…сядь", false},
		{"а...ну...садись", false},
		{"а-ну-сядь", false},
		{"Ану,сідай!", false},
		{"Ану,сядь!", false},
		{"ану!сідай", false},
		{"ану;сідай", false},
		{"Запроси Яну,Сашка і Олю", false},
		{"купив дерев'яну,соснову шафу", false},
		{"п'яну,сонну дитину поклали спати", false},
		{"Ану,5 хвилин і йдемо", false},
		{"оч,ко мне зайдёшь?", false},
		{"оч,ко всему придираешься", false},
		// Digits assembling очко from scores and units
		{"шансы 0,4 к 0,6", false},
		{"отыгрались с 0:4 к 0:0", false},
		{"we lost 0:4 K.O.", false},
		{"резистор на 0,4кОм поставив", false},
		{"0.4кОм", false},
		// Initials
		{"а Н. у С. остался ночевать", false},
		{"фото А. Н. у с. Ольгинка", false},
		// Latin y/c/h homoglyphs in pure-Latin context
		{"install Cisco AnyConnect first", false},
		{"DNS anycast is neat", false},
		{"my Anycubic printer arrived", false},
		{"they print any-size posters", false},
		{"let s = AnySequence([1,2,3])", false},
		{"глянь профиль @nyc", false},
		{"@nyc", false},
		{"tix 4NYC show", false},
		{"he was diagnosed with aHUS", false},
		{"Ahus is in Sweden", false},
		// Separators that belong to innocent syntax
		{"ANU's campus is huge", false},
		{"Anu's birthday is tomorrow", false},
		{"email her at anu.singh@gmail.com", false},
		{"anu.s@gmail.com", false},
		{"applied to ANU/Sydney double degree", false},
		{"the AN/USC-38 satcom terminal", false},
		// Handles
		{"follow @nus_singapore on IG", false},
		{"@nuseir makes cool videos", false},
		{"привет, @hussein, как дела?", false},
		{"передай @nusia, что мы её ждём", false},
		// Code pastes
		{"sum += a[n]*s[i];", false},
		{"printf(\"an%s\", w)", false},
		// Space-lookalike codepoints (braille blank, ogham space)
		{"а⠀ну⠀сядь", false},
		{"а ну сідай", false},
	})
}

func TestIsAnusMentionAdversarialFalseNegatives(t *testing.T) {
	runMentionCases(t, []mentionCase{
		// Digit separators
		{"а1н1у1с", true},
		{"a1n1u1s", true},
		{"а2н2у2с", true},
		{"о1ч1к1о", true},
		// Long separator runs
		{"а....н....у....с", true},
		{"a----n----u----s", true},
		{"а 🤣🤣🤣🤣 н 🤣🤣🤣🤣 у 🤣🤣🤣🤣 с", true},
		// Underscore mask, Cyrillic only — see the intended-behavior block
		{"ан_с", true},
		// Accented letters (NFKD strips to base letter + mark)
		{"ânus", true},
		{"ánus", true},
		{"añus", true},
		{"anüs", true},
		// Cross-block homoglyphs
		{"αnus", true},
		{"ɑnus", true},
		{"anuѕ", true},
		{"АНУЅ", true},
		{"αнус", true},
		{"анυс", true},
		{"ануς", true},
		{"aηus", true},
		{"аոus", true},
		{"anսs", true},
		{"ᴀɴᴜs", true},
		{"ᴀnus", true},
		{"οчко", true},
		{"очĸо", true},
		// Emoji letters without NFKD decompositions
		{"🅰🅽🆄🆂", true},
		{"🅐🅝🅤🅢", true},
		// RTL override renders the reversed word
		{"‮суна‬", true},
		{"‮suna‬", true},
		// Zalgo: more than three combining marks on a letter
		{"а̴̵̶̷нус", true},
		// Transliteration
		{"ochko", true},
		{"ochka", true},
		// Glued prefixes (deliberate coinages)
		{"ты суперанус, дружище", true},
		{"мегаанус", true},
		{"мегааанус", true},
		{"полуанус", true},
		{"недоанус", true},
		{"турбоанус", true},
		{"напіванус", true},
		{"мега-анус", true},
		// Morphology
		{"анусный", true},
		{"анусная", true},
		{"анусной", true},
		{"анусного", true},
		{"АНУСНЫЙ", true},
		{"анусно", true},
		{"анусні", true},
		{"полный анусный трэш", true},
		{"порву очечко", true},
		{"очечка", true},
		{"очечку", true},
		{"очечком", true},
		{"в очечке", true},
	})
}

func TestIsAnusMentionAdversarialIntendedBehavior(t *testing.T) {
	runMentionCases(t, []mentionCase{
		// Dictionary words containing анус stay innocent, glued check included
		{"тетанус", false},
		{"тетанусом", false},
		{"океанусе", false},
		{"манускрипты", false},
		// Plural diminutive stays excluded like очки
		{"очечки", false},
		// The planet is innocent in either script
		{"уранус", false},
		{"Uranus", false},
		// Accepted losses. Dot+space spelling is indistinguishable from
		// initials ("а Н. у С."); a separator at the u|s boundary is where
		// every innocent collision lives (anu.singh@, ANU's, а-ну-сядь); and
		// the underscore mask stays Cyrillic-only so that snake_case
		// identifiers and handles (AN_SUCCESS, @an_support) don't fire.
		{"а. н. у. с.", false},
		{"ану.с", false},
		{"an_s", false},
		{"AN_SUCCESS", false},
		{"@an_support", false},
		// очко keeps the comma banned: "оч, ко мне" typed without the space
		// is ordinary Russian, while the hyphen form is a real dodge
		{"оч,ко мне зайдёшь?", false},
		{"оч-ко", true},
	})
}
