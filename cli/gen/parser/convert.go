package parser

import (
	"errors"
	"fmt"

	. "github.com/StoneTrench/CovarexEngine/cli/gen/types"
)

type fnLookup func(name string) (*cnv_type, error)

type cnv_module struct {
	Module  Module
	TypeMap map[string]int
	Types   []cnv_type
	Funcs   []cnv_func
}
type cnv_type struct {
	Raw  *astDeclType
	Type *Type
}
type cnv_func struct {
	Raw  *astDeclFunc
	Type *Type
}

func add_new_type(res *cnv_module, d *astDeclType) {
	res.TypeMap[d.Name] = len(res.Types)
	res.Types = append(res.Types, cnv_type{
		Raw:  d,
		Type: nil,
	})
}

func convert_sourceFile(t *astSourceFile) ([]Module, error) {
	modules := make([]cnv_module, 0, len(t.Modules))
	for _, mod := range t.Modules {
		err := convert_module(&modules, mod)
		if err != nil {
			return nil, err
		}
	}
	result := make([]Module, 0, len(modules))
	for i := range modules {
		m := modules[i].Module
		if len(m.Funcs) > 0 {
			result = append(result, m)
		}
	}
	return result, nil
}
func convert_module(modules *[]cnv_module, t *astModule) error {
	res := cnv_module{
		Module: Module{
			Name:  t.Name,
			Types: nil,
			Funcs: nil,
		},
		TypeMap: make(map[string]int),
		Types:   nil,
		Funcs:   nil,
	}
	imported := []cnv_module{}
	err_list := []error{}

	// Initialize
	for _, d := range t.Decls {
		if d.Type != nil {
			add_new_type(&res, d.Type)
		} else if d.Func != nil {
			res.Funcs = append(res.Funcs, cnv_func{
				Raw:  d.Func,
				Type: nil,
			})
		} else if d.Impt != nil {
			found := false
			for i := range *modules {
				m := (*modules)[i]
				if m.Module.Name == d.Impt.Name {
					imported = append(imported, m)
					found = true
					break
				}
			}
			if !found {
				err_list = append(err_list, fmt.Errorf("invalid or missing module import %s", d.Impt.Name))
			}
		}
	}

	lookup := func(name string) (*cnv_type, error) {
		if i, ok := res.TypeMap[name]; ok {
			return &res.Types[i], nil
		}
		for _, m := range imported {
			if i, ok := m.TypeMap[name]; ok {
				t := &m.Types[i]
				add_new_type(&res, t.Raw)
				return t, nil
			}
		}
		return nil, fmt.Errorf("declaration %s doesn't exist", name)
	}

	// DO NOT REMOVE THE FOR LOOP, IT IS HERE BECAUSE res.Types MIGHT GROW
	for i := 0; i < len(res.Types); i++ {
		d := res.Types[i]
		// if it has generics then we dont emit it, generics are compile time only
		if len(d.Raw.Generics) == 0 {
			t := d.Type
			if t == nil {
				var err error
				t, err = convert_type(lookup, d.Raw, d.Raw.Type)
				if err != nil {
					err_list = append(err_list, err)
					continue
				}
			}
			res.Module.Types = append(res.Module.Types, TypeDecl{
				Description: d.Raw.Description,
				Name:        d.Raw.Name,
				Type:        t,
			})
		}
	}

	for _, d := range res.Funcs {
		t := d.Type
		if t == nil {
			var err error
			t, err = convert_func(lookup, &astTypeFunc{Signature: *d.Raw.Type})
			if err != nil {
				err_list = append(err_list, err)
				continue
			}
		}
		res.Module.Funcs = append(res.Module.Funcs, FuncDecl{
			Description: d.Raw.Description,
			Name:        d.Raw.Name,
			Inputs:      t.Inputs,
			Outputs:     t.Outputs,
		})
	}

	if len(err_list) > 0 {
		return errors.Join(err_list...)
	}

	*modules = append(*modules, res)
	return nil
}

func convert_type(lookup fnLookup, decl *astDeclType, t *astType) (*Type, error) {
	if t == nil {
		return nil, nil
	} else if t.Paren != nil {
		return convert_type(lookup, decl, t.Paren)

	} else if t.Struct != nil {
		return convert_struct(lookup, t.Struct)
	} else if t.Enum != nil {
		return convert_enum(decl, t.Enum)
	} else if t.Array != nil {
		return convert_array(lookup, t.Array)
	} else if t.Slice != nil {
		return convert_slice(lookup, t.Slice)
	} else if t.Func != nil {
		return convert_func(lookup, t.Func)

	} else if t.Ident != nil {
		return convert_ident(lookup, t.Ident)
	}
	return nil, fmt.Errorf("failed to parse type, everything was nil")
}

