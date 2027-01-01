// Command gen writes the pages of the reference from hail (D7). It installs
// the hail of recordings/hail-version, with every applet, and writes these
// pages under src/content/docs/reference/:
//
//   - options.md, from hail --help
//   - builtins.md, from compgen -b and help
//   - styles.md, from hail --list-styles
//   - applets/index.md, and a page for each applet, from
//     applets/manifest.yaml of that version of hail and from
//     hail --applet=NAME --help and --version. The categories and the
//     examples come from applets.yaml beside this file, and hail runs the
//     examples
//
// It also writes src/data/applets.json, which the menu and the directive
// ::applets read.
//
// The pages are generated. Do not edit them: change hail, or this command,
// and run it again in the repository root:
//
//	go run ./cmd/gen
//
// Each command runs with a time limit, a cap on its output, and an
// environment of its own, so that the pages are the same on every machine.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/goccy/go-yaml"
)

// module is the module path of hail.
const module = "github.com/xo/hail"

// The limits of each command that the generator runs.
const (
	runTimeout = 10 * time.Second
	outputCap  = 1 << 20
)

func main() {
	versionFile := flag.String("version-file", filepath.Join("recordings", "hail-version"), "the file that holds the version of hail")
	out := flag.String("out", filepath.Join("src", "content", "docs", "reference"), "the directory of the pages of the reference")
	data := flag.String("data", filepath.Join("src", "data", "applets.json"), "the file that lists the applets")
	flag.Parse()
	if err := run(context.Background(), *versionFile, *out, *data); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// run writes every page of the reference.
func run(ctx context.Context, versionFile, out, dataFile string) error {
	buf, err := os.ReadFile(versionFile)
	if err != nil {
		return fmt.Errorf("reading the version of hail: %w", err)
	}
	version := strings.TrimSpace(string(buf))
	if version == "" {
		return fmt.Errorf("%s is empty", versionFile)
	}
	bin, err := install(ctx, version)
	if err != nil {
		return err
	}
	dir, err := moduleDir(ctx, version)
	if err != nil {
		return err
	}
	h := &hail{bin: bin, version: version}
	if h.home, err = os.MkdirTemp("", "hail-site-gen-"); err != nil {
		return fmt.Errorf("making the home directory: %w", err)
	}
	defer os.RemoveAll(h.home)
	pages := map[string]string{}
	if pages["options.md"], err = h.optionsPage(ctx); err != nil {
		return err
	}
	if pages["builtins.md"], err = h.builtinsPage(ctx); err != nil {
		return err
	}
	if pages["styles.md"], err = h.stylesPage(ctx); err != nil {
		return err
	}
	rows, err := readManifest(filepath.Join(dir, "applets", "manifest.yaml"))
	if err != nil {
		return err
	}
	applets, err := h.applets(ctx, rows)
	if err != nil {
		return err
	}
	list, err := readCategories()
	if err != nil {
		return err
	}
	if err := place(applets, list); err != nil {
		return err
	}
	for i, a := range applets {
		if !a.runs {
			continue
		}
		if applets[i].Output, err = h.example(ctx, a.Example); err != nil {
			return fmt.Errorf("the example of %s: %w", a.Name, err)
		}
	}
	data := dataOf(version, applets, list)
	pages[filepath.Join("applets", "index.md")] = appletsIndex(data, len(applets))
	for _, a := range applets {
		pages[filepath.Join("applets", a.Slug+".md")] = appletPage(data, dir, a)
	}
	buf, err = json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("writing the list of the applets: %w", err)
	}
	if err := os.WriteFile(dataFile, append(buf, '\n'), 0o644); err != nil {
		return fmt.Errorf("writing the list of the applets: %w", err)
	}
	if err := os.RemoveAll(out); err != nil {
		return fmt.Errorf("removing %s: %w", out, err)
	}
	for name, text := range pages {
		path := filepath.Join(out, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return fmt.Errorf("making the directory of %s: %w", path, err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			return fmt.Errorf("writing %s: %w", path, err)
		}
	}
	fmt.Printf("wrote %d pages of the reference of hail %s, with %d applets\n", len(pages), version, len(applets))
	return nil
}

// install installs hail version with every applet into the cache of the
// site, once, and returns the path of the binary. scripts/record.sh uses the
// same folder.
func install(ctx context.Context, version string) (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("finding the cache directory: %w", err)
	}
	dir := filepath.Join(cache, "hail-site", "hail", version)
	bin := filepath.Join(dir, "hail")
	if _, err := os.Stat(bin); err == nil {
		return bin, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("making %s: %w", dir, err)
	}
	cmd := exec.CommandContext(ctx, "go", "install", module+"@"+version)
	cmd.Env = append(os.Environ(), "GOBIN="+dir, "CGO_ENABLED=0", "GOWORK=off")
	if buf, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("installing hail %s: %w: %s", version, err, buf)
	}
	return bin, nil
}

