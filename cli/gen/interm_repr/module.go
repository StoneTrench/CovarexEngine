package interm_repr

import "github.com/StoneTrench/CovarexEngine/cli/gen/types"

/*
These are the types that the template will process to create the binding sourcecode in the target language.

Assume that types are all packed (e.g.: no padding in struct).
*/

type Module struct {
	Name  string
	Types []Name
	Guest []FuncDecl
	Host []FuncDecl
}
type FuncDecl struct {
	Module *Module
	Name   string // name of the wasm function to call

	Input          []Name
	Output         []Name
	OutputAsStruct *types.Type
	AbiMode        AbiMode

	WriteBuffer Name
	ReadBuffer  Name

	Block []Instr
}
type AbiMode string

const (
	AbiMode_ReadWrite AbiMode = "read_write"
	AbiMode_Read      AbiMode = "read"
	AbiMode_Write     AbiMode = "write"
	AbiMode_Void      AbiMode = "void"
)
