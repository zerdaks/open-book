// Returns the address of a page from the path of its data or its own file, such
// as "/people/" for "../data/people.json" or "/credits/" for "./credits.astro",
// after the site's base.
export function pageAddress(file: string): string {
  const path = file
    .replace(/^(\.\.\/data|\.)\//, "")
    .replace(/\.(json|astro)$/, "")
    .replace(/^(home|index)$/, "");

  const base = import.meta.env.BASE_URL;

  return path === "" ? base : `${base}${path}/`;
}

// Returns the sitemap of a site, listing the page of each file. It leaves out
// files such as "./[list].astro", whose pages are listed by their data, and the
// page for missing addresses.
export function sitemap(files: string[], site: URL): string {
  const addresses = files
    .filter((file) => !file.includes("[") && file !== "./404.astro")
    .map((file) => new URL(pageAddress(file), site).href);

  // The home page has both data and a file.
  const urls = [...new Set(addresses)]
    .sort()
    .map((url) => `  <url><loc>${url.replaceAll("&", "&amp;")}</loc></url>\n`);

  return `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${urls.join("")}</urlset>
`;
}
