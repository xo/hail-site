# D4. A page is Markdown, and a recording is a directive

Status: Proposed.

Proposed on 2026-12-11, after usql's D4. A page is a `.md` file, never
`.mdx`, so that the web editor can open it. A page imports no component.
Anything that is more than Markdown is a directive on a line of its own:

- `::cast[caption]{name="tour"}` shows a recording.
- `::terminal[label]` shows the live terminal (D14).
- `:::tabs` and `::::tab[Label]` show tabs.

Each directive has a plugin in `src/lib/` and an editor component in
`cms/editor.js`. The Markdown twin of a page (D12) replaces each directive
with Markdown.

## Why

A page in plain Markdown can be edited in the web editor, read in git, and
given to an agent as it is.
