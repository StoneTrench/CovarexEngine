// Package emit declares the Emitter interface for language implementations.
package emit

import (
	"github.com/StoneTrench/CovarexEngine/cli/gen/parser"
)

type Emitter interface {
	Emit(folder string, m []parser.Module) error
}
