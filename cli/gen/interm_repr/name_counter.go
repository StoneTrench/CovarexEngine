package interm_repr

import (
	"fmt"

	"github.com/StoneTrench/CovarexEngine/cli/gen/types"
)

type NameCount uint
type Name struct {
	Name string
	Type *types.Type
}

func (n *NameCount) CurrString() string {
	return fmt.Sprintf("r%d", *n)
}
func (n *NameCount) NextString() string {
	(*n) = (*n) + 1
	return n.CurrString()
}
func (n *NameCount) Next(t *types.Type) Name {
	return Name{Name: n.NextString(), Type: t}
}
