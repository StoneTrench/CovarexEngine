package interm_repr

import (
	"fmt"
	"strings"
)

func (t *Module) StringPadding(depth int, pad string, is_host bool) string {
	s := strings.Builder{}

	has_padding := len(pad) > 0
	pad_string := strings.Repeat(pad, depth)

	if has_padding {
		s.WriteString(pad_string)
	}

	s.WriteString("module ")
	s.WriteString(t.Name)
	s.WriteString("{")
	if has_padding {
		s.WriteString("\n")
	}
	for i := range t.Types {
		str_pad_type(&s, depth+1, pad, t.Types[i])
		if has_padding {
			s.WriteString("\n")
		}
	}
	funcs := t.Guest
	if is_host {
		funcs = t.Host
	}
	for i := range funcs {
		s.WriteString(funcs[i].StringPadding(depth+1, pad))
		if has_padding {
			s.WriteString("\n")
		}
	}
	s.WriteString(pad_string)
	s.WriteString("}")

	return s.String()
}

func str_pad_type(s *strings.Builder, depth int, pad string, typ Name) {
	has_padding := len(pad) > 0
	pad_string := strings.Repeat(pad, depth)

	if has_padding {
		s.WriteString(pad_string)
	}
	s.WriteString(typ.Name)
	s.WriteString(":")
	s.WriteString(typ.Type.String())
}
func str_pad_block(s *strings.Builder, depth int, pad string, block []Instr) {
	has_padding := len(pad) > 0
	pad_string := strings.Repeat(pad, depth)

	s.WriteString("{")
	if has_padding {
		s.WriteString("\n")
	}
	for i := range block {
		s.WriteString(block[i].StringPadding(depth+1, pad))
		s.WriteString(";")
		if has_padding {
			s.WriteString("\n")
		}
	}
	s.WriteString(pad_string)
	s.WriteString("}")
}
func str_pad_args(s *strings.Builder, depth int, pad string, args []Argument) {
	s.WriteString("(")
	if len(args) > 0 {
		arr := make([]string, len(args))
		for i := range args {
			arr[i] = args[i].StringPadding(depth+1, pad)
		}
		s.WriteString(strings.Join(arr, ", "))
	}
	s.WriteString(")")
}

func (t *FuncDecl) StringPadding(depth int, pad string) string {
	s := new(strings.Builder)

	has_padding := len(pad) > 0
	pad_string := strings.Repeat(pad, depth)

	{ // Signature
		if has_padding {
			s.WriteString(pad_string)
		}
		s.WriteString("func ")
		s.WriteString(t.Name)
		s.WriteString("(")
		arr := make([]string, len(t.Input))
		for i, e := range t.Input {
			arr[i] = fmt.Sprintf("%s:%s", e.Name, e.Type.String())
		}
		s.WriteString(strings.Join(arr, ", "))
		s.WriteString(")")
		if t.Output != nil {
			s.WriteString("(")
			arr := make([]string, len(t.Output))
			for i, e := range t.Output {
				arr[i] = fmt.Sprintf("%s:%s", e.Name, e.Type.String())
			}
			s.WriteString(strings.Join(arr, ", "))
			s.WriteString(")")
		}
	} // Signature

	{ // Block
		str_pad_block(s, depth, pad, t.Block)
	} // Block

	return s.String()
}

func (t *Instr) StringPadding(depth int, pad string) string {
	s := new(strings.Builder)

	has_padding := len(pad) > 0
	pad_string := strings.Repeat(pad, depth)

	if has_padding {
		s.WriteString(pad_string)
	}

	fmt.Fprintf(s, "%d: %s", t.Index, t.Kind)
	{ // Args
		str_pad_args(s, depth, pad, t.Args)
	} // Args

	return s.String()
}

func (t *Argument) StringPadding(depth int, pad string) string {
	s := new(strings.Builder)

	switch t.Kind {
	case ArgKindArgs:
		str_pad_args(s, depth, pad, t.Args)
	case ArgKindBlock:
		str_pad_block(s, depth, pad, t.Block)
	case ArgKindName:
		fmt.Fprintf(s, "%s:%s", t.Name, t.Type.String())
	case ArgKindString:
		fmt.Fprintf(s, "%q", t.Name)
	case ArgKindInteger:
		fmt.Fprintf(s, "%d", t.Integer)
	case ArgKindType:
		s.WriteString(t.Type.String())
	case ArgKindNil:
		s.WriteString("NIL")
	default:
		s.WriteString("INVALID_ARG_KIND")
	}

	return s.String()
}
