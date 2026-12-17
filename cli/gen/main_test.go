package main

import "testing"

func Test_cli(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		input   *config
		wantErr bool
	}{
		{
			name: "Test 1",
			input: &config{
				Src:  "parser/testdata/example.abi",
				Lang: "go",
				Out:  "parser/testdata/",
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotErr := cli(tt.input)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("cli() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("cli() succeeded unexpectedly")
			}
		})
	}
}
