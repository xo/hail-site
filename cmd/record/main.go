// Command record makes the terminal recordings of the site. It reads a script
// from recordings/<name>.yml, runs hail in a pseudo-terminal, types each step
// of the script into it, and writes what the terminal showed to
// public/casts/<name>.cast in the asciicast v2 format, which the player of the
// site reads. It also writes the text that the terminal shows at the end to
// public/casts/<name>.txt, which the page and its Markdown twin hold for a
// reader and a crawler that do not play the recording (D13). The files that
// the script names in downloads, such as a config.yaml, are copied to
// public/downloads/<name>/.
//
// The output of hail goes through a terminal of libghostty-vt, the terminal
// of Ghostty, which answers the queries of the programs, as Ghostty does.
// The build needs libghostty-vt and the build tag ghostty, which
// scripts/record.sh gives:
//
//	bash scripts/record.sh tour
//	bash scripts/record.sh -all
//
// A script runs in a new temporary directory, which is also the home
// directory of hail, so that no configuration of the person who records it
// reaches the recording. The recorder stops when the hail on the PATH is not
// the version in recordings/hail-version. See docs/RECORDING.md.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/creack/pty"
	"github.com/goccy/go-yaml"
)

func main() {
	all := flag.Bool("all", false, "record every script in the scripts directory")
	dir := flag.String("dir", "recordings", "the directory of the scripts")
	out := flag.String("out", filepath.Join("public", "casts"), "the directory of the recordings")
	downloads := flag.String("downloads", filepath.Join("public", "downloads"), "the directory of the files that a reader can download")
	flag.Parse()
	names := flag.Args()
	if *all {
		var err error
		if names, err = scripts(*dir); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	}
	if len(names) == 0 {
		fmt.Fprintln(os.Stderr, "usage: record [-all] [name...]")
		os.Exit(2)
	}
	ctx := context.Background()
	version, err := checkVersion(ctx, filepath.Join(*dir, versionFile))
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	failed := false
	for _, name := range names {
		err := record(ctx, filepath.Join(*dir, name+".yml"), filepath.Join(*out, name),
			filepath.Join(*downloads, name), version)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %s: %v\n", name, err)
			failed = true
			continue
		}
		fmt.Println("recorded", name)
	}
	if failed {
		os.Exit(1)
	}
}

// scripts returns the names of the scripts in dir.
func scripts(dir string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.yml"))
	if err != nil {
		return nil, fmt.Errorf("listing %s: %w", dir, err)
	}
	names := make([]string, 0, len(files))
	for _, file := range files {
		names = append(names, strings.TrimSuffix(filepath.Base(file), ".yml"))
	}
	slices.Sort(names)
	return names, nil
}

// versionFile is the name of the file, in the directory of the scripts, that
// holds the version of hail that the recordings use.
const versionFile = "hail-version"

// checkVersion makes sure that the hail on the PATH prints the version in
// file, and returns that version.
func checkVersion(ctx context.Context, file string) (string, error) {
	hail, err := exec.LookPath("hail")
	if err != nil {
		return "", fmt.Errorf("finding hail on the PATH: %w", err)
	}
	return compareVersion(ctx, hail, file)
}

// versionPrefix comes before the version in the first line that
// hail --version prints.
const versionPrefix = "hail, version "

// compareVersion runs hail --version, and compares the version that its
// first line names with the version in file. It returns the version.
func compareVersion(ctx context.Context, hail, file string) (string, error) {
	buf, err := os.ReadFile(file)
	if err != nil {
		return "", fmt.Errorf("reading the version of hail for the recordings: %w", err)
	}
	want := strings.TrimSpace(string(buf))
	if want == "" {
		return "", fmt.Errorf("%s is empty, want a version of hail such as v0.1.0", file)
	}
	out, err := exec.CommandContext(ctx, hail, "--version").Output()
	if err != nil {
		return "", fmt.Errorf("running %s --version: %w", hail, err)
	}
	first, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	got, ok := strings.CutPrefix(strings.TrimSpace(first), versionPrefix)
	if !ok {
		return "", fmt.Errorf("%s --version printed %q, want %sVERSION", hail, tail(string(out), 200), versionPrefix)
	}
	if got != want {
		return "", fmt.Errorf("%s is version %s, and %s holds %s: "+
			"run bash scripts/record.sh, which installs hail %s, or change %s and record every script again with -all",
			hail, got, file, want, want, file)
	}
	return got, nil
}

