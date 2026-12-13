package interm_repr

import "github.com/StoneTrench/CovarexEngine/cli/gen/types"

type ArgKind string

const (
	ArgKindArgs    ArgKind = "args"
	ArgKindBlock   ArgKind = "block"
	ArgKindName    ArgKind = "name"
	ArgKindString  ArgKind = "string"
	ArgKindInteger ArgKind = "integer"
	ArgKindType    ArgKind = "type"
	ArgKindNil     ArgKind = "nil"
	ArgKindAny     ArgKind = "any"
)

type Argument struct {
	Kind ArgKind

	Args    []Argument
	Block   []Instr
	Name    string
	Integer int
	Type    *types.Type
}

func NewArgArgs(args []Argument) Argument {
	return Argument{
		Kind: ArgKindArgs,
		Args: args,
	}
}
func NewArgVargs(args ...Argument) Argument {
	return NewArgArgs(args)
}
func NewArgBlock(block []Instr) Argument {
	return Argument{
		Kind:  ArgKindBlock,
		Block: block,
	}
}
func NewArgName(name Name) Argument {
	return Argument{
		Kind: ArgKindName,
		Name: name.Name,
		Type: name.Type,
	}
}
func NewArgString(s string) Argument {
	return Argument{
		Kind: ArgKindString,
		Name: s,
	}
}
func NewArgInteger(i int) Argument {
	return Argument{
		Kind:    ArgKindInteger,
		Integer: i,
	}
}
func NewArgType(t *types.Type) Argument {
	return Argument{
		Kind: ArgKindType,
		Type: t,
	}
}
func NewArgNil() Argument {
	return Argument{
		Kind: ArgKindNil,
	}
}
