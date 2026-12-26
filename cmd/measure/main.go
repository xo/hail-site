// Command measure writes the sizes and the start times of the page
// project/comparison: hail beside bash, BusyBox, toybox, brush, uutils, turtle
// and u-root. scripts/measure.sh builds the programs and then runs it.
//
// The tables stand on the page between the comments of blockRE. The first line
// of the sizes names the version of hail, and a test of internal/repo makes sure
// that it is the version of recordings/hail-version.
package main

import (
	"bytes"
	"context"
	"debug/elf"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"
)

// runTimeout is the time limit of one run of a program.
const runTimeout = 10 * time.Second

// libDirs are the folders where the dynamic linker of Linux looks for a
// shared library.
var libDirs = []string{"/usr/lib", "/usr/lib64", "/lib", "/lib64", "/usr/lib/x86_64-linux-gnu", "/lib/x86_64-linux-gnu"}

// interpreters are the applets whose programs are not in the first row of the
// sizes, because most of an interpreter is in a folder of its own.
var interpreters = []string{"perl", "python", "python3"}

func main() {
	bin := flag.String("bin", "", "the folder of the programs that scripts/measure.sh built")
	version := flag.String("version", "", "the version of hail in that folder")
	source := flag.String("source", "", "the source of that hail")
	page := flag.String("page", filepath.Join("src", "content", "docs", "project", "comparison.md"), "the page that gets the tables")
	projects := flag.String("projects", filepath.Join("src", "data", "projects.json"), "the file with the commands of the projects")
	runs := flag.Int("runs", 1000, "how many times each program starts")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, *bin, *version, *source, *page, *projects, *runs); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// row is one line of the tables: a program, or a set of them.
type row struct {
	// what is the text of the first cell, in Markdown.
	what string
	// commands is how many commands it holds.
	commands int
	// files are the files that count for the size.
	files []string
	// start is the command line that runs its true, or nil when the table of
	// the start times has no line for it.
	start []string
	// size and stripped are the sums of the files, and of the files without
	// their symbols.
	size, stripped int64
	// best is the shortest time of a start.
	best time.Duration
}

// run measures the programs in the folder bin, and writes the tables into page.
func run(ctx context.Context, bin, version, source, page, projects string, runs int) error {
	if bin == "" || version == "" || source == "" || runs < 1 {
		return errors.New("use scripts/measure.sh, which gives -bin, -version and -source")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		return fmt.Errorf("finding %s: %w", bin, err)
	}
	tmp, err := os.MkdirTemp("", "hail-site-measure-")
	if err != nil {
		return fmt.Errorf("making a folder: %w", err)
	}
	defer os.RemoveAll(tmp)
	counts, err := readCounts(projects)
	if err != nil {
		return err
	}
	rows, err := rowsOf(ctx, bin, source, tmp, counts)
	if err != nil {
		return err
	}
	for i := range rows {
		if rows[i].size, rows[i].stripped, err = sizes(ctx, rows[i].files, filepath.Join(tmp, "stripped")); err != nil {
			return err
		}
	}
	if err := measureStarts(ctx, rows, runs); err != nil {
		return err
	}
	buf, err := os.ReadFile(page)
	if err != nil {
		return fmt.Errorf("reading the page: %w", err)
	}
	text, err := replaceBlock(string(buf), "sizes", sizeTable(rows, version, time.Now()))
	if err != nil {
		return err
	}
	if text, err = replaceBlock(text, "starts", startTable(rows, processor(), busy(), runs)); err != nil {
		return err
	}
	if err := os.WriteFile(page, []byte(text), 0o644); err != nil {
		return fmt.Errorf("writing the page: %w", err)
	}
	fmt.Println("wrote", page)
	return nil
}

// project is what projects.json says about the commands of a project.
type project struct {
	ID       string   `json:"id"`
	Commands []string `json:"commands"`
	Optional []string `json:"optional"`
}

// readCounts returns the projects of the file path, by their ID.
func readCounts(path string) (map[string]project, error) {
	buf, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading the projects: %w", err)
	}
	var file struct {
		Projects []project `json:"projects"`
	}
	if err := json.Unmarshal(buf, &file); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	m := make(map[string]project, len(file.Projects))
	for _, p := range file.Projects {
		m[p.ID] = p
	}
	return m, nil
}

