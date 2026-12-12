import { isPreview } from "../site";
import { config } from "virtual:nimbus/config";

export function GET(): Response {
  const rules = isPreview
    ? "Disallow: /"
    : `Allow: /\n\nSitemap: ${new URL("/sitemap-index.xml", config.site).href}`;
  return new Response(`User-agent: *\n${rules}\n`, {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
}
