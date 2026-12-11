# D13. The site is found by its text and its structured data

Status: Proposed.

Proposed on 2026-12-11. The maintainer asked what the site needs so that
people and agents find it, and to ask the flagship models. GPT-6 Astra, with
search, and Gemini 3.1 Pro answered on 2026-12-11. DeepSeek did not answer.
The site does these things:

1. Each recording has its text in the HTML, in a `<details>` under its
   caption, and in its twin. A crawler sees no text in a canvas.
2. `robots.txt` allows every crawler, and names the crawlers of the AI
   companies, for search, for training and for a user's request. It names
   the sitemap.
3. The home page holds structured data in JSON-LD: a `WebSite`, a
   `SoftwareApplication` and a `SoftwareSourceCode`. Every other page holds
   a `BreadcrumbList`. Google shows a rich result for `SoftwareApplication`.
   It ended the rich results of FAQ on 2026-05-07, so the site has no FAQ
   markup.
4. The site names the project "hail" and "the hail shell", and says once,
   on the home page, in `llms.txt` and on the page of questions, that it is
   not Hail, the Python library for genomics at hail.is.
5. A number on the site is a count of test files or cases, as hail's own
   documents give it, and never a share of bash. The site says plainly when
   to use bash and not hail.

## What is outside the site

The models agreed that most of the work is off the site. docs/PLAN.md lists
these steps for a maintainer:

- the field "Website" of the repository `xo/hail` on GitHub
- a link from the README of hail, and from pkg.go.dev through it
- the site in Google Search Console and Bing Webmaster Tools, with the
  sitemap
- IndexNow, which needs a key file and a ping on each deploy, and which
  Google does not use

## Not done

- No content negotiation on `Accept: text/markdown`. The twins have their
  own addresses.
- No `security.txt`. It helps a security report, and not a search.
