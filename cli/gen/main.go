// Package main is the entrypoint for the binding generator cli.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path"

	"github.com/StoneTrench/CovarexEngine/cli/gen/emit"
	"github.com/StoneTrench/CovarexEngine/cli/gen/emit/golang"
	"github.com/StoneTrench/CovarexEngine/cli/gen/parser"
)

type config struct {
	Src  string
	Lang string
	Out  string
}

func parseFlags() *config {
	var (
		src  = flag.String("s", "env.abi", "input `.abi` source file")
		lang = flag.String("l", "go", "target language directory `<target>/<lang>/*.tmpl`")
		out  = flag.String("o", "out", "output directory")
	)
	flag.Parse()

	return &config{
		Src:  *src,
		Lang: *lang,
		Out:  *out,
	}
}

func main() {
	c := parseFlags()

	if err := cli(c); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func cli(input *config) error {
	modules, err := parser.ParseSource(input.Src)
	if err != nil {
		return err
	}

	emitters := []emit.Emitter{}

	switch input.Lang {
	case "go":
		emitters = append(emitters, new(golang.GuestEmitter))
		emitters = append(emitters, new(golang.HostEmitter))
	default:
		return fmt.Errorf("unimplemented language target %q", input.Lang)
	}
	err = emit_modules(modules, emitters, input.Out, input.Lang)
	if err != nil {
		return fmt.Errorf("failed to emit modules for target %q: %w", input.Lang, err)
	}

	return nil
}

func emit_modules(modules []parser.Module, emitters []emit.Emitter, folder, lang string) error {
	err_list := []error{}
	for i := range emitters {
		if err := emitters[i].Emit(path.Join(folder, lang), modules); err != nil {
			err_list = append(err_list, fmt.Errorf("emitter %d failed: %w", i, err))
		}
	}

	return errors.Join(err_list...)
}
