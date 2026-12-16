// Package golang contains the emitter for the golang host and guest bindings.
package golang

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strings"

	"github.com/StoneTrench/CovarexEngine/cli/gen/naming"
	"github.com/StoneTrench/CovarexEngine/cli/gen/parser"
	"github.com/StoneTrench/CovarexEngine/cli/gen/types"
	// "github.com/StoneTrench/CovarexEngine/engine/platform/wfs"
)

var (
	ErrInvalidWireMode     = errors.New("invalid wire mode")
	ErrCannotWireBuffer    = errors.New("cannot wire buffer")
	ErrCannotWireAnonymous = errors.New("cannot wire anonymous")
	ErrCannotWireFunc      = errors.New("cannot wire function")
	ErrInvalidPrimitive    = errors.New("invalid primitive")
)

type WireMode uint8

const WireModeWrite WireMode = 0
const WireModeRead WireMode = 1

type Name struct {
	Name string
	Type *types.Type
}

func (n Name) String() string {
	return n.Name
}

type CommonEmitter struct {
	w           io.Writer
	buffer      Name
	mode        WireMode
	namecounter int
}

func (c *CommonEmitter) Next(t *types.Type) Name {
	n := c.namecounter
	c.namecounter++
	return Name{
		Name: fmt.Sprintf("t%d", n),
		Type: t,
	}
}

func writeTypeDeclaration(w io.Writer, decl parser.TypeDecl) {
	pname := naming.ToPascalCase(decl.Name)
	fmt.Fprint(w, strings.ReplaceAll(decl.Description, decl.Name, pname))
	fmt.Fprint(w, "\n")
	fmt.Fprintf(w, "type %s %s;\n", pname, stringType(decl.Type))

	if decl.Type.Kind == types.TypeKindEnum {
		for i := range decl.Type.Variants {
			v := naming.ToPascalCase(decl.Type.Variants[i])
			fmt.Fprintf(w, "const %s%s %s = %d;\n", pname, v, pname, i)
		}
	}
}
func createPackage(folder string, m parser.Module) (io.WriteCloser, error) {
	name := naming.ToFlatCase(m.Name)
	folder = path.Join(folder, name)
	err := os.MkdirAll(folder, 0o755)
	if err != nil {
		return nil, err
	}
	file, err := os.Create(path.Join(folder, name+".go"))
	if err != nil {
		return nil, err
	}

	fmt.Fprintf(file, "// Package %s was auto generated.\n", name)
	fmt.Fprintf(file, "package %s\n", name)
	fmt.Fprint(file, `

import "unsafe"
import "math"
import . "github.com/StoneTrench/CovarexEngine/cli/gen/library"
import "context"
`)

	return file, nil
}
func writeBufferFunctions(w io.Writer) {
	fmt.Fprint(w, `

var _ unsafe.Pointer
var _ = math.Sqrt2
var _ Result[struct{}, struct{}]
var _ context.Context

func BufferWriteU8(buffer *[]byte, value uint8) {
	*buffer = append(*buffer, value)
}

func BufferWriteU16(buffer *[]byte, value uint16) {
	*buffer = append(*buffer, byte(value), byte(value>>8))
}

func BufferWriteU32(buffer *[]byte, value uint32) {
	*buffer = append(*buffer, byte(value), byte(value>>8), byte(value>>16), byte(value>>24))
}

func BufferWriteU64(buffer *[]byte, value uint64) {
	*buffer = append(*buffer, byte(value), byte(value>>8), byte(value>>16), byte(value>>24), byte(value>>32), byte(value>>40), byte(value>>48), byte(value>>56))
}

func BufferWriteI8(buffer *[]byte, value int8) { BufferWriteU8(buffer, uint8(value)) }
func BufferWriteI16(buffer *[]byte, value int16) { BufferWriteU16(buffer, uint16(value)) }
func BufferWriteI32(buffer *[]byte, value int32) { BufferWriteU32(buffer, uint32(value)) }
func BufferWriteI64(buffer *[]byte, value int64) { BufferWriteU64(buffer, uint64(value)) }
func BufferWriteF32(buffer *[]byte, value float32) { BufferWriteU32(buffer, math.Float32bits(value)) }
func BufferWriteF64(buffer *[]byte, value float64) { BufferWriteU64(buffer, math.Float64bits(value)) }

func BufferWriteBool(buffer *[]byte, value bool) {
	if value { BufferWriteU8(buffer, 1) } else { BufferWriteU8(buffer, 0) }
}

func BufferWriteString(buffer *[]byte, value string) {
	BufferWriteU32(buffer, uint32(len(value)))
	*buffer = append(*buffer, value...)
}

func BufferWriteUsize(buffer *[]byte, value uint32) { BufferWriteU32(buffer, value) }


func BufferReadU8(buffer *[]byte) uint8 {
	if len(*buffer) == 0 {
		panic("cannot read from an empty buffer, buffer was consumed incorrectly before this point, or is malformed")
	}
	value := (*buffer)[0]
	wasmBufferConsume(buffer, 1)
	return value
}

func BufferReadU16(buffer *[]byte) uint16 {
	value := uint16(BufferReadU8(buffer))
	value |= uint16(BufferReadU8(buffer)) << 8
	return value
}

func BufferReadU32(buffer *[]byte) uint32 {
	value := uint32(BufferReadU8(buffer))
	value |= uint32(BufferReadU8(buffer)) << 8
	value |= uint32(BufferReadU8(buffer)) << 16
	value |= uint32(BufferReadU8(buffer)) << 24
	return value
}

func BufferReadU64(buffer *[]byte) uint64 {
	value := uint64(BufferReadU32(buffer))
	value |= uint64(BufferReadU32(buffer)) << 32
	return value
}

func BufferReadI8(buffer *[]byte) int8 { return int8(BufferReadU8(buffer)) }
func BufferReadI16(buffer *[]byte) int16 { return int16(BufferReadU16(buffer)) }
func BufferReadI32(buffer *[]byte) int32 { return int32(BufferReadU32(buffer)) }
func BufferReadI64(buffer *[]byte) int64 { return int64(BufferReadU64(buffer)) }
func BufferReadF32(buffer *[]byte) float32 { return math.Float32frombits(BufferReadU32(buffer)) }
func BufferReadF64(buffer *[]byte) float64 { return math.Float64frombits(BufferReadU64(buffer)) }

func BufferReadBool(buffer *[]byte) bool { return BufferReadU8(buffer) != 0 }

func BufferReadString(buffer *[]byte) string {
	size := int(BufferReadU32(buffer))
	value := string((*buffer)[:size])
	wasmBufferConsume(buffer, size)
	return value
}

func BufferReadUsize(buffer *[]byte) uint32 { return BufferReadU32(buffer) }
`)
}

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

