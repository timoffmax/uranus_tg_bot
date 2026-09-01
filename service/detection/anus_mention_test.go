package detection

import "testing"

type mentionCase struct {
	text        string
	shouldMatch bool
}

func runMentionCases(t *testing.T, cases []mentionCase) {
	t.Helper()

	for _, c := range cases {
		c := c

		t.Run(c.text, func(t *testing.T) {
			got := IsAnusMention(c.text)

			if got != c.shouldMatch {
				t.Errorf("IsAnusMention(%q) = %v, want %v", c.text, got, c.shouldMatch)
			}
		})
	}
}

func TestIsAnusMentionPositives(t *testing.T) {
	runMentionCases(t, []mentionCase{
		{"anus", true},
		{"ANUS", true},
		{"aNuS", true},
		{"anuses", true},
		{"what an anus", true},
		{"анус", true},
		{"АНУС", true},
		{"ануса", true},
		{"анусом", true},
		{"анусе", true},
		{"анусы", true},
		{"анусик", true},
		{"в анусі", true},
		{"анусу", true},
		{"Янус", true},
		{"янусом", true},
		{"очко", true},
		{"Очко", true},
		{"очка", true},
		{"очку", true},
		{"очком", true},
		{"об очке", true},
		{"в очці", true},
		{"о4ко", true},
		{"0чко", true},
		{"очк0", true},
		{"а.н.у.с", true},
		{"а-н-у-с", true},
		{"а*н*у*с", true},
		{"a.n.u.s", true},
		{"a-n-u-s", true},
		{"a_n_u_s", true},
		{"а н у с", true},
		{"a n u s!", true},
		{"о ч к о", true},
		{"@nus", true},
		{"anu$", true},
		{"4nus", true},
		{"@ну$", true},
		{"аннус", true},
		{"anuus", true},
		{"аааанус", true},
		{"ануссс", true},
		{"аnus", true},
		{"ануs", true},
		{"очkо", true},
		{"а❗н❗у❗с", true},
		{"a🍑n🍑u🍑s", true},
		{"a​nus", true},
		{"а́нус", true},
		{"а,н,у,с", true},
		{"смотри какой аnус", true},
	})
}

func TestIsAnusMentionNegatives(t *testing.T) {
	runMentionCases(t, []mentionCase{
		{"", false},
		{"manuscript", false},
		{"Uranus", false},
		{"did you see Uranus through the telescope?", false},
		{"Janus", false},
		{"tetanus", false},
		{"peanuts", false},
		{"an usher showed us in", false},
		{"an usual thing", false},
		{"can u send it", false},
		{"a nu metal band", false},
		{"манускрипт", false},
		{"тетанус", false},
		{"океанус", false},
		{"снус", false},
		{"дочкой", false},
		{"гуляю с дочкой", false},
		{"точка", false},
		{"точно", false},
		{"бочка", false},
		{"девочка", false},
		{"уточка", false},
		{"ласточкой", false},
		{"сорочка", false},
		{"квіточка", false},
		{"садочок", false},
		{"садочку", false},
		{"веду малого в садочок", false},
		{"діти сьогодні в садочку", false},
		{"в цій точці", false},
		{"дочці купив подарунок", false},
		{"надел очки", false},
		{"набрал 100 очков", false},
		{"очкарик", false},
		{"п'ять очок", false},
		{"а ну сядь!", false},
		{"а ну скажи", false},
		{"а ну с чего начнём", false},
		{"ану давай", false},
		{"а ну-ка иди сюда", false},
		{"а ну сідай", false},
		{"Дана? Ну спасибо", false},
		{"я ну не знаю", false},
		{"она у себя?", false},
		{"А. Н. Усманов", false},
		{"ану", false},
		{"нус", false},
		{"ну с", false},
	})
}
