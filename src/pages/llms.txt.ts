// llms.txt: the index of the site for agents, with a link to the Markdown
// twin of each page (D12). See https://llmstxt.org and src/lib/twins.ts. The
// summary names hail as a shell, and says once that it is not the Hail
// library of genomics, so that an agent does not mix the two (D13).
import type { APIRoute } from "astro";
import { groups } from "../lib/groups.mjs";
import { pages, twinPath } from "../lib/twins";

export const GET: APIRoute = async ({ site }) => {
  const base = site ?? new URL("https://hail.xoxo.sh");
  const all = await pages();
  const lines = [
    "# hail",
    "",
    "> hail is a bash 5.3 shell written in pure Go: one static binary with no C library, for Linux, macOS, Windows, FreeBSD, NetBSD and WebAssembly. It runs bash scripts with the output, errors and exit status of GNU bash 5.3, and it is an interactive shell with colors as you type, completion, history and job control. A build of it can also hold 181 applets: commands such as ls, grep, sort and nano that it runs in its own process.",
    "",
    "hail the shell is github.com/xo/hail. It is not Hail, the Python library for genomics at hail.is. Each link below is the Markdown of a page of this site. /llms-full.txt holds every page in one file. The pages of the reference are generated from hail itself. hail has no release yet. The site documents the version that /reference/options.md names.",
  ];
  for (const [label, dir] of groups) {
    const inGroup = all.filter((p) => p.id.startsWith(dir + "/"));
    if (inGroup.length === 0) continue;
    // The page of each applet is in /reference/applets.md, which lists them
    // all, so llms.txt names only that page of the applets.
    const listed = inGroup.filter((p) => !/^reference\/applets\/.+/.test(p.id));
    lines.push("", `## ${label}`, "");
    for (const p of listed) {
      const desc = p.data.description ? `: ${p.data.description}` : "";
      lines.push(`- [${p.data.title}](${new URL(twinPath(p), base)})${desc}`);
    }
  }
  return new Response(lines.join("\n") + "\n", {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
};
