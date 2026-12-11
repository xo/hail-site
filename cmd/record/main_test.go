package main

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSize(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in         string
		cols, rows int
		ok         bool
	}{
		{"", 100, 26, true},
		{"80x24", 80, 24, true},
		{"80", 0, 0, false},
		{"axb", 0, 0, false},
		{"10x24", 0, 0, false},
	}
	for _, test := range tests {
		cols, rows, err := size(test.in)
		if (err == nil) != test.ok || cols != test.cols || rows != test.rows {
			t.Errorf("size(%q) = %d, %d, %v", test.in, cols, rows, err)
		}
	}
}

func TestStripEscapes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in, want string
	}{
		{"\x1b[32msq:books.db=> \x1b[39m", "sq:books.db=> "},
		{"\x1b[?2004h$ ", "$ "},
		{"\x1b]0;title\x07text", "text"},
		{"\x1b_Gi=31;AAAA\x1b\\done", "done"},
		{"plain", "plain"},
	}
	for _, test := range tests {
		if got := stripEscapes(test.in); got != test.want {
			t.Errorf("stripEscapes(%q) = %q, want %q", test.in, got, test.want)
		}
	}
}

func TestWriteFile(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	vars := map[string]string{"DSN": "pg://localhost/db"}
	if err := writeFile(home, ".config/hail/config.yaml", "env:\n  DSN: ${DSN}\n", vars); err != nil {
		t.Fatalf("writeFile: %v", err)
	}
	buf, err := os.ReadFile(filepath.Join(home, ".config", "hail", "config.yaml"))
	if err != nil {
		t.Fatalf("reading the file: %v", err)
	}
	if got, want := string(buf), "env:\n  DSN: pg://localhost/db\n"; got != want {
		t.Errorf("the file holds %q, want %q", got, want)
	}
	if err := writeFile(home, "a.sh", "echo ${OTHER} $DSN", vars); err != nil {
		t.Fatalf("writeFile: %v", err)
	}
	if buf, err := os.ReadFile(filepath.Join(home, "a.sh")); err != nil || string(buf) != "echo ${OTHER} $DSN" {
		t.Errorf("a variable that is not ${NAME} of needs: the file holds %q, %v", buf, err)
	}
	if err := writeFile(home, "../outside.txt", "x", vars); err == nil {
		t.Error("a file outside the home directory: got no error")
	}
}

func TestCompareVersion(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	hail := filepath.Join(dir, "hail")
	script := "#!/bin/sh\necho 'hail, version v0.20.0'\necho 'Compatible with GNU bash, version 5.3.0(1)-release'\n"
	if err := os.WriteFile(hail, []byte(script), 0o755); err != nil {
		t.Fatalf("writing the fake hail: %v", err)
	}
	tests := []struct {
		name, content, want string
	}{
		{"same", "v0.20.0\n", ""},
		{"other", "v0.19.0\n", "is version v0.20.0, and"},
		{"empty", "\n", "is empty"},
		{"missing", "", "reading the version"},
	}
	for _, test := range tests {
		file := filepath.Join(dir, test.name)
		if test.content != "" {
			if err := os.WriteFile(file, []byte(test.content), 0o644); err != nil {
				t.Fatalf("writing %s: %v", file, err)
			}
		}
		got, err := compareVersion(t.Context(), hail, file)
		switch {
		case test.want == "" && (err != nil || got != "v0.20.0"):
			t.Errorf("%s: got %q, %v, want v0.20.0 and no error", test.name, got, err)
		case test.want != "" && (err == nil || !strings.Contains(err.Error(), test.want)):
			t.Errorf("%s: got %v, want an error with %q", test.name, err, test.want)
		}
	}
}

func TestKeep(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, "count.sh"), []byte("echo 1"), 0o644); err != nil {
		t.Fatalf("writing the file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(home, "secret.sh"), []byte("pg://localhost/db"), 0o644); err != nil {
		t.Fatalf("writing the file: %v", err)
	}
	secrets := []string{"pg://localhost/db"}
	kept, err := readKept(home, []string{"count.sh"}, secrets)
	if err != nil {
		t.Fatalf("readKept: %v", err)
	}
	for _, name := range []string{"missing.sh", "../count.sh", "secret.sh"} {
		if _, err := readKept(home, []string{name}, secrets); err == nil {
			t.Errorf("readKept(%q): got no error", name)
		}
	}
	dir := filepath.Join(t.TempDir(), "downloads", "first")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("making the directory: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "old.sh"), nil, 0o644); err != nil {
		t.Fatalf("writing the old file: %v", err)
	}
	if err := writeKept(dir, kept); err != nil {
		t.Fatalf("writeKept: %v", err)
	}
	buf, err := os.ReadFile(filepath.Join(dir, "count.sh"))
	if err != nil || string(buf) != "echo 1" {
		t.Errorf("the kept file holds %q, %v, want %q", buf, err, "echo 1")
	}
	if _, err := os.Stat(filepath.Join(dir, "old.sh")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the file of an old recording is still there: %v", err)
	}
}

func TestStartup(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	if err := writeStartup(home, nil); err != nil {
		t.Fatalf("writeStartup: %v", err)
	}
	for name, want := range map[string]string{configFile: configText, titleFile: titleText} {
		buf, err := os.ReadFile(filepath.Join(home, filepath.FromSlash(name)))
		if err != nil || string(buf) != want {
			t.Errorf("%s holds %q, %v, want %q", name, buf, err, want)
		}
	}
	own := t.TempDir()
	if err := writeStartup(own, map[string]string{configFile: "prompt: '> '\n"}); err != nil {
		t.Fatalf("writeStartup: %v", err)
	}
	if _, err := os.Stat(filepath.Join(own, filepath.FromSlash(configFile))); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("writeStartup wrote config.yaml over the file of the script: %v", err)
	}
}

func TestCleanText(t *testing.T) {
	t.Parallel()
	in := "\n\n$ echo hi   \r\nhi\n$  \n\n"
	if got, want := cleanText(in), "$ echo hi\nhi\n$\n"; got != want {
		t.Errorf("cleanText(%q) = %q, want %q", in, got, want)
	}
}

func TestSecret(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	vars := map[string]string{"PW": "s3cr3t"}
	var buf bytes.Buffer
	if err := do(ctx, &buf, nil, Step{Secret: "PW"}, vars); err != nil {
		t.Fatalf("do: %v", err)
	}
	if got, want := buf.String(), "s3cr3t\r"; got != want {
		t.Errorf("the step typed %q, want %q", got, want)
	}
	buf.Reset()
	if err := do(ctx, &buf, nil, Step{Secret: "OTHER"}, vars); err == nil || !strings.Contains(err.Error(), "OTHER") {
		t.Errorf("a variable that is not in needs: got %v", err)
	}
	if buf.Len() != 0 {
		t.Errorf("a variable that is not in needs: the step typed %q", buf.String())
	}
}