// Script is one recording.
type Script struct {
	// Title is the title of the recording.
	Title string `yaml:"title"`
	// Size is the size of the terminal, as COLSxROWS.
	Size string `yaml:"size"`
	// Needs names the variables of the environment that the script needs,
	// such as the address of a database. A script whose variable is not set
	// is skipped with an error.
	Needs []string `yaml:"needs"`
	// Files are written to the home directory before the recording, with
	// ${NAME} replaced by the variable NAME of Needs.
	Files map[string]string `yaml:"files"`
	// Setup runs in the home directory before the recording, one command at
	// a time, with sh -c. It is not recorded.
	Setup []string `yaml:"setup"`
	// Steps are typed into the terminal, in order.
	Steps []Step `yaml:"steps"`
	// Downloads names files of the home directory, such as a config.yaml or
	// a script of the example, that a reader can download from the page of
	// the recording. They are copied out of it after the setup, before the
	// recording changes them.
	Downloads []string `yaml:"downloads"`
}

// Step is one step of a script. Exactly one of its fields is set.
type Step struct {
	// Type types the text and then Enter.
	Type string `yaml:"type"`
	// Keys types the text with no Enter. Escape sequences such as \t and \x1b
	// are read as in a Go string.
	Keys string `yaml:"keys"`
	// Wait waits until the terminal shows the text.
	Wait string `yaml:"wait"`
	// Sleep pauses, as a Go duration such as 1.5s.
	Sleep string `yaml:"sleep"`
	// Secret types the value of the variable of Needs that it names, and
	// then Enter. It is for a prompt that does not show what is typed, such
	// as the prompt of read -s. The recording still fails when it
	// shows the value.
	Secret string `yaml:"secret"`
}

// The timing of the typing and of the waits.
const (
	keyDelay    = 45 * time.Millisecond
	enterDelay  = 300 * time.Millisecond
	waitTimeout = 20 * time.Second
	exitTimeout = 10 * time.Second
	// idleLimit is the longest pause that the player shows.
	idleLimit = 2.0
)

// record runs the script in file, writes the recording to out.cast and its
// text to out.txt, and copies the files of Downloads to the directory
// downloads.
func record(ctx context.Context, file, out, downloads, version string) error {
	buf, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("reading script: %w", err)
	}
	var s Script
	if err := yaml.UnmarshalWithOptions(buf, &s, yaml.Strict()); err != nil {
		return fmt.Errorf("parsing %s: %w", file, err)
	}
	cols, rows, err := size(s.Size)
	if err != nil {
		return err
	}
	vars := make(map[string]string, len(s.Needs))
	for _, name := range s.Needs {
		v, ok := os.LookupEnv(name)
		if !ok || v == "" {
			return fmt.Errorf("the script needs the variable %s", name)
		}
		vars[name] = v
	}
	home, err := os.MkdirTemp("", "hail-record-")
	if err != nil {
		return fmt.Errorf("making the home directory: %w", err)
	}
	defer os.RemoveAll(home)
	env := environ(home)
	for name, content := range s.Files {
		if err := writeFile(home, name, content, vars); err != nil {
			return err
		}
	}
	if err := writeStartup(home, s.Files); err != nil {
		return err
	}
	for _, command := range s.Setup {
		cmd := exec.CommandContext(ctx, "sh", "-c", command)
		cmd.Dir, cmd.Env = home, env
		if buf, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("running setup %q: %w: %s", command, err, buf)
		}
	}
	secrets := slices.Collect(maps.Values(vars))
	offered, err := readDownloads(home, s.Downloads, secrets)
	if err != nil {
		return err
	}
	events, text, err := run(ctx, home, env, cols, rows, s.Steps, vars)
	if err != nil {
		return err
	}
	if err := writeCast(out+".cast", s.Title, version, cols, rows, events); err != nil {
		return err
	}
	if err := writeText(out+".txt", text); err != nil {
		return err
	}
	return writeKept(downloads, offered)
}

