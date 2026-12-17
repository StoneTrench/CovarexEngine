package main

import (
	"errors"
	"flag"
	"go/build"
	"os"
	"path/filepath"
	"strings"

	"github.com/princjef/gomarkdoc"
	"github.com/princjef/gomarkdoc/lang"
	"github.com/princjef/gomarkdoc/logger"
	"golang.org/x/tools/go/packages"
)

type config struct {
	Src string
	Out string
}

func parseFlags() *config {
	src := flag.String("src", "./engine/...", "Source packages")
	out := flag.String("out", "./CovarexEngine.wiki", "Output directory")
	flag.Parse()

	return &config{
		Src: *src,
		Out: *out,
	}
}

func main() {
	c := parseFlags()

	err := generate(c)
	if err != nil {
		panic(err)
	}
}

func generate(c *config) error {
	pkgs, err := packages.Load(&packages.Config{
		Mode: packages.NeedName |
			packages.NeedFiles |
			packages.NeedCompiledGoFiles |
			packages.NeedImports |
			packages.NeedTypes |
			packages.NeedSyntax | packages.NeedModule,
	}, c.Src)
	if err != nil {
		return err
	}

	renderer, err := gomarkdoc.NewRenderer()
	if err != nil {
		return err
	}

	log := logger.New(logger.DebugLevel)

	err_list := []error{}
	for _, pkg := range pkgs {
		if len(pkg.Errors) != 0 {
			for i := range pkg.Errors {
				err_list = append(err_list, &pkg.Errors[i])
			}
			continue
		}

		buildPkg, err := build.ImportDir(pkg.Dir, build.ImportComment)
		if err != nil {
			err_list = append(err_list, err)
			continue
		}

		docPkg, err := lang.NewPackageFromBuild(log, buildPkg)
		if err != nil {
			err_list = append(err_list, err)
			continue
		}

		markdown, err := renderer.Package(docPkg)
		if err != nil {
			err_list = append(err_list, err)
			continue
		}

		relative := strings.TrimPrefix(pkg.PkgPath, pkg.Module.Path)
		target := filepath.Join(c.Out, filepath.FromSlash(relative)+".md")

		err = os.MkdirAll(filepath.Dir(target), 0755)
		if err != nil {
			err_list = append(err_list, err)
			continue
		}
		err = os.WriteFile(target, []byte(markdown), 0644)
		if err != nil {
			err_list = append(err_list, err)
			continue
		}

		log.Info("Generated:", target)
	}
	return errors.Join(err_list...)
}
