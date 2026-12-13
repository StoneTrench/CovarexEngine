package interm_repr

import (
	"fmt"

	"github.com/StoneTrench/CovarexEngine/cli/gen/types"
)

type bufferMode uint8

const (
	// BufferModeWrite means that we have to encode and write to the wire buffer.
	BufferModeWrite bufferMode = iota

	// BufferModeRead means that we have to read from the wire buffer and decode.
	BufferModeRead
)

var FnBufferWrite = map[types.TypeKind]string{
	types.TypeKindU8:  "BufferWriteU8",
	types.TypeKindU16: "BufferWriteU16",
	types.TypeKindU32: "BufferWriteU32",
	types.TypeKindU64: "BufferWriteU64",

	types.TypeKindI8:  "BufferWriteI8",
	types.TypeKindI16: "BufferWriteI16",
	types.TypeKindI32: "BufferWriteI32",
	types.TypeKindI64: "BufferWriteI64",

	types.TypeKindF32: "BufferWriteF32",
	types.TypeKindF64: "BufferWriteF64",

	types.TypeKindBool:   "BufferWriteBool",
	types.TypeKindString: "BufferWriteString",
	types.TypeKindUsize:  "BufferWriteUsize",
}
var FnBufferRead = map[types.TypeKind]string{
	types.TypeKindU8:  "BufferReadU8",
	types.TypeKindU16: "BufferReadU16",
	types.TypeKindU32: "BufferReadU32",
	types.TypeKindU64: "BufferReadU64",

	types.TypeKindI8:  "BufferReadI8",
	types.TypeKindI16: "BufferReadI16",
	types.TypeKindI32: "BufferReadI32",
	types.TypeKindI64: "BufferReadI64",

	types.TypeKindF32: "BufferReadF32",
	types.TypeKindF64: "BufferReadF64",

	types.TypeKindBool:   "BufferReadBool",
	types.TypeKindString: "BufferReadString",
	types.TypeKindUsize:  "BufferReadUsize",
}

type fnBuilder struct {
	Func   *FuncDecl
	NameC  NameCount
	Buffer Name
	Mode   bufferMode
}

func (b *fnBuilder) Next(t *types.Type) Name {
	return b.NameC.Next(t)
}

func ValidateInstr(instr *Instr) error {
	signature, ok := InstrSignatures[instr.Kind]
	if !ok {
		return fmt.Errorf("unknown instruction %q", instr.Kind)
	}

	if len(instr.Args) != len(signature) {
		return fmt.Errorf(
			"instruction %q: expected %d arguments, got %d",
			instr.Kind, len(signature), len(instr.Args),
		)
	}

	for i, expected := range signature {
		if expected == ArgKindAny {
			continue
		}
		if instr.Args[i].Kind != expected {
			return fmt.Errorf(
				"instruction %q argument %d: expected %v, got %v",
				instr.Kind, i, expected, instr.Args[i].Kind,
			)
		}
	}

	return nil
}

func (b *fnBuilder) Emit(kind InstrKind, args ...Argument) error {
	i := Instr{
		Func:  b.Func,
		Kind:  kind,
		Index: len(b.Func.Block),
		Args:  args,
	}
	if err := ValidateInstr(&i); err != nil {
		return err
	}
	b.Func.Block = append(b.Func.Block, i)
	return nil
}
func (b *fnBuilder) WirePrimitive(name Name) error {
	var m map[types.TypeKind]string
	switch b.Mode {
	case BufferModeWrite:
		m = FnBufferWrite
	case BufferModeRead:
		m = FnBufferRead
	}
	var fn string
	if m != nil {
		var ok bool
		fn, ok = m[name.Type.Kind]
		if !ok {
			return fmt.Errorf("cannot write non primitive %s directly to buffer", name.Type.Kind)
		}
	}
	switch b.Mode {
	case BufferModeWrite:
		return b.Emit(InstrCall,
			NewArgString(fn),
			NewArgVargs(NewArgName(b.Buffer), NewArgName(name)),
			NewArgArgs(nil),
		)
	case BufferModeRead:
		return b.Emit(InstrCall,
			NewArgString(fn),
			NewArgVargs(NewArgName(b.Buffer)),
			NewArgVargs(NewArgName(name)),
		)
	}

	return nil
}

func (b *fnBuilder) SwapBlock(newBlock []Instr) (old []Instr) {
	old = b.Func.Block
	b.Func.Block = newBlock
	return old
}
