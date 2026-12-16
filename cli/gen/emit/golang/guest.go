package golang

import (
	"errors"
	"fmt"
	"path"
	"strings"

	. "github.com/StoneTrench/CovarexEngine/cli/gen/emit"
	"github.com/StoneTrench/CovarexEngine/cli/gen/naming"
	"github.com/StoneTrench/CovarexEngine/cli/gen/parser"
	"github.com/StoneTrench/CovarexEngine/cli/gen/types"
)

type GuestEmitter struct {
	CommonEmitter
	folder string
}

var _ Emitter = (*GuestEmitter)(nil)

func (g *GuestEmitter) Emit(folder string, m []parser.Module) error {
	g.folder = path.Join(folder, "guest")

	err_list := []error{}
	for i := range m {
		if err := g.emitModule(m[i]); err != nil {
			err_list = append(err_list, err)
		}
	}
	return errors.Join(err_list...)
}

func (g *GuestEmitter) emitModule(m parser.Module) error {
	file, err := createPackage(g.folder, m)
	if err != nil {
		return err
	}
	defer file.Close()
	g.w = file

	fmt.Fprint(g.w, `
var wasmGuestAllocations = map[uint32][]byte{}
var wasmGuestBufferAllocations = map[*[]byte]uint32{}

//go:wasmexport __wasm_alloc
func wasmAllocGuestBuffer(size uint32) uint32 {
	if size == 0 {
		return 0
	}
	buffer := make([]byte, int(size))
	ptr := uint32(uintptr(unsafe.Pointer(&buffer[0])))
	wasmGuestAllocations[ptr] = buffer
	return ptr
}

func wasmRegisterGuestBuffer(buffer *[]byte, ptr uint32, size uint32) {
	if size == 0 {
		*buffer = nil
		return
	}
	if ptr == 0 {
		panic("WASM host returned a nil pointer for a non-empty buffer")
	}
	*buffer = unsafe.Slice((*byte)(unsafe.Pointer(uintptr(ptr))), int(size))
	wasmGuestBufferAllocations[buffer] = uint32(uintptr(ptr))
}

func wasmBufferConsume(buffer *[]byte, size int) {
	*buffer = (*buffer)[size:]
	if len(*buffer) == 0 {
		if ptr, ok := wasmGuestBufferAllocations[buffer]; ok {
			delete(wasmGuestBufferAllocations, buffer)
			if ptr != 0 {
				delete(wasmGuestAllocations, ptr)
			}
			*buffer = nil
		}
	}
}
`)

	writeBufferFunctions(file)

	for _, field := range m.Types {
		pname := naming.ToPascalCase(field.Name)
		fmt.Fprint(g.w, strings.ReplaceAll(field.Description, field.Name, pname))
		fmt.Fprint(g.w, "\n")
		fmt.Fprintf(g.w, "type %s %s;\n", pname, g.StringType(field.Type))
	}
	for _, field := range m.Funcs {
		fmt.Fprintf(g.w, "//go:wasmimport %s %s\n", m.Name, field.Name)
		if len(field.Inputs) != 0 && len(field.Outputs) != 0 {
			fmt.Fprintf(g.w, "func wasm%s(ip, ic, opp, ocp uint32);\n", naming.ToPascalCase(field.Name))
		} else if len(field.Inputs) != 0 {
			fmt.Fprintf(g.w, "func wasm%s(ip, ic uint32);\n", naming.ToPascalCase(field.Name))
		} else if len(field.Outputs) != 0 {
			fmt.Fprintf(g.w, "func wasm%s(opp, ocp uint32);\n", naming.ToPascalCase(field.Name))
		} else {
			fmt.Fprintf(g.w, "func wasm%s();\n", naming.ToPascalCase(field.Name))
		}
	}
	err_list := []error{}
	for _, field := range m.Funcs {
		if err := g.emitFunc(field); err != nil {
			err_list = append(err_list, err)
		}
	}

	return errors.Join(err_list...)
}
func (g *GuestEmitter) emitFunc(f parser.FuncDecl) error {
	err_list := []error{}
	g.namecounter = 0

	pname := naming.ToPascalCase(f.Name)
	fmt.Fprint(g.w, strings.ReplaceAll(f.Description, f.Name, pname))
	fmt.Fprint(g.w, "\n")
	fmt.Fprintf(g.w, "func %s(%s)(%s) {\n",
		pname,
		g.StringTypeFields(f.Inputs, " ", ", "),
		g.StringTypeFields(f.Outputs, " ", ", "),
	)

	if len(f.Inputs) != 0 {
		g.buffer = g.Next(types.Buffer)
		g.mode = WireModeWrite

		fmt.Fprintf(g.w, "%s:=new([]byte);\n", g.buffer)

		for i, field := range f.Inputs {
			if err := g.wireName(Name{
				Name: field.Name,
				Type: field.Type,
			}); err != nil {
				err_list = append(err_list, fmt.Errorf("failed to write %q %d as input: %w", field.Name, i, err))
			}
		}
	}

	str_usize := g.StringType(types.Usize)

	ip, ic := g.Next(types.Usize), g.Next(types.Usize)
	op, oc := g.Next(types.Usize), g.Next(types.Usize)

	if len(f.Inputs) != 0 {
		fmt.Fprintf(g.w, "%s:=(%s)(uintptr(unsafe.Pointer(%s)));\n", ip, str_usize, g.buffer)
		fmt.Fprintf(g.w, "%s:=(%s)(len(*%s));\n", ic, str_usize, g.buffer)
	}

	if len(f.Outputs) != 0 {
		fmt.Fprintf(g.w, "var %s %s;\n", op, str_usize)
		fmt.Fprintf(g.w, "var %s %s;\n", oc, str_usize)
	}

	if len(f.Inputs) != 0 && len(f.Outputs) != 0 {
		fmt.Fprintf(g.w, "wasm%s(%s,%s,(%s)(uintptr(unsafe.Pointer(&%s))),(%s)(uintptr(unsafe.Pointer(&%s))));\n",
			naming.ToPascalCase(f.Name),
			ip,
			ic,
			str_usize, op,
			str_usize, oc,
		)
	} else if len(f.Inputs) != 0 {
		fmt.Fprintf(g.w, "wasm%s(%s,%s);\n", naming.ToPascalCase(f.Name), ip, ic)
	} else if len(f.Outputs) != 0 {
		fmt.Fprintf(g.w, "wasm%s((%s)(uintptr(unsafe.Pointer(&%s))),(%s)(uintptr(unsafe.Pointer(&%s))));\n",
			naming.ToPascalCase(f.Name),
			str_usize, op,
			str_usize, oc,
		)
	} else {
		fmt.Fprintf(g.w, "wasm%s();\n", naming.ToPascalCase(f.Name))
	}

	if len(f.Outputs) != 0 {
		g.buffer = g.Next(types.Buffer)
		g.mode = WireModeRead

		fmt.Fprintf(g.w, "%s:=new([]byte);\n", g.buffer)
		fmt.Fprintf(g.w, "wasmRegisterGuestBuffer(%s, %s, %s);\n", g.buffer, op, oc)

		rets := make([]string, len(f.Outputs))
		for i, field := range f.Outputs {
			fname := g.Next(field.Type)
			rets[i] = fname.Name
			if err := g.wireName(fname); err != nil {
				err_list = append(err_list, fmt.Errorf("failed to read %q %d as output: %w", field.Name, i, err))
			}
		}

		fmt.Fprintf(g.w, "return %s;\n", strings.Join(rets, ","))
	}

	fmt.Fprint(g.w, "}\n")

	return errors.Join(err_list...)
}
