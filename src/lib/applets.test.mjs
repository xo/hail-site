import assert from "node:assert/strict";
import { test } from "node:test";
import { appletData, appletsMarkdown } from "./applets.mjs";

test("a directive lists the applets of a category", () => {
  const { categories } = appletData();
  for (const c of categories) {
    const lines = appletsMarkdown({ category: c.slug }).split("\n");
    assert.equal(lines.length, c.applets.length);
  }
});

test("a directive lists applets by name, in its order", () => {
  assert.match(
    appletsMarkdown({ names: "sed awk" }),
    /^- \[sed\]\(\/reference\/applets\/sed\/\): .+\n- \[awk\]/
  );
});

test("a wrong directive stops the build", () => {
  assert.throws(() => appletsMarkdown({}), /needs category/);
  assert.throws(() => appletsMarkdown({ names: "sed", category: "text" }), /needs category/);
  assert.throws(() => appletsMarkdown({ category: "no" }), /no category/);
  assert.throws(() => appletsMarkdown({ names: "no-such" }), /no applet/);
});
