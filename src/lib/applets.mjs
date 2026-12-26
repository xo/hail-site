// A Markdown plugin for the lists of applets. A page shows the applets of one
// category, or some applets by name, with a leaf directive on a line of its
// own:
//
//   ::applets{category="network"}
//   ::applets{names="tmux ssh python3"}
//
// The plugin turns the directive into a grid of cards, one for each applet,
// with a link to its page. The data is src/data/applets.json, which cmd/gen
// writes from hail (D7). A category or an applet that the file does not hold
// stops the build. The Markdown twin of the page holds a list, from
// appletsMarkdown. The menu of astro.config.mjs reads the same file.

import { readFileSync } from "node:fs";
import { fileURLToPath, pathToFileURL } from "node:url";
import { escape } from "./cast.mjs";

const root = pathToFileURL(process.cwd() + "/");

let cached;

/**
 * appletData returns the applets of hail, by category.
 *
 * @returns {{version: string, categories: {title: string, slug: string, applets: {name: string, slug: string, about: string}[]}[]}}
 */
export function appletData() {
  cached ??= JSON.parse(readFileSync(new URL("src/data/applets.json", root), "utf8"));
  return cached;
}

/** select returns the applets that the attributes of a directive name. */
function select({ category, names }, where) {
  const { categories } = appletData();
  if (!category === !names) {
    throw new Error(`${where}: ::applets needs category="<slug>" or names="<name> <name>"`);
  }
  if (category) {
    const found = categories.find((c) => c.slug === category);
    if (!found) throw new Error(`${where}: hail has no category of applets ${category}`);
    return found.applets;
  }
  const all = categories.flatMap((c) => c.applets);
  return names
    .trim()
    .split(/\s+/)
    .map((name) => {
      const found = all.find((a) => a.name === name);
      if (!found) throw new Error(`${where}: hail has no applet ${name}`);
      return found;
    });
}

/**
 * path returns the address of the page of an applet.
 *
 * @param {{slug: string}} applet
 */
export const path = (applet) => `/reference/applets/${applet.slug}/`;

/** appletsMarkdown returns the list of the applets, for the twin of a page. */
export function appletsMarkdown(attributes, where = "a page") {
  return select(attributes, where)
    .map((a) => `- [${a.name}](${path(a)}): ${a.about}`)
    .join("\n");
}

/**
 * The Satteri plugin that turns ::applets directives into grids of cards.
 *
 * @returns {NonNullable<import("@astrojs/markdown-satteri").SatteriProcessorOptions["mdastPlugins"]>[number]}
 */
export function applets() {
  return {
    name: "hail-applets",
    leafDirective(node, ctx) {
      if (node.name !== "applets") return;
      const where = ctx.fileURL ? fileURLToPath(ctx.fileURL) : "a page";
      const items = select(node.attributes ?? {}, where)
        .map(
          (a) =>
            `<li><a href="${path(a)}"><strong>${escape(a.name)}</strong>` +
            `<span>${escape(a.about)}</span></a></li>`
        )
        .join("");
      return { type: "html", value: `<ul class="hail-applets not-content">${items}</ul>` };
    },
  };
}
