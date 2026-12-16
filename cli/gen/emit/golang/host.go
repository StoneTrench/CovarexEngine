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

type HostEmitter struct {
	CommonEmitter
	folder string
}

var _ Emitter = (*HostEmitter)(nil)

func (g *HostEmitter) Emit(folder string, m []parser.Module) error {
	g.folder = path.Join(folder, "host")

	err_list := []error{}
	for i := range m {
		if err := g.emitModule(m[i]); err != nil {
			err_list = append(err_list, err)
		}
	}
	return errors.Join(err_list...)
}

func (g *HostEmitter) emitModule(m parser.Module) error {
	file, err := createPackage(g.folder, m)
	if err != nil {
		return err
	}
	defer file.Close()
	g.w = file

	fmt.Fprint(g.w, `
import "github.com/tetratelabs/wazero/api"
import "fmt"
var _ api.Module

func wasmBufferConsume(buffer *[]byte, size int) {
	*buffer = (*buffer)[size:]
}

func copyBufferToGuest(ctx context.Context, mod api.Module, buffer *[]byte, opp, ocp uint32) {
	if mod == nil {
		panic("copyBufferToGuest: nil module")
	}
	if buffer == nil {
		panic("copyBufferToGuest: nil buffer pointer")
	}
	mem:=mod.Memory()
	if mem == nil {
		panic("copyBufferToGuest: nil module memory")
	}

	l := uint32(len(*buffer))
	var p uint32
	
	if l != 0 {
		alloc := mod.ExportedFunction("__wasm_alloc")
		if alloc == nil {
			panic("copyBufferToGuest: __wasm_alloc not exported")
		}

		res, err := alloc.Call(ctx, uint64(l));
		if err != nil {panic(fmt.Errorf("copyBufferToGuest: wasm allocation failed: %w", err))}

		if len(res) == 0 {
			panic("copyBufferToGuest: allocator returned no result")
		}
		p = uint32(res[0])

		if !mem.Write(p, *buffer) {
			panic("copyBufferToGuest: failed to write buffer")
		}
	}

	if !mem.WriteUint32Le(opp, p) {
		panic("copyBufferToGuest: failed to write pointer")
	}

	if !mem.WriteUint32Le(ocp, l) {
		panic("copyBufferToGuest: failed to write length")
	}
}

`)

	writeBufferFunctions(file)

	for _, field := range m.Types {
		writeTypeDeclaration(g.w, field)
	}
	err_list := []error{}
	for _, field := range m.Funcs {
		if err := g.emitFunc(m, field); err != nil {
			err_list = append(err_list, err)
		}
	}

	return errors.Join(err_list...)
}
func (g *HostEmitter) emitFunc(module parser.Module, f parser.FuncDecl) error {
	err_list := []error{}
	g.namecounter = 0

	callback := g.Next(types.NewAnonymous("any"))
	ctx := g.Next(types.NewAnonymous("context.Context"))
	mod := g.Next(types.NewAnonymous("api.Module"))

	fmt.Fprintf(g.w, "func %s(%s func(%s)(%s)) struct{ Module string; Name string; Method any } {\n",
		naming.ToPascalCase(f.Name),
		callback,
		stringTypeFields(append(
			[]types.TypeField{
				{Name: ctx.Name, Type: ctx.Type},
				{Name: mod.Name, Type: mod.Type},
			}, f.Inputs...,
		), " ", ", "),
		stringTypeFields(f.Outputs, " ", ", "),
	)

	fmt.Fprint(g.w, "return struct{ Module string; Name string; Method any }{\n")
	fmt.Fprintf(g.w, "Module: %q,\n", module.Name)
	fmt.Fprintf(g.w, "Name: %q,\n", f.Name)
	fmt.Fprint(g.w, "Method: ")

	ip, ic := g.Next(types.Usize), g.Next(types.Usize)
	opp, ocp := g.Next(types.Usize), g.Next(types.Usize)
	// str_usize := stringType(types.Usize)

	if len(f.Inputs) != 0 && len(f.Outputs) != 0 {
		fmt.Fprintf(g.w, "func(%s context.Context,%s api.Module,%s,%s,%s,%s uint32){\n", ctx, mod, ip, ic, opp, ocp)
	} else if len(f.Inputs) != 0 {
		fmt.Fprintf(g.w, "func(%s context.Context,%s api.Module,%s,%s uint32){\n", ctx, mod, ip, ic)
	} else if len(f.Outputs) != 0 {
		fmt.Fprintf(g.w, "func(%s context.Context,%s api.Module,%s,%s uint32){\n", ctx, mod, opp, ocp)
	} else {
		fmt.Fprintf(g.w, "func(%s context.Context,%s api.Module){\n", ctx, mod)
	}

	input_str := make([]string, 0, len(f.Inputs)+2)
	input_str = append(input_str, ctx.Name)
	input_str = append(input_str, mod.Name)
	// reconstruct input buffer and read input buffer
	if len(f.Inputs) != 0 {
		g.buffer = g.Next(types.Buffer)
		g.mode = WireModeRead

		fmt.Fprintf(g.w, "%s := new([]byte);\n", g.buffer)
		fmt.Fprintf(g.w, "if %s != 0 {\n", ip)
		fmt.Fprintf(g.w, "buf, ok := %s.Memory().Read(%s,%s);\n", mod, ip, ic)
		fmt.Fprintf(g.w, "if !ok {panic(%q)}\n", "failed to copy input buffer from guest")
		fmt.Fprintf(g.w, "*%s = buf;\n", g.buffer)
		fmt.Fprint(g.w, "}\n")

		for i, field := range f.Inputs {
			input_str = append(input_str, field.Name)
			if err := g.wireName(Name{
				Name: field.Name,
				Type: field.Type,
			}); err != nil {
				err_list = append(err_list, fmt.Errorf("failed to read %q %d as input: %w", field.Name, i, err))
			}
		}
	}

	// call callback
	if len(f.Outputs) != 0 {
		output_str := make([]string, len(f.Outputs))
		for i, field := range f.Outputs {
			output_str[i] = field.Name
		}
		fmt.Fprintf(g.w, "%s:=", strings.Join(output_str, ","))
	}
	fmt.Fprintf(g.w, "%s(%s);\n", callback, strings.Join(input_str, ","))

	if len(f.Outputs) != 0 {
		// create output buffer
		g.buffer = g.Next(types.Buffer)
		g.mode = WireModeWrite

		fmt.Fprintf(g.w, "%s:=new([]byte);\n", g.buffer)

		for i, field := range f.Outputs {
			if err := g.wireName(Name{
				Name: field.Name,
				Type: field.Type,
			}); err != nil {
				err_list = append(err_list, fmt.Errorf("failed to write %q %d as output: %w", field.Name, i, err))
			}
		}

		// copy output buffer to guest
		fmt.Fprintf(g.w, "copyBufferToGuest(%s,%s,%s,%s,%s);\n", ctx, mod, g.buffer, opp, ocp)
	}

	fmt.Fprint(g.w, "},\n")
	fmt.Fprint(g.w, "};\n")
	fmt.Fprint(g.w, "}\n")

	return errors.Join(err_list...)
}
