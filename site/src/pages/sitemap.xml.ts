// Serves /sitemap.xml, listing every page: those openbook site writes, which
// are Markdown, and those written by hand, which are Astro.
import type { APIRoute } from "astro";
import { sitemap } from "../lib/sitemap";

export const GET: APIRoute = ({ site }) => {
  // A sitemap needs full addresses, so there is none until the site has one.
  if (!site) {
    return new Response(null, { status: 404 });
  }

  const files = Object.keys(import.meta.glob("./**/*.{md,astro}"));

  return new Response(sitemap(files, site), {
    headers: { "Content-Type": "application/xml" },
  });
};
