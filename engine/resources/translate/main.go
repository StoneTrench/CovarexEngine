// Package translate has methods for a global translation map, to support multiple localizations in a project.
package translate

import (
	"errors"
	"fmt"
	"log/slog"
)

var (
	ErrFallbackTranslation = errors.New("fallback translation used")
	ErrMissingTranslation  = errors.New("missing translation")
	ErrConflictingId       = errors.New("id conflict, old id overwritten")
)

var language_fallback_map map[string]string = make(map[string]string)
var language_map map[string]string = make(map[string]string)

// Translate tries to translate using the main map, and uses the fallback if it is missing, otherwise returns an error issue.
func Translate(key string, args ...any) (text string, err error) {
	if format, exists := language_map[key]; exists {
		return fmt.Sprintf(format, args...), nil
	}
	if format, exists := language_fallback_map[key]; exists {
		return fmt.Sprintf(format, args...), fmt.Errorf("%w: key %s", ErrFallbackTranslation, key)
	}
	return key, fmt.Errorf("%w: key %s", ErrMissingTranslation, key)
}

// TranslateSlog translates the key, and instead of returning any issues, just directly emits them using slog.
func TranslateSlog(key string, args ...any) string {
	value, err := Translate(key, args...)

	if err != nil {
		if errors.Is(err, ErrConflictingId) {
			slog.Warn(err.Error())
		} else if errors.Is(err, ErrFallbackTranslation) {
			slog.Warn(err.Error())
		} else if errors.Is(err, ErrMissingTranslation) {
			slog.Error(err.Error())
		}
	}

	return value
}

func append_lang(src map[string]string, dst map[string]string) error {
	err_list := []error{}
	for k, new_value := range src {
		if original, exists := dst[k]; exists {
			err_list = append(err_list, fmt.Errorf("%w: %q was replaced by %q", ErrConflictingId, original, new_value))
		}
		dst[k] = new_value
	}

	return errors.Join(err_list...)
}

// Append adds the map (id -> translation) to the language_map.
// If mapping contains a new translation for an id, the old one is overwritten.
func Append(mapping map[string]string) error {
	return append_lang(mapping, language_map)
}
func AppendFallback(mapping map[string]string) error {
	return append_lang(mapping, language_fallback_map)
}

// ClearAll clears the fallback map and the main map, after which everything has to be re-appended.
func ClearAll() {
	language_map = make(map[string]string)
	language_fallback_map = make(map[string]string)
}
