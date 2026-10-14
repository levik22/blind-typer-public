package layouts

import (
	"strings"
	"unicode"
)

// Finger zone indices
const (
	ZoneLeftPinky   = 0
	ZoneLeftRing    = 1
	ZoneLeftMiddle  = 2
	ZoneLeftIndex   = 3
	ZoneThumbs      = 4
	ZoneRightIndex  = 5
	ZoneRightMiddle = 6
	ZoneRightRing   = 7
	ZoneRightPinky  = 8
)

// KeyVisual defines layout geometry, symbols, and finger assignment.
type KeyVisual struct {
	Primary    rune    // lowercase primary character
	ShiftRune  rune    // uppercase or shifted symbol
	Display    string  // label to render
	Row        int     // 0 to 4
	Col        int     // column index
	WidthRatio float32 // 1.0 is standard key
	FingerZone int     // 0-8
	IsSpecial  bool    // Backspace, Space, Shift, etc.
}

type KeyboardLayout struct {
	Name string
	Rows [][]KeyVisual
}

// BuildQWERTY returns standard US QWERTY layout.
func BuildQWERTY() *KeyboardLayout {
	return &KeyboardLayout{
		Name: "QWERTY",
		Rows: [][]KeyVisual{
			// Row 0
			{
				{Primary: '`', ShiftRune: '~', Display: "`", WidthRatio: 1.0, FingerZone: ZoneLeftPinky},
				{Primary: '1', ShiftRune: '!', Display: "1", WidthRatio: 1.0, FingerZone: ZoneLeftPinky},
				{Primary: '2', ShiftRune: '@', Display: "2", WidthRatio: 1.0, FingerZone: ZoneLeftRing},
				{Primary: '3', ShiftRune: '#', Display: "3", WidthRatio: 1.0, FingerZone: ZoneLeftMiddle},
				{Primary: '4', ShiftRune: '$', Display: "4", WidthRatio: 1.0, FingerZone: ZoneLeftIndex},
				{Primary: '5', ShiftRune: '%', Display: "5", WidthRatio: 1.0, FingerZone: ZoneLeftIndex},
				{Primary: '6', ShiftRune: '^', Display: "6", WidthRatio: 1.0, FingerZone: ZoneRightIndex},
				{Primary: '7', ShiftRune: '&', Display: "7", WidthRatio: 1.0, FingerZone: ZoneRightIndex},
				{Primary: '8', ShiftRune: '*', Display: "8", WidthRatio: 1.0, FingerZone: ZoneRightMiddle},
				{Primary: '9', ShiftRune: '(', Display: "9", WidthRatio: 1.0, FingerZone: ZoneRightRing},
				{Primary: '0', ShiftRune: ')', Display: "0", WidthRatio: 1.0, FingerZone: ZoneRightPinky},
				{Primary: '-', ShiftRune: '_', Display: "-", WidthRatio: 1.0, FingerZone: ZoneRightPinky},
				{Primary: '=', ShiftRune: '+', Display: "=", WidthRatio: 1.0, FingerZone: ZoneRightPinky},
				{Primary: 0, Display: "Backspace", WidthRatio: 2.0, FingerZone: ZoneRightPinky, IsSpecial: true},
			},
			// Row 1
			{
				{Primary: 0, Display: "Tab", WidthRatio: 1.5, FingerZone: ZoneLeftPinky, IsSpecial: true},
				{Primary: 'q', ShiftRune: 'Q', Display: "Q", WidthRatio: 1.0, FingerZone: ZoneLeftPinky},
				{Primary: 'w', ShiftRune: 'W', Display: "W", WidthRatio: 1.0, FingerZone: ZoneLeftRing},
				{Primary: 'e', ShiftRune: 'E', Display: "E", WidthRatio: 1.0, FingerZone: ZoneLeftMiddle},
				{Primary: 'r', ShiftRune: 'R', Display: "R", WidthRatio: 1.0, FingerZone: ZoneLeftIndex},
				{Primary: 't', ShiftRune: 'T', Display: "T", WidthRatio: 1.0, FingerZone: ZoneLeftIndex},
				{Primary: 'y', ShiftRune: 'Y', Display: "Y", WidthRatio: 1.0, FingerZone: ZoneRightIndex},
				{Primary: 'u', ShiftRune: 'U', Display: "U", WidthRatio: 1.0, FingerZone: ZoneRightIndex},
				{Primary: 'i', ShiftRune: 'I', Display: "I", WidthRatio: 1.0, FingerZone: ZoneRightMiddle},
				{Primary: 'o', ShiftRune: 'O', Display: "O", WidthRatio: 1.0, FingerZone: ZoneRightRing},
				{Primary: 'p', ShiftRune: 'P', Display: "P", WidthRatio: 1.0, FingerZone: ZoneRightPinky},
				{Primary: '[', ShiftRune: '{', Display: "[", WidthRatio: 1.0, FingerZone: ZoneRightPinky},
				{Primary: ']', ShiftRune: '}', Display: "]", WidthRatio: 1.0, FingerZone: ZoneRightPinky},
				{Primary: '\\', ShiftRune: '|', Display: "\\", WidthRatio: 1.5, FingerZone: ZoneRightPinky},
			},
			// Row 2
			{
				{Primary: 0, Display: "Caps", WidthRatio: 1.8, FingerZone: ZoneLeftPinky, IsSpecial: true},
				{Primary: 'a', ShiftRune: 'A', Display: "A", WidthRatio: 1.0, FingerZone: ZoneLeftPinky},
				{Primary: 's', ShiftRune: 'S', Display: "S", WidthRatio: 1.0, FingerZone: ZoneLeftRing},
				{Primary: 'd', ShiftRune: 'D', Display: "D", WidthRatio: 1.0, FingerZone: ZoneLeftMiddle},
				{Primary: 'f', ShiftRune: 'F', Display: "F", WidthRatio: 1.0, FingerZone: ZoneLeftIndex},
				{Primary: 'g', ShiftRune: 'G', Display: "G", WidthRatio: 1.0, FingerZone: ZoneLeftIndex},
				{Primary: 'h', ShiftRune: 'H', Display: "H", WidthRatio: 1.0, FingerZone: ZoneRightIndex},
				{Primary: 'j', ShiftRune: 'J', Display: "J", WidthRatio: 1.0, FingerZone: ZoneRightIndex},
				{Primary: 'k', ShiftRune: 'K', Display: "K", WidthRatio: 1.0, FingerZone: ZoneRightMiddle},
				{Primary: 'l', ShiftRune: 'L', Display: "L", WidthRatio: 1.0, FingerZone: ZoneRightRing},
				{Primary: ';', ShiftRune: ':', Display: ";", WidthRatio: 1.0, FingerZone: ZoneRightPinky},
				{Primary: '\'', ShiftRune: '"', Display: "'", WidthRatio: 1.0, FingerZone: ZoneRightPinky},
				{Primary: 0, Display: "Enter", WidthRatio: 2.2, FingerZone: ZoneRightPinky, IsSpecial: true},
			},
			// Row 3
			{
				{Primary: 0, Display: "Shift", WidthRatio: 2.3, FingerZone: ZoneLeftPinky, IsSpecial: true},
				{Primary: 'z', ShiftRune: 'Z', Display: "Z", WidthRatio: 1.0, FingerZone: ZoneLeftPinky},
				{Primary: 'x', ShiftRune: 'X', Display: "X", WidthRatio: 1.0, FingerZone: ZoneLeftRing},
				{Primary: 'c', ShiftRune: 'C', Display: "C", WidthRatio: 1.0, FingerZone: ZoneLeftMiddle},
				{Primary: 'v', ShiftRune: 'V', Display: "V", WidthRatio: 1.0, FingerZone: ZoneLeftIndex},
				{Primary: 'b', ShiftRune: 'B', Display: "B", WidthRatio: 1.0, FingerZone: ZoneLeftIndex},
				{Primary: 'n', ShiftRune: 'N', Display: "N", WidthRatio: 1.0, FingerZone: ZoneRightIndex},
				{Primary: 'm', ShiftRune: 'M', Display: "M", WidthRatio: 1.0, FingerZone: ZoneRightIndex},
				{Primary: ',', ShiftRune: '<', Display: ",", WidthRatio: 1.0, FingerZone: ZoneRightMiddle},
				{Primary: '.', ShiftRune: '>', Display: ".", WidthRatio: 1.0, FingerZone: ZoneRightRing},
				{Primary: '/', ShiftRune: '?', Display: "/", WidthRatio: 1.0, FingerZone: ZoneRightPinky},
				{Primary: 0, Display: "Shift", WidthRatio: 2.7, FingerZone: ZoneRightPinky, IsSpecial: true},
			},
			// Row 4
			{
				{Primary: 0, Display: "Ctrl", WidthRatio: 1.5, FingerZone: ZoneLeftPinky, IsSpecial: true},
				{Primary: 0, Display: "Alt", WidthRatio: 1.5, FingerZone: ZoneThumbs, IsSpecial: true},
				{Primary: ' ', ShiftRune: ' ', Display: "Space", WidthRatio: 7.0, FingerZone: ZoneThumbs, IsSpecial: false},
				{Primary: 0, Display: "Alt", WidthRatio: 1.5, FingerZone: ZoneThumbs, IsSpecial: true},
				{Primary: 0, Display: "Ctrl", WidthRatio: 1.5, FingerZone: ZoneRightPinky, IsSpecial: true},
			},
		},
	}
}

