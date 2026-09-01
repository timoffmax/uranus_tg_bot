package detection

import "testing"

// Regression suite from the second adversarial round, which attacked the
// hardened detector. Everything here was empirically confirmed as a defect
// against the previous revision; the expectations encode the fixed behavior.

func TestIsAnusMentionVerbEndings(t *testing.T) {
	// The -анусь/-ануся ending of everyday reflexive verbs contains "анус"
	// and used to fire the glued-compound rule on daily chat traffic.
	runMentionCases(t, []mentionCase{
		{"я останусь дома", false},
		{"останусь при своём мнении", false},
		{"Я останусь на работе до восьми", false},
		{"я останусь ночевать у вас можно?", false},
		{"останусь", false},
		{"остануся", false},
		{"як дістануся - напишу", false},
		{"я дістанусь до тебе завтра", false},
		{"зостануся тут", false},
		{"розстануся", false},
		{"расстанусь с ней", false},
		{"достанусь", false},
		{"кому достанусь я", false},
		{"обманусь", false},
		{"я на этом не обманусь", false},
		{"пристанусь", false},
		{"стануся", false},
		{"завтра мотанусь в город", false},
		{"смотанусь за пивом", false},
		{"ломанусь на распродажу", false},
		{"ща ломанусь за билетами", false},
		{"рванусь", false},
		{"шуганусь", false},
		{"толканусь", false},
		{"ебанусь я с этой работой", false},
		{"ща ебанусь", false},
		{"ебанусь, какой дорогой бензин", false},
		{"да я долбанусь так", false},
		{"наебанусь", false},
		{"гребанусь", false},
		{"сиганусь", false},
		{"хапанусь", false},
		{"тряханусь", false},
		{"саданусь", false},
		{"шибанусь", false},
		{"драпанусь", false},
		{"звезданусь", false},
		{"дёрганусь", false},
		{"тресканусь", false},
		// Controls that must stay innocent for other reasons
		{"клянусь", false},
		{"вернусь", false},
		{"обернусь", false},
		{"нагнусь", false},
		{"оглянусь", false},
		{"потянусь", false},
		{"растянусь", false},
		{"затянусь", false},
		{"проснусь", false},
		{"синус", false},
		{"бонус", false},
		{"конус", false},
		{"ананас", false},
	})
}

func TestIsAnusMentionInnocentVocabulary(t *testing.T) {
	runMentionCases(t, []mentionCase{
		// Brand and name transliterations containing "анус"
		{"Купили новую стиралку, Занусси, на 7 кг", false},
		{"какую стиралку брать, Занусси или Бош", false},
		{"занусси", false},
		{"Занусі", false},
		{"Zanussi", false},
		// Slavic diminutives built on -ануся/-анусь
		{"Данусю, привіт", false},
		{"Дануся прийшла", false},
		{"Гануся дзвонила", false},
		{"Ануся вже спить", false},
		{"Оксануся, привіт", false},
		{"Іванусь прийшов", false},
		{"Мар'януся дзвонила", false},
		{"Ганус позвонил", false},
		{"Danusia jest miła", false},
		{"Janusz przyszedł", false},
		// Latinate names transliterated into Cyrillic
		{"читаю про императора Адриануса", false},
		{"Стефанус Ван Дейк", false},
		{"Марцианус", false},
		{"Урбанус", false},
		{"Романус", false},
		{"Сильванус", false},
		{"платанус росте у парку", false},
		// Prefixed forms of the innocent dictionary words
		{"вкололи противотетанусную сыворотку в травме", false},
		{"противотетанусная сыворотка", false},
		{"антитетанусный иммуноглобулин", false},
		{"постманускриптный анализ", false},
		{"псевдоманускрипт нашли", false},
		{"палеоокеанус существовал", false},
		{"тетанус", false},
		{"манускрипт", false},
		{"океанусе", false},
	})
}

