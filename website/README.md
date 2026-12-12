# AegisPass documentation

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

Cloudflare Pages runs `mkdocs build` at the repository root. On Pages,
[the build hook](pages_build.py) writes the Nimbus site to `site/` and
isolates MkDocs output. The `main` branch uses https://aegis.loureiro.tech
for canonical links, Markdown and sitemaps. Other branches use their
deployment URL and request no indexing.

Local MkDocs builds and `mkdocs.offline.yml` bypass the Pages hook. To build
the standalone manual, follow the [manual instructions](../README.md#documentation).
