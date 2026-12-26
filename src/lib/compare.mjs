// A Markdown plugin for the tables that compare hail with other projects. A
// page shows a table with a leaf directive on a line of its own:
//
//   ::compare{table="network"}   the applets of a category, by project
//   ::compare{table="count"}     how many commands each project has
//   ::compare{table="missing"}   the commands that hail does not have
//
// The commands of hail come from src/data/applets.json, and those of the
// other projects from src/data/projects.json. docs/CONTENT.md says where the
// names come from. The Markdown twin holds the same table, from
// compareMarkdown.

import { readFileSync } from "node:fs";
import { fileURLToPath, pathToFileURL } from "node:url";
import { appletData, path } from "./applets.mjs";
import { escape } from "./cast.mjs";

const root = pathToFileURL(process.cwd() + "/");

let cached;

/** projects returns the other projects, with their commands. */
function projects() {
  cached ??= JSON.parse(readFileSync(new URL("src/data/projects.json", root), "utf8")).projects;
  return cached;
}

/** The marks of a table, with the word that a screen reader says. */
const marks = { yes: "✓", optional: "○", no: "–" };

/** mark says whether a project has a command. */
function mark(project, name) {
  if (project.commands.includes(name)) return "yes";
  return project.optional.includes(name) ? "optional" : "no";
}

/** all returns every command of a project. */
const all = (p) => [...p.commands, ...p.optional];

/**
 * table returns the head and the rows of a table. A cell is a text, or
 * {mark}, or {name, href}.
 */
function table(name, where) {
  const others = projects();
  const { categories } = appletData();
  const ours = new Set(categories.flatMap((c) => c.applets.map((a) => a.name)));
  if (name === "count") {
    return {
      head: ["Project", "Version", "Commands", "Optional", "Of these, in hail"],
      rows: [
        [
          { name: "hail", href: "/reference/applets/" },
          "",
          String(ours.size),
          "0",
          String(ours.size),
        ],
        ...others.map((p) => [
          { name: p.name, href: p.url },
          p.version,
          String(p.commands.length),
          String(p.optional.length),
          String(all(p).filter((c) => ours.has(c)).length),
        ]),
      ],
    };
  }
  const head = ["Command", "hail", ...others.map((p) => p.name)];
  if (name === "missing") {
    const counts = new Map();
    for (const c of others.flatMap(all)) counts.set(c, (counts.get(c) ?? 0) + 1);
    const names = [...counts].filter(([c, n]) => n > 1 && !ours.has(c)).map(([c]) => c);
    return {
      head,
      rows: names
        .sort()
        .map((c) => [{ name: c }, { mark: "no" }, ...others.map((p) => ({ mark: mark(p, c) }))]),
    };
  }
  const category = categories.find((c) => c.slug === name);
  if (!category) throw new Error(`${where}: ::compare has no table ${name}`);
  return {
    head,
    rows: category.applets.map((a) => [
      { name: a.name, href: path(a) },
      { mark: "yes" },
      ...others.map((p) => ({ mark: mark(p, a.name) })),
    ]),
  };
}

/** compareMarkdown returns a table in Markdown, for the twin of a page. */
export function compareMarkdown(name, where = "a page") {
  const { head, rows } = table(name, where);
  const text = (c) => {
    if (typeof c === "string") return c;
    if (c.mark) return marks[c.mark];
    return c.href ? `[${c.name}](${c.href})` : c.name;
  };
  const line = (cells) => `| ${cells.join(" | ")} |`;
  return [line(head), line(head.map(() => "---")), ...rows.map((r) => line(r.map(text)))].join(
    "\n"
  );
}

/** html returns a table in HTML. */
function html(name, where) {
  const { head, rows } = table(name, where);
  const cell = (c, i) => {
    if (typeof c === "string") return `<td>${escape(c)}</td>`;
    if (c.mark) {
      return `<td data-mark="${c.mark}"><span role="img" aria-label="${c.mark}">${marks[c.mark]}</span></td>`;
    }
    const code =
      i === 0 && head[0] === "Command" ? `<code>${escape(c.name)}</code>` : escape(c.name);
    return `<th scope="row">${c.href ? `<a href="${escape(c.href)}">${code}</a>` : code}</th>`;
  };
  return (
    `<div class="hail-compare not-content" tabindex="0" role="region" aria-label="Comparison: ${escape(name)}"><table>` +
    `<thead><tr>${head.map((h) => `<th scope="col">${escape(h)}</th>`).join("")}</tr></thead>` +
    `<tbody>${rows.map((r) => `<tr>${r.map(cell).join("")}</tr>`).join("")}</tbody></table></div>`
  );
}

/**
 * The Satteri plugin that turns ::compare directives into tables.
 *
 * @returns {NonNullable<import("@astrojs/markdown-satteri").SatteriProcessorOptions["mdastPlugins"]>[number]}
 */
export function compare() {
  return {
    name: "hail-compare",
    leafDirective(node, ctx) {
      if (node.name !== "compare") return;
      const where = ctx.fileURL ? fileURLToPath(ctx.fileURL) : "a page";
      return { type: "html", value: html(node.attributes?.table ?? "", where) };
    },
  };
}
