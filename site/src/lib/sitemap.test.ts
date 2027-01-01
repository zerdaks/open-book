import { expect, test } from "vitest";
import { sitemap } from "./sitemap";

test("lists every page at its full address", () => {
  const files = [
    "../data/home.json",
    "../data/people.json",
    "../data/bible/genesis/12.json",
    "./404.astro",
    "./[list].astro",
    "./credits.astro",
    "./index.astro",
    "./privacy.astro",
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
