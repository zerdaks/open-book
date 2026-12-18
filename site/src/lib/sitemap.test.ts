import { expect, test } from "vitest";
import { sitemap } from "./sitemap";

test("lists every page at its full address", () => {
  const files = [
    "./index.md",
    "./credits.md",
    "./privacy.astro",
    "./bible/genesis/12.md",
    "./people/index.md",
  ];

  expect(sitemap(files, new URL("https://example.com"))).toBe(
    `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url><loc>https://example.com/</loc></url>
  <url><loc>https://example.com/bible/genesis/12/</loc></url>
  <url><loc>https://example.com/credits/</loc></url>
  <url><loc>https://example.com/people/</loc></url>
  <url><loc>https://example.com/privacy/</loc></url>
</urlset>
`,
  );
});
