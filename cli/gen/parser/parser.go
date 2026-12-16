// Package parser implements the parsing of .abi WASM interface files.
package parser

import (
	"fmt"
	"os"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

var LEXER = lexer.MustSimple([]lexer.SimpleRule{
	{Name: "Comment", Pattern: `//[^\n]*`},
	{Name: "Ident", Pattern: `[a-zA-Z_][a-zA-Z0-9_\-]*`},
	{Name: "Punct", Pattern: `[{}()\[\],*<>]`},
	{Name: "Whitespace", Pattern: `[ \t\r\n;]+`},
	{Name: "Int", Pattern: `[0-9][0-9]*`},
})
var PARSER = participle.MustBuild[astSourceFile](
	participle.Lexer(LEXER),
	participle.Elide("Comment", "Whitespace"),
)

func ParseSource(name string) ([]Module, error) {
	bits, err := os.ReadFile(name)
	if err != nil {
		return nil, fmt.Errorf("failed to parse file: %w", err)
	}
	return parse_bytes(name, bits)
}
func parse_bytes(name string, bits []byte) ([]Module, error) {
	src, err := PARSER.ParseBytes(name, bits)
	if err != nil {
		return nil, fmt.Errorf("failed to parse file: %w", err)
	}
	return convert_sourceFile(src)
}