func (c *CommonEmitter) wirePrimitive(name Name) error {
	switch name.Type.Kind {

	case types.TypeKindVoid:
		return nil
	case types.TypeKindBuffer:
		return ErrCannotWireBuffer

	case types.TypeKindU8,
		types.TypeKindU16,
		types.TypeKindU32,
		types.TypeKindU64,

		types.TypeKindI8,
		types.TypeKindI16,
		types.TypeKindI32,
		types.TypeKindI64,

		types.TypeKindF32,
		types.TypeKindF64,

		types.TypeKindBool,
		types.TypeKindString,
		types.TypeKindUsize:

		switch c.mode {
		case WireModeWrite:
			fns, ok := FnBufferWrite[name.Type.Kind]
			if ok {
				fmt.Fprintf(c.w, "%s(%s, %s);\n", fns, c.buffer, name)
				return nil
			}
		case WireModeRead:
			fns, ok := FnBufferRead[name.Type.Kind]
			if ok {
				fmt.Fprintf(c.w, "%s:=%s(%s);\n", name, fns, c.buffer)
				return nil
			}
		default:
			return ErrInvalidWireMode
		}
	}

	return ErrInvalidPrimitive
}
func (c *CommonEmitter) wireName(name Name) error {
	// fmt.Fprintf(c.w, "// <wire>: %s\n", name.Type.Kind)
	// defer fmt.Fprintf(c.w, "// </wire>: %s\n", name.Type.Kind)

	switch name.Type.Kind {
	case types.TypeKindIdent:
		return c.wireName(Name{
			Name: name.Name,
			Type: name.Type.Type0,
		})
	case types.TypeKindAnonymous:
		return ErrCannotWireAnonymous

	case types.TypeKindResult:
		return c.wireResult(name)
	case types.TypeKindOption:
		return c.wireOption(name)

	case types.TypeKindStruct:
		return c.wireStruct(name)
	case types.TypeKindEnum:
		return c.wireEnum(name)

	case types.TypeKindArray:
		return c.wireArray(name)
	case types.TypeKindSlice:
		return c.wireSlice(name)

	case types.TypeKindFunc:
		return ErrCannotWireFunc
	}

	return c.wirePrimitive(name)
}

