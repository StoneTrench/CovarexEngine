package types

var (
	Void   = &Type{Kind: TypeKindVoid}
	Buffer = &Type{Kind: TypeKindBuffer}

	U8  = &Type{Kind: TypeKindU8}
	U16 = &Type{Kind: TypeKindU16}
	U32 = &Type{Kind: TypeKindU32}
	U64 = &Type{Kind: TypeKindU64}

	I8  = &Type{Kind: TypeKindI8}
	I16 = &Type{Kind: TypeKindI16}
	I32 = &Type{Kind: TypeKindI32}
	I64 = &Type{Kind: TypeKindI64}

	F32 = &Type{Kind: TypeKindF32}
	F64 = &Type{Kind: TypeKindF64}

	Bool   = &Type{Kind: TypeKindBool}
	String = &Type{Kind: TypeKindString}
	Usize  = &Type{Kind: TypeKindUsize}

	HostBinding = NewStruct([]TypeField{
		{Name: "Name", Type: String},
		{Name: "Fn", Type: NewAnonymous("any")},
	})
)

func NewIdent(name string, tag *Type) *Type {
	return &Type{
		Kind:  TypeKindIdent,
		Name:  name,
		Type0: tag,
	}
}

func NewAnonymous(name string) *Type {
	return &Type{
		Kind: TypeKindAnonymous,
		Name: name,
	}
}

func NewResult(success *Type, failure *Type) *Type {
	return &Type{
		Kind:  TypeKindResult,
		Type0: success,
		Type1: failure,
	}
}

func NewOption(tag *Type) *Type {
	return &Type{
		Kind:  TypeKindOption,
		Type0: tag,
	}
}

func NewStruct(fields []TypeField) *Type {
	return &Type{
		Kind:   TypeKindStruct,
		Fields: fields,
	}
}

func NewEnum(name string, tag *Type, variants []string) *Type {
	return &Type{
		Kind:     TypeKindEnum,
		Name:     name,
		Type0:    tag,
		Variants: variants,
	}
}

func NewArray(tag *Type, count int) *Type {
	return &Type{
		Kind:  TypeKindArray,
		Type0: tag,
		Count: count,
	}
}

func NewSlice(tag *Type) *Type {
	return &Type{
		Kind:  TypeKindSlice,
		Type0: tag,
	}
}

func NewFunc(inputs, outputs []TypeField) *Type {
	return &Type{
		Kind:    TypeKindFunc,
		Inputs:  inputs,
		Outputs: outputs,
	}
}
