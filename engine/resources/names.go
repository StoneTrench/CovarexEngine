package resources

import (
	"errors"
	"fmt"
	"regexp"
)

var (
	ErrNameTooShort    = errors.New("name has a length of zero")
	ErrNameInvalidChar = errors.New("name contains invalid characters")
)

var regexInvalid = regexp.MustCompile("[^a-zA-Z0-9._]")

// IsNameInvalid checks the name for invalidity.
//
// A name can only contain [a-zA-Z0-9._] and cant have a length of 0.
func IsNameInvalid(name string) bool {
	return regexInvalid.MatchString(name) || len(name) == 0
}

// CheckName checks the name for validity.
//
// A name can only contain [a-zA-Z0-9._] and cant have a length of 0.
func CheckName(name string) error {
	if len(name) == 0 {
		return fmt.Errorf("%w: %q", ErrNameTooShort, name)
	}
	if regexInvalid.MatchString(name) {
		return fmt.Errorf("%w: %q", ErrNameInvalidChar, name)
	}
	return nil
}
