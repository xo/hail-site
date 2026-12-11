package test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// TestTerminal opens /start/try/, starts the browser build of hail with
// the button, and runs a pipeline of applets in it. It reads the screen
// from the buffer of ghostty-web, through window.hailTerminal. Like
// TestRecordings, it runs only when HAIL_SITE_BROWSER_TEST is set, and it
// skips when no Chrome is found.
func TestTerminal(t *testing.T) {
	if os.Getenv("HAIL_SITE_BROWSER_TEST") == "" {
		t.Skip("HAIL_SITE_BROWSER_TEST is not set")
	}
	chrome := findChrome()
	if chrome == "" {
		t.Skip("no Chrome is on the path, and HAIL_SITE_CHROME is not set")
	}
	base := serve(t, buildSite(t))

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(chrome),
		chromedp.WindowSize(1280, 900),
	)
	ctx, cancel = chromedp.NewExecAllocator(ctx, opts...)
	defer cancel()
	browser, cancel := chromedp.NewContext(ctx)
	defer cancel()
	if err := chromedp.Do(browser); err != nil {
		t.Fatal(err)
	}

	p := openTab(t, browser, base)
	p.load("dark", "/start/try/")
	if s := p.terminalState(); s != "ready" {
		t.Fatalf("the state before the button is %q, want ready", s)
	}
	err := chromedp.Do(p.ctx, chromedp.Click(chromedp.JSPath(`document.querySelector(".hail-terminal__start")`)))
	if err != nil {
		t.Fatalf("pressing the button: %v", err)
	}
	// The download of the build takes a few seconds, and the start of
	// hail takes a few more.
	p.waitFor("hail starts", 2*time.Minute, `window.hailTerminal.state === "running"`)
	p.waitForScreen("the prompt", "$")

	// Each command prints a line that its own text does not hold, so that
	// the echo of the typed line does not satisfy the wait.
	for _, c := range []struct{ line, want string }{
		{`seq 5 | sort -rn | head -3 | paste -sd, -`, "5,4,3"},
		{`test -f welcome.txt && test -f fruits.txt && echo files: $(ls | wc -l)`, "files: 2"},
		{`printf 'b\na\n' | sort | tr a-z A-Z | paste -sd' ' -`, "A B"},
	} {
		if err := chromedp.Do(p.ctx, chromedp.KeyEvent(c.line+"\r")); err != nil {
			t.Fatalf("typing %q: %v", c.line, err)
		}
		p.waitForScreen(c.line, c.want)
	}
	if s := p.terminalState(); s != "running" {
		t.Errorf("the state after the commands is %q, want running", s)
	}
	p.checkClean()
}

// terminalState returns window.hailTerminal.state.
func (p *tab) terminalState() string {
	p.t.Helper()
	s, err := chromedp.Run(p.ctx, chromedp.Evaluate[string](`window.hailTerminal ? window.hailTerminal.state : ""`))
	if err != nil {
		p.t.Fatalf("reading the state of the terminal: %v", err)
	}
	return s
}

// terminalText returns the lines of the buffer of the live terminal, with
// no spaces at the end of a line.
func (p *tab) terminalText() string {
	p.t.Helper()
	s, err := chromedp.Run(p.ctx, chromedp.Evaluate[string](`(() => {
		const b = window.hailTerminal.term.buffer.active, out = [];
		for (let i = 0; i < b.length; i++) out.push(b.getLine(i).translateToString(true));
		return out.join("\n");
	})()`))
	if err != nil {
		p.t.Fatalf("reading the terminal: %v", err)
	}
	return s
}

// waitForScreen waits until a line of the live terminal is want, or, for
// the prompt "$", ends with it.
func (p *tab) waitForScreen(what, want string) {
	p.t.Helper()
	var text string
	for end := time.Now().Add(30 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		text = p.terminalText()
		for line := range strings.SplitSeq(text, "\n") {
			if line == want || want == "$" && strings.HasSuffix(line, "$") {
				return
			}
		}
	}
	p.t.Fatalf("%s: no line %q in 30s. The terminal shows:\n%s", what, want, text)
}
