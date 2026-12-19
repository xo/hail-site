// The live terminal of the site (D14). A page holds it with the directive
// ::terminal, which src/lib/terminal.mjs turns into a figure with a button.
// When the reader presses the button, this script draws a terminal of
// ghostty-web, the same terminal that plays the recordings, and runs the
// browser build of hail in a Web Worker. scripts/web.sh writes that build to
// public/try/: main.wasm, the wasm_exec.js of TinyGo that built it, and
// worker.js of hail. Each page of the site prefetches those files when it is
// idle, so that the terminal starts at once when the reader asks (D15).
//
// This script does what web/static/page.js of hail does, with the
// ghostty-web of the site in place of the copy that page.js loads from a
// CDN, which the site does not allow (D6). worker.js holds the messages
// between the two.
//
// window.hailTerminal is for the browser test in test/ and for a person at
// the console of the browser: its term is the Terminal of ghostty-web once
// it runs.

import type { Terminal } from "ghostty-web";

declare global {
  interface Window {
    hailTerminal?: { readonly state: string; readonly term?: Terminal };
  }
}

// The files of the browser build, which scripts/web.sh writes.
const base = "/try/";
const buildFiles = ["main.wasm", "wasm_exec.js", "worker.js"];

/**
 * prefetchBuild puts the files of the browser build in the cache of the
 * browser, after the page loads and when the browser is idle (D15). The
 * worker then finds them there when the reader starts the terminal. A
 * browser that supports rel=prefetch fetches them at the lowest priority,
 * and keeps the fetch when the reader goes to another page. Safari does not
 * support it, so there a fetch with a low priority takes its place. Nothing
 * is fetched when the reader asks to save data.
 */
function prefetchBuild() {
  const nav = navigator as Navigator & { connection?: { saveData?: boolean } };
  if (nav.connection?.saveData) return;
  const link = document.createElement("link");
  const prefetch = link.relList?.supports?.("prefetch") ?? false;
  for (const f of buildFiles) {
    const href = base + f;
    if (prefetch) {
      const l = document.createElement("link");
      l.rel = "prefetch";
      l.href = href;
      document.head.append(l);
    } else {
      fetch(href, { priority: "low" } as RequestInit)
        .then((r) => r.body?.pipeTo(new WritableStream()))
        .catch(() => {});
    }
  }
}

/** whenIdle runs f after the page loads, when the browser is idle. */
function whenIdle(f: () => void) {
  const idle = () =>
    "requestIdleCallback" in window
      ? requestIdleCallback(f, { timeout: 5000 })
      : setTimeout(f, 1000);
  if (document.readyState === "complete") idle();
  else window.addEventListener("load", idle, { once: true });
}

// The colors of onedark, the default style of hail, as theme.json of hail
// gives them.
const theme = {
  background: "#282c34",
  foreground: "#abb2bf",
  cursor: "#abb2bf",
  cursorAccent: "#282c34",
};

// The session of hail in the browser: its arguments, its environment, its
// folder, and the files that it starts with. The files live in memory and
// end when the reader leaves the page.
const welcome = `Welcome to hail, a bash shell in pure Go, running in your browser.

This copy runs in WebAssembly, with the applets of hail, such as ls, cat,
grep, sort, wc and seq. A browser cannot start a process, so hail runs an
applet in its own process when the command names no file on the disk.

The files live in memory, and end when you leave the page.

Try these:

  ls -l
  cat fruits.txt | sort | uniq -c | sort -rn
  for i in $(seq 3); do echo "line $i"; done | rev
  grep -n an fruits.txt
  declare -A color=([apple]=red [banana]=yellow); echo "\${color[banana]}"
  help
`;

const session = {
  banner:
    "hail, a bash shell in pure Go, running in your browser.\n" +
    'Type cat welcome.txt to start, and "help" for the builtins.\n\n',
  options: {
    args: ["hail"],
    env: [
      "HOME=/home/user",
      "USER=user",
      "PATH=/bin",
      "TERM=xterm-256color",
      "COLORTERM=truecolor",
      "LANG=C.UTF-8",
    ],
    dir: "/home/user",
    files: {
      "/home/user/welcome.txt": welcome,
      "/home/user/fruits.txt": "banana\napple\ncherry\nbanana\napple\nbanana\n",
    },
  },
};

/**
 * withZone returns env with the time zone of the browser in TZ, such as
 * Asia/Tokyo, as web/static/page.js of hail does. The browser gives hail no
 * /etc/localtime, and without TZ hail shows the time in UTC. hail has the
 * database of time zones built in, so the name gives the rules of the zone.
 * A TZ that env sets stays.
 */
const withZone = (env: string[]): string[] => {
  let zone = "";
  try {
    zone = Intl.DateTimeFormat().resolvedOptions().timeZone || "";
  } catch (err) {
    console.warn("time zone:", err);
  }
  if (zone === "" || env.some((v) => v.startsWith("TZ="))) {
    return env;
  }
  return [...env, `TZ=${zone}`];
};

/**
 * catchInsertions sends to typed the text that reaches the screen with no
 * key that ghostty-web handled, as web/static/page.js of hail does.
 *
 * ghostty-web 0.4.0 reads text only from keydown and from the end of a
 * composition. Text that comes with no key it handled is lost otherwise: an
 * on-screen keyboard, dictation, some input methods, a drop, and
 * Input.insertText of the DevTools protocol. ghostty-web cancels each keydown
 * that it sends, and a browser fires no beforeinput for a cancelled key. On a
 * slow machine, Chrome can still fire it, after the keydown and before the
 * keyup. keyTexts holds the text of each key that ghostty-web sent, by its
 * code, from its keydown to its keyup, so that the text never goes twice. A
 * composition and a paste have input types of their own, which ghostty-web
 * handles.
 */
