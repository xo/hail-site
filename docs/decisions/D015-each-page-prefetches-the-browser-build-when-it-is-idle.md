# D15. Each page prefetches the browser build when it is idle

Status: Decided. Amends D14.

Decided on 2026-12-12. The maintainer asked for a prefetch of the browser
build, so that the live terminal starts at once for a reader who comes to
it from another page. Before, the page loaded nothing until the reader
pressed the button (D14), and the reader waited for about 5 MB.

## How

- `src/scripts/terminal.ts` runs on every page. After the page loads and
  the browser is idle, it prefetches `main.wasm`, `wasm_exec.js` and
  `worker.js` of `/try/`.
- A browser that supports `rel=prefetch` gets a link of that kind for each
  file. It fetches them at the lowest priority, and keeps the fetch when
  the reader goes to another page. Safari does not support it, so there a
  `fetch` with a low priority takes its place.
- Nothing is fetched when the browser asks to save data.
- A page that holds the terminal also imports the module of ghostty-web
  when it is idle.
- GitHub Pages serves the files with `max-age=600` and an ETag. For ten
  minutes, the worker gets them from the cache. After that, the browser
  asks the server, which answers 304 when the file did not change.

## Costs

- Each new reader downloads the build, about 5 MB with gzip, also when the
  reader never opens the terminal.
- When a new release of hail changes the build, a reader with the old file
  in the cache downloads it again.
