package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

var morseCode = map[string]string{
	"А":  ".-",
	"Б":  "-...",
	"В":  ".--",
	"Г":  "--.",
	"Д":  "-..",
	"Е":  ".",
	"Ж":  "...-",
	"З":  "--..",
	"И":  "..",
	"Й":  ".---",
	"К":  "-.-",
	"Л":  ".-..",
	"М":  "--",
	"Н":  "-.",
	"О":  "---",
	"П":  ".--.",
	"Р":  ".-.",
	"С":  "...",
	"Т":  "-",
	"У":  "..-",
	"Ф":  "..-.",
	"Х":  "....",
	"Ц":  "-.-.",
	"Ч":  "---.",
	"Ш":  "----",
	"Щ":  "--.-",
	"ЪЬ": "-..-",
	"Ы":  "-.--",
	"Э":  "..-..",
	"Ю":  "..--",
	"Я":  ".-.-",

	"1": ".----",
	"2": "..---",
	"3": "...--",
	"4": "....-",
	"5": ".....",
	"6": "-....",
	"7": "--...",
	"8": "---..",
	"9": "----.",
	"0": "-----",

	".": "......",
	",": ".-.-.-",
	":": "---...",
	"?": "..--..",
	"'": ".----.",
	"-": "-....-",
	"/": "-..-.",
	"(": "-.--.",
	")": "-.--.-",
	"\"": ".-..-.",
	"=": "-...-",
	"+": ".-.-.",
	"@": ".--.-.",
	" ": " ",
}

func MorseConvert (text string) string {
	var textConvert string
	if len(text) == 0 {
		return ""
	}
	textSort := strings.Fields(text)
	FirstWord := textSort[0]
	runes := []rune(FirstWord)
	if runes[0] == '.' || runes[0] == '-'  {
		textConvert = morse.ToText(text)
	} else {
		textConvert = morse.ToMorse(text)
	}
	return textConvert
}