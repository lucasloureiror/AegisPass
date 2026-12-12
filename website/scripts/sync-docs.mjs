// The existing Markdown stays authoritative for both Nimbus and the offline manual.
import { copyFile, mkdir, readFile, writeFile } from "node:fs/promises";

const pages = {
  index: ["AegisPass", "Generate passwords offline with the Go standard library."],
  install: ["Installation", "Install a release or build from source on a disconnected machine."],
  usage: ["CLI reference", "Choose a length, combine options and handle the output safely."],
  why: ["Security model", "Understand the random source, password distribution and limits of memory cleanup."],
  faq: ["FAQ", "Common questions about randomness, privacy and compatibility."],
};

await mkdir("src/content/docs", { recursive: true });
await mkdir("public/static", { recursive: true });
await copyFile("../docs/static/normal.gif", "public/static/normal.gif");
for (const [slug, [title, description]] of Object.entries(pages)) {
  const source = await readFile(`../docs/${slug}.md`, "utf8");
  // The layout renders the title, project badges and animated demo separately.
  const text = source.replace(/^# .+\n/, "");
  const body = (slug === "index"
    ? text.replace(/^\[?!\[.*\]\(https:\/\/.*$/gm, "").replace("![AegisGif](static/normal.gif)", "")
    : text)
    .replace(/\]\((index|install|usage|why|faq)\.md(?=[)#])/g,
      (_, page) => page === "index" ? "](/" : `](/${page}/`)
    .trim();
  const metadata = { title, description };
  const head = Object.entries(metadata).map(([key, value]) => `${key}: ${JSON.stringify(value)}`);
  await writeFile(`src/content/docs/${slug}.mdx`, ["---", ...head, "---", "", body, ""].join("\n"));
}