// rowsOf returns the rows of the tables. It makes the links to the programs
// that hold many commands in the folder tmp.
func rowsOf(ctx context.Context, bin, source, tmp string, counts map[string]project) ([]row, error) {
	list, err := output(ctx, filepath.Join(bin, "hail"), "--list-applets")
	if err != nil {
		return nil, err
	}
	system, commands := systemFiles(strings.Fields(list))
	rows := []row{{
		what:     "bash, the programs of the system that the applets of hail follow, and their shared libraries",
		commands: commands,
		files:    system,
		start:    []string{"/usr/bin/true"},
	}}
	for _, p := range []struct{ what, file, id string }{
		{"BusyBox", "busybox", "busybox"},
		{"toybox", "toybox", "toybox"},
		{"brush with the commands of uutils", "brush", "brush"},
		{"uutils, one program for every command", "uutils", "uutils"},
		{"turtle, as `turtlebox`", "turtlebox", "turtle"},
		{"u-root, the commands of `cmds/core` in one program", "uroot", "uroot"},
	} {
		c, ok := counts[p.id]
		if !ok {
			return nil, fmt.Errorf("the projects do not have %s", p.id)
		}
		r := row{what: p.what, commands: len(c.Commands), files: []string{filepath.Join(bin, p.file)}}
		if p.id == "brush" {
			r.commands += len(c.Optional)
			r.start = []string{r.files[0], "--invoke-bundled", "true"}
		} else if r.start, err = link(tmp, r.files[0]); err != nil {
			return nil, err
		}
		rows = append(rows, r)
	}
	for _, p := range []struct {
		what, file string
		start      bool
	}{
		{"hail, every applet", "hail", true},
		{"hail, without Perl and Python", "hail-small", true},
		{"hail, no applets, the shell alone", "hail-shell", false},
		{"hail, built with TinyGo", "hail-tinygo", true},
	} {
		r := row{what: p.what, files: []string{filepath.Join(bin, p.file)}}
		list, err := output(ctx, r.files[0], "--list-applets")
		if err != nil {
			return nil, err
		}
		r.commands = len(strings.Fields(list))
		if p.file == "hail-tinygo" {
			// A build by TinyGo lists each command that it leaves out, and
			// the source has a file for each of them.
			out, err := filepath.Glob(filepath.Join(source, "applets", "all", "*_tinygo.go"))
			if err != nil || len(out) == 0 {
				return nil, fmt.Errorf("the source of hail in %s names no command that TinyGo leaves out: %w", source, err)
			}
			r.commands -= len(out)
		}
		if p.start {
			if r.start, err = link(tmp, r.files[0]); err != nil {
				return nil, err
			}
		}
		rows = append(rows, r)
	}
	return rows, nil
}

// link makes a link named true to the program path, in a folder of its own
// under dir, and returns the command line that runs it.
func link(dir, path string) ([]string, error) {
	dir = filepath.Join(dir, filepath.Base(path))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("making %s: %w", dir, err)
	}
	// The program of u-root takes its name from the link that leads to it, so
	// no other link can stand between the two.
	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, fmt.Errorf("finding a program: %w", err)
	}
	name := filepath.Join(dir, "true")
	if err := os.Symlink(path, name); err != nil {
		return nil, fmt.Errorf("making a link to %s: %w", path, err)
	}
	return []string{name}, nil
}

// output runs a program and returns its standard output.
func output(ctx context.Context, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, runTimeout)
	defer cancel()
	var errOut bytes.Buffer
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stderr = &errOut
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("running %s: %w: %s", name, err, errOut.String())
	}
	return string(out), nil
}

// systemFiles returns bash, the programs of /usr/bin with the names of applets,
// and the shared libraries of all of them, each file once. It also returns how
// many of the names have a program.
func systemFiles(applets []string) ([]string, int) {
	var files fileSet
	commands := 0
	files.add("/usr/bin/bash")
	for _, name := range applets {
		if slices.Contains(interpreters, name) {
			continue
		}
		path := filepath.Join("/usr/bin", name)
		if fi, err := os.Stat(path); err != nil || !fi.Mode().IsRegular() {
			continue
		}
		commands++
		files.add(path)
	}
	// The list grows while the loop adds the libraries of the libraries.
	for i := 0; i < len(files.paths); i++ {
		for _, lib := range needed(files.paths[i]) {
			files.add(lib)
		}
	}
	return files.paths, commands
}

// fileSet is a list of files, each there once by its device and inode.
type fileSet struct {
	paths []string
	seen  map[[2]uint64]bool
}

// add adds the file path, after its links, when it exists and is new.
func (s *fileSet) add(path string) {
	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		return
	}
	var st syscall.Stat_t
	if err := syscall.Stat(path, &st); err != nil {
		return
	}
	key := [2]uint64{uint64(st.Dev), st.Ino}
	if s.seen == nil {
		s.seen = make(map[[2]uint64]bool)
	}
	if !s.seen[key] {
		s.seen[key] = true
		s.paths = append(s.paths, path)
	}
}