func (c *CommonEmitter) wireResult(name Name) error {
	isok := c.Next(types.Bool)

	if c.mode == WireModeWrite {
		fmt.Fprintf(c.w, "%s:=%s.Flag;\n", isok, name)
	}
	if err := c.wireName(isok); err != nil {
		return err
	}
	if c.mode == WireModeRead {
		fmt.Fprintf(c.w, "var %s %s;\n", name, stringType(name.Type))
		fmt.Fprintf(c.w, "%s.Flag = %s;\n", name, isok)
	}

	fmt.Fprintf(c.w, "if %s {\n", isok)
	value := c.Next(name.Type.Type0)
	if c.mode == WireModeWrite {
		fmt.Fprintf(c.w, "%s:=%s.Value.(%s);\n", value, name, stringType(value.Type))
	}
	if err := c.wireName(value); err != nil {
		return err
	}
	if c.mode == WireModeRead {
		fmt.Fprintf(c.w, "%s.Value = %s;\n", name, value)
	}
	fmt.Fprint(c.w, "} else {\n")
	value = c.Next(name.Type.Type1)
	if c.mode == WireModeWrite {
		fmt.Fprintf(c.w, "%s:=%s.Value.(%s);\n", value, name, stringType(value.Type))
	}
	if err := c.wireName(value); err != nil {
		return err
	}
	if c.mode == WireModeRead {
		fmt.Fprintf(c.w, "%s.Value = %s;\n", name, value)
	}
	fmt.Fprint(c.w, "}\n")

	return nil
}
func (c *CommonEmitter) wireOption(name Name) error {
	isok := c.Next(types.Bool)

	if c.mode == WireModeWrite {
		fmt.Fprintf(c.w, "%s:=%s.Flag;\n", isok, name)
	}
	if err := c.wireName(isok); err != nil {
		return err
	}
	if c.mode == WireModeRead {
		fmt.Fprintf(c.w, "var %s %s;\n", name, stringType(name.Type))
		fmt.Fprintf(c.w, "%s.Flag = %s;\n", name, isok)
	}

	fmt.Fprintf(c.w, "if %s {\n", isok)
	value := c.Next(name.Type.Type0)
	if c.mode == WireModeWrite {
		fmt.Fprintf(c.w, "%s:=%s.Value;\n", value, name)
	}
	if err := c.wireName(value); err != nil {
		return err
	}
	if c.mode == WireModeRead {
		fmt.Fprintf(c.w, "%s.Value = %s;\n", name, value)
	}
	fmt.Fprint(c.w, "}\n")

	return nil
}

func (c *CommonEmitter) wireStruct(name Name) error {
	if c.mode == WireModeRead {
		fmt.Fprintf(c.w, "var %s %s;\n", name, stringType(name.Type))
	}
	for i := range name.Type.Fields {
		field := &name.Type.Fields[i]
		fname := c.Next(field.Type)
		if c.mode == WireModeWrite {
			fmt.Fprintf(c.w, "%s:=%s.%s;\n", fname, name, field.Name)
		}
		if err := c.wireName(fname); err != nil {
			return err
		}
		if c.mode == WireModeRead {
			fmt.Fprintf(c.w, "%s.%s=%s;\n", name, field.Name, fname)
		}
	}

	return nil
}
func (c *CommonEmitter) wireEnum(name Name) error {
	if c.mode == WireModeRead {
		fmt.Fprintf(c.w, "var %s %s;\n", name, stringType(name.Type))
	}
	fname := c.Next(name.Type.Type0)
	if c.mode == WireModeWrite {
		fmt.Fprintf(c.w, "%s:=%s(%s);\n", fname, stringType(fname.Type), name)
	}
	if err := c.wireName(fname); err != nil {
		return err
	}
	if c.mode == WireModeRead {
		fmt.Fprintf(c.w, "%s=%s(%s);\n", name, stringType(name.Type), fname)
	}

	return nil
}

