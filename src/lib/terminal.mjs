// A Markdown plugin for the live terminal of the site (D14). A page holds it
// with a leaf directive on a line of its own:
//
//   ::terminal[Run hail in your browser]
//
// The label is the text of the button. The plugin turns the directive into
// a figure with the button, a status line and an empty screen, which
// src/scripts/terminal.ts fills when the reader presses the button. The build
// stops when public/try/ does not hold the browser build, which
// scripts/web.sh writes. The Markdown twin of the page says that the page
// holds a live terminal, from terminalMarkdown.

import { existsSync } from "node:fs";
import { fileURLToPath, pathToFileURL } from "node:url";
import { escape } from "./cast.mjs";

const root = pathToFileURL(process.cwd() + "/");

/** The files of the browser build, which scripts/web.sh writes. */
export const buildFiles = ["main.wasm", "wasm_exec.js", "worker.js"];

/** checkBuild throws when public/try/ lacks a file of the browser build. */
export function checkBuild(where = "a page") {
  for (const f of buildFiles) {
    if (!existsSync(new URL(`public/try/${f}`, root))) {
      throw new Error(`${where}: public/try/${f} does not exist. Run bash scripts/web.sh`);
    }
  }
}

/** terminalMarkdown returns the text of the terminal for the twin of a page. */
export function terminalMarkdown(where) {
  checkBuild(where);
  return (
    "The page holds a live terminal: the browser build of hail, in WebAssembly, " +
    "with its applets, in a terminal of ghostty-web. It needs a browser with JavaScript."
  );
}

/**
 * The Satteri plugin that turns ::terminal directives into figures.
 *
 * @returns {NonNullable<import("@astrojs/markdown-satteri").SatteriProcessorOptions["mdastPlugins"]>[number]}
 */
export function terminal() {
  return {
    name: "hail-terminal",
    leafDirective(node, ctx) {
      if (node.name !== "terminal") return;
      const where = ctx.fileURL ? fileURLToPath(ctx.fileURL) : "a page";
      checkBuild(where);
      const label = ctx.textContent(node).trim() || "Run hail";
      return {
        type: "html",
        value:
          `<figure class="hail-terminal not-content">` +
          `<button type="button" class="hail-terminal__start sl-link-button primary">${escape(label)}</button>` +
          `<p class="hail-terminal__status" role="status" hidden></p>` +
          `<div class="hail-terminal__screen" hidden></div>` +
          `<noscript><p>The live terminal needs JavaScript.</p></noscript>` +
          `</figure>`,
      };
    },
  };
}