function catchInsertions(screen: HTMLElement, typed: (data: string) => void) {
  const keyTexts = new Map<string, string>();
  window.addEventListener("keydown", (e) => {
    if (e.defaultPrevented && e.key.length === 1) keyTexts.set(e.code || e.key, e.key);
  });
  window.addEventListener("keyup", (e) => keyTexts.delete(e.code || e.key));
  // A key that is down when the page loses the focus sends no keyup.
  window.addEventListener("blur", () => keyTexts.clear());
  const sentByKey = (text: string) => {
    for (const [code, t] of keyTexts) {
      if (t === text) {
        keyTexts.delete(code);
        return true;
      }
    }
    return false;
  };
  // insertReplacementText is left out: the terminal holds no text for an
  // autocorrect to replace, so the corrected word would follow the typed one.
  const insertions = new Set(["insertText", "insertFromDrop"]);
  screen.addEventListener("beforeinput", (e) => {
    if (!insertions.has(e.inputType) || e.isComposing) return;
    e.preventDefault();
    const text = e.data ?? e.dataTransfer?.getData("text/plain") ?? "";
    if (text === "" || sentByKey(text)) return;
    typed(text);
  });
}

/** start runs hail in the figure. */
async function start(figure: HTMLElement, view: { state: string; term?: Terminal }) {
  const button = figure.querySelector<HTMLButtonElement>(".hail-terminal__start");
  const status = figure.querySelector<HTMLElement>(".hail-terminal__status");
  const screen = figure.querySelector<HTMLElement>(".hail-terminal__screen");
  if (!button || !status || !screen) return;
  const say = (text: string) => {
    status.textContent = text;
    status.hidden = text === "";
  };
  button.disabled = true;
  view.state = "loading";
  say("Loading hail…");
  const ghostty = await import("ghostty-web");
  await ghostty.init();
  screen.hidden = false;
  button.hidden = true;
  const term = new ghostty.Terminal({
    cursorBlink: true,
    fontFamily: 'ui-monospace, "SF Mono", Menlo, Consolas, "DejaVu Sans Mono", monospace',
    fontSize: 14,
    scrollback: 5000,
    theme,
  });
  const fit = new ghostty.FitAddon();
  term.loadAddon(fit);
  term.open(screen);
  fit.fit();
  fit.observeResize();
  view.term = term;

  const worker = new Worker(base + "worker.js");
  let running = false;
  const startSession = () => {
    running = true;
    worker.postMessage({
      type: "start",
      runtime: base + "wasm_exec.js",
      module: base + "main.wasm",
      options: {
        ...session.options,
        env: withZone(session.options.env),
        cols: term.cols,
        rows: term.rows,
      },
    });
  };
  worker.onmessage = (e: MessageEvent) => {
    const msg = e.data;
    switch (msg.type) {
      case "output":
        say("");
        view.state = "running";
        // ghostty-web 0.4.0 throws a RangeError on an empty write.
        if (msg.data.length > 0) term.write(msg.data);
        break;
      case "exit":
        running = false;
        view.state = "exited";
        term.write(`\r\n[exit status ${msg.status}. Press a key for a new shell.]\r\n`);
        break;
      case "log":
        term.write(`\x1b[31m${String(msg.text).replace(/\n/g, "\r\n")}\x1b[0m\r\n`);
        break;
      case "error":
        running = false;
        view.state = "failed";
        say("");
        term.write(`\r\n\x1b[31m[${msg.message}]\x1b[0m\r\n`);
        break;
    }
  };
  worker.onerror = (e) => {
    view.state = "failed";
    say(`hail did not start: ${e.message}`);
  };

  // ghostty-web copies a selection when the mouse lets it go. Ctrl-C with a
  // selection only clears it, as in a terminal emulator. Otherwise Ctrl-C
  // goes to the shell as an interrupt. ghostty-web takes true from this
  // handler to mean that the page handled the key.
  term.attachCustomKeyEventHandler((e: KeyboardEvent) => {
    const c = e.code === "KeyC" || e.key === "c" || e.key === "C";
    if (e.type === "keydown" && e.ctrlKey && !e.altKey && c && term.hasSelection()) {
      navigator.clipboard?.writeText(term.getSelection()).catch(() => {});
      term.clearSelection();
      return true;
    }
    return false;
  });
  const typed = (data: string) => {
    if (!running) {
      startSession();
      return;
    }
    if (data === "\x03") worker.postMessage({ type: "interrupt" });
    else worker.postMessage({ type: "input", data });
  };
  term.onData(typed);
  catchInsertions(screen, typed);
  term.onResize(({ cols, rows }: { cols: number; rows: number }) => {
    worker.postMessage({ type: "resize", cols, rows });
  });
  term.write(session.banner.replace(/\r?\n/g, "\r\n"));
  startSession();
  term.focus();
}

whenIdle(prefetchBuild);

const figures = document.querySelectorAll<HTMLElement>("figure.hail-terminal");
// A page with a terminal also loads the module of ghostty-web ahead, which
// start imports again from the cache of modules.
if (figures.length > 0) whenIdle(() => void import("ghostty-web").catch(() => {}));
for (const figure of figures) {
  const view = { state: "ready" as string, term: undefined as Terminal | undefined };
  window.hailTerminal = view;
  figure.querySelector(".hail-terminal__start")?.addEventListener("click", () => {
    start(figure, view).catch((err) => {
      view.state = "failed";
      const status = figure.querySelector<HTMLElement>(".hail-terminal__status");
      if (status) {
        status.textContent = `hail did not start: ${err instanceof Error ? err.message : err}`;
        status.hidden = false;
      }
    });
  });
}
