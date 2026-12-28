package main

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"text/template"
)

// Templates are laid out as templates/<lang>/<command>/<path in repo>.
//
// The path in the repository may contain the placeholders YEAR and DAY (the
// day zero-padded to two digits), e.g. templates/go/new/YEAR/go/day-DAY/go.mod.tmpl.
// Files ending in .tmpl are rendered with text/template using [[ and ]] as
// delimiters (so GitHub Actions' ${{ }} needs no escaping) and the suffix is
// dropped. All other files are copied verbatim.
//
// Adding a language means adding templates/<lang>/init and templates/<lang>/new.
//
//go:embed all:templates
var templates embed.FS

const templateSuffix = ".tmpl"

// templateData is available inside .tmpl files.
type templateData struct {
	Year int
	Day  int    // 0 for "init"
	DD   string // zero-padded day, e.g. "05"; empty for "init"
	Lang string
}

type file struct {
	path    string // slash-separated, relative to the repository root
	content []byte
}

func languages() []string {
	entries, err := templates.ReadDir("templates")
	if err != nil {
		return nil
	}
	var langs []string
	for _, e := range entries {
		if e.IsDir() {
			langs = append(langs, e.Name())
		}
	}
	return langs
}

// render returns the files of templates/<lang>/<cmd> with paths and contents
// filled in.
func render(cmd string, opts options) ([]file, error) {
	if !slices.Contains(languages(), opts.lang) {
		return nil, fmt.Errorf("unsupported language %q (available: %s)", opts.lang, strings.Join(languages(), ", "))
	}

	data := templateData{Year: opts.year, Day: opts.day, Lang: opts.lang}
	if opts.day > 0 {
		data.DD = fmt.Sprintf("%02d", opts.day)
	}
	pathReplacer := strings.NewReplacer("YEAR", fmt.Sprint(data.Year), "DAY", data.DD)

	base := path.Join("templates", opts.lang, cmd)
	var files []file
	err := fs.WalkDir(templates, base, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := templates.ReadFile(p)
		if err != nil {
			return err
		}

		rel := strings.TrimPrefix(p, base+"/")
		content := raw
		if strings.HasSuffix(rel, templateSuffix) {
			rel = strings.TrimSuffix(rel, templateSuffix)
			tmpl, err := template.New(p).Delims("[[", "]]").Option("missingkey=error").Parse(string(raw))
			if err != nil {
				return fmt.Errorf("parse template %s: %w", p, err)
			}
			var buf bytes.Buffer
			if err := tmpl.Execute(&buf, data); err != nil {
				return fmt.Errorf("render template %s: %w", p, err)
			}
			content = buf.Bytes()
		}
		files = append(files, file{path: pathReplacer.Replace(rel), content: content})
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("language %q has no templates for %q", opts.lang, cmd)
	}
	return files, err
}

// write creates the files below root. Existing files are skipped if
// skipExisting is set; otherwise nothing is written if any file exists.
func write(root string, files []file, skipExisting bool, out io.Writer) error {
	var existing []string
	for _, f := range files {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(f.path))); err == nil {
			existing = append(existing, f.path)
		}
	}
	if len(existing) > 0 && !skipExisting {
		return fmt.Errorf("refusing to overwrite existing files:\n  %s", strings.Join(existing, "\n  "))
	}

	for _, f := range files {
		if slices.Contains(existing, f.path) {
			_, _ = fmt.Fprintf(out, "skipped %s (already exists)\n", f.path)
			continue
		}
		dst := filepath.Join(root, filepath.FromSlash(f.path))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, f.content, 0o644); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(out, "created %s\n", f.path)
	}
	return nil
}

func initYear(root string, opts options, out io.Writer) error {
	files, err := render("init", opts)
	if err != nil {
		return err
	}
	return write(root, files, true, out)
}

func newDay(root string, opts options, out io.Writer) error {
	files, err := render("new", opts)
	if err != nil {
		return err
	}
	if err := write(root, files, false, out); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(out, "\nNext: paste your puzzle input into the assets of %d day %02d.\n", opts.year, opts.day)
	return nil
}
