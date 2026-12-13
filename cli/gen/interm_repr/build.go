// Package interm_repr contains the instruction definitions for the Intermediate Representation consumed by the templates.
// It also declares the way these instructions are arranged based on the abi declarations.
package interm_repr

import (
	"errors"
	"fmt"

	"github.com/StoneTrench/CovarexEngine/cli/gen/parser"
	"github.com/StoneTrench/CovarexEngine/cli/gen/types"
)

type ModuleBuildError struct {
	Err       error
	Operation string
	Func      string
}

func (e *ModuleBuildError) Error() string {
	return fmt.Sprintf("binding %s %s error: %v", e.Func, e.Operation, e.Err)
}

func (b *fnBuilder) WireName(name Name) error {
	if name.Type == nil {
		return fmt.Errorf("wire name failed: type was nil")
	}

	switch name.Type.Kind {
	case types.TypeKindIdent:
		return b.WireName(Name{
			Name: name.Name,
			Type: name.Type.Type0,
		})
	case types.TypeKindAnonymous:
		return fmt.Errorf("cannot wire anonymous identifier")
	case types.TypeKindResult:
		err := b.WireTypeResult(name)
		if err != nil {
			return fmt.Errorf("failed to wire %q: %w", name.Type.Kind, err)
		}
	case types.TypeKindOption:
		err := b.WireTypeOption(name)
		if err != nil {
			return fmt.Errorf("failed to wire %q: %w", name.Type.Kind, err)
		}
	case types.TypeKindStruct:
		err := b.WireTypeStruct(name)
		if err != nil {
			return fmt.Errorf("failed to wire %q: %w", name.Type.Kind, err)
		}
	case types.TypeKindEnum:
		err := b.WireTypeEnum(name)
		if err != nil {
			return fmt.Errorf("failed to wire %q: %w", name.Type.Kind, err)
		}
	case types.TypeKindArray:
		err := b.WireTypeArray(name)
		if err != nil {
			return fmt.Errorf("failed to wire %q: %w", name.Type.Kind, err)
		}
	case types.TypeKindSlice:
		err := b.WireTypeSlice(name)
		if err != nil {
			return fmt.Errorf("failed to wire %q: %w", name.Type.Kind, err)
		}
	case types.TypeKindFunc:
		return fmt.Errorf("cannot wire function")
	default:
		return b.WirePrimitive(name)
	}

	return nil
}
func (b *fnBuilder) WireNames(names []Name) error {
	err_list := []error{}

	for i := range names {
		err := b.WireName(names[i])
		err_list = append(err_list, err)
	}

	return errors.Join(err_list...)
}