// The startup files of hail, in its configuration directory under the home
// directory. hail reads config.yaml in an interactive shell. The prompt is
// "$ ", and config.yaml sources title.sh. As in a terminal that shows what
// runs, title.sh sets the title of the window to the command while it runs,
// and to hail at the prompt. The player of the site shows the title in the
// bar of the window.
const (
	configFile = ".config/hail/config.yaml"
	configText = `prompt: '$ '
source: [title.sh]
`
	titleFile = ".config/hail/title.sh"
	titleText = `PROMPT_COMMAND='printf "\033]0;hail\007"'
trap '[[ $BASH_COMMAND == "$PROMPT_COMMAND" ]] || printf "\033]0;%s\007" "$BASH_COMMAND"' DEBUG
`
)

// writeStartup writes title.sh, and config.yaml when the script does not
// write its own. A script that writes config.yaml keeps the title of the
// window when its file holds source: [title.sh]. The files name variables
// of the shell, which writeFile would expand, so they are written as they
// are.
func writeStartup(home string, files map[string]string) error {
	startup := map[string]string{titleFile: titleText}
	if _, ok := files[configFile]; !ok {
		startup[configFile] = configText
	}
	for name, text := range startup {
		path := filepath.Join(home, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return fmt.Errorf("making the directory of %s: %w", name, err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			return fmt.Errorf("writing %s: %w", name, err)
		}
	}
	return nil
}

// writeText writes the text of a recording to out.
func writeText(out, text string) error {
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return fmt.Errorf("making the directory of %s: %w", out, err)
	}
	if err := os.WriteFile(out, []byte(text), 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", out, err)
	}
	return nil
}

// readKept reads the files of names from home. It fails when a file is
// missing, is outside home, or holds the value of one of secrets.
func readKept(home string, names, secrets []string) (map[string][]byte, error) {
	kept := make(map[string][]byte, len(names))
	for _, name := range names {
		path := filepath.Join(home, filepath.FromSlash(name))
		if !strings.HasPrefix(path, home+string(filepath.Separator)) {
			return nil, fmt.Errorf("the kept file %s is outside the home directory", name)
		}
		buf, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("reading the kept file %s: %w", name, err)
		}
		for _, secret := range secrets {
			if bytes.Contains(buf, []byte(secret)) {
				return nil, fmt.Errorf("the kept file %s holds the value of a variable of needs", name)
			}
		}
		kept[filepath.FromSlash(name)] = buf
	}
	return kept, nil
}

// readDownloads reads the files of names from home, as readKept does, by
// their base names, so that a reader downloads config.yaml and not
// .config/hail/config.yaml. It fails when two files have one base name.
func readDownloads(home string, names, secrets []string) (map[string][]byte, error) {
	kept, err := readKept(home, names, secrets)
	if err != nil {
		return nil, err
	}
	files := make(map[string][]byte, len(kept))
	for name, buf := range kept {
		base := filepath.Base(name)
		if _, ok := files[base]; ok {
			return nil, fmt.Errorf("two downloads have the name %s", base)
		}
		files[base] = buf
	}
	return files, nil
}

// writeKept replaces the directory dir with the files of kept. A script that
// keeps no file has no directory, so that no file of an old recording stays.
func writeKept(dir string, kept map[string][]byte) error {
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("removing %s: %w", dir, err)
	}
	for name, buf := range kept {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return fmt.Errorf("making the directory of %s: %w", path, err)
		}
		if err := os.WriteFile(path, buf, 0o644); err != nil {
			return fmt.Errorf("writing %s: %w", path, err)
		}
	}
	return nil
}

// size parses COLSxROWS.
func size(s string) (int, int, error) {
	if s == "" {
		return 100, 26, nil
	}
	c, r, ok := strings.Cut(s, "x")
	cols, err1 := strconv.Atoi(c)
	rows, err2 := strconv.Atoi(r)
	if !ok || err1 != nil || err2 != nil || cols < 20 || rows < 5 {
		return 0, 0, fmt.Errorf("invalid size %q, want COLSxROWS", s)
	}
	return cols, rows, nil
}

// environ returns the environment of hail. Only PATH comes from the
// environment of the recorder, so that the recording is the same on every
// machine.
func environ(home string) []string {
	return []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + home,
		"XDG_CONFIG_HOME=" + filepath.Join(home, ".config"),
		"XDG_STATE_HOME=" + filepath.Join(home, ".local", "state"),
		"XDG_CACHE_HOME=" + filepath.Join(home, ".cache"),
		"TERM=xterm-256color",
		"COLORTERM=truecolor",
		"LANG=C.UTF-8",
	}
}

