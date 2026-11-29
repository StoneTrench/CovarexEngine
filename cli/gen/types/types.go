package types

type TypeKind string

const (
	KindVoid   TypeKind = "void"
	KindBuffer TypeKind = "buffer"

	KindU8  TypeKind = "u8"
	KindU16 TypeKind = "u16"
	KindU32 TypeKind = "u32"
	KindU64 TypeKind = "u64"

	KindI8  TypeKind = "i8"
	KindI16 TypeKind = "i16"
	KindI32 TypeKind = "i32"
	KindI64 TypeKind = "i64"

	KindF32 TypeKind = "f32"
	KindF64 TypeKind = "f64"

	KindBool   TypeKind = "bool"
	KindString TypeKind = "string"
	KindUsize  TypeKind = "usize"

	KindIdent     TypeKind = "ident"
	KindAnonymous TypeKind = "ident_unknown"

	KindResult TypeKind = "result"
	KindOption TypeKind = "option"

	KindStruct TypeKind = "struct"
	KindEnum   TypeKind = "enum"

	KindArray TypeKind = "array"
	KindSlice TypeKind = "slice"

	KindFunc TypeKind = "func"
)

type Type struct {
	Kind TypeKind
	Name string

	Type0 *Type
	Type1 *Type
	Count int

	// Fields for structs and unions.
	Fields []TypeField
	// Inputs for functions.
	Inputs []TypeField
	// Outputs for functions.
	Outputs []TypeField
	// Variants for enums
	Variants []string
}

type TypeField struct {
	Name string
	Type *Type
}
