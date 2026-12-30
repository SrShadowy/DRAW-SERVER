package wire

import (
	"strings"
	"unicode"
)

// CleanName tira o que faria um nome enganar quem lê a lista: quebras de linha, caracteres
// invisíveis e os que invertem a direção do texto. Falso se não sobrar nada ou passar do tamanho.
func CleanName(name string, maxBytes int) (string, bool) {
	visible := strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsControl(r), unicode.Is(unicode.Bidi_Control, r), isInvisible(r):
			return -1
		}
		return r
	}, name)

	clean := strings.Join(strings.Fields(visible), " ")
	return clean, clean != "" && len(clean) <= maxBytes
}

// O U+200D também é invisível, mas fica: é ele que une os emojis compostos.
func isInvisible(r rune) bool {
	switch r {
	case '\u200B', '\u2060', '\uFEFF':
		return true
	}
	return false
}
