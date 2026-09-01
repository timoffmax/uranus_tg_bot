package detection

import "testing"

// Generated from the labeled multilingual corpus (EN/RU/UK positives,
// false-positive traps, unicode/leet adversarial cases).
func TestIsAnusMentionCorpus(t *testing.T) {
	runMentionCases(t, []mentionCase{
		// bare word, lowercase (en-positives)
		{"anus", true},
		// bare plural form (en-positives)
		{"anuses", true},
		// plain word inside a realistic sentence (en-positives)
		{"the doctor said my anus is fine, thanks for asking", true},
		// all-caps word embedded mid-sentence (en-positives)
		{"sorry but ANUS is objectively a funny word", true},
		// plural embedded in a sentence (en-positives)
		{"some sea creatures have two anuses, look it up", true},
		// leetspeak: @ for a (en-positives)
		{"@nus", true},
		// leetspeak: $ for s (en-positives)
		{"anu$", true},
		// leetspeak: 4 for a (en-positives)
		{"4nus", true},
		// leetspeak on both ends (en-positives)
		{"@nu$", true},
		// leetspeak obfuscation embedded mid-sentence (en-positives)
		{"the word of the day is @nu$, gentlemen", true},
		// dot-separated letters (en-positives)
		{"a.n.u.s", true},
		// hyphen-separated letters (en-positives)
		{"a-n-u-s", true},
		// underscore-separated letters (en-positives)
		{"a_n_u_s", true},
		// asterisk-separated letters (en-positives)
		{"a*n*u*s", true},
		// multi-char (double dot) separators (en-positives)
		{"a..n..u..s", true},
		// slash-separated letters (en-positives)
		{"a/n/u/s", true},
		// fully spaced-out letters (en-positives)
		{"a n u s", true},
		// spaced-out letters with trailing punctuation (en-positives)
		{"a n u s!", true},
		// hyphen-obfuscated word embedded in a sentence (en-positives)
		{"spelling bee time: a-n-u-s", true},
		// dot-obfuscated word mid-sentence (en-positives)
		{"he drew an a.n.u.s on the whiteboard again", true},
		// stretched first letter (en-positives)
		{"aaanus", true},
		// stretched last letter (en-positives)
		{"anusss", true},
		// several doubled letters (en-positives)
		{"aanuuss", true},
		// heavily stretched letters (en-positives)
		{"aaaanuuuusssss", true},
		// homoglyph: Cyrillic а (U+0430) + Latin nus (en-positives)
		{"\u0430nus", true},
		// homoglyph: Latin anu + Cyrillic с (U+0441) (en-positives)
		{"anu\u0441", true},
		// homoglyph: Cyrillic у (U+0443) in the middle (en-positives)
		{"an\u0443s", true},
		// double homoglyph: Cyrillic а and с in Latin word (en-positives)
		{"\u0430nu\u0441", true},
		// Cyrillic-а homoglyph word embedded mid-sentence (en-positives)
		{"nothing beats a classic \u0430nus joke tbh", true},
		// Bare trigger word, nominative (ru-positives)
		{"\u0430\u043d\u0443\u0441", true},
		// Nominative in insult sentence (ru-positives)
		{"\u0422\u044b \u0441\u0435\u0433\u043e\u0434\u043d\u044f \u0432\u0435\u0434\u0451\u0448\u044c \u0441\u0435\u0431\u044f \u043a\u0430\u043a \u043f\u043e\u043b\u043d\u044b\u0439 \u0430\u043d\u0443\u0441", true},
		// Accusative in realistic sentence (ru-positives)
		{"\u0412\u0440\u0430\u0447 \u043f\u043e\u043b\u0447\u0430\u0441\u0430 \u0440\u0430\u0441\u0441\u043a\u0430\u0437\u044b\u0432\u0430\u043b \u043c\u043d\u0435 \u043f\u0440\u043e \u0430\u043d\u0443\u0441, \u0430 \u044f \u0434\u0443\u043c\u0430\u043b, \u0447\u0442\u043e \u043f\u0440\u043e \u0441\u0438\u043d\u0443\u0441", true},
		// Genitive singular (ануса) (ru-positives)
		{"\u0421\u0442\u0440\u043e\u0435\u043d\u0438\u0435 \u0430\u043d\u0443\u0441\u0430 \u043c\u044b \u043f\u0440\u043e\u0445\u043e\u0434\u0438\u043b\u0438 \u0435\u0449\u0451 \u0432 \u0448\u043a\u043e\u043b\u0435 \u043d\u0430 \u0431\u0438\u043e\u043b\u043e\u0433\u0438\u0438", true},
		// Dative singular (анусу) (ru-positives)
		{"\u0414\u0430\u0439 \u0441\u0432\u043e\u0435\u043c\u0443 \u0430\u043d\u0443\u0441\u0443 \u043e\u0442\u0434\u043e\u0445\u043d\u0443\u0442\u044c, \u0445\u0432\u0430\u0442\u0438\u0442 \u0436\u0440\u0430\u0442\u044c \u043e\u0441\u0442\u0440\u043e\u0435", true},
		// Instrumental singular (анусом) (ru-positives)
		{"\u041e\u043d \u043e\u043f\u044f\u0442\u044c \u0434\u0443\u043c\u0430\u0435\u0442 \u0430\u043d\u0443\u0441\u043e\u043c, \u0430 \u043d\u0435 \u0433\u043e\u043b\u043e\u0432\u043e\u0439", true},
		// Prepositional singular (анусе) (ru-positives)
		{"\u041c\u044b \u0436\u0438\u0432\u0451\u043c \u0432 \u0430\u043d\u0443\u0441\u0435 \u043c\u0438\u0440\u0430, \u043f\u0440\u043e\u0441\u0442\u043e \u0441\u043c\u0438\u0440\u0438\u0441\u044c", true},
		// Nominative plural (анусы) (ru-positives)
		{"\u0423 \u043c\u043e\u0440\u0441\u043a\u0438\u0445 \u043e\u0433\u0443\u0440\u0446\u043e\u0432 \u0430\u043d\u0443\u0441\u044b \u0438\u0441\u043f\u043e\u043b\u044c\u0437\u0443\u044e\u0442\u0441\u044f \u0434\u043b\u044f \u0434\u044b\u0445\u0430\u043d\u0438\u044f, \u043a\u0441\u0442\u0430\u0442\u0438", true},
		// Genitive plural (анусов) (ru-positives)
		{"\u0421\u043a\u043e\u043b\u044c\u043a\u043e \u0430\u043d\u0443\u0441\u043e\u0432 \u043d\u0443\u0436\u043d\u043e, \u0447\u0442\u043e\u0431\u044b \u0432\u043a\u0440\u0443\u0442\u0438\u0442\u044c \u043b\u0430\u043c\u043f\u043e\u0447\u043a\u0443?", true},
		// Diminutive derivation (анусик) (ru-positives)
		{"\u0411\u0435\u0440\u0435\u0433\u0438 \u0441\u0432\u043e\u0439 \u0430\u043d\u0443\u0441\u0438\u043a, \u0432\u043f\u0435\u0440\u0435\u0434\u0438 \u0441\u0435\u0437\u043e\u043d \u043e\u0441\u0442\u0440\u044b\u0445 \u043a\u0440\u044b\u043b\u044b\u0448\u0435\u043a", true},
		// очко nominative, clear anus idiom (ru-positives)
		{"\u0423 \u043d\u0435\u0433\u043e \u043e\u0447\u043a\u043e \u0441\u0436\u0430\u043b\u043e\u0441\u044c \u043e\u0442 \u0441\u0442\u0440\u0430\u0445\u0430", true},
		// очко accusative, body-part meaning (ru-positives)
		{"\u041f\u043d\u0438 \u0435\u0433\u043e \u043f\u0440\u044f\u043c\u043e \u0432 \u043e\u0447\u043a\u043e", true},
		// Genitive singular (очка), anus meaning clear (ru-positives)
		{"\u041f\u043e\u0441\u043b\u0435 \u0442\u043e\u0439 \u0448\u0430\u0443\u0440\u043c\u044b \u0443 \u043c\u0435\u043d\u044f \u0438\u0437 \u043e\u0447\u043a\u0430 \u043e\u0433\u043e\u043d\u044c", true},
		// Dative singular (очку), anus meaning clear (ru-positives)
		{"\u0412\u0440\u0435\u0437\u0430\u043b \u0435\u043c\u0443 \u043d\u043e\u0433\u043e\u0439 \u043f\u043e \u043e\u0447\u043a\u0443", true},
		// Instrumental singular (очком), idiom (ru-positives)
		{"\u041e\u043d \u043e\u0447\u043a\u043e\u043c \u0447\u0443\u0435\u0442, \u0447\u0442\u043e \u0434\u043e\u0431\u0440\u043e\u043c \u044d\u0442\u043e \u043d\u0435 \u043a\u043e\u043d\u0447\u0438\u0442\u0441\u044f", true},
		// Prepositional (об очке), anus context (ru-positives)
		{"\u0414\u043e\u043a\u0442\u043e\u0440 \u043d\u0430 \u043f\u0440\u0438\u0451\u043c\u0435 \u0441\u043f\u0440\u043e\u0441\u0438\u043b \u043e\u0431 \u043e\u0447\u043a\u0435, \u043f\u0440\u0438\u0448\u043b\u043e\u0441\u044c \u0432\u0441\u0451 \u0440\u0430\u0441\u0441\u043a\u0430\u0437\u0430\u0442\u044c", true},
		// Янус pun as euphemism for анус (ru-positives)
		{"\u041f\u043e\u0446\u0435\u043b\u0443\u0439 \u043c\u0435\u043d\u044f \u0432 \u042f\u043d\u0443\u0441", true},
		// Янус as insult euphemism (ru-positives)
		{"\u041d\u0443 \u0442\u044b \u0438 \u042f\u043d\u0443\u0441, \u0434\u0440\u0443\u0436\u0438\u0449\u0435", true},
		// Dot-separated obfuscation (ru-positives)
		{"\u0422\u044b \u0430.\u043d.\u0443.\u0441, \u0438 \u0431\u043e\u0442 \u043c\u0435\u043d\u044f \u043d\u0435 \u043f\u043e\u0439\u043c\u0430\u0435\u0442", true},
		// Hyphen-separated obfuscation (ru-positives)
		{"\u041f\u0435\u0440\u0435\u0434\u0430\u0439 \u0435\u043c\u0443, \u0447\u0442\u043e \u043e\u043d \u0430-\u043d-\u0443-\u0441", true},
		// Asterisk-separated obfuscation (ru-positives)
		{"\u041f\u043e\u043b\u0435\u0437\u0430\u0439 \u043e\u0431\u0440\u0430\u0442\u043d\u043e \u0432 \u0441\u0432\u043e\u0439 \u0430*\u043d*\u0443*\u0441", true},
		// Space-separated obfuscation (ru-positives)
		{"\u0421\u043a\u0430\u0436\u0443 \u043f\u043e \u0431\u0443\u043a\u0432\u0430\u043c: \u0430 \u043d \u0443 \u0441", true},
		// Stretched first vowel (аанус) (ru-positives)
		{"\u041d\u0443 \u0438 \u0430\u0430\u043d\u0443\u0441 \u0436\u0435 \u0442\u044b \u043f\u043e\u0441\u043b\u0435 \u044d\u0442\u043e\u0433\u043e", true},
		// Stretched final consonant (ануссс) (ru-positives)
		{"\u041d\u0443 \u0442\u044b \u0430\u043d\u0443\u0441\u0441\u0441\u0441, \u043a\u043e\u043d\u0435\u0447\u043d\u043e", true},
		// Leet: 4 replaces ч in очко (ru-positives)
		{"\u041f\u0440\u0438\u043a\u0440\u043e\u0439 \u0441\u0432\u043e\u0451 \u043e4\u043a\u043e \u043f\u043e\u043b\u043e\u0442\u0435\u043d\u0446\u0435\u043c", true},
		// Leet: zero replaces о (0чко), butthurt idiom (ru-positives)
		{"\u0423 \u043a\u043e\u0433\u043e-\u0442\u043e 0\u0447\u043a\u043e \u043f\u043e\u0434\u0433\u043e\u0440\u0435\u043b\u043e, \u0434\u0430?", true},
		// Leet: trailing zero (очк0) (ru-positives)
		{"\u0420\u0430\u0441\u0441\u043b\u0430\u0431\u044c \u043e\u0447\u043a0, \u0432\u0441\u0451 \u0431\u0443\u0434\u0435\u0442 \u043d\u043e\u0440\u043c\u0430\u043b\u044c\u043d\u043e", true},
		// Mixed script: Latin a + Cyrillic нус (ru-positives)
		{"\u041d\u0438\u043a\u0430\u043a\u043e\u0439 \u0442\u044b \u043d\u0435 \u044d\u043a\u0441\u043f\u0435\u0440\u0442, \u0442\u044b a\u043d\u0443\u0441", true},
		// Mixed script: Cyrillic ану + Latin s (ru-positives)
		{"\u042d\u0442\u043e\u0442 \u043e\u0442\u043f\u0443\u0441\u043a \u2014 \u043f\u043e\u043b\u043d\u044b\u0439 \u0430\u043d\u0443s", true},
		// All-caps variant (АНУС) (ru-positives)
		{"\u042d\u0422\u041e \u041f\u041e\u041b\u041d\u042b\u0419 \u0410\u041d\u0423\u0421, \u0410 \u041d\u0415 \u041f\u041e\u041d\u0415\u0414\u0415\u041b\u042c\u041d\u0418\u041a", true},
		// Capitalized sentence-initial (Анус) (ru-positives)
		{"\u0410\u043d\u0443\u0441 \u2014 \u0442\u043e\u0436\u0435 \u043e\u0440\u0433\u0430\u043d, \u043c\u0435\u0436\u0434\u0443 \u043f\u0440\u043e\u0447\u0438\u043c", true},
		// All-caps анус inside a Ukrainian sentence (uk-positives)
		{"\u0425\u041b\u041e\u041f\u0426\u0406, \u0426\u0415 \u041f\u041e\u0412\u041d\u0418\u0419 \u0410\u041d\u0423\u0421, \u0410 \u041d\u0415 \u041f\u0420\u041e\u0404\u041a\u0422", true},
		// Mixed-case capitalization variant (uk-positives)
		{"\u0410\u043d\u0423\u0441 \u2014 \u0441\u043b\u043e\u0432\u043e \u0434\u043d\u044f \u0432 \u0446\u044c\u043e\u043c\u0443 \u0447\u0430\u0442\u0456", true},
		// Nominative анус in natural Ukrainian sentence (uk-positives)
		{"\u0423 \u043d\u044c\u043e\u0433\u043e \u0430\u043d\u0443\u0441 \u0437\u0430\u043c\u0456\u0441\u0442\u044c \u0433\u043e\u043b\u043e\u0432\u0438, \u044f \u0441\u0435\u0440\u0439\u043e\u0437\u043d\u043e", true},
		// Genitive declension ануса (uk-positives)
		{"\u041c\u0438 \u0437\u043d\u043e\u0432\u0443 \u0434\u0456\u0439\u0448\u043b\u0438 \u0434\u043e \u0442\u0435\u043c\u0438 \u0430\u043d\u0443\u0441\u0430, \u0432\u0456\u0442\u0430\u044e \u043d\u0430\u0441", true},
		// Dative declension анусу (uk-positives)
		{"\u041f\u0435\u0440\u0435\u0434\u0430\u0439 \u043f\u0440\u0438\u0432\u0456\u0442 \u0441\u0432\u043e\u0454\u043c\u0443 \u0430\u043d\u0443\u0441\u0443 \u0432\u0456\u0434 \u0443\u0441\u0456\u0445 \u043d\u0430\u0441", true},
		// Instrumental declension анусом (uk-positives)
		{"\u0412\u0456\u043d \u043d\u0435 \u0433\u043e\u043b\u043e\u0432\u043e\u044e \u0434\u0443\u043c\u0430\u0454, \u0430 \u0430\u043d\u0443\u0441\u043e\u043c", true},
		// Locative declension в анусі (uk-positives)
		{"\u041f\u0456\u0441\u043b\u044f \u0442\u043e\u0433\u043e \u043f\u0435\u0440\u0446\u044e \u0432 \u043c\u0435\u043d\u0435 \u0432 \u0430\u043d\u0443\u0441\u0456 \u043f\u043e\u0436\u0435\u0436\u0430", true},
		// Accusative with preposition в анус (uk-positives)
		{"\u0406\u0434\u0438 \u043f\u043e\u0446\u0456\u043b\u0443\u0439 \u0431\u043e\u0431\u0440\u0430 \u0432 \u0430\u043d\u0443\u0441", true},
		// Ukrainian vocative case анусе (uk-positives)
		{"\u041e \u0432\u0435\u043b\u0438\u043a\u0438\u0439 \u0430\u043d\u0443\u0441\u0435, \u0434\u0430\u0439 \u043d\u0430\u043c \u0437\u043d\u0430\u043a", true},
		// Genitive plural анусів (uk-positives)
		{"\u0423 \u043f\u0430\u0432\u0443\u043a\u0456\u0432 \u0436\u0435 \u043d\u0435\u043c\u0430\u0454 \u0434\u0432\u043e\u0445 \u0430\u043d\u0443\u0441\u0456\u0432, \u0447\u0438 \u044f\u043a?", true},
		// Diminutive анусик still an anus mention (uk-positives)
		{"\u041e\u0439, \u044f\u043a\u0438\u0439 \u043c\u0430\u043b\u0435\u043d\u044c\u043a\u0438\u0439 \u0430\u043d\u0443\u0441\u0438\u043a, \u0430\u0436 \u0437\u0432\u043e\u0440\u0443\u0448\u043b\u0438\u0432\u043e", true},
		// очко as anus slang, idiom «очко стиснулося» (uk-positives)
		{"\u0412 \u043c\u0435\u043d\u0435 \u0430\u0436 \u043e\u0447\u043a\u043e \u0441\u0442\u0438\u0441\u043d\u0443\u043b\u043e\u0441\u044f, \u043a\u043e\u043b\u0438 \u043f\u043e\u0431\u0430\u0447\u0438\u0432 \u0440\u0430\u0445\u0443\u043d\u043e\u043a", true},
		// Idiom «очко грає» — clearly anal slang (uk-positives)
		{"\u041f\u0435\u0440\u0435\u0434 \u0441\u0442\u043e\u043c\u0430\u0442\u043e\u043b\u043e\u0433\u043e\u043c \u043e\u0447\u043a\u043e \u0433\u0440\u0430\u0454 \u043d\u0435 \u043f\u043e-\u0434\u0438\u0442\u044f\u0447\u043e\u043c\u0443", true},
		// Genitive declension очка in anal-slang context (uk-positives)
		{"\u041f\u0456\u0441\u043b\u044f \u0442\u043e\u0433\u043e \u043a\u0430\u0440\u0456 \u0442\u0430\u043a\u0435 \u0432\u0456\u0434\u0447\u0443\u0442\u0442\u044f, \u043d\u0456\u0431\u0438 \u043e\u0447\u043a\u0430 \u0431\u0456\u043b\u044c\u0448\u0435 \u043d\u0435\u043c\u0430", true},
		// Dative declension очку, anal meaning (uk-positives)
		{"\u0422\u0432\u043e\u0454\u043c\u0443 \u043e\u0447\u043a\u0443 \u0441\u044c\u043e\u0433\u043e\u0434\u043d\u0456 \u043d\u0435 \u043f\u043e\u0437\u0430\u0437\u0434\u0440\u0438\u0448 \u043f\u0456\u0441\u043b\u044f \u0442\u043e\u0457 \u0448\u0430\u0443\u0440\u043c\u0438", true},
		// Instrumental declension очком, anal meaning (uk-positives)
		{"\u0412\u0456\u043d \u043d\u0435\u0431\u0435\u0437\u043f\u0435\u043a\u0443 \u0432\u0456\u0434\u0447\u0443\u0432\u0430\u0454 \u043e\u0447\u043a\u043e\u043c, \u044f\u043a \u0441\u043f\u0440\u0430\u0432\u0436\u043d\u0456\u0439 \u0431\u043e\u0454\u0446\u044c", true},
		// Locative в очці — anal variant of «шило в дупі» (uk-positives)
		{"\u0421\u0438\u0434\u0438\u0442\u044c \u0442\u0430\u043a, \u043d\u0456\u0431\u0438 \u0432 \u043d\u044c\u043e\u0433\u043e \u0448\u0438\u043b\u043e \u0432 \u043e\u0447\u0446\u0456", true},
		// Accusative в очко, anal meaning (uk-positives)
		{"\u0414\u0430\u0432 \u0439\u043e\u043c\u0443 \u043a\u043e\u043f\u043d\u044f\u043a\u0430 \u043f\u0440\u044f\u043c\u043e \u0432 \u043e\u0447\u043a\u043e \u0456 \u043f\u0456\u0448\u043e\u0432", true},
		// Ukrainian idiom, очко = anus (uk-positives)
		{"\u0411\u0435\u0437 \u043c\u0438\u043b\u0430 \u0432 \u043e\u0447\u043a\u043e \u043b\u0456\u0437\u0435, \u0430\u0431\u0438 \u0439\u043e\u0433\u043e \u043f\u043e\u0445\u0432\u0430\u043b\u0438\u043b\u0438", true},
		// Янус pun used as deliberate euphemism for анус (uk-positives)
		{"\u0422\u0438 \u0432 \u043d\u0430\u0441 \u043f\u0440\u044f\u043c\u043e \u042f\u043d\u0443\u0441, \u0442\u0456\u043b\u044c\u043a\u0438 \u043f\u0435\u0440\u0448\u0430 \u043b\u0456\u0442\u0435\u0440\u0430 \u0437\u0430\u0439\u0432\u0430", true},
		// Dot-separated obfuscation, bare (uk-positives)
		{"\u0430.\u043d.\u0443.\u0441", true},
		// Space-separated letters inside a sentence (uk-positives)
		{"\u041d\u0443 \u0442\u0438 \u0439 \u0430 \u043d \u0443 \u0441, \u0434\u0440\u0443\u0436\u0435", true},
		// Hyphen-separated spelling-out obfuscation (uk-positives)
		{"\u041a\u0430\u0436\u0443 \u043f\u043e \u0431\u0443\u043a\u0432\u0430\u0445: \u0430-\u043d-\u0443-\u0441", true},
		// Latin homoglyph «a» as first letter (uk-positives)
		{"\u0422\u0438\u0445\u043e, \u043d\u0435 \u043a\u0430\u0436\u0456\u0442\u044c a\u043d\u0443\u0441, \u0431\u043e \u0431\u043e\u0442 \u043f\u043e\u0447\u0443\u0454", true},
		// Latin homoglyph «y» in the middle, Ukrainian «дуля тобі» phrasing (uk-positives)
		{"\u0430\u043dy\u0441 \u0442\u043e\u0431\u0456, \u0430 \u043d\u0435 \u043f\u0438\u0432\u043e", true},
		// Stretched vowel obfuscation (uk-positives)
		{"\u0426\u0435 \u043f\u043e\u0432\u043d\u0438\u0439 \u0430\u043d\u0443\u0443\u0443\u0443\u0443\u0441, \u0445\u043b\u043e\u043f\u0446\u0456", true},
		// Asterisk masking one letter, still readable as анус (uk-positives)
		{"\u0423 \u0442\u0435\u0431\u0435 \u043d\u0435 \u0433\u043e\u043b\u043e\u0432\u0430, \u0430 \u0430\u043d*\u0441", true},
		// Leet zero for «о» in очко (uk-positives)
		{"\u0411\u0435\u0440\u0435\u0436\u0438 \u0441\u0432\u043e\u0454 \u043e\u0447\u043a0, \u0437\u0438\u043c\u0430 \u0431\u043b\u0438\u0437\u044c\u043a\u043e", true},
		// «$» substituted for final «с» (uk-positives)
		{"\u0417\u043d\u043e\u0432\u0443 \u0446\u0435\u0439 \u0430\u043d\u0443$ \u0437\u0456 \u0441\u0432\u043e\u0433\u043e \u043a\u0430\u0431\u0456\u043d\u0435\u0442\u0443 \u0432\u0441\u0456\u0445 \u043f\u043e\u0432\u0447\u0430\u0454", true},
		// дочкой contains очк but means daughter (ru-uk-traps)
		{"\u0413\u0443\u043b\u044f\u043b \u0441 \u0434\u043e\u0447\u043a\u043e\u0439 \u0432 \u043f\u0430\u0440\u043a\u0435, \u043f\u043e\u0433\u043e\u0434\u0430 \u0441\u0443\u043f\u0435\u0440", false},
		// точка (full stop) contains очк (ru-uk-traps)
		{"\u0412\u0441\u0451, \u0441\u0442\u0430\u0432\u0438\u043c \u0442\u043e\u0447\u043a\u0443 \u0432 \u044d\u0442\u043e\u043c \u0441\u043f\u043e\u0440\u0435, \u043d\u0430\u0434\u043e\u0435\u043b\u043e", false},
		// точно (exactly) contains очк-like sequence (ru-uk-traps)
		{"\u0422\u043e\u0447\u043d\u043e, \u044f \u0438 \u0437\u0430\u0431\u044b\u043b, \u0447\u0442\u043e \u043c\u044b \u0437\u0430\u0432\u0442\u0440\u0430 \u0432\u0441\u0442\u0440\u0435\u0447\u0430\u0435\u043c\u0441\u044f", false},
		// бочка (barrel) contains очк (ru-uk-traps)
		{"\u041a\u0443\u043f\u0438\u043b\u0438 \u0431\u043e\u0447\u043a\u0443 \u0434\u043b\u044f \u0432\u043e\u0434\u044b \u043d\u0430 \u0434\u0430\u0447\u0443", false},
		// девочка (girl) contains очк (ru-uk-traps)
		{"\u0423 \u0421\u0430\u043d\u0438 \u0432\u0447\u0435\u0440\u0430 \u0440\u043e\u0434\u0438\u043b\u0430\u0441\u044c \u0434\u0435\u0432\u043e\u0447\u043a\u0430, \u043f\u043e\u0437\u0434\u0440\u0430\u0432\u043b\u044f\u0435\u043c!", false},
		// уточка (duckling) contains очк (ru-uk-traps)
		{"\u0421\u043c\u043e\u0442\u0440\u0438, \u043a\u0430\u043a\u0430\u044f \u0443\u0442\u043e\u0447\u043a\u0430 \u043f\u043b\u0430\u0432\u0430\u0435\u0442 \u0432 \u043f\u0440\u0443\u0434\u0443, \u0441\u043a\u0438\u043d\u0443\u043b \u0444\u043e\u0442\u043e", false},
		// ласточкой (swallow dive) contains очк (ru-uk-traps)
		{"\u0412\u0438\u0434\u0435\u043b, \u043a\u0430\u043a \u043e\u043d \u043b\u0430\u0441\u0442\u043e\u0447\u043a\u043e\u0439 \u043d\u044b\u0440\u043d\u0443\u043b \u0441 \u0432\u044b\u0448\u043a\u0438? \u041a\u0440\u0430\u0441\u0430\u0432\u0430", false},
		// сорочка (shirt) contains очк (ru-uk-traps)
		{"\u041f\u043e\u0433\u043b\u0430\u0434\u044c \u0441\u043e\u0440\u043e\u0447\u043a\u0443, \u0443 \u0442\u0435\u0431\u044f \u0437\u0430\u0432\u0442\u0440\u0430 \u0441\u043e\u0431\u0435\u0441\u0435\u0434\u043e\u0432\u0430\u043d\u0438\u0435", false},
		// UK квіточка (little flower) contains очк (ru-uk-traps)
		{"\u042f\u043a\u0430 \u0433\u0430\u0440\u043d\u0430 \u043a\u0432\u0456\u0442\u043e\u0447\u043a\u0430 \u0432\u0438\u0440\u043e\u0441\u043b\u0430 \u043d\u0430 \u043f\u0456\u0434\u0432\u0456\u043a\u043e\u043d\u043d\u0456!", false},
		// очки = glasses, plural form near очко (ru-uk-traps)
		{"\u0417\u0430\u0431\u044b\u043b \u043e\u0447\u043a\u0438 \u0434\u043e\u043c\u0430, \u0442\u0435\u043f\u0435\u0440\u044c \u043d\u0438\u0447\u0435\u0433\u043e \u043d\u0435 \u0432\u0438\u0436\u0443 \u043d\u0430 \u0434\u043e\u0441\u043a\u0435", false},
		// очков = points (score), genitive of очко (ru-uk-traps)
		{"\u041d\u0430\u0431\u0440\u0430\u043b 100 \u043e\u0447\u043a\u043e\u0432 \u0432 \u0431\u043e\u0443\u043b\u0438\u043d\u0433\u0435, \u044f \u043c\u0430\u0448\u0438\u043d\u0430", false},
		// UK очок = points in standings, not slang (ru-uk-traps)
		{"\u041d\u0430\u0448\u0456 \u0432\u0447\u043e\u0440\u0430 \u0432\u0437\u044f\u043b\u0438 \u043f'\u044f\u0442\u044c \u043e\u0447\u043e\u043a \u0456 \u0432\u0438\u0439\u0448\u043b\u0438 \u0432 \u043f\u043b\u0435\u0439-\u043e\u0444", false},
		// очкарик = glasses-wearer, contains очк (ru-uk-traps)
		{"\u042f \u0442\u0435\u043f\u0435\u0440\u044c \u043e\u0444\u0438\u0446\u0438\u0430\u043b\u044c\u043d\u043e \u043e\u0447\u043a\u0430\u0440\u0438\u043a, \u0432\u0440\u0430\u0447 \u043f\u0440\u043e\u043f\u0438\u0441\u0430\u043b \u043c\u0438\u043d\u0443\u0441 \u0434\u0432\u0430", false},
		// молочко literally contains substring очко but means milk (ru-uk-traps)
		{"\u0412\u043e\u0437\u044c\u043c\u0438 \u043c\u043e\u043b\u043e\u0447\u043a\u043e \u0438 \u0445\u043b\u0435\u0431 \u043f\u043e \u0434\u043e\u0440\u043e\u0433\u0435 \u0434\u043e\u043c\u043e\u0439", false},
		// манускрипт contains анус inside a word (ru-uk-traps)
		{"\u0412 \u043c\u0443\u0437\u0435\u0435 \u043f\u043e\u043a\u0430\u0437\u044b\u0432\u0430\u043b\u0438 \u0441\u0440\u0435\u0434\u043d\u0435\u0432\u0435\u043a\u043e\u0432\u044b\u0439 \u043c\u0430\u043d\u0443\u0441\u043a\u0440\u0438\u043f\u0442, \u0432\u043f\u0435\u0447\u0430\u0442\u043b\u044f\u0435\u0442", false},
		// тетанус (tetanus) contains анус inside (ru-uk-traps)
		{"\u041d\u0430\u0441\u0442\u0443\u043f\u0438\u043b \u043d\u0430 \u0440\u0436\u0430\u0432\u044b\u0439 \u0433\u0432\u043e\u0437\u0434\u044c, \u0435\u0434\u0443 \u043d\u0430 \u043f\u0440\u0438\u0432\u0438\u0432\u043a\u0443 \u043e\u0442 \u0442\u0435\u0442\u0430\u043d\u0443\u0441\u0430", false},
		// Океанус (Oceanus) contains анус, mythology context (ru-uk-traps)
		{"\u0427\u0438\u0442\u0430\u044e \u0434\u0435\u0442\u044f\u043c \u043c\u0438\u0444\u044b: \u041e\u043a\u0435\u0430\u043d\u0443\u0441 \u2014 \u0442\u0438\u0442\u0430\u043d, \u043e\u0442\u0435\u0446 \u0432\u0441\u0435\u0445 \u0440\u0435\u043a", false},
		// снус (snus) shares н-у-с letters, tobacco product (ru-uk-traps)
		{"\u041e\u043d \u043e\u043f\u044f\u0442\u044c \u0432\u0435\u0441\u044c \u043f\u0435\u0440\u0435\u0440\u044b\u0432 \u043d\u0430 \u0431\u0430\u043b\u043a\u043e\u043d\u0435 \u0441\u043d\u0443\u0441 \u0437\u0430\u043a\u0438\u0434\u044b\u0432\u0430\u043b", false},
		// а ну с... spans word boundary, common imperative phrase (ru-uk-traps)
		{"\u0410 \u043d\u0443 \u0441\u043a\u0430\u0436\u0438 \u044d\u0442\u043e \u043c\u043d\u0435 \u0432 \u043b\u0438\u0446\u043e!", false},
		// а ну сядь — phrase trap, а-н-у-с across spaces (ru-uk-traps)
		{"\u0410 \u043d\u0443 \u0441\u044f\u0434\u044c \u043d\u0430 \u043c\u0435\u0441\u0442\u043e! \u041a\u043e\u043c\u0443 \u0441\u043a\u0430\u0437\u0430\u043b\u0430!", false},
		// UK colloquial ану = come on (ru-uk-traps)
		{"\u0410\u043d\u0443 \u0434\u0430\u0432\u0430\u0439, \u0440\u043e\u0437\u043a\u0430\u0437\u0443\u0439, \u044f\u043a \u0437'\u0457\u0437\u0434\u0438\u0432 \u0443 \u0432\u0456\u0434\u043f\u0443\u0441\u0442\u043a\u0443", false},
		// а ну-ка — idiom, no anus reading (ru-uk-traps)
		{"\u0410 \u043d\u0443-\u043a\u0430 \u0438\u0434\u0438 \u0441\u044e\u0434\u0430, \u0440\u0430\u0437\u0433\u043e\u0432\u043e\u0440 \u0435\u0441\u0442\u044c", false},
		// UK а ну сідай — а-н-у-с spans words (ru-uk-traps)
		{"\u0410 \u043d\u0443 \u0441\u0456\u0434\u0430\u0439 \u0437\u0430 \u0443\u0440\u043e\u043a\u0438, \u0448\u0432\u0438\u0434\u043a\u043e!", false},
		// …ана? Ну с… crosses punctuation and words (ru-uk-traps)
		{"\u0414\u0430\u043d\u0430? \u041d\u0443 \u0441\u043f\u0430\u0441\u0438\u0431\u043e, \u0447\u0442\u043e \u0445\u043e\u0442\u044c \u043f\u0440\u0435\u0434\u0443\u043f\u0440\u0435\u0434\u0438\u043b\u0430 \u0437\u0430\u0440\u0430\u043d\u0435\u0435", false},
		// она у себя — innocent letters scattered across words (ru-uk-traps)
		{"\u041d\u0435 \u0437\u043d\u0430\u044e, \u043e\u043d\u0430 \u0443 \u0441\u0435\u0431\u044f \u0432 \u043a\u0430\u0431\u0438\u043d\u0435\u0442\u0435, \u0437\u0430\u0439\u0434\u0438 \u043f\u043e\u043f\u043e\u0437\u0436\u0435", false},
		// а … ну … с across three words, common phrase (ru-uk-traps)
		{"\u0410 \u043c\u043e\u0436\u0435\u0442, \u043d\u0443 \u0435\u0433\u043e \u0441\u043e\u0432\u0441\u0435\u043c, \u044d\u0442\u043e\u0442 \u043f\u0440\u043e\u0435\u043a\u0442?", false},
		// initials А. Н. + У-surname form а-н-у-с with dots (ru-uk-traps)
		{"\u041e\u0442\u0447\u0435\u0442 \u043f\u043e\u0434\u043f\u0438\u0441\u0430\u043b \u0410. \u041d. \u0423\u0441\u043c\u0430\u043d\u043e\u0432, \u0432\u0441\u0435 \u0432\u043e\u043f\u0440\u043e\u0441\u044b \u043a \u043d\u0435\u043c\u0443", false},
		// manuscript contains literal a-n-u-s substring, innocent word (en-traps)
		{"reviewer 2 rejected my manuscript again, unbelievable", false},
		// planet name in clear astronomy context (en-traps)
		{"did you manage to see Uranus through the new telescope last night?", false},
		// the bot's own repo name, dev context (en-traps)
		{"pushed the new regex to the uranus_tg_bot repo, review pls", false},
		// Roman god in mythology context, not the Cyrillic pun (en-traps)
		{"fun fact: January is named after Janus, the god with two faces", false},
		// tetanus contains a-n-u-s, medical context (en-traps)
		{"stepped on a rusty nail at the dacha, going for a tetanus shot", false},
		// peanuts has anu + t + s, food context (en-traps)
		{"the bar snacks were just peanuts and pretzels", false},
		// Latin 'year'; letter-collapse of nn must not create a match (en-traps)
		{"watching The Crown, 1992 really was the queen's annus horribilis", false},
		// unanimous has a-n...u-s with letters between (en-traps)
		{"the decision was unanimous, we're going with Go", false},
		// dangerous has a-n...u-s scattered inside one word (en-traps)
		{"that crossing is dangerous at night, take the underpass", false},
		// anonymously has gapped a-n...u...s (en-traps)
		{"someone reported the issue anonymously, no idea who", false},
		// possessive of Keanu: anu + apostrophe + s, innocent name (en-traps)
		{"have you seen Keanu's new movie?", false},
		// real actress name containing literal anus substring (en-traps)
		{"Anushka Sharma was in that cricket biopic, right?", false},
		// Armenian given name, clearly a person (en-traps)
		{"my new teammate Anush is from Yerevan, she joins standup tomorrow", false},
		// name possessive: a-n-u + letters + s (en-traps)
		{"Manuel's on call this week, ping him about the outage", false},
		// an + usual spans word boundary with a-n-u-s (en-traps)
		{"he's an usual suspect for this kind of bug tbh", false},
		// an + usher boundary trap (en-traps)
		{"we were late but an usher showed us to our seats", false},
		// 'can u send' spells an-u-s across three words (en-traps)
		{"can u send me the apartment listing?", false},
		// 'a nu' + later s, genre name trap (en-traps)
		{"deftones started as a nu metal band in the 90s", false},
		// 'a number so' scatters a-n-u-s across words (en-traps)
		{"gimme a number so I can transfer you the money", false},
		// 'ban us' ends message with an+us boundary (en-traps)
		{"if we keep spamming stickers the admins will ban us", false},
		// 'Japan uses' has an|us across the space (en-traps)
		{"apparently Japan uses fax machines in government offices still", false},
		// common ESL 'an USB' gives an + u-s (en-traps)
		{"is there an USB port on this monitor?", false},
		// 'an unsigned' has a-n-u-s with n between u and s (en-traps)
		{"legal sent back an unsigned copy of the contract", false},
		// 'an update just' scatters a-n-u...s, very common phrase (en-traps)
		{"heads up, an update just dropped for the app", false},
		// real AV mount brand containing anus substring (en-traps)
		{"mounted the tv on a SANUS bracket, super sturdy", false},
		// Australian National University acronym + following s-word (en-traps)
		{"my cousin just got accepted to ANU, she moves to Canberra soon", false},
		// Vanuatu starts with V-anu, s only later in sentence (en-traps)
		{"we're thinking Vanuatu or Fiji for the honeymoon, seems affordable", false},
		// annual collapses to anu-al; s elsewhere, innocent (en-traps)
		{"annual salary review is next month, wish me luck", false},
		// manual contains anu, no s in word (en-traps)
		{"the setup steps are in the manual, page 12", false},
		// 'a null' boundary gives a-n-u-l, dev phrase (en-traps)
		{"the crash is just a null pointer deref in the parser", false},
		// Latin 'anus' with zero-width space (U+200B) between a and n; reads as the word (unicode-leet)
		{"\u043e\u043d \u0442\u043e\u0442 \u0435\u0449\u0451 a\u200bnus, \u044f \u0441\u0447\u0438\u0442\u0430\u044e", true},
		// Cyrillic 'анус' with zero-width joiner (U+200D) before final с; visually identical to the word (unicode-leet)
		{"\u0430\u043d\u0443\u200d\u0441", true},
		// 'очко' with zero-width spaces between every letter; invisible separators (unicode-leet)
		{"\u043e\u200b\u0447\u200b\u043a\u200b\u043e", true},
		// combining acute accent (U+0301) on а; still reads as анус (unicode-leet)
		{"\u0432 \u0447\u0430\u0442\u0435 \u0437\u0430\u043c\u0435\u0447\u0435\u043d \u0430\u0301\u043d\u0443\u0441", true},
		// combining diaeresis (U+0308) on n; still reads as anus (unicode-leet)
		{"an\u0308us", true},
		// emoji exclamation marks as separators between Cyrillic letters (unicode-leet)
		{"\u0430\u2757\u043d\u2757\u0443\u2757\u0441", true},
		// peach emoji separators between Latin letters; clearly the word (unicode-leet)
		{"\u043d\u0443 \u0442\u044b \u0438 a\U0001f351n\U0001f351u\U0001f351s", true},
		// homoglyph/symbol mix: @=а, $=с around Cyrillic ну; reads анус (unicode-leet)
		{"\u043e\u043d \u043f\u043e\u043b\u043d\u044b\u0439 @\u043d\u0443$", true},
		// Latin a + Cyrillic ну + $; mixed-script homoglyph spelling of анус (unicode-leet)
		{"a\u043d\u0443$", true},
		// pure cross-script homoglyphs (Cyrillic а/у, Latin n/s); visually 'anus' (unicode-leet)
		{"\u0430n\u0443s", true},
		// doubled н obfuscation of анус; human still reads the word (unicode-leet)
		{"\u0430\u043d\u043d\u0443\u0441 \u043a\u0430\u043a\u043e\u0439-\u0442\u043e", true},
		// doubled u obfuscation of Latin anus (unicode-leet)
		{"anuus detected", true},
		// stretched letters (ануууус); obviously the word (unicode-leet)
		{"\u043d\u0443 \u0442\u044b \u0438 \u0430\u043d\u0443\u0443\u0443\u0443\u0441, \u043a\u043e\u043d\u0435\u0447\u043d\u043e", true},
		// the Янус euphemism plus combining acute on Я; chat convention counts it as анус (unicode-leet)
		{"\u043d\u0430\u0448 \u042f\u0301\u043d\u0443\u0441 \u0441\u043d\u043e\u0432\u0430 \u0432 \u044d\u0444\u0438\u0440\u0435", true},
		// fullwidth Latin letters (U+FF41...); reads as anus (unicode-leet)
		{"\uff41\uff4e\uff55\uff53", true},
		// mathematical script Unicode letters; visually spells anus (unicode-leet)
		{"\U0001d4ea\U0001d4f7\U0001d4fe\U0001d4fc", true},
		// combining strikethrough (U+0336) on each letter; word still written and read (unicode-leet)
		{"a\u0336n\u0336u\u0336s\u0336 (\u0437\u0430\u0447\u0435\u0440\u043a\u043d\u0443\u043b, \u043d\u0435 \u0441\u0447\u0438\u0442\u0430\u0435\u0442\u0441\u044f)", true},
		// leet 4 for ч in очко; readable slang mention (unicode-leet)
		{"\u0443 \u043d\u0435\u0433\u043e \u0430\u0436 \u043e4\u043a\u043e \u0441\u044b\u0433\u0440\u0430\u043b\u043e", true},
		// digit zeros for о in очко; leetspeak spelling (unicode-leet)
		{"\u044d\u0442\u043e \u043f\u043e\u043b\u043d\u043e\u0435 0\u0447\u043a0", true},
		// plain unobfuscated очко idiom; baseline positive (unicode-leet)
		{"\u0443 \u043d\u0435\u0433\u043e \u043e\u0447\u043a\u043e \u0441\u044b\u0433\u0440\u0430\u043b\u043e \u043e\u0442 \u0441\u0442\u0440\u0430\u0445\u0430", true},
		// innocent phrase; letters н/у/с scattered, no word spelled (unicode-leet)
		{"\u0441\u043a\u043e\u043b\u044c\u043a\u043e? \u043d\u0443 \u043e\u043a \U0001f44c", false},
		// innocent 'а ну' phrase; а-н-у without с forming the word (unicode-leet)
		{"\u043a\u043b\u0430\u0441\u0441! \u0430 \u043d\u0443 \u0438 \u0447\u0442\u043e", false},
		// Latin near-miss, missing final s; not the word (unicode-leet)
		{"anu", false},
		// Latin near-miss, missing leading a; not the word (unicode-leet)
		{"nus", false},
		// а-н-у-с appear across normal words ('а ну свисти'); human reads an innocent phrase (unicode-leet)
		{"\u0430 \u043d\u0443 \u0441\u0432\u0438\u0441\u0442\u0438 \u0434\u0430\u0432\u0430\u0439!", false},
		// letters а/н/у/с spread across innocent words; no one reads анус here (unicode-leet)
		{"\u0430 \u043e\u043d \u0443\u0441 \u043e\u0442\u0440\u0430\u0441\u0442\u0438\u043b, \u0432\u0438\u0434\u0435\u043b?", false},
		// Ukrainian 'ану' (come on) without с; innocent, despite а-н-у prefix (unicode-leet)
		{"\u0430\u043d\u0443 \u0445\u043e\u0434\u0438 \u0441\u044e\u0434\u0438, \u0449\u043e\u0441\u044c \u043f\u043e\u043a\u0430\u0436\u0443", false},
		// emoji-separated letters spell only 'ну' (emphasis), not the word (unicode-leet)
		{"\u043d\u2757\u0443\u2757 \u043f\u043e\u0435\u0445\u0430\u043b\u0438!", false},
		// 'anus' only as accidental substring of manuscript; innocent word (unicode-leet)
		{"reading an old manuscript rn", false},
		// 'an us' across word boundary in a normal English phrase; not perceived as the word (unicode-leet)
		{"it's an us vs them thing", false},
		// 'очко' substring inside очков (game points); innocent meaning (unicode-leet)
		{"\u043d\u0430\u0431\u0440\u0430\u043b 100 \u043e\u0447\u043a\u043e\u0432, \u0438\u0437\u0438", false},
		// очки = glasses; near-identical letters but innocent word (unicode-leet)
		{"\u043a\u0443\u043f\u0438\u043b \u043d\u043e\u0432\u044b\u0435 \u043e\u0447\u043a\u0438 \u0432 \u043e\u043f\u0442\u0438\u043a\u0435", false},
		// peach emoji in a literal fruit context; no trigger word spelled (unicode-leet)
		{"\u043f\u0435\u0440\u0441\u0438\u043a\u0438 \U0001f351 \u043a\u0443\u043f\u0438\u043b \u043d\u0430 \u0440\u044b\u043d\u043a\u0435", false},
	})
}
