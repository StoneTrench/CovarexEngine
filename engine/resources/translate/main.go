// Package translate has methods for a global translation map, to support multiple localizations in a project.
package translate

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/StoneTrench/CovarexEngine/engine/core/warning"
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
		return fmt.Sprintf(format, args...), warning.Wrap(fmt.Errorf("%w: key %s", ErrFallbackTranslation, key))
	}
	return key, warning.Wrap(fmt.Errorf("%w: key %s", ErrMissingTranslation, key))
}

// TranslateLog translates the key, and instead of returning any issues, just directly emits them using slog.
func TranslateLog(log *slog.Logger, key string, args ...any) string {
	value, err := Translate(key, args...)

	if err != nil {
		if warning.Is(err) {
			log.Warn("translation failed", "error", err)
		} else {
			log.Error("translation failed", "error", err)
		}
	}

	return value
}

func appendLang(src map[string]string, dst map[string]string) error {
	err_list := []error{}
	for k, new_value := range src {
		if original, exists := dst[k]; exists {
			err_list = append(err_list, fmt.Errorf("%w: %q was replaced by %q", ErrConflictingId, original, new_value))
		}
		dst[k] = new_value
	}

	return warning.Wrap(errors.Join(err_list...))
}

// Append appends the map (id -> translation) to the main localization map.
//
// If mapping contains a new translation for an id, the old one is overwritten.
func Append(mapping map[string]string) error {
	return appendLang(mapping, language_map)
}

// AppendFallback appends the map (id -> translation) to the fallback localization map.
// Useful for when a main localization is incomplete.
//
// If mapping contains a new translation for an id, the old one is overwritten.
func AppendFallback(mapping map[string]string) error {
	return appendLang(mapping, language_fallback_map)
}

// ClearAll clears the fallback map and the main map, after which everything has to be re-appended.
func ClearAll() {
	language_map = make(map[string]string)
	language_fallback_map = make(map[string]string)
}
