package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
	"text/template"

	"embed"

	"github.com/StoneTrench/CovarexEngine/cli/gen/interm_repr"
	"github.com/StoneTrench/CovarexEngine/cli/gen/naming"
	"github.com/StoneTrench/CovarexEngine/cli/gen/parser"
)

//go:embed target/*/*
var EMBED embed.FS

type Config struct {
	Src  string
	Lang string
	Out  string
}

func parseFlags() *Config {
	var (
		src  = flag.String("s", "env.abi", "input `.abi` source file")
		lang = flag.String("l", "go", "target language directory `<target>/<lang>/*.tmpl`")
		out  = flag.String("o", "out", "output directory")
	)
	flag.Parse()

	return &Config{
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

func cli(input *Config) error {
	funcs := template.FuncMap{
		"ToCamelCase":          naming.ToCamelCase,
		"ToPascalCase":         naming.ToPascalCase,
		"ToSnakeCase":          naming.ToSnakeCase,
		"ToScreamingSnakeCase": naming.ToScreamingSnakeCase,
		"ToKebabCase":          naming.ToKebabCase,
		"ToScreamingKebabCase": naming.ToScreamingKebabCase,
		"ToTrainCase":          naming.ToTrainCase,
		"ToFlatCase":           naming.ToFlatCase,
		"ToScreamingFlatCase":  naming.ToScreamingFlatCase,
	}

	modules, err := parser.ParseSource(input.Src)
	if err != nil {
		return err
	}
	path_tmpl_common, path_tmpl_guest, path_tmpl_host, err := discover_tmpl("target", input.Lang)
	if err != nil {
		return fmt.Errorf("no template avaliable for target %q: %w", input.Lang, err)
	}
	tmpl_guest, tmpl_host, err := make_templates(path_tmpl_common, path_tmpl_guest, path_tmpl_host, funcs)
	if err != nil {
		return fmt.Errorf("failed to parse go templates for target %q: %w", input.Lang, err)
	}
	err = emit_modules(modules, tmpl_guest, tmpl_host, input.Out, input.Lang)
	if err != nil {
		return fmt.Errorf("failed to emit modules for target %q: %w", input.Lang, err)
	}

	return nil
}

func make_templates(path_tmpl_common, path_tmpl_guest, path_tmpl_host string, funcs template.FuncMap) (tmpl_guest, tmpl_host *template.Template, err error) {
	// return nil, nil, nil

	if len(path_tmpl_guest) > 0 {
		tmpl_guest = template.New("GuestTemplate").Funcs(funcs)

		if len(path_tmpl_common) > 0 {
			tmpl_guest, err = tmpl_guest.ParseFS(EMBED, path_tmpl_common)
			if err != nil {
				return nil, nil, err
			}
		}
		tmpl_guest, err = tmpl_guest.ParseFS(EMBED, path_tmpl_guest)
		if err != nil {
			return nil, nil, err
		}
	}
	if len(path_tmpl_host) > 0 {
		tmpl_host = template.New("HostTemplate").Funcs(funcs)

		if len(path_tmpl_common) > 0 {
			tmpl_host, err = tmpl_host.ParseFS(EMBED, path_tmpl_common)
			if err != nil {
				return nil, nil, err
			}
		}
		tmpl_host, err = tmpl_host.ParseFS(EMBED, path_tmpl_host)
		if err != nil {
			return nil, nil, err
		}
	}
	return tmpl_guest, tmpl_host, nil
}
func emit_modules(modules []parser.Module, tmpl_guest, tmpl_host *template.Template, out, lang string) error {
	for _, m := range modules {
		mod, err := interm_repr.BuildModule(m)
		if err != nil {
			return err
		}
		var dest string

		if tmpl_guest != nil {
			dest = path.Join(out, lang, "guest", m.Name)
			err := emit_template(tmpl_guest, false, lang, "main", mod, dest)
			if err != nil {
				return err
			}
		}

		if tmpl_host != nil {
			dest = path.Join(out, lang, "host", m.Name)
			err := emit_template(tmpl_host, true, lang, "main", mod, dest)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
func emit_template(t *template.Template, is_host bool, lang string, name string, mod *interm_repr.Module, dest string) error {
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}

	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, name, mod); err != nil {
		return err
	}

	{
		file, err := os.Create(path.Join(dest, "main."+lang+".debug"))
		if err != nil {
			return err
		}
		defer file.Close()
		io.WriteString(file, mod.StringPadding(0, "  ", is_host))
	}

	{
		file, err := os.Create(path.Join(dest, "main."+lang))
		if err != nil {
			return err
		}
		defer file.Close()
		buf.WriteTo(file)
	}
	return nil
}

func discover_tmpl(templates, lang string) (path_tmpl_common, path_tmpl_guest, path_tmpl_host string, err error) {
	tmplDir := path.Join(templates, lang)
	entries, err := fs.ReadDir(EMBED, tmplDir)
	if err != nil {
		return path_tmpl_common, path_tmpl_guest, path_tmpl_host,
			err
	}

	var tmpl_counter int
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() && strings.HasSuffix(name, ".tmpl") && !strings.HasPrefix(name, ".") {
			switch name {
			case "common.tmpl":
				path_tmpl_common = path.Join(tmplDir, e.Name())
			case "guest.tmpl":
				path_tmpl_guest = path.Join(tmplDir, e.Name())
			case "host.tmpl":
				path_tmpl_host = path.Join(tmplDir, e.Name())
			default:
				return path_tmpl_common, path_tmpl_guest, path_tmpl_host,
					fmt.Errorf("valid names are, in lowercase 'common.tmpl', 'guest.tmpl', 'host.tmpl' ('.' prefix makes a file hidden)")
			}
			tmpl_counter++
		}
		if tmpl_counter == 3 {
			break
		}
	}
	if len(path_tmpl_guest) == 0 && len(path_tmpl_host) == 0 {
		return path_tmpl_common, path_tmpl_guest, path_tmpl_host,
			fmt.Errorf("there has to be a at least a host.tmpl or guest.tmpl")
	}
	if tmpl_counter == 0 {
		return path_tmpl_common, path_tmpl_guest, path_tmpl_host,
			fmt.Errorf("target %q has no .tmpl files", lang)
	}
	return path_tmpl_common, path_tmpl_guest, path_tmpl_host,
		nil
}
