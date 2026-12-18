package pomodoro

import "strings"

// glyphs são os algarismos do relógio grande, em pontos de 3x5.
var glyphs = map[rune][glyphRows]string{
	'0': {"███", "█ █", "█ █", "█ █", "███"},
	'1': {" █ ", "██ ", " █ ", " █ ", "███"},
	'2': {"███", "  █", "███", "█  ", "███"},
	'3': {"███", "  █", "███", "  █", "███"},
	'4': {"█ █", "█ █", "███", "  █", "  █"},
	'5': {"███", "█  ", "███", "  █", "███"},
	'6': {"███", "█  ", "███", "█ █", "███"},
	'7': {"███", "  █", "  █", "  █", "  █"},
	'8': {"███", "█ █", "███", "█ █", "███"},
	'9': {"███", "█ █", "███", "  █", "███"},
	':': {" ", "█", " ", "█", " "},
}

const glyphRows = 5

// bigText são as linhas de text em algarismos grandes. Cada ponto ocupa duas
// colunas, porque a célula do terminal é mais alta que larga.
func bigText(text string) []string {
	lines := make([]string, glyphRows)
	for row := range lines {
		parts := make([]string, 0, len(text))
		for _, char := range text {
			var part strings.Builder
			for _, dot := range glyphs[char][row] {
				part.WriteString(strings.Repeat(string(dot), 2))
			}
			parts = append(parts, part.String())
		}
		lines[row] = strings.Join(parts, "  ")
	}
	return lines
}
