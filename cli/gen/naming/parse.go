package naming

import (
	"strings"
	"unicode"
)

// Parse splits a string along non-letter/non-digit runes, along capitalization transitions (upper -> lower or lower -> upper), and along digit-letter transitions.
func Parse(s string) []string {
	runes := []rune(s)
	var words []string
	var word []rune

	flush := func() {
		if len(word) == 0 {
			return
		}
		words = append(words, strings.ToLower(string(word)))
		word = nil
	}

	for i, r := range runes {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			flush()
			continue
		}

		if len(word) > 0 {
			prev := runes[i-1]

			if unicode.IsLower(prev) && unicode.IsUpper(r) {
				flush()
			}

			if unicode.IsUpper(prev) && unicode.IsUpper(r) &&
				i+1 < len(runes) && unicode.IsLower(runes[i+1]) {
				flush()
			}

			if unicode.IsLetter(prev) && unicode.IsDigit(r) {
				flush()
			}

			if unicode.IsDigit(prev) && unicode.IsLetter(r) {
				flush()
			}
		}

		word = append(word, r)
	}

	flush()
	return words
}
