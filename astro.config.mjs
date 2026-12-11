// @ts-check
import { defineConfig } from "astro/config";
import { satteri } from "@astrojs/markdown-satteri";
import starlight from "@astrojs/starlight";
import starlightLinksValidator from "starlight-links-validator";
import { cast } from "./src/lib/cast.mjs";
import { groups } from "./src/lib/groups.mjs";
import { highlight } from "./src/lib/highlight.mjs";
import { tabs } from "./src/lib/tabs.mjs";
import { terminal } from "./src/lib/terminal.mjs";

// SITE_URL is the address that the build is published at (D11).
const site = process.env.SITE_URL ?? "https://hail.xoxo.sh";

// agentFiles are the files that src/pages/ writes for agents and crawlers
// (D12, D13). The link check cannot see them.
const agentFiles = /^\/(llms\.txt|llms-full\.txt|robots\.txt|.*\.md)$/;

export default defineConfig({
  site,
  trailingSlash: "ignore",
  output: "static",
  build: { format: "directory" },
  markdown: {
    processor: satteri({ mdastPlugins: [cast(), terminal(), tabs(), highlight()] }),
  },
  // The bundle of ghostty-web, which plays the recordings, holds its
  // WebAssembly module and is larger than the 500 kB at which Vite warns. A
  // page loads it only when it has a recording (D8).
  vite: { build: { chunkSizeWarningLimit: 1000 } },
  integrations: [
    starlight({
      // hail has no logo yet. The title takes its place in the bar at the
      // top until it has one (see docs/PLAN.md).
      title: "hail",
      description:
        "hail is a bash 5.3 shell written in pure Go. It runs your bash scripts, and you can use it as your shell at the terminal.",
      favicon: "/favicon.svg",
      social: [{ icon: "github", label: "GitHub", href: "https://github.com/xo/hail" }],
      customCss: ["./src/styles/site.css"],
      // The code blocks have the colors of onedark, the default style of
      // hail, and of the terminal of the recordings. transit colors the
      // blocks of bash and json with src/lib/highlight.mjs (D9). Expressive
      // Code colors the others with the same theme of Shiki, so that every
      // code block looks the same.
      expressiveCode: { themes: ["one-dark-pro"] },
      components: {
        Head: "./src/components/Head.astro",
        Footer: "./src/components/Footer.astro",
      },
      // A link to a page that does not exist stops the build. The editor at
      // /admin/ is a directory of public/ that scripts/prepare.mjs makes, so
      // it is named here, and so are the files for agents.
      plugins: [
        starlightLinksValidator({
          exclude: ({ link }) => link === "/admin" || link === "/admin/" || agentFiles.test(link),
        }),
      ],
      // The groups of src/lib/groups.mjs, which llms.txt follows too. The
      // page of each applet is in a closed group under Reference.
      sidebar: groups.map(([label, directory]) =>
        directory === "reference"
          ? {
              label,
              items: [
                { label: "Command line options", link: "/reference/options/" },
                { label: "Builtins", link: "/reference/builtins/" },
                { label: "Styles", link: "/reference/styles/" },
                { label: "Applets", link: "/reference/applets/" },
                {
                  label: "Every applet",
                  collapsed: true,
                  items: [{ autogenerate: { directory: "reference/applets" } }],
                },
              ],
            }
          : { label, items: [{ autogenerate: { directory } }] }
      ),
    }),
  ],
});
