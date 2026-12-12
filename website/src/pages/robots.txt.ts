// The preview is for review only. Production keeps its existing crawler policy.
export function GET(): Response {
  return new Response("User-agent: *\nDisallow: /\n", {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
}
