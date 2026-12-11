// robots.txt. Every crawler may read every page, for search and for the
// training of models, because hail wants to be found and named right (D13).
// The rule for * allows them all. The crawlers of the AI companies are named
// too, each with its own rule, so that a reader sees that the site allows
// them on purpose, and so that no later rule for * shuts them out by
// accident. The sitemap is the one that Starlight writes.
import type { APIRoute } from "astro";

// The tokens of the crawlers and fetchers of AI search and training, from
// the pages of OpenAI, Anthropic, Perplexity, Google, Apple, Common Crawl,
// Meta, Amazon, Mistral and DuckDuckGo, as checked on 2026-12-11.
const agents = [
  "GPTBot",
  "OAI-SearchBot",
  "ChatGPT-User",
  "ClaudeBot",
  "Claude-SearchBot",
  "Claude-User",
  "PerplexityBot",
  "Perplexity-User",
  "Google-Extended",
  "Applebot-Extended",
  "CCBot",
  "meta-externalagent",
  "Amazonbot",
  "MistralAI-User",
  "DuckAssistBot",
];

export const GET: APIRoute = ({ site }) => {
  const base = site ?? new URL("https://hail.xoxo.sh");
  const lines = ["User-agent: *", "Allow: /", ""];
  for (const agent of agents) lines.push(`User-agent: ${agent}`, "Allow: /", "");
  lines.push(`Sitemap: ${new URL("/sitemap-index.xml", base)}`);
  return new Response(lines.join("\n") + "\n", {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
};