// moduleDir returns the folder of the source of hail version in the module
// cache.
func moduleDir(ctx context.Context, version string) (string, error) {
	cmd := exec.CommandContext(ctx, "go", "mod", "download", "-json", module+"@"+version)
	cmd.Env = append(os.Environ(), "GOWORK=off")
	buf, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("downloading hail %s: %w", version, err)
	}
	var info struct{ Dir string }
	if err := json.Unmarshal(buf, &info); err != nil || info.Dir == "" {
		return "", fmt.Errorf("reading the folder of hail %s: %v", version, err)
	}
	return info.Dir, nil
}

// hail runs one installed hail.
type hail struct {
	bin, version, home string
}

// run runs hail with args, and returns its standard output. stdin is its
// standard input.
func (h *hail) run(ctx context.Context, stdin string, args ...string) (string, error) {
	return h.exec(ctx, h.home, []string{"PATH=/usr/bin:/bin", "COLUMNS=100"}, stdin, args...)
}

// exec runs hail with args in the folder dir, with the variables of env and
// a few of its own.
func (h *hail) exec(ctx context.Context, dir string, env []string, stdin string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, runTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, h.bin, args...)
	cmd.Dir = dir
	cmd.Env = append([]string{
		"HOME=" + h.home,
		"XDG_CONFIG_HOME=" + filepath.Join(h.home, ".config"),
		"LANG=C.UTF-8",
		"TERM=dumb",
		"NO_COLOR=1",
	}, env...)
	cmd.Stdin = strings.NewReader(stdin)
	out := &capped{limit: outputCap}
	var errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = out, &errOut
	err := cmd.Run()
	if out.over {
		return "", fmt.Errorf("hail %s wrote more than %d bytes", strings.Join(args, " "), outputCap)
	}
	if err != nil {
		return "", fmt.Errorf("hail %s: %w: %s", strings.Join(args, " "), err, tail(errOut.String(), 300))
	}
	return out.String(), nil
}

// capped is a buffer that keeps at most limit bytes.
type capped struct {
	bytes.Buffer
	limit int
	over  bool
}

// Write satisfies io.Writer.
func (c *capped) Write(p []byte) (int, error) {
	if c.Len()+len(p) > c.limit {
		c.over = true
		return 0, errors.New("too much output")
	}
	return c.Buffer.Write(p)
}

// header returns the front matter of a page and the note that it is
// generated.
func header(title, description string) string {
	return fmt.Sprintf("---\ntitle: %s\ndescription: %s\n---\n\n"+
		"<!-- Generated by cmd/gen from hail. Do not edit. -->\n\n",
		yamlString(title), yamlString(description))
}

// yamlString quotes s for the front matter.
func yamlString(s string) string {
	buf, _ := json.Marshal(s)
	return string(buf)
}

// textBlock returns s in a fenced code block of plain text.
func textBlock(s string) string {
	return "```text\n" + strings.TrimRight(s, "\n") + "\n```\n"
}

