package parser

type astField struct {
	Name string   `parser:"@Ident"`
	Type *astType `parser:"@@"`
}

type astSourceFile struct {
	Modules []*astModule `parser:"@@*"`
}
type astModule struct {
	Name  string      `parser:"'module' @Ident"`
	Decls []*astDecls `parser:"'{' @@* '}'"`
}
type astDecls struct {
	Type *astDeclType   `parser:"@@"`
	Func *astDeclFunc   `parser:"| @@"`
	Impt *astDeclImport `parser:"| @@"`
}
type astDeclType struct {
	Description string   `parser:"@Comment*"`
	Name        string   `parser:"'type' @Ident"`
	Generics    []string `parser:"('<' @Ident (',' @Ident)* '>')?"`
	Type        *astType `parser:"@@"`
}
type astDeclFunc struct {
	Description string            `parser:"@Comment*"`
	Name        string            `parser:"'fn' @Ident"`
	Type        *astFuncSignature `parser:"@@"`
}
type astDeclImport struct {
	Name string `parser:"'import' @Ident"`
}
type astFuncSignature struct {
	Input  []*astField `parser:"'(' (@@ (',' @@)*)? ')'"`
	Output []*astField `parser:"('(' (@@ (',' @@)*)? ')')?"`
}

type astType struct {
	Paren *astType `parser:"'(' @@ ')'"`

	Struct *astTypeStruct `parser:"| @@"`
	Enum   *astTypeEnum   `parser:"| @@"`
	Array  *astTypeArray  `parser:"| @@"`
	Slice  *astTypeSlice  `parser:"| @@"`
	Func   *astTypeFunc   `parser:"| @@"`

	Ident *astTypeIdent `parser:"| @@"`
}

type astTypeIdent struct {
	Name     string     `parser:"@Ident"`
	Generics []*astType `parser:"('<' @@ (',' @@)* '>')?"`
}
type astTypeStruct struct {
	Fields []*astField `parser:"'struct' '{' @@* '}'"`
}
type astTypeEnum struct {
	Tag    string   `parser:"'enum' @('u8'|'u16'|'u32'|'u64'|'i8'|'i16'|'i32'|'i64'|'usize')"`
	Fields []string `parser:"'{' @Ident* '}'"`
}
type astTypeArray struct {
	Count int      `parser:"'[' @Int ']'"`
	Type  *astType `parser:"@@"`
}
type astTypeSlice struct {
	Type *astType `parser:"'[' ']' @@"`
}
type astTypeFunc struct {
	Signature astFuncSignature `parser:"'fn' @@"`
}
