// Returns the address of a page from its file's path under src/pages, such as
// "/credits/" for "./credits.md" or "/people/" for "./people/index.md", after
// the site's base.
export function pageAddress(file: string): string {
  const path = file
    .replace(/^\.\//, "")
    .replace(/\.(md|astro)$/, "")
    .replace(/(^|\/)index$/, "");

  const base = import.meta.env.BASE_URL;

  return path === "" ? base : `${base}${path}/`;
}

// Returns the sitemap of a site, listing the page of each file.
export function sitemap(files: string[], site: URL): string {
  const urls = files
    .map((file) => new URL(pageAddress(file), site).href)
    .sort()
    .map((url) => `  <url><loc>${url.replaceAll("&", "&amp;")}</loc></url>\n`);

  return `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${urls.join("")}</urlset>
`;
}
