---
title: Styles
description: hail colors the line as you type it, in any of 168 styles. Choose a style, and change the color of one kind of word.
sidebar:
  order: 2
---

hail colors the line as you type it, with a style of [transit](https://github.com/xo/transit), a pure Go port of tree-sitter. It bundles 168 styles, and the default style is `onedark`. The [styles reference](/reference/styles/) lists them.

::cast[hail --list-styles lists the styles, and hail --preview-style shows a sample of bash in the style dracula.]{name="styles"}

To list the styles, and to see one before you choose it, run:

```sh
hail --list-styles
hail --preview-style dracula
```

## Choose a style

Name the style under `editor.style` in [config.yaml](/guides/configuration/). `editor.style` also takes the path of a JSON style file in the form of transit, relative to the directory of `config.yaml`.

`editor.styles` changes the style of one kind of word: `comment`, `constant`, `embedded`, `function`, `keyword`, `number`, `operator`, `property` or `string`. An empty value takes the color off. Put a value that holds `#` in quotes, because YAML starts a comment at ` #`:

```yaml
editor:
  style: dracula
  styles:
    comment: 'italic #6272a4'
    keyword: bold ansi-fuchsia
    string: ''
```

## Colors and terminals

hail draws each color as the style gives it when `COLORTERM` is `truecolor` or `24bit`, and the nearest color on a terminal of 256 or 16 colors. It keeps the background of the terminal, so choose a dark style for a dark terminal. `NO_COLOR` and `editor.color: false` turn the colors off.