func convert_struct(lookup fnLookup, t *astTypeStruct) (*Type, error) {
	fields, err := convert_fields(lookup, t.Fields)
	if err != nil {
		return nil, err
	}
	return NewStruct(fields), nil
}
func convert_enum(decl *astDeclType, t *astTypeEnum) (*Type, error) {
	if decl == nil {
		return nil, fmt.Errorf("enums can only be created inside of declarations with a name")
	}
	tag, err := convert_primitive(t.Tag)
	if err != nil {
		return nil, err
	}
	return NewEnum(decl.Name, tag, t.Fields), nil
}
func convert_array(lookup fnLookup, t *astTypeArray) (*Type, error) {
	e, err := convert_type(lookup, nil, t.Type)
	if err != nil {
		return nil, err
	}
	return NewArray(e, t.Count), nil
}
func convert_slice(lookup fnLookup, t *astTypeSlice) (*Type, error) {
	e, err := convert_type(lookup, nil, t.Type)
	if err != nil {
		return nil, err
	}
	return NewSlice(e), nil
}
func convert_func(lookup fnLookup, t *astTypeFunc) (*Type, error) {
	input, err := convert_fields(lookup, t.Signature.Input)
	if err != nil {
		return nil, err
	}
	output, err := convert_fields(lookup, t.Signature.Output)
	if err != nil {
		return nil, err
	}
	return NewFunc(input, output), nil
}

func convert_ident(lookup fnLookup, node *astTypeIdent) (*Type, error) {
	if len(node.Generics) == 0 {
		if p, err := convert_primitive(node.Name); err == nil {
			return p, nil
		}
	}

	// Handle option and result
	if len(node.Generics) == 1 && node.Name == "Option" {
		g1, err := convert_type(lookup, nil, node.Generics[0])
		if err != nil {
			return nil, fmt.Errorf("error occured while resolving generic No1: %w", err)
		}
		return NewOption(g1), nil
	} else if len(node.Generics) == 2 && node.Name == "Result" {
		g1, err := convert_type(lookup, nil, node.Generics[0])
		if err != nil {
			return nil, fmt.Errorf("error occured while resolving generic No1: %w", err)
		}
		g2, err := convert_type(lookup, nil, node.Generics[1])
		if err != nil {
			return nil, fmt.Errorf("error occured while resolving generic No2: %w", err)
		}
		return NewResult(g1, g2), nil
	}

	// Lookup the declaration of this identifier.
	ident_decl, err := lookup(node.Name)
	if err != nil {
		return nil, fmt.Errorf("error occured while looking for declaration: %w", err)
	}
	if len(node.Generics) != len(ident_decl.Raw.Generics) {
		return nil, fmt.Errorf("incorrect number of generics: expected %d, got %d", len(ident_decl.Raw.Generics), len(node.Generics))
	}

	// If it is already resolved, return the resolved type.
	if len(node.Generics) == 0 {
		if ident_decl.Type != nil && len(ident_decl.Raw.Name) > 0 {
			return NewIdent(ident_decl.Raw.Name, ident_decl.Type), nil
		} else if ident_decl.Type != nil {
			return ident_decl.Type, nil
		}
	}

	// Create generic lookup function.
	generic_lookup := lookup
	if len(node.Generics) > 0 {
		local_generics_map := make(map[string]*astType)

		for i := range node.Generics {
			local_generics_map[ident_decl.Raw.Generics[i]] = node.Generics[i]
		}

		generic_lookup = func(name string) (*cnv_type, error) {
			if t, ok := local_generics_map[name]; ok {
				return &cnv_type{
					Raw: &astDeclType{
						Name:     "",
						Generics: nil,
						Type:     t,
					},
					Type: nil,
				}, nil
			}
			// if name is not inside generics, then go up one level
			return lookup(name)
		}
	}

	ref, err := convert_type(generic_lookup, ident_decl.Raw, ident_decl.Raw.Type)
	if err != nil {
		return nil, err
	}
	if len(node.Generics) == 0 { // has no generics then we can memoize
		ident_decl.Type = ref
	}

	if ident_decl.Raw.Name == "" { // has no name
		return ref, nil
	} else if len(node.Generics) == 0 { // has no generics, then return ident
		return NewIdent(ident_decl.Raw.Name, ref), nil
	} else { // has generics, return raw resolved body
		return ref, nil
	}
}
func convert_primitive(name string) (*Type, error) {
	switch name {
	case "void":
		return Void, nil
	case "buffer":
		return Buffer, nil

	case "u8":
		return U8, nil
	case "u16":
		return U16, nil
	case "u32":
		return U32, nil
	case "u64":
		return U64, nil

	case "i8":
		return I8, nil
	case "i16":
		return I16, nil
	case "i32":
		return I32, nil
	case "i64":
		return I64, nil

	case "f32":
		return F32, nil
	case "f64":
		return F64, nil

	case "bool":
		return Bool, nil
	case "string":
		return String, nil
	case "usize":
		return Usize, nil
	}

	return nil, fmt.Errorf("unknown primitive: %s", name)
}

func convert_fields(lookup fnLookup, t []*astField) ([]TypeField, error) {
	res := make([]TypeField, len(t))
	for i, p := range t {
		r, err := convert_field(lookup, p)
		if err != nil {
			return nil, err
		}
		res[i] = *r
	}
	return res, nil
}
func convert_field(lookup fnLookup, t *astField) (*TypeField, error) {
	if t == nil {
		return nil, nil
	}
	e, err := convert_type(lookup, nil, t.Type)
	if err != nil {
		return nil, err
	}
	return &TypeField{Name: t.Name, Type: e}, nil
}