// needed returns the shared libraries and the dynamic linker that the file path
// names. A file that is not ELF, such as a script, needs none.
func needed(path string) []string {
	f, err := elf.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var libs []string
	if s := f.Section(".interp"); s != nil {
		if buf, err := s.Data(); err == nil {
			libs = append(libs, string(bytes.TrimRight(buf, "\x00")))
		}
	}
	names, err := f.ImportedLibraries()
	if err != nil {
		return libs
	}
	for _, name := range names {
		for _, dir := range libDirs {
			lib := filepath.Join(dir, name)
			if _, err := os.Stat(lib); err == nil {
				libs = append(libs, lib)
				break
			}
		}
	}
	return libs
}

// sizes returns the sum of the sizes of files, and the sum without symbols. It
// writes the copy of each file without symbols to tmp.
func sizes(ctx context.Context, files []string, tmp string) (size, stripped int64, err error) {
	for _, path := range files {
		fi, err := os.Stat(path)
		if err != nil {
			return 0, 0, fmt.Errorf("measuring a program: %w", err)
		}
		size += fi.Size()
		n := fi.Size()
		if f, err := elf.Open(path); err == nil {
			f.Close()
			if _, err := output(ctx, "strip", "-o", tmp, path); err != nil {
				return 0, 0, err
			}
			if fi, err = os.Stat(tmp); err != nil {
				return 0, 0, fmt.Errorf("measuring a copy without symbols: %w", err)
			}
			n = fi.Size()
		}
		stripped += n
	}
	return size, stripped, nil
}

// measureStarts runs the true of each row, and keeps the shortest time. It goes
// through the rows in turn, so that a load of the host meets all of them.
func measureStarts(ctx context.Context, rows []row, runs int) error {
	for range runs {
		for i := range rows {
			r := &rows[i]
			if r.start == nil {
				continue
			}
			d, err := startTime(ctx, r.start)
			if err != nil {
				return err
			}
			if r.best == 0 || d < r.best {
				r.best = d
			}
		}
	}
	return nil
}

// startTime returns the time that one run of args takes.
func startTime(ctx context.Context, args []string) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, runTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	start := time.Now()
	if err := cmd.Run(); err != nil {
		return 0, fmt.Errorf("running %s: %w", strings.Join(args, " "), err)
	}
	return time.Since(start), nil
}

// sizeTable returns the table of the sizes.
func sizeTable(rows []row, version string, day time.Time) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Measured on %s with hail `%s`, on Linux on amd64. Sizes are in MB of 10^6 bytes.\n\n", day.Format("2006-01-02"), version)
	b.WriteString("| What | Commands | Files | Size | Without symbols |\n| --- | ---: | ---: | ---: | ---: |\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "| %s | %d | %d | %.1f | %.1f |\n", r.what, r.commands, len(r.files), float64(r.size)/1e6, float64(r.stripped)/1e6)
	}
	return b.String()
}

// processor returns the name of the processor of the host.
func processor() string {
	buf, err := os.ReadFile("/proc/cpuinfo")
	if m := regexp.MustCompile(`(?m)^model name\s*:\s*(.+)$`).FindSubmatch(buf); err == nil && m != nil {
		return string(m[1])
	}
	return "an unknown processor"
}

// busy reports whether other programs keep more than half of the processors of
// the host busy, from the load of the last minute.
func busy() bool {
	var load float64
	buf, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return false
	}
	if _, err := fmt.Sscan(string(buf), &load); err != nil {
		return false
	}
	return load > float64(runtime.NumCPU())/2
}

// startTable returns the table of the start times, on the processor cpu. busy
// says that the host was busy.
func startTable(rows []row, cpu string, busy bool, runs int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "The time to run the command `true`, the shortest of %d runs, in milliseconds. The processor is %s.", runs, cpu)
	if busy {
		b.WriteString(" Other programs ran on the host at the same time, so the times are longer than on a quiet host.")
	}
	b.WriteString("\n\n| What | Time |\n| --- | ---: |\n")
	for i, r := range rows {
		if r.start == nil {
			continue
		}
		what := r.what
		if i == 0 {
			what = "GNU coreutils"
		}
		fmt.Fprintf(&b, "| %s | %.1f |\n", what, float64(r.best.Microseconds())/1000)
	}
	return b.String()
}

// blockRE matches a part of the page that this program writes.
var blockRE = regexp.MustCompile(`(?s)(<!-- measure:(\w+)\. Made by scripts/measure\.sh\. Do not edit\. -->\n).*?(<!-- /measure -->)`)

// replaceBlock returns the page text with table in its block name.
func replaceBlock(text, name, table string) (string, error) {
	found := false
	out := blockRE.ReplaceAllStringFunc(text, func(s string) string {
		m := blockRE.FindStringSubmatch(s)
		if m[2] != name {
			return s
		}
		found = true
		return m[1] + "\n" + table + "\n" + m[3]
	})
	if !found {
		return "", fmt.Errorf("the page has no block measure:%s", name)
	}
	return out, nil
}
