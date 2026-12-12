import { defineConfig } from "astro/config";
import tailwindcss from "@tailwindcss/vite";
import nimbus, { defineConfig as defineNimbusConfig } from "@cloudflare/nimbus-docs";
import { tableScroll } from "@cloudflare/nimbus-docs/markdown";

const docs = defineNimbusConfig({
  site: process.env.CF_PAGES_URL || "https://docs-nimbus-preview.aegispass.pages.dev",
  title: "AegisPass",
  description: "Generate passwords offline with the Go standard library.",
  locale: "en",
  github: "https://github.com/lucasloureiror/AegisPass",
  socialImageAlt: "AegisPass documentation",
  sidebar: { items: ["index", "install", "usage", "why", "faq"] },
});

export default defineConfig({
  output: "static",
  vite: { plugins: [tailwindcss()] },
  prefetch: { prefetchAll: true, defaultStrategy: "hover" },
  integrations: [
    nimbus(docs, {
      rules: {
        "nimbus/frontmatter-shape": "error",
        "nimbus/internal-link": "error",
      },
      markdown: { hastPlugins: [tableScroll()] },
    }),
  ],
});
