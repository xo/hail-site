package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/goccy/go-yaml"
)

// categoriesYAML holds the categories of the applets, and their examples.
//
//go:embed applets.yaml
var categoriesYAML []byte

// category is one group of applets on the site.
type category struct {
	Title string `yaml:"title"`
	Slug  string `yaml:"slug"`
	// Run holds the example of each applet that the generator runs, and Show
	// the example of each applet that it does not run.
	Run  map[string]string `yaml:"run"`
	Show map[string]string `yaml:"show"`
	// About says what an applet does when its help does not say it.
	About map[string]string `yaml:"about"`
	// Note holds what a user of an applet must know, in Markdown.
	Note map[string]string `yaml:"note"`
	// More holds sections in Markdown for an applet that needs a longer
	// text, such as its keys. They stand between "Run it" and "Help".
	More map[string]string `yaml:"more"`
}

// readCategories reads applets.yaml.
func readCategories() ([]category, error) {
	var list []category
	if err := yaml.UnmarshalWithOptions(categoriesYAML, &list, yaml.Strict()); err != nil {
		return nil, fmt.Errorf("parsing cmd/gen/applets.yaml: %w", err)
	}
	return list, nil
}

// place gives each applet its category and its example. It fails when an
// applet has no category or two, and when a category names no applet of hail.
func place(applets []applet, list []category) error {
	index := make(map[string]int, len(applets))
	for i, a := range applets {
		index[a.Name] = i
	}
	var errs []error
	for _, c := range list {
		for _, examples := range []map[string]string{c.Run, c.Show} {
			for name, script := range examples {
				i, ok := index[name]
				switch {
				case !ok:
					errs = append(errs, fmt.Errorf("cmd/gen/applets.yaml: hail has no applet %s", name))
					continue
				case applets[i].Category != "":
					errs = append(errs, fmt.Errorf("cmd/gen/applets.yaml: %s is there twice", name))
				}
				applets[i].Category = c.Slug
				applets[i].Example = script
				_, applets[i].runs = c.Run[name]
				if applets[i].Usage == "" {
					applets[i].Usage = c.About[name]
				}
			}
		}
	}
	for _, c := range list {
		for name, text := range c.Note {
			i, ok := index[name]
			if !ok || applets[i].Category != c.Slug {
				errs = append(errs, fmt.Errorf("cmd/gen/applets.yaml: the note of %s is not in its category", name))
				continue
			}
			applets[i].Note = strings.TrimSpace(text)
		}
		for name, text := range c.More {
			i, ok := index[name]
			if !ok || applets[i].Category != c.Slug {
				errs = append(errs, fmt.Errorf("cmd/gen/applets.yaml: the sections of %s are not in its category", name))
				continue
			}
			applets[i].More = strings.TrimSpace(text)
		}
	}
	for _, a := range applets {
		switch {
		case a.Category == "":
			errs = append(errs, fmt.Errorf("cmd/gen/applets.yaml: %s has no category", a.Name))
		case a.Usage == "":
			errs = append(errs, fmt.Errorf("cmd/gen/applets.yaml: %s has no help, so it needs a line under about", a.Name))
		}
	}
	return errors.Join(errs...)
}

// exampleFiles are the files that each example finds in its folder.
var exampleFiles = map[string]string{
	"fruits.txt":      "apple\nbanana\ncherry\nbanana\n",
	"notes.txt":       "Buy fruit.\n",
	"old.txt":         "one\ntwo\nthree\n",
	"new.txt":         "one\n2\nthree\n",
	"data.csv":        "apple,3\nbanana,5\ncherry,2\n",
	"data.json":       "{\"fruits\": [{\"name\": \"apple\"}, {\"name\": \"banana\"}]}\n",
	"src/main.go":     "package main\n\nfunc main() {}\n",
	"src/lib/util.go": "package lib\n",
}

// example runs script in a new folder with exampleFiles, and returns what it
// writes. Only hail is on PATH, so every other command of the script is an
// applet or a builtin.
func (h *hail) example(ctx context.Context, script string) (string, error) {
	dir, err := os.MkdirTemp(h.home, "example-")
	if err != nil {
		return "", fmt.Errorf("making the folder of an example: %w", err)
	}
	defer os.RemoveAll(dir)
	changed := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for name, text := range exampleFiles {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return "", fmt.Errorf("making the folder of an example: %w", err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			return "", fmt.Errorf("writing a file of an example: %w", err)
		}
		if err := os.Chtimes(path, changed, changed); err != nil {
			return "", fmt.Errorf("setting the time of a file of an example: %w", err)
		}
	}
	bin := filepath.Join(h.home, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		return "", fmt.Errorf("making the folder of hail: %w", err)
	}
	if err := os.Symlink(h.bin, filepath.Join(bin, "hail")); err != nil && !errors.Is(err, os.ErrExist) {
		return "", fmt.Errorf("making the link to hail: %w", err)
	}
	// An applet such as diff ends with another status than 0 and works.
	out, err := h.exec(ctx, dir, []string{"PATH=" + bin, "TZ=UTC", "COLUMNS=80"}, "", "-c", "{ "+script+"\n} 2>&1; :")
	if err != nil {
		return "", err
	}
	if strings.Contains(out, "command not found") || strings.Contains(out, h.home) {
		return "", fmt.Errorf("the example %q wrote %q", script, tail(out, 300))
	}
	return out, nil
}

// appletData is what src/data/applets.json holds, for the menu and for the
// directive ::applets.
type appletData struct {
	Version    string         `json:"version"`
	Categories []categoryData `json:"categories"`
}

type categoryData struct {
	Title   string       `json:"title"`
	Slug    string       `json:"slug"`
	Applets []appletLink `json:"applets"`
}

type appletLink struct {
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	About string `json:"about"`
}

// dataOf returns the applets by category, in the order of applets.yaml.
func dataOf(version string, applets []applet, list []category) appletData {
	data := appletData{Version: version}
	for _, c := range list {
		d := categoryData{Title: c.Title, Slug: c.Slug}
		for _, a := range applets {
			if a.Category == c.Slug {
				d.Applets = append(d.Applets, appletLink{Name: a.Name, Slug: a.Slug, About: a.Usage})
			}
		}
		slices.SortFunc(d.Applets, func(a, b appletLink) int { return strings.Compare(a.Name, b.Name) })
		data.Categories = append(data.Categories, d)
	}
	return data
}
