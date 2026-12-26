package test

import (
	"context"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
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
	// The release of hail that the site builds.
	data, err := os.ReadFile("../recordings/hail-version")
	if err != nil {
		t.Fatal(err)
	}
	version := strings.TrimSpace(string(data))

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
	// The page gives hail the time zone of the browser in TZ. Japan has no
	// summer time, so its name is JST all year.
	err = chromedp.Do(p.ctx, chromedp.Func(func(ctx context.Context, tg *chromedp.Target) error {
		_, err := cdp.Call(ctx, tg, emulation.SetTimezoneOverride, emulation.SetTimezoneOverrideParams{TimezoneID: "Asia/Tokyo"})
		return err
	}))
	if err != nil {
		t.Fatalf("setting the time zone: %v", err)
	}
	p.load("dark", "/start/try/")
	if s := p.terminalState(); s != "ready" {
		t.Fatalf("the state before the button is %q, want ready", s)
	}
	err = chromedp.Do(p.ctx, chromedp.Click(chromedp.JSPath(`document.querySelector(".hail-terminal__start")`)))
	if err != nil {
		t.Fatalf("pressing the button: %v", err)
	}
	// The download of the build takes a few seconds, and the start of
	// hail takes a few more.
	p.waitFor("hail starts", 2*time.Minute, `window.hailTerminal.state === "running"`)
	p.waitForScreen("the prompt", "$")
	// ghostty-web makes the element editable, and a browser then draws a
	// cursor of its own in it, unless the style hides that one (W19).
	caret, err := chromedp.Run(p.ctx, chromedp.Evaluate[string](
		`(e => e.contentEditable + " " + getComputedStyle(e).caretColor)(document.querySelector(".hail-terminal__screen"))`))
	if want := "true rgba(0, 0, 0, 0)"; err != nil || caret != want {
		t.Errorf("the element of the terminal: %q, %v, want %q", caret, err, want)
	}

	// Each command prints a line that its own text does not hold, so that
	// the echo of the typed line does not satisfy the wait.
	for _, c := range []struct{ line, want string }{
		{`seq 5 | sort -rn | head -3 | paste -sd, -`, "5,4,3"},
		{`test -f welcome.txt && test -f fruits.txt && echo files: $(ls | wc -l)`, "files: 2"},
		{`printf 'b\na\n' | sort | tr a-z A-Z | paste -sd' ' -`, "A B"},
		{`printf 'a\n' >a.txt; printf 'b\n' >b.txt; cmp -s a.txt b.txt; echo cmp: $?`, "cmp: 1"},
		// The applets awk and sed, which came with hail v0.1.0.
		{`awk 'length > 5' fruits.txt | sed 's/an/AN/g' | sort -u | paste -sd, -`, "bANANa,cherry"},
		// The page runs the shell as the user "user", and links each
		// applet in /usr/bin (hail's W135 and W136).
		{`echo who: $(id -un) $(id -u) $(command -v ls) $(readlink -f /bin/ls)`, "who: user 1000 /bin/ls /usr/bin/hail"},
		// The page has a system, the devices of /dev, and a message for a
		// command that it cannot run (hail's W139 and W140).
		{`echo sys: $(uname -sm) $(hostname) $(head -c 2 /dev/zero </dev/null | od -An -tx1)`, "sys: Linux wasm32 hail 00 00"},
		{`ps aux 2>&1 | tr a-z A-Z`, "HAIL: PS: COMMAND NOT AVAILABLE IN JS/WASM BUILD"},
		{`shopt -q hailz && echo "z is a $(type -t z)" | tr a-z A-Z`, "Z IS A BUILTIN"},
		// The shell and the applets have the time zone of the browser.
		{`echo "zone: <$TZ> $(date +%Z) $(printf '%(%Z)T' -1)"`, "zone: <Asia/Tokyo> JST JST"},
		// The build knows the release of hail, as the kernel release of the
		// page and as $HAIL_VERSION (W15).
		// One line for each, because a version such as that of a commit is
		// long, and the terminal has 80 columns.
		{`echo "rel: $(uname -r)" | tr a-z A-Z`, "REL: " + strings.ToUpper(strings.TrimPrefix(version, "v"))},
		{`echo "ver: $HAIL_VERSION" | tr a-z A-Z`, "VER: " + strings.ToUpper(version)},
	} {
		if err := chromedp.Do(p.ctx, chromedp.KeyEvent(c.line+"\r")); err != nil {
			t.Fatalf("typing %q: %v", c.line, err)
		}
		p.waitForScreen(c.line, c.want)
	}

	// hail nano takes the terminal, draws its keys on the last two rows,
	// and gives the terminal back on Ctrl-X (hail's W130).
	if err := chromedp.Do(p.ctx, chromedp.KeyEvent("nano fruits.txt\r")); err != nil {
		t.Fatalf("typing nano: %v", err)
	}
	p.waitForLine("the keys of nano", func(line string) bool { return strings.HasPrefix(line, "^X Exit") })
	_, err = chromedp.Run(p.ctx, chromedp.Evaluate[bool](`(window.hailTerminal.term.input("\x18", true), true)`))
	if err != nil {
		t.Fatalf("typing Ctrl-X: %v", err)
	}
	line := `echo after nano: $((6 * 7))`
	if err := chromedp.Do(p.ctx, chromedp.KeyEvent(line+"\r")); err != nil {
		t.Fatalf("typing %q: %v", line, err)
	}
	p.waitForScreen(line, "after nano: 42")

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
	p.waitForLine(what+": the line "+strconv.Quote(want), func(line string) bool {
		return line == want || want == "$" && strings.HasSuffix(line, "$")
	})
}

