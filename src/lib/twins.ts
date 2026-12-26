// The text of the Markdown twins of the pages, of llms.txt and of
// llms-full.txt, for agents (D12). A twin is the Markdown file of a page,
// with each directive replaced by Markdown: a recording by its text, a tab by
// a heading, and an aside by a line that names it. The pages and the twins
// come from the same files, so they hold the same facts.
import { getCollection, type CollectionEntry } from "astro:content";
import { appletsMarkdown } from "./applets.mjs";
import { compareMarkdown } from "./compare.mjs";
import { castMarkdown } from "./cast.mjs";
import { groups } from "./groups.mjs";
import { terminalMarkdown } from "./terminal.mjs";

type Page = CollectionEntry<"docs">;

/** pages returns the pages of the site, in the order of the sidebar. */
export async function pages(): Promise<Page[]> {
  const all = await getCollection("docs");
  const order = (p: Page) => p.data.sidebar?.order ?? 1000;
  const out: Page[] = all.filter((p) => p.id === "index");
  for (const [, dir] of groups) {
    out.push(
      ...all
        .filter((p) => p.id.startsWith(dir + "/"))
        .sort((a, b) => order(a) - order(b) || a.data.title.localeCompare(b.data.title))
    );
  }
  return out;
}

/** twinPath returns the address of the twin of a page, such as /start/install.md. */
export function twinPath(p: Page): string {
  return `/${p.id}.md`;
}

/** pagePath returns the address of a page, such as /start/install/. */
export function pagePath(p: Page): string {
  return p.id === "index" ? "/" : `/${p.id}/`;
}

/** twin returns the Markdown twin of a page. */
export function twin(p: Page, site: URL): string {
  const head = [`# ${p.data.title}`, ""];
  if (p.data.description) head.push(`> ${p.data.description}`, "");
  head.push(`The page: ${new URL(pagePath(p), site)}`, "", "");
  return head.join("\n") + expand(p.body ?? "", `src/content/docs/${p.id}.md`).trim() + "\n";
}

// The lines of the directives of a page (D4).
const castRE = /^::cast\[([^\]]*)\]\{([^}]*)\}\s*$/;
const terminalRE = /^::terminal(?:\[[^\]]*\])?\s*$/;
const appletsRE = /^::applets\{([^}]*)\}\s*$/;
const compareRE = /^::compare\{table="([^"]*)"\}\s*$/;
const openRE = /^(:{3,})([a-z]+)(?:\[([^\]]*)\])?(?:\{[^}]*\})?\s*$/;
const closeRE = /^:{3,}\s*$/;
const fenceRE = /^(`{3,}|~{3,})/;
const nameAttrRE = /\bname="([^"]*)"/;

// The words of the asides of Starlight.
const asides: Record<string, string> = {
  note: "Note",
  tip: "Tip",
  caution: "Caution",
  danger: "Danger",
};

/**
 * expand returns the Markdown of a page with its directives replaced by
 * Markdown. It leaves the lines of a code block as they are.
 */
export function expand(md: string, where: string): string {
  const out: string[] = [];
  let fence = "";
  for (const line of md.split("\n")) {
    if (fence !== "") {
      out.push(line);
      if (line.startsWith(fence)) fence = "";
      continue;
    }
    const f = line.match(fenceRE);
    if (f) {
      fence = f[1];
      out.push(line);
      continue;
    }
    const c = line.match(castRE);
    if (c) {
      const name = c[2].match(nameAttrRE)?.[1] ?? "";
      out.push(castMarkdown(name, c[1], where));
      continue;
    }
    if (terminalRE.test(line)) {
      out.push(terminalMarkdown(where));
      continue;
    }
    const a = line.match(appletsRE);
    if (a) {
      const names = Object.fromEntries(
        [...a[1].matchAll(/\b([a-z]+)="([^"]*)"/g)].map((m) => [m[1], m[2]])
      );
      out.push(appletsMarkdown(names, where));
      continue;
    }
    const t = line.match(compareRE);
    if (t) {
      out.push(compareMarkdown(t[1], where));
      continue;
    }
    const o = line.match(openRE);
    if (o) {
      const [, , kind, label] = o;
      if (kind === "tab") out.push(`#### ${label ?? ""}`);
      else if (kind in asides) out.push(`${label || asides[kind]}:`);
      continue;
    }
    if (closeRE.test(line)) continue;
    out.push(line);
  }
  return out.join("\n");
}
