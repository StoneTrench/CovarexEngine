// Package types holds the type representation for the api generator.
package types

type TypeKind string

const (
	TypeKindVoid   TypeKind = "void"   // Technically can be converted, but does nothing
	TypeKindBuffer TypeKind = "buffer" // Cant be converted
)

const (
	TypeKindU8  TypeKind = "u8"  // Direct to buffer
	TypeKindU16 TypeKind = "u16" // Direct to buffer
	TypeKindU32 TypeKind = "u32" // Direct to buffer
	TypeKindU64 TypeKind = "u64" // Direct to buffer

	TypeKindI8  TypeKind = "i8"  // Direct to buffer
	TypeKindI16 TypeKind = "i16" // Direct to buffer
	TypeKindI32 TypeKind = "i32" // Direct to buffer
	TypeKindI64 TypeKind = "i64" // Direct to buffer

	TypeKindF32 TypeKind = "f32" // Direct to buffer
	TypeKindF64 TypeKind = "f64" // Direct to buffer

	TypeKindBool   TypeKind = "bool"   // Direct to buffer
	TypeKindString TypeKind = "string" // Direct to buffer
	TypeKindUsize  TypeKind = "usize"  // Direct to buffer
)

const (
	TypeKindIdent     TypeKind = "ident"         // Depends on the body
	TypeKindAnonymous TypeKind = "ident_unknown" // Cant be converted

	TypeKindResult TypeKind = "result" // Flag and the raw byte union of the two values
	TypeKindOption TypeKind = "option" // Flag and the space that the value requires

	TypeKindStruct TypeKind = "struct" // Individual fields
	TypeKindEnum   TypeKind = "enum"   // The raw tag of the enum

	TypeKindArray TypeKind = "array" // Fixed number of iterations
	TypeKindSlice TypeKind = "slice" // Dynamic number of iterations

	TypeKindFunc TypeKind = "func" // Cant be converted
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
