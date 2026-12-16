package parser

import (
	. "github.com/StoneTrench/CovarexEngine/cli/gen/types"
)

type Module struct {
	Name  string
	Types []TypeDecl
	Funcs []FuncDecl
}

type FuncDecl struct {
	Description string
	Name        string
	Inputs      []TypeField
	Outputs     []TypeField
}

type TypeDecl struct {
	Description string
	Name        string
	Type        *Type
}