func TestIsAnusMentionDroppedSpacePhrases(t *testing.T) {
	// "ану" plus a с-word with the space dropped is the most common mobile
	// typing artifact in these languages, not an anus mention.
	runMentionCases(t, []mentionCase{
		{"анусядь уже наконец", false},
		{"анусядь", false},
		{"анусядьте", false},
		{"анусідай будь ласка", false},
		{"анусам", false},
		{"анусиди", false},
		{"анусюда", false},
		{"анусюди", false},
		{"анусекунду", false},
		{"анусекундочку", false},
		{"анусерьёзно", false},
		{"анусерйозно", false},
		{"анусначала расскажи", false},
		{"янусядь", false},
		// Emoji, symbol, and invisible glue must not bridge the same phrase
		{"Ану😡сядь на место, кому сказала", false},
		{"ану🔥сідай за уроки, швидко", false},
		{"ану🤔собери игрушки быстро", false},
		{"Ану🔥сідай", false},
		{"ану*сядь", false},
		{"ану|сядь", false},
		{"ану=сядь", false},
		{"ану+сядь", false},
		{"а_ну_сядь", false},
		{"а★ну★с", false},
		{"а​ну​сядь", false},
		{"скопировал с сайта: а­ну­сядь", false},
		{"Яну🎉Сашка і Олю запроси", false},
	})
}

func TestIsAnusMentionHandlesAndCode(t *testing.T) {
	runMentionCases(t, []mentionCase{
		{"пиши в поддержку @an_support, они помогут", false},
		{"@an_service", false},
		{"@an_sergeev", false},
		{"@ан_сергеев", false},
		{"@anu_sasha", false},
		{"vk.com/an_us", false},
		{"падает на AN_SUCCESS, посмотри логи", false},
		{"MAX_AN_SIZE", false},
		{"ERR_AN_USED", false},
		{"const AN_SEC = 60", false},
		{"an_size is the field", false},
		{"var an_s = 5", false},
		{"an_since", false},
		{"scan_size", false},
		{"plan_summary", false},
		{"#ану_сюрприз", false},
		{"#Ану_Сядь", false},
	})
}

func TestIsAnusMentionPartialObfuscation(t *testing.T) {
	// A single sentence-punctuation character inside the word is the
	// cheapest dodge there is, and must not defeat detection.
	runMentionCases(t, []mentionCase{
		{"да ты просто а-нус какой-то", true},
		{"ну ты и ан-ус, честно", true},
		{"а-нус", true},
		{"ан-ус", true},
		{"а.нус", true},
		{"ан.ус", true},
		{"а,нус", true},
		{"ан,ус", true},
		{"а'нус", true},
		{"ан'ус", true},
		{"a.nus", true},
		{"an.us", true},
		{"a-nus", true},
		{"an-us", true},
		{"а..нус", true},
		{"а...нус", true},
		{"а.н.ус", true},
		{"а-н-ус", true},
		{"ну и ан.ус же он", true},
		{"полный а.нус, ребят", true},
		{"he is such an a-nus", true},
		{"порву оч-ко", true},
		{"о-чко", true},
		{"очк-о", true},
		{"och-ko", true},
		// A dot at the оч|ко boundary is the abbreviation of "очень"
		// ("оч.ко мне зайдёшь?"), so only the hyphen counts there
		{"оч.ко", false},
		{"оч.ко мне зайдёшь?", false},
		// A separator at the u|s boundary stays banned even alongside a
		// second one: "а-ну-с" and "я...ну...с работы еду" are ordinary
		{"ан.у.с", false},
		{"ан-у-с", false},
		{"а-ну-с, поехали", false},
		{"я...ну...с работы еду", false},
		{"а…ну…с ним поговорю", false},
		// The u|s boundary stays banned — that is where the innocent
		// collisions live, so these remain deliberate misses
		{"ану-с", false},
		{"anu-s", false},
		{"anu.s@gmail.com", false},
		{"ANU's campus is huge", false},
		{"the AN/USC-38 satcom terminal", false},
		{"а-ну-сядь", false},
		{"Ану,сідай!", false},
	})
}

func TestIsAnusMentionCensored(t *testing.T) {
	runMentionCases(t, []mentionCase{
		{"а**с ты, а не человек", true},
		{"а**с", true},
		{"а***с", true},
		{"ну ты и *нус", true},
		{"*нус", true},
		{"а*ус", true},
		{"ан**", true},
		{"ну ты и ану*", false},
		{"оч*о", true},
		{"о*ко", true},
		{"очк*", true},
		{"*чко", true},
		{"о**о", true},
		{"ан*с", true},
		{"оч*ко", true},
	})
}

func TestIsAnusMentionGluedCompounds(t *testing.T) {
	runMentionCases(t, []mentionCase{
		{"ты просто superanus", true},
		{"megaanus", true},
		{"ultraanus", true},
		{"protoanus", true},
		{"youranus", true},
		{"myanus lol", true},
		{"theanus", true},
		{"суперанус", true},
		{"мегаанус", true},
		{"турбоанус", true},
		{"напіванус", true},
	})
}

