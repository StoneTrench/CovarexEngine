package parser

import (
	"fmt"
	"testing"
)

func Test_ParseSource(t *testing.T) {
	modules, err := ParseSource("testdata/example.abi")
	if err != nil {
		t.Fatalf("ParseSource() failed: %v", err)
	}

	if len(modules) == 0 {
		t.Fatal("ParseSource() returned no modules")
	}

	fmt.Printf("modules: %v\n", modules)
}