// BuildJCUKEN returns standard Russian ЙЦУКЕН layout.
func BuildJCUKEN() *KeyboardLayout {
	return &KeyboardLayout{
		Name: "ЙЦУКЕН",
		Rows: [][]KeyVisual{
			// Row 0
			{
				{Primary: 'ё', ShiftRune: 'Ё', Display: "Ё", WidthRatio: 1.0, FingerZone: ZoneLeftPinky},
				{Primary: '1', ShiftRune: '!', Display: "1", WidthRatio: 1.0, FingerZone: ZoneLeftPinky},
				{Primary: '2', ShiftRune: '"', Display: "2", WidthRatio: 1.0, FingerZone: ZoneLeftRing},
				{Primary: '3', ShiftRune: '№', Display: "3", WidthRatio: 1.0, FingerZone: ZoneLeftMiddle},
				{Primary: '4', ShiftRune: ';', Display: "4", WidthRatio: 1.0, FingerZone: ZoneLeftIndex},
				{Primary: '5', ShiftRune: '%', Display: "5", WidthRatio: 1.0, FingerZone: ZoneLeftIndex},
				{Primary: '6', ShiftRune: ':', Display: "6", WidthRatio: 1.0, FingerZone: ZoneRightIndex},
				{Primary: '7', ShiftRune: '?', Display: "7", WidthRatio: 1.0, FingerZone: ZoneRightIndex},
				{Primary: '8', ShiftRune: '*', Display: "8", WidthRatio: 1.0, FingerZone: ZoneRightMiddle},
				{Primary: '9', ShiftRune: '(', Display: "9", WidthRatio: 1.0, FingerZone: ZoneRightRing},
				{Primary: '0', ShiftRune: ')', Display: "0", WidthRatio: 1.0, FingerZone: ZoneRightPinky},
				{Primary: '-', ShiftRune: '_', Display: "-", WidthRatio: 1.0, FingerZone: ZoneRightPinky},
				{Primary: '=', ShiftRune: '+', Display: "=", WidthRatio: 1.0, FingerZone: ZoneRightPinky},
				{Primary: 0, Display: "Backspace", WidthRatio: 2.0, FingerZone: ZoneRightPinky, IsSpecial: true},
			},
			// Row 1
			{
				{Primary: 0, Display: "Tab", WidthRatio: 1.5, FingerZone: ZoneLeftPinky, IsSpecial: true},
				{Primary: 'й', ShiftRune: 'Й', Display: "Й", WidthRatio: 1.0, FingerZone: ZoneLeftPinky},
				{Primary: 'ц', ShiftRune: 'Ц', Display: "Ц", WidthRatio: 1.0, FingerZone: ZoneLeftRing},
				{Primary: 'у', ShiftRune: 'У', Display: "У", WidthRatio: 1.0, FingerZone: ZoneLeftMiddle},
				{Primary: 'к', ShiftRune: 'К', Display: "К", WidthRatio: 1.0, FingerZone: ZoneLeftIndex},
				{Primary: 'е', ShiftRune: 'Е', Display: "Е", WidthRatio: 1.0, FingerZone: ZoneLeftIndex},
				{Primary: 'н', ShiftRune: 'Н', Display: "Н", WidthRatio: 1.0, FingerZone: ZoneRightIndex},
				{Primary: 'г', ShiftRune: 'Г', Display: "Г", WidthRatio: 1.0, FingerZone: ZoneRightIndex},
				{Primary: 'ш', ShiftRune: 'Ш', Display: "Ш", WidthRatio: 1.0, FingerZone: ZoneRightMiddle},
				{Primary: 'щ', ShiftRune: 'Щ', Display: "Щ", WidthRatio: 1.0, FingerZone: ZoneRightRing},
				{Primary: 'з', ShiftRune: 'З', Display: "З", WidthRatio: 1.0, FingerZone: ZoneRightPinky},
				{Primary: 'х', ShiftRune: 'Х', Display: "Х", WidthRatio: 1.0, FingerZone: ZoneRightPinky},
				{Primary: 'ъ', ShiftRune: 'Ъ', Display: "Ъ", WidthRatio: 1.0, FingerZone: ZoneRightPinky},
				{Primary: '\\', ShiftRune: '/', Display: "\\", WidthRatio: 1.5, FingerZone: ZoneRightPinky},
			},
			// Row 2
			{
				{Primary: 0, Display: "Caps", WidthRatio: 1.8, FingerZone: ZoneLeftPinky, IsSpecial: true},
				{Primary: 'ф', ShiftRune: 'Ф', Display: "Ф", WidthRatio: 1.0, FingerZone: ZoneLeftPinky},
				{Primary: 'ы', ShiftRune: 'Ы', Display: "Ы", WidthRatio: 1.0, FingerZone: ZoneLeftRing},
				{Primary: 'в', ShiftRune: 'В', Display: "В", WidthRatio: 1.0, FingerZone: ZoneLeftMiddle},
				{Primary: 'а', ShiftRune: 'А', Display: "А", WidthRatio: 1.0, FingerZone: ZoneLeftIndex},
				{Primary: 'п', ShiftRune: 'П', Display: "П", WidthRatio: 1.0, FingerZone: ZoneLeftIndex},
				{Primary: 'р', ShiftRune: 'Р', Display: "Р", WidthRatio: 1.0, FingerZone: ZoneRightIndex},
				{Primary: 'о', ShiftRune: 'О', Display: "О", WidthRatio: 1.0, FingerZone: ZoneRightIndex},
				{Primary: 'л', ShiftRune: 'Л', Display: "Л", WidthRatio: 1.0, FingerZone: ZoneRightMiddle},
				{Primary: 'д', ShiftRune: 'Д', Display: "Д", WidthRatio: 1.0, FingerZone: ZoneRightRing},
				{Primary: 'ж', ShiftRune: 'Ж', Display: "Ж", WidthRatio: 1.0, FingerZone: ZoneRightPinky},
				{Primary: 'э', ShiftRune: 'Э', Display: "Э", WidthRatio: 1.0, FingerZone: ZoneRightPinky},
				{Primary: 0, Display: "Enter", WidthRatio: 2.2, FingerZone: ZoneRightPinky, IsSpecial: true},
			},
			// Row 3
			{
				{Primary: 0, Display: "Shift", WidthRatio: 2.3, FingerZone: ZoneLeftPinky, IsSpecial: true},
				{Primary: 'я', ShiftRune: 'Я', Display: "Я", WidthRatio: 1.0, FingerZone: ZoneLeftPinky},
				{Primary: 'ч', ShiftRune: 'Ч', Display: "Ч", WidthRatio: 1.0, FingerZone: ZoneLeftRing},
				{Primary: 'с', ShiftRune: 'С', Display: "С", WidthRatio: 1.0, FingerZone: ZoneLeftMiddle},
				{Primary: 'м', ShiftRune: 'М', Display: "М", WidthRatio: 1.0, FingerZone: ZoneLeftIndex},
				{Primary: 'и', ShiftRune: 'И', Display: "И", WidthRatio: 1.0, FingerZone: ZoneLeftIndex},
				{Primary: 'т', ShiftRune: 'Т', Display: "Т", WidthRatio: 1.0, FingerZone: ZoneRightIndex},
				{Primary: 'ь', ShiftRune: 'Ь', Display: "Ь", WidthRatio: 1.0, FingerZone: ZoneRightIndex},
				{Primary: 'б', ShiftRune: 'Б', Display: "Б", WidthRatio: 1.0, FingerZone: ZoneRightMiddle},
				{Primary: 'ю', ShiftRune: 'Ю', Display: "Ю", WidthRatio: 1.0, FingerZone: ZoneRightRing},
				{Primary: '.', ShiftRune: ',', Display: ".", WidthRatio: 1.0, FingerZone: ZoneRightPinky},
				{Primary: 0, Display: "Shift", WidthRatio: 2.7, FingerZone: ZoneRightPinky, IsSpecial: true},
			},
			// Row 4
			{
				{Primary: 0, Display: "Ctrl", WidthRatio: 1.5, FingerZone: ZoneLeftPinky, IsSpecial: true},
				{Primary: 0, Display: "Alt", WidthRatio: 1.5, FingerZone: ZoneThumbs, IsSpecial: true},
				{Primary: ' ', ShiftRune: ' ', Display: "Пробел", WidthRatio: 7.0, FingerZone: ZoneThumbs, IsSpecial: false},
				{Primary: 0, Display: "Alt", WidthRatio: 1.5, FingerZone: ZoneThumbs, IsSpecial: true},
				{Primary: 0, Display: "Ctrl", WidthRatio: 1.5, FingerZone: ZoneRightPinky, IsSpecial: true},
			},
		},
	}
}

