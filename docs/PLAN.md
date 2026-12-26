# Plan

hail-site is the site of hail, the bash shell in pure Go, at
`https://hail.xoxo.sh`. This file holds the plan of the site and the questions
that are open for the maintainers. The work items are in
[BACKLOG.md](BACKLOG.md), each with a `W` number. The decisions are in
[decisions/](decisions/README.md), each with a `D` number.

## Direction

- The site is static. Its pages are Markdown files in this repository, and
  Sveltia CMS edits them in the browser at `/admin/` (D2, D3).
- A page is Markdown and nothing else. A recording and the live terminal are
  directives in the Markdown (D4).
- Every recording is made by a program from a script (D5), and plays in
  ghostty-web (D8). Its text is in the page (D13).
- The pages load nothing from another host (D6).
- The reference pages are generated from hail (D7).
- The site documents one version of hail, a release (D11).
- hail is a finished program that people use. The pages say what it does, and
  not what the project plans. The maintainer asked for this on 2026-12-26.
- Each page has a Markdown twin, and the site has `llms.txt` and
  `llms-full.txt` (D12).
- The page `start/try` runs the browser build of hail with its applets
  (D14).

## The sites to learn from

The maintainer asked on 2026-12-11 for a site in the pattern of usql's site,
`github.com/xo/usql-site`, and chromedp's site, `github.com/chromedp/chromedp-site`.
This site takes from usql's site its stack, its recorder, its player, its
plugins and its rules, and from chromedp's site its Markdown twins and
`llms.txt`.

## The pages

| Group       | Pages                                                                                                                                             |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| Get started | Install, Try it in your browser, First steps, Coming from bash                                                                                    |
| Guides      | The interactive shell, Styles, Configuration, Job control, Run bash scripts, Applets, hail nano, hail as bash, sh and rbash, Windows, WebAssembly |
| Compare     | Compatibility with bash, Applets beside coreutils and BusyBox                                                                                     |
| Reference   | Options, Builtins, Styles, and all applets with a page for each, all generated                                                                    |
| Project     | Comparison, Limits, Questions, Edit this site                                                                                                     |

## Steps outside the site

These steps help people and agents find the site (D13). A maintainer does
them, because they change other repositories and accounts:

1. Set the field "Website" of the repository `xo/hail` on GitHub to
   `https://hail.xoxo.sh`.
2. Link the site from the README of hail. pkg.go.dev shows the README.
3. Add the site to Google Search Console and to Bing Webmaster Tools, and
   give each the sitemap, `https://hail.xoxo.sh/sitemap-index.xml`.
4. If the deploy can ping IndexNow, add its key file to `public/` and a ping
   to the deploy. Bing and Yandex use it. Google does not.
5. Announce the site where users of bash and Go read, with a link to the page
   `start/try`.

## Open questions

1. The logo of hail. The site has a placeholder (W2).
2. The deploy. GitHub Pages must take its source from "GitHub Actions",
   with the variable `PAGES_ENABLED` set (W1).
3. The commit of hail that the site documents. Answered: the maintainer
   moved the site to the release v0.1.0 on 2026-12-12.
4. The live terminal uses the TinyGo build, at 5.3 MB of gzip. Is that size
   right for the page, and should the home page hold the terminal too?
5. Does the repository of the site take issues and pull requests, or only
   discussions in `xo/hail` (D10)?
6. The repository name `xo/hail-site`, and whether usql's site and this site
   share their code as a package.
