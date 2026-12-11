// A Markdown plugin for the recordings of the site. A page names a recording
// with a leaf directive on a line of its own:
//
//   ::cast[hail colors a for loop as it is typed]{name="tour"}
//
// The label in brackets is the caption, and name is the file
// public/casts/<name>.cast, which cmd/record writes. An optional poster="0:12"
// shows the frame at that time before the recording plays. The plugin turns
// the directive into a figure that src/scripts/cast.ts fills with the player.
//
// The player draws on a canvas, which a crawler and an agent cannot read. So
// the figure also holds the text of the recording, public/casts/<name>.txt,
// which cmd/record writes too, in a <details> element that is closed by
// default (D13). The Markdown twin of the page holds the same text, from
// castMarkdown. A missing recording or text stops the build. When the script
// of the recording names downloads, the figure links to the files of its
// example, in public/downloads/<name>/. See docs/RECORDING.md. The player has
// the class not-content, which keeps out the Markdown styles of Starlight.

import { existsSync, readdirSync, readFileSync } from "node:fs";
import { fileURLToPath, pathToFileURL } from "node:url";

// The root of the repository. The build and the tests run there. Vite bundles
// this file for the endpoints of src/pages/, so a path relative to the file
// does not work.
const root = pathToFileURL(process.cwd() + "/");
const nameRE = /^[a-z0-9][a-z0-9-]*$/;
const posterRE = /^\d{1,2}:\d{2}$/;

/** escape returns s with the characters that HTML reads replaced. */
export function escape(s) {
  return String(s)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

/** downloads returns the names of the files of the example of a recording, which cmd/record copies to public/downloads/<name>/. */
export function downloads(name) {
  const dir = new URL(`public/downloads/${name}/`, root);
  return existsSync(dir) ? readdirSync(dir).sort() : [];
}

/**
 * recording checks the name of a recording, and returns the text of the
 * recording. It throws when the recording or its text does not exist.
 */
export function recording(name, where = "a page") {
  if (!nameRE.test(name ?? "")) {
    throw new Error(`${where}: ::cast needs name="<recording>", with a-z, 0-9 and -`);
  }
  for (const ext of ["cast", "txt"]) {
    if (!existsSync(new URL(`public/casts/${name}.${ext}`, root))) {
      throw new Error(
        `${where}: public/casts/${name}.${ext} does not exist. Run bash scripts/record.sh ${name}`
      );
    }
  }
  return readFileSync(new URL(`public/casts/${name}.txt`, root), "utf8").trimEnd();
}

/**
 * castMarkdown returns the Markdown of a recording for the twin of a page:
 * the caption, the link to the recording, and its text in a code block.
 */
export function castMarkdown(name, caption, where) {
  const text = recording(name, where);
  const fence = text.includes("```") ? "````" : "```";
  const lines = [
    `Recording: ${caption || name} (/casts/${name}.cast, asciicast v2). The terminal showed:`,
    "",
    fence + "text",
    text,
    fence,
  ];
  const files = downloads(name);
  if (files.length > 0) {
    lines.push(
      "",
      "The files of the example: " +
        files.map((f) => `[${f}](/downloads/${name}/${f})`).join(", ") +
        "."
    );
  }
  return lines.join("\n");
}

/**
 * The Satteri plugin that turns ::cast directives into figures.
 *
 * @returns {NonNullable<import("@astrojs/markdown-satteri").SatteriProcessorOptions["mdastPlugins"]>[number]}
 */
export function cast() {
  return {
    name: "hail-cast",
    leafDirective(node, ctx) {
      if (node.name !== "cast") return;
      const where = ctx.fileURL ? fileURLToPath(ctx.fileURL) : "a page";
      const name = node.attributes?.name ?? "";
      const text = recording(name, where);
      const poster = node.attributes?.poster ?? "";
      if (poster !== "" && !posterRE.test(poster)) {
        throw new Error(`${where}: ::cast poster must be M:SS, not ${poster}`);
      }
      const caption = ctx.textContent(node).trim();
      const src = `/casts/${name}.cast`;
      const attrs = [`class="hail-cast"`, `data-cast="${src}"`];
      if (poster !== "") attrs.push(`data-poster="npt:${poster}"`);
      const label = caption === "" ? name : caption;
      const files = downloads(name)
        .map(
          (f) => `<a href="/downloads/${name}/${escape(f)}" download><code>${escape(f)}</code></a>`
        )
        .join(", ");
      return {
        type: "html",
        value:
          `<figure ${attrs.join(" ")}>` +
          `<div class="hail-cast__player not-content"><a href="${src}">${escape(label)}</a></div>` +
          (caption === "" ? "" : `<figcaption>${escape(caption)}</figcaption>`) +
          `<details class="hail-cast__text"><summary>The text of this recording</summary>` +
          `<pre><code>${escape(text)}</code></pre></details>` +
          (files === ""
            ? ""
            : `<p class="hail-cast__downloads">Download the files of the example: ${files}.</p>`) +
          `</figure>`,
      };
    },
  };
}
