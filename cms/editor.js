// The editor components of the site, for the Markdown body of a page. Each
// one turns a block of the Markdown into a form and back. Each block is the
// one that a plugin of src/lib/ reads.

// ::cast[caption]{name="tour"}, which src/lib/cast.mjs reads.
const castRE = /^::cast\[([^\]\n]*)\]\{name="([a-z0-9-]+)"(?: poster="(\d{1,2}:\d{2})")?\}$/m;

/** escape returns s with the characters that HTML reads replaced. */
function escape(s) {
  return String(s ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

CMS.registerEditorComponent({
  id: "cast",
  label: "Recording",
  fields: [
    {
      name: "name",
      label: "Recording (the file name in public/casts, without .cast)",
      widget: "string",
      pattern: ["^[a-z0-9][a-z0-9-]*$", "Use a-z, 0-9 and -"],
    },
    { name: "caption", label: "Caption", widget: "string", required: false },
    {
      name: "poster",
      label: "Frame to show before it plays (M:SS)",
      widget: "string",
      required: false,
      pattern: ["^(\\d{1,2}:\\d{2})?$", "Use M:SS, such as 0:12"],
    },
  ],
  pattern: castRE,
  fromBlock: (match) => ({ caption: match[1], name: match[2], poster: match[3] ?? "" }),
  toBlock: ({ name, caption, poster }) =>
    `::cast[${(caption ?? "").replaceAll("]", "")}]{name="${name}"` +
    (poster ? ` poster="${poster}"` : "") +
    "}",
  toPreview: ({ name, caption }) =>
    `<p><strong>Recording ${escape(name)}</strong>: ${escape(caption)}</p>`,
});

// ::terminal[label], which src/lib/terminal.mjs reads. The label is the text
// of the button that starts the live terminal (D14).
const terminalRE = /^::terminal(?:\[([^\]\n]*)\])?$/m;

CMS.registerEditorComponent({
  id: "terminal",
  label: "Live terminal",
  fields: [{ name: "label", label: "Text of the button", widget: "string", required: false }],
  pattern: terminalRE,
  fromBlock: (match) => ({ label: match[1] ?? "" }),
  toBlock: ({ label }) => `::terminal[${(label ?? "").replaceAll("]", "")}]`,
  toPreview: ({ label }) => `<p><strong>Live terminal</strong>: ${escape(label)}</p>`,
});

// ::applets{category="network"} or ::applets{names="tmux ssh"}, which
// src/lib/applets.mjs reads.
const appletsRE = /^::applets\{(category|names)="([^"\n]*)"\}$/m;

CMS.registerEditorComponent({
  id: "applets",
  label: "Applets",
  fields: [
    { name: "by", label: "Choose by", widget: "select", options: ["category", "names"] },
    { name: "value", label: "The category, or the names with a space between", widget: "string" },
  ],
  pattern: appletsRE,
  fromBlock: (match) => ({ by: match[1], value: match[2] }),
  toBlock: ({ by, value }) => `::applets{${by ?? "names"}="${(value ?? "").replaceAll('"', "")}"}`,
  toPreview: ({ value }) => `<p><strong>Applets</strong>: ${escape(value)}</p>`,
});

// ::compare{table="network"}, which src/lib/compare.mjs reads.
const compareRE = /^::compare\{table="([^"\n]*)"\}$/m;

CMS.registerEditorComponent({
  id: "compare",
  label: "Comparison",
  fields: [
    {
      name: "table",
      label: "A category of applets, count or missing",
      widget: "string",
    },
  ],
  pattern: compareRE,
  fromBlock: (match) => ({ table: match[1] }),
  toBlock: ({ table }) => `::compare{table="${(table ?? "").replaceAll('"', "")}"}`,
  toPreview: ({ table }) => `<p><strong>Comparison</strong>: ${escape(table)}</p>`,
});

// :::tabs, or :::tabs{sync="key"}, which src/lib/tabs.mjs reads. A tab is
// ::::tab[label], its Markdown, and :::: on a line of its own. The block ends
// at the first line ::: that follows a line ::::, so an aside in a tab, which
// ends with :::, does not end it.
const tabsRE = /^:::tabs(?:\{sync="([a-z0-9-]+)"\})?\n([\s\S]*?\n::::)\n:::$/m;
const tabRE = /^::::tab\[([^\]\n]*)\]\n([\s\S]*?)\n?::::$/gm;

CMS.registerEditorComponent({
  id: "tabs",
  label: "Tabs",
  fields: [
    {
      name: "sync",
      label:
        "Sync key (optional). Tabs with the same key keep the choice of the reader across pages",
      widget: "string",
      required: false,
      pattern: ["^([a-z0-9][a-z0-9-]*)?$", "Use a-z, 0-9 and -"],
    },
    {
      name: "tabs",
      label: "Tabs",
      widget: "list",
      fields: [
        { name: "label", label: "Label, such as macOS", widget: "string" },
        { name: "body", label: "Content", widget: "markdown" },
      ],
    },
  ],
  pattern: tabsRE,
  fromBlock: (match) => ({
    sync: match[1] ?? "",
    tabs: [...match[2].matchAll(tabRE)].map((m) => ({ label: m[1], body: m[2] })),
  }),
  toBlock: ({ sync, tabs }) =>
    [
      sync ? `:::tabs{sync="${sync}"}` : ":::tabs",
      ...(tabs ?? []).map(
        ({ label, body }) =>
          `::::tab[${(label ?? "").replaceAll("]", "")}]\n` +
          ((body ?? "").trim() === "" ? "" : `${body.trim()}\n`) +
          "::::"
      ),
      ":::",
    ].join("\n"),
  toPreview: ({ sync, tabs }) =>
    `<p><strong>Tabs</strong>${sync ? ` (sync key ${escape(sync)})` : ""}: ` +
    `${escape((tabs ?? []).map((t) => t.label).join(", "))}</p>`,
});