func (b *fnBuilder) WireTypeResult(name Name) error {
	expected := types.TypeKindResult
	if name.Type.Kind != expected {
		return fmt.Errorf("expected %q, got %q", expected, name.Type.Kind)
	}

	flag := b.Next(types.Bool)
	success := b.Next(name.Type.Type0)
	failure := b.Next(name.Type.Type1)

	if b.Mode == BufferModeRead {
		if err := b.Emit(InstrStmtValueNew,
			NewArgName(name),
		); err != nil {
			return err
		}

		if err := b.WireName(flag); err != nil {
			return err
		}

		if err := b.Emit(InstrStructSet,
			NewArgName(name),
			NewArgString("Flag"),
			NewArgName(flag),
		); err != nil {
			return err
		}

		old_block := b.SwapBlock(nil)

		if err := b.WireName(success); err != nil {
			return err
		}
		if err := b.Emit(InstrStructSet,
			NewArgName(name),
			NewArgString("Value"),
			NewArgName(success),
		); err != nil {
			return err
		}

		is_ok := b.SwapBlock(nil)

		if err := b.WireName(failure); err != nil {
			return err
		}
		if err := b.Emit(InstrStructSet,
			NewArgName(name),
			NewArgString("Value"),
			NewArgName(failure),
		); err != nil {
			return err
		}

		is_err := b.SwapBlock(old_block)

		if err := b.Emit(InstrStmtIf,
			NewArgName(flag),
			NewArgBlock(is_ok),
			NewArgBlock(is_err),
		); err != nil {
			return err
		}
	}

	if b.Mode == BufferModeWrite {
		if err := b.Emit(InstrStructGet,
			NewArgName(name),
			NewArgString("Flag"),
			NewArgName(flag),
		); err != nil {
			return err
		}

		if err := b.WireName(flag); err != nil {
			return err
		}

		old_block := b.SwapBlock(nil)

		if err := b.Emit(InstrStructGet,
			NewArgName(name),
			NewArgString("Value"),
			NewArgName(success),
		); err != nil {
			return err
		}
		if err := b.WireName(success); err != nil {
			return err
		}

		is_ok := b.SwapBlock(nil)

		if err := b.Emit(InstrStructGet,
			NewArgName(name),
			NewArgString("Value"),
			NewArgName(failure),
		); err != nil {
			return err
		}
		if err := b.WireName(failure); err != nil {
			return err
		}

		is_err := b.SwapBlock(old_block)

		if err := b.Emit(InstrStmtIf,
			NewArgName(flag),
			NewArgBlock(is_ok),
			NewArgBlock(is_err),
		); err != nil {
			return err
		}
	}

	return nil
}
func (b *fnBuilder) WireTypeOption(name Name) error {
	expected := types.TypeKindOption
	if name.Type.Kind != expected {
		return fmt.Errorf("expected %q, got %q", expected, name.Type.Kind)
	}

	flag := b.Next(types.Bool)
	value := b.Next(name.Type.Type0)

	instrKind := InstrStructGet
	if b.Mode == BufferModeRead {
		instrKind = InstrStructSet

		if err := b.Emit(InstrStmtValueNew,
			NewArgName(name),
		); err != nil {
			return err
		}

		if err := b.WireName(flag); err != nil {
			return err
		}
		if err := b.WireName(value); err != nil {
			return err
		}
	}

	if err := b.Emit(instrKind,
		NewArgName(name),
		NewArgString("Flag"),
		NewArgName(flag),
	); err != nil {
		return err
	}
	if err := b.Emit(instrKind,
		NewArgName(name),
		NewArgString("Value"),
		NewArgName(value),
	); err != nil {
		return err
	}

	if b.Mode == BufferModeWrite {
		if err := b.WireName(flag); err != nil {
			return err
		}
		if err := b.WireName(value); err != nil {
			return err
		}
	}

	return nil
}
func (b *fnBuilder) WireTypeStruct(name Name) error {
	expected := types.TypeKindStruct
	if name.Type.Kind != expected {
		return fmt.Errorf("expected %q, got %q", expected, name.Type.Kind)
	}

	instrKind := InstrStructGet
	if b.Mode == BufferModeRead {
		instrKind = InstrStructSet

		if err := b.Emit(InstrStmtValueNew,
			NewArgName(name),
		); err != nil {
			return err
		}
	}
	for i := range name.Type.Fields {
		f := &name.Type.Fields[i]

		field := b.Next(f.Type)

		if b.Mode == BufferModeRead {
			if err := b.WireName(field); err != nil {
				return err
			}
		}
		if err := b.Emit(instrKind,
			NewArgName(name),
			NewArgString(f.Name),
			NewArgName(field),
		); err != nil {
			return err
		}
		if b.Mode == BufferModeWrite {
			if err := b.WireName(field); err != nil {
				return err
			}
		}
	}

	return nil
}
func (b *fnBuilder) WireTypeEnum(name Name) error {
	expected := types.TypeKindEnum
	if name.Type.Kind != expected {
		return fmt.Errorf("expected %q, got %q", expected, name.Type.Kind)
	}

	instrKind := InstrEnumTagGet
	if b.Mode == BufferModeRead {
		instrKind = InstrEnumTagSet

		if err := b.Emit(InstrStmtValueNew,
			NewArgName(name),
		); err != nil {
			return err
		}
	}

	tag := b.Next(name.Type.Type0)

	if b.Mode == BufferModeRead {
		if err := b.WireName(tag); err != nil {
			return err
		}
	}
	if err := b.Emit(instrKind,
		NewArgName(name),
		NewArgName(tag),
	); err != nil {
		return err
	}
	if b.Mode == BufferModeWrite {
		if err := b.WireName(tag); err != nil {
			return err
		}
	}

	return nil
}
func (b *fnBuilder) WireTypeArray(name Name) error {
	expected := types.TypeKindArray
	if name.Type.Kind != expected {
		return fmt.Errorf("expected %q, got %q", expected, name.Type.Kind)
	}

	index := b.Next(types.Usize)
	element := b.Next(name.Type.Type0)

	if b.Mode == BufferModeRead {
		if err := b.Emit(InstrStmtValueNew,
			NewArgName(name),
		); err != nil {
			return err
		}
	}

	blockParent := b.SwapBlock(nil)

	if b.Mode == BufferModeWrite {
		if err := b.Emit(InstrArrayGet,
			NewArgName(name),
			NewArgName(index),
			NewArgName(element),
		); err != nil {
			return err
		}
		if err := b.WireName(element); err != nil {
			return err
		}
	}

	if b.Mode == BufferModeRead {
		if err := b.WireName(element); err != nil {
			return err
		}
		if err := b.Emit(InstrArraySet,
			NewArgName(name),
			NewArgName(index),
			NewArgName(element),
		); err != nil {
			return err
		}
	}

	blockLoop := b.SwapBlock(blockParent)

	if err := b.Emit(InstrStmtFor,
		NewArgName(index),
		NewArgInteger(name.Type.Count),
		NewArgBlock(blockLoop),
	); err != nil {
		return err
	}

	return nil
}
func (b *fnBuilder) WireTypeSlice(name Name) error {
	expected := types.TypeKindSlice
	if name.Type.Kind != expected {
		return fmt.Errorf("expected %q, got %q", expected, name.Type.Kind)
	}

	index := b.Next(types.Usize)
	element := b.Next(name.Type.Type0)
	length := b.Next(types.Usize)

	if b.Mode == BufferModeWrite {
		if err := b.Emit(InstrSliceLength,
			NewArgName(name),
			NewArgName(length),
		); err != nil {
			return err
		}
	}
	if err := b.WireName(length); err != nil {
		return err
	}

	if b.Mode == BufferModeRead {
		if err := b.Emit(InstrStmtValueNewSize,
			NewArgName(name),
			NewArgName(length),
		); err != nil {
			return err
		}
	}

	blockParent := b.SwapBlock(nil)

	if b.Mode == BufferModeWrite {
		if err := b.Emit(InstrArrayGet,
			NewArgName(name),
			NewArgName(index),
			NewArgName(element),
		); err != nil {
			return err
		}
		if err := b.WireName(element); err != nil {
			return err
		}
	}

	if b.Mode == BufferModeRead {
		if err := b.WireName(element); err != nil {
			return err
		}
		if err := b.Emit(InstrArraySet,
			NewArgName(name),
			NewArgName(index),
			NewArgName(element),
		); err != nil {
			return err
		}
	}

	blockLoop := b.SwapBlock(blockParent)

	if err := b.Emit(InstrStmtFor,
		NewArgName(index),
		NewArgName(length),
		NewArgBlock(blockLoop),
	); err != nil {
		return err
	}

	return nil
}

