package main

import (
	"strings"
	"testing"
	"time"
)

// TestReplaceBlock checks that a table goes into its own block, that the rest of
// the page stays, and that a page without the block gives an error.
func TestReplaceBlock(t *testing.T) {
	t.Parallel()
	block := func(name, body string) string {
		return "<!-- measure:" + name + ". Made by scripts/measure.sh. Do not edit. -->\n" + body + "<!-- /measure -->\n"
	}
	page := "one\n\n" + block("sizes", "\nold\n\n") + "\ntwo\n\n" + block("starts", "") + "\nthree\n"
	got, err := replaceBlock(page, "starts", "new $1\n")
	if err != nil {
		t.Fatalf("replaceBlock: %v", err)
	}
	want := "one\n\n" + block("sizes", "\nold\n\n") + "\ntwo\n\n" + block("starts", "\nnew $1\n\n") + "\nthree\n"
	if got != want {
		t.Errorf("replaceBlock gave\n%s\nand must give\n%s", got, want)
	}
	if again, err := replaceBlock(got, "starts", "new $1\n"); err != nil || again != got {
		t.Errorf("a second run changed the page: %v\n%s", err, again)
	}
	if _, err := replaceBlock(page, "other", ""); err == nil {
		t.Error("replaceBlock found a block that is not on the page")
	}
}

// TestTables checks the lines of both tables.
func TestTables(t *testing.T) {
	t.Parallel()
	rows := []row{
		{what: "system", commands: 3, files: []string{"a", "b"}, size: 2_340_000, stripped: 2_000_000, start: []string{"true"}, best: 420 * time.Microsecond},
		{what: "shell", files: []string{"c"}, size: 50_000},
	}
	size := sizeTable(rows, "v1.2.3", time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC))
	for _, want := range []string{"2026-12-27 with hail `v1.2.3`", "| system | 3 | 2 | 2.3 | 2.0 |", "| shell | 0 | 1 | 0.1 | 0.0 |"} {
		if !strings.Contains(size, want) {
			t.Errorf("the sizes lack %q:\n%s", want, size)
		}
	}
	if got := startTable(rows, "a processor", false, 7); strings.Contains(got, "Other programs") {
		t.Errorf("the start times of a quiet host name other programs:\n%s", got)
	}
	start := startTable(rows, "a processor", true, 7)
	if !strings.Contains(start, "| GNU coreutils | 0.4 |") || !strings.Contains(start, "Other programs") || strings.Contains(start, "shell") {
		t.Errorf("the start times are wrong:\n%s", start)
	}
}
