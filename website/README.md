# AegisPass documentation preview

This static site uses Cloudflare Nimbus Docs and Astro. The Go build and the
downloadable MkDocs manual do not use Node. Edit the five Markdown pages in
`../docs/`. The sync script adds front matter, adapts internal links and copies
the terminal recording before each build. Generated content is ignored by Git.

From this directory with Node 22.23.4 or newer, run

```sh
npm ci
npm run lint:docs
npm run typecheck
npm run build
npm run preview
```

Use `npm run dev` for layout work. Run `npm run sync` after editing the source
Markdown during development. Pagefind indexes the HTML at build time. The
built site includes per-page Markdown, `/llms.txt` and `/llms-full.txt`.

The existing Pages project runs MkDocs at the repository root. The hook in
`pages_preview.py` sends Nimbus output to the configured publish directory
only for `docs-nimbus-preview` on Pages. The preview uses `CF_PAGES_URL` for
absolute links and requests no indexing. A production migration would need
a dedicated build configuration, canonical URL and indexing policy.
