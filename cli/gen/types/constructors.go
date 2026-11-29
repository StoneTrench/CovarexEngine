package types

var (
	Void   = &Type{Kind: KindVoid}
	Buffer = &Type{Kind: KindBuffer}

	U8  = &Type{Kind: KindU8}
	U16 = &Type{Kind: KindU16}
	U32 = &Type{Kind: KindU32}
	U64 = &Type{Kind: KindU64}

	I8  = &Type{Kind: KindI8}
	I16 = &Type{Kind: KindI16}
	I32 = &Type{Kind: KindI32}
	I64 = &Type{Kind: KindI64}

	F32 = &Type{Kind: KindF32}
	F64 = &Type{Kind: KindF64}

	Bool   = &Type{Kind: KindBool}
	String = &Type{Kind: KindString}
	Usize  = &Type{Kind: KindUsize}
)

func NewIdent(name string, tag *Type) *Type {
	return &Type{
		Kind:  KindIdent,
		Name:  name,
		Type0: tag,
	}
}

func NewAnonymous(name string) *Type {
	return &Type{
		Kind: KindAnonymous,
		Name: name,
	}
}

func NewResult(success *Type, failure *Type) *Type {
	return &Type{
		Kind:  KindResult,
		Type0: success,
		Type1: failure,
	}
}

func NewOption(tag *Type) *Type {
	return &Type{
		Kind:  KindResult,
		Type0: tag,
	}
}

func NewStruct(fields []TypeField) *Type {
	return &Type{
		Kind:   KindStruct,
		Fields: fields,
	}
}

func NewEnum(name string, tag *Type, variants []string) *Type {
	return &Type{
		Kind:     KindEnum,
		Name:     name,
		Type0:    tag,
		Variants: variants,
	}
}

func NewArray(tag *Type, count int) *Type {
	return &Type{
		Kind:  KindArray,
		Type0: tag,
		Count: count,
	}
}

func NewSlice(tag *Type) *Type {
	return &Type{
		Kind:  KindSlice,
		Type0: tag,
	}
}

func NewFunc(inputs, outputs []TypeField) *Type {
	return &Type{
		Kind:    KindFunc,
		Inputs:  inputs,
		Outputs: outputs,
	}
}