// writeFile writes content to name under home, with ${NAME} replaced by the
// variable NAME of needs. Any other $ stays as it is, so that a file can be
// a shell script with variables of its own.
func writeFile(home, name, content string, vars map[string]string) error {
	path := filepath.Join(home, filepath.FromSlash(name))
	if !strings.HasPrefix(path, home+string(filepath.Separator)) {
		return fmt.Errorf("the file %s is outside the home directory", name)
	}
	for key, v := range vars {
		content = strings.ReplaceAll(content, "${"+key+"}", v)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("making the directory of %s: %w", name, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		return fmt.Errorf("writing %s: %w", name, err)
	}
	return nil
}

// event is one event of a recording: the time in seconds and the output.
type event struct {
	t    float64
	data string
}

// terminal is the output of the shell, as it arrives.
type terminal struct {
	start time.Time
	// rewriter writes the output to the terminal of libghostty-vt, and
	// returns it for the recording.
	rewriter *rewriter
	err      error

	mu     sync.Mutex
	events []event
	// seen is the output since the last wait, with no escape sequences.
	seen strings.Builder
	// changed is closed and replaced when output arrives.
	changed chan struct{}
}

// read copies the output of r into t until r ends.
func (t *terminal) read(r io.Reader) {
	buf := make([]byte, 32*1024)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			t.mu.Lock()
			data, rerr := t.rewriter.write(buf[:n])
			if rerr != nil && t.err == nil {
				t.err = rerr
			}
			if data != "" {
				t.events = append(t.events, event{time.Since(t.start).Seconds(), data})
			}
			t.seen.WriteString(stripEscapes(data))
			close(t.changed)
			t.changed = make(chan struct{})
			t.mu.Unlock()
		}
		if err != nil {
			return
		}
	}
}

// wait waits until the output since the last wait holds s.
func (t *terminal) wait(ctx context.Context, s string) error {
	ctx, cancel := context.WithTimeout(ctx, waitTimeout)
	defer cancel()
	for {
		t.mu.Lock()
		seen := t.seen.String()
		changed := t.changed
		if i := strings.Index(seen, s); i != -1 {
			rest := seen[i+len(s):]
			t.seen.Reset()
			t.seen.WriteString(rest)
			t.mu.Unlock()
			return nil
		}
		t.mu.Unlock()
		select {
		case <-changed:
		case <-ctx.Done():
			return fmt.Errorf("waiting for %q: the terminal showed %q", s, tail(seen, 200))
		}
	}
}

// run runs the steps in hail, and returns the events of the recording and
// the text that the terminal shows after the last step, with the lines that
// scrolled off the screen. It fails when the recording or the text shows
// the value of one of vars.
func run(ctx context.Context, home string, env []string, cols, rows int, steps []Step, vars map[string]string) ([]event, string, error) {
	cmd := exec.CommandContext(ctx, "hail")
	cmd.Dir, cmd.Env = home, env
	f, err := pty.StartWithSize(cmd, &pty.Winsize{
		Cols: uint16(cols),
		Rows: uint16(rows),
		X:    uint16(cols * cellWidth),
		Y:    uint16(rows * cellHeight),
	})
	if err != nil {
		return nil, "", fmt.Errorf("starting hail: %w", err)
	}
	defer f.Close()
	scr, closeScreen, err := newScreen(cols, rows, f)
	if err != nil {
		return nil, "", err
	}
	defer closeScreen()
	t := &terminal{start: time.Now(), changed: make(chan struct{}), rewriter: &rewriter{screen: scr}}
	done := make(chan struct{})
	go func() {
		t.read(f)
		close(done)
	}()
	if err := t.wait(ctx, "$ "); err != nil {
		return nil, "", err
	}
	for i, step := range steps {
		if err := do(ctx, f, t, step, vars); err != nil {
			return nil, "", fmt.Errorf("step %d: %w", i+1, err)
		}
	}
	// the recording and its text end before the exit that closes hail
	t.mu.Lock()
	end := len(t.events)
	text, err := scr.Text()
	t.mu.Unlock()
	if err != nil {
		return nil, "", fmt.Errorf("reading the text of the terminal: %w", err)
	}
	if _, err := io.WriteString(f, "exit\r"); err != nil {
		return nil, "", fmt.Errorf("ending hail: %w", err)
	}
	select {
	case <-done:
	case <-time.After(exitTimeout):
		return nil, "", errors.New("hail did not exit")
	}
	_ = cmd.Wait()
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.err != nil {
		return nil, "", t.err
	}
	events := t.events[:end]
	for _, secret := range slices.Collect(maps.Values(vars)) {
		if strings.Contains(text, secret) {
			return nil, "", errors.New("the text of the recording shows the value of a variable of needs")
		}
		for _, e := range events {
			if strings.Contains(e.data, secret) {
				return nil, "", errors.New("the recording shows the value of a variable of needs")
			}
		}
	}
	return events, cleanText(text), nil
}