// optionsPage returns the page of the options of hail.
func (h *hail) optionsPage(ctx context.Context) (string, error) {
	help, err := h.run(ctx, "", "--help")
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(header("Command line options", "The options of the hail command, as hail --help prints them. hail takes the command line of bash 5.3."))
	fmt.Fprintf(&b, "hail takes the command line of bash 5.3, with two options of its own, `--list-styles` and `--preview-style`. "+
		"This is what `hail --help` prints in hail `%s`.\n\n", h.version)
	b.WriteString(textBlock(help))
	b.WriteString("\nAn option of `set -o` takes `-o NAME` to turn it on and `+o NAME` to turn it off. " +
		"An option of `shopt` takes `-O NAME` and `+O NAME`. " +
		"The [builtins](/reference/builtins/) page lists the commands that hail runs itself.\n")
	return b.String(), nil
}

// builtinsPage returns the page of the builtins of hail.
func (h *hail) builtinsPage(ctx context.Context) (string, error) {
	list, err := h.run(ctx, "", "-c", "compgen -b")
	if err != nil {
		return "", err
	}
	names := strings.Fields(list)
	slices.Sort(names)
	names = slices.Compact(names)
	var b strings.Builder
	b.WriteString(header("Builtins", "Every builtin command of hail, with the text that help prints for it."))
	fmt.Fprintf(&b, "hail has the %d builtins of bash 5.3. This page holds the text that `help NAME` prints for each, in hail `%s`. "+
		"The texts of `help` in GNU bash are under the GPL, so hail gives a short text of its own for each builtin.\n\n", len(names), h.version)
	b.WriteString("hail also has the builtin `z`, which bash does not have. It goes to a directory that you use often, and is off by default. " +
		"Read [Jump to a directory with z](/guides/z/).\n\n")
	b.WriteString("| Builtin | What it does |\n| --- | --- |\n")
	texts := make(map[string]string, len(names))
	for _, name := range names {
		short, err := h.run(ctx, "", "-c", `help -d -- "$1"`, "hail", name)
		if err != nil {
			return "", err
		}
		_, desc, _ := strings.Cut(strings.TrimSpace(short), " - ")
		fmt.Fprintf(&b, "| [`%s`](#%s) | %s |\n", cell(name), anchor(name), cell(desc))
		if texts[name], err = h.run(ctx, "", "-c", `help -- "$1"`, "hail", name); err != nil {
			return "", err
		}
	}
	for _, name := range names {
		// The Markdown of the site has no syntax for the id of a heading. A
		// heading of a name such as alias gets the id alias. The names ., :
		// and [ give no id, so their headings are HTML, with the id of anchor.
		if a := anchor(name); a == name {
			fmt.Fprintf(&b, "\n## %s\n\n%s", name, textBlock(texts[name]))
		} else {
			fmt.Fprintf(&b, "\n<h2 id=%q><code>%s</code></h2>\n\n%s", a, html.EscapeString(name), textBlock(texts[name]))
		}
	}
	return b.String(), nil
}

// stylesPage returns the page of the styles of the colors.
func (h *hail) stylesPage(ctx context.Context) (string, error) {
	list, err := h.run(ctx, "", "--list-styles")
	if err != nil {
		return "", err
	}
	names := strings.Fields(list)
	var b strings.Builder
	b.WriteString(header("Styles", fmt.Sprintf("The %d styles that hail can color a line with, as hail --list-styles lists them.", len(names))))
	fmt.Fprintf(&b, "hail bundles the %d styles of transit. The default is `onedark`. "+
		"To see a style before you choose it, run `hail --preview-style NAME`. "+
		"The [styles guide](/guides/styles/) says how to choose one in `config.yaml`.\n\n", len(names))
	for _, name := range names {
		fmt.Fprintf(&b, "- `%s`\n", name)
	}
	return b.String(), nil
}

// row is one row of the list applets of applets/manifest.yaml.
type row struct {
	Name      string `yaml:"name"`
	Tier      string `yaml:"tier"`
	Reference string `yaml:"reference"`
	Package   string `yaml:"package"`
	Job       string `yaml:"job"`
	Spec      string `yaml:"spec"`
	Reason    string `yaml:"reason"`
	Browser   *bool  `yaml:"browser"`
	Windows   bool   `yaml:"windows"`
}