func decide_abi_mode(f *types.Type) AbiMode {
	if f.Kind != types.TypeKindFunc {
		panic(fmt.Sprintf("expected %s, got: %s", types.TypeKindFunc, f.Kind))
	}

	if len(f.Inputs) > 0 && len(f.Outputs) > 0 {
		return AbiMode_ReadWrite
	} else if len(f.Inputs) > 0 {
		return AbiMode_Write
	} else if len(f.Outputs) > 0 {
		return AbiMode_Read
	}
	return AbiMode_Void
}

func namesToArgs(t []Name) []Argument {
	n := make([]Argument, len(t))
	for i := range t {
		n[i] = NewArgName(t[i])
	}
	return n
}
func fieldsToNames(t []types.TypeField) []Name {
	n := make([]Name, len(t))
	for i := range t {
		n[i].Name = t[i].Name
		n[i].Type = t[i].Type
	}
	return n
}
func BuildModule(pmodule parser.Module) (*Module, error) {
	mod := new(Module)
	mod.Name = pmodule.Name
	mod.Types = fieldsToNames(pmodule.Types)
	mod.Guest = make([]FuncDecl, len(pmodule.Funcs))
	mod.Host = make([]FuncDecl, len(pmodule.Funcs))

	err_list := make([]error, len(pmodule.Funcs))

	for i := range pmodule.Funcs {
		f, err := BuildGuest(pmodule.Funcs[i])
		if err != nil {
			err_list[i] = fmt.Errorf("guest: %w", err)
		} else {
			f.Module = mod
			mod.Guest[i] = *f
		}
		f, err = BuildHost(pmodule.Funcs[i])
		if err != nil {
			err_list[i] = fmt.Errorf("host: %w", err)
		} else {
			f.Module = mod
			mod.Host[i] = *f
		}
	}

	return mod, errors.Join(err_list...)
}
func BuildGuest(pf types.TypeField) (*FuncDecl, error) {
	b := new(fnBuilder)

	wireInputs := fieldsToNames(pf.Type.Inputs)
	wireOutput := fieldsToNames(pf.Type.Outputs)

	f := &FuncDecl{
		Name:           pf.Name,
		Input:          wireInputs,
		Output:         wireOutput,
		OutputAsStruct: types.NewStruct(pf.Type.Outputs),
		AbiMode:        decide_abi_mode(pf.Type),
	}
	b.Func = f

	if len(wireInputs) > 0 {
		b.Buffer = b.Next(types.Buffer)
		b.Mode = BufferModeWrite

		if err := b.Emit(InstrStmtValueNew,
			NewArgName(b.Buffer),
		); err != nil {
			return f, &ModuleBuildError{
				Err:       err,
				Func:      f.Name,
				Operation: "write",
			}
		}

		err := b.WireNames(wireInputs)
		if err != nil {
			return f, &ModuleBuildError{
				Err:       err,
				Func:      f.Name,
				Operation: "write",
			}
		}
	}

	{ // Call wire
		write_buf := b.Buffer
		read_buf := b.Next(types.Buffer)

		f.WriteBuffer = write_buf
		f.ReadBuffer = read_buf

		if err := b.Emit(InstrCallWire,
			NewArgName(write_buf),
			NewArgName(read_buf),
		); err != nil {
			return f, &ModuleBuildError{
				Err:       err,
				Func:      f.Name,
				Operation: "wire",
			}
		}

		b.Buffer = read_buf
	} // Call wire

	if len(wireOutput) > 0 {
		b.Mode = BufferModeRead

		// The output buffer is initialized by InstrCallWireIO and InstrCallWireO you can scroll back up for that :3

		err := b.WireNames(wireOutput)
		if err != nil {
			return f, &ModuleBuildError{
				Err:       err,
				Func:      f.Name,
				Operation: "read",
			}
		}
	}

	if len(wireOutput) > 0 {
		blockParent := b.SwapBlock(nil)
		outStruct := b.Next(f.OutputAsStruct)

		if err := b.Emit(InstrStmtValueNew,
			NewArgName(outStruct),
		); err != nil {
			return f, &ModuleBuildError{
				Err:       err,
				Func:      f.Name,
				Operation: "read",
			}
		}

		for i, field := range outStruct.Type.Fields {
			if err := b.Emit(InstrStructSet,
				NewArgName(outStruct),
				NewArgString(field.Name),
				NewArgName(wireOutput[i]),
			); err != nil {
				return f, &ModuleBuildError{
					Err:       err,
					Func:      f.Name,
					Operation: "read",
				}
			}
		}
		if err := b.Emit(InstrReturn,
			NewArgArgs([]Argument{NewArgName(outStruct)}),
			NewArgBlock(nil),
		); err != nil {
			return f, &ModuleBuildError{
				Err:       err,
				Func:      f.Name,
				Operation: "read",
			}
		}

		blockRet := b.SwapBlock(blockParent)

		if err := b.Emit(InstrReturn,
			NewArgArgs(namesToArgs(wireOutput)),
			NewArgBlock(blockRet),
		); err != nil {
			return f, &ModuleBuildError{
				Err:       err,
				Func:      f.Name,
				Operation: "read",
			}
		}
	}

	return f, nil
}
func BuildHost(pf types.TypeField) (*FuncDecl, error) {
	b := new(fnBuilder)
	callback := b.Next(types.NewFunc(pf.Type.Inputs, pf.Type.Outputs))

	wireInputs := fieldsToNames(pf.Type.Inputs)
	wireOutput := fieldsToNames(pf.Type.Outputs)

	f := &FuncDecl{
		Name:           pf.Name,
		Input:          []Name{callback},
		Output:         []Name{{Name: "binding", Type: types.HostBinding}},
		OutputAsStruct: nil,
		AbiMode:        decide_abi_mode(pf.Type),
	}
	b.Func = f

	if len(wireInputs) > 0 {
		b.Buffer = b.Next(types.Buffer)
		b.Mode = BufferModeRead

		err := b.WireNames(wireInputs)
		if err != nil {
			return f, &ModuleBuildError{
				Err:       err,
				Func:      f.Name,
				Operation: "read",
			}
		}
	}

	{
		read_buf := b.Buffer
		write_buf := b.Next(types.Buffer)

		f.ReadBuffer = read_buf
		f.WriteBuffer = write_buf

		if err := b.Emit(InstrCall,
			NewArgName(callback),
			NewArgArgs(namesToArgs(wireInputs)),
			NewArgArgs(namesToArgs(wireOutput)),
		); err != nil {
			return f, &ModuleBuildError{
				Err:       err,
				Func:      f.Name,
				Operation: "wire",
			}
		}

		b.Buffer = write_buf
	}

	if len(wireOutput) > 0 {
		b.Mode = BufferModeWrite

		if err := b.Emit(InstrStmtValueNew,
			NewArgName(b.Buffer),
		); err != nil {
			return f, &ModuleBuildError{
				Err:       err,
				Func:      f.Name,
				Operation: "write",
			}
		}

		err := b.WireNames(wireOutput)
		if err != nil {
			return f, &ModuleBuildError{
				Err:       err,
				Func:      f.Name,
				Operation: "write",
			}
		}
	}

	return f, nil
}