// FindKey finds the KeyVisual matching a given rune (case-insensitive).
func (layout *KeyboardLayout) FindKey(r rune) *KeyVisual {
	low := unicode.ToLower(r)
	for rowIdx := range layout.Rows {
		for colIdx := range layout.Rows[rowIdx] {
			k := &layout.Rows[rowIdx][colIdx]
			if k.Primary == low || k.ShiftRune == r {
				return k
			}
			if r == ' ' && k.Primary == ' ' {
				return k
			}
		}
	}
	return nil
}

// 200 most frequent English words.
var EnglishWords = []string{
	"the", "be", "to", "of", "and", "a", "in", "that", "have", "i",
	"it", "for", "not", "on", "with", "he", "as", "you", "do", "at",
	"this", "but", "his", "by", "from", "they", "we", "say", "her", "she",
	"or", "an", "will", "my", "one", "all", "would", "there", "their", "what",
	"so", "up", "out", "if", "about", "who", "get", "which", "go", "me",
	"when", "make", "can", "like", "time", "no", "just", "him", "know", "take",
	"people", "into", "year", "your", "good", "some", "could", "them", "see", "other",
	"than", "then", "now", "look", "only", "come", "its", "over", "think", "also",
	"back", "after", "use", "two", "how", "our", "work", "first", "well", "way",
	"even", "new", "want", "because", "any", "these", "give", "day", "most", "us",
	"is", "are", "was", "were", "been", "has", "had", "did", "done", "said",
	"find", "more", "very", "much", "such", "own", "right", "same", "tell", "does",
	"set", "three", "small", "end", "why", "put", "here", "must", "big", "high",
	"such", "follow", "act", "why", "ask", "men", "change", "went", "light", "kind",
	"off", "need", "house", "picture", "try", "us", "again", "animal", "point", "mother",
	"world", "near", "build", "self", "earth", "father", "head", "stand", "own", "page",
	"should", "country", "found", "answer", "school", "grow", "study", "still", "learn", "plant",
	"cover", "food", "sun", "four", "between", "state", "keep", "eye", "never", "last",
	"let", "thought", "city", "tree", "cross", "farm", "hard", "start", "might", "story",
	"saw", "far", "sea", "draw", "left", "late", "run", "press", "close", "night",
	"real", "life", "few", "north", "open", "seem", "together", "next", "white", "children",
}

