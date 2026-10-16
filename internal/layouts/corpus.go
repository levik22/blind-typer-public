package layouts

import (
	"strings"
	"unicode"
)

// EnglishSentences contains realistic, coherent sentences for typing practice.
var EnglishSentences = []string{
	"The quick brown fox jumps over the lazy dog.",
	"Success is not final, failure is not fatal: it is the courage to continue that counts.",
	"In the middle of every difficulty lies an opportunity.",
	"Simplicity is the soul of efficiency and the foundation of clean design.",
	"Do not dwell in the past, do not dream of the future, concentrate the mind on the present moment.",
	"Life is what happens when you are busy making other plans.",
	"The only way to do great work is to love what you do.",
	"It does not matter how slowly you go as long as you do not stop.",
	"Everything you have ever wanted is on the other side of fear.",
	"Knowledge speaks, but wisdom listens attentively.",
	"To be yourself in a world that is constantly trying to make you something else is the greatest accomplishment.",
	"Curiosity is the engine of achievement and the spark of creativity.",
	"Small daily improvements over time lead to stunning results.",
	"The secret of getting ahead is getting started.",
	"Good software, like wine, takes time and careful attention to craft.",
	"Focus on being productive instead of being busy.",
	"Clear thinking requires courage rather than intelligence.",
	"Reading is to the mind what exercise is to the body.",
	"A journey of a thousand miles begins with a single step.",
	"Patience is bitter, but its fruit is sweet.",
	"Code is like humor. When you have to explain it, it is bad.",
	"Technology is best when it brings people together.",
	"An investment in knowledge always pays the best interest.",
	"Creativity is intelligence having fun in a quiet room.",
	"The best time to plant a tree was twenty years ago. The second best time is now.",
	"Stay hungry, stay foolish, and never stop learning.",
	"Perfection is achieved not when there is nothing more to add, but when there is nothing left to take away.",
	"Do what you can, with what you have, where you are.",
	"Action is the foundational key to all success.",
	"Happiness is not something ready-made; it comes from your own actions.",
}

// RussianSentences contains realistic, coherent Russian sentences for typing practice.
var RussianSentences = []string{
	"Быстро пролетает время, когда человек занят любимым делом и видит результат.",
	"Всякая перемена прокладывает путь другим переменам.",
	"Мудрость приходит вместе со способностью спокойно слушать и наблюдать.",
	"Успех — это способность двигаться от неудачи к неудаче, не теряя энтузиазма.",
	"Красота кроется в простоте и продуманности каждой детали.",
	"Чтение хороших книг — это разговор с самыми интересными людьми прошлых веков.",
	"Счастье не зависит от внешних обстоятельств, оно рождается внутри нас.",
	"Трудности существуют для того, чтобы закалять характер и учить новому.",
	"Ясность мысли всегда рождает ясность и лаконичность слова.",
	"Лучший способ предсказать будущее — это создать его своими руками.",
	"Терпение и постоянство в работе творят настоящие чудеса.",
	"Каждый новый день дарит нам шанс начать все заново.",
	"Настоящее мастерство требует времени, внимания и непрерывной практики.",
	"Тишина и сосредоточенность помогают находить самые верные решения.",
	"Умение признавать свои ошибки — признак силы, а не слабости.",
	"Сложные системы вырастают из простых, хорошо работающих компонентов.",
	"Знание — это сокровище, но практика — ключ к его открытию.",
	"Маленькие шаги, совершаемые каждый день, приводят к великим целям.",
	"Чистый код читается так же легко, как хорошо написанная проза.",
	"Вдохновение чаще всего приходит во время самого процесса работы.",
	"Никогда не бойся учиться новому и пробовать неизведанные пути.",
	"Доброе слово и теплое отношение способны растопить любой лед.",
	"Жизнь измеряется не количеством вдохов, а моментами, от которых захватывает дух.",
	"Правильные привычки формируют уверенное и спокойное будущее.",
	"Внимание к деталям отличает хорошую работу от по-настоящему выдающейся.",
}

// StripPunctuation removes punctuation and converts text to clean lowercase words.
func StripPunctuation(text string) string {
	var sb strings.Builder
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) {
			sb.WriteRune(unicode.ToLower(r))
		} else if r == '-' || r == '—' {
			sb.WriteRune(' ')
		}
	}
	words := strings.Fields(sb.String())
	return strings.Join(words, " ")
}