// cleanText returns the text of a terminal with no space at the end of a
// line, and no empty line at the start or the end.
func cleanText(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n") + "\n"
}

// do runs one step. vars holds the variables of needs.
func do(ctx context.Context, w io.Writer, t *terminal, step Step, vars map[string]string) error {
	switch {
	case step.Type != "":
		return typeLine(ctx, w, step.Type)
	case step.Secret != "":
		v, ok := vars[step.Secret]
		if !ok {
			return fmt.Errorf("the step types %s, which is not in needs", step.Secret)
		}
		return typeLine(ctx, w, v)
	case step.Keys != "":
		s, err := strconv.Unquote(`"` + strings.ReplaceAll(step.Keys, `"`, `\"`) + `"`)
		if err != nil {
			return fmt.Errorf("reading keys %q: %w", step.Keys, err)
		}
		return typeText(ctx, w, s)
	case step.Wait != "":
		return t.wait(ctx, step.Wait)
	case step.Sleep != "":
		d, err := time.ParseDuration(step.Sleep)
		if err != nil {
			return fmt.Errorf("reading sleep %q: %w", step.Sleep, err)
		}
		time.Sleep(d)
		return nil
	}
	return errors.New("the step is empty")
}

// typeLine types s, and then Enter.
func typeLine(ctx context.Context, w io.Writer, s string) error {
	if err := typeText(ctx, w, s); err != nil {
		return err
	}
	time.Sleep(enterDelay)
	_, err := io.WriteString(w, "\r")
	return err
}

// typeText types s one character at a time.
func typeText(ctx context.Context, w io.Writer, s string) error {
	for _, r := range s {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, err := io.WriteString(w, string(r)); err != nil {
			return fmt.Errorf("typing: %w", err)
		}
		time.Sleep(keyDelay)
	}
	return nil
}

// writeCast writes the events to out in the asciicast v2 format. The
// header names the version of hail that made the recording, in
// hail_version, which a test compares with recordings/hail-version.
func writeCast(out, title, version string, cols, rows int, events []event) error {
	var buf bytes.Buffer
	header := map[string]any{
		"version":         2,
		"width":           cols,
		"height":          rows,
		"idle_time_limit": idleLimit,
		"env":             map[string]string{"TERM": "xterm-256color", "SHELL": "hail"},
		// the size of a cell in pixels, at which the player draws an image
		"cell":         map[string]int{"width": cellWidth, "height": cellHeight},
		"hail_version": version,
	}
	if title != "" {
		header["title"] = title
	}
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(header); err != nil {
		return fmt.Errorf("encoding the header: %w", err)
	}
	for _, e := range events {
		t := strconv.FormatFloat(e.t, 'f', 3, 64)
		data, err := json.Marshal(e.data)
		if err != nil {
			return fmt.Errorf("encoding an event: %w", err)
		}
		fmt.Fprintf(&buf, "[%s, \"o\", %s]\n", t, data)
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return fmt.Errorf("making the directory of %s: %w", out, err)
	}
	if err := os.WriteFile(out, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", out, err)
	}
	return nil
}

// escapeRE matches the escape sequences of a terminal: CSI, OSC and the
// two-byte forms.
var escapeRE = regexp.MustCompile(`\x1b(\[[0-?]*[ -/]*[@-~]|\][^\x07\x1b]*(\x07|\x1b\\)|_[^\x1b]*\x1b\\|[@-Z\\-_])`)

// stripEscapes removes the escape sequences from s.
func stripEscapes(s string) string {
	return escapeRE.ReplaceAllString(s, "")
}

// tail returns the last n bytes of s.
func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}