// readManifest reads the rows of the applets of hail.
func readManifest(file string) ([]row, error) {
	buf, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("reading the manifest of hail: %w", err)
	}
	var m struct {
		Applets []row `yaml:"applets"`
	}
	if err := yaml.Unmarshal(buf, &m); err != nil {
		return nil, fmt.Errorf("parsing the manifest of hail: %w", err)
	}
	return m.Applets, nil
}

// applet is what the reference shows of one applet.
type applet struct {
	Name, Slug string
	// Usage is what the applet does, from the first line of its help.
	Usage string
	// Help is the text of --help.
	Help string
	// Follows is the second line of --version, such as "It follows GNU
	// coreutils 9.12.".
	Follows string
	// Job is the field job of the manifest: "always", "stdin" or "".
	Job string
	// NoBrowser is true when the build for a browser does not have the applet.
	NoBrowser bool
	// Windows is true when only hail on Windows has the applet.
	Windows bool
	// Category is the slug of its category, Example a command line, and
	// Output what it writes when runs is true.
	Category, Example, Output string
	runs                      bool
	// Note is a text in Markdown that follows the first line, and More holds
	// sections that stand before the help.
	Note, More string
}

// applets returns the applets of the manifest that hail holds, in the order
// of their names.
func (h *hail) applets(ctx context.Context, rows []row) ([]applet, error) {
	var out []applet
	seen := map[string]bool{}
	for _, r := range rows {
		if r.Package == "" {
			continue
		}
		// An applet whose reference takes no --help, such as chattr, fails,
		// and its page says that it has no help.
		help, err := h.run(ctx, "", "--applet="+r.Name, "--help")
		if err != nil {
			help = ""
		}
		ver, err := h.run(ctx, "", "--applet="+r.Name, "--version")
		if err != nil {
			ver = ""
		}
		usage := ""
		if first, _, _ := strings.Cut(help, "\n"); strings.HasPrefix(first, r.Name+" ") {
			usage = strings.TrimSpace(strings.TrimPrefix(first, r.Name))
		}
		_, follows, _ := strings.Cut(strings.TrimSpace(ver), "\n")
		// The text goes on to the first line that ends a sentence.
		var text []string
		for line := range strings.Lines(follows) {
			line = strings.TrimSpace(line)
			text = append(text, line)
			if line == "" || strings.HasSuffix(line, ".") {
				break
			}
		}
		follows = strings.TrimSpace(strings.Join(text, " "))
		slug := slugOf(r.Name)
		if seen[slug] {
			return nil, fmt.Errorf("two applets have the page %s", slug)
		}
		seen[slug] = true
		out = append(out, applet{
			Name: r.Name,
			Slug: slug,
			// The page puts the text in a sentence of its own.
			Usage:   strings.TrimSuffix(usage, "."),
			Help:    help,
			Follows: strings.TrimSpace(follows),
			Job:     r.Job,

			NoBrowser: r.Browser != nil && !*r.Browser,
			Windows:   r.Windows,
		})
	}
	slices.SortFunc(out, func(a, b applet) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

// slugRE matches what a page name of an applet cannot hold.
var slugRE = regexp.MustCompile(`[^a-z0-9]+`)

// slugOf returns the name of the page of an applet: its name, or a word for
// a name that is not a word, such as [.
func slugOf(name string) string {
	switch name {
	case "[":
		return "bracket"
	}
	return strings.Trim(slugRE.ReplaceAllString(strings.ToLower(name), "-"), "-")
}

// jobText says how an interactive shell runs an applet.
func jobText(job string) string {
	if job == "stdin" {
		return "as a job when it reads the terminal"
	}
	return "as a job of its own"
}

// appletsIndex returns the page that lists the applets.
func appletsIndex(data appletData, count int) string {
	var b strings.Builder
	b.WriteString(header("Applets", fmt.Sprintf("The %d commands inside hail, from ls, sed and awk to Perl, Python, tmux and ssh, with a page for each one.", count)))
	fmt.Fprintf(&b, "hail `%s` holds %d applets. An applet is a command, such as `ls`, `ssh` or `python3`, that is inside the hail binary. "+
		"hail runs it when `PATH` has no program of its name. The [applets guide](/guides/applets/) says how to run and link them.\n", data.Version, count)
	for _, c := range data.Categories {
		fmt.Fprintf(&b, "\n## %s\n\n::applets{category=%q}\n", c.Title, c.Slug)
	}
	return b.String()
}

// appletPage returns the page of one applet. src is the folder of the source
// of hail.
func appletPage(data appletData, src string, a applet) string {
	var b strings.Builder
	b.WriteString(header(a.Name, fmt.Sprintf("%s in hail, a bash shell in pure Go: %s. With an example, its flags and how to run it.", a.Name, a.Usage)))
	fmt.Fprintf(&b, "`%s` is an applet of hail, a command inside the hail binary: %s.", a.Name, a.Usage)
	if a.Follows != "" {
		fmt.Fprintf(&b, " %s", a.Follows)
	}
	if a.Note != "" {
		fmt.Fprintf(&b, "\n\n%s", a.Note)
	}
	fmt.Fprintf(&b, "\n\n## Example\n\n```bash\n%s\n```\n\n", a.Example)
	if a.Output != "" {
		fmt.Fprintf(&b, "It prints:\n\n%s\n", textBlock(a.Output))
	}
	word := shellWord(a.Name)
	b.WriteString("## Run it\n\n")
	fmt.Fprintf(&b, "At the prompt of hail and in a script, type `%s`. hail runs the program on `PATH` when there is one, and the applet when there is none. "+
		"To run the applet in any case, from any shell:\n\n```bash\nhail --applet=%s\n```\n\n", a.Name, word)
	if _, err := os.Stat(filepath.Join(src, "cmd", a.Name, "main.go")); err == nil {
		fmt.Fprintf(&b, "To install it as a program of its own, without the shell:\n\n```bash\ngo install %s/cmd/%s@latest\n```\n\n", module, a.Name)
	}
	if a.Job != "" {
		fmt.Fprintf(&b, "An interactive shell runs it %s, so Ctrl-Z stops it.\n\n", jobText(a.Job))
	}
	if a.Windows {
		b.WriteString("Only hail on Windows has it.\n\n")
	}
	if a.NoBrowser {
		b.WriteString("The build of hail for a browser does not have it.\n\n")
	}
	if a.More != "" {
		fmt.Fprintf(&b, "%s\n\n", a.More)
	}
	b.WriteString("## Help\n\n")
	if a.Help == "" {
		fmt.Fprintf(&b, "`%s` has no `--help`, as the program that it follows has none.\n", a.Name)
	} else {
		fmt.Fprintf(&b, "This is what `%s --help` prints in hail `%s`.\n\n%s", a.Name, data.Version, textBlock(a.Help))
	}
	b.WriteString("\n## Related applets\n\n")
	for _, c := range data.Categories {
		if c.Slug != a.Category {
			continue
		}
		var links []string
		for _, other := range c.Applets {
			if other.Name != a.Name {
				links = append(links, fmt.Sprintf("[`%s`](/reference/applets/%s/)", other.Name, other.Slug))
			}
		}
		fmt.Fprintf(&b, "%s: %s.\n\n", c.Title, strings.Join(links, ", "))
	}
	b.WriteString("[Every applet](/reference/applets/) is on one page.\n")
	return b.String()
}

// shellWord quotes a name for a command line when it needs it, as [ does.
func shellWord(s string) string {
	if regexp.MustCompile(`^[A-Za-z0-9_.+-]+$`).MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// cell returns s for a cell of a Markdown table.
func cell(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "|", `\|`), "\n", " ")
}

// anchor returns the anchor of a section of a builtin, such as [ or .
func anchor(name string) string {
	switch name {
	case ".":
		return "dot"
	case ":":
		return "colon"
	case "[":
		return "bracket"
	}
	return slugOf(name)
}

// tail returns the last n bytes of s.
func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}
