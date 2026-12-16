package naming

import (
	"strings"
	"unicode"
)

func Emit(words []string, style Case) string {
	switch style {
	case CamelCase:
		return lowerFirst(strings.Join(upperParts(words), ""))
	case PascalCase:
		return strings.Join(upperParts(words), "")
	case SnakeCase:
		return strings.Join(words, "_")
	case ScreamingSnakeCase:
		return strings.ToUpper(strings.Join(words, "_"))
	case KebabCase:
		return strings.Join(words, "-")
	case ScreamingKebabCase:
		return strings.ToUpper(strings.Join(words, "-"))
	case TrainCase:
		return strings.Join(upperParts(words), "-")
	case FlatCase:
		return strings.Join(words, "")
	case ScreamingFlatCase:
		return strings.ToUpper(strings.Join(words, ""))
	default:
		return strings.Join(words, "_")
	}
}

func upperParts(words []string) []string {
	result := make([]string, len(words))
	for i, word := range words {
		result[i] = upperFirst(word)
	}
	return result
}
func upperFirst(s string) string {
	if s == "" {
		return ""
	}

	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}
func lowerFirst(s string) string {
	if s == "" {
		return ""
	}

	r := []rune(s)
	r[0] = unicode.ToLower(r[0])
	return string(r)
}
