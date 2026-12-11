---
title: Edit this site
description: Change a page of hail.xoxo.sh in the web editor, or suggest a change in a discussion.
sidebar:
  order: 3
---

The pages of hail.xoxo.sh are Markdown files in the repository [xo/hail-site](https://github.com/xo/hail-site), in `src/content/docs`. The pages under `reference` come from hail itself, and are not edited by hand.

## In the web editor

The editor is at [hail.xoxo.sh/admin/](/admin/). It is Sveltia CMS, and it saves each change as a commit to the repository. You need write access to the repository.

## Suggest a change

To suggest a change to a page, or to report a fault in one, start a discussion in [the discussions of xo/hail](https://github.com/xo/hail/discussions). Name the page, and say what is wrong or missing.

## Recordings

A recording is a file in `public/casts`, which the program `cmd/record` of the repository writes from a script in `recordings`. A page shows it with a line such as:

```md
::cast[A first look at hail]{name="tour"}
```

Do not edit a recording by hand. Change its script and record it again.

## For agents

Each page is also Markdown, at the address of the page with `.md` in place of the last `/`, such as [/start/install.md](/start/install.md). The file [/llms.txt](/llms.txt) lists the pages, and [/llms-full.txt](/llms-full.txt) holds them all.
