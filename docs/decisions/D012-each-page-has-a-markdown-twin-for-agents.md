# D12. Each page has a Markdown twin for agents

Status: Proposed.

Proposed on 2026-12-11, after chromedp's site. The maintainer asked for a
site that is easy for people and for agents to read. Each page has a twin:
its Markdown, at the address of the page with `.md` in place of the last
`/`, such as `/start/install.md`. The site also serves:

- `/llms.txt`, an index of the pages, with a summary of hail, in the form of
  llmstxt.org
- `/llms-full.txt`, every page in one file
- a `<link rel="alternate" type="text/markdown">` in the head of each page,
  and a link to the twin in its footer

`src/lib/twins.ts` makes each twin from the file of the page. It replaces a
recording with its caption and its text, a tab with a heading, an aside
with a line that names it, and the live terminal with a sentence.

## Why

An agent reads Markdown with fewer tokens and fewer faults than HTML. The
twin comes from the same file as the page, so it holds the same facts.

## Costs

Search engines ignore `llms.txt`. It is for agents that read a site, and
not for search (D13).