func (c *CommonEmitter) wireArray(name Name) error {
	element := c.Next(name.Type.Type0)
	index := c.Next(name.Type.Type0)

	if c.mode == WireModeRead {
		fmt.Fprintf(c.w, "%s:=make(%s,%d);\n", name, stringType(name.Type), name.Type.Count)
	}
	fmt.Fprintf(c.w, "for %s := range %d {\n", index, name.Type.Count)
	if c.mode == WireModeWrite {
		fmt.Fprintf(c.w, "%s:=%s[%s];\n", element, name, index)
	}
	if err := c.wireName(element); err != nil {
		return err
	}
	if c.mode == WireModeRead {
		fmt.Fprintf(c.w, "%s[%s]=%s;\n", name, index, element)
	}
	fmt.Fprint(c.w, "}\n")
	return nil
}
func (c *CommonEmitter) wireSlice(name Name) error {
	element := c.Next(name.Type.Type0)
	index := c.Next(name.Type.Type0)
	length := c.Next(types.Usize)

	if c.mode == WireModeWrite {
		fmt.Fprintf(c.w, "%s:=(%s)(len(%s));\n", length, stringType(length.Type), name)
	}
	if err := c.wireName(length); err != nil {
		return err
	}
	if c.mode == WireModeRead {
		fmt.Fprintf(c.w, "%s:=make(%s,%s);\n", name, stringType(name.Type), length)
	}
	fmt.Fprintf(c.w, "for %s := range %s {\n", index, length)
	if c.mode == WireModeWrite {
		fmt.Fprintf(c.w, "%s:=%s[%s];\n", element, name, index)
	}
	if err := c.wireName(element); err != nil {
		return err
	}
	if c.mode == WireModeRead {
		fmt.Fprintf(c.w, "%s[%s]=%s;\n", name, index, element)
	}
	fmt.Fprint(c.w, "}\n")
	return nil
}

func stringTypeFields(t []types.TypeField, sep string, comma string) string {
	elms := make([]string, len(t))
	for i := range t {
		elms[i] = stringTypeField(t[i], sep)
	}
	return strings.Join(elms, comma)
}
func stringTypeField(t types.TypeField, sep string) string {
	return fmt.Sprintf("%s%s%s", t.Name, sep, stringType(t.Type))
}
func stringType(t *types.Type) string {
	switch t.Kind {
	case types.TypeKindVoid:
		return "struct{}"
	case types.TypeKindBuffer:
		return "*[]byte"

	case types.TypeKindU8:
		return "uint8"
	case types.TypeKindU16:
		return "uint16"
	case types.TypeKindU32:
		return "uint32"
	case types.TypeKindU64:
		return "uint64"

	case types.TypeKindI8:
		return "int8"
	case types.TypeKindI16:
		return "int16"
	case types.TypeKindI32:
		return "int32"
	case types.TypeKindI64:
		return "int64"

	case types.TypeKindF32:
		return "float32"
	case types.TypeKindF64:
		return "float64"

	case types.TypeKindBool:
		return "bool"
	case types.TypeKindString:
		return "string"
	case types.TypeKindUsize:
		return "uint32"

	case types.TypeKindIdent:
		return naming.ToPascalCase(t.Name)
	case types.TypeKindAnonymous:
		return t.Name
	case types.TypeKindResult:
		return fmt.Sprintf("Result[%s,%s]", stringType(t.Type0), stringType(t.Type1))
	case types.TypeKindOption:
		return fmt.Sprintf("Option[%s]", stringType(t.Type0))
	case types.TypeKindStruct:
		return fmt.Sprintf("struct{%s}", stringTypeFields(t.Fields, " ", ";"))
	case types.TypeKindEnum:
		return naming.ToPascalCase(t.Name)
	case types.TypeKindArray:
		return fmt.Sprintf("[%d]%s", t.Count, stringType(t.Type0))
	case types.TypeKindSlice:
		return fmt.Sprintf("[]%s", stringType(t.Type0))
	case types.TypeKindFunc:
		return fmt.Sprintf("func(%s)(%s)", stringTypeFields(t.Inputs, " ", ","), stringTypeFields(t.Outputs, " ", ","))
	}
	return "INVALID"
}
