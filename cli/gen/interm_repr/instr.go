package interm_repr

const (
	InstrCall InstrKind = "call"

	InstrCallWire InstrKind = "call_wire"

	InstrStructGet InstrKind = "struct_get"
	InstrStructSet InstrKind = "struct_set"

	InstrArrayGet InstrKind = "array_get"
	InstrArraySet InstrKind = "array_set"

	InstrSliceLength InstrKind = "slice_length"
	InstrSliceGet    InstrKind = "slice_get"
	InstrSliceSet    InstrKind = "slice_set"

	InstrStmtIf  InstrKind = "stmt_if"
	InstrStmtFor InstrKind = "stmt_for"

	InstrStmtValueNew     InstrKind = "value_new"
	InstrStmtValueNewSize InstrKind = "value_new_size"

	InstrEnumTagGet InstrKind = "enum_tag_get"
	InstrEnumTagSet InstrKind = "enum_tag_set"

	InstrReturn InstrKind = "return"
)

var InstrSignatures = map[InstrKind][]ArgKind{
	InstrCall: {ArgKindAny, ArgKindArgs, ArgKindArgs},

	InstrCallWire: {ArgKindName, ArgKindName},

	InstrStructGet: {ArgKindName, ArgKindString, ArgKindName},
	InstrStructSet: {ArgKindName, ArgKindString, ArgKindName},

	InstrArrayGet: {ArgKindName, ArgKindName, ArgKindName},
	InstrArraySet: {ArgKindName, ArgKindName, ArgKindName},

	InstrSliceLength: {ArgKindName, ArgKindName},
	InstrSliceGet:    {ArgKindName, ArgKindName, ArgKindName},
	InstrSliceSet:    {ArgKindName, ArgKindName, ArgKindName},

	InstrStmtIf:  {ArgKindName, ArgKindBlock, ArgKindBlock},
	InstrStmtFor: {ArgKindName, ArgKindAny, ArgKindBlock},

	InstrStmtValueNew:     {ArgKindName},
	InstrStmtValueNewSize: {ArgKindName, ArgKindName},

	InstrEnumTagGet: {ArgKindName, ArgKindName},
	InstrEnumTagSet: {ArgKindName, ArgKindName},

	InstrReturn: {ArgKindArgs, ArgKindBlock},
}

type InstrKind string

type Instr struct {
	Func  *FuncDecl
	Kind  InstrKind
	Index int

	Args []Argument
}
