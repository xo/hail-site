# Content

Every page of the site is a Markdown file in `src/content/docs/`. The folder
of a page is its group in the sidebar, and its file name is its address:
`src/content/docs/guides/applets.md` is `https://hail.xoxo.sh/guides/applets/`.
Its Markdown twin is `https://hail.xoxo.sh/guides/applets.md` (D12).

## The groups

| Folder                      | Group of the sidebar | Editor collection                |
| --------------------------- | -------------------- | -------------------------------- |
| `src/content/docs/index.md` | the home page        | `cms/collections/00-home.yml`    |
| `start/`                    | Get started          | `cms/collections/10-start.yml`   |
| `guides/`                   | Guides               | `cms/collections/20-guides.yml`  |
| `reference/`                | Reference            | none. `cmd/gen` writes it (D7)   |
| `project/`                  | Project              | `cms/collections/90-project.yml` |

`src/lib/groups.mjs` lists the groups, in order. The sidebar, `llms.txt` and
the structured data read it. To add a group, add three things in one change:
the folder, a group in `src/lib/groups.mjs`, and a file in
`cms/collections/`. A collection with no `fields` gets the fields of
`cms/fields/page.yml`.

## The frontmatter

```md
---
title: Applets
description: How to run, link, install and choose the commands inside hail, such as ls, ssh, tmux and python3.
sidebar:
  order: 6
---
```

`title` is required. `description` is the text that search engines, link
previews and `llms.txt` show. Write it as one or two sentences that name what
the page gives. Put it in double quotes when it holds ` #` or `: `, because
YAML reads ` #` as the start of a comment. `sidebar.order` sets the place of
the page in its group, from 1.

Starlight's schema in `src/content.config.ts` checks the frontmatter, and the
build stops on a page that does not match it. A new field goes in
`src/content.config.ts` and in `cms/fields/page.yml` in the same change.

## Write a page

- Follow the `simple-english` skill. One task or one topic for each page.
- Start with what the reader gets, then the steps.
- Show a command in a code block with the language, such as `sh` or `bash`.
  Leave out the `$` prompt, so that the copy button copies a command that
  runs.
- Run every command in the hail of `recordings/hail-version` before you write
  it, through `contrib/contain.sh` of hail.
- Link to another page by its address, such as `/guides/applets/`. The build
  stops on a link to a page that does not exist, and on a link to a heading
  that the page does not have.
- Do not copy a list of options, builtins, styles or applets into a page.
  Link to the reference. See rule 5 of `AGENTS.md`.
- A number comes from a document of hail, and the page says which. Count
  tests and cases, and never write a share of bash.

## Code blocks

A code block of `sh`, `bash` or `json` has the colors of the style `onedark`
of transit, the default style of hail (D9). A block of `sh` or `bash` has the
frame of a terminal window. Write the block with the language and nothing
after it. The other languages, such as `yaml` and `md`, stay with Expressive
Code, because transit has no grammar for them.

## Directives

A page holds Markdown and these directives, and nothing else (D4):

| Directive                                      | What it shows                                                                                                                                   |
| ---------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| `::cast[caption]{name="tour"}`                 | the recording `public/casts/tour.cast`, and its text. An optional `poster="0:12"` shows that frame before it plays                              |
| `::terminal[label]`                            | the live terminal of hail, behind a button with the label (D14)                                                                                 |
| `::applets{category="network"}`                | a grid of the applets of a category, or of `names="tmux ssh"`, with a link to the page of each one                                              |
| `::compare{table="network"}`                   | a table of the applets of a category, with a mark for each project of `src/data/projects.json`. `count` and `missing` give the other two tables |
| `:::note`, `:::tip`, `:::caution`, `:::danger` | Starlight's asides, ended by `:::`                                                                                                              |
| `:::tabs`                                      | tabs, one for each choice of the reader, such as a system. See below                                                                            |

[RECORDING.md](RECORDING.md) says how to make a recording.

The build stops on a directive that is wrong, such as a recording that does
not exist, or a live terminal when `public/try/` is empty. The editor has a
form for each directive, under its Insert menu.

### Tabs

Use tabs when the reader picks one of several choices and reads only that
one, such as the way to build hail. A `:::tabs` block holds one
`::::tab[label]` section for each tab, and nothing else. A tab has four
colons and ends with `::::`, so that an aside can be in it:

```md
:::tabs{sync="install"}
::::tab[go install]
Markdown for go install.
::::
::::tab[TinyGo (Linux)]
Markdown for TinyGo.
::::
:::
```

The first tab is open when the page loads. Do not put a heading in a tab,
because the table of contents of the page lists every heading. In the twin
of the page, each tab is a heading of level 4.

A sync key keeps the choice of the reader across pages. Give the same key
only to tabs with the same labels. The install page uses the key `install`.

## The reference pages

The pages of `reference/` list the command line options, the builtins, the
styles and the applets of hail. Nobody writes them, and the editor does not
show them. `cmd/gen` writes them from the hail of `recordings/hail-version`.
When that file moves, run `go run ./cmd/gen`.

An applet has a category and an example in `cmd/gen/applets.yaml`. `cmd/gen`
runs the example in hail, with no other program on `PATH`, and writes its output
into the page. It stops when an applet has no category, so a new applet of hail
needs a line there. An example under `show` does not run, because it needs the
network, a terminal or root, or prints something else on each machine. `cmd/gen`
also writes `src/data/applets.json`, which the menu and `::applets` read. An
applet that needs a longer text, such as `nano` with its keys, has it in the same
file, under `note` and `more`.

`src/data/projects.json` holds the commands of the other projects, for
`project/comparison`. `commands` are those of a default build, and `optional`
those that a build must turn on. The names come from the source of the version
that the file gives: the manual pages of coreutils, `--list` of a default build
of BusyBox and toybox, the folders of the programs in uutils, turtle and u-root,
and the features of the crate `brush-coreutils-builtins`. The names of shells and
of builtins that only a shell has are not in it.

Each item has an anchor, so that a guide can link to it:

| Item      | Anchor                                                                                                       |
| --------- | ------------------------------------------------------------------------------------------------------------ |
| A builtin | its name, as `/reference/builtins/#alias`. The builtins `.`, `:` and `[` are `#dot`, `#colon` and `#bracket` |
| An applet | a page of its own, as `/reference/applets/sort/`. The applet `[` is `/reference/applets/bracket/`            |

## Pictures

The editor saves a picture to `public/images/`, and a page shows it as
`![text](/images/name.png)`. Give every picture a text that says what it
shows.