func TestIsAnusMentionExoticHomoglyphs(t *testing.T) {
	runMentionCases(t, []mentionCase{
		{"ʙɪɢ ᴀɴᴜꜱ ᴇɴᴇʀɢʏ", true},
		{"anuꜱ", true},
		{"аㅤнус", true},
		{"аㅤнㅤуㅤс", true},
		{"aᅟnus", true},
		{"ΑΝUS", true},
		{"ΑΝΥΣ", true},
		{"aνus", true},
		{"anuσ", true},
		{"ᴏчко", true},
		{"очᴋо", true},
		{"ᴏᴄʜᴋᴏ", true},
		{"ΟЧΚΟ", true},
		{"οчκο", true},
		{"очκо", true},
	})
}

func TestIsAnusMentionSeparatorLimits(t *testing.T) {
	runMentionCases(t, []mentionCase{
		// Long separator runs still read as the word
		{"а👨‍👩‍👧‍👦нус", true},
		{"а*******нус", true},
		{"а👏👏👏👏👏👏👏нус", true},
		// Ordinary code and enumerations must not assemble it
		{"условие такое: if (a > n && u < s) return", false},
		{"a && n || u && s", false},
		{"go func(a, n, u, s int) {}", false},
		{"select a, n, u, s from t", false},
		{"| a | n | u | s |", false},
		{"буквы a, n, u, s", false},
		{"a -> n -> u -> s", false},
		{"sum += a[n]*s[i];", false},
		{"printf(\"an%s\", w)", false},
	})
}

// Round three: the morphology whitelists must not swallow "ану" plus a
// с-word, and the closed ending lists must reach their consonant-initial
// entries.

func TestIsAnusMentionDroppedSpaceMorphology(t *testing.T) {
	runMentionCases(t, []mentionCase{
		{"ануснова здорово, опять двадцать пять", false},
		{"анусними шапку в помещении", false},
		{"ануснег убери с крыльца", false},
		{"ануснизу подпиши", false},
		{"ануснять успел?", false},
		{"анусніг замітає дорогу", false},
		{"анусами тогда разбирайтесь", false},
		{"анусами и решайте", false},
		{"анусо мной поедешь?", false},
		{"ану снова здорово", false},
		// Genuine adjective and declension forms must still register
		{"анусный", true},
		{"анусного", true},
		{"анусными", true},
		{"анусні", true},
		{"анусов", true},
		{"анусів", true},
		{"анусах", true},
		{"анусоид", true},
		{"анусоїд", true},
	})
}

func TestIsAnusMentionCoinedWords(t *testing.T) {
	runMentionCases(t, []mentionCase{
		{"you absolute anusface", true},
		{"anushole", true},
		{"anushead", true},
		{"anusman", true},
		{"anusboy", true},
		{"anuslord", true},
		{"anusbrain", true},
		{"anusgate", true},
		{"anusless", true},
		{"anussy energy today", true},
		{"anusy", true},
		{"ануська", true},
		{"ануську", true},
		{"анусяра", true},
		{"ну ты и анусяра, конечно", true},
		{"анусмен", true},
		{"у них там ануси болять", true},
		{"два ануси на двох", true},
		// Not coinages
		{"Anushka Sharma", false},
		{"Supernus SUPN earnings today", false},
		{"supernus", false},
		{"thenus", false},
		{"mynus", false},
	})
}

func TestIsAnusMentionCensoredScript(t *testing.T) {
	runMentionCases(t, []mentionCase{
		// Latin globs, typo corrections, and markdown emphasis are not
		// censored spellings
		{"i said an* not a", false},
		{"ls an*", false},
		{"rm -rf an*", false},
		{"git add an*", false},
		{"find . -name 'an*'", false},
		{"the **US** office is closed monday", false},
		{"it's on **us** this time", false},
		{"between **us** girls", false},
		{"a**s", false},
		// Cyrillic censoring still counts
		{"ан**", true},
		{"а**с", true},
		{"оч**", true},
	})
}

func TestIsAnusMentionStretchedOchko(t *testing.T) {
	runMentionCases(t, []mentionCase{
		{"очкоо", true},
		{"очкооо", true},
		{"ОЧКООО", true},
		{"очкаа", true},
		{"очкуу", true},
		{"очкомм", true},
		{"оочкоо", true},
		{"ochkoo", true},
		{"ochku", true},
		{"оооочко", true},
		{"оччко", true},
	})
}