// waitForLine waits until a line of the live terminal matches.
func (p *tab) waitForLine(what string, match func(string) bool) {
	p.t.Helper()
	var text string
	for end := time.Now().Add(30 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		text = p.terminalText()
		for line := range strings.SplitSeq(text, "\n") {
			if match(line) {
				return
			}
		}
	}
	p.t.Fatalf("%s: not found in 30s. The terminal shows:\n%s", what, text)
}

// TestPrefetch opens a page with no terminal, waits until it prefetches the
// browser build (D15), and then starts the terminal on /start/try/. The
// server must send each file of the build once: the page of the terminal
// and the worker take them from the cache of the browser.
func TestPrefetch(t *testing.T) {
	if os.Getenv("HAIL_SITE_BROWSER_TEST") == "" {
		t.Skip("HAIL_SITE_BROWSER_TEST is not set")
	}
	chrome := findChrome()
	if chrome == "" {
		t.Skip("no Chrome is on the path, and HAIL_SITE_CHROME is not set")
	}
	base, count := serveCounted(t, buildSite(t))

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

	files := []string{"/try/main.wasm", "/try/wasm_exec.js", "/try/worker.js"}
	p := openTab(t, browser, base)
	p.load("dark", "/project/compatibility/")
	p.waitFor("the page prefetches the build", time.Minute, `(() => {
		const done = performance.getEntriesByType("resource")
			.filter((e) => e.name.includes("/try/") && e.responseEnd > 0);
		return done.length === 3;
	})()`)
	for _, f := range files {
		if n := count(f); n != 1 {
			t.Errorf("the page with no terminal requested %s %d times, want 1", f, n)
		}
	}

	p.load("dark", "/start/try/")
	err := chromedp.Do(p.ctx, chromedp.Click(chromedp.JSPath(`document.querySelector(".hail-terminal__start")`)))
	if err != nil {
		t.Fatalf("pressing the button: %v", err)
	}
	p.waitFor("hail starts", 2*time.Minute, `window.hailTerminal.state === "running"`)
	p.waitForScreen("the prompt", "$")
	for _, f := range files {
		if n := count(f); n != 1 {
			t.Errorf("after the start of the terminal, the server sent %s %d times, want 1", f, n)
		}
	}
	p.checkClean()
}
