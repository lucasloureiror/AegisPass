// Pages supplies a deployment-specific URL even for production builds.
export const isPreview = process.env.CF_PAGES === "1" && process.env.CF_PAGES_BRANCH !== "main";
const origin = isPreview ? process.env.CF_PAGES_URL : "https://aegis.loureiro.tech";
if (!origin) throw new Error("Cloudflare Pages previews require CF_PAGES_URL");
export const site = origin;