func TestIsAnusMentionInvisiblesAndDashes(t *testing.T) {
	runMentionCases(t, []mentionCase{
		// Zero-width characters must neither hide the word nor glue phrases
		{"ану‍с", true},
		{"а​нус", true},
		{"а​ну​сиди тихо", false},
		{"а​ну​сам попробуй", false},
		{"а­ну­сідай", false},
		{"ану*сам попробуй", false},
		{"ану*сиди тихо", false},
		{"#анус_дня", true},
		{"anus_lover", true},
		// Typographic dashes read exactly like the hyphen
		{"ан—ус", true},
		{"а–нус", true},
		{"а‑нус", true},
		{"а....нус", true},
		// Code and data must not assemble the word
		{"print(a,n,u,s)", false},
		{"SELECT a,n,u,s FROM t", false},
		{"[\"a\",\"n\",\"u\",\"s\"]", false},
		{"columns=a,n,u,s", false},
		{"а,н,у,с", true},
	})
}

// Round four: decorating the particle "а-ну" must not revive the
// dropped-space phrases, and stress marks must not split words.

func TestIsAnusMentionDecoratedParticle(t *testing.T) {
	runMentionCases(t, []mentionCase{
		{"а-нусиди тихо", false},
		{"а-нусам попробуй", false},
		{"а-нусекунду, я перезвоню", false},
		{"а-нусекундочку", false},
		{"а-нусначала расскажи", false},
		{"а-нуснова здорово", false},
		{"а-нусерьёзно", false},
		{"а-нусами разбирайтесь", false},
		{"а-нусними шапку", false},
		{"а-нуснег убери", false},
		{"а-нусніг замітає", false},
		{"а-нусідай за уроки", false},
		{"а-нусо мной поедешь?", false},
		{"а-нусоберись быстро", false},
		{"А-НУСИДИ ТИХО", false},
		{"а,нусиди", false},
		{"а.нусиди", false},
		{"а'нусиди", false},
		{"а–нусиди", false},
		{"а*нусиди", false},
		{"а🔥нусиди", false},
		{"анусойди с дороги", false},
		{"Анусойди уже, я проехать не могу", false},
		{"анусойдёт", false},
		{"ану сойди с дороги", false},
		// Genuine declensions after a decorated spelling still count
		{"а-нус", true},
		{"а-нусом", true},
		{"ан.ус", true},
		{"анусоид", true},
		{"анусоида", true},
	})
}

func TestIsAnusMentionStressMarks(t *testing.T) {
	// A combining stress mark must not act as a word boundary.
	runMentionCases(t, []mentionCase{
		{"она в очка́х, не узнал", false},
		{"с очка́ми проблема", false},
		{"по очка́м ведём", false},
		{"набрал 100 очко́в", false},
		{"он очка́рик с детства", false},
		{"тет́анус лечится", false},
		{"ур́анус в телескоп", false},
		{"з́анусси или Бош", false},
		{"плат́анус росте", false},
		{"анус́ядь уже наконец", false},
		{"анус́нова здорово", false},
		{"анус́ами разбирайтесь", false},
		{"tet́anus", false},
		// Marked spellings of the word itself still count
		{"а́нус", true},
		{"в чате замечен а́нус", true},
	})
}

func TestIsAnusMentionLatinMasks(t *testing.T) {
	// Latin masking collides with globs and identifiers, so it is not
	// supported; the Cyrillic equivalents are.
	runMentionCases(t, []mentionCase{
		{"ls an*s", false},
		{"rm -rf an*s", false},
		{"git add an*s", false},
		{"find . -name 'an*s'", false},
		{"mv an*s /tmp", false},
		{"ls an?s", false},
		{"res = an*s", false},
		{"an*s.go", false},
		{"vk.com/an*s", false},
		{"ан*с", true},
		{"ан_с", true},
	})
}

func TestIsAnusMentionAdjectiveForms(t *testing.T) {
	runMentionCases(t, []mentionCase{
		{"я попал в анусную ситуацию", true},
		{"анусную", true},
		{"анусною", true},
		{"це анусна ситуація", true},
		{"анусну справу закрили", true},
		{"анусної", true},
		{"анусній", true},
		{"анусною", true},
		// Still innocent
		{"противотетанусную сыворотку", false},
		{"ануснова здорово", false},
	})
}