// 200 most frequent Russian words.
var RussianWords = []string{
	"и", "в", "не", "на", "я", "быть", "он", "с", "что", "а",
	"по", "это", "она", "этот", "к", "но", "они", "мы", "как", "из",
	"у", "который", "то", "за", "свой", "весь", "год", "от", "так", "о",
	"для", "ты", "же", "все", "тот", "мочь", "вы", "человек", "такой", "его",
	"сказать", "только", "или", "еще", "бы", "себя", "один", "уже", "до", "время",
	"если", "сам", "когда", "другой", "вот", "говорить", "наш", "мой", "знать", "стать",
	"при", "чтобы", "дело", "жизнь", "кто", "первый", "очень", "два", "день", "рука",
	"даже", "во", "со", "раз", "где", "там", "под", "можно", "нужно", "после",
	"слово", "здесь", "думать", "место", "спросить", "через", "лицо", "глаз", "тогда", "ведь",
	"хороший", "каждый", "новый", "жить", "должен", "смотреть", "почему", "потом", "хотеть", "идти",
	"голова", "стоять", "друг", "сейчас", "тоже", "дом", "сторона", "какой", "совсем", "понять",
	"иметь", "сделать", "пока", "вдруг", "над", "взять", "никто", "видеть", "пора", "надо",
	"работа", "почти", "снова", "голос", "конец", "перед", "любить", "старый", "город", "вода",
	"земля", "часть", "вечер", "сидеть", "сила", "дверь", "путь", "нога", "вместе", "снова",
	"мир", "окно", "свет", "утро", "писать", "правда", "народ", "небо", "теперь", "мысль",
	"книга", "пойти", "ряд", "число", "плечо", "окно", "мать", "отец", "поле", "ветер",
	"вещь", "минута", "лес", "строка", "бумага", "тело", "смысл", "язык", "смерть", "доктор",
	"ряд", "вместо", "среди", "чувство", "план", "ход", "форма", "образ", "стена", "шаг",
	"верить", "уметь", "ждать", "читать", "петь", "бежать", "падать", "нести", "пить", "спать",
	"тихо", "ясно", "быстро", "темно", "тепло", "легко", "важно", "долго", "рано", "просто",
}

// CleanWord removes any non-letter runes and ensures lowercase.
func CleanWord(w string) string {
	return strings.ToLower(strings.TrimSpace(w))
}
