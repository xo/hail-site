// The groups of the sidebar, in its order, with their folders under
// src/content/docs/. astro.config.mjs builds the sidebar from them, and
// src/lib/twins.ts lists the pages of llms.txt in the same order (D12).

/** @type {[string, string][]} */
export const groups = [
  ["Get started", "start"],
  ["Guides", "guides"],
  ["Compare", "compare"],
  ["Reference", "reference"],
  ["Project", "project"],
];
