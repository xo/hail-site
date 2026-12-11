---
title: hail nano
description: hail nano is a small full-screen text editor with the keys of GNU nano, written in pure Go, as an applet of hail.
sidebar:
  order: 7
---

hail nano is a small full-screen text editor, the applet `nano` of hail. It has the keys and the screen of GNU nano, so that a user of nano can work in it without learning new keys. It is a simple editor, and not a full replacement of GNU nano. It holds no code of GNU nano.

::cast[hail nano opens a file, takes a new line, writes the file with Ctrl-O and leaves with Ctrl-X.]{name="nano"}

## Start it

Run it through a link named `nano`, or with `hail --applet=nano`:

```sh
hail --applet=nano notes.txt
hail --applet=nano +10,4 notes.txt
```

`+LINE,COLUMN` moves the cursor before the first screen. `-v` opens a file to read only.

## Keys

| Keys | What they do |
| --- | --- |
| Ctrl-O | Write the file |
| Ctrl-X | Leave, and ask to save a changed buffer |
| Ctrl-K, Ctrl-U, Alt-6 | Cut the line or the marked region, paste, and copy |
| Ctrl-^ or Alt-A | Set the mark |
| Ctrl-W, Alt-W, Ctrl-\ | Search, search again, and replace |
| Alt-U, Alt-E | Undo and redo |
| Ctrl-_ | Go to a line and a column |
| Ctrl-R | Insert another file |
| Ctrl-G | Show the help |

## What it keeps

hail nano reads and writes UTF-8, and keeps a byte that is not UTF-8 as it is. It keeps the line ends of the file, and a file without a newline at its end stays that way.
