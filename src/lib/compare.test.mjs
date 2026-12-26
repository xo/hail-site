import assert from "node:assert/strict";
import { test } from "node:test";
import { appletData } from "./applets.mjs";
import { compareMarkdown } from "./compare.mjs";

test("a table has a row for each applet of a category", () => {
  for (const c of appletData().categories) {
    const lines = compareMarkdown(c.slug).split("\n");
    assert.equal(lines.length, c.applets.length + 2);
    const columns = lines[0].split("|").length;
    for (const line of lines) assert.equal(line.split("|").length, columns);
  }
});

test("a mark tells a default command from an optional one", () => {
  const row = compareMarkdown("text")
    .split("\n")
    .find((line) => line.startsWith("| [tac]"));
  // hail, coreutils, BusyBox, toybox, brush, uutils, turtle, u-root
  assert.match(row, /\| ✓ \| ✓ \| ✓ \| ✓ \| ○ \| ✓ \| ✓ \| ○ \|$/);
});

test("the missing commands are not in hail", () => {
  const rows = compareMarkdown("missing").split("\n").slice(2);
  assert.ok(rows.some((row) => row.startsWith("| vi ")));
  for (const row of rows) assert.match(row, /^\| \S+ \| – \|/);
});

test("a wrong table stops the build", () => {
  assert.throws(() => compareMarkdown("no"), /no table/);
});
